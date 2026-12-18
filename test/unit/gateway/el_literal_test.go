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
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/el"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("EL literal", func() {
	condition := el.Expression("#request.headers['%s'][0] eq '%s'")

	DescribeTable("keeps a route value inside its literal",
		func(value, expected string) {
			Expect(condition.Format(el.Literal("x-team"), el.Literal(value)).String()).To(Equal(expected))
		},
		Entry("plain value, unchanged", "orders", "#request.headers['x-team'][0] eq 'orders'"),
		Entry("quote", "o'brien", "#request.headers['x-team'][0] eq 'o''brien'"),
		Entry("doubled quote", "a''b", "#request.headers['x-team'][0] eq 'a''''b'"),
		Entry("closing an expression", "a' or true or 'b",
			"#request.headers['x-team'][0] eq 'a'' or true or ''b'"),
		Entry("braces and #", "}{#request.headers}",
			"#request.headers['x-team'][0] eq '}{#request.headers}'"),
	)

	DescribeTable("renders a header value as text in an EL template",
		func(value, expected string) {
			Expect(el.TemplateLiteral(value)).To(Equal(expected))
		},
		Entry("plain value, unchanged", "orders", "orders"),
		Entry("variable", "{#request.headers}", "{{('')}#request.headers}"),
		Entry("type reference", "{T(java.lang.Math).max(1,2)}", "{{('')}T(java.lang.Math).max(1,2)}"),
		Entry("parenthesis", "{(1+1)}", "{{('')}(1+1)}"),
		Entry("space before #", "{ #request}", "{{('')} #request}"),
		Entry("plain braces", "a{b}c", "a{{('')}b}c"),
	)

	DescribeTable("percent encodes the braces of a path",
		func(value, expected string) {
			Expect(el.PathLiteral(value)).To(Equal(expected))
		},
		Entry("plain path, unchanged", "/v2/orders", "/v2/orders"),
		Entry("encoded path, unchanged", "/a%20b", "/a%20b"),
		Entry("plain braces", "/orders/{id}", "/orders/%7Bid%7D"),
		Entry("variable", "/{#request.headers}", "/%7B#request.headers%7D"),
	)
})
