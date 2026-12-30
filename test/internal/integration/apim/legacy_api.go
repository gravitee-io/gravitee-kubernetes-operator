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

package apim

import (
	"context"

	. "github.com/onsi/gomega"
	crclient "sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/apidefinition"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/apiv4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/assert"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/manager"
)

// CreateAPIV4BeforeTheAutomationAPI makes api an API created before GKO 4.12: it creates the API in APIM as GKO 4.11
// did, under a random id and without an HRID, then creates the CR without status. GKO attaches the CR to that API
// by its id and never adds the AutomationAPIManaged condition. It returns the API's id.
func (a *APIM) CreateAPIV4BeforeTheAutomationAPI(ctx context.Context, api *v1alpha1.ApiV4Definition) string {
	cli := manager.Client()
	defaulted := api.DeepCopy()
	Expect(cli.Create(ctx, defaulted, crclient.DryRunAll)).To(Succeed())
	api.Spec = defaulted.Spec

	legacy := api.DeepCopy()
	Expect(apidefinition.PrepareV4SpecForAutomation(ctx, legacy, false)).To(Succeed())
	apiID := legacy.LegacyID(a.Context)
	legacy.Spec.ID = apiID
	legacy.PopulateIDs(a.Context, false)
	dto, err := apiv4.ToDTO(legacy)
	Expect(err).ToNot(HaveOccurred())
	_, _, err = a.APIs.UpsertV4Legacy(dto.ApiV4, false, false)
	Expect(err).ToNot(HaveOccurred())

	Expect(cli.Create(ctx, api)).To(Succeed())
	Eventually(func() error {
		if getErr := manager.GetLatest(ctx, api); getErr != nil {
			return getErr
		}
		if acceptedErr := assert.ApiV4Accepted(api); acceptedErr != nil {
			return acceptedErr
		}
		return assert.Equals("API id", apiID, api.Status.ID)
	}, constants.EventualTimeout, constants.Interval).Should(Succeed(), api.Name)
	Expect(k8s.IsAutomationAPIManaged(api)).To(BeFalse())
	return apiID
}
