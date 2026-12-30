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
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"sigs.k8s.io/yaml"

	documentation "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/docs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	apimdocs "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/docs"
)

// documentationHashOnMaster is Spec.Hash() of newDocumentation(nil) on origin/master before EXT-235.
// A Documentation applied before the configuration existed must keep its hash, or every one of them
// reconciles again after the upgrade.
const documentationHashOnMaster = "2562eb8098b2bbb6d3fcee83f89cd037e510efab619fc9443734c6c724ed0645"

const documentationCRDFile = "../../../crds/gravitee.io/gravitee.io_documentations.yaml"

// swaggerSettings are the 13 settings of the contract of EXT-233, under their API names.
var swaggerSettings = []string{
	"contextPathAsServerPath", "disableSyntaxHighlight", "displayOperationId", "docExpansion",
	"enableFiltering", "entrypointsAsServers", "maxDisplayedTags", "showCommonExtensions",
	"showExtensions", "showURL", "tryIt", "tryItAnonymous", "usePkce",
}

// documentationConfigurationSchema reads the openAPIV3Schema of spec.configuration in the generated CRD.
func documentationConfigurationSchema() map[string]any {
	data, err := os.ReadFile(documentationCRDFile)
	Expect(err).ToNot(HaveOccurred())
	crd := map[string]any{}
	Expect(yaml.Unmarshal(data, &crd)).To(Succeed())

	versions := field(crd, "spec", "versions").([]any)
	Expect(versions).To(HaveLen(1))
	schema := field(versions[0], "schema", "openAPIV3Schema", "properties", "spec", "properties", "configuration")
	Expect(schema).ToNot(BeNil(), "spec.configuration is not in the CRD")
	return schema.(map[string]any)
}

// documentationOpenAPISchema reads the openAPIV3Schema of spec.configuration.openapi in the generated CRD.
func documentationOpenAPISchema() map[string]any {
	schema := field(documentationConfigurationSchema(), "properties", "openapi")
	Expect(schema).ToNot(BeNil(), "spec.configuration.openapi is not in the CRD")
	return schema.(map[string]any)
}

// field walks nested maps by key, and returns nil as soon as a key is missing.
func field(node any, path ...string) any {
	for _, key := range path {
		m, ok := node.(map[string]any)
		if !ok {
			return nil
		}
		node = m[key]
	}
	return node
}

