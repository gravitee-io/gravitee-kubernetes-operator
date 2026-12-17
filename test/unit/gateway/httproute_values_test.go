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

package gateway_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

var _ = Describe("HTTPRoute values in the generated API", func() {
	var cli httpRouteClient

	all := namespacesFrom(gwAPIv1.NamespacesFromAll)

	const expression = "{#request.headers['X-Probe'][0]}"
	const asText = "{{('')}#request.headers['X-Probe'][0]}"
	const asPath = "%7B#request.headers['X-Probe'][0]%7D"

	generated := func(change func(*gwAPIv1.HTTPRouteRule)) string {
		orders := newHTTPRoute(teamNs, "orders", gatewayParent("gw"))
		change(&orders.Spec.Rules[0])
		cli = newHTTPRouteClient(newGateway("gw", newHTTPListener("http", 80, "", all)), orders)
		Expect(cli.reconciled(orders)).To(Equal("True Accepted"))
		api := &v1alpha1.ApiV4Definition{}
		Expect(cli.Get(context.Background(), client.ObjectKeyFromObject(orders), api)).To(Succeed())
		return asJSON(api.Spec)
	}

	It("doubles the quotes of header, query parameter and path matches", func() {
		spec := generated(func(rule *gwAPIv1.HTTPRouteRule) {
			rule.Matches[0].Path.Value = ptr.To("/it's")
			rule.Matches[0].Headers = []gwAPIv1.HTTPHeaderMatch{
				{Type: ptr.To(gwAPIv1.HeaderMatchExact), Name: "X-Env", Value: "a'b"},
			}
			rule.Matches[0].QueryParams = []gwAPIv1.HTTPQueryParamMatch{
				{Type: ptr.To(gwAPIv1.QueryParamMatchExact), Name: "q", Value: "c'd"},
			}
		})

		Expect(spec).To(And(ContainSubstring("a''b"), ContainSubstring("c''d"), ContainSubstring("it''s")))
		Expect(spec).ToNot(Or(ContainSubstring("a'b"), ContainSubstring("c'd")))
	})

	It("writes a header modifier value as text", func() {
		spec := generated(func(rule *gwAPIv1.HTTPRouteRule) {
			rule.Filters = []gwAPIv1.HTTPRouteFilter{{
				Type: gwAPIv1.HTTPRouteFilterRequestHeaderModifier,
				RequestHeaderModifier: &gwAPIv1.HTTPHeaderFilter{
					Set: []gwAPIv1.HTTPHeader{{Name: "X-Copy", Value: expression}},
				},
			}}
		})

		Expect(spec).To(ContainSubstring(asText))
		Expect(spec).ToNot(ContainSubstring(expression))
	})

	It("writes a header modifier value of one weighted backend as text", func() {
		header := []gwAPIv1.HTTPHeader{{Name: "X-Copy", Value: expression}}
		spec := generated(func(rule *gwAPIv1.HTTPRouteRule) {
			set, add := rule.BackendRefs[0], rule.BackendRefs[0]
			set.Filters = []gwAPIv1.HTTPRouteFilter{{
				Type:                  gwAPIv1.HTTPRouteFilterRequestHeaderModifier,
				RequestHeaderModifier: &gwAPIv1.HTTPHeaderFilter{Set: header},
			}}
			add.Filters = []gwAPIv1.HTTPRouteFilter{{
				Type:                  gwAPIv1.HTTPRouteFilterRequestHeaderModifier,
				RequestHeaderModifier: &gwAPIv1.HTTPHeaderFilter{Add: header},
			}}
			rule.BackendRefs = []gwAPIv1.HTTPBackendRef{set, add}
		})

		Expect(strings.Count(spec, asText)).To(Equal(2))
		Expect(spec).ToNot(ContainSubstring(expression))
	})

	pathModifiers := []TableEntry{
		Entry("full path", &gwAPIv1.HTTPPathModifier{
			Type: gwAPIv1.FullPathHTTPPathModifier, ReplaceFullPath: ptr.To("/" + expression),
		}, "/"+asPath),
		Entry("prefix", &gwAPIv1.HTTPPathModifier{
			Type: gwAPIv1.PrefixMatchHTTPPathModifier, ReplacePrefixMatch: ptr.To("/" + expression),
		}, "/"+asPath+"{#request.pathInfo}"),
		Entry("full path without a brace", &gwAPIv1.HTTPPathModifier{
			Type: gwAPIv1.FullPathHTTPPathModifier, ReplaceFullPath: ptr.To("/v2/orders"),
		}, "/v2/orders"),
		Entry("prefix without a brace", &gwAPIv1.HTTPPathModifier{
			Type: gwAPIv1.PrefixMatchHTTPPathModifier, ReplacePrefixMatch: ptr.To("/v2"),
		}, "/v2{#request.pathInfo}"),
	}

	DescribeTable("writes a rewritten path as text",
		func(path *gwAPIv1.HTTPPathModifier, expected string) {
			spec := generated(func(rule *gwAPIv1.HTTPRouteRule) {
				rule.Filters = []gwAPIv1.HTTPRouteFilter{{
					Type:       gwAPIv1.HTTPRouteFilterURLRewrite,
					URLRewrite: &gwAPIv1.HTTPURLRewriteFilter{Path: path},
				}}
			})

			Expect(spec).To(ContainSubstring(":" + expected + `"`))
			Expect(spec).ToNot(ContainSubstring(expression))
		},
		pathModifiers,
	)

	DescribeTable("writes a redirect path as text",
		func(path *gwAPIv1.HTTPPathModifier, expected string) {
			spec := generated(func(rule *gwAPIv1.HTTPRouteRule) {
				rule.BackendRefs = nil
				rule.Filters = []gwAPIv1.HTTPRouteFilter{{
					Type: gwAPIv1.HTTPRouteFilterRequestRedirect,
					RequestRedirect: &gwAPIv1.HTTPRequestRedirectFilter{
						Scheme: ptr.To("https"), Hostname: ptr.To(gwAPIv1.PreciseHostname("example.com")), Path: path,
					},
				}}
			})

			Expect(spec).To(ContainSubstring("https://example.com"))
			Expect(spec).To(ContainSubstring(expected + `"`))
			Expect(spec).ToNot(ContainSubstring(expression))
		},
		pathModifiers,
	)
})

// asJSON returns value as the API server gets it, without the HTML escapes of encoding/json.
func asJSON(value any) string {
	buf := &bytes.Buffer{}
	encoder := json.NewEncoder(buf)
	encoder.SetEscapeHTML(false)
	ExpectWithOffset(1, encoder.Encode(value)).To(Succeed())
	return buf.String()
}
