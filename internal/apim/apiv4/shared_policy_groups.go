// Copyright (C) 2015 The Gravitee team (http://gravitee.io)
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//         http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package apiv4

import (
	"context"
	"fmt"
	"maps"
	"slices"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/gravitee-io/gravitee-automation-sdk/common/pkg/unstructured"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/apidefinition"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/model"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
)

// CrossIDResolver returns the step configuration GKO sends for the shared policy group of a crossId, and false
// when no SharedPolicyGroup has that crossId.
type CrossIDResolver func(crossID string) (map[string]any, bool)

// resolveStoredSharedPolicyGroups resolves, in the API and plan flows of remote, each shared policy group step
// the Automation API reads with a blank hrid (GKO-3493). It reads the stored flows through the Management API v2
// only when such a step exists, the API flows and the plan flows separately. A read error drops its status code
// (errors.IsNotFound is false): the API exists, so the caller applies its fetch failure policy, never the remote
// missing one.
func resolveStoredSharedPolicyGroups(ctx context.Context, client *Client, remote DTO) (DTO, error) {
	flowsNeedIt := HasBlankSharedPolicyGroupHRID(remote.Flows)
	plansNeedIt := slices.ContainsFunc(remote.Plans, func(plan sdk.PlanV4) bool {
		return HasBlankSharedPolicyGroupHRID(plan.Flows)
	})
	if !flowsNeedIt && !plansNeedIt {
		return remote, nil
	}

	crossID, err := sharedPolicyGroupsByCrossID(ctx)
	if err != nil {
		return DTO{}, err
	}
	if flowsNeedIt {
		stored, err := client.APIM.APIs.GetV4StoredFlows(remote.ID)
		if err != nil {
			return DTO{}, storedReadError("flows", remote.ID, err)
		}
		remote.Flows = ResolveStoredSharedPolicyGroups(remote.Flows, stored.Flows, crossID)
	}
	if plansNeedIt {
		stored, err := client.APIM.APIs.GetV4StoredPlanFlows(remote.ID)
		if err != nil {
			return DTO{}, storedReadError("plans", remote.ID, err)
		}
		remote.Plans = ResolveStoredPlanSharedPolicyGroups(remote.Plans, stored, crossID)
	}
	return remote, nil
}

// storedReadError words a failed Management API v2 read without wrapping err, so that a 404 is not read as a
// missing remote API.
func storedReadError(what, apiID string, err error) error {
	return fmt.Errorf("could not read the stored %s of API %s: %s", what, apiID, err.Error())
}

// sharedPolicyGroupsByCrossID lists the SharedPolicyGroups once and resolves a crossId to the step configuration
// GKO sends for the group that has it.
func sharedPolicyGroupsByCrossID(ctx context.Context) (CrossIDResolver, error) {
	list := new(v1alpha1.SharedPolicyGroupList)
	if err := k8s.GetClient().List(ctx, list); err != nil {
		return nil, err
	}
	byCrossID := make(map[string]map[string]any, len(list.Items))
	for i := range list.Items {
		spg := &list.Items[i]
		if spg.Status.CrossID != "" {
			byCrossID[spg.Status.CrossID] = apidefinition.SharedPolicyGroupStepConfiguration(spg)
		}
	}
	return func(crossID string) (map[string]any, bool) {
		configuration, ok := byCrossID[crossID]
		return configuration, ok
	}, nil
}

// HasBlankSharedPolicyGroupHRID reports whether a shared policy group step of flows has an empty hrid.
func HasBlankSharedPolicyGroupHRID(flows []sdk.FlowV4) bool {
	for i := range flows {
		for _, steps := range phaseSteps(&flows[i]) {
			if slices.ContainsFunc(*steps, hasBlankSharedPolicyGroupHRID) {
				return true
			}
		}
	}
	return false
}

// ResolveStoredSharedPolicyGroups returns the remote flows with each shared policy group step whose hrid the
// Automation API GET reads as empty (GKO 4.12 wrote it, GKO-3493) given the configuration GKO sends for the group
// APIM stores: stored holds the same flows as APIM stores them, crossID resolves a crossId to that configuration.
// A step whose group no SharedPolicyGroup resolves reads {"sharedPolicyGroupId": <crossId>}, so drift reports it.
// Flows, phases and steps of remote and stored pair by position: they are two reads of the same stored API. When
// they do not line up, remote is returned as it is.
// It never mutates remote: a remote DTO shares its slices and maps with the fetched state.
func ResolveStoredSharedPolicyGroups(
	remote []sdk.FlowV4, stored []model.ManagementFlowV4, crossID CrossIDResolver,
) []sdk.FlowV4 {
	if len(remote) != len(stored) {
		return remote
	}
	var resolved []sdk.FlowV4
	for i, flow := range remote {
		resolvedFlow, changed := resolveFlow(flow, stored[i], crossID)
		if !changed {
			continue
		}
		if resolved == nil {
			resolved = slices.Clone(remote)
		}
		resolved[i] = resolvedFlow
	}
	if resolved == nil {
		return remote
	}
	return resolved
}

