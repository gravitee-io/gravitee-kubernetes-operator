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
	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/mcpproxy"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	apimcatalog "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/catalogmcpserver"
	apimmcpproxy "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/mcpproxy"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
)

// devTools is the studio APIM answers with mcpProxyAnswer.
const devTools = `{
	"metadata": {"name": "dev-tools", "namespace": "default"},
	"spec": {
		"contextRef": {"name": "dev"}, "entityId": "mcp-proxy.dev-tools", "name": "Developer Tools",
		"contextPath": "/mcp/dev-tools", "mode": "STUDIO", "state": "STARTED",
		"studio": {
			"tools": [
				{"serverRef": {"name": "github"}, "tool": "create_issue"},
				{"serverRef": {"name": "jira"}, "tool": "create_ticket"}
			],
			"upstreamAuth": [
				{"serverRef": {"name": "github"}, "auth": {"type": "BEARER", "bearer": {"token": "secret://kubernetes/gh:token"}}},
				{"serverRef": {"name": "jira"}, "auth": {"type": "NONE"}}
			],
			"enableFGA": true
		},
		"plans": [
			{"name": "Default", "security": {"type": "KEY_LESS"}},
			{"name": "Keys", "security": {"type": "API_KEY", "apiKey": {"source": "HEADER"}}}
		]
	}
}`

var _ = Describe("McpProxy drift since the last write", func() {
	answer := func() sdk.AimMcpProxy {
		return apimmcpproxy.Canonical(fromJSON[sdk.AimMcpProxyState](mcpProxyAnswer).Spec())
	}
	resource := func() *v1alpha1.McpProxy {
		proxy := fromJSON[v1alpha1.McpProxy](devTools)
		return &proxy
	}
	compare := func(stored, newer, inAPIM sdk.AimMcpProxy) plain.Report {
		GinkgoHelper()
		return compareSinceLastWrite(stored, newer, inAPIM, apimmcpproxy.DriftKeys...)
	}

	It("compares the resource equal to APIM's answer for the same proxy", func() {
		// Nothing stored: every path APIM answers is compared, so each field the resource sets must be in APIM's form.
		report := compare(sdk.AimMcpProxy{}, toMcpProxyDTO(resource()), answer())

		Expect(report.Drifted()).To(BeFalse(), report.String())
	})

	It("pairs plans by name: a list APIM answers in another order is not drift", func() {
		inAPIM := answer()
		inAPIM.Plans = []sdk.AimMcpProxyPlan{inAPIM.Plans[1], inAPIM.Plans[0]}

		Expect(compare(answer(), toMcpProxyDTO(resource()), inAPIM).Drifted()).To(BeFalse())
	})

	It("names the plan whose security the console changed", func() {
		inAPIM := answer()
		inAPIM.Plans = fromJSON[[]sdk.AimMcpProxyPlan](`[{"name": "Default", "security": {"type": "KEY_LESS"}},
			{"name": "Keys", "security": {"type": "API_KEY", "source": "QUERY"}}]`)

		report := compare(answer(), toMcpProxyDTO(resource()), inAPIM)

		Expect(report.Changes).To(ConsistOf(HaveField("Path", "plans[Keys].security.source")))
	})

	It("names the studio tool the console removed", func() {
		inAPIM := answer()
		studio := *inAPIM.Studio
		studio.Tools = studio.Tools[1:]
		inAPIM.Studio = &studio

		report := compare(answer(), toMcpProxyDTO(resource()), inAPIM)

		Expect(report.Drifted()).To(BeTrue())
		Expect(report.String()).To(ContainSubstring("studio.tools[" + answer().Studio.Tools[0].Server + ":"))
	})

	It("never compares a credential: APIM answers none", func() {
		edited := resource()
		edited.Spec.Studio.UpstreamAuth[0].Auth.Bearer.Token = "secret://kubernetes/gh:rotated"

		Expect(compare(answer(), toMcpProxyDTO(edited), answer()).Drifted()).To(BeFalse())
	})

	It("admits the defaults APIM saved in a flow step configuration at the last write", func() {
		withStep := func(configuration string) sdk.AimMcpProxy {
			proxy := answer()
			proxy.Flows = fromJSON[[]sdk.AimMcpProxyFlow](`[{"name": "Quota", "enabled": true, "request": [
				{"name": "Quota", "policy": "rate-limit", "enabled": true, "configuration": ` + configuration + `}]}]`)
			return proxy
		}
		saved := withStep(`{"rate": {"limit": 100}, "addHeaders": false, "async": false}`)

		Expect(compare(saved, withStep(`{"rate": {"limit": 100}}`), saved).Drifted()).To(BeFalse())
	})

	// GKO-3454: APIM saves /userinfo for a generic provider that leaves it out or empty.
	DescribeTable("user info endpoint of an identity provider",
		func(declared, atLastWrite, inAPIM *string, drifted bool) {
			withProvider := func(proxy sdk.AimMcpProxy, endpoint *string) sdk.AimMcpProxy {
				proxy.IdentityProviders = []sdk.AimMcpProxyIdentityProvider{{OAuth2Generic: &sdk.AimMcpProxyGenericIdentityProvider{
					Name: "keycloak", Type: sdk.AimMcpProxyGenericIdentityProviderTypeOAUTH2GENERIC,
					IssuerUrl: "https://kc.example.com", UserInfoEndpoint: endpoint,
				}}}
				return proxy
			}
			edited := resource()
			edited.Spec.IdentityProviders = []mcpproxy.IdentityProvider{{
				Name: "keycloak", Type: mcpproxy.IdentityProviderOAuth2Generic,
				OAuth2Generic: &mcpproxy.OAuth2GenericProvider{IssuerURL: "https://kc.example.com", UserInfoEndpoint: declared},
			}}

			report := compare(withProvider(answer(), atLastWrite), toMcpProxyDTO(edited), withProvider(answer(), inAPIM))

			Expect(report.Drifted()).To(Equal(drifted), report.String())
		},
		Entry("left out, APIM saved /userinfo", nil, new("/userinfo"), new("/userinfo"), false),
		Entry("empty, APIM saved /userinfo", new(""), new("/userinfo"), new("/userinfo"), false),
		Entry("empty, APIM omits it", new(""), nil, nil, false),
		Entry("left out, changed to /me in the console", nil, new("/userinfo"), new("/me"), false),
		Entry("empty, changed to /me in the console", new(""), new("/userinfo"), new("/me"), true),
		Entry("declared /me, changed to /userinfo in the console", new("/me"), new("/me"), new("/userinfo"), true),
	)
})

