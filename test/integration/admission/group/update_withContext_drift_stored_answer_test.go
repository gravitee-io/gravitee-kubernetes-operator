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

package group

import (
	"context"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/group"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	admission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/group"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/assert"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
)

// GKO-3504 (GKO-3413 for Group): the status keeps APIM's answer at the last write, and drift compares APIM with it
// instead of the previous version of the resource. A default member role APIM does not know is reported as a
// warning and left out of the group: the stored answer holds the group without it, so it is not drift.
var _ = Describe("Validate group drift against APIM's answer at the last write", labels.WithContext, func() {
	BeforeEach(apim.SkipUnlessAnswersStoredState)

	ctx := context.Background()
	admissionCtrl := admission.NewAdmissionCtrl()

	It("should keep APIM's answer, without the role it does not know, in the status after the first sync", func() {
		fixtures := groupWithUnknownDefaultRole()

		stored := storedGroup(fixtures.Group)

		Expect(stored.Name).To(Equal(fixtures.Group.Spec.Name))
		Expect(stored.DefaultMemberRoles).ToNot(BeNil())
		Expect(stored.DefaultMemberRoles.Api).To(BeNil())
	})

	It("should admit an update when APIM only holds what it stored at the last write", func() {
		fixtures := groupWithUnknownDefaultRole()

		By("changing the group name only")
		newGroup := fixtures.Group.DeepCopy()
		newGroup.Spec.Name = "updated name"

		_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.Group, newGroup)
		Expect(err).ToNot(HaveOccurred())
	})

	It("should refuse an update after a change in APIM, naming that change only", func() {
		fixtures := groupWithUnknownDefaultRole()

		By("changing the group name in APIM")
		changeInAPIM(ctx, fixtures.Group, func(grp *v1alpha1.Group) { grp.Spec.Name = "remote updated name" })

		By("changing the group name in the resource to another value")
		newGroup := fixtures.Group.DeepCopy()
		newGroup.Spec.Name = "local CRD name"

		_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.Group, newGroup)
		Expect(assert.DriftDetected(
			"--- GKO\n+++ Remote\n@@\n-name: local CRD name\n+name: remote updated name", err,
		)).To(Succeed())
	})

	It("should admit an update whose resource already holds the change made in APIM", func() {
		fixtures := groupWithUnknownDefaultRole()

		By("changing the group name in APIM")
		changeInAPIM(ctx, fixtures.Group, func(grp *v1alpha1.Group) { grp.Spec.Name = "remote updated name" })

		By("applying the same name from the resource")
		newGroup := fixtures.Group.DeepCopy()
		newGroup.Spec.Name = "remote updated name"

		_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.Group, newGroup)
		Expect(err).ToNot(HaveOccurred())
	})
})

// groupWithUnknownDefaultRole applies a group whose default API role is one APIM does not know.
func groupWithUnknownDefaultRole() *fixture.Objects {
	GinkgoHelper()
	fixtures := fixture.Builder().
		WithGroup(constants.GroupFile).
		WithContext(constants.ContextWithCredentialsFile).
		Build()
	fixtures.Group.Spec.DefaultMemberRoles = &group.DefaultMemberRoles{API: "GKO_3504_UNKNOWN_ROLE"}
	return fixtures.Apply()
}

// changeInAPIM writes the group to APIM with change applied, bypassing the operator, as a console user would.
func changeInAPIM(ctx context.Context, grp *v1alpha1.Group, change func(*v1alpha1.Group)) {
	GinkgoHelper()
	changed := grp.DeepCopy()
	changed.PopulateIDs(nil, true)
	change(changed)
	Expect(apim.NewClient(ctx).ImportGroup(ctx, changed)).To(Succeed())
}

func storedGroup(grp *v1alpha1.Group) sdk.GroupState {
	GinkgoHelper()
	payload := grp.GetRemotePayload()
	Expect(payload).ToNot(BeEmpty())
	var state sdk.GroupState
	Expect(remote.Decode(payload, &state)).To(Succeed())
	return state
}
