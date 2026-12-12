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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/errors"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/assert"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/manager"
)

// The integration cluster runs no admission webhook: a Gravitee Cloud context is stored with only
// spec.cloud.secretRef, as on an install with manager.webhook.enabled=false.
var _ = Describe("Cloud token Secret", labels.WithContext, func() {
	timeout := constants.EventualTimeout

	interval := constants.Interval

	ctx := context.Background()

	It("should keep the Cloud token Secret of a context the webhook did not complete until the context is deleted",
		func() {
			fixtures := fixture.Builder().
				AddSecret(constants.ContextCloudTokenSecretFile).
				WithContext(constants.ContextCloudWithSecretRefFile).
				Build()

			secret := fixtures.Secrets[0]
			secret.Name += fixtures.GetGeneratedSuffix()
			fixtures.Context.Spec.Cloud.SecretRef.Name = secret.Name

			fixtures.Apply()

			By("expecting the context to hold the Cloud token Secret")

			Expect(fixtures.Context.Spec.Auth).To(BeNil())

			Eventually(func() error {
				if err := manager.GetLatest(ctx, secret); err != nil {
					return err
				}
				return assert.HasFinalizer(secret, core.ManagementContextSecretFinalizer)
			}, timeout, interval).Should(Succeed())

			By("deleting the Cloud token Secret")

			Expect(manager.Client().Delete(ctx, secret)).To(Succeed())

			By("expecting to still find the Secret")

			Consistently(func() error {
				return manager.GetLatest(ctx, secret)
			}, constants.ConsistentTimeout, interval).Should(Succeed())

			By("deleting the management context")

			Expect(manager.Client().Delete(ctx, fixtures.Context)).To(Succeed())

			By("expecting the Secret to have been deleted")

			Eventually(func() error {
				kErr := manager.GetLatest(ctx, secret)
				if errors.IsNotFound(kErr) {
					return nil
				}
				return assert.Equals("error", "[NOT FOUND]", kErr)
			}, timeout, interval).Should(Succeed())
		})
})
