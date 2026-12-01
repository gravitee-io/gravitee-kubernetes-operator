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

package apim

import (
	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	apimdictionary "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/dictionary"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The drift tags apim-sdk carries for Dictionary (gravitee-automation-sdk#158), checked on the DTO the
// lifecycle compares.
var _ = Describe("Dictionary drift detection on the APIM SDK DTO", func() {
	DescribeTable("equivalent values",
		func(crd, remote apimdictionary.DTO) {
			expectNoDrift(drift.DetectWithNamespace(crd, remote, ""))
		},
		Entry("a masked remote secret matches the value in the manifest",
			sdkManualDictionary(nil, map[string]string{"apiKey": "my secret API key"}),
			sdkManualDictionary(nil, map[string]string{"apiKey": apimMask}),
		),
		Entry("an empty remote properties map matches properties left out of the manifest",
			sdkManualDictionary(nil, nil),
			sdkManualDictionary(map[string]string{}, nil),
		),
		Entry("an empty remote description matches a description left out of the manifest",
			apimdictionary.DTO{Dictionary: sdk.Dictionary{Name: "dict"}},
			apimdictionary.DTO{Dictionary: sdk.Dictionary{Name: "dict", Description: new("")}},
		),
	)

	DescribeTable("drifting values",
		func(crd, remote apimdictionary.DTO) {
			result := drift.DetectWithNamespace(crd, remote, "")
			Expect(result.DriftDetected()).To(BeTrue())
		},
		Entry("the key is encrypted in APIM but plain in the manifest",
			sdkManualDictionary(map[string]string{"apiKey": "my secret API key"}, nil),
			sdkManualDictionary(nil, map[string]string{"apiKey": apimMask}),
		),
		Entry("the key is plain in APIM but encrypted in the manifest",
			sdkManualDictionary(nil, map[string]string{"apiKey": "my secret API key"}),
			sdkManualDictionary(map[string]string{"apiKey": "my secret API key"}, nil),
		),
		Entry("encrypt on fetch turned on outside Git",
			apimdictionary.DTO{Dictionary: sdk.Dictionary{Dynamic: &sdk.DynamicDictionary{
				Encryption: &sdk.DictionaryEncryptionPolicy{},
			}}},
			apimdictionary.DTO{Dictionary: sdk.Dictionary{Dynamic: &sdk.DynamicDictionary{
				Encryption: &sdk.DictionaryEncryptionPolicy{EncryptOnFetch: new(true)},
			}}},
		),
	)

	It("tolerates remote-only keys under properties and encryptedProperties on the admission path", func() {
		crd := sdkManualDictionary(map[string]string{"env": "test"}, nil)
		remote := sdkManualDictionary(
			map[string]string{"env": "test", "addedInConsole": "hello"},
			map[string]string{"alsoAddedInConsole": apimMask},
		)
		merged := admissionDrift(crd, remote)
		Expect(merged.DriftDetected()).To(BeFalse())
	})

	It("names the key a console made plain and prints neither value", func() {
		crd := sdkManualDictionary(nil, map[string]string{"apiKey": "my secret API key"})
		remote := sdkManualDictionary(map[string]string{"apiKey": "now-plain-in-apim"}, nil)

		merged := admissionDrift(crd, remote)
		report := merged.String()

		Expect(merged.DriftDetected()).To(BeTrue())
		Expect(report).To(ContainSubstring("apiKey"))
		Expect(report).NotTo(ContainSubstring("my secret API key"))
		Expect(report).NotTo(ContainSubstring("now-plain-in-apim"))
	})

	It("reports a description changed in the console as plain strings", func() {
		crd := apimdictionary.DTO{Dictionary: sdk.Dictionary{Description: new("a")}}
		remote := apimdictionary.DTO{Dictionary: sdk.Dictionary{Description: new("b")}}

		result := drift.DetectWithNamespace(crd, remote, "")

		Expect(result.DriftDetected()).To(BeTrue())
		Expect(result.String()).To(ContainSubstring(`description: "a" != "b"`))
	})
})

func sdkManualDictionary(properties, encrypted map[string]string) apimdictionary.DTO {
	manual := &sdk.ManualDictionary{Properties: properties}
	if encrypted != nil {
		manual.EncryptedProperties = map[string]sdk.EncryptableValue{}
		for key, value := range encrypted {
			manual.EncryptedProperties[key] = sdk.EncryptableValue{Value: value}
		}
	}
	return apimdictionary.DTO{Dictionary: sdk.Dictionary{Manual: manual}}
}
