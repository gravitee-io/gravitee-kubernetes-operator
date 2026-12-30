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
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	documentation "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/docs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/navigation"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/assert"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/manager"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/random"
)

const exampleTryItURL = "https://api.example.com"

// swaggerPage is the Swagger example under its API, the API and the context applied first.
func swaggerPage() *fixture.Objects {
	return fixture.Builder().
		AddSecret(constants.ContextSecretFile).
		WithAPIv4(constants.ApiV4WithContextFile).
		WithDocumentation(constants.DocumentationApiSwaggerFile).
		WithContext(constants.ContextWithSecretFile).
		Build()
}

// apiParent is the parent APIM files the page of fixtures under.
func apiParent(fixtures *fixture.Objects) navigation.Parent {
	return navigation.Parent{ApiHrid: refs.NewNamespacedNameFromObject(fixtures.APIv4).HRID()}
}

// storedOpenAPI reads the openapi block APIM stores for the page; nil when the page has none.
func storedOpenAPI(
	ctx context.Context, apimClient *apim.APIM, parent navigation.Parent, doc *v1alpha1.Documentation,
) (sdk.DocumentationState, *sdk.DocumentationOpenApiConfiguration, error) {
	state, err := apimClient.GetDocumentation(ctx, parent, refs.NewNamespacedNameFromObject(doc).HRID())
	if err != nil || state.Configuration == nil {
		return state, nil, err
	}
	return state, state.Configuration.Openapi, nil
}

// expectStoredOpenAPI waits until APIM stores exactly the expected openapi block for the page.
func expectStoredOpenAPI(
	ctx context.Context, apimClient *apim.APIM, parent navigation.Parent, doc *v1alpha1.Documentation,
	expected *sdk.DocumentationOpenApiConfiguration,
) {
	GinkgoHelper()
	Eventually(func() error {
		_, stored, err := storedOpenAPI(ctx, apimClient, parent, doc)
		if err != nil {
			return err
		}
		return assert.Equals("configuration.openapi", expected, stored)
	}, constants.EventualTimeout, constants.Interval).Should(Succeed(), doc.Name)
}

// expectStoredName waits until APIM stores the name of the page: the update was applied.
func expectStoredName(
	ctx context.Context, apimClient *apim.APIM, parent navigation.Parent, doc *v1alpha1.Documentation, name string,
) {
	GinkgoHelper()
	Eventually(func() error {
		state, _, err := storedOpenAPI(ctx, apimClient, parent, doc)
		if err != nil {
			return err
		}
		return assert.Equals("name", name, state.Name)
	}, constants.EventualTimeout, constants.Interval).Should(Succeed(), doc.Name)
}

// swaggerStored is what APIM stores for a SWAGGER block: the given settings, every other one at its default.
func swaggerStored(
	tryItURL string, swagger sdk.DocumentationSwaggerConfiguration,
) *sdk.DocumentationOpenApiConfiguration {
	stored := sdk.DocumentationOpenApiConfiguration{
		Viewer:   sdk.DocumentationOpenApiConfigurationViewerSWAGGER,
		TryItURL: &tryItURL,
		Swagger:  &swagger,
	}.WithDefaults()
	return &stored
}

// redocStored is what APIM stores for a REDOC block: no swagger settings.
func redocStored(tryItURL string) *sdk.DocumentationOpenApiConfiguration {
	return &sdk.DocumentationOpenApiConfiguration{
		Viewer:   sdk.DocumentationOpenApiConfigurationViewerREDOC,
		TryItURL: &tryItURL,
	}
}

// updateDocumentation applies change to the latest version of the resource.
func updateDocumentation(ctx context.Context, doc *v1alpha1.Documentation, change func(*v1alpha1.Documentation)) {
	GinkgoHelper()
	latest := doc.DeepCopy()
	Expect(manager.GetLatest(ctx, latest)).To(Succeed())
	change(latest)
	Expect(manager.UpdateSafely(ctx, latest)).To(Succeed())
}

