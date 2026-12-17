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

package dynamic

import (
	"context"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s/dynamic"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Resolving a Secret", func() {
	It("records its values in the Secret read recorder", func() {
		ctx, reads := k8s.WithSecretReads(context.Background())

		_, err := dynamic.ResolveSecret(ctx, &refs.NamespacedName{Name: "creds"}, "default")

		Expect(err).NotTo(HaveOccurred())
		Expect(reads()).To(ConsistOf("s3cret"))
	})
})

var _ = Describe("Resolving a Secret in another namespace", func() {
	ctx := context.Background()

	deny := func(denied bool) {
		previous := env.Config.DenyCrossNamespaceSecretRefs
		env.Config.DenyCrossNamespaceSecretRefs = denied
		DeferCleanup(func() { env.Config.DenyCrossNamespaceSecretRefs = previous })
	}

	It("resolves it by default", func() {
		deny(false)

		_, err := dynamic.ResolveSecret(ctx, &refs.NamespacedName{Name: "creds", Namespace: "default"}, "team-a")

		Expect(err).NotTo(HaveOccurred())
	})

	It("refuses it when cross-namespace Secret refs are denied", func() {
		deny(true)

		_, err := dynamic.ResolveSecret(ctx, &refs.NamespacedName{Name: "creds", Namespace: "default"}, "team-a")

		Expect(err).To(MatchError(dynamic.ErrRefInOtherNamespace))
		Expect(err).To(MatchError(ContainSubstring(
			"Secret [default/creds] is not in namespace [team-a]: cross-namespace Secret refs are denied")))
	})

	DescribeTable("resolves a ref in the resource's namespace when cross-namespace Secret refs are denied",
		func(namespace string) {
			deny(true)

			_, err := dynamic.ResolveSecret(ctx, &refs.NamespacedName{Name: "creds", Namespace: namespace}, "default")

			Expect(err).NotTo(HaveOccurred())
		},
		Entry("namespace named", "default"),
		Entry("namespace left out", ""),
	)
})
