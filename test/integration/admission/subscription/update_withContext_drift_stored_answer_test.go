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

package subscription

import (
	"context"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	admission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/subscription"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
	apimtest "github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/random"
)

// GKO-3504: the status keeps APIM's answer at the last write, and drift compares APIM with it instead of the previous
// version of the resource. The answer is the subscription as a GET reads it back.
var _ = Describe("Validate subscription drift against APIM's answer at the last write", labels.WithContext, func() {
	ctx := context.Background()
	admissionCtrl := admission.NewAdmissionCtrl()

	It("should keep APIM's answer, as a GET reads it, in the status after the first sync", func() {
		fixtures := subscribedApplication()

		stored := storedSubscription(fixtures.Subscription)

		apim := apimtest.NewClient(ctx)
		read, err := apim.Subscriptions.GetByHRID(
			refs.NewNamespacedNameFromObject(fixtures.APIv4).HRID(),
			refs.NewNamespacedNameFromObject(fixtures.Subscription).HRID(),
		)
		Expect(err).ToNot(HaveOccurred())
		Expect(stored).To(Equal(read))
	})

	It("should admit an update when APIM only holds what it stored at the last write", func() {
		fixtures := subscribedApplication()

		By("changing the subscription end date only")
		newSub := fixtures.Subscription.DeepCopy()
		newSub.Spec.EndingAt = new("2070-01-01T00:00:00Z")

		warnings, err := admissionCtrl.ValidateUpdate(ctx, fixtures.Subscription, newSub)
		Expect(err).ToNot(HaveOccurred())
		Expect(warnings).To(BeEmpty(), "drift compared the stored answer rather than skipping")
	})
})

func subscribedApplication() *fixture.Objects {
	GinkgoHelper()
	fixtures := fixture.
		Builder().
		WithAPIv4(constants.ApiV4WithJWTPlanFile).
		WithApplication(constants.ApplicationWithClientIDFile).
		WithSubscription(constants.SubscriptionFile).
		WithContext(constants.ContextWithCredentialsFile).
		Build()
	clientID := random.GetName()
	fixtures.Application.Spec.Settings.App.ClientID = &clientID
	fixtures.Subscription.Namespace = constants.Namespace
	fixtures.Subscription.Spec.API.Namespace = constants.Namespace
	fixtures.Subscription.Spec.App.Namespace = constants.Namespace
	return fixtures.Apply()
}

func storedSubscription(sub *v1alpha1.Subscription) sdk.SubscriptionState {
	GinkgoHelper()
	payload := sub.GetRemotePayload()
	Expect(payload).ToNot(BeEmpty())
	var state sdk.SubscriptionState
	Expect(remote.Decode(payload, &state)).To(Succeed())
	return state
}
