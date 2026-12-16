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

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/portaltheme"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	apimportaltheme "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/portaltheme"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
)

// themeAnswer is what APIM answers, on the PUT as on a GET, for myTheme.
const themeAnswer = `{
	"id": "5c2f8d1b-0000-0000-0000-000000000001", "hrid": "default-my-theme",
	"organizationId": "org1", "environmentId": "env1",
	"name": "My Theme",
	"definition": {
		"customCss": ".drift { outline: 1px solid #123456; }",
		"font": {"fontFamily": "\"Inter\", sans-serif"},
		"color": {
			"primary": "#123456", "secondary": "#654321", "tertiary": "#abcdef", "error": "#ff0000",
			"background": {"page": "#ffffff", "card": "#f4f4f4"}
		}
	},
	"logo": "data:image/svg+xml;base64,AAA=", "optionalLogo": "data:image/svg+xml;base64,BBB=",
	"favicon": "data:image/svg+xml;base64,CCC=", "backgroundImage": "data:image/svg+xml;base64,DDD="
}`

// myTheme sets every field of a theme.
func myTheme() *v1alpha1.PortalTheme {
	return &v1alpha1.PortalTheme{
		ObjectMeta: metav1.ObjectMeta{Name: "my-theme", Namespace: "default"},
		Spec: v1alpha1.PortalThemeSpec{
			Context: &refs.NamespacedName{Name: "dev-ctx"},
			Type: portaltheme.Type{
				Name: "My Theme",
				Definition: portaltheme.Definition{
					CustomCss: new(".drift { outline: 1px solid #123456; }"),
					Font:      &portaltheme.Font{FontFamily: new(`"Inter", sans-serif`)},
					Color: &portaltheme.Color{
						Primary:    new("#123456"),
						Secondary:  new("#654321"),
						Tertiary:   new("#abcdef"),
						Error:      new("#ff0000"),
						Background: &portaltheme.Background{Page: new("#ffffff"), Card: new("#f4f4f4")},
					},
				},
				Logo:            new("data:image/svg+xml;base64,AAA="),
				OptionalLogo:    new("data:image/svg+xml;base64,BBB="),
				Favicon:         new("data:image/svg+xml;base64,CCC="),
				BackgroundImage: new("data:image/svg+xml;base64,DDD="),
			},
		},
	}
}

func themeDTO(thm *v1alpha1.PortalTheme) sdk.PortalTheme {
	GinkgoHelper()
	dto, err := apimportaltheme.ToDTO(thm)
	Expect(err).ToNot(HaveOccurred())
	return dto
}

func themeOf(answer string) sdk.PortalTheme {
	GinkgoHelper()
	stored, ok, err := apimportaltheme.StoredRemote(withStoredAnswer(myTheme(), answer), sdk.PortalTheme{})
	Expect(err).ToNot(HaveOccurred())
	Expect(ok).To(BeTrue())
	return stored
}

var _ = Describe("PortalTheme stored answer", func() {
	Describe("StoredAnswer", func() {
		It("keeps APIM's answer as received, with no call to APIM after the PUT", func() {
			client, fake := sdkClientOf(themeAnswer)

			resp, err := apimportaltheme.Upsert(context.Background(), client, themeDTO(myTheme()))
			Expect(err).ToNot(HaveOccurred())
			answer, ok := apimportaltheme.StoredAnswer(resp)

			Expect(ok).To(BeTrue())
			Expect(answer).To(MatchJSON(themeAnswer))
			Expect(fake.lastRequest().Method).To(Equal(http.MethodPut), "no call to APIM after the PUT")
		})

		It("keeps no answer that APIM does not mark as the stored state: an older APIM answers the request back", func() {
			client, fake := sdkClientOf(themeAnswer)
			fake.headers = http.Header{}

			resp, err := apimportaltheme.Upsert(context.Background(), client, themeDTO(myTheme()))
			Expect(err).ToNot(HaveOccurred())
			_, ok := apimportaltheme.StoredAnswer(resp)

			Expect(ok).To(BeFalse())
		})

		It("has no answer to keep from an upsert that reached no remote", func() {
			_, ok := apimportaltheme.StoredAnswer(apimportaltheme.Response{})

			Expect(ok).To(BeFalse())
		})
	})

	Describe("StoredRemote", func() {
		DescribeTable("has nothing to compare with",
			func(payload string, fails bool) {
				old := myTheme()
				old.SetRemotePayload(payload)

				_, ok, err := apimportaltheme.StoredRemote(old, sdk.PortalTheme{})

				Expect(ok).To(BeFalse())
				Expect(err != nil).To(Equal(fails))
			},
			storedAnswerEdgeCases,
		)
	})

	It("maps a resource setting every field as APIM answers it", func() {
		Expect(marshalled(themeDTO(myTheme()))).To(MatchJSON(marshalled(themeOf(themeAnswer))))
	})

	Describe("drift against the stored answer", func() {
		compare := func(newer *v1alpha1.PortalTheme, remoteAnswer string) plain.Report {
			GinkgoHelper()
			report, err := plain.Compare(themeOf(themeAnswer), themeDTO(newer), themeOf(remoteAnswer))
			Expect(err).ToNot(HaveOccurred())
			return report
		}

		It("refuses an update when a color was changed in the console", func() {
			report := compare(myTheme(), strings.Replace(themeAnswer, `"primary": "#123456"`, `"primary": "#000000"`, 1))

			Expect(report.Drifted()).To(BeTrue())
			Expect(report.String()).To(ContainSubstring("definition.color.primary"))
		})

		It("admits an update when the console set a field the resource leaves to APIM", func() {
			withoutFont := myTheme()
			withoutFont.Spec.Definition.Font = nil

			changed := strings.Replace(themeAnswer, `"fontFamily": "\"Inter\", sans-serif"`, `"fontFamily": "Roboto"`, 1)

			Expect(compare(withoutFont, changed).Drifted()).To(BeFalse())
		})
	})
})
