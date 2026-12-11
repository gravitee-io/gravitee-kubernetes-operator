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


package apim_test

import (
	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/apiv4"
)

var _ = Describe("apiv4.AlignDTO", func() {
	It("leaves out the properties APIM's dynamic properties service owns", func() {
		dto := apiv4.DTO{ApiV4: sdk.ApiV4{Properties: []sdk.Property{
			{Key: "declared", Value: "1"},
			{Key: "fetched", Value: "42", Dynamic: new(true)},
			{Key: "declared-not-dynamic", Value: "2", Dynamic: new(false)},
		}}}

		aligned := apiv4.AlignDTO(dto)

		Expect(aligned.Properties).To(ConsistOf(
			HaveField("Key", "declared"),
			HaveField("Key", "declared-not-dynamic"),
		))
	})

	It("orders plans and pages by hrid", func() {
		dto := apiv4.DTO{ApiV4: sdk.ApiV4{
			Plans: []sdk.PlanV4{{Hrid: "b"}, {Hrid: "a"}},
			Pages: []sdk.PageV4{{Hrid: "y"}, {Hrid: "x"}},
		}}

		aligned := apiv4.AlignDTO(dto)

		Expect(aligned.Plans).To(HaveExactElements(HaveField("Hrid", "a"), HaveField("Hrid", "b")))
		Expect(aligned.Pages).To(HaveExactElements(HaveField("Hrid", "x"), HaveField("Hrid", "y")))
	})
})
