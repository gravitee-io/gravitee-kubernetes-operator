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

package v4

import (
	"context"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/base"
	v4 "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/v4"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/assert"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/manager"
)

var _ = Describe("Create", labels.WithoutContext, func() {
	timeout := constants.EventualTimeout
	interval := constants.Interval

	ctx := context.Background()

	It("should leave alone a ConfigMap named after the API that the operator did not write", func() {
		fixtures := fixture.Builder().
			WithAPIv4(constants.ApiV4).
			Build()

		fixtures.APIv4.Spec.DefinitionContext = v4.NewDefaultKubernetesContext()
		fixtures.APIv4.Spec.DefinitionContext.SyncFrom = v4.OriginKubernetes

		key := types.NamespacedName{Name: fixtures.APIv4.Name, Namespace: fixtures.APIv4.Namespace}
		data := map[string]string{"app.properties": "kept"}

		By("creating a ConfigMap with the name of the API")

		Expect(manager.Client().Create(ctx, &v1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
			Data:       data,
		})).To(Succeed())
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(manager.Client().Delete(ctx, &v1.ConfigMap{
				ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
			}))).To(Succeed())
		})

		fixtures.Apply()

		By("expecting the API to be rejected and the ConfigMap unchanged")

		Eventually(func() error {
			if err := manager.GetLatest(ctx, fixtures.APIv4); err != nil {
				return err
			}
			return assert.ApiV4Rejected(fixtures.APIv4)
		}, timeout, interval).Should(Succeed())

		cm := &v1.ConfigMap{}
		Expect(manager.Client().Get(ctx, key, cm)).To(Succeed())
		Expect(cm.Data).To(Equal(data))

		By("stopping the API, expecting the ConfigMap to be kept")

		updated := fixtures.APIv4.DeepCopy()
		updated.Spec.State = base.StateStopped
		Eventually(func() error {
			return manager.UpdateSafely(ctx, updated)
		}, timeout, interval).Should(Succeed())

		Consistently(func() error {
			return manager.Client().Get(ctx, key, cm)
		}, constants.ConsistentTimeout, interval).Should(Succeed())
		Expect(cm.Data).To(Equal(data))
	})
})
