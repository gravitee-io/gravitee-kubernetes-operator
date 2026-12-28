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

package apim

import (
	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	documentation "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/docs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	apimdocs "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/docs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/navigation"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func sdkDocWith(page sdk.Documentation) apimdocs.DTO {
	return apimdocs.DTO{Documentation: page}
}

var _ = Describe("Documentation Drift detection on the APIM SDK types", func() {

	DescribeTable("equivalent values",
		func(crd, remote any) {
			expectNoDrift(drift.DetectWithNamespace(crd, remote, ""))
		},
		Entry("empty struct",
			apimdocs.DTO{},
			apimdocs.DTO{},
		),
		Entry("equal struct",
			sdkCompleteDocumentationDTO(),
			sdkCompleteDocumentationDTO(),
		),
		Entry("equal struct from CRD mapping",
			sdkCompleteDocumentationDTO(),
			sdkDocumentationToDTO(sdkCompleteDocumentationCRD()),
		),
		Entry("empty area equivalent to remote TOP_NAVBAR",
			apimdocs.DTO{},
			sdkDocWith(sdk.Documentation{Area: new(sdk.TOPNAVBAR)}),
		),
		Entry("unset visibility equivalent to any remote visibility resolved by APIM",
			apimdocs.DTO{},
			sdkDocWith(sdk.Documentation{Visibility: new(sdk.PortalVisibilityPRIVATE)}),
		),
		Entry("unset configuration equivalent to a remote Swagger one",
			apimdocs.DTO{},
			sdkDocWith(sdk.Documentation{Configuration: storedSwagger()}),
		),
		Entry("unset configuration equivalent to a remote Redoc one",
			apimdocs.DTO{},
			sdkDocWith(sdk.Documentation{Configuration: storedRedoc()}),
		),
		Entry("parent, which is not part of the payload",
			apimdocs.DTO{Parent: navigation.Parent{PortalHrid: "default-a"}},
			apimdocs.DTO{Parent: navigation.Parent{ApiHrid: "default-b"}},
		),
	)

	It("compares an area the CRD sets against the remote default", func() {
		crd := sdkDocWith(sdk.Documentation{Area: new(sdk.HOMEPAGE)})
		remote := sdkDocWith(sdk.Documentation{Area: new(sdk.TOPNAVBAR)})
		result := drift.DetectWithNamespace(crd, remote, "")
		Expect(result.DriftDetected()).To(BeTrue())
		Expect(result.String()).To(ContainSubstring(`area: HOMEPAGE != TOP_NAVBAR`))
	})

	It("detects drift when the CRD declares a visibility and the remote differs", func() {
		crd := sdkDocWith(sdk.Documentation{Visibility: new(sdk.PortalVisibilityPUBLIC)})
		remote := sdkDocWith(sdk.Documentation{Visibility: new(sdk.PortalVisibilityPRIVATE)})
		result := drift.DetectWithNamespace(crd, remote, "")
		Expect(result.DriftDetected()).To(BeTrue())
		Expect(result.String()).To(ContainSubstring(`visibility: PUBLIC != PRIVATE`))
	})

	It("detects a declared setting changed in the Console", func() {
		crd := sdkDocumentationToDTO(declaredSwagger(&documentation.SwaggerConfiguration{TryIt: new(true)}))
		remote := remoteConfiguration(storedSwagger())

		result := drift.DetectWithNamespace(crd, remote, "")
		Expect(result.DriftDetected()).To(BeTrue())
		Expect(result.String()).To(ContainSubstring(`tryIt: true != false`))
	})

	It("detects a left-out setting moved away from its default", func() {
		crd := sdkDocumentationToDTO(declaredSwagger(&documentation.SwaggerConfiguration{TryIt: new(true)}))
		remote := remoteConfiguration(storedSwagger(withTryIt, withFiltering))

		result := drift.DetectWithNamespace(crd, remote, "")
		Expect(result.DriftDetected()).To(BeTrue())
		Expect(result.String()).To(ContainSubstring(`enableFiltering: false != true`))
	})

	It("detects it without a swagger block too", func() {
		crd := sdkDocumentationToDTO(declaredSwagger(nil))
		remote := remoteConfiguration(storedSwagger(withFiltering))

		result := drift.DetectWithNamespace(crd, remote, "")
		Expect(result.DriftDetected()).To(BeTrue())
		Expect(result.String()).To(ContainSubstring(`enableFiltering: false != true`))
	})

	It("detects a viewer switched in the Console", func() {
		crd := sdkDocumentationToDTO(declaredSwagger(nil))
		remote := remoteConfiguration(storedRedoc())

		result := drift.DetectWithNamespace(crd, remote, "")
		Expect(result.DriftDetected()).To(BeTrue())
		Expect(result.String()).To(ContainSubstring(`viewer: SWAGGER != REDOC`))
	})

	It("reports nothing for a partial block and the defaults APIM stores", func() {
		crd := sdkDocumentationToDTO(declaredSwagger(&documentation.SwaggerConfiguration{TryIt: new(true)}))
		remote := remoteConfiguration(storedSwagger(withTryIt))

		expectNoDrift(drift.DetectWithNamespace(crd, remote, ""))
	})

	// Admission compares the old and the new manifest with APIM and merges the two results: Detect alone
	// cannot tell a block declared later, which differs from APIM, from a Console change.
	DescribeTable("merges the old and new manifest as admission does",
		func(old, updated *documentation.Configuration, remote *sdk.DocumentationConfiguration, expectDrift bool) {
			merged := drift.Merge(
				drift.DetectWithNamespace(sdkDocumentationToDTO(withConfiguration(old)), remoteConfiguration(remote), ""),
				drift.DetectWithNamespace(sdkDocumentationToDTO(withConfiguration(updated)), remoteConfiguration(remote), ""),
			)

			Expect(merged.DriftDetected()).To(Equal(expectDrift), merged.String())
			if expectDrift {
				Expect(merged.String()).To(ContainSubstring(`enableFiltering: false != true`))
			}
		},
		Entry("a block declared over Console settings is no drift",
			nil, partialSwagger(), storedSwagger(withTryIt, withFiltering), false),
		Entry("no block on either version is no drift",
			nil, nil, storedSwagger(withTryIt, withFiltering), false),
		Entry("a block removed is no drift",
			partialSwagger(), nil, storedSwagger(withTryIt, withFiltering), false),
		Entry("a viewer switched in the manifest is no drift",
			partialSwagger(), openAPI(documentation.OpenAPIConfiguration{Viewer: documentation.RedocViewer}),
			storedSwagger(withTryIt), false),
		Entry("a manifest that takes the Console's value is no drift",
			partialSwagger(), openAPI(documentation.OpenAPIConfiguration{
				Viewer:  documentation.SwaggerViewer,
				Swagger: &documentation.SwaggerConfiguration{TryIt: new(true), EnableFiltering: new(true)},
			}),
			storedSwagger(withTryIt, withFiltering), false),
		Entry("an unchanged manifest and a setting moved in the Console is drift",
			partialSwagger(), partialSwagger(), storedSwagger(withTryIt, withFiltering), true),
	)

	Describe("All properties regression test", func() {
		It("ensure no new property isn't tested are tested", func() {
			expectedEquivalentNotHavingAnyZeroValue(sdkCompleteDocumentationDTO(), sdkCompleteDocumentationDTO())
		})
	})
})

