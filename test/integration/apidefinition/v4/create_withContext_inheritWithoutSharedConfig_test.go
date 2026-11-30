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
	"fmt"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v4 "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/v4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/utils"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/assert"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/manager"
)

var _ = Describe("Create", labels.WithContext, func() {
	timeout := constants.EventualTimeout
	interval := constants.Interval
	ctx := context.Background()

	It("should stop an API whose endpoint inherits a missing shared configuration, without calling APIM", func() {
		fixtures := fixture.
			Builder().
			WithAPIv4(constants.ApiV4WithContextFile).
			WithContext(constants.ContextWithSecretFile).
			Build()

		// No sharedConfiguration at all, as GKO 4.11 synced it: APIM refuses a null one only.
		group := v4.NewHttpEndpointGroup("default-group")
		group.SharedConfig = nil
		endpoint := v4.NewHttpEndpoint("default")
		endpoint.Inherit = true
		endpoint.Config = utils.ToGenericStringMap(map[string]interface{}{"target": "https://api.gravitee.io/echo"})
		group.Endpoints = []*v4.Endpoint{endpoint}
		fixtures.APIv4.Spec.EndpointGroups = []*v4.EndpointGroup{group}

		By("creating the API with no webhook, as the integration suites run")

		fixtures.Apply()

		By("expecting the API to fail with the webhook's message")

		Expect(assert.ApiV4Failed(fixtures.APIv4)).To(Succeed())
		accepted := k8s.MapConditions(fixtures.APIv4.Status.Conditions)[k8s.ConditionAccepted]
		Expect(accepted.Message).To(ContainSubstring(fmt.Sprintf(
			"Endpoint [default] in EndpointGroup [default-group] of API [%s] has inheritConfiguration set to true "+
				"but the EndpointGroup does not define a sharedConfiguration to inherit from",
			fixtures.APIv4.Spec.Name,
		)))

		By("expecting no API in APIM")

		apimClient := apim.NewClient(ctx)
		hrid := refs.NewNamespacedNameFromObject(fixtures.APIv4).HRID()
		Eventually(func() error {
			_, apiErr := apimClient.APIs.GetV4ByHRID(hrid)
			return assert.NotFoundError(apiErr)
		}, timeout, interval).Should(Succeed())

		By("expecting no retry: the update attempts and the status stay as they are")

		// Each reconcile records an UpdateStarted event; repeated ones are aggregated into one event with a count.
		updateAttempts := func() (int32, error) {
			events := &corev1.EventList{}
			if err := manager.Client().List(ctx, events,
				client.InNamespace(fixtures.APIv4.Namespace),
				client.MatchingFields{"involvedObject.name": fixtures.APIv4.Name},
			); err != nil {
				return 0, err
			}
			var count int32
			for _, event := range events.Items {
				if event.Reason == "UpdateStarted" {
					count += max(event.Count, 1)
				}
			}
			return count, nil
		}
		Eventually(updateAttempts, timeout, interval).Should(BeNumerically(">=", 1))
		attempts, err := updateAttempts()
		Expect(err).ToNot(HaveOccurred())
		Consistently(updateAttempts, 30*time.Second, interval).Should(Equal(attempts))

		status := fixtures.APIv4.Status.DeepCopy()
		Consistently(func() (*v1alpha1.ApiV4DefinitionStatus, error) {
			latest := fixtures.APIv4.DeepCopy()
			if err := manager.GetLatest(ctx, latest); err != nil {
				return nil, err
			}
			return &latest.Status, nil
		}, 5*time.Second, interval).Should(Equal(status))
	})
})
