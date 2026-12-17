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
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/mctx"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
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

var _ = Describe("Validate create", labels.WithContext, func() {
	timeout := constants.EventualTimeout
	interval := constants.Interval
	ctx := context.Background()
	admissionCtrl := mctx.AdmissionCtrl{}

	deny := func(denied bool) {
		previous := env.Config.DenyCrossNamespaceSecretRefs
		env.Config.DenyCrossNamespaceSecretRefs = denied
		DeferCleanup(func() { env.Config.DenyCrossNamespaceSecretRefs = previous })
	}

	withSecretInOtherNamespace := func() *fixture.Objects {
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
		fixtures.Context.Spec.Auth.SecretRef = &refs.NamespacedName{Name: secret.Name, Namespace: secret.Namespace}
		return fixtures
	}

	It("should accept a Secret in another namespace by default", func() {
		deny(false)
		fixtures := withSecretInOtherNamespace()

		Eventually(func() error {
			_, err := admissionCtrl.ValidateCreate(ctx, fixtures.Context)
			return err
		}, timeout, interval).Should(Succeed())
	})

	It("should return error for a Secret in another namespace when cross-namespace Secret refs are denied", func() {
		deny(true)
		fixtures := withSecretInOtherNamespace()

		Consistently(func() error {
			_, err := admissionCtrl.ValidateCreate(ctx, fixtures.Context)
			return err
		}, constants.ConsistentTimeout, interval).Should(MatchError(And(
			ContainSubstring("is not in namespace ["+fixtures.Context.Namespace+"]"),
			ContainSubstring("cross-namespace Secret refs are denied"),
		)))
	})
})