func sdkDocumentationToDTO(doc *v1alpha1.Documentation) apimdocs.DTO {
	GinkgoHelper()
	dto, err := apimdocs.ToDTO(doc)
	Expect(err).ToNot(HaveOccurred())
	return dto
}

// sdkCompleteDocumentationDTO and sdkCompleteDocumentationCRD load the complete page, every field set
// and no setting at its zero value, as the "All properties regression" test needs. They are data for the
// comparison only: APIM would refuse their configuration, which sets entrypointsAsServers with a tryItURL.
func sdkCompleteDocumentationDTO() apimdocs.DTO {
	GinkgoHelper()
	return apimdocs.DTO{
		Documentation: loadFixture[sdk.Documentation]("documentation_dto.json"),
		Parent:        navigation.Parent{PortalHrid: "default-my-portal"},
	}
}

func sdkCompleteDocumentationCRD() *v1alpha1.Documentation {
	GinkgoHelper()
	fixture := loadFixture[v1alpha1.Documentation]("documentation_crd.json")
	return &fixture
}

// openAPI is a configuration holding the given openapi block.
func openAPI(openapi documentation.OpenAPIConfiguration) *documentation.Configuration {
	return &documentation.Configuration{OpenAPI: &openapi}
}

// partialSwagger is a Swagger UI configuration that declares one setting.
func partialSwagger() *documentation.Configuration {
	return openAPI(documentation.OpenAPIConfiguration{
		Viewer:  documentation.SwaggerViewer,
		Swagger: &documentation.SwaggerConfiguration{TryIt: new(true)},
	})
}

func declaredSwagger(swagger *documentation.SwaggerConfiguration) *v1alpha1.Documentation {
	return withConfiguration(openAPI(documentation.OpenAPIConfiguration{Viewer: documentation.SwaggerViewer, Swagger: swagger}))
}

// withConfiguration is the complete CRD fixture, an OPENAPI page, with the given configuration.
func withConfiguration(configuration *documentation.Configuration) *v1alpha1.Documentation {
	doc := sdkCompleteDocumentationCRD()
	doc.Spec.Configuration = configuration
	return doc
}

// remoteConfiguration is the complete page state with the given configuration.
func remoteConfiguration(configuration *sdk.DocumentationConfiguration) apimdocs.DTO {
	dto := sdkCompleteDocumentationDTO()
	dto.Configuration = configuration
	return dto
}

func withTryIt(s *sdk.DocumentationSwaggerConfiguration)     { s.TryIt = new(true) }
func withFiltering(s *sdk.DocumentationSwaggerConfiguration) { s.EnableFiltering = new(true) }

// storedSwagger is a Swagger UI configuration as APIM stores and returns it: every setting present, at
// its default unless changed.
func storedSwagger(changes ...func(*sdk.DocumentationSwaggerConfiguration)) *sdk.DocumentationConfiguration {
	swagger := sdk.DocumentationSwaggerConfiguration{}.WithDefaults()
	for _, change := range changes {
		change(&swagger)
	}
	return &sdk.DocumentationConfiguration{Openapi: &sdk.DocumentationOpenApiConfiguration{
		Viewer:   sdk.DocumentationOpenApiConfigurationViewerSWAGGER,
		TryItURL: new(""),
		Swagger:  &swagger,
	}}
}

// storedRedoc is a Redoc configuration as APIM stores and returns it.
func storedRedoc() *sdk.DocumentationConfiguration {
	return &sdk.DocumentationConfiguration{Openapi: &sdk.DocumentationOpenApiConfiguration{
		Viewer: sdk.DocumentationOpenApiConfigurationViewerREDOC, TryItURL: new(""),
	}}
}
