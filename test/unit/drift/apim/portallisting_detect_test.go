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
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/base"
	v4 "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/v4"
	nav "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/navigation"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/model"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/service"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var _ = Describe("PortalListing Drift detection", func() {

	DescribeTable("equivalent values",
		func(crd, remote any) {
			expectNoDrift(drift.DetectWithNamespace(crd, remote, ""))
		},
		Entry("empty struct",
			model.PortalListingDTO{},
			model.PortalListingDTO{},
		),
		Entry("equal struct",
			completePortalListingDTO(),
			completePortalListingDTO(),
		),
		Entry("equal struct from CRD mapping",
			completePortalListingDTO(),
			*service.ToPortalListingDTO(completePortalListingCRD(), apiCreatedBeforeTheAutomationAPI()),
		),
		Entry("unset visibility equivalent to any remote visibility resolved by APIM",
			model.PortalListingDTO{
				APIs: []model.PortalListingApiEntryDTO{{ApiHrid: "default-api", Location: "/alpha"}},
			},
			model.PortalListingDTO{
				APIs: []model.PortalListingApiEntryDTO{{ApiHrid: "default-api", Location: "/alpha", Visibility: nav.Private}},
			},
		),
	)

	It("detects drift when the CRD declares a visibility and the remote differs", func() {
		crd := model.PortalListingDTO{
			APIs: []model.PortalListingApiEntryDTO{{ApiHrid: "default-api", Location: "/alpha", Visibility: nav.Public}},
		}
		remote := model.PortalListingDTO{
			APIs: []model.PortalListingApiEntryDTO{{ApiHrid: "default-api", Location: "/alpha", Visibility: nav.Private}},
		}
		result := drift.DetectWithNamespace(crd, remote, "")
		Expect(result.DriftDetected()).To(BeTrue())
		Expect(result.String()).To(ContainSubstring(`visibility: PUBLIC != PRIVATE`))
	})

	Describe("All properties regression test", func() {
		It("ensure no new property isn't tested are tested", func() {
			// Only the entry of an API created before the Automation API sets every property
			expectedEquivalentNotHavingAnyZeroValue(preAutomationAPIListingDTO(), preAutomationAPIListingDTO())
		})
	})
})

// completePortalListingDTO lists an API created with the Automation API, named by its hrid, and one created before
// it, named by its id (GKO-3517).
func completePortalListingDTO() model.PortalListingDTO {
	GinkgoHelper()
	dto := loadFixture[model.PortalListingDTO]("portal_listing_dto.json")
	byID := dto.APIs[0]
	byID.ApiHrid, byID.ApiHridContainsUUID = preAutomationAPIID, true
	dto.APIs = append(dto.APIs, byID)
	return dto
}

func preAutomationAPIListingDTO() model.PortalListingDTO {
	GinkgoHelper()
	dto := completePortalListingDTO()
	dto.APIs = dto.APIs[1:]
	return dto
}

const preAutomationAPIID = "4210cd97-0d6b-4a3e-8f4c-5c6f0c1d2e3f"

// apiCreatedBeforeTheAutomationAPI is the API of the CRD fixture's second entry, with an id and no
// AutomationAPIManaged condition.
func apiCreatedBeforeTheAutomationAPI() *v1alpha1.ApiV4Definition {
	api := &v1alpha1.ApiV4Definition{ObjectMeta: metav1.ObjectMeta{Name: "pre-automation-api", Namespace: "default"}}
	api.Spec.V4BaseApi = &v4.V4BaseApi{ApiBase: &base.ApiBase{}}
	api.Status.ID = preAutomationAPIID
	return api
}

func completePortalListingCRD() *v1alpha1.PortalListing {
	GinkgoHelper()
	listing := loadFixture[v1alpha1.PortalListing]("portal_listing_crd.json")
	preAutomationAPI := listing.Spec.APIs[0]
	preAutomationAPI.Ref.Name = "pre-automation-api"
	listing.Spec.APIs = append(listing.Spec.APIs, preAutomationAPI)
	return &listing
}
