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

package amcontext

import (
	"context"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/manager"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/random"

	coreV1 "k8s.io/api/core/v1"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("AMContext Secret in another namespace", func() {
	timeout := constants.EventualTimeout
	interval := constants.Interval
	ctx := context.Background()

	var secret *coreV1.Secret

	deny := func(denied bool) {
		previous := env.Config.DenyCrossNamespaceSecretRefs
		env.Config.DenyCrossNamespaceSecretRefs = denied
		DeferCleanup(func() { env.Config.DenyCrossNamespaceSecretRefs = previous })
	}

	createContext := func() *v1alpha1.AMContext {
		amCtx := fixture.Builder().WithAMContext(constants.AMContextFile).Build().AMContext
		amCtx.Spec.Auth.SecretRef = &refs.NamespacedName{Name: secret.Name, Namespace: secret.Namespace}
		Expect(manager.Client().Create(ctx, amCtx)).To(Succeed())
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(manager.Client().Delete(ctx, amCtx))).To(Succeed())
			Eventually(func() bool {
				return manager.Client().Get(ctx, client.ObjectKeyFromObject(amCtx), &v1alpha1.AMContext{}) != nil
			}, timeout, interval).Should(BeTrue())
		})
		return amCtx
	}

	secretFinalizers := func() []string {
		latest := &coreV1.Secret{}
		Expect(manager.Client().Get(ctx, client.ObjectKeyFromObject(secret), latest)).To(Succeed())
		return latest.Finalizers
	}

	BeforeEach(func() {
		namespace := &coreV1.Namespace{ObjectMeta: metaV1.ObjectMeta{Name: random.GetName()}}
		Expect(manager.Client().Create(ctx, namespace)).To(Succeed())
		secret = &coreV1.Secret{
			ObjectMeta: metaV1.ObjectMeta{Name: random.GetName(), Namespace: namespace.Name},
			Data:       map[string][]byte{"bearerToken": []byte("admin-token")},
		}
		Expect(manager.Client().Create(ctx, secret)).To(Succeed())
		// Registered first, so it runs after the AMContext is gone and has released the Secret.
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(manager.Client().Delete(ctx, secret))).To(Succeed())
		})
	})

	It("should reference it by default", func() {
		deny(false)
		createContext()

		Eventually(secretFinalizers, timeout, interval).Should(ContainElement(core.AMContextSecretFinalizer))
	})

	It("should refuse it when cross-namespace Secret refs are denied", func() {
		deny(true)
		amCtx := createContext()

		Eventually(func(g Gomega) {
			g.Expect(manager.GetLatest(ctx, amCtx)).To(Succeed())
			resolved := k8s.GetCondition(amCtx, k8s.ConditionResolvedRefs)
			g.Expect(resolved).NotTo(BeNil())
			g.Expect(resolved.Status).To(Equal(metaV1.ConditionFalse))
			g.Expect(resolved.Message).To(ContainSubstring("cross-namespace Secret refs are denied"))
		}, timeout, interval).Should(Succeed())

		Expect(secretFinalizers()).NotTo(ContainElement(core.AMContextSecretFinalizer))
	})
})
