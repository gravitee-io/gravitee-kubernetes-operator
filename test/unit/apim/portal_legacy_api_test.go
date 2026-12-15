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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	documentation "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/docs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/portallink"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/portallisting"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	apimdocs "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/docs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/navigation"
	apimportallink "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/portallink"
	apimportallisting "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/portallisting"
	gerrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
)

const preAutomationAPIID = "4210cd97-0d6b-4a3e-8f4c-5c6f0c1d2e3f"

// preAutomationAPIObjects are what the cluster stub serves for these specs: a management context, an API created
// before the Automation API (an id in its status, no AutomationAPIManaged condition: APIM addresses it by that id,
// it has no hrid), and one created with it.
var preAutomationAPIObjects = map[string]string{
	"/apis/gravitee.io/v1alpha1/namespaces/gravitee/managementcontexts/nav-ctx": objectJSON(navContext()),
	"/apis/gravitee.io/v1alpha1/namespaces/gravitee/apiv4definitions/legacy":    objectJSON(navAPI("legacy", true)),
	"/apis/gravitee.io/v1alpha1/namespaces/gravitee/apiv4definitions/pets":      objectJSON(navAPI("pets", false)),
	"/apis/gravitee.io/v1alpha1/namespaces/gravitee/apiv4definitions/unsynced":  objectJSON(unsyncedNavAPI()),
}

func objectJSON(obj any) string {
	body, err := json.Marshal(obj)
	if err != nil {
		panic(err)
	}
	return string(body)
}

func navAPI(name string, createdBeforeAutomationAPI bool) *v1alpha1.ApiV4Definition {
	api := newAPI(!createdBeforeAutomationAPI)
	api.TypeMeta = metav1.TypeMeta{APIVersion: "gravitee.io/v1alpha1", Kind: "ApiV4Definition"}
	api.Name, api.Namespace = name, "gravitee"
	api.Spec.Context = &refs.NamespacedName{Name: "nav-ctx", Namespace: "gravitee"}
	if createdBeforeAutomationAPI {
		api.Status.ID = preAutomationAPIID
	}
	return api
}

// unsyncedNavAPI is an API whose CR was applied again without status and has not been reconciled since: it may be
// an API created before the Automation API, whose id only its own reconcile re-attaches.
func unsyncedNavAPI() *v1alpha1.ApiV4Definition {
	api := navAPI("unsynced", false)
	api.Status = v1alpha1.ApiV4DefinitionStatus{}
	return api
}

func beingDeleted(meta *metav1.ObjectMeta) {
	now := metav1.Now()
	meta.DeletionTimestamp = &now
	meta.Finalizers = []string{"finalizers.gravitee.io/test"}
}

// expectWaitForAPISync checks that the reconcile stops before sending anything and runs again later.
func expectWaitForAPISync(err error) {
	GinkgoHelper()
	Expect(err).To(MatchError(ContainSubstring("gravitee/unsynced")))
	Expect(gerrors.ShouldRetry(err, false)).To(BeTrue())
}

func navContext() *v1alpha1.ManagementContext {
	mctx := managementContext("http://apim.example.com", bearer("token"))
	mctx.TypeMeta = metav1.TypeMeta{APIVersion: "gravitee.io/v1alpha1", Kind: "ManagementContext"}
	mctx.Name, mctx.Namespace = "nav-ctx", "gravitee"
	return mctx
}

