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

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	apimauthzentity "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/authzentity"
	apimauthzpdp "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/authzpdp"
	apimauthzpolicy "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/authzpolicy"
	apimauthzschema "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/authzschema"
	apimcatalog "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/catalogmcpserver"
	apimmcpproxy "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/mcpproxy"
)

// What APIM answers for each kind, read back the way its GET reads it: the platform's defaults, the ids, the findings
// and what it discovered, and never a credential.
const (
	authzEntityAnswer = `{"id": "3b9d", "organizationId": "DEFAULT", "environmentId": "DEFAULT",
		"hrid": "default-agents", "entityId": "agents", "kind": "PRINCIPAL", "entityType": "Group",
		"attributes": {"department": "travel"}, "parents": [{"entityType": "Group", "entityId": "all"}],
		"active": true, "targets": ["default", "orders@eu"], "errors": {"warning": ["schema is not strict"]}}`
	authzPdpAnswer = `{"id": "9f2a", "organizationId": "DEFAULT", "environmentId": "DEFAULT",
		"hrid": "default-orders-eu", "name": "Orders EU", "targetPdpId": "orders", "tag": "eu", "strict": true,
		"endpoint": {"path": "/authz/orders"}, "routingScope": "orders@eu", "wellKnownPath": "/.well-known/authz/orders"}`
	authzPolicyAnswer = `{"id": "5f1c", "organizationId": "DEFAULT", "environmentId": "DEFAULT",
		"hrid": "default-read", "entityId": "policy.read", "name": "Read", "policyType": "CUSTOM",
		"policyText": "permit(principal, action, resource);", "targets": ["default"], "policyStatus": "DEPLOYED"}`
	authzSchemaAnswer = `{"id": "7a1e", "organizationId": "DEFAULT", "environmentId": "DEFAULT",
		"hrid": "default-travel", "name": "Travel", "schema": "entity User;\n", "target": "orders@eu"}`
	catalogMcpServerAnswer = `{"id": "c41a", "organizationId": "DEFAULT", "environmentId": "DEFAULT",
		"hrid": "default-github", "entityId": "mcp-server.github", "description": "GitHub tools for coding agents",
		"connection": {"endpoint": "https://api.githubcopilot.com/mcp/", "transport": "HTTP",
			"auth": {"type": "HEADER", "name": "Authorization"}},
		"authPolicyRef": "MCPServer::\"github\"", "protocolVersion": "2025-06-18",
		"serverInfo": {"name": "github", "version": "1.0.0"},
		"tools": [{"name": "create_issue", "entityId": "mcp-tool.github.create_issue"}]}`
	mcpProxyAnswer = `{"id": "1f3c", "organizationId": "DEFAULT", "environmentId": "DEFAULT",
		"hrid": "default-dev-tools", "entityId": "mcp-proxy.dev-tools", "name": "Developer Tools",
		"contextPath": "/mcp/dev-tools", "mode": "STUDIO", "state": "STARTED",
		"studio": {
			"tools": [
				{"server": "default-jira", "tool": "create_ticket", "entityId": "mcp-tool.jira.create_ticket"},
				{"server": "default-github", "tool": "create_issue", "entityId": "mcp-tool.github.create_issue"}
			],
			"upstreamAuth": [
				{"server": "default-jira", "auth": {"type": "NONE"}},
				{"server": "default-github", "auth": {"type": "BEARER"}}
			],
			"enableFGA": true
		},
		"plans": [{"name": "Keys", "security": {"type": "API_KEY", "source": "HEADER"}},
			{"name": "Default", "security": {"type": "KEY_LESS"}}],
		"tools": [{"server": "default-github", "tool": "create_issue", "entityId": "mcp-tool.github.create_issue",
			"authPolicyRef": "MCPTool::\"github.create_issue\""}]}`
)

// storedAnswerKind runs the stored-answer steps of one kind against the fake Automation API.
type storedAnswerKind struct {
	answer string
	// upsert writes the kind and returns what StoredAnswer keeps of the response.
	upsert func(ctx context.Context, client *apim.SDKClient) ([]byte, bool, error)
	// noAnswer is StoredAnswer of a response that reached no remote.
	noAnswer func() ([]byte, bool)
	// getRemote fetches the kind as drift detection does.
	getRemote func(ctx context.Context, client *apim.SDKClient) (any, error)
	// storedRemote reads the remote from a resource of the kind whose status keeps payload.
	storedRemote func(payload string) (any, bool, error)
}

