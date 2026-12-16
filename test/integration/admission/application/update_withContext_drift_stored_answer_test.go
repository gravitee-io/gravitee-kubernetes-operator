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

package application

import (
	"context"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	admission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/application"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
)

// GKO-3504: the status keeps APIM's answer at the last write, and drift compares APIM with it instead of the previous
// version of the resource. APIM gives each metadata entry a key the resource does not set: the stored answer holds it,
// so it is not drift.
var _ = Describe("Validate application drift against APIM's answer at the last write", labels.WithContext, func() {
	BeforeEach(apim.SkipUnlessAnswersStoredState)

	ctx := context.Background()
	admissionCtrl := admission.NewAdmissionCtrl()

	It("should keep APIM's answer, with the metadata keys it adds, in the status after the first sync", func() {
		fixtures := applicationWithMetadata()

		stored := storedApplication(fixtures.Application)

		Expect(stored.Name).To(Equal(fixtures.Application.Spec.Name))
		Expect(stored.Metadata).To(HaveLen(len(*fixtures.Application.Spec.Metadata)))
		for _, m := range stored.Metadata {
			Expect(m.Key).ToNot(BeNil(), "metadata %s", m.Name)
		}
	})

	It("should admit an update when APIM only holds what it stored at the last write", func() {
		fixtures := applicationWithMetadata()

		By("changing the application name only")
		newApp := fixtures.Application.DeepCopy()
		newApp.Spec.Name = "updated name"

		_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.Application, newApp)
		Expect(err).ToNot(HaveOccurred())
	})
})

func applicationWithMetadata() *fixture.Objects {
	GinkgoHelper()
	return fixture.Builder().
		WithApplication(constants.Application).
		WithContext(constants.ContextWithCredentialsFile).
		Build().
		Apply()
}

func storedApplication(app *v1alpha1.Application) sdk.ApplicationState {
	GinkgoHelper()
	payload := app.GetRemotePayload()
	Expect(payload).ToNot(BeEmpty())
	var state sdk.ApplicationState
	Expect(remote.Decode(payload, &state)).To(Succeed())
	return state
}