// GKO-3517: a listing, API page or API link names an API created before the Automation API by its id, with a flag,
// since APIM derives the id of any other API from its hrid.
var _ = Describe("Portal navigation of an API created before the Automation API", func() {
	var (
		ctx    context.Context
		fake   *fakeAutomationAPI
		client *apim.SDKClient
	)

	BeforeEach(func() {
		ctx = context.Background()
		fake = newFakeAutomationAPI()
		DeferCleanup(fake.Close)
		var err error
		client, err = apim.NewSDKClient(ctx, managementContext(fake.URL, bearer("token")))
		Expect(err).ToNot(HaveOccurred())
	})

	Describe("PortalListing", func() {
		newListing := func(apis ...string) *v1alpha1.PortalListing {
			listing := &v1alpha1.PortalListing{ObjectMeta: metav1.ObjectMeta{Name: "catalog", Namespace: "gravitee"}}
			listing.Spec.Portal = refs.NamespacedName{Name: "dev"}
			for _, name := range apis {
				listing.Spec.APIs = append(listing.Spec.APIs,
					portallisting.ApiEntry{Ref: refs.NamespacedName{Name: name}, Location: "/alpha"})
			}
			return listing
		}

		It("sends the id of an API created before the Automation API, and the hrid of any other", func() {
			listing := newListing("legacy", "pets", "unknown")
			Expect(apimportallisting.ResolveLegacyAPIs(ctx, listing, "gravitee")).To(Succeed())
			Expect(listing.Spec.APIs[0].Ref).To(Equal(refs.NamespacedName{Name: "legacy"}), "resolving keeps the refs as written")

			dto, err := apimportallisting.ToDTO(listing)
			Expect(err).ToNot(HaveOccurred())
			_, err = apimportallisting.Upsert(ctx, client, dto)
			Expect(err).ToNot(HaveOccurred())

			Expect(fake.lastRequest().Body["apis"]).To(Equal([]any{
				map[string]any{"apiHrid": preAutomationAPIID, "apiHridContainsUUID": true, "location": "/alpha"},
				map[string]any{"apiHrid": "gravitee-pets", "location": "/alpha"},
				map[string]any{"apiHrid": "gravitee-unknown", "location": "/alpha"},
			}))
		})

		It("sends hrids before the APIs are resolved", func() {
			dto, err := apimportallisting.ToDTO(newListing("legacy"))
			Expect(err).ToNot(HaveOccurred())
			Expect(dto.Apis[0].ApiHrid).To(Equal("gravitee-legacy"))
			Expect(dto.Apis[0].ApiHridContainsUUID).To(BeNil())
		})
	})

	Describe("API page", func() {
		newDoc := func(api string) *v1alpha1.Documentation {
			return &v1alpha1.Documentation{
				ObjectMeta: metav1.ObjectMeta{Name: "start", Namespace: "gravitee"},
				Spec: v1alpha1.DocumentationSpec{Type: documentation.Type{
					Name: "Start", PageType: documentation.GraviteeMarkdown, Content: "# Start",
					API: &refs.NamespacedName{Name: api},
				}},
			}
		}

		DescribeTable("is written, read and deleted under the API's id with the flag",
			func(resolve func(context.Context, *v1alpha1.Documentation, string) error) {
				doc := newDoc("legacy")
				Expect(resolve(ctx, doc, "gravitee")).To(Succeed())
				dto, err := apimdocs.ToDTO(doc)
				Expect(err).ToNot(HaveOccurred())
				Expect(dto.Parent).To(Equal(navigation.Parent{ApiHrid: preAutomationAPIID, ApiHridContainsUUID: true}))

				fake.response = portalState(`"hrid": "gravitee-start", "name": "Start", "type": "GRAVITEE_MARKDOWN"`)
				_, err = apimdocs.Upsert(ctx, client, dto)
				Expect(err).ToNot(HaveOccurred())
				expectLegacyAPICall(fake, http.MethodPut, "/apis/"+preAutomationAPIID+"/documentations")

				_, err = apimdocs.GetRemote(ctx, client, dto)
				Expect(err).ToNot(HaveOccurred())
				expectLegacyAPICall(fake, http.MethodGet, "/apis/"+preAutomationAPIID+"/documentations/gravitee-start")

				Expect(apimdocs.Delete(ctx, client, dto)).To(Succeed())
				expectLegacyAPICall(fake, http.MethodDelete, "/apis/"+preAutomationAPIID+"/documentations/gravitee-start")
			},
			Entry("by the reconcile", apimdocs.ResolveRefs),
			Entry("by admission", apimdocs.ResolveLegacyAPI),
		)

		It("waits for the first sync of an API applied again without status", func() {
			expectWaitForAPISync(apimdocs.ResolveRefs(ctx, newDoc("unsynced"), "gravitee"))
		})

		It("is deleted under the API's id with the flag", func() {
			doc := newDoc("legacy")
			beingDeleted(&doc.ObjectMeta)
			Expect(apimdocs.ResolveRefs(ctx, doc, "gravitee")).To(Succeed())
			dto, err := apimdocs.ToDTO(doc)
			Expect(err).ToNot(HaveOccurred())
			Expect(apimdocs.Delete(ctx, client, dto)).To(Succeed())
			expectLegacyAPICall(fake, http.MethodDelete, "/apis/"+preAutomationAPIID+"/documentations/gravitee-start")
		})

		It("is written under the hrid of an API created with the Automation API, without the flag", func() {
			doc := newDoc("pets")
			Expect(apimdocs.ResolveRefs(ctx, doc, "gravitee")).To(Succeed())
			dto, err := apimdocs.ToDTO(doc)
			Expect(err).ToNot(HaveOccurred())

			_, err = apimdocs.DryRun(ctx, client, dto)
			Expect(err).ToNot(HaveOccurred())
			req := fake.lastRequest()
			Expect(req.Path).To(Equal(automationEnvPath + "/apis/gravitee-pets/documentations"))
			Expect(req.Query).ToNot(HaveKey("hridContainsApiUUID"))
		})
	})

	Describe("API link", func() {
		newLink := func(api string) *v1alpha1.PortalLink {
			return &v1alpha1.PortalLink{
				ObjectMeta: metav1.ObjectMeta{Name: "docs", Namespace: "gravitee"},
				Spec: v1alpha1.PortalLinkSpec{Type: portallink.Type{
					Name: "Docs", Href: "https://docs.example.com", API: &refs.NamespacedName{Name: api},
				}},
			}
		}

		DescribeTable("is written, read and deleted under the API's id with the flag",
			func(resolve func(context.Context, *v1alpha1.PortalLink, string) error) {
				link := newLink("legacy")
				Expect(resolve(ctx, link, "gravitee")).To(Succeed())
				dto, err := apimportallink.ToDTO(link)
				Expect(err).ToNot(HaveOccurred())
				Expect(dto.Parent).To(Equal(navigation.Parent{ApiHrid: preAutomationAPIID, ApiHridContainsUUID: true}))

				fake.response = portalState(`"hrid": "gravitee-docs", "name": "Docs", "href": "https://docs.example.com"`)
				_, err = apimportallink.DryRun(ctx, client, dto)
				Expect(err).ToNot(HaveOccurred())
				expectLegacyAPICall(fake, http.MethodPut, "/apis/"+preAutomationAPIID+"/links")

				_, err = apimportallink.GetRemote(ctx, client, dto)
				Expect(err).ToNot(HaveOccurred())
				expectLegacyAPICall(fake, http.MethodGet, "/apis/"+preAutomationAPIID+"/links/gravitee-docs")

				Expect(apimportallink.Delete(ctx, client, dto)).To(Succeed())
				expectLegacyAPICall(fake, http.MethodDelete, "/apis/"+preAutomationAPIID+"/links/gravitee-docs")
			},
			Entry("by the reconcile", apimportallink.ResolveRefs),
			Entry("by admission", apimportallink.ResolveLegacyAPI),
		)

		It("waits for the first sync of an API applied again without status", func() {
			expectWaitForAPISync(apimportallink.ResolveRefs(ctx, newLink("unsynced"), "gravitee"))
		})

		It("is deleted under the API's id with the flag", func() {
			link := newLink("legacy")
			beingDeleted(&link.ObjectMeta)
			Expect(apimportallink.ResolveRefs(ctx, link, "gravitee")).To(Succeed())
			dto, err := apimportallink.ToDTO(link)
			Expect(err).ToNot(HaveOccurred())
			Expect(apimportallink.Delete(ctx, client, dto)).To(Succeed())
			expectLegacyAPICall(fake, http.MethodDelete, "/apis/"+preAutomationAPIID+"/links/gravitee-docs")
		})

		It("is written under the hrid of an API created with the Automation API, without the flag", func() {
			link := newLink("pets")
			Expect(apimportallink.ResolveRefs(ctx, link, "gravitee")).To(Succeed())
			dto, err := apimportallink.ToDTO(link)
			Expect(err).ToNot(HaveOccurred())
			Expect(dto.Parent).To(Equal(navigation.Parent{ApiHrid: "gravitee-pets"}))
		})
	})
})

func expectLegacyAPICall(fake *fakeAutomationAPI, method, path string) {
	GinkgoHelper()
	req := fake.lastRequest()
	Expect(req.Method).To(Equal(method))
	Expect(req.Path).To(Equal(automationEnvPath + path))
	Expect(req.Query.Get("hridContainsApiUUID")).To(Equal("true"))
}