var storedAnswerKinds = map[string]storedAnswerKind{
	"AuthzEntity": {
		answer: authzEntityAnswer,
		upsert: func(ctx context.Context, client *apim.SDKClient) ([]byte, bool, error) {
			resp, err := apimauthzentity.Upsert(ctx, client, sdk.AuthzEntity{Hrid: "default-agents"})
			answer, ok := apimauthzentity.StoredAnswer(resp)
			return answer, ok, err
		},
		noAnswer: func() ([]byte, bool) { return apimauthzentity.StoredAnswer(apimauthzentity.Response{}) },
		getRemote: func(ctx context.Context, client *apim.SDKClient) (any, error) {
			return apimauthzentity.GetRemote(ctx, client, sdk.AuthzEntity{Hrid: "default-agents"})
		},
		storedRemote: func(payload string) (any, bool, error) {
			old := &v1alpha1.AuthzEntity{}
			old.SetRemotePayload(payload)
			return apimauthzentity.StoredRemote(old, sdk.AuthzEntity{})
		},
	},
	"AuthzPdp": {
		answer: authzPdpAnswer,
		upsert: func(ctx context.Context, client *apim.SDKClient) ([]byte, bool, error) {
			resp, err := apimauthzpdp.Upsert(ctx, client, sdk.AuthzPdp{Hrid: "default-orders-eu"})
			answer, ok := apimauthzpdp.StoredAnswer(resp)
			return answer, ok, err
		},
		noAnswer: func() ([]byte, bool) { return apimauthzpdp.StoredAnswer(apimauthzpdp.Response{}) },
		getRemote: func(ctx context.Context, client *apim.SDKClient) (any, error) {
			return apimauthzpdp.GetRemote(ctx, client, sdk.AuthzPdp{Hrid: "default-orders-eu"})
		},
		storedRemote: func(payload string) (any, bool, error) {
			old := &v1alpha1.AuthzPdp{}
			old.SetRemotePayload(payload)
			return apimauthzpdp.StoredRemote(old, sdk.AuthzPdp{})
		},
	},
	"AuthzPolicy": {
		answer: authzPolicyAnswer,
		upsert: func(ctx context.Context, client *apim.SDKClient) ([]byte, bool, error) {
			resp, err := apimauthzpolicy.Upsert(ctx, client, sdk.AuthzPolicy{Hrid: "default-read"})
			answer, ok := apimauthzpolicy.StoredAnswer(resp)
			return answer, ok, err
		},
		noAnswer: func() ([]byte, bool) { return apimauthzpolicy.StoredAnswer(apimauthzpolicy.Response{}) },
		getRemote: func(ctx context.Context, client *apim.SDKClient) (any, error) {
			return apimauthzpolicy.GetRemote(ctx, client, sdk.AuthzPolicy{Hrid: "default-read"})
		},
		storedRemote: func(payload string) (any, bool, error) {
			old := &v1alpha1.AuthzPolicy{}
			old.SetRemotePayload(payload)
			return apimauthzpolicy.StoredRemote(old, sdk.AuthzPolicy{})
		},
	},
	"AuthzSchema": {
		answer: authzSchemaAnswer,
		upsert: func(ctx context.Context, client *apim.SDKClient) ([]byte, bool, error) {
			resp, err := apimauthzschema.Upsert(ctx, client, sdk.AuthzSchema{Hrid: "default-travel"})
			answer, ok := apimauthzschema.StoredAnswer(resp)
			return answer, ok, err
		},
		noAnswer: func() ([]byte, bool) { return apimauthzschema.StoredAnswer(apimauthzschema.Response{}) },
		getRemote: func(ctx context.Context, client *apim.SDKClient) (any, error) {
			return apimauthzschema.GetRemote(ctx, client, sdk.AuthzSchema{Hrid: "default-travel"})
		},
		storedRemote: func(payload string) (any, bool, error) {
			old := &v1alpha1.AuthzSchema{}
			old.SetRemotePayload(payload)
			return apimauthzschema.StoredRemote(old, sdk.AuthzSchema{})
		},
	},
	"CatalogMcpServer": {
		answer: catalogMcpServerAnswer,
		upsert: func(ctx context.Context, client *apim.SDKClient) ([]byte, bool, error) {
			resp, err := apimcatalog.Upsert(ctx, client, sdk.AimCatalogMcpServer{Hrid: "default-github"})
			answer, ok := apimcatalog.StoredAnswer(resp)
			return answer, ok, err
		},
		noAnswer: func() ([]byte, bool) { return apimcatalog.StoredAnswer(apimcatalog.Response{}) },
		getRemote: func(ctx context.Context, client *apim.SDKClient) (any, error) {
			return apimcatalog.GetRemote(ctx, client, sdk.AimCatalogMcpServer{Hrid: "default-github"})
		},
		storedRemote: func(payload string) (any, bool, error) {
			old := &v1alpha1.CatalogMcpServer{}
			old.SetRemotePayload(payload)
			return apimcatalog.StoredRemote(old, sdk.AimCatalogMcpServer{})
		},
	},
	"McpProxy": {
		answer: mcpProxyAnswer,
		upsert: func(ctx context.Context, client *apim.SDKClient) ([]byte, bool, error) {
			resp, err := apimmcpproxy.Upsert(ctx, client, sdk.AimMcpProxy{Hrid: "default-dev-tools"})
			answer, ok := apimmcpproxy.StoredAnswer(resp)
			return answer, ok, err
		},
		noAnswer: func() ([]byte, bool) { return apimmcpproxy.StoredAnswer(apimmcpproxy.Response{}) },
		getRemote: func(ctx context.Context, client *apim.SDKClient) (any, error) {
			return apimmcpproxy.GetRemote(ctx, client, sdk.AimMcpProxy{Hrid: "default-dev-tools"})
		},
		storedRemote: func(payload string) (any, bool, error) {
			old := &v1alpha1.McpProxy{}
			old.SetRemotePayload(payload)
			return apimmcpproxy.StoredRemote(old, sdk.AimMcpProxy{})
		},
	},
}

