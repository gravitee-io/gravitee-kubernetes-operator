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

package apipath_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/search"
)

var _ = Describe("Context path index", func() {
	var v2Index, v4Index client.IndexerFunc

	BeforeEach(func() {
		idx := indexers()
		v2Index = idx[search.ApiContextPathField.String()]
		v4Index = idx[search.ApiV4ContextPathField.String()]
		Expect(v2Index).ToNot(BeNil())
		Expect(v4Index).ToNot(BeNil())
	})

	Describe("ApiDefinition", func() {
		It("indexes a virtual host path cleaned", func() {
			Expect(v2Index(v2API("ns", "api", virtualHost("", "/a/")))).To(ConsistOf("/a"))
		})

		It("indexes a virtual host with a host as host/path", func() {
			Expect(v2Index(v2API("ns", "api", virtualHost("api.example.com", "/a")))).
				To(ConsistOf("api.example.com/a"))
		})

		It("indexes two virtual hosts with the same cleaned path once", func() {
			Expect(v2Index(v2API("ns", "api", virtualHost("", "/a"), virtualHost("", "/a/")))).
				To(ConsistOf("/a"))
		})

		It("indexes nothing without a proxy", func() {
			Expect(v2Index(v2API("ns", "api"))).To(BeEmpty())
		})
	})

	Describe("ApiV4Definition", func() {
		It("indexes HTTP listener paths, with and without host", func() {
			api := v4API("ns", "api", httpListener(
				listenerPath("", "/a/"),
				listenerPath("api.example.com", "/b"),
			))
			Expect(v4Index(api)).To(ConsistOf("/a", "api.example.com/b"))
		})

		It("indexes TCP listener hosts", func() {
			api := v4API("ns", "api", tcpListener("tcp.example.com", "other.example.com"))
			Expect(v4Index(api)).To(ConsistOf("tcp.example.com", "other.example.com"))
		})

		It("indexes nothing without listeners", func() {
			Expect(v4Index(v4API("ns", "api"))).To(BeEmpty())
		})
	})
})
