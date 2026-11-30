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

package apidefinition

import (
	"context"
	"fmt"

	v4 "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/v4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/utils"
	gerrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/template"
)

const (
	// SharedPolicyGroupPolicy is the policy of a flow step that runs a Shared Policy Group.
	SharedPolicyGroupPolicy = "shared-policy-group-policy"
	// SharedPolicyGroupHRIDKey is the step configuration key naming the group by hrid.
	SharedPolicyGroupHRIDKey = "hrid"
	// SharedPolicyGroupIDKey is the step configuration key naming the group by crossId, as APIM stores it.
	SharedPolicyGroupIDKey = "sharedPolicyGroupId"
)

// ResolveSharedPolicyGroups inlines SharedPolicyGroup references into flow steps.
func ResolveSharedPolicyGroups(ctx context.Context, spec *v1alpha1.ApiV4DefinitionSpec, updateMetadata bool) error {
	err := resolveFLowSharedPolicyGroupsReferences(ctx, spec.Flows, updateMetadata)
	if err != nil {
		return err
	}

	if spec.Plans == nil {
		return nil
	}

	for _, plan := range *spec.Plans {
		err := resolveFLowSharedPolicyGroupsReferences(ctx, plan.Flows, updateMetadata)
		if err != nil {
			return err
		}
	}

	return nil
}

func resolveFLowSharedPolicyGroupsReferences(ctx context.Context, flows []*v4.Flow, updateMetadata bool) error {
	if len(flows) == 0 {
		return nil
	}

	for _, flow := range flows {
		for _, steps := range flow.PhaseSteps() {
			for _, flowStep := range steps {
				if err := resolveIfSharedPolicyGroupRef(ctx, flowStep, updateMetadata); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func resolveIfSharedPolicyGroupRef(ctx context.Context, flowStep *v4.FlowStep, updateMetadata bool) error {
	if flowStep.SharedPolicyGroup == nil {
		return nil
	}

	ns := flowStep.SharedPolicyGroup
	if ns.Namespace == "" {
		key, _ := ctx.Value(nsKey).(string)
		ns.Namespace = key
	}

	spg := new(v1alpha1.SharedPolicyGroup)

	if err := k8s.GetClient().Get(ctx, client.ObjectKey{Namespace: ns.Namespace, Name: ns.Name}, spg); err != nil {
		return gerrors.NewResolveRefError(
			gerrors.NotFoundRef(err, "unable to get Shared Policy Group [%s] in namespace [%s]", ns.Name, ns.Namespace),
		)
	}

	if err := template.Compile(ctx, spg, updateMetadata); err != nil {
		return fmt.Errorf("unable to compile Shared Policy Group [%s/%s]: %w", spg.Namespace, spg.Name, err)
	}

	flowStep.Name = &spg.Name
	flowStep.Policy = new(SharedPolicyGroupPolicy)
	flowStep.Configuration = utils.ToGenericStringMap(SharedPolicyGroupStepConfiguration(spg))

	return nil
}

// SharedPolicyGroupStepConfiguration is the step configuration GKO sends for spg: its hrid, or the crossId of a
// group created before the Automation API.
func SharedPolicyGroupStepConfiguration(spg *v1alpha1.SharedPolicyGroup) map[string]any {
	if k8s.IsAutomationAPIManaged(spg) || spg.GetID() == "" {
		return map[string]any{
			SharedPolicyGroupHRIDKey: refs.NewNamespacedNameFromObject(spg).HRID(),
		}
	}
	return map[string]any{
		SharedPolicyGroupIDKey: spg.Status.CrossID,
	}
}
