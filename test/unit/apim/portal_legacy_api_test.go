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
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/base"
	v4 "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/v4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/management"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/portallisting"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/apidefinition"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/service"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
)

const preAutomationAPIID = "4210cd97-0d6b-4a3e-8f4c-5c6f0c1d2e3f"

type navRequest struct {
	method string
	path   string
	query  url.Values
	body   map[string]any
}

// navAPIM answers every call with an empty state and records the last request.
type navAPIM struct {
	mu  sync.Mutex
	req navRequest
}

func (f *navAPIM) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	raw, _ := io.ReadAll(r.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	f.req = navRequest{method: r.Method, path: r.URL.Path, query: r.URL.Query(), body: body}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{}`))
}

func (f *navAPIM) last() navRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.req
}

// navAPI is a v4 API. Created before the Automation API, it has an id in its status and no AutomationAPIManaged
// condition: APIM addresses it by that id, it has no hrid.
func navAPI(name string, createdBeforeAutomationAPI bool) *v1alpha1.ApiV4Definition {
	api := &v1alpha1.ApiV4Definition{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"}}
	api.Spec.V4BaseApi = &v4.V4BaseApi{ApiBase: &base.ApiBase{}}
	if createdBeforeAutomationAPI {
		api.Status.ID = preAutomationAPIID
	} else {
		api.Status.ID = "d1912aa8-3051-3e80-bbd4-c0097781bb97"
		k8s.AddAutomationAPIManagedCondition(api)
	}
	return api
}

func navListing(apis ...string) *v1alpha1.PortalListing {
	listing := &v1alpha1.PortalListing{ObjectMeta: metav1.ObjectMeta{Name: "catalog", Namespace: "default"}}
	listing.Spec.Portal = refs.NamespacedName{Name: "dev"}
	for _, name := range apis {
		listing.Spec.APIs = append(listing.Spec.APIs, portallisting.ApiEntry{Ref: refs.NamespacedName{Name: name}, Location: "/alpha"})
	}
	return listing
}

func expectLegacyCall(fake *navAPIM, method, path string) {
	GinkgoHelper()
	req := fake.last()
	Expect(req.method).To(Equal(method))
	Expect(req.path).To(HaveSuffix(path))
	Expect(req.query.Get("hridContainsApiUUID")).To(Equal("true"))
}

// GKO-3517: a listing, API page or API link names an API created before the Automation API by its id, with a flag,
// since APIM derives the id of any other API from its hrid.
var _ = Describe("Portal navigation of an API created before the Automation API", func() {
	var (
		fake       *navAPIM
		apimClient *apim.APIM
	)

	BeforeEach(func() {
		fake = &navAPIM{}
		server := httptest.NewServer(fake)
		DeferCleanup(server.Close)
		mCtx := &v1alpha1.ManagementContext{
			ObjectMeta: metav1.ObjectMeta{Name: "dev-ctx", Namespace: "default"},
			Spec: v1alpha1.ManagementContextSpec{Context: &management.Context{
				BaseUrl: server.URL, OrgID: "DEFAULT", EnvID: "DEFAULT", Auth: &management.Auth{BearerToken: "token"},
			}},
		}
		var err error
		apimClient, err = apim.FromContext(context.Background(), mCtx, "default")
		Expect(err).ToNot(HaveOccurred())
	})

	It("sends the id of an API created before the Automation API in a listing, and the hrid of any other", func() {
		prtl := &v1alpha1.Portal{ObjectMeta: metav1.ObjectMeta{Name: "dev", Namespace: "default"}}
		_, err := apimClient.Listings.DryRunCreateOrUpdate(navListing("legacy", "pets", "unknown"), prtl,
			navAPI("legacy", true), navAPI("pets", false))
		Expect(err).ToNot(HaveOccurred())

		Expect(fake.last().body["apis"]).To(Equal([]any{
			map[string]any{"apiHrid": preAutomationAPIID, "apiHridContainsUUID": true, "location": "/alpha"},
			map[string]any{"apiHrid": "default-pets", "location": "/alpha"},
			map[string]any{"apiHrid": "default-unknown", "location": "/alpha"},
		}))
	})

	It("maps the entry of an API created before the Automation API to its id", func() {
		dto := service.ToPortalListingDTO(navListing("legacy", "pets"), navAPI("legacy", true), navAPI("pets", false))
		Expect(dto.APIs[0].ApiHrid).To(Equal(preAutomationAPIID))
		Expect(dto.APIs[0].ApiHridContainsUUID).To(BeTrue())
		Expect(dto.APIs[1].ApiHrid).To(Equal("default-pets"))
		Expect(dto.APIs[1].ApiHridContainsUUID).To(BeFalse())
	})

	It("writes, reads and deletes a page of an API created before the Automation API under the API's id", func() {
		doc := &v1alpha1.Documentation{ObjectMeta: metav1.ObjectMeta{Name: "start", Namespace: "default"}}
		parent := service.DocumentationParent{API: navAPI("legacy", true)}

		_, err := apimClient.Documentations.CreateOrUpdate(doc, parent)
		Expect(err).ToNot(HaveOccurred())
		expectLegacyCall(fake, http.MethodPut, "/apis/"+preAutomationAPIID+"/documentations")

		_, err = apimClient.Documentations.GetByHRID(parent, "default-start")
		Expect(err).ToNot(HaveOccurred())
		expectLegacyCall(fake, http.MethodGet, "/apis/"+preAutomationAPIID+"/documentations/default-start")

		Expect(apimClient.Documentations.Delete(doc, parent)).To(Succeed())
		expectLegacyCall(fake, http.MethodDelete, "/apis/"+preAutomationAPIID+"/documentations/default-start")
	})

	It("writes a page of an API created with the Automation API under its hrid, without the flag", func() {
		doc := &v1alpha1.Documentation{ObjectMeta: metav1.ObjectMeta{Name: "start", Namespace: "default"}}
		_, err := apimClient.Documentations.DryRunCreateOrUpdate(doc, service.DocumentationParent{API: navAPI("pets", false)})
		Expect(err).ToNot(HaveOccurred())
		req := fake.last()
		Expect(req.path).To(HaveSuffix("/apis/default-pets/documentations"))
		Expect(req.query).ToNot(HaveKey("hridContainsApiUUID"))
	})

	It("writes, reads and deletes a link of an API created before the Automation API under the API's id", func() {
		link := &v1alpha1.PortalLink{ObjectMeta: metav1.ObjectMeta{Name: "docs", Namespace: "default"}}
		link.Spec.Name, link.Spec.Href = "Docs", "https://docs.example.com"
		parent := service.LinkParent{API: navAPI("legacy", true)}

		_, err := apimClient.Links.DryRunCreateOrUpdate(link, parent)
		Expect(err).ToNot(HaveOccurred())
		expectLegacyCall(fake, http.MethodPut, "/apis/"+preAutomationAPIID+"/links")

		_, err = apimClient.Links.GetByHRID(parent, "default-docs")
		Expect(err).ToNot(HaveOccurred())
		expectLegacyCall(fake, http.MethodGet, "/apis/"+preAutomationAPIID+"/links/default-docs")

		Expect(apimClient.Links.Delete(link, parent)).To(Succeed())
		expectLegacyCall(fake, http.MethodDelete, "/apis/"+preAutomationAPIID+"/links/default-docs")
	})

	It("writes a link of an API created with the Automation API under its hrid, without the flag", func() {
		link := &v1alpha1.PortalLink{ObjectMeta: metav1.ObjectMeta{Name: "docs", Namespace: "default"}}
		_, err := apimClient.Links.CreateOrUpdate(link, service.LinkParent{API: navAPI("pets", false)})
		Expect(err).ToNot(HaveOccurred())
		req := fake.last()
		Expect(req.path).To(HaveSuffix("/apis/default-pets/links"))
		Expect(req.query).ToNot(HaveKey("hridContainsApiUUID"))
	})

	// The CR of an API created before the Automation API, applied again without status, has no id until its own
	// reconcile re-attaches it: a page or link sent by hrid meanwhile would land under an API that does not exist.
	Describe("page or link reconcile", func() {
		It("waits for the first sync of an API applied again without status", func() {
			api := navAPI("unsynced", false)
			api.Status = v1alpha1.ApiV4DefinitionStatus{}
			Expect(apidefinition.CheckAPISynced(api)).To(MatchError(apidefinition.ErrAPINotSynced))
			Expect(apidefinition.CheckAPISynced(api)).To(MatchError(ContainSubstring("default/unsynced")))
		})

		It("goes on once the API has its id or is synced by hrid", func() {
			Expect(apidefinition.CheckAPISynced(navAPI("legacy", true))).To(Succeed())
			Expect(apidefinition.CheckAPISynced(navAPI("pets", false))).To(Succeed())
		})
	})
})
