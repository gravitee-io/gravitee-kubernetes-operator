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

package v4

import (
	"context"
	"fmt"

	admissionv4 "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/api/v4"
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
	admissionCtrl := admissionv4.NewAdmissionCtrl()

	It("should admit a templated API with a warning: templating is deprecated", func() {
		// applied first so that the API carries the CRD defaults the webhook receives
		fixtures := fixture.
			Builder().
			WithContext(constants.ContextWithCredentialsFile).
			WithAPIv4(constants.ApiV4WithContextFile).
			Build().
			Apply()

		secret := &v1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: random.GetName(), Namespace: constants.Namespace},
			Data:       map[string][]byte{"description": []byte("orders API")},
		}
		Expect(manager.Client().Create(ctx, secret)).To(Succeed())
		DeferCleanup(func() { _ = manager.Client().Delete(ctx, secret) })

		By("checking that the API is admitted with a warning naming the templated field")

		Eventually(func() error {
			api := fixtures.APIv4.DeepCopy()
			description := "[[ secret `" + secret.Name + "/description` ]]"
			api.Spec.Description = &description
			warnings, err := admissionCtrl.ValidateCreate(ctx, api)
			if err != nil {
				return err
			}
			want := "spec.description: templating is deprecated. Use a secret provider."
			for _, warning := range warnings {
				if warning == want {
					return nil
				}
			}
			return fmt.Errorf("expected warning %q, got %v", want, warnings)
		}, constants.EventualTimeout, interval).Should(Succeed())
	})
})
