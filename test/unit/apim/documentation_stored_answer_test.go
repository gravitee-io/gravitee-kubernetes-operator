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

	documentation "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/docs"
	nav "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/navigation"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	apimdocs "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/docs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
)

// pageAnswer is what APIM answers, on the PUT as on a GET, for myPage: the area it stores for a page that leaves it
// unset, and the visibility it resolved from the page's folder.
const pageAnswer = `{
	"id": "9e4b0f3d-0000-0000-0000-000000000001", "hrid": "default-getting-started",
	"organizationId": "org1", "environmentId": "env1", "portalHrid": "default-my-portal",
	"name": "Getting Started", "type": "GRAVITEE_MARKDOWN",
	"content": "# Getting Started\n\nWelcome to the developer portal.",
	"location": "/projects/alpha", "order": 1, "area": "TOP_NAVBAR", "visibility": "PUBLIC"
}`

func myPage() *v1alpha1.Documentation {
	return &v1alpha1.Documentation{
		ObjectMeta: metav1.ObjectMeta{Name: "getting-started", Namespace: "default"},
		Spec: v1alpha1.DocumentationSpec{Type: documentation.Type{
			Name:     "Getting Started",
			PageType: documentation.GraviteeMarkdown,
			Content:  "# Getting Started\n\nWelcome to the developer portal.",
			Location: new("/projects/alpha"),
			Order:    new(int32(1)),
			Portal:   &refs.NamespacedName{Name: "my-portal"},
		}},
	}
}

func pageDTO(page *v1alpha1.Documentation) apimdocs.DTO {
	GinkgoHelper()
	dto, err := apimdocs.ToDTO(page)
	Expect(err).ToNot(HaveOccurred())
	return dto
}

func pageOf(answer string) apimdocs.DTO {
	GinkgoHelper()
	stored, ok, err := apimdocs.StoredRemote(withStoredAnswer(myPage(), answer), apimdocs.DTO{})
	Expect(err).ToNot(HaveOccurred())
	Expect(ok).To(BeTrue())
	return stored
}

var _ = Describe("Documentation stored answer", func() {
	Describe("StoredAnswer", func() {
		It("keeps APIM's answer as received, with no call to APIM after the PUT", func() {
			client, fake := sdkClientOf(pageAnswer)

			resp, err := apimdocs.Upsert(context.Background(), client, pageDTO(myPage()))
			Expect(err).ToNot(HaveOccurred())
			answer, ok := apimdocs.StoredAnswer(resp)

			Expect(ok).To(BeTrue())
			Expect(answer).To(MatchJSON(pageAnswer))
			Expect(fake.lastRequest().Method).To(Equal(http.MethodPut), "no call to APIM after the PUT")
		})

		It("keeps no answer that APIM does not mark as the stored state: an older APIM answers the request back", func() {
			client, fake := sdkClientOf(pageAnswer)
			fake.headers = http.Header{}

			resp, err := apimdocs.Upsert(context.Background(), client, pageDTO(myPage()))
			Expect(err).ToNot(HaveOccurred())
			_, ok := apimdocs.StoredAnswer(resp)

			Expect(ok).To(BeFalse())
		})

		It("has no answer to keep from an upsert that reached no remote", func() {
			_, ok := apimdocs.StoredAnswer(apimdocs.Response{})

			Expect(ok).To(BeFalse())
		})
	})

	Describe("StoredRemote", func() {
		It("keeps the parent of the resource, which the answer does not send", func() {
			dto := pageDTO(myPage())

			stored, ok, err := apimdocs.StoredRemote(withStoredAnswer(myPage(), pageAnswer), dto)

			Expect(err).ToNot(HaveOccurred())
			Expect(ok).To(BeTrue())
			Expect(stored.Parent).To(Equal(dto.Parent))
		})

		DescribeTable("has nothing to compare with",
			func(payload string, fails bool) {
				old := myPage()
				old.SetRemotePayload(payload)

				_, ok, err := apimdocs.StoredRemote(old, apimdocs.DTO{})

				Expect(ok).To(BeFalse())
				Expect(err != nil).To(Equal(fails))
			},
			storedAnswerEdgeCases,
		)
	})

	It("maps a resource setting every field as APIM answers it", func() {
		page := myPage()
		page.Spec.Area = new(documentation.Homepage)
		page.Spec.Visibility = new(nav.Private)
		answer := strings.NewReplacer(`"TOP_NAVBAR"`, `"HOMEPAGE"`, `"PUBLIC"`, `"PRIVATE"`).Replace(pageAnswer)

		Expect(marshalled(pageDTO(page).Documentation)).To(MatchJSON(marshalled(pageOf(answer).Documentation)))
	})

	Describe("drift against the stored answer", func() {
		compare := func(newer *v1alpha1.Documentation, remoteAnswer string) plain.Report {
			GinkgoHelper()
			stored, newDTO, remoteDTO := apimdocs.DriftSpecs(pageOf(pageAnswer), pageDTO(newer), pageOf(remoteAnswer), "default")
			report, err := plain.Compare(stored, newDTO, remoteDTO)
			Expect(err).ToNot(HaveOccurred())
			return report
		}

		It("refuses an update when the page was moved to the homepage in the console, the resource leaving the area unset", func() {
			report := compare(myPage(), strings.Replace(pageAnswer, `"TOP_NAVBAR"`, `"HOMEPAGE"`, 1))

			Expect(report.Drifted()).To(BeTrue())
			Expect(report.String()).To(ContainSubstring("+area: HOMEPAGE"))
		})

		It("admits an update that moves the page to the homepage too", func() {
			homepage := myPage()
			homepage.Spec.Area = new(documentation.Homepage)

			Expect(compare(homepage, strings.Replace(pageAnswer, `"TOP_NAVBAR"`, `"HOMEPAGE"`, 1)).Drifted()).To(BeFalse())
		})

		It("refuses an update when the content was changed in the console", func() {
			report := compare(myPage(), strings.Replace(pageAnswer, "Welcome to", "Hello from", 1))

			Expect(report.Drifted()).To(BeTrue())
			Expect(report.String()).To(ContainSubstring("content"))
		})

		It("admits an update when the console changed a visibility the resource leaves to APIM", func() {
			Expect(compare(myPage(), strings.Replace(pageAnswer, `"PUBLIC"`, `"PRIVATE"`, 1)).Drifted()).To(BeFalse())
		})

		It("refuses an update when the console changed a visibility the resource declares", func() {
			declared := myPage()
			declared.Spec.Visibility = new(nav.Public)

			report := compare(declared, strings.Replace(pageAnswer, `"PUBLIC"`, `"PRIVATE"`, 1))

			Expect(report.Drifted()).To(BeTrue())
			Expect(report.String()).To(ContainSubstring("+visibility: PRIVATE"))
		})

		It("refuses an update when the console changed the order of a page that declares it", func() {
			report := compare(myPage(), strings.Replace(pageAnswer, `"order": 1`, `"order": 4`, 1))

			Expect(report.Drifted()).To(BeTrue())
			Expect(report.String()).To(ContainSubstring("+order: 4"))
		})
	})
})
