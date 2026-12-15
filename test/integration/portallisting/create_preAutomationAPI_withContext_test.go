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

package portallisting

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	adm "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/portallisting"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/assert"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/manager"
)

var _ = Describe("Create", labels.WithContext, func() {
	ctx := context.Background()

	It("should list an API created before GKO 4.12 by its id", func() {
		fixtures := fixture.Builder().
			AddSecret(constants.ContextSecretFile).
			WithAPIv4(constants.ApiV4WithContextFile).
			WithPortal(constants.PortalFileDeprecated).
			WithPortalListing(constants.PortalListingFile).
			WithContext(constants.ContextWithSecretFile).
			Build()
		api, listing := fixtures.APIv4, fixtures.PortalListing
		fixtures.APIv4, fixtures.PortalListing = nil, nil
		fixtures = fixtures.Apply()

		apimClient := apim.NewClient(ctx)
		apiID := apimClient.CreateAPIV4BeforeTheAutomationAPI(ctx, api)

		By("admitting and creating the listing")

		_, err := adm.AdmissionCtrl{}.ValidateCreate(ctx, listing.DeepCopy())
		Expect(err).ToNot(HaveOccurred())
		Expect(manager.Client().Create(ctx, listing)).To(Succeed())

		Eventually(func() error {
			if getErr := manager.GetLatest(ctx, listing); getErr != nil {
				return getErr
			}
			return assert.PortalListingAccepted(listing)
		}, constants.EventualTimeout, constants.Interval).Should(Succeed(), listing.Name)

		By("expecting APIM to list the API by its id")

		state, err := apimClient.GetPortalListing(ctx,
			refs.NewNamespacedNameFromObject(fixtures.Portal).HRID(), refs.NewNamespacedNameFromObject(listing).HRID())
		Expect(err).ToNot(HaveOccurred())
		Expect(state.Apis).To(HaveLen(1))
		Expect(state.Apis[0].ApiHrid).To(Equal(apiID))
		Expect(state.Apis[0].ApiHridContainsUUID).To(HaveValue(BeTrue()))
	})
})