// kindEntries makes one table entry per kind.
func kindEntries() []TableEntry {
	var entries []TableEntry
	for _, name := range []string{"AuthzEntity", "AuthzPdp", "AuthzPolicy", "AuthzSchema", "CatalogMcpServer", "McpProxy"} {
		entries = append(entries, Entry(name, storedAnswerKinds[name]))
	}
	return entries
}

// fakeAnswering is a fake Automation API that answers every call with answer.
func fakeAnswering(answer string) (*fakeAutomationAPI, *apim.SDKClient) {
	GinkgoHelper()
	fake := newFakeAutomationAPI()
	DeferCleanup(fake.Close)
	fake.response = answer
	client, err := apim.NewSDKClient(context.Background(), managementContext(fake.URL, bearer("token")))
	Expect(err).ToNot(HaveOccurred())
	return fake, client
}

var _ = Describe("StoredAnswer of the AuthZ and MCP kinds", func() {
	DescribeTable("keeps APIM's answer to the upsert as received, with no call after the PUT",
		func(kind storedAnswerKind) {
			fake, client := fakeAnswering(kind.answer)

			answer, ok, err := kind.upsert(context.Background(), client)

			Expect(err).ToNot(HaveOccurred())
			Expect(ok).To(BeTrue())
			Expect(answer).To(MatchJSON(kind.answer))
			Expect(fake.lastRequest().Method).To(Equal(http.MethodPut), "no call to APIM after the PUT")
		},
		kindEntries(),
	)

	DescribeTable("keeps no answer that APIM does not mark as the stored state: an older APIM answers the request back",
		func(kind storedAnswerKind) {
			fake, client := fakeAnswering(kind.answer)
			fake.headers = http.Header{}

			_, ok, err := kind.upsert(context.Background(), client)

			Expect(err).ToNot(HaveOccurred())
			Expect(ok).To(BeFalse())
		},
		kindEntries(),
	)

	DescribeTable("has no answer to keep from a response without one",
		func(kind storedAnswerKind) {
			answer, ok := kind.noAnswer()

			Expect(ok).To(BeFalse())
			Expect(answer).To(BeNil())
		},
		kindEntries(),
	)
})

var _ = Describe("StoredRemote of the AuthZ and MCP kinds", func() {
	DescribeTable("maps the stored answer as GetRemote maps the same answer fetched",
		func(kind storedAnswerKind) {
			_, client := fakeAnswering(kind.answer)
			fetched, err := kind.getRemote(context.Background(), client)
			Expect(err).ToNot(HaveOccurred())

			stored, ok, err := kind.storedRemote(encodedAnswer(kind.answer))

			Expect(err).ToNot(HaveOccurred())
			Expect(ok).To(BeTrue())
			Expect(stored).To(Equal(fetched))
		},
		kindEntries(),
	)

	for _, name := range []string{"AuthzEntity", "AuthzPdp", "AuthzPolicy", "AuthzSchema", "CatalogMcpServer", "McpProxy"} {
		kind := storedAnswerKinds[name]

		DescribeTable(name+" has nothing to compare with",
			func(payload string) {
				_, ok, err := kind.storedRemote(payload)

				Expect(err).ToNot(HaveOccurred())
				Expect(ok).To(BeFalse())
			},
			noAnswerStored,
		)

		It(name+" fails on a stored answer it cannot read", func() {
			_, _, err := kind.storedRemote("v1:not a payload")

			Expect(err).To(HaveOccurred())
		})
	}
})