// ResolveStoredPlanSharedPolicyGroups applies ResolveStoredSharedPolicyGroups to the flows of each remote plan,
// against the stored plan with the same ID.
func ResolveStoredPlanSharedPolicyGroups(
	remote []sdk.PlanV4, stored []model.ManagementPlanV4Flows, crossID CrossIDResolver,
) []sdk.PlanV4 {
	storedFlows := make(map[string][]model.ManagementFlowV4, len(stored))
	for _, plan := range stored {
		storedFlows[plan.ID] = plan.Flows
	}
	var resolved []sdk.PlanV4
	for i, plan := range remote {
		if plan.Id == nil || !HasBlankSharedPolicyGroupHRID(plan.Flows) {
			continue
		}
		flows, ok := storedFlows[*plan.Id]
		if !ok {
			continue
		}
		if resolved == nil {
			resolved = slices.Clone(remote)
		}
		resolved[i].Flows = ResolveStoredSharedPolicyGroups(plan.Flows, flows, crossID)
	}
	if resolved == nil {
		return remote
	}
	return resolved
}

// resolveFlow resolves the steps of flow, a copy whose phase slices it reassigns, never writes through.
func resolveFlow(flow sdk.FlowV4, stored model.ManagementFlowV4, crossID CrossIDResolver) (sdk.FlowV4, bool) {
	storedPhases := storedPhaseSteps(stored)
	changed := false
	for p, steps := range phaseSteps(&flow) {
		if resolved, ok := resolveSteps(*steps, storedPhases[p], crossID); ok {
			*steps = resolved
			changed = true
		}
	}
	return flow, changed
}

func resolveSteps(
	steps []sdk.StepV4, stored []model.ManagementFlowStepV4, crossID CrossIDResolver,
) ([]sdk.StepV4, bool) {
	if len(steps) != len(stored) {
		return steps, false
	}
	var resolved []sdk.StepV4
	for j, step := range steps {
		configuration, ok := resolveStep(step, stored[j], crossID)
		if !ok {
			continue
		}
		if resolved == nil {
			resolved = slices.Clone(steps)
		}
		resolved[j].Configuration = configuration
	}
	return resolved, resolved != nil
}

// resolveStep returns the configuration of a step with a blank hrid, built from the crossId APIM stores for it:
// the step's other keys, plus the configuration GKO sends for that group, or the crossId when no group has it.
func resolveStep(
	step sdk.StepV4, stored model.ManagementFlowStepV4, crossID CrossIDResolver,
) (*unstructured.Unstructured, bool) {
	if !hasBlankSharedPolicyGroupHRID(step) || stored.Policy != apidefinition.SharedPolicyGroupPolicy {
		return nil, false
	}
	id, _ := stored.Configuration[apidefinition.SharedPolicyGroupIDKey].(string)
	if id == "" {
		return nil, false
	}
	configuration := make(map[string]any, len(step.Configuration.Object))
	for key, value := range step.Configuration.Object {
		if key != apidefinition.SharedPolicyGroupHRIDKey {
			configuration[key] = value
		}
	}
	group, ok := crossID(id)
	if !ok {
		group = map[string]any{apidefinition.SharedPolicyGroupIDKey: id}
	}
	maps.Copy(configuration, group)
	return unstructured.From(configuration), true
}

func hasBlankSharedPolicyGroupHRID(step sdk.StepV4) bool {
	if step.Policy != apidefinition.SharedPolicyGroupPolicy || step.Configuration == nil {
		return false
	}
	hrid, ok := step.Configuration.Object[apidefinition.SharedPolicyGroupHRIDKey].(string)
	return ok && hrid == ""
}

// phaseSteps returns the step lists of flow, in the order storedPhaseSteps returns them.
func phaseSteps(flow *sdk.FlowV4) []*[]sdk.StepV4 {
	return []*[]sdk.StepV4{
		&flow.Request, &flow.Response, &flow.Publish, &flow.Subscribe, &flow.EntrypointConnect, &flow.Interact,
	}
}

func storedPhaseSteps(flow model.ManagementFlowV4) [][]model.ManagementFlowStepV4 {
	return [][]model.ManagementFlowStepV4{
		flow.Request, flow.Response, flow.Publish, flow.Subscribe, flow.EntrypointConnect, flow.Interact,
	}
}
