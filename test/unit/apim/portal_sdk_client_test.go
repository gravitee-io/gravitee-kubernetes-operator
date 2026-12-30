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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/portal"
	documentation "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/docs"
	nav "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/navigation"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/portallink"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/portallisting"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/portaltheme"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	apimportal "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/portal"
	apimdocs "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/docs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/navigation"
	apimportallink "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/portallink"
	apimportallisting "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/portallisting"
	apimportaltheme "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/portaltheme"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
)

const automationEnvPath = "/automation/organizations/org1/environments/env1"

// portalState is a state the fake Automation API answers for any portal navigation resource: the ids,
// one finding of each severity, and the fields the payload declares.
func portalState(fields string) string {
	return `{"id": "7a1c", "organizationId": "DEFAULT", "environmentId": "DEV",
		"errors": {"severe": ["severe one"], "warning": ["warning one"]}, ` + fields + `}`
}

var _ = Describe("Portal navigation SDK packages", func() {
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

	Describe("PortalTheme", func() {
		newTheme := func() *v1alpha1.PortalTheme {
			return &v1alpha1.PortalTheme{
				ObjectMeta: metav1.ObjectMeta{Name: "brand", Namespace: "default"},
				Spec: v1alpha1.PortalThemeSpec{Type: portaltheme.Type{
					Name:       "Brand",
					Definition: portaltheme.Definition{CustomCss: new(".a {}")},
				}},
			}
		}
		toDTO := func(thm *v1alpha1.PortalTheme) sdk.PortalTheme {
			GinkgoHelper()
			dto, err := apimportaltheme.ToDTO(thm)
			Expect(err).ToNot(HaveOccurred())
			return dto
		}

		BeforeEach(func() {
			fake.response = portalState(`"hrid": "default-brand", "name": "Brand",
				"definition": {"customCss": ".a {}"}`)
		})

		It("upserts by HRID and copies the ids into the status", func() {
			thm := newTheme()
			resp, err := apimportaltheme.Upsert(ctx, client, toDTO(thm))
			Expect(err).ToNot(HaveOccurred())
			req := fake.lastRequest()
			Expect(req.Method).To(Equal(http.MethodPut))
			Expect(req.Path).To(Equal(automationEnvPath + "/portal-themes"))
			Expect(req.Query.Get("dryRun")).To(Equal("false"))
			Expect(req.Body).To(HaveKeyWithValue("hrid", "default-brand"))

			Expect(apimportaltheme.UpdateStatus(ctx, thm, resp)).To(Succeed())
			Expect(thm.Status.ID).To(Equal("7a1c"))
			Expect(thm.Status.OrgID).To(Equal("DEFAULT"))
			Expect(thm.Status.EnvID).To(Equal("DEV"))
			Expect(k8s.IsAutomationAPIManaged(thm)).To(BeTrue())
		})

		It("returns the dry run findings", func() {
			errs, err := apimportaltheme.DryRun(ctx, client, toDTO(newTheme()))
			Expect(err).ToNot(HaveOccurred())
			Expect(fake.lastRequest().Query.Get("dryRun")).To(Equal("true"))
			Expect(errs.Severe).To(ConsistOf(MatchError("severe one")))
			Expect(errs.Warning).To(ConsistOf(MatchError("warning one")))
		})

		It("gets the remote as the payload a PUT sends", func() {
			dto := toDTO(newTheme())
			remote, err := apimportaltheme.GetRemote(ctx, client, dto)
			Expect(err).ToNot(HaveOccurred())
			Expect(fake.lastRequest().Path).To(Equal(automationEnvPath + "/portal-themes/default-brand"))
			Expect(remote).To(Equal(dto))
		})

		It("reports a theme missing in APIM as not found, and deletes one already gone", func() {
			fake.status = http.StatusNotFound
			dto := toDTO(newTheme())

			_, err := apimportaltheme.GetRemote(ctx, client, dto)
			Expect(errors.IsNotFound(err)).To(BeTrue())

			Expect(apimportaltheme.Delete(ctx, client, dto)).To(Succeed())
			req := fake.lastRequest()
			Expect(req.Method).To(Equal(http.MethodDelete))
			Expect(req.Path).To(Equal(automationEnvPath + "/portal-themes/default-brand"))
		})
	})
	Describe("Portal", func() {
		newPortal := func(theme *refs.NamespacedName) *v1alpha1.Portal {
			return &v1alpha1.Portal{
				ObjectMeta: metav1.ObjectMeta{Name: "dev", Namespace: "default"},
				Spec: v1alpha1.PortalSpec{
					Type: portal.Type{
						Name: "Dev",
						Structure: &portal.NavigationStructure{TopNavbar: []*portal.NavigationEntry{
							{Path: "/alpha"},
						}},
					},
					Theme: theme,
				},
			}
		}
		toDTO := func(prtl *v1alpha1.Portal) sdk.Portal {
			GinkgoHelper()
			dto, err := apimportal.ToDTO(prtl)
			Expect(err).ToNot(HaveOccurred())
			return dto
		}

		BeforeEach(func() {
			fake.response = portalState(`"hrid": "default-dev", "name": "Dev",
				"structure": {"topNavbar": [{"path": "/alpha"}]}`)
		})

		It("upserts by HRID with the theme HRID, and copies the ids into the status", func() {
			prtl := newPortal(&refs.NamespacedName{Name: "brand"})
			resp, err := apimportal.Upsert(ctx, client, toDTO(prtl))
			Expect(err).ToNot(HaveOccurred())
			req := fake.lastRequest()
			Expect(req.Method).To(Equal(http.MethodPut))
			Expect(req.Path).To(Equal(automationEnvPath + "/portals"))
			Expect(req.Query.Get("dryRun")).To(Equal("false"))
			Expect(req.Body).To(HaveKeyWithValue("hrid", "default-dev"))
			Expect(req.Body).To(HaveKeyWithValue("activeThemeHrid", "default-brand"))

			Expect(apimportal.UpdateStatus(ctx, prtl, resp)).To(Succeed())
			Expect(prtl.Status.ID).To(Equal("7a1c"))
			Expect(prtl.Status.OrgID).To(Equal("DEFAULT"))
			Expect(prtl.Status.EnvID).To(Equal("DEV"))
			Expect(k8s.IsAutomationAPIManaged(prtl)).To(BeTrue())
		})

		It("sends no active theme without a themeRef, nor an undeclared visibility", func() {
			_, err := apimportal.Upsert(ctx, client, toDTO(newPortal(nil)))
			Expect(err).ToNot(HaveOccurred())
			body := fake.lastRequest().Body
			Expect(body).ToNot(HaveKey("activeThemeHrid"))
			Expect(body["structure"]).To(Equal(map[string]any{"topNavbar": []any{map[string]any{"path": "/alpha"}}}))
		})

		It("returns the dry run findings", func() {
			errs, err := apimportal.DryRun(ctx, client, toDTO(newPortal(nil)))
			Expect(err).ToNot(HaveOccurred())
			Expect(fake.lastRequest().Query.Get("dryRun")).To(Equal("true"))
			Expect(errs.Severe).To(ConsistOf(MatchError("severe one")))
			Expect(errs.Warning).To(ConsistOf(MatchError("warning one")))
		})

		It("gets the remote as the payload a PUT sends", func() {
			dto := toDTO(newPortal(nil))
			remote, err := apimportal.GetRemote(ctx, client, dto)
			Expect(err).ToNot(HaveOccurred())
			Expect(fake.lastRequest().Path).To(Equal(automationEnvPath + "/portals/default-dev"))
			Expect(remote).To(Equal(dto))
		})

		It("reports a portal missing in APIM as not found, and deletes one already gone", func() {
			fake.status = http.StatusNotFound
			dto := toDTO(newPortal(nil))

			_, err := apimportal.GetRemote(ctx, client, dto)
			Expect(errors.IsNotFound(err)).To(BeTrue())

			Expect(apimportal.Delete(ctx, client, dto)).To(Succeed())
			req := fake.lastRequest()
			Expect(req.Method).To(Equal(http.MethodDelete))
			Expect(req.Path).To(Equal(automationEnvPath + "/portals/default-dev"))
		})
	})
	Describe("PortalLink", func() {
		newLink := func(portalRef, apiRef *refs.NamespacedName) *v1alpha1.PortalLink {
			return &v1alpha1.PortalLink{
				ObjectMeta: metav1.ObjectMeta{Name: "docs", Namespace: "default"},
				Spec: v1alpha1.PortalLinkSpec{Type: portallink.Type{
					Name:   "Docs",
					Href:   "https://docs.example.com",
					Portal: portalRef,
					API:    apiRef,
				}},
			}
		}
		toDTO := func(link *v1alpha1.PortalLink) apimportallink.DTO {
			GinkgoHelper()
			dto, err := apimportallink.ToDTO(link)
			Expect(err).ToNot(HaveOccurred())
			return dto
		}

		BeforeEach(func() {
			fake.response = portalState(`"hrid": "default-docs", "name": "Docs", "href": "https://docs.example.com"`)
		})

		It("refuses a link with both parents, or none", func() {
			_, err := apimportallink.ToDTO(newLink(&refs.NamespacedName{Name: "p"}, &refs.NamespacedName{Name: "a"}))
			Expect(err).To(MatchError(navigation.ErrNotExactlyOneParent))
			_, err = apimportallink.ToDTO(newLink(nil, nil))
			Expect(err).To(MatchError(navigation.ErrNotExactlyOneParent))
		})

		It("defaults the parent namespace to the link's, and keeps an explicit one", func() {
			Expect(toDTO(newLink(&refs.NamespacedName{Name: "dev"}, nil)).Parent).
				To(Equal(navigation.Parent{PortalHrid: "default-dev"}))
			Expect(toDTO(newLink(nil, &refs.NamespacedName{Name: "pets", Namespace: "apis"})).Parent).
				To(Equal(navigation.Parent{ApiHrid: "apis-pets"}))
		})

		It("upserts under a portal and copies the ids into the status", func() {
			link := newLink(&refs.NamespacedName{Name: "dev"}, nil)
			resp, err := apimportallink.Upsert(ctx, client, toDTO(link))
			Expect(err).ToNot(HaveOccurred())
			req := fake.lastRequest()
			Expect(req.Method).To(Equal(http.MethodPut))
			Expect(req.Path).To(Equal(automationEnvPath + "/portals/default-dev/links"))
			Expect(req.Query.Get("dryRun")).To(Equal("false"))
			Expect(req.Body).To(HaveKeyWithValue("hrid", "default-docs"))
			Expect(req.Body).ToNot(HaveKey("portalRef"))

			Expect(apimportallink.UpdateStatus(ctx, link, resp)).To(Succeed())
			Expect(link.Status.ID).To(Equal("7a1c"))
			Expect(link.Status.OrgID).To(Equal("DEFAULT"))
			Expect(link.Status.EnvID).To(Equal("DEV"))
			Expect(k8s.IsAutomationAPIManaged(link)).To(BeTrue())
		})

		It("dry-runs under an API and returns the findings", func() {
			errs, err := apimportallink.DryRun(ctx, client, toDTO(newLink(nil, &refs.NamespacedName{Name: "pets"})))
			Expect(err).ToNot(HaveOccurred())
			req := fake.lastRequest()
			Expect(req.Path).To(Equal(automationEnvPath + "/apis/default-pets/links"))
			Expect(req.Query.Get("dryRun")).To(Equal("true"))
			Expect(errs.Severe).To(ConsistOf(MatchError("severe one")))
			Expect(errs.Warning).To(ConsistOf(MatchError("warning one")))
		})

		It("gets the remote under its parent as the payload a PUT sends", func() {
			dto := toDTO(newLink(nil, &refs.NamespacedName{Name: "pets"}))
			remote, err := apimportallink.GetRemote(ctx, client, dto)
			Expect(err).ToNot(HaveOccurred())
			Expect(fake.lastRequest().Path).To(Equal(automationEnvPath + "/apis/default-pets/links/default-docs"))
			Expect(remote).To(Equal(dto))
		})

		It("reports a link missing in APIM as not found, and deletes one already gone", func() {
			fake.status = http.StatusNotFound
			dto := toDTO(newLink(&refs.NamespacedName{Name: "dev"}, nil))

			_, err := apimportallink.GetRemote(ctx, client, dto)
			Expect(errors.IsNotFound(err)).To(BeTrue())

			Expect(apimportallink.Delete(ctx, client, dto)).To(Succeed())
			req := fake.lastRequest()
			Expect(req.Method).To(Equal(http.MethodDelete))
			Expect(req.Path).To(Equal(automationEnvPath + "/portals/default-dev/links/default-docs"))
		})

		It("deletes under an API", func() {
			Expect(apimportallink.Delete(ctx, client, toDTO(newLink(nil, &refs.NamespacedName{Name: "pets"})))).
				To(Succeed())
			Expect(fake.lastRequest().Path).To(Equal(automationEnvPath + "/apis/default-pets/links/default-docs"))
		})
	})
	Describe("PortalListing", func() {
		newListing := func() *v1alpha1.PortalListing {
			return &v1alpha1.PortalListing{
				ObjectMeta: metav1.ObjectMeta{Name: "catalog", Namespace: "default"},
				Spec: v1alpha1.PortalListingSpec{Type: portallisting.Type{
					Portal: refs.NamespacedName{Name: "dev"},
					APIs: []portallisting.ApiEntry{
						{Ref: refs.NamespacedName{Name: "pets"}, Location: "/alpha", Order: new(int32(2))},
						{Ref: refs.NamespacedName{Name: "orders", Namespace: "apis"}, Location: "/beta",
							Visibility: new(nav.Private)},
					},
				}},
			}
		}
		toDTO := func(listing *v1alpha1.PortalListing) apimportallisting.DTO {
			GinkgoHelper()
			dto, err := apimportallisting.ToDTO(listing)
			Expect(err).ToNot(HaveOccurred())
			return dto
		}

		BeforeEach(func() {
			fake.response = portalState(`"hrid": "default-catalog", "apis": [
				{"apiHrid": "default-pets", "location": "/alpha", "order": 2},
				{"apiHrid": "apis-orders", "location": "/beta", "visibility": "PRIVATE"}]`)
		})

		It("maps the entries, the API namespace defaulting to the listing's", func() {
			Expect(toDTO(newListing())).To(Equal(apimportallisting.DTO{
				PortalListing: sdk.PortalListing{Hrid: "default-catalog", Apis: []sdk.PortalListingApiEntry{
					{ApiHrid: "default-pets", Location: "/alpha", Order: new(2)},
					{ApiHrid: "apis-orders", Location: "/beta", Visibility: new(sdk.PortalVisibilityPRIVATE)},
				}},
				PortalHrid: "default-dev",
			}))
		})

		It("upserts under its portal and copies the ids into the status", func() {
			listing := newListing()
			resp, err := apimportallisting.Upsert(ctx, client, toDTO(listing))
			Expect(err).ToNot(HaveOccurred())
			req := fake.lastRequest()
			Expect(req.Method).To(Equal(http.MethodPut))
			Expect(req.Path).To(Equal(automationEnvPath + "/portals/default-dev/listings"))
			Expect(req.Query.Get("dryRun")).To(Equal("false"))
			Expect(req.Body).ToNot(HaveKey("portalRef"))

			Expect(apimportallisting.UpdateStatus(ctx, listing, resp)).To(Succeed())
			Expect(listing.Status.ID).To(Equal("7a1c"))
			Expect(listing.Status.OrgID).To(Equal("DEFAULT"))
			Expect(listing.Status.EnvID).To(Equal("DEV"))
			Expect(k8s.IsAutomationAPIManaged(listing)).To(BeTrue())
		})

		It("returns the dry run findings", func() {
			errs, err := apimportallisting.DryRun(ctx, client, toDTO(newListing()))
			Expect(err).ToNot(HaveOccurred())
			Expect(fake.lastRequest().Query.Get("dryRun")).To(Equal("true"))
			Expect(errs.Severe).To(ConsistOf(MatchError("severe one")))
			Expect(errs.Warning).To(ConsistOf(MatchError("warning one")))
		})

		It("gets the remote under its portal as the payload a PUT sends", func() {
			dto := toDTO(newListing())
			remote, err := apimportallisting.GetRemote(ctx, client, dto)
			Expect(err).ToNot(HaveOccurred())
			Expect(fake.lastRequest().Path).To(Equal(automationEnvPath + "/portals/default-dev/listings/default-catalog"))
			Expect(remote).To(Equal(dto))
		})

		It("reports a listing missing in APIM as not found, and deletes one already gone", func() {
			fake.status = http.StatusNotFound
			dto := toDTO(newListing())

			_, err := apimportallisting.GetRemote(ctx, client, dto)
			Expect(errors.IsNotFound(err)).To(BeTrue())

			Expect(apimportallisting.Delete(ctx, client, dto)).To(Succeed())
			req := fake.lastRequest()
			Expect(req.Method).To(Equal(http.MethodDelete))
			Expect(req.Path).To(Equal(automationEnvPath + "/portals/default-dev/listings/default-catalog"))
		})
	})
	Describe("Documentation", func() {
		newDoc := func(portalRef, apiRef *refs.NamespacedName) *v1alpha1.Documentation {
			return &v1alpha1.Documentation{
				ObjectMeta: metav1.ObjectMeta{Name: "start", Namespace: "default"},
				Spec: v1alpha1.DocumentationSpec{Type: documentation.Type{
					Name:     "Start",
					PageType: documentation.GraviteeMarkdown,
					Content:  "# Start",
					Portal:   portalRef,
					API:      apiRef,
				}},
			}
		}
		toDTO := func(doc *v1alpha1.Documentation) apimdocs.DTO {
			GinkgoHelper()
			dto, err := apimdocs.ToDTO(doc)
			Expect(err).ToNot(HaveOccurred())
			return dto
		}

		BeforeEach(func() {
			fake.response = portalState(`"hrid": "default-start", "name": "Start", "type": "GRAVITEE_MARKDOWN",
				"content": "# Start"`)
		})

		It("refuses a page with both parents, or none", func() {
			_, err := apimdocs.ToDTO(newDoc(&refs.NamespacedName{Name: "p"}, &refs.NamespacedName{Name: "a"}))
			Expect(err).To(MatchError(navigation.ErrNotExactlyOneParent))
			_, err = apimdocs.ToDTO(newDoc(nil, nil))
			Expect(err).To(MatchError(navigation.ErrNotExactlyOneParent))
		})

		It("upserts under a portal and copies the ids into the status", func() {
			doc := newDoc(&refs.NamespacedName{Name: "dev"}, nil)
			resp, err := apimdocs.Upsert(ctx, client, toDTO(doc))
			Expect(err).ToNot(HaveOccurred())
			req := fake.lastRequest()
			Expect(req.Method).To(Equal(http.MethodPut))
			Expect(req.Path).To(Equal(automationEnvPath + "/portals/default-dev/documentations"))
			Expect(req.Query.Get("dryRun")).To(Equal("false"))
			Expect(req.Body).To(HaveKeyWithValue("hrid", "default-start"))
			Expect(req.Body).ToNot(HaveKey("portalRef"))

			Expect(apimdocs.UpdateStatus(ctx, doc, resp)).To(Succeed())
			Expect(doc.Status.ID).To(Equal("7a1c"))
			Expect(doc.Status.OrgID).To(Equal("DEFAULT"))
			Expect(doc.Status.EnvID).To(Equal("DEV"))
			Expect(k8s.IsAutomationAPIManaged(doc)).To(BeTrue())
		})

		It("sends an empty content rather than omitting it", func() {
			doc := newDoc(&refs.NamespacedName{Name: "dev"}, nil)
			doc.Spec.Content = ""
			_, err := apimdocs.Upsert(ctx, client, toDTO(doc))
			Expect(err).ToNot(HaveOccurred())
			Expect(fake.lastRequest().Body).To(HaveKeyWithValue("content", ""))
		})

		It("dry-runs under an API and returns the findings", func() {
			errs, err := apimdocs.DryRun(ctx, client, toDTO(newDoc(nil, &refs.NamespacedName{Name: "pets"})))
			Expect(err).ToNot(HaveOccurred())
			req := fake.lastRequest()
			Expect(req.Path).To(Equal(automationEnvPath + "/apis/default-pets/documentations"))
			Expect(req.Query.Get("dryRun")).To(Equal("true"))
			Expect(errs.Severe).To(ConsistOf(MatchError("severe one")))
			Expect(errs.Warning).To(ConsistOf(MatchError("warning one")))
		})

		Describe("dry-run findings of a page with a tryItURL", func() {
			const badURLFinding = "configuration.openapi.tryItURL must be empty, or an http or https URL with a host"

			// withTryItURL is the page as an OPENAPI page whose openapi block declares the given tryItURL.
			withTryItURL := func(tryItURL string) apimdocs.DTO {
				doc := newDoc(&refs.NamespacedName{Name: "dev"}, nil)
				doc.Spec.PageType = documentation.OpenAPI
				doc.Spec.Content = "openapi: 3.0.3"
				doc.Spec.Configuration = &documentation.Configuration{OpenAPI: &documentation.OpenAPIConfiguration{
					Viewer: documentation.RedocViewer, TryItURL: &tryItURL,
				}}
				return toDTO(doc)
			}
			answering := func(severe, warning string) {
				fake.response = `{"id": "7a1c", "organizationId": "DEFAULT", "environmentId": "DEV",
					"hrid": "default-start", "name": "Start", "type": "OPENAPI", "content": "openapi: 3.0.3",
					"errors": {"severe": [` + severe + `], "warning": [` + warning + `]}}`
			}

			It("hides the tryItURL in a dry-run finding", func() {
				answering(`"`+badURLFinding+` (was: s3cr3t-url)"`, `"configuration.openapi.tryItURL (was: s3cr3t-url)"`)

				errs, err := apimdocs.DryRun(ctx, client, withTryItURL("s3cr3t-url"))

				Expect(err).ToNot(HaveOccurred())
				Expect(errs.Severe).To(ConsistOf(MatchError(badURLFinding + " (was: not shown)")))
				Expect(errs.Warning).To(ConsistOf(MatchError("configuration.openapi.tryItURL (was: not shown)")))
			})

			It("leaves other findings as APIM wrote them", func() {
				answering(`"severe one"`, `"warning one"`)

				errs, err := apimdocs.DryRun(ctx, client, withTryItURL("s3cr3t-url"))

				Expect(err).ToNot(HaveOccurred())
				Expect(errs.Severe).To(ConsistOf(MatchError("severe one")))
				Expect(errs.Warning).To(ConsistOf(MatchError("warning one")))
			})

			It("leaves the message alone when no tryItURL is sent", func() {
				answering(`"`+badURLFinding+` (was: )"`, ``)

				errs, err := apimdocs.DryRun(ctx, client, withTryItURL(""))

				Expect(err).ToNot(HaveOccurred())
				Expect(errs.Severe).To(ConsistOf(MatchError(badURLFinding + " (was: )")))
			})

			It("accepts an answer with no findings", func() {
				fake.response = `{"id": "7a1c", "organizationId": "DEFAULT", "environmentId": "DEV",
					"hrid": "default-start", "name": "Start", "type": "OPENAPI", "content": "openapi: 3.0.3"}`

				errs, err := apimdocs.DryRun(ctx, client, withTryItURL("s3cr3t-url"))

				Expect(err).ToNot(HaveOccurred())
				Expect(errs.Severe).To(BeEmpty())
				Expect(errs.Warning).To(BeEmpty())
			})

			It("leaves the findings of a configuration without an openapi block as APIM wrote them", func() {
				answering(`"`+badURLFinding+` (was: s3cr3t-url)"`, ``)
				doc := newDoc(&refs.NamespacedName{Name: "dev"}, nil)
				doc.Spec.PageType = documentation.OpenAPI
				doc.Spec.Configuration = &documentation.Configuration{}

				errs, err := apimdocs.DryRun(ctx, client, toDTO(doc))

				Expect(err).ToNot(HaveOccurred())
				Expect(errs.Severe).To(ConsistOf(MatchError(badURLFinding + " (was: s3cr3t-url)")))
			})
		})

		It("gets the remote under its parent as the payload a PUT sends", func() {
			dto := toDTO(newDoc(nil, &refs.NamespacedName{Name: "pets"}))
			remote, err := apimdocs.GetRemote(ctx, client, dto)
			Expect(err).ToNot(HaveOccurred())
			Expect(fake.lastRequest().Path).To(Equal(automationEnvPath + "/apis/default-pets/documentations/default-start"))
			Expect(remote).To(Equal(dto))
		})

		It("reports a page missing in APIM as not found, and deletes one already gone", func() {
			fake.status = http.StatusNotFound
			dto := toDTO(newDoc(&refs.NamespacedName{Name: "dev"}, nil))

			_, err := apimdocs.GetRemote(ctx, client, dto)
			Expect(errors.IsNotFound(err)).To(BeTrue())

			Expect(apimdocs.Delete(ctx, client, dto)).To(Succeed())
			req := fake.lastRequest()
			Expect(req.Method).To(Equal(http.MethodDelete))
			Expect(req.Path).To(Equal(automationEnvPath + "/portals/default-dev/documentations/default-start"))
		})

		It("deletes under an API", func() {
			Expect(apimdocs.Delete(ctx, client, toDTO(newDoc(nil, &refs.NamespacedName{Name: "pets"})))).To(Succeed())
			Expect(fake.lastRequest().Path).To(Equal(automationEnvPath + "/apis/default-pets/documentations/default-start"))
		})
	})
})
