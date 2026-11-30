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

package apim

import (
	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/apiv4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/model"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift"
)

// GKO-3493: GKO 4.12 wrote shared policy group steps as {"sharedPolicyGroupId": <crossId>, "hrid": ""}. The
// Automation API GET drops the crossId and keeps the blank hrid; the Management API v2 returns both.
var _ = Describe("GKO-3493: API v4 shared policy group step GKO 4.12 wrote", func() {
	DescribeTable("resolves a blank remote hrid from the crossId APIM stores",
		func(crdConfig, storedCrossID string, expected map[string]any, drifts bool) {
			crd := spgAPI(spgFlow("request", spgStep(crdConfig)))
			remote := remoteSPGAPI(spgFlow("request", spgStep(`{"hrid": ""}`)))
			stored := []model.ManagementFlowV4{{Request: []model.ManagementFlowStepV4{storedSPGStep(storedCrossID)}}}

			remote.Flows = apiv4.ResolveStoredSharedPolicyGroups(remote.Flows, stored, crossIDs)

			Expect(remote.Flows[0].Request[0].Configuration.Object).To(Equal(expected))
			result := drift.DetectWithNamespace(apiv4.DriftDTO(crd), apiv4.DriftDTO(remote), "")
			Expect(result.DriftDetected()).To(Equal(drifts), result.String())
		},
		Entry("unchanged since 4.12", `{"hrid": "ns-spg"}`, "cross-spg",
			map[string]any{"hrid": "ns-spg"}, false),
		Entry("repointed in APIM", `{"hrid": "ns-spg"}`, "cross-other",
			map[string]any{"hrid": "ns-other"}, true),
		Entry("a group GKO does not manage", `{"hrid": "ns-spg"}`, "cross-unknown",
			map[string]any{"sharedPolicyGroupId": "cross-unknown"}, true),
		Entry("a group created before the Automation API", `{"sharedPolicyGroupId": "cross-legacy"}`, "cross-legacy",
			map[string]any{"sharedPolicyGroupId": "cross-legacy"}, false),
	)

	It("reports the group APIM holds when it was repointed", func() {
		crd := spgAPI(spgFlow("request", spgStep(`{"hrid": "ns-spg"}`)))
		remote := remoteSPGAPI(spgFlow("request", spgStep(`{"hrid": ""}`)))
		stored := []model.ManagementFlowV4{{Request: []model.ManagementFlowStepV4{storedSPGStep("cross-other")}}}

		remote.Flows = apiv4.ResolveStoredSharedPolicyGroups(remote.Flows, stored, crossIDs)

		result := drift.DetectWithNamespace(apiv4.DriftDTO(crd), apiv4.DriftDTO(remote), "")
		Expect(result.String()).To(ContainSubstring(`hrid: "ns-spg" != "ns-other"`))
	})

	It("resolves a step in every phase", func() {
		phases := []string{"request", "response", "publish", "subscribe", "entrypointConnect", "interact"}
		var crdFlow, remoteFlow string
		for i, phase := range phases {
			if i > 0 {
				crdFlow += ", "
				remoteFlow += ", "
			}
			crdFlow += `"` + phase + `": [` + spgStep(`{"hrid": "ns-spg"}`) + `]`
			remoteFlow += `"` + phase + `": [` + spgStep(`{"hrid": ""}`) + `]`
		}
		step := []model.ManagementFlowStepV4{storedSPGStep("cross-spg")}
		stored := []model.ManagementFlowV4{{
			Request: step, Response: step, Publish: step, Subscribe: step, EntrypointConnect: step, Interact: step,
		}}
		crd := spgAPI(`{"enabled": true, ` + crdFlow + `}`)
		remote := remoteSPGAPI(`{"enabled": true, ` + remoteFlow + `}`)

		remote.Flows = apiv4.ResolveStoredSharedPolicyGroups(remote.Flows, stored, crossIDs)

		Expect(apiv4.HasBlankSharedPolicyGroupHRID(remote.Flows)).To(BeFalse())
		expectNoDrift(drift.DetectWithNamespace(apiv4.DriftDTO(crd), apiv4.DriftDTO(remote), ""))
	})

	It("leaves the remote as it is when the stored steps do not line up", func() {
		remote := remoteSPGAPI(spgFlow("request", spgStep(`{"hrid": ""}`)))
		stored := []model.ManagementFlowV4{{Request: []model.ManagementFlowStepV4{}}}

		resolved := apiv4.ResolveStoredSharedPolicyGroups(remote.Flows, stored, crossIDs)

		Expect(resolved[0].Request[0].Configuration.Object).To(Equal(map[string]any{"hrid": ""}))
	})

	It("leaves the remote as it is when the stored flows do not line up", func() {
		remote := remoteSPGAPI(spgFlow("request", spgStep(`{"hrid": ""}`)))

		resolved := apiv4.ResolveStoredSharedPolicyGroups(remote.Flows, nil, crossIDs)

		Expect(resolved[0].Request[0].Configuration.Object).To(Equal(map[string]any{"hrid": ""}))
	})

	It("leaves a step with an hrid as it is", func() {
		remote := remoteSPGAPI(spgFlow("request", spgStep(`{"hrid": "ns-spg"}`)))
		stored := []model.ManagementFlowV4{{Request: []model.ManagementFlowStepV4{storedSPGStep("cross-other")}}}

		resolved := apiv4.ResolveStoredSharedPolicyGroups(remote.Flows, stored, crossIDs)

		Expect(resolved[0].Request[0].Configuration.Object).To(Equal(map[string]any{"hrid": "ns-spg"}))
	})

	It("leaves a step that is not a shared policy group as it is", func() {
		remote := remoteSPGAPI(spgFlow("request",
			`{"enabled": true, "policy": "transform-headers", "configuration": {"hrid": ""}}`))
		stored := []model.ManagementFlowV4{{Request: []model.ManagementFlowStepV4{storedSPGStep("cross-spg")}}}

		resolved := apiv4.ResolveStoredSharedPolicyGroups(remote.Flows, stored, crossIDs)

		Expect(resolved[0].Request[0].Configuration.Object).To(Equal(map[string]any{"hrid": ""}))
	})

	It("never mutates the fetched state", func() {
		state := parseJSON[sdk.ApiV4State](`{"name": "api", "flows": [` + spgFlow("request", spgStep(`{"hrid": ""}`)) + `]}`)
		remote := apiv4.RemoteDTO(apiv4.DTO{}, state)
		stored := []model.ManagementFlowV4{{Request: []model.ManagementFlowStepV4{storedSPGStep("cross-spg")}}}

		remote.Flows = apiv4.ResolveStoredSharedPolicyGroups(remote.Flows, stored, crossIDs)

		Expect(remote.Flows[0].Request[0].Configuration.Object).To(Equal(map[string]any{"hrid": "ns-spg"}))
		Expect(state.Flows[0].Request[0].Configuration.Object).To(Equal(map[string]any{"hrid": ""}))
	})

	It("reads the stored flows from a Management API v2 response", func() {
		crd := spgAPI(spgFlow("request", spgStep(`{"hrid": "ns-spg"}`)))
		remote := remoteSPGAPI(spgFlow("request", spgStep(`{"hrid": ""}`)))
		stored := loadFixture[model.ManagementAPIV4Flows]("apiv4_management_flows.json")

		remote.Flows = apiv4.ResolveStoredSharedPolicyGroups(remote.Flows, stored.Flows, crossIDs)

		expectNoDrift(drift.DetectWithNamespace(apiv4.DriftDTO(crd), apiv4.DriftDTO(remote), ""))
	})

	It("resolves plan flows against the stored plan with the same ID", func() {
		planFlow := func(config string) string { return `[` + spgFlow("request", spgStep(config)) + `]` }
		crd := apiv4.DTO{ApiV4: parseJSON[sdk.ApiV4](`{"name": "api", "plans": [` +
			spgPlan("a", "plan-a-id", `[]`) + `, ` + spgPlan("b", "plan-b-id", planFlow(`{"hrid": "ns-spg"}`)) + `]}`)}
		state := parseJSON[sdk.ApiV4State](`{"name": "api", "plans": [` +
			spgPlan("b", "plan-b-id", planFlow(`{"hrid": ""}`)) + `, ` + spgPlan("a", "plan-a-id", `[]`) + `]}`)
		remote := apiv4.RemoteDTO(apiv4.DTO{}, state)
		stored := loadFixture[model.ManagementPlansV4Page]("apiv4_management_plans.json")

		remote.Plans = apiv4.ResolveStoredPlanSharedPolicyGroups(remote.Plans, stored.Data, crossIDs)

		Expect(remote.Plans[0].Flows[0].Request[0].Configuration.Object).To(Equal(map[string]any{"hrid": "ns-spg"}))
		Expect(state.Plans[0].Flows[0].Request[0].Configuration.Object).To(Equal(map[string]any{"hrid": ""}))
		expectNoDrift(drift.DetectWithNamespace(apiv4.DriftDTO(crd), apiv4.DriftDTO(remote), ""))
	})

	DescribeTable("finds a blank shared policy group hrid",
		func(flow string, expected bool) {
			flows := parseJSON[sdk.ApiV4](`{"flows": [` + flow + `]}`).Flows
			Expect(apiv4.HasBlankSharedPolicyGroupHRID(flows)).To(Equal(expected))
		},
		Entry("blank hrid", spgFlow("request", spgStep(`{"hrid": ""}`)), true),
		Entry("blank hrid in another phase", spgFlow("interact", spgStep(`{"hrid": ""}`)), true),
		Entry("hrid set", spgFlow("request", spgStep(`{"hrid": "ns-spg"}`)), false),
		Entry("no hrid key", spgFlow("request", spgStep(`{}`)), false),
		Entry("not a shared policy group step",
			spgFlow("request", `{"enabled": true, "policy": "transform-headers", "configuration": {"hrid": ""}}`), false),
	)
})

