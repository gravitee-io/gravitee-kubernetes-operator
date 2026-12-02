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

	admission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/dictionary"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/assert"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// APIM refuses a manual dictionary without properties: an update that empties them is refused at admission by the
// dry run, with APIM's message, and APIM keeps the stored properties.
var _ = Describe("Validate empty properties", labels.WithContext, func() {
	ctx := context.Background()
	admissionCtrl := admission.NewAdmissionCtrl()

	It("should refuse a manual dictionary updated to an empty properties map", func() {
		fixtures := fixture.
			Builder().
			WithDictionary(constants.DictionaryManualFile).
			WithContext(constants.ContextWithCredentialsFile).
			Build().
			Apply()

		Expect(assert.DictionaryAccepted(fixtures.Dictionary)).To(Succeed())

		By("updating the dictionary with an empty properties map")

		updated := fixtures.Dictionary.DeepCopy()
		updated.Spec.Manual.Properties = map[string]string{}
		updated.Spec.Manual.EncryptedProperties = nil

		_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.Dictionary, updated)
		Expect(err).To(MatchError(ContainSubstring("Manual dictionary must have at least one property.")))
	})
})
