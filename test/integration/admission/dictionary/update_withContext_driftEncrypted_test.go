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

	admission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/dictionary"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The value dictionary-secret.yml holds for the encrypted apiKey.
const encryptedSecretValue = "a secret value APIM stores encrypted"

var _ = Describe("Validate drift of encrypted properties", labels.WithContext, func() {
	interval := constants.Interval
	ctx := context.Background()
	admissionCtrl := admission.NewAdmissionCtrl()

	It("should detect a key made plain in APIM without printing the secret", func() {
		fixtures := fixture.
			Builder().
			AddSecret(constants.DictionarySecretFile).
			WithContext(constants.ContextWithCredentialsFile).
			WithDictionary(constants.DictionaryEncryptedFile).
			Build().
			Apply()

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