// crossIDs resolves the crossIds of the groups the cluster holds in these tests.
func crossIDs(crossID string) (map[string]any, bool) {
	groups := map[string]map[string]any{
		"cross-spg":    {"hrid": "ns-spg"},
		"cross-other":  {"hrid": "ns-other"},
		"cross-legacy": {"sharedPolicyGroupId": "cross-legacy"},
	}
	group, ok := groups[crossID]
	return group, ok
}

func spgStep(config string) string {
	return `{"enabled": true, "name": "spg", "policy": "shared-policy-group-policy", "configuration": ` + config + `}`
}

func spgFlow(phase, step string) string {
	return `{"enabled": true, "name": "flow", "` + phase + `": [` + step + `]}`
}

func spgPlan(hrid, id, flows string) string {
	return `{"hrid": "` + hrid + `", "id": "` + id + `", "name": "` + hrid + ` plan", "status": "PUBLISHED", ` +
		`"security": {"type": "KEY_LESS"}, "flows": ` + flows + `}`
}

func storedSPGStep(crossID string) model.ManagementFlowStepV4 {
	return model.ManagementFlowStepV4{
		Policy:        "shared-policy-group-policy",
		Configuration: map[string]any{"hrid": "", "sharedPolicyGroupId": crossID},
	}
}

// spgAPI is the CR side: an API with one flow, as the reconcile sends it.
func spgAPI(flow string) apiv4.DTO {
	GinkgoHelper()
	return apiv4.DTO{ApiV4: parseJSON[sdk.ApiV4](`{"name": "api", "flows": [` + flow + `]}`)}
}

// remoteSPGAPI is the remote side: the same API as the Automation API GET returns it.
func remoteSPGAPI(flow string) apiv4.DTO {
	GinkgoHelper()
	return apiv4.RemoteDTO(apiv4.DTO{}, parseJSON[sdk.ApiV4State](`{"name": "api", "flows": [`+flow+`]}`))
}
