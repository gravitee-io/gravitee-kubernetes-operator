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
	"encoding/json"
	"net/http"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	nav "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/navigation"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/portallink"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	apimportallink "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/portallink"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
)

// linkAnswer is what APIM answers, on the PUT as on a GET, for myLink: the link with its ids, and the visibility it
// resolved from the link's folder since the resource leaves it unset.
const linkAnswer = `{
	"id": "2b0e7c1a-0000-0000-0000-000000000001", "hrid": "default-my-portal-link",
	"organizationId": "org1", "environmentId": "env1", "portalHrid": "default-my-portal",
	"name": "My Link", "href": "https://example.com", "location": "/projects/alpha", "order": 1,
	"visibility": "PUBLIC"
}`

func myLink() *v1alpha1.PortalLink {
	return &v1alpha1.PortalLink{
		ObjectMeta: metav1.ObjectMeta{Name: "my-portal-link", Namespace: "default"},
		Spec: v1alpha1.PortalLinkSpec{Type: portallink.Type{
			Name:     "My Link",
			Href:     "https://example.com",
			Location: new("/projects/alpha"),
			Order:    new(int32(1)),
			Portal:   &refs.NamespacedName{Name: "my-portal", Namespace: "default"},
		}},
	}
}

func linkDTO(link *v1alpha1.PortalLink) apimportallink.DTO {
	GinkgoHelper()
	dto, err := apimportallink.ToDTO(link)
	Expect(err).ToNot(HaveOccurred())
	return dto
}

// linkOf maps an answer of APIM as StoredRemote maps the stored one.
func linkOf(answer string) apimportallink.DTO {
	GinkgoHelper()
	stored, ok, err := apimportallink.StoredRemote(withStoredAnswer(myLink(), answer), apimportallink.DTO{})
	Expect(err).ToNot(HaveOccurred())
	Expect(ok).To(BeTrue())
	return stored
}

// withStoredAnswer keeps answer in the status of obj as the answer of its last write.
func withStoredAnswer[T core.RemotePayloadAware](obj T, answer string) T {
	GinkgoHelper()
	payload, err := remote.Encode([]byte(answer))
	Expect(err).ToNot(HaveOccurred())
	obj.SetRemotePayload(payload)
	return obj
}

// storedAnswerEdgeCases are the stored payloads StoredRemote has nothing to compare with, or cannot read.
var storedAnswerEdgeCases = []TableEntry{
	Entry("when no answer is stored", "", false),
	Entry("when the answer was stored by another version", "v0:H4sI", false),
	Entry("when the answer was stored before the version prefix", "H4sI", false),
	Entry("when the stored answer cannot be read", "v1:not a payload", true),
}

// sdkClientOf returns a client of a fake Automation API answering answer to every call.
func sdkClientOf(answer string) (*apim.SDKClient, *fakeAutomationAPI) {
	GinkgoHelper()
	fake := newFakeAutomationAPI()
	DeferCleanup(fake.Close)
	fake.response = answer
	client, err := apim.NewSDKClient(context.Background(), managementContext(fake.URL, bearer("token")))
	Expect(err).ToNot(HaveOccurred())
	return client, fake
}

func marshalled(value any) string {
	GinkgoHelper()
	raw, err := json.Marshal(value)
	Expect(err).ToNot(HaveOccurred())
	return string(raw)
}

