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

package sharedpolicygroups

import (
	"context"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	admission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/policygroups"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/assert"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
)

// GKO-3504: the status keeps APIM's answer at the last write, and drift compares APIM with it instead of the previous
// version of the resource. The answer holds the step configuration as APIM stored it, plugin defaults included
// (GKO-3454).
var _ = Describe("Validate shared policy group drift against APIM's answer at the last write", labels.WithContext, func() {
	ctx := context.Background()
	admissionCtrl := admission.NewAdmissionCtrl()

	It("should keep APIM's answer in the status after the first sync", func() {
		fixtures := applySharedPolicyGroup()

		stored := storedSharedPolicyGroup(fixtures.SharedPolicyGroup)

		Expect(stored.Name).To(Equal(fixtures.SharedPolicyGroup.Spec.Name))
		Expect(stored.Steps).To(HaveLen(1))
		Expect(stored.Steps[0].Configuration).ToNot(BeNil())
		Expect(stored.Steps[0].Configuration.Object).To(HaveKeyWithValue("addHeaders", true))
	})

	It("should admit an update whose resource already holds the change made in APIM", func() {
		fixtures := applySharedPolicyGroup()

		By("changing the description in APIM")
		changeInAPIM(ctx, fixtures.SharedPolicyGroup, func(spg *v1alpha1.SharedPolicyGroup) {
			spg.Spec.Description = new("remote updated description")
		})

		By("applying the same description from the resource")
		newSpg := fixtures.SharedPolicyGroup.DeepCopy()
		newSpg.Spec.Description = new("remote updated description")

		warnings, err := admissionCtrl.ValidateUpdate(ctx, fixtures.SharedPolicyGroup, newSpg)
		Expect(err).ToNot(HaveOccurred())
		Expect(warnings).ToNot(ContainElement(ContainSubstring("drift detection skipped")), "drift was compared")
	})

	It("should admit an update after APIM set a step field the resource leaves out", func() {
		fixtures := applySharedPolicyGroup()
		Expect(fixtures.SharedPolicyGroup.Spec.Steps[0].Condition).To(BeNil())

		By("setting a step condition in APIM")
		changeInAPIM(ctx, fixtures.SharedPolicyGroup, func(spg *v1alpha1.SharedPolicyGroup) {
			spg.Spec.Steps[0].Condition = new("{#request.headers['x-console'] != null}")
		})

		By("changing the description in the resource")
		newSpg := fixtures.SharedPolicyGroup.DeepCopy()
		newSpg.Spec.Description = new("local CRD description")

		warnings, err := admissionCtrl.ValidateUpdate(ctx, fixtures.SharedPolicyGroup, newSpg)
		Expect(err).ToNot(HaveOccurred())
		Expect(warnings).ToNot(ContainElement(ContainSubstring("drift detection skipped")), "drift was compared")
	})

	It("should refuse an update after APIM changed a step field the resource sets, naming that step", func() {
		fixtures := applySharedPolicyGroup()

		By("changing the step description in APIM")
		changeInAPIM(ctx, fixtures.SharedPolicyGroup, func(spg *v1alpha1.SharedPolicyGroup) {
			spg.Spec.Steps[0].Description = new("console description")
		})

		By("changing the description in the resource")
		newSpg := fixtures.SharedPolicyGroup.DeepCopy()
		newSpg.Spec.Description = new("local CRD description")

		_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.SharedPolicyGroup, newSpg)
		Expect(assert.DriftDetected(
			"--- GKO\n+++ Remote\n@@\n-steps[0].description: k8s rate limit\n+steps[0].description: console description", err,
		)).To(Succeed())
	})
})

func applySharedPolicyGroup() *fixture.Objects {
	GinkgoHelper()
	return fixture.Builder().
		WithSharedPolicyGroups(constants.SharedPolicyGroupsFile).
		WithContext(constants.ContextWithCredentialsFile).
		Build().
		Apply()
}

// changeInAPIM writes the shared policy group to APIM with change applied, bypassing the operator, as a console user
// would.
func changeInAPIM(ctx context.Context, spg *v1alpha1.SharedPolicyGroup, change func(*v1alpha1.SharedPolicyGroup)) {
	GinkgoHelper()
	changed := spg.DeepCopy()
	changed.PopulateIDs(nil, true)
	change(changed)
	_, err := apim.NewClient(ctx).SharedPolicyGroup.CreateOrUpdate(changed)
	Expect(err).ToNot(HaveOccurred())
}

func storedSharedPolicyGroup(spg *v1alpha1.SharedPolicyGroup) sdk.SharedPolicyGroupState {
	GinkgoHelper()
	payload := spg.GetRemotePayload()
	Expect(payload).ToNot(BeEmpty())
	var state sdk.SharedPolicyGroupState
	Expect(remote.Decode(payload, &state)).To(Succeed())
	return state
}
