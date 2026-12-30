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
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	documentation "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/docs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	admission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/docs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/navigation"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/assert"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/manager"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/random"
)

const (
	badTryItURL = "configuration.openapi.tryItURL must be empty, or an http or https URL with a host " +
		"(was: not shown)"
	tryItURLWithEntrypoints = "configuration.openapi.tryItURL must be empty when " +
		"configuration.openapi.swagger.entrypointsAsServers is true"
	exampleTryItURL = "https://api.example.com"
	renamed         = "Pets API reference, renamed"
)

// configuredPage is the Swagger example under its API, with the given configuration. Only the API and
// the context are applied: the page is left to the spec.
func configuredPage(configuration *documentation.Configuration) (*fixture.Objects, *v1alpha1.Documentation) {
	GinkgoHelper()
	fixtures := fixture.Builder().
		AddSecret(constants.ContextSecretFile).
		WithAPIv4(constants.ApiV4WithContextFile).
		WithDocumentation(constants.DocumentationApiSwaggerFile).
		WithContext(constants.ContextWithSecretFile).
		Build()
	doc := fixtures.Documentation
	doc.Spec.Configuration = configuration
	fixtures.Documentation = nil
	return fixtures.Apply(), doc
}

// appliedPage is configuredPage with the page applied too, and accepted.
func appliedPage(configuration *documentation.Configuration) *fixture.Objects {
	GinkgoHelper()
	fixtures := fixture.Builder().
		AddSecret(constants.ContextSecretFile).
		WithAPIv4(constants.ApiV4WithContextFile).
		WithDocumentation(constants.DocumentationApiSwaggerFile).
		WithContext(constants.ContextWithSecretFile).
		Build()
	fixtures.Documentation.Spec.Configuration = configuration
	return fixtures.Apply()
}

func openAPI(openapi documentation.OpenAPIConfiguration) *documentation.Configuration {
	return &documentation.Configuration{OpenAPI: &openapi}
}

func swagger(tryItURL string, settings documentation.SwaggerConfiguration) *documentation.Configuration {
	configuration := documentation.OpenAPIConfiguration{Viewer: documentation.SwaggerViewer, Swagger: &settings}
	if tryItURL != "" {
		configuration.TryItURL = &tryItURL
	}
	return openAPI(configuration)
}

// createConfigMap creates a ConfigMap holding the given url, and returns the template that reads it.
func createConfigMap(ctx context.Context, url string) string {
	GinkgoHelper()
	configMap := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{Name: random.GetName(), Namespace: constants.Namespace},
		Data:       map[string]string{"url": url},
	}
	Expect(manager.Client().Create(ctx, configMap)).To(Succeed())
	return "[[ configmap `" + configMap.Name + "/url` ]]"
}

// configureOutside writes the given configuration on the page in APIM, outside the operator.
func configureOutside(ctx context.Context, doc *v1alpha1.Documentation, configuration *documentation.Configuration) {
	GinkgoHelper()
	console := doc.DeepCopy()
	console.Spec.Configuration = configuration
	Expect(apim.NewClient(ctx).ImportDocumentation(ctx, console)).To(Succeed())
}

// renamedCopy is the next version of the page: renamed, nothing else changed.
func renamedCopy(doc *v1alpha1.Documentation) *v1alpha1.Documentation {
	next := doc.DeepCopy()
	next.Spec.Name = renamed
	return next
}

func expectRefused(expected string, err error) error {
	return assert.SevereError(errors.NewSevere(expected), err)
}

