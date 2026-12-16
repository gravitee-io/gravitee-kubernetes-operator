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

package apim_test

import (
	"context"
	"net/http"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	nav "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/navigation"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/portallisting"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	apimportallisting "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/portallisting"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
)

const (
	ordersEntry  = `{"apiHrid": "default-orders", "location": "/projects/alpha", "order": 1, "visibility": "PRIVATE"}`
	paymentEntry = `{"apiHrid": "default-payments", "location": "/projects/beta", "order": 2, "visibility": "PUBLIC"}`
	legacyEntry  = `{"apiHrid": "` + preAutomationAPIID + `", "apiHridContainsUUID": true, "location": "/legacy", "order": 3, "visibility": "PUBLIC"}`
)

// listingAnswer is what APIM answers, on the PUT as on a GET, for myListing: the visibility it resolved for the
// entries the resource leaves it unset, and the id of the API created before the Automation API as sent.
func listingAnswer(entries ...string) string {
	return `{
		"id": "7d3a9e2c-0000-0000-0000-000000000001", "hrid": "default-my-listing",
		"organizationId": "org1", "environmentId": "env1", "portalHrid": "default-my-portal",
		"apis": [` + strings.Join(entries, ", ") + `]
	}`
}

var listingAnswerInOrder = listingAnswer(ordersEntry, paymentEntry, legacyEntry)

// myListing lists one API with every field set, one leaving its visibility to APIM, and one created before the
// Automation API.
func myListing() *v1alpha1.PortalListing {
	return &v1alpha1.PortalListing{
		ObjectMeta: metav1.ObjectMeta{Name: "my-listing", Namespace: "default"},
		Spec: v1alpha1.PortalListingSpec{Type: portallisting.Type{
			Portal: refs.NamespacedName{Name: "my-portal"},
			APIs: []portallisting.ApiEntry{
				{Ref: refs.NamespacedName{Name: "orders"}, Location: "/projects/alpha", Order: new(int32(1)), Visibility: new(nav.Private)},
				{Ref: refs.NamespacedName{Name: "payments"}, Location: "/projects/beta", Order: new(int32(2))},
				{Ref: refs.NamespacedName{Name: "pre-automation-api"}, Location: "/legacy", Order: new(int32(3)), Visibility: new(nav.Public)},
			},
		}},
		Resolved: v1alpha1.PortalNavigationResolved{
			LegacyAPIIDs: map[string]string{"default-pre-automation-api": preAutomationAPIID},
		},
	}
}

func listingDTO(listing *v1alpha1.PortalListing) apimportallisting.DTO {
	GinkgoHelper()
	dto, err := apimportallisting.ToDTO(listing)
	Expect(err).ToNot(HaveOccurred())
	return dto
}

func listingOf(answer string) apimportallisting.DTO {
	GinkgoHelper()
	stored, ok, err := apimportallisting.StoredRemote(withStoredAnswer(myListing(), answer), apimportallisting.DTO{})
	Expect(err).ToNot(HaveOccurred())
	Expect(ok).To(BeTrue())
	return stored
}

var _ = Describe("PortalListing stored answer", func() {
	Describe("StoredAnswer", func() {
		It("keeps APIM's answer as received, with no call to APIM after the PUT", func() {
			client, fake := sdkClientOf(listingAnswerInOrder)

			resp, err := apimportallisting.Upsert(context.Background(), client, listingDTO(myListing()))
			Expect(err).ToNot(HaveOccurred())
			answer, ok := apimportallisting.StoredAnswer(resp)

			Expect(ok).To(BeTrue())
			Expect(answer).To(MatchJSON(listingAnswerInOrder))
			Expect(fake.lastRequest().Method).To(Equal(http.MethodPut), "no call to APIM after the PUT")
		})

		It("keeps no answer that APIM does not mark as the stored state: an older APIM answers the request back", func() {
			client, fake := sdkClientOf(listingAnswerInOrder)
			fake.headers = http.Header{}

			resp, err := apimportallisting.Upsert(context.Background(), client, listingDTO(myListing()))
			Expect(err).ToNot(HaveOccurred())
			_, ok := apimportallisting.StoredAnswer(resp)

			Expect(ok).To(BeFalse())
		})

		It("has no answer to keep from an upsert that reached no remote", func() {
			_, ok := apimportallisting.StoredAnswer(apimportallisting.Response{})

			Expect(ok).To(BeFalse())
		})
	})

	Describe("StoredRemote", func() {
		It("keeps the portal of the resource, which the answer does not send", func() {
			dto := listingDTO(myListing())

			stored, ok, err := apimportallisting.StoredRemote(withStoredAnswer(myListing(), listingAnswerInOrder), dto)

			Expect(err).ToNot(HaveOccurred())
			Expect(ok).To(BeTrue())
			Expect(stored.PortalHrid).To(Equal(dto.PortalHrid))
		})

		DescribeTable("has nothing to compare with",
			func(payload string, fails bool) {
				old := myListing()
				old.SetRemotePayload(payload)

				_, ok, err := apimportallisting.StoredRemote(old, apimportallisting.DTO{})

				Expect(ok).To(BeFalse())
				Expect(err != nil).To(Equal(fails))
			},
			storedAnswerEdgeCases,
		)
	})

	It("maps a resource setting every field as APIM answers it", func() {
		listing := myListing()
		listing.Spec.APIs[1].Visibility = new(nav.Public)

		Expect(marshalled(listingDTO(listing).PortalListing)).To(MatchJSON(marshalled(listingOf(listingAnswerInOrder).PortalListing)))
	})

	Describe("drift against the stored answer", func() {
		compare := func(newer *v1alpha1.PortalListing, remoteAnswer string) plain.Report {
			GinkgoHelper()
			report, err := plain.Compare(
				listingOf(listingAnswerInOrder), listingDTO(newer), listingOf(remoteAnswer), apimportallisting.DriftKeys...,
			)
			Expect(err).ToNot(HaveOccurred())
			return report
		}

		It("admits an update when APIM answers the listed APIs in another order", func() {
			Expect(compare(myListing(), listingAnswer(legacyEntry, paymentEntry, ordersEntry)).Drifted()).To(BeFalse())
		})

		It("refuses an update when the console changed a visibility the resource declares, naming the API", func() {
			public := strings.Replace(ordersEntry, `"PRIVATE"`, `"PUBLIC"`, 1)

			report := compare(myListing(), listingAnswer(paymentEntry, public, legacyEntry))

			Expect(report.Drifted()).To(BeTrue())
			Expect(report.String()).To(ContainSubstring("apis[default-orders].visibility"))
		})

		It("admits an update when the console changed a visibility the resource leaves to APIM", func() {
			private := strings.Replace(paymentEntry, `"PUBLIC"`, `"PRIVATE"`, 1)

			Expect(compare(myListing(), listingAnswer(ordersEntry, private, legacyEntry)).Drifted()).To(BeFalse())
		})

		It("refuses an update when an API was listed in the console", func() {
			added := `{"apiHrid": "default-console", "location": "/console", "visibility": "PUBLIC"}`

			report := compare(myListing(), listingAnswer(ordersEntry, paymentEntry, legacyEntry, added))

			Expect(report.Drifted()).To(BeTrue())
			Expect(report.String()).To(ContainSubstring("apis[default-console]"))
		})
	})
})
