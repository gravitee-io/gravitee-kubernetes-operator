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

package apidefinition_test

import (
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/base"
	v4 "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/v4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/management"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/model"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/hrid"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var _ = Describe("PopulateIDs", func() {
	legacyAPI := func(plans *map[string]*v4.Plan, pages *map[string]*v4.Page) *v1alpha1.ApiV4Definition {
		return &v1alpha1.ApiV4Definition{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-api",
				Namespace: "default",
			},
			Spec: v1alpha1.ApiV4DefinitionSpec{
				Api: v4.Api{
					V4BaseApi: &v4.V4BaseApi{
						ApiBase: &base.ApiBase{Name: "Test API", Version: "1.0"},
					},
					Plans: plans,
					Pages: pages,
				},
			},
			Status: v1alpha1.ApiV4DefinitionStatus{
				Status: base.Status{
					ApiStatus: base.ApiStatus{
						ID: "existing-uuid",
					},
					Plans: map[string]string{
						"api-key":    "plan-uuid-1",
						"My Plan.v1": "plan-uuid-2",
					},
				},
			},
		}
	}

	DescribeTable("sets HRID on plans in legacy path",
		func(key string, expectedHRID string) {
			plans := map[string]*v4.Plan{
				key: {Plan: &base.Plan{}, Name: "Test Plan"},
			}
			api := legacyAPI(&plans, nil)
			api.Status.Plans = map[string]string{key: "plan-uuid"}

			api.PopulateIDs(nil, false)

			Expect(api.Spec.Plans).NotTo(BeNil())
			plan, ok := (*api.Spec.Plans)[key]
			Expect(ok).To(BeTrue(), "plan key %q should exist in result", key)
			Expect(plan.HRID).To(Equal(expectedHRID))
			Expect(plan.HRID).To(Equal(hrid.NameToValidHRID(key)))
		},
		Entry("simple key", "api-key", "api-key"),
		Entry("key with spaces and dots", "My Plan.v1", "My-Plan-v1"),
	)

	DescribeTable("sets HRID on pages in legacy path",
		func(key string, expectedHRID string) {
			pages := map[string]*v4.Page{
				key: {Page: &base.Page{Name: "Test Page", Type: "MARKDOWN"}},
			}
			api := legacyAPI(nil, &pages)

			api.PopulateIDs(nil, false)

			Expect(api.Spec.Pages).NotTo(BeNil())
			page, ok := (*api.Spec.Pages)[key]
			Expect(ok).To(BeTrue(), "page key %q should exist in result", key)
			Expect(page.HRID).To(Equal(expectedHRID))
			Expect(page.HRID).To(Equal(hrid.NameToValidHRID(key)))
		},
		Entry("simple key", "getting-started", "getting-started"),
		Entry("key with spaces and dots", "My Page.v1", "My-Page-v1"),
	)

	It("sends the page parent and the plan general conditions by page HRID in legacy path", func() {
		folder, terms := "Docs Folder.v1", "Terms.v1"
		pages := map[string]*v4.Page{
			folder:  {Page: &base.Page{Name: "docs", Type: "FOLDER"}},
			"guide": {Page: &base.Page{Name: "guide", Type: "MARKDOWN", Parent: &folder}},
			terms:   {Page: &base.Page{Name: "terms", Type: "MARKDOWN"}},
		}
		plans := map[string]*v4.Plan{
			"api-key": {Plan: &base.Plan{}, Name: "API key plan", GeneralConditions: &terms},
		}
		api := legacyAPI(&plans, &pages)

		api.PopulateIDs(&management.Context{}, false)

		folderHRID, termsHRID := (*api.Spec.Pages)[folder].HRID, (*api.Spec.Pages)[terms].HRID
		Expect(folderHRID).To(Equal("Docs-Folder-v1"))
		Expect((*api.Spec.Pages)["guide"].ParentHRID).To(HaveValue(Equal(folderHRID)))
		Expect((*api.Spec.Pages)["guide"].ParentID).ToNot(BeNil(), "the parent id 4.11 sent is kept")
		Expect((*api.Spec.Plans)["api-key"].GeneralConditionsHRID).To(HaveValue(Equal(termsHRID)))

		dto := model.ToAPIV4DTO(&api.Spec.Api)
		Expect(dto.Pages).To(ContainElement(And(
			HaveField("HRID", "guide"),
			HaveField("ParentHRID", HaveValue(Equal(folderHRID))),
		)))
		Expect(dto.Plans).To(ContainElement(HaveField("GeneralConditionsHRID", HaveValue(Equal(termsHRID)))))
	})

	// Without spec.id, a plan id comes from status.plans, never from the spec.
	DescribeTable("sends the status plan id in HRID mode with a management context",
		func(key string, statusPlans map[string]string, automationAPIManaged bool, expectedID string) {
			plans := map[string]*v4.Plan{
				key: {Plan: &base.Plan{ID: "X"}, Name: "Test Plan"},
			}
			api := legacyAPI(&plans, nil)
			api.Status = v1alpha1.ApiV4DefinitionStatus{}
			api.Status.Plans = statusPlans
			if automationAPIManaged {
				api.Status.ID = "existing-uuid"
				k8s.AddAutomationAPIManagedCondition(api)
			}

			api.PopulateIDs(&management.Context{}, k8s.IsAutomationAPIManaged(api))

			Expect(api.Spec.ID).To(BeEmpty())
			Expect(api.Spec.Plans).NotTo(BeNil())
			plan, ok := (*api.Spec.Plans)[key]
			Expect(ok).To(BeTrue())
			Expect(plan.HRID).To(Equal(hrid.NameToValidHRID(key)))
			Expect(plan.ID).To(Equal(expectedID))
			Expect(plans[key].ID).To(Equal("X"), "the CR spec itself is not modified")
		},
		Entry("status id differs from the spec id", "k", map[string]string{"k": "S"}, false, "S"),
		Entry("status id differs from the spec id, AutomationAPIManaged",
			"k", map[string]string{"k": "S"}, true, "S"),
		Entry("status keyed by the plan HRID for a key with spaces and dots",
			"My Plan.v1", map[string]string{"My-Plan-v1": "S"}, false, "S"),
		Entry("no status entry for the plan", "k", map[string]string{"other": "S"}, false, ""),
		Entry("no status plans, AutomationAPIManaged", "k", nil, true, ""),
	)

	// GKO-3503. The status plan ids belong to the organization and environment of the last sync: APIM refuses
	// them anywhere else, and generates its own when none is sent.
	DescribeTable("sends the status plan id to the environment of the last sync only",
		func(contextOrg, contextEnv, statusOrg, statusEnv string, expectedID string) {
			plans := map[string]*v4.Plan{
				"k": {Plan: &base.Plan{ID: "X"}, Name: "Test Plan"},
			}
			api := legacyAPI(&plans, nil)
			api.Status = v1alpha1.ApiV4DefinitionStatus{}
			api.Status.OrgID, api.Status.EnvID = statusOrg, statusEnv
			api.Status.ID = "existing-uuid"
			api.Status.Plans = map[string]string{"k": "S"}
			k8s.AddAutomationAPIManagedCondition(api)

			api.PopulateIDs(&management.Context{OrgID: contextOrg, EnvID: contextEnv}, k8s.IsAutomationAPIManaged(api))

			Expect((*api.Spec.Plans)["k"].HRID).To(Equal("k"))
			Expect((*api.Spec.Plans)["k"].ID).To(Equal(expectedID))
		},
		Entry("same organization and environment", "org1", "env1", "org1", "env1", "S"),
		Entry("another environment", "org1", "env2", "org1", "env1", ""),
		Entry("another organization", "org2", "env1", "org1", "env1", ""),
		Entry("empty context org and env read as DEFAULT", "", "", "DEFAULT", "DEFAULT", "S"),
		Entry("empty context env against another environment", "DEFAULT", "", "DEFAULT", "env1", ""),
		Entry("a status without environment, never synced", "org1", "env1", "", "", "S"),
	)

	It("keeps a plan without base fields in HRID mode with a management context", func() {
		plans := map[string]*v4.Plan{
			"k": {Name: "Test Plan"},
		}
		api := legacyAPI(&plans, nil)
		api.Status = v1alpha1.ApiV4DefinitionStatus{}

		api.PopulateIDs(&management.Context{}, k8s.IsAutomationAPIManaged(api))

		Expect((*api.Spec.Plans)["k"].HRID).To(Equal("k"))
	})

	It("keeps the spec plan and page ids in HRID mode when spec.id is set", func() {
		plans := map[string]*v4.Plan{
			"k": {Plan: &base.Plan{ID: "X"}, Name: "Test Plan"},
		}
		pages := map[string]*v4.Page{
			"doc": {Page: &base.Page{ID: "P", Name: "doc"}},
		}
		api := legacyAPI(&plans, &pages)
		api.Status = v1alpha1.ApiV4DefinitionStatus{}
		api.Status.Plans = map[string]string{"k": "S"}
		api.Spec.ID = "exported-uuid"
		k8s.AddAutomationAPIManagedCondition(api)

		api.PopulateIDs(&management.Context{}, k8s.IsAutomationAPIManaged(api))

		Expect(api.Spec.ID).To(Equal("exported-uuid"))
		Expect((*api.Spec.Plans)["k"].ID).To(Equal("X"))
		Expect((*api.Spec.Pages)["doc"].ID).To(Equal("P"))
	})

	// GKO-3434. With spec.id set (an export, or a migrated V2 API), the operator sends the API by UUID and
	// APIM matches plans by id only: a plan id it does not know replaces the existing plan and closes its
	// subscriptions. So the plan id sent is status.plans[key], else the spec plan id, else a generated one.
	DescribeTable("chooses the plan id when spec.id is set",
		func(specPlanID string, statusPlans map[string]string, expectedID string) {
			plans := map[string]*v4.Plan{
				"k": {Plan: &base.Plan{ID: specPlanID}, Name: "Test Plan"},
			}
			api := legacyAPI(&plans, nil)
			api.Spec.ID = "exported-api-uuid"
			api.Status = v1alpha1.ApiV4DefinitionStatus{}
			api.Status.Plans = statusPlans

			api.PopulateIDs(&management.Context{}, k8s.IsAutomationAPIManaged(api))

			Expect((*api.Spec.Plans)["k"].HRID).To(Equal("k"))
			Expect((*api.Spec.Plans)["k"].ID).To(Equal(expectedID))
		},
		Entry("first apply: the spec plan id is kept", "X", nil, "X"),
		Entry("later applies: the status plan id wins", "X", map[string]string{"k": "S"}, "S"),
		Entry("no plan id anywhere: an id is generated",
			"", nil, uuid.FromStrings("exported-api-uuid", "k")),
	)

	// Without a management context, the API id is derived from its HRID and plans follow the spec.id rule.
	DescribeTable("chooses the plan id without a management context",
		func(specPlanID string, statusPlans map[string]string, expectedID string) {
			plans := map[string]*v4.Plan{
				"k": {Plan: &base.Plan{ID: specPlanID}, Name: "Test Plan"},
			}
			api := legacyAPI(&plans, nil)
			api.Status = v1alpha1.ApiV4DefinitionStatus{}
			api.Status.Plans = statusPlans

			api.PopulateIDs(nil, false)

			apiID := uuid.FromStrings(api.GetNamespacedName().HRID())
			Expect(api.Spec.ID).To(Equal(apiID))
			if expectedID == "" {
				expectedID = uuid.FromStrings(apiID, "k")
			}
			Expect((*api.Spec.Plans)["k"].ID).To(Equal(expectedID))
		},
		Entry("the spec plan id is kept", "X", nil, "X"),
		Entry("the status plan id wins", "X", map[string]string{"k": "S"}, "S"),
		Entry("no plan id anywhere: an id is generated from the API id", "", nil, ""),
	)
})
