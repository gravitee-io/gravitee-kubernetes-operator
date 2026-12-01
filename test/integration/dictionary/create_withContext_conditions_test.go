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
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/assert"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
)

// A dictionary resolves no references: its status reports Accepted only.
var _ = Describe("Create conditions", labels.WithContext, func() {
	It("should report Accepted without a ResolvedRefs condition", func() {
		fixtures := fixture.Builder().
			WithDictionary(constants.DictionaryManualFile).
			WithContext(constants.ContextWithCredentialsFile).
			Build().
			Apply()

		Expect(assert.DictionaryAccepted(fixtures.Dictionary)).To(Succeed())
		Expect(k8s.GetCondition(fixtures.Dictionary, k8s.ConditionResolvedRefs)).To(BeNil())
	})
})
