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

	adm "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/dictionary"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/assert"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/manager"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/random"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var _ = Describe("Validate create", labels.WithContext, func() {
	interval := constants.Interval
	ctx := context.Background()
	admissionCtrl := adm.NewAdmissionCtrl()

	It("should admit a Dictionary whose property is read from a Secret, compiled once", func() {
		fixtures := fixture.
			Builder().
			WithContext(constants.ContextWithCredentialsFile).
			Build().
			Apply()

		secret := &v1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: random.GetName(), Namespace: constants.Namespace},
			// Compiled a second time, this value would be read as a template and refused.
			Data: map[string][]byte{"value": []byte("ab[[cd")},
		}
		Expect(manager.Client().Create(ctx, secret)).To(Succeed())
		DeferCleanup(func() { _ = manager.Client().Delete(ctx, secret) })

		By("checking that the property holds the Secret value once admitted")

		Eventually(func() error {
			dict := fixture.Builder().WithDictionary(constants.DictionaryManualFile).Build().Dictionary
			dict.Spec.Context = fixtures.Context.GetNamespacedName()
			dict.Spec.Manual.Properties = map[string]string{"key": "[[ secret `" + secret.Name + "/value` ]]"}
			// A secret template is refused while drift detection is on.
			dict.Annotations = map[string]string{core.DriftDetectionAnnotation: env.FalseString}
			if _, err := admissionCtrl.ValidateCreate(ctx, dict); err != nil {
				return err
			}
			return assert.Equals("property", "ab[[cd", dict.Spec.Manual.Properties["key"])
		}, constants.EventualTimeout, interval).Should(Succeed())
	})

	// GKO-3504: drift compares with APIM's answer at the last write, which would hold the secret's value.
	It("should refuse a secret template while drift detection is on", func() {
		fixtures := fixture.
			Builder().
			AddSecret(constants.DictionarySecretFile).
			WithContext(constants.ContextWithCredentialsFile).
			Build().
			Apply()

		dict := fixture.Builder().WithDictionary(constants.DictionaryEncryptedFile).Build().Dictionary
		dict.Spec.Context = fixtures.Context.GetNamespacedName()

		_, err := admissionCtrl.ValidateCreate(ctx, dict)

		Expect(err).To(MatchError(ContainSubstring("secret templates are not allowed when drift detection is enabled")))
	})
})