func propertyNames(schema any) []string {
	props, _ := field(schema, "properties").(map[string]any)
	names := make([]string, 0, len(props))
	for name := range props {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// keysAnywhere lists every path in the schema where one of the keys appears.
func keysAnywhere(node any, path string, keys ...string) []string {
	var found []string
	switch n := node.(type) {
	case map[string]any:
		for k, v := range n {
			if slices.Contains(keys, k) {
				found = append(found, path+"."+k)
			}
			found = append(found, keysAnywhere(v, path+"."+k, keys...)...)
		}
	case []any:
		for _, v := range n {
			found = append(found, keysAnywhere(v, path, keys...)...)
		}
	}
	return found
}

var _ = Describe("Documentation configuration CRD schema", func() {
	It("declares the settings of the contract", func() {
		Expect(propertyNames(documentationConfigurationSchema())).To(Equal([]string{"openapi"}))

		schema := documentationOpenAPISchema()
		Expect(propertyNames(schema)).To(Equal([]string{"swagger", "tryItURL", "viewer"}))
		Expect(propertyNames(field(schema, "properties", "swagger"))).To(Equal(swaggerSettings))
		Expect(field(schema, "required")).To(ConsistOf("viewer"))
	})

	It("requires a block", func() {
		Expect(field(documentationConfigurationSchema(), "minProperties")).To(BeNumerically("==", 1))
	})

	It("declares no default and no pattern", func() {
		Expect(keysAnywhere(documentationConfigurationSchema(), "configuration", "default", "pattern")).To(BeEmpty())
	})

	It("says each default in the description", func() {
		schema := documentationOpenAPISchema()
		described := map[string]any{"tryItURL": field(schema, "properties", "tryItURL")}
		for _, name := range swaggerSettings {
			described["swagger."+name] = field(schema, "properties", "swagger", "properties", name)
		}

		for name, property := range described {
			description, _ := field(property, "description").(string)
			Expect(strings.Contains(description, "Default")).To(BeTrue(),
				"the description of %s does not state its default: %q", name, description)
		}
	})
})

// newOpenAPIDocumentation is a portal OPENAPI page with the given configuration.
func newOpenAPIDocumentation(configuration *documentation.Configuration) *v1alpha1.Documentation {
	doc := newDocumentation(nil)
	doc.Spec.PageType = documentation.OpenAPI
	doc.Spec.Content = "openapi: 3.0.3"
	doc.Spec.Portal = &refs.NamespacedName{Name: "default-portal"}
	doc.Spec.Configuration = configuration
	return doc
}

// openAPI is a configuration holding the given openapi block.
func openAPI(openapi documentation.OpenAPIConfiguration) *documentation.Configuration {
	return &documentation.Configuration{OpenAPI: &openapi}
}

// configurationSent is the openapi block of the payload of an OPENAPI page declaring the given one.
func configurationSent(openapi documentation.OpenAPIConfiguration) *sdk.DocumentationOpenApiConfiguration {
	dto, err := apimdocs.ToDTO(newOpenAPIDocumentation(openAPI(openapi)))
	Expect(err).ToNot(HaveOccurred())
	Expect(dto.Configuration).ToNot(BeNil())
	return dto.Configuration.Openapi
}

func jsonNames(t reflect.Type) []string {
	names := make([]string, 0, t.NumField())
	for i := range t.NumField() {
		names = append(names, strings.Split(t.Field(i).Tag.Get("json"), ",")[0])
	}
	slices.Sort(names)
	return names
}

func toJSON(v any) string {
	data, err := json.Marshal(v)
	Expect(err).ToNot(HaveOccurred())
	return string(data)
}

// defaultSwaggerJSON is the swagger block of the contract with every setting at its default.
const defaultSwaggerJSON = `{
	"tryIt": false, "tryItAnonymous": false, "usePkce": false, "entrypointsAsServers": false,
	"contextPathAsServerPath": false, "showURL": false, "displayOperationId": false, "docExpansion": "none",
	"enableFiltering": false, "maxDisplayedTags": -1, "showExtensions": false, "showCommonExtensions": false,
	"disableSyntaxHighlight": false
}`

var _ = Describe("Documentation configuration payload", func() {
	It("mirrors the SDK configuration field for field", func() {
		Expect(jsonNames(reflect.TypeFor[documentation.Configuration]())).
			To(Equal(jsonNames(reflect.TypeFor[sdk.DocumentationConfiguration]())))
		Expect(jsonNames(reflect.TypeFor[documentation.OpenAPIConfiguration]())).
			To(Equal(jsonNames(reflect.TypeFor[sdk.DocumentationOpenApiConfiguration]())))
		Expect(jsonNames(reflect.TypeFor[documentation.SwaggerConfiguration]())).
			To(Equal(jsonNames(reflect.TypeFor[sdk.DocumentationSwaggerConfiguration]())))
	})

	// The settings alternate true and false, so a setting sent under the name of another one is noticed.
	It("keeps every declared setting", func() {
		declared := documentation.OpenAPIConfiguration{
			Viewer:   documentation.SwaggerViewer,
			TryItURL: new("https://api.example.com"),
			Swagger: &documentation.SwaggerConfiguration{
				TryIt: new(true), TryItAnonymous: new(false), UsePkce: new(true),
				EntrypointsAsServers: new(false), ContextPathAsServerPath: new(true), ShowURL: new(false),
				DisplayOperationID: new(true), DocExpansion: new(documentation.DocExpansionList),
				EnableFiltering: new(false), MaxDisplayedTags: new(int32(10)), ShowExtensions: new(true),
				ShowCommonExtensions: new(false), DisableSyntaxHighlight: new(true),
			},
		}

		Expect(toJSON(configurationSent(declared))).To(MatchJSON(toJSON(declared)))
	})

	It("completes a partial swagger block", func() {
		sent := configurationSent(documentation.OpenAPIConfiguration{
			Viewer:  documentation.SwaggerViewer,
			Swagger: &documentation.SwaggerConfiguration{TryIt: new(true)},
		})

		Expect(toJSON(sent.Swagger)).To(MatchJSON(strings.Replace(defaultSwaggerJSON, `"tryIt": false`, `"tryIt": true`, 1)))
		Expect(sent.TryItURL).To(Equal(new("")))
	})

	It("adds the swagger block when viewer is SWAGGER and none is declared", func() {
		sent := configurationSent(documentation.OpenAPIConfiguration{Viewer: documentation.SwaggerViewer})

		Expect(toJSON(sent)).To(MatchJSON(`{"viewer": "SWAGGER", "tryItURL": "", "swagger": ` + defaultSwaggerJSON + `}`))
	})

	It("adds no swagger block to a Redoc configuration", func() {
		sent := configurationSent(documentation.OpenAPIConfiguration{Viewer: documentation.RedocViewer})

		Expect(toJSON(sent)).To(MatchJSON(`{"viewer": "REDOC", "tryItURL": ""}`))
	})

	It("adds no openapi block to a configuration without one", func() {
		dto, err := apimdocs.ToDTO(newOpenAPIDocumentation(&documentation.Configuration{}))
		Expect(err).ToNot(HaveOccurred())

		Expect(toJSON(dto.Configuration)).To(MatchJSON(`{}`))
	})

	It("sends an empty tryItURL with entrypointsAsServers", func() {
		sent := configurationSent(documentation.OpenAPIConfiguration{
			Viewer:  documentation.SwaggerViewer,
			Swagger: &documentation.SwaggerConfiguration{EntrypointsAsServers: new(true)},
		})

		Expect(sent.TryItURL).To(Equal(new("")), "APIM refuses entrypointsAsServers with a non-empty tryItURL (RF-6)")
	})

	It("sends no configuration when none is declared", func() {
		dto, err := apimdocs.ToDTO(newOpenAPIDocumentation(nil))
		Expect(err).ToNot(HaveOccurred())

		Expect(toJSON(dto.Documentation)).ToNot(ContainSubstring(`"configuration"`))
	})

	It("does not default the area", func() {
		dto, err := apimdocs.ToDTO(newOpenAPIDocumentation(openAPI(documentation.OpenAPIConfiguration{Viewer: documentation.SwaggerViewer})))
		Expect(err).ToNot(HaveOccurred())

		Expect(dto.Area).To(BeNil())
	})

	It("does not change the resource", func() {
		doc := newOpenAPIDocumentation(openAPI(documentation.OpenAPIConfiguration{Viewer: documentation.SwaggerViewer}))

		_, err := apimdocs.ToDTO(doc)
		Expect(err).ToNot(HaveOccurred())

		Expect(doc.Spec.Configuration.OpenAPI.Swagger).To(BeNil())
		Expect(doc.Spec.Configuration.OpenAPI.TryItURL).To(BeNil())
	})

	It("leaves the hash of a Documentation without configuration as it was", func() {
		Expect(newDocumentation(nil).Spec.Hash()).To(Equal(documentationHashOnMaster))
	})
})
