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

package dictionary

import (
	"context"
	"errors"
	"strings"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/dictionary"
	admission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/dictionary"
	apimdictionary "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/dictionary"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The value dictionary-secret.yml holds for the encrypted apiKey, written in the resource as is: a secret template is
// refused while drift detection is on.
const encryptedSecretValue = "a secret value APIM stores encrypted"

var _ = Describe("Validate drift of encrypted properties", labels.WithContext, func() {
	BeforeEach(apim.SkipUnlessAnswersStoredState)

	interval := constants.Interval
	ctx := context.Background()
	admissionCtrl := admission.NewAdmissionCtrl()

	It("should detect a key made plain in APIM without printing the secret", func() {
		fixtures := encryptedDictionary()

		apim := apim.NewClient(ctx)

		// APIM refuses to move a key from encrypted to plain in one write (dictionary.property.encryptedToPlain).
		By("removing apiKey from the encrypted properties in APIM")

		remote := fixtures.Dictionary.DeepCopy()
		delete(remote.Spec.Manual.EncryptedProperties, "apiKey")
		_, err := apim.Dictionaries.CreateOrUpdate(remote)
		Expect(err).ToNot(HaveOccurred())

		By("adding apiKey back as a plain property in APIM")

		remote.Spec.Manual.Properties["apiKey"] = "now-plain-in-apim"
		_, err = apim.Dictionaries.CreateOrUpdate(remote)
		Expect(err).ToNot(HaveOccurred())

		By("checking that an unchanged dictionary reports the drift")

		Eventually(func() error {
			_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.Dictionary, fixtures.Dictionary.DeepCopy())
			if err == nil {
				return errors.New("expected a drift, got none")
			}
			report := err.Error()
			if !strings.Contains(report, "drift detected") || !strings.Contains(report, "apiKey") {
				return errors.New("expected a drift naming apiKey, got: " + report)
			}
			if strings.Contains(report, encryptedSecretValue) {
				return errors.New("the drift report prints the secret: " + report)
			}
			return nil
		}, constants.EventualTimeout, interval).Should(Succeed())
	})
})

// GKO-3504: the status keeps APIM's answer at the last write, which holds the mask in place of an encrypted value.
var _ = Describe("Keep APIM's answer for an encrypted dictionary", labels.WithContext, func() {
	BeforeEach(apim.SkipUnlessAnswersStoredState)

	It("should keep the mask, never the value, in the status after the first sync", func() {
		fixtures := encryptedDictionary()

		payload := fixtures.Dictionary.GetRemotePayload()
		Expect(payload).ToNot(BeEmpty())
		var state sdk.DictionaryState
		Expect(remote.Decode(payload, &state)).To(Succeed())

		Expect(state.Manual).ToNot(BeNil())
		Expect(state.Manual.EncryptedProperties).To(HaveKeyWithValue("apiKey",
			sdk.EncryptableValue{Value: apimdictionary.EncryptedValueMask}))
		Expect(payload).ToNot(ContainSubstring(encryptedSecretValue))
	})
})

// encryptedDictionary applies the encrypted dictionary example with its apiKey written as is.
func encryptedDictionary() *fixture.Objects {
	GinkgoHelper()
	fixtures := fixture.
		Builder().
		WithContext(constants.ContextWithCredentialsFile).
		WithDictionary(constants.DictionaryEncryptedFile).
		Build()
	fixtures.Dictionary.Spec.Manual.EncryptedProperties["apiKey"] = dictionary.EncryptableValue{Value: encryptedSecretValue}
	return fixtures.Apply()
}