var _ = Describe("Configuration", labels.WithContext, func() {
	ctx := context.Background()

	It("stores the declared configuration and reports Accepted", func() {
		fixtures := swaggerPage().Apply()

		Expect(assert.DocumentationAccepted(fixtures.Documentation)).To(Succeed())

		By("reading the page in APIM: the declared settings, every other one at its default")

		expectStoredOpenAPI(ctx, apim.NewClient(ctx), apiParent(fixtures), fixtures.Documentation,
			swaggerStored(exampleTryItURL, sdk.DocumentationSwaggerConfiguration{TryIt: new(true)}))
	})

	It("gives a portal page its Redoc configuration", func() {
		fixtures := fixture.Builder().
			AddSecret(constants.ContextSecretFile).
			WithPortal(constants.PortalFile).
			WithDocumentation(constants.DocumentationPortalRedocFile).
			WithContext(constants.ContextWithSecretFile).
			Build().
			Apply()

		Expect(assert.DocumentationAccepted(fixtures.Documentation)).To(Succeed())

		parent := navigation.Parent{PortalHrid: refs.NewNamespacedNameFromObject(fixtures.Portal).HRID()}
		expectStoredOpenAPI(ctx, apim.NewClient(ctx), parent, fixtures.Documentation, redocStored(""))
	})

	It("switches the viewer in place", func() {
		fixtures := swaggerPage().Apply()
		apimClient := apim.NewClient(ctx)
		parent := apiParent(fixtures)
		before, _, err := storedOpenAPI(ctx, apimClient, parent, fixtures.Documentation)
		Expect(err).ToNot(HaveOccurred())

		By("switching the manifest to REDOC")

		updateDocumentation(ctx, fixtures.Documentation, func(doc *v1alpha1.Documentation) {
			doc.Spec.Configuration = openAPI(documentation.OpenAPIConfiguration{Viewer: documentation.RedocViewer})
		})

		By("expecting the same page in APIM, now on REDOC with no swagger settings")

		expectStoredOpenAPI(ctx, apimClient, parent, fixtures.Documentation, redocStored(""))
		after, _, err := storedOpenAPI(ctx, apimClient, parent, fixtures.Documentation)
		Expect(err).ToNot(HaveOccurred())
		Expect(after.Id).To(Equal(before.Id))
		Expect(manager.GetLatest(ctx, fixtures.Documentation)).To(Succeed())
		Expect(fixtures.Documentation.Status.ID).To(Equal(*before.Id))
	})

	It("resets a setting removed from the manifest to its default", func() {
		fixtures := swaggerPage().Apply()
		apimClient := apim.NewClient(ctx)
		parent := apiParent(fixtures)
		expectStoredOpenAPI(ctx, apimClient, parent, fixtures.Documentation,
			swaggerStored(exampleTryItURL, sdk.DocumentationSwaggerConfiguration{TryIt: new(true)}))

		By("removing swagger.tryIt from the manifest")

		updateDocumentation(ctx, fixtures.Documentation, func(doc *v1alpha1.Documentation) {
			doc.Spec.Configuration.OpenAPI.Swagger = nil
		})

		expectStoredOpenAPI(ctx, apimClient, parent, fixtures.Documentation,
			swaggerStored(exampleTryItURL, sdk.DocumentationSwaggerConfiguration{}))
	})

	It("keeps the settings of the Console when the manifest declares none", func() {
		fixtures := swaggerPage()
		fixtures.Documentation.Spec.Configuration = nil
		fixtures.Apply()
		apimClient := apim.NewClient(ctx)
		parent := apiParent(fixtures)

		By("configuring the page outside the operator")

		console := fixtures.Documentation.DeepCopy()
		console.Spec.Configuration = openAPI(documentation.OpenAPIConfiguration{
			Viewer:  documentation.SwaggerViewer,
			Swagger: &documentation.SwaggerConfiguration{EnableFiltering: new(true)},
		})
		Expect(apimClient.ImportDocumentation(ctx, console)).To(Succeed())
		consoleSettings := swaggerStored("", sdk.DocumentationSwaggerConfiguration{EnableFiltering: new(true)})
		expectStoredOpenAPI(ctx, apimClient, parent, fixtures.Documentation, consoleSettings)

		By("renaming the page in the manifest, which still declares no configuration")

		updateDocumentation(ctx, fixtures.Documentation, func(doc *v1alpha1.Documentation) {
			doc.Spec.Name = "Pets API reference, renamed"
		})
		expectStoredName(ctx, apimClient, parent, fixtures.Documentation, "Pets API reference, renamed")

		expectStoredOpenAPI(ctx, apimClient, parent, fixtures.Documentation, consoleSettings)
	})

	It("keeps the last applied settings when the configuration is removed", func() {
		fixtures := swaggerPage().Apply()
		apimClient := apim.NewClient(ctx)
		parent := apiParent(fixtures)
		applied := swaggerStored(exampleTryItURL, sdk.DocumentationSwaggerConfiguration{TryIt: new(true)})
		expectStoredOpenAPI(ctx, apimClient, parent, fixtures.Documentation, applied)

		By("removing the configuration from the manifest, and renaming the page")

		updateDocumentation(ctx, fixtures.Documentation, func(doc *v1alpha1.Documentation) {
			doc.Spec.Configuration = nil
			doc.Spec.Name = "Pets API reference, renamed"
		})
		expectStoredName(ctx, apimClient, parent, fixtures.Documentation, "Pets API reference, renamed")

		expectStoredOpenAPI(ctx, apimClient, parent, fixtures.Documentation, applied)
	})

	It("compiles a templated tryItURL", func() {
		configMap := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{Name: random.GetName(), Namespace: constants.Namespace},
			Data:       map[string]string{"url": "https://configmap.example.com"},
		}
		Expect(manager.Client().Create(ctx, configMap)).To(Succeed())

		fixtures := swaggerPage()
		fixtures.Documentation.Spec.Configuration.OpenAPI.TryItURL = new("[[ configmap `" + configMap.Name + "/url` ]]")
		fixtures.Apply()

		expectStoredOpenAPI(ctx, apim.NewClient(ctx), apiParent(fixtures), fixtures.Documentation,
			swaggerStored("https://configmap.example.com", sdk.DocumentationSwaggerConfiguration{TryIt: new(true)}))
	})
})
