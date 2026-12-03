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

	admissionv4 "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/api/v4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/assert"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Validate create", labels.WithContext, func() {
	interval := constants.Interval
	ctx := context.Background()
	admissionCtrl := admissionv4.NewAdmissionCtrl()

	It("should admit an API whose description escapes template delimiters", func() {
		// applied first so that the API carries the CRD defaults the webhook receives
		fixtures := fixture.
			Builder().
			WithContext(constants.ContextWithCredentialsFile).
			WithAPIv4(constants.ApiV4WithContextFile).
			Build().
			Apply()

		By("checking that templates are compiled once: the escaped brackets are kept, not compiled again")

		Eventually(func() error {
			api := fixtures.APIv4.DeepCopy()
			description := `[[ "[[" ]] id, name [[ "]]" ]]`
			api.Spec.Description = &description
			if _, err := admissionCtrl.ValidateCreate(ctx, api); err != nil {
				return err
			}
			return assert.Equals("description", `[[ id, name ]]`, *api.Spec.Description)
		}, constants.EventualTimeout, interval).Should(Succeed())
	})
})