var _ = Describe("PortalLink stored answer", func() {
	Describe("StoredAnswer", func() {
		It("keeps APIM's answer as received, with no call to APIM after the PUT", func() {
			client, fake := sdkClientOf(linkAnswer)

			resp, err := apimportallink.Upsert(context.Background(), client, linkDTO(myLink()))
			Expect(err).ToNot(HaveOccurred())
			answer, ok := apimportallink.StoredAnswer(resp)

			Expect(ok).To(BeTrue())
			Expect(answer).To(MatchJSON(linkAnswer))
			Expect(fake.lastRequest().Method).To(Equal(http.MethodPut), "no call to APIM after the PUT")
		})

		It("keeps no answer that APIM does not mark as the stored state: an older APIM answers the request back", func() {
			client, fake := sdkClientOf(linkAnswer)
			fake.headers = http.Header{}

			resp, err := apimportallink.Upsert(context.Background(), client, linkDTO(myLink()))
			Expect(err).ToNot(HaveOccurred())
			_, ok := apimportallink.StoredAnswer(resp)

			Expect(ok).To(BeFalse())
		})

		It("has no answer to keep from an upsert that reached no remote", func() {
			_, ok := apimportallink.StoredAnswer(apimportallink.Response{})

			Expect(ok).To(BeFalse())
		})
	})

	Describe("StoredRemote", func() {
		It("maps the stored answer as a fetched remote is mapped, keeping the parent of the resource", func() {
			dto := linkDTO(myLink())

			stored, ok, err := apimportallink.StoredRemote(withStoredAnswer(myLink(), linkAnswer), dto)

			Expect(err).ToNot(HaveOccurred())
			Expect(ok).To(BeTrue())
			Expect(stored.Parent).To(Equal(dto.Parent))
			Expect(marshalled(stored)).To(MatchJSON(`{
				"hrid": "default-my-portal-link", "name": "My Link", "href": "https://example.com",
				"location": "/projects/alpha", "order": 1, "visibility": "PUBLIC"
			}`))
		})

		DescribeTable("has nothing to compare with",
			func(payload string, fails bool) {
				old := myLink()
				old.SetRemotePayload(payload)

				_, ok, err := apimportallink.StoredRemote(old, apimportallink.DTO{})

				Expect(ok).To(BeFalse())
				Expect(err != nil).To(Equal(fails))
			},
			storedAnswerEdgeCases,
		)
	})

	It("maps a resource setting every field as APIM answers it", func() {
		link := myLink()
		link.Spec.Visibility = new(nav.Private)
		answer := strings.Replace(linkAnswer, `"PUBLIC"`, `"PRIVATE"`, 1)

		Expect(marshalled(linkDTO(link).PortalLink)).To(MatchJSON(marshalled(linkOf(answer).PortalLink)))
	})

	Describe("drift against the stored answer", func() {
		compare := func(newer *v1alpha1.PortalLink, remoteAnswer string) plain.Report {
			GinkgoHelper()
			report, err := plain.Compare(linkOf(linkAnswer), linkDTO(newer), linkOf(remoteAnswer))
			Expect(err).ToNot(HaveOccurred())
			return report
		}

		It("refuses an update when the link was renamed in the console", func() {
			report := compare(myLink(), strings.Replace(linkAnswer, `"My Link"`, `"Console"`, 1))

			Expect(report.Drifted()).To(BeTrue())
			Expect(report.String()).To(ContainSubstring("+name: Console"))
		})

		It("admits an update that holds the console change", func() {
			renamed := myLink()
			renamed.Spec.Name = "Console"

			Expect(compare(renamed, strings.Replace(linkAnswer, `"My Link"`, `"Console"`, 1)).Drifted()).To(BeFalse())
		})

		It("admits an update when the console changed a visibility the resource leaves to APIM", func() {
			Expect(compare(myLink(), strings.Replace(linkAnswer, `"PUBLIC"`, `"PRIVATE"`, 1)).Drifted()).To(BeFalse())
		})

		It("refuses an update when the console changed a visibility the resource declares", func() {
			declared := myLink()
			declared.Spec.Visibility = new(nav.Public)

			report := compare(declared, strings.Replace(linkAnswer, `"PUBLIC"`, `"PRIVATE"`, 1))

			Expect(report.Drifted()).To(BeTrue())
			Expect(report.String()).To(ContainSubstring("+visibility: PRIVATE"))
		})
	})
})
