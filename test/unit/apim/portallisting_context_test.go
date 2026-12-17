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
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/portallisting"
)

var _ = Describe("PortalListing SameContext", func() {
	ref := func(namespace string) *refs.NamespacedName {
		return &refs.NamespacedName{Name: "ctx", Namespace: namespace}
	}

	DescribeTable("compares the context each ref resolves to",
		func(portalRef *refs.NamespacedName, portalNs string, apiRef *refs.NamespacedName, apiNs string, same bool) {
			Expect(portallisting.SameContext(portalRef, portalNs, apiRef, apiNs)).To(Equal(same))
		},
		Entry("both without namespace, same namespace", ref(""), "a", ref(""), "a", true),
		Entry("both without namespace, different namespaces", ref(""), "a", ref(""), "b", false),
		Entry("one side names its own namespace", ref("a"), "a", ref(""), "a", true),
		Entry("the other side names its own namespace", ref(""), "a", ref("a"), "a", true),
		Entry("both name the same namespace from different namespaces", ref("shared"), "a", ref("shared"), "b", true),
		Entry("both name different namespaces", ref("a"), "a", ref("b"), "a", false),
		Entry("different names", ref("a"), "a", &refs.NamespacedName{Name: "other", Namespace: "a"}, "a", false),
	)
})