var _ = Describe("Validate configuration", labels.WithContext, func() {
	ctx := context.Background()
	admissionCtrl := admission.AdmissionCtrl{}

	It("refuses a relative tryItURL on create", func() {
		_, doc := configuredPage(swagger("/relative", documentation.SwaggerConfiguration{}))

		Eventually(func() error {
			_, err := admissionCtrl.ValidateCreate(ctx, doc)
			return expectRefused(badTryItURL, err)
		}, constants.EventualTimeout, constants.Interval).Should(Succeed())
	})

	It("refuses entrypointsAsServers with a tryItURL on create", func() {
		_, doc := configuredPage(swagger(exampleTryItURL,
			documentation.SwaggerConfiguration{EntrypointsAsServers: new(true)}))

		Eventually(func() error {
			_, err := admissionCtrl.ValidateCreate(ctx, doc)
			return expectRefused(tryItURLWithEntrypoints, err)
		}, constants.EventualTimeout, constants.Interval).Should(Succeed())
	})

	It("accepts entrypointsAsServers without a tryItURL on create", func() {
		_, doc := configuredPage(swagger("", documentation.SwaggerConfiguration{EntrypointsAsServers: new(true)}))

		Eventually(func() error {
			_, err := admissionCtrl.ValidateCreate(ctx, doc)
			return err
		}, constants.EventualTimeout, constants.Interval).Should(Succeed())
	})

	It("refuses an update that adds a tryItURL to a page with entrypointsAsServers", func() {
		fixtures := appliedPage(swagger("", documentation.SwaggerConfiguration{EntrypointsAsServers: new(true)}))

		next := fixtures.Documentation.DeepCopy()
		next.Spec.Configuration.OpenAPI.TryItURL = new(exampleTryItURL)

		Eventually(func() error {
			_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.Documentation, next)
			return expectRefused(tryItURLWithEntrypoints, err)
		}, constants.EventualTimeout, constants.Interval).Should(Succeed())
	})

	It("refuses an update that turns entrypointsAsServers on for a page with a tryItURL", func() {
		fixtures := appliedPage(swagger(exampleTryItURL, documentation.SwaggerConfiguration{}))

		next := fixtures.Documentation.DeepCopy()
		next.Spec.Configuration.OpenAPI.Swagger.EntrypointsAsServers = new(true)

		Eventually(func() error {
			_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.Documentation, next)
			return expectRefused(tryItURLWithEntrypoints, err)
		}, constants.EventualTimeout, constants.Interval).Should(Succeed())
	})

	It("refuses entrypointsAsServers with a tryItURL from a ConfigMap", func() {
		template := createConfigMap(ctx, exampleTryItURL)
		_, doc := configuredPage(swagger(template, documentation.SwaggerConfiguration{EntrypointsAsServers: new(true)}))

		Eventually(func() error {
			_, err := admissionCtrl.ValidateCreate(ctx, doc)
			return expectRefused(tryItURLWithEntrypoints, err)
		}, constants.EventualTimeout, constants.Interval).Should(Succeed())
	})

	It("refuses a bad tryItURL from a Secret without showing it", func() {
		const secretValue = "s3cr3t-not-a-url"
		secret := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: random.GetName(), Namespace: constants.Namespace},
			StringData: map[string]string{"url": secretValue},
		}
		Expect(manager.Client().Create(ctx, secret)).To(Succeed())
		_, doc := configuredPage(swagger("[[ secret `"+secret.Name+"/url` ]]", documentation.SwaggerConfiguration{}))

		Eventually(func() error {
			_, err := admissionCtrl.ValidateCreate(ctx, doc)
			if refusal := expectRefused(badTryItURL, err); refusal != nil {
				return refusal
			}
			return assert.Equals("error shows the secret value", false, strings.Contains(err.Error(), secretValue))
		}, constants.EventualTimeout, constants.Interval).Should(Succeed())
	})

	It("accepts an update of a page with a partial block, nothing changed outside", func() {
		fixtures := appliedPage(swagger("", documentation.SwaggerConfiguration{TryIt: new(true)}))

		Consistently(func() error {
			_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.Documentation, renamedCopy(fixtures.Documentation))
			return err
		}, constants.ConsistentTimeout, constants.Interval).Should(Succeed())
	})

	It("accepts an update of a REDOC page, nothing changed outside", func() {
		fixtures := appliedPage(openAPI(documentation.OpenAPIConfiguration{Viewer: documentation.RedocViewer}))

		Consistently(func() error {
			_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.Documentation, renamedCopy(fixtures.Documentation))
			return err
		}, constants.ConsistentTimeout, constants.Interval).Should(Succeed())
	})

	It("accepts an update after the viewer switched from SWAGGER to REDOC", func() {
		fixtures := appliedPage(swagger(exampleTryItURL, documentation.SwaggerConfiguration{TryIt: new(true)}))
		switchToRedoc(ctx, fixtures)

		Consistently(func() error {
			_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.Documentation, renamedCopy(fixtures.Documentation))
			return err
		}, constants.ConsistentTimeout, constants.Interval).Should(Succeed())
	})

	It("accepts an update after the viewer switched to REDOC, with a tryItURL from a ConfigMap", func() {
		template := createConfigMap(ctx, exampleTryItURL)
		fixtures := appliedPage(swagger(template, documentation.SwaggerConfiguration{TryIt: new(true)}))
		switchToRedoc(ctx, fixtures)

		Consistently(func() error {
			_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.Documentation, renamedCopy(fixtures.Documentation))
			return err
		}, constants.ConsistentTimeout, constants.Interval).Should(Succeed())
	})

	It("refuses an update when a declared setting changed outside", func() {
		fixtures := appliedPage(swagger("", documentation.SwaggerConfiguration{TryIt: new(true)}))
		configureOutside(ctx, fixtures.Documentation, swagger("", documentation.SwaggerConfiguration{}))

		Eventually(func() error {
			_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.Documentation, renamedCopy(fixtures.Documentation))
			return assert.DriftDetected(driftReport("tryIt: true != false"), err)
		}, constants.EventualTimeout, constants.Interval).Should(Succeed())
	})

	It("refuses an update when a left-out setting changed outside", func() {
		fixtures := appliedPage(swagger("", documentation.SwaggerConfiguration{TryIt: new(true)}))
		configureOutside(ctx, fixtures.Documentation,
			swagger("", documentation.SwaggerConfiguration{TryIt: new(true), EnableFiltering: new(true)}))

		Eventually(func() error {
			_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.Documentation, renamedCopy(fixtures.Documentation))
			return assert.DriftDetected(driftReport("enableFiltering: false != true"), err)
		}, constants.EventualTimeout, constants.Interval).Should(Succeed())
	})

	It("accepts an update of a page without configuration whose settings changed outside", func() {
		fixtures := appliedPage(nil)
		configureOutside(ctx, fixtures.Documentation, swagger("", documentation.SwaggerConfiguration{TryIt: new(true)}))

		Consistently(func() error {
			_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.Documentation, renamedCopy(fixtures.Documentation))
			return err
		}, constants.ConsistentTimeout, constants.Interval).Should(Succeed())
	})

	It("accepts, then applies, a configuration declared over settings changed outside", func() {
		fixtures := appliedPage(nil)
		configureOutside(ctx, fixtures.Documentation, swagger("", documentation.SwaggerConfiguration{TryIt: new(true)}))

		next := fixtures.Documentation.DeepCopy()
		next.Spec.Configuration = openAPI(documentation.OpenAPIConfiguration{Viewer: documentation.RedocViewer})

		_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.Documentation, next)
		Expect(err).ToNot(HaveOccurred())

		By("applying the update: APIM stores the declared block")

		latest := fixtures.Documentation.DeepCopy()
		Expect(manager.GetLatest(ctx, latest)).To(Succeed())
		latest.Spec.Configuration = next.Spec.Configuration
		Expect(manager.UpdateSafely(ctx, latest)).To(Succeed())
		expectViewer(ctx, fixtures, "REDOC")
	})
})

