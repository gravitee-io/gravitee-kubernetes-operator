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

package portallink

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	adm "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/portallink"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/navigation"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/assert"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/manager"
)

var _ = Describe("Create (API-attached)", labels.WithContext, func() {
	ctx := context.Background()

	It("should attach a link to an API created before GKO 4.12 by the API's id", func() {
		fixtures := fixture.Builder().
			AddSecret(constants.ContextSecretFile).
			WithAPIv4(constants.ApiV4WithContextFile).
			WithPortalLink(constants.PortalLinkApiFile).
			WithContext(constants.ContextWithSecretFile).
			Build()
		api, link := fixtures.APIv4, fixtures.PortalLink
		fixtures.APIv4, fixtures.PortalLink = nil, nil
		fixtures.Apply()

		apimClient := apim.NewClient(ctx)
		apiID := apimClient.CreateAPIV4BeforeTheAutomationAPI(ctx, api)

		By("admitting and creating the link")

		_, err := adm.AdmissionCtrl{}.ValidateCreate(ctx, link.DeepCopy())
		Expect(err).ToNot(HaveOccurred())
		Expect(manager.Client().Create(ctx, link)).To(Succeed())

		Eventually(func() error {
			if getErr := manager.GetLatest(ctx, link); getErr != nil {
				return getErr
			}
			return assert.PortalLinkAccepted(link)
		}, constants.EventualTimeout, constants.Interval).Should(Succeed(), link.Name)

		By("expecting APIM to hold the link under the API's id")

		state, err := apimClient.GetPortalLink(ctx,
			navigation.Parent{ApiHrid: apiID, ApiHridContainsUUID: true}, refs.NewNamespacedNameFromObject(link).HRID())
		Expect(err).ToNot(HaveOccurred())
		Expect(state.Id).ToNot(BeNil())
	})
})
