// Copyright (C) 2015 The Gravitee team (http://gravitee.io)
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package mcpproxy_test

import (
	"context"
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apiextensions-apiserver/pkg/apis/apiextensions"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apiextensions-apiserver/pkg/apiserver/schema"
	"k8s.io/apiextensions-apiserver/pkg/apiserver/schema/cel"
	celconfig "k8s.io/apiserver/pkg/apis/cel"
	"sigs.k8s.io/yaml"
)

const mcpProxyCRD = "../../../../crds/gravitee.io/gravitee.io_mcpproxies.yaml"

var _ = Describe("McpProxy CRD rules", func() {
	const (
		passthroughOnProxy = "upstreamAuth PASSTHROUGH is for studio servers only; " +
			"NONE already passes the caller's request through"
		filterWithoutFGA = "filterToolsList needs enableFGA"
	)

	DescribeTable("admits or refuses a spec",
		func(spec, refusal string) {
			messages := ruleFindings(spec)
			if refusal == "" {
				Expect(messages).To(BeEmpty())
				return
			}
			Expect(messages).To(ConsistOf(ContainSubstring(refusal)))
		},
		Entry("PROXY with PASSTHROUGH",
			`{mode: PROXY, proxy: {serverUrl: "https://mcp.example.com", upstreamAuth: {type: PASSTHROUGH}}}`,
			passthroughOnProxy),
		Entry("PROXY with NONE",
			`{mode: PROXY, proxy: {serverUrl: "https://mcp.example.com", upstreamAuth: {type: NONE}}}`, ""),
		Entry("PROXY without upstreamAuth",
			`{mode: PROXY, proxy: {serverUrl: "https://mcp.example.com"}}`, ""),
		Entry("STUDIO with a PASSTHROUGH server",
			`{mode: STUDIO, studio: {tools: [{serverRef: {name: wiki}, tool: search}],
			  upstreamAuth: [{serverRef: {name: wiki}, auth: {type: PASSTHROUGH}}]}}`, ""),
		Entry("STUDIO filtering the tools list without enableFGA",
			`{mode: STUDIO, studio: {tools: [{serverRef: {name: wiki}, tool: search}], filterToolsList: true}}`,
			filterWithoutFGA),
		Entry("STUDIO filtering the tools list with enableFGA off",
			`{mode: STUDIO, studio: {tools: [{serverRef: {name: wiki}, tool: search}],
			  enableFGA: false, filterToolsList: true}}`,
			filterWithoutFGA),
		Entry("STUDIO filtering the tools list with enableFGA",
			`{mode: STUDIO, studio: {tools: [{serverRef: {name: wiki}, tool: search}],
			  enableFGA: true, filterToolsList: true}}`, ""),
		Entry("STUDIO with the filter off and no enableFGA",
			`{mode: STUDIO, studio: {tools: [{serverRef: {name: wiki}, tool: search}], filterToolsList: false}}`, ""),
	)
})

// ruleFindings runs the CEL rules of the generated CRD on spec, as the API server does on admission, and
// returns their messages.
func ruleFindings(spec string) []string {
	GinkgoHelper()

	content, err := os.ReadFile(mcpProxyCRD)
	Expect(err).ToNot(HaveOccurred())
	crd := apiextensionsv1.CustomResourceDefinition{}
	Expect(yaml.Unmarshal(content, &crd)).To(Succeed())

	props := apiextensions.JSONSchemaProps{}
	Expect(apiextensionsv1.Convert_v1_JSONSchemaProps_To_apiextensions_JSONSchemaProps(
		crd.Spec.Versions[0].Schema.OpenAPIV3Schema, &props, nil,
	)).To(Succeed())
	structural, err := schema.NewStructural(&props)
	Expect(err).ToNot(HaveOccurred())

	object := map[string]any{}
	Expect(yaml.Unmarshal([]byte("{spec: "+spec+"}"), &object)).To(Succeed())

	findings, _ := cel.NewValidator(structural, true, celconfig.PerCallLimit).
		Validate(context.Background(), nil, structural, object, nil, celconfig.RuntimeCELCostBudget)

	messages := make([]string, 0, len(findings))
	for _, finding := range findings {
		messages = append(messages, finding.Error())
	}
	return messages
}
