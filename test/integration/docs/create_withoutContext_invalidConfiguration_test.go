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

package docs

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"

	documentation "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/docs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/manager"
)

const (
	onlyOnOpenAPIPages    = "configuration.openapi is only supported on an OPENAPI page"
	swaggerOnlyWithViewer = "configuration.openapi.swagger is not accepted with configuration.openapi.viewer REDOC"
	blockRequired         = "spec.configuration in body should have at least 1 properties"
)

// openAPI is a configuration holding the given openapi block.
func openAPI(openapi documentation.OpenAPIConfiguration) *documentation.Configuration {
	return &documentation.Configuration{OpenAPI: &openapi}
}

// newConfiguredDocumentation is the portal documentation example, as a page of the given type
// with the given configuration.
func newConfiguredDocumentation(
	pageType documentation.PageType,
	configuration *documentation.Configuration,
) *v1alpha1.Documentation {
	doc := fixture.Builder().
		WithDocumentation(constants.DocumentationPortalFile).
		Build().
		Documentation
	doc.Spec.PageType = pageType
	doc.Spec.Content = "openapi: 3.0.3\ninfo:\n  title: Pets\n  version: 1.0.0\npaths: {}\n"
	doc.Spec.Configuration = configuration
	return doc
}

// The shape of the configuration is declared on the CRD, with CEL rules, so a page that breaks it is
// refused by the API server on create and on update rather than by the admission webhook. No
// management context is needed: the request never reaches APIM. The manager's cache may not have seen a
// page just created, so the specs write through the client with the object Create returned.
var _ = Describe("Create", labels.WithoutContext, func() {
	ctx := context.Background()

	DescribeTable("should check the shape of a documentation configuration",
		func(pageType documentation.PageType, configuration *documentation.Configuration, refusedWith string) {
			doc := newConfiguredDocumentation(pageType, configuration)

			err := manager.Client().Create(ctx, doc)

			if refusedWith == "" {
				Expect(err).ToNot(HaveOccurred())
				Expect(manager.Client().Delete(ctx, doc)).To(Succeed())
				return
			}
			Expect(apierrors.IsInvalid(err)).To(BeTrue(), "expected an invalid object error, got %v", err)
			Expect(err.Error()).To(ContainSubstring(refusedWith))
		},
		Entry("refuses a configuration on a Markdown page",
			documentation.GraviteeMarkdown,
			openAPI(documentation.OpenAPIConfiguration{Viewer: documentation.RedocViewer}),
			onlyOnOpenAPIPages),
		Entry("refuses a configuration on an AsyncAPI page",
			documentation.AsyncAPI,
			openAPI(documentation.OpenAPIConfiguration{Viewer: documentation.RedocViewer}),
			onlyOnOpenAPIPages),
		Entry("refuses a swagger block with Redoc",
			documentation.OpenAPI,
			openAPI(documentation.OpenAPIConfiguration{
				Viewer:  documentation.RedocViewer,
				Swagger: &documentation.SwaggerConfiguration{},
			}),
			swaggerOnlyWithViewer),
		Entry("refuses an unknown viewer",
			documentation.OpenAPI,
			openAPI(documentation.OpenAPIConfiguration{Viewer: documentation.Viewer("RAPIDOC")}),
			"spec.configuration.openapi.viewer"),
		Entry("refuses an unknown doc expansion",
			documentation.OpenAPI,
			openAPI(documentation.OpenAPIConfiguration{
				Viewer: documentation.SwaggerViewer,
				Swagger: &documentation.SwaggerConfiguration{
					DocExpansion: new(documentation.DocExpansion("all")),
				},
			}),
			"spec.configuration.openapi.swagger.docExpansion"),
		Entry("refuses a configuration without a block",
			documentation.OpenAPI,
			&documentation.Configuration{},
			blockRequired),
		Entry("admits a templated tryItURL",
			documentation.OpenAPI,
			openAPI(documentation.OpenAPIConfiguration{
				Viewer:   documentation.SwaggerViewer,
				TryItURL: new("[[ configmap `a/b` ]]"),
			}),
			""),
	)

	It("should admit a viewer change", func() {
		doc := newConfiguredDocumentation(
			documentation.OpenAPI, openAPI(documentation.OpenAPIConfiguration{Viewer: documentation.SwaggerViewer}),
		)
		Expect(manager.Client().Create(ctx, doc)).To(Succeed())
		DeferCleanup(func(ctx context.Context) {
			Expect(manager.Client().Delete(ctx, doc)).To(Succeed())
		})

		updated := doc.DeepCopy()
		updated.Spec.Configuration.OpenAPI.Viewer = documentation.RedocViewer

		Expect(manager.Client().Update(ctx, updated)).To(Succeed())
	})

	It("should refuse a type change that leaves the configuration in", func() {
		doc := newConfiguredDocumentation(
			documentation.OpenAPI, openAPI(documentation.OpenAPIConfiguration{Viewer: documentation.RedocViewer}),
		)
		Expect(manager.Client().Create(ctx, doc)).To(Succeed())
		DeferCleanup(func(ctx context.Context) {
			Expect(manager.Client().Delete(ctx, doc)).To(Succeed())
		})

		updated := doc.DeepCopy()
		updated.Spec.PageType = documentation.GraviteeMarkdown
		updated.Spec.Content = "# Getting Started"

		err := manager.Client().Update(ctx, updated)
		Expect(apierrors.IsInvalid(err)).To(BeTrue(), "expected an invalid object error, got %v", err)
		Expect(err.Error()).To(ContainSubstring(onlyOnOpenAPIPages))
	})
})