var _ = Describe("CatalogMcpServer drift since the last write", func() {
	answer := func() sdk.AimCatalogMcpServer {
		return fromJSON[sdk.AimCatalogMcpServerState](catalogMcpServerAnswer).Spec()
	}
	resource := func() *v1alpha1.CatalogMcpServer {
		server := fromJSON[v1alpha1.CatalogMcpServer](`{
			"metadata": {"name": "github", "namespace": "default"},
			"spec": {"contextRef": {"name": "dev"}, "entityId": "mcp-server.github",
				"description": "GitHub tools for coding agents",
				"connection": {"endpoint": "https://api.githubcopilot.com/mcp/", "transport": "HTTP",
					"auth": {"type": "HEADER", "header": {"name": "Authorization", "value": "Bearer ghp_xxx"}}}}
		}`)
		return &server
	}
	toDTO := func(server *v1alpha1.CatalogMcpServer) sdk.AimCatalogMcpServer {
		GinkgoHelper()
		dto, err := apimcatalog.ToDTO(server)
		Expect(err).ToNot(HaveOccurred())
		return dto
	}

	It("compares the resource equal to APIM's answer for the same server", func() {
		report := compareSinceLastWrite(sdk.AimCatalogMcpServer{}, toDTO(resource()), answer())

		Expect(report.Drifted()).To(BeFalse(), report.String())
	})

	It("never compares the header value: APIM answers none", func() {
		edited := resource()
		edited.Spec.Connection.Auth.Header.Value = "Bearer ghp_rotated"

		Expect(compareSinceLastWrite(answer(), toDTO(edited), answer()).Drifted()).To(BeFalse())
	})

	It("names the endpoint the console changed", func() {
		inAPIM := answer()
		inAPIM.Connection.Endpoint = "https://mcp.example.com/github"

		report := compareSinceLastWrite(answer(), toDTO(resource()), inAPIM)

		Expect(report.Changes).To(ConsistOf(HaveField("Path", "connection.endpoint")))
	})
})
