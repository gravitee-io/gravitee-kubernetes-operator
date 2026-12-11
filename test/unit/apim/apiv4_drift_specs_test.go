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

// apiV4DTO is a DTO whose spec the test fills; stored, new and remote start from it.
func apiV4DTO(spec sdk.ApiV4) apiv4.DTO {
	return apiv4.DTO{ApiV4: spec}
}

var _ = Describe("apiv4.DriftSpecs", func() {
	It("orders plans and pages by hrid on every side, so that they pair by identity", func() {
		dto := apiV4DTO(sdk.ApiV4{
			Plans: []sdk.PlanV4{{Hrid: "b"}, {Hrid: "a"}},
			Pages: []sdk.PageV4{{Hrid: "y"}, {Hrid: "x"}},
		})

		stored, newer, remote := apiv4.DriftSpecs(dto, dto, dto, "ns")

		for _, spec := range []sdk.ApiV4{stored, newer, remote} {
			Expect(spec.Plans).To(HaveExactElements(HaveField("Hrid", "a"), HaveField("Hrid", "b")))
			Expect(spec.Pages).To(HaveExactElements(HaveField("Hrid", "x"), HaveField("Hrid", "y")))
		}
	})

	It("leaves out the properties APIM's dynamic properties service writes", func() {
		dto := apiV4DTO(sdk.ApiV4{Properties: []sdk.Property{
			{Key: "declared", Value: "1"},
			{Key: "fetched", Value: "42", Dynamic: new(true)},
		}})

		stored, _, remote := apiv4.DriftSpecs(dto, dto, dto, "ns")

		Expect(stored.Properties).To(ConsistOf(HaveField("Key", "declared")))
		Expect(remote.Properties).To(ConsistOf(HaveField("Key", "declared")))
	})

	It("compares only the metadata the resource declares: APIM adds its own", func() {
		inAPIM := apiV4DTO(sdk.ApiV4{Metadata: []sdk.Metadata{{Name: "team"}, {Name: "email-support"}}})
		newer := apiV4DTO(sdk.ApiV4{Metadata: []sdk.Metadata{{Name: "team"}}})

		stored, _, remote := apiv4.DriftSpecs(inAPIM, newer, inAPIM, "ns")

		Expect(stored.Metadata).To(ConsistOf(HaveField("Name", "team")))
		Expect(remote.Metadata).To(ConsistOf(HaveField("Name", "team")))
	})

	It("leaves out the members, categories and groups only the resource lists: APIM drops the unknown ones", func() {
		inAPIM := apiV4DTO(sdk.ApiV4{
			Members:    []sdk.Member{{Source: "memory", SourceId: "known"}},
			Categories: []string{"known"},
			Groups:     []string{"ns-known"},
		})
		newer := apiV4DTO(sdk.ApiV4{
			Members:    []sdk.Member{{Source: "memory", SourceId: "known"}, {Source: "memory", SourceId: "unknown"}},
			Categories: []string{"known", "unknown"},
			Groups:     []string{"ns-known", "ns-unknown"},
		})

		_, spec, _ := apiv4.DriftSpecs(inAPIM, newer, inAPIM, "ns")

		Expect(spec.Members).To(ConsistOf(HaveField("SourceId", "known")))
		Expect(spec.Categories).To(ConsistOf("known"))
		Expect(spec.Groups).To(ConsistOf("known"))
	})

	It("compares groups without the namespace prefix, as a set", func() {
		inAPIM := apiV4DTO(sdk.ApiV4{Groups: []string{"b", "a"}})
		newer := apiV4DTO(sdk.ApiV4{Groups: []string{"ns-a", "ns-b"}})

		_, spec, remote := apiv4.DriftSpecs(inAPIM, newer, inAPIM, "ns")

		Expect(spec.Groups).To(Equal([]string{"a", "b"}))
		Expect(remote.Groups).To(Equal([]string{"a", "b"}))
	})

	It("orders labels, tags, metadata and properties on every side: their order means nothing to APIM", func() {
		dto := apiV4DTO(sdk.ApiV4{
			Labels:     []string{"internal", "beta"},
			Tags:       []string{"public", "eu"},
			Metadata:   []sdk.Metadata{{Name: "team"}, {Name: "owner"}},
			Properties: []sdk.Property{{Key: "b"}, {Key: "a"}},
		})

		stored, newer, remote := apiv4.DriftSpecs(dto, dto, dto, "ns")

		for _, spec := range []sdk.ApiV4{stored, newer, remote} {
			Expect(spec.Labels).To(Equal([]string{"beta", "internal"}))
			Expect(spec.Tags).To(Equal([]string{"eu", "public"}))
			Expect(spec.Metadata).To(HaveExactElements(HaveField("Name", "owner"), HaveField("Name", "team")))
			Expect(spec.Properties).To(HaveExactElements(HaveField("Key", "a"), HaveField("Key", "b")))
		}
	})

	It("leaves the DTOs it was given unchanged", func() {
		dto := apiV4DTO(sdk.ApiV4{Plans: []sdk.PlanV4{{Hrid: "b"}, {Hrid: "a"}}, Groups: []string{"ns-a"}})

		apiv4.DriftSpecs(dto, dto, dto, "ns")

		Expect(dto.Plans).To(HaveExactElements(HaveField("Hrid", "b"), HaveField("Hrid", "a")))
		Expect(dto.Groups).To(Equal([]string{"ns-a"}))
	})
})
