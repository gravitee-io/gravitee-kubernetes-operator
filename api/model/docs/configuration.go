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

// +kubebuilder:validation:Enum=SWAGGER;REDOC
type Viewer string

const (
	SwaggerViewer Viewer = "SWAGGER"
	RedocViewer   Viewer = "REDOC"
)

// +kubebuilder:validation:Enum=none;list;full
type DocExpansion string

const (
	DocExpansionNone DocExpansion = "none"
	DocExpansionList DocExpansion = "list"
	DocExpansionFull DocExpansion = "full"
)

// Configuration is the viewer configuration of a page, one block per page type: openapi on an OPENAPI
// page. It holds at least one block: APIM accepts an empty configuration and changes nothing.
// +kubebuilder:validation:MinProperties=1
type Configuration struct {
	// Left out, the page keeps its configuration in APIM. Declared, it replaces it, defaults included.
	// How the next-gen portal renders an OPENAPI page: a setting left out takes its default, and a new
	// page without the block uses REDOC.
	// +kubebuilder:validation:Optional
	OpenAPI *OpenAPIConfiguration `json:"openapi,omitempty"`
}

// OpenAPIConfiguration holds the settings of the openapi block.
// +kubebuilder:validation:XValidation:rule="self.viewer == 'SWAGGER' || !has(self.swagger)",message="configuration.openapi.swagger is not accepted with configuration.openapi.viewer REDOC: remove it to use the REDOC viewer"
type OpenAPIConfiguration struct {
	// The viewer that renders the page, SWAGGER or REDOC. It can change on an existing page.
	// +kubebuilder:validation:Required
	Viewer Viewer `json:"viewer"`
	// Default: empty. http(s) URL with a host called by Try It. Empty if entrypointsAsServers is true.
	// Templates are compiled before APIM checks it.
	// +kubebuilder:validation:Optional
	TryItURL *string `json:"tryItURL,omitempty"`
	// Settings of the Swagger UI viewer, each at its default when left out. Only with viewer SWAGGER.
	// +kubebuilder:validation:Optional
	Swagger *SwaggerConfiguration `json:"swagger,omitempty"`
}

// SwaggerConfiguration holds the settings of the Swagger UI viewer.
type SwaggerConfiguration struct {
	// Default: false. Lets signed-in users call the API from the page.
	// +kubebuilder:validation:Optional
	TryIt *bool `json:"tryIt,omitempty"`
	// Default: false. Lets anonymous visitors call the API from the page too, when tryIt is true.
	// +kubebuilder:validation:Optional
	TryItAnonymous *bool `json:"tryItAnonymous,omitempty"`
	// Default: false. Uses PKCE for the OAuth2 authorization code flow of Try It.
	// +kubebuilder:validation:Optional
	UsePkce *bool `json:"usePkce,omitempty"`
	// Default: false. Uses the entrypoints of the API as the servers. tryItURL must then be empty.
	// +kubebuilder:validation:Optional
	EntrypointsAsServers *bool `json:"entrypointsAsServers,omitempty"`
	// Default: false. Uses the context path of the API as the path of the servers.
	// +kubebuilder:validation:Optional
	ContextPathAsServerPath *bool `json:"contextPathAsServerPath,omitempty"`
	// Default: false. Shows the URL to download the specification.
	// +kubebuilder:validation:Optional
	ShowURL *bool `json:"showURL,omitempty"`
	// Default: false. Shows the operation ID of each operation.
	// +kubebuilder:validation:Optional
	DisplayOperationID *bool `json:"displayOperationId,omitempty"`
	// Default: none. Expanded on opening: none, list (the tags) or full (tags and operations).
	// +kubebuilder:validation:Optional
	DocExpansion *DocExpansion `json:"docExpansion,omitempty"`
	// Default: false. Shows a box that filters the operations by tag.
	// +kubebuilder:validation:Optional
	EnableFiltering *bool `json:"enableFiltering,omitempty"`
	// Default: -1, no limit. The maximum number of tags shown.
	// +kubebuilder:validation:Optional
	MaxDisplayedTags *int32 `json:"maxDisplayedTags,omitempty"`
	// Default: false. Shows the vendor extension (x-) fields of the specification.
	// +kubebuilder:validation:Optional
	ShowExtensions *bool `json:"showExtensions,omitempty"`
	// Default: false. Shows the pattern, length and range extensions of the parameters.
	// +kubebuilder:validation:Optional
	ShowCommonExtensions *bool `json:"showCommonExtensions,omitempty"`
	// Default: false. Turns syntax highlighting off.
	// +kubebuilder:validation:Optional
	DisableSyntaxHighlight *bool `json:"disableSyntaxHighlight,omitempty"`
}
