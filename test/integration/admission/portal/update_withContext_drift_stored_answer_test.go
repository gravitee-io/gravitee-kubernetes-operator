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

package portal

import (
	"context"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	nav "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/navigation"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	admission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/portal"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/assert"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
)

// GKO-3413, through GKO-3504: APIM turns the deprecated navigation into the top navbar. The status keeps APIM's
// answer at the last write, and drift compares APIM with it, so the conversion is not drift; a change made in APIM
// still is.
var _ = Describe("Validate drift against APIM's answer at the last write", labels.WithContext, func() {
	BeforeEach(apim.SkipUnlessAnswersStoredState)

	ctx := context.Background()
	admissionCtrl := admission.AdmissionCtrl{}

	It("should keep APIM's answer, converted navigation included, in the status after the first sync", func() {
		fixtures := portalOnDeprecatedNavigation()

		stored := storedAnswer(fixtures.Portal)

		Expect(stored.Structure).ToNot(BeNil())
		Expect(paths(stored.Structure.TopNavbar)).To(Equal([]string{"/projects/alpha", "/projects/beta"}))
		Expect(stored.Navigation).To(Equal(stored.Structure.TopNavbar))
	})

	It("should admit an update of a portal whose navigation APIM converted", func() {
		fixtures := portalOnDeprecatedNavigation()

		By("changing the portal name only")
		newPortal := fixtures.Portal.DeepCopy()
		setName(newPortal, updatedName)

		_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.Portal, newPortal)
		Expect(err).ToNot(HaveOccurred())
	})

	It("should refuse an update after the portal was renamed in APIM, naming that change only", func() {
		fixtures := portalOnDeprecatedNavigation()

		By("renaming the portal in APIM, then in the resource to another name")
		validateNameDrift(ctx, admissionCtrl, fixtures.Portal, fixtures.Portal.DeepCopy())
	})

	It("should refuse an update after a declared entry was changed in APIM", func() {
		fixtures := portalOnDeprecatedNavigation()

		By("changing the display name of a declared entry in APIM")
		inAPIM := fixtures.Portal.DeepCopy()
		inAPIM.Spec.Navigation[0].DisplayName = new("Changed in APIM")
		_, err := apim.NewClient(ctx).Portals.CreateOrUpdate(inAPIM, nil)
		Expect(err).ToNot(HaveOccurred())

		By("changing the portal name only")
		newPortal := fixtures.Portal.DeepCopy()
		setName(newPortal, updatedName)

		Eventually(func() error {
			_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.Portal, newPortal)
			return assert.DriftDetected("--- GKO\n+++ Remote\n@@\n"+
				"-navigation[0].displayName: Alpha\n"+
				"+navigation[0].displayName: Changed in APIM", err)
		}, constants.EventualTimeout, constants.Interval).Should(Succeed())
	})
})

// portalOnDeprecatedNavigation applies a portal declaring /projects/alpha and /projects/beta in the deprecated
// navigation.
func portalOnDeprecatedNavigation() *fixture.Objects {
	GinkgoHelper()
	fixtures := fixture.Builder().
		WithPortal(constants.PortalDriftMinimalFile).
		WithContext(constants.ContextWithCredentialsFile).
		Build()
	fixtures.Portal.Spec.Navigation = []*nav.NavigationPath{
		{Path: "/projects/alpha", DisplayName: new("Alpha")},
		{Path: "/projects/beta"},
	}
	return fixtures.Apply()
}

func storedAnswer(prtl *v1alpha1.Portal) sdk.PortalState {
	GinkgoHelper()
	payload := prtl.GetRemotePayload()
	Expect(payload).ToNot(BeEmpty())
	var state sdk.PortalState
	Expect(remote.Decode(payload, &state)).To(Succeed())
	return state
}

func paths(entries []sdk.PortalNavigationPath) []string {
	out := make([]string, len(entries))
	for i, entry := range entries {
		out[i] = entry.Path
	}
	return out
}
