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

package managementcontext

import (
	"context"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/manager"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/random"
	coreV1 "k8s.io/api/core/v1"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Create", labels.WithContext, func() {
	timeout := constants.EventualTimeout
	interval := constants.Interval
	ctx := context.Background()

	deny := func(denied bool) {
		previous := env.Config.DenyCrossNamespaceSecretRefs
		env.Config.DenyCrossNamespaceSecretRefs = denied
		DeferCleanup(func() { env.Config.DenyCrossNamespaceSecretRefs = previous })
	}

	// withSecretInOtherNamespace creates a ManagementContext whose auth.secretRef names a Secret in a new namespace.
	withSecretInOtherNamespace := func() (*v1alpha1.ManagementContext, *coreV1.Secret) {
		fixtures := fixture.Builder().
			AddSecret(constants.ContextSecretFile).
			WithContext(constants.ContextWithSecretFile).
			Build()

		namespace := &coreV1.Namespace{ObjectMeta: metaV1.ObjectMeta{Name: "mctx-" + random.GetSuffix()}}
		Expect(manager.Client().Create(ctx, namespace)).To(Succeed())
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(manager.Client().Delete(ctx, namespace))).To(Succeed())
		})

		secret := fixtures.Secrets[0]
		secret.Namespace = namespace.Name
		Expect(manager.Client().Create(ctx, secret)).To(Succeed())

		mCtx := fixtures.Context
		mCtx.Spec.Auth.SecretRef = &refs.NamespacedName{Name: secret.Name, Namespace: secret.Namespace}
		Expect(manager.Client().Create(ctx, mCtx)).To(Succeed())
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(manager.Client().Delete(ctx, mCtx))).To(Succeed())
		})
		return mCtx, secret
	}

	secretFinalizers := func(secret *coreV1.Secret) func() []string {
		return func() []string {
			latest := &coreV1.Secret{}
			Expect(manager.Client().Get(ctx, client.ObjectKeyFromObject(secret), latest)).To(Succeed())
			return latest.Finalizers
		}
	}

	It("should reference a Secret in another namespace by default", func() {
		deny(false)
		_, secret := withSecretInOtherNamespace()

		Eventually(secretFinalizers(secret), timeout, interval).Should(ContainElement(core.ManagementContextSecretFinalizer))
	})

	It("should not reference a Secret in another namespace when cross-namespace Secret refs are denied", func() {
		deny(true)
		mCtx, secret := withSecretInOtherNamespace()

		By("expecting the context to report the Secret ref as unresolved")

		Eventually(func(g Gomega) {
			g.Expect(manager.GetLatest(ctx, mCtx)).To(Succeed())
			resolved := k8s.GetCondition(mCtx, k8s.ConditionResolvedRefs)
			g.Expect(resolved).NotTo(BeNil())
			g.Expect(resolved.Status).To(Equal(metaV1.ConditionFalse))
			g.Expect(resolved.Message).To(ContainSubstring("cross-namespace Secret refs are denied"))
		}, timeout, interval).Should(Succeed())

		By("expecting the Secret to carry no finalizer")

		Expect(secretFinalizers(secret)()).NotTo(ContainElement(core.ManagementContextSecretFinalizer))
	})
})