// switchToRedoc applies viewer REDOC to the page and waits until APIM stores it; fixtures.Documentation
// becomes that version.
func switchToRedoc(ctx context.Context, fixtures *fixture.Objects) {
	GinkgoHelper()
	latest := fixtures.Documentation.DeepCopy()
	Expect(manager.GetLatest(ctx, latest)).To(Succeed())
	latest.Spec.Configuration.OpenAPI.Viewer = documentation.RedocViewer
	latest.Spec.Configuration.OpenAPI.Swagger = nil
	Expect(manager.UpdateSafely(ctx, latest)).To(Succeed())
	expectViewer(ctx, fixtures, "REDOC")
	Expect(manager.GetLatest(ctx, latest)).To(Succeed())
	fixtures.Documentation = latest
}

// expectViewer waits until APIM stores the given viewer for the page.
func expectViewer(ctx context.Context, fixtures *fixture.Objects, viewer string) {
	GinkgoHelper()
	apimClient := apim.NewClient(ctx)
	parent := navigation.Parent{ApiHrid: refs.NewNamespacedNameFromObject(fixtures.APIv4).HRID()}
	hrid := refs.NewNamespacedNameFromObject(fixtures.Documentation).HRID()
	Eventually(func() error {
		state, err := apimClient.GetDocumentation(ctx, parent, hrid)
		if err != nil {
			return err
		}
		if state.Configuration == nil || state.Configuration.Openapi == nil {
			return assert.Equals("configuration.openapi", viewer, nil)
		}
		return assert.Equals("configuration.openapi.viewer", viewer, string(state.Configuration.Openapi.Viewer))
	}, constants.EventualTimeout, constants.Interval).Should(Succeed(), fixtures.Documentation.Name)
}

// driftReport is the drift report of one setting of the swagger block.
func driftReport(setting string) string {
	return "configuration:\n  openapi:\n    swagger:\n      " + setting
}
