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
	"context"
	"encoding/json"
	"net/http"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	apimdictionary "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/dictionary"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
)

// APIM's answers for the objects of the spec fixtures, as its automation mapper (DictionaryMapper.toDictionaryState)
// writes them: encrypted values masked, the provider configuration as stored, the server-managed ids.
const (
	manualDictAnswer = `{
		"id": "7f3b9d2e-0000-0000-0000-000000000001",
		"organizationId": "DEFAULT",
		"environmentId": "DEFAULT",
		"hrid": "default-manual",
		"name": "Manual Dictionary",
		"description": "manual description",
		"deployed": true,
		"type": "MANUAL",
		"manual": {
			"properties": {"region": "eu", "env": "test"},
			"encryptedProperties": {"apiKey": {"value": "••••••••••••"}}
		}
	}`
	dynamicDictAnswer = `{
		"id": "7f3b9d2e-0000-0000-0000-000000000002",
		"organizationId": "DEFAULT",
		"environmentId": "DEFAULT",
		"hrid": "default-dynamic",
		"name": "Dynamic Dictionary",
		"description": "dynamic description",
		"deployed": true,
		"type": "DYNAMIC",
		"dynamic": {
			"provider": {
				"type": "HTTP",
				"url": "https://example.com",
				"method": "GET",
				"specification": "[]",
				"body": "{\"hello\":\"world\"}",
				"useSystemProxy": true,
				"headers": [{"name": "Authorization", "value": "Bearer token"}]
			},
			"trigger": {"rate": 30, "unit": "SECONDS"},
			"encryption": {"encryptOnFetch": true}
		}
	}`
)

func dictAnswer(body string) apimdictionary.DTO {
	GinkgoHelper()
	var state sdk.DictionaryState
	Expect(json.Unmarshal([]byte(body), &state)).To(Succeed())
	return apimdictionary.DTO{Dictionary: state.Spec()}
}

func compareDicts(stored, newer, inAPIM apimdictionary.DTO) plain.Report {
	GinkgoHelper()
	s, n, r := apimdictionary.DriftSpecs(stored, newer, inAPIM)
	report, err := plain.Compare(s, n, r, apimdictionary.DriftKeys...)
	Expect(err).ToNot(HaveOccurred())
	return report
}

var _ = Describe("apimdictionary.StoredAnswer", func() {
	It("keeps APIM's answer to the upsert as received, with no call after the PUT", func() {
		ctx := context.Background()
		fake := newFakeAutomationAPI()
		fake.response = manualDictAnswer
		DeferCleanup(fake.Close)
		client, err := apim.NewSDKClient(ctx, managementContext(fake.URL, bearer("token")))
		Expect(err).ToNot(HaveOccurred())

		resp, err := apimdictionary.Upsert(ctx, client, toDictDTO(dict("manual", "dictionary_manual_spec.json")))
		Expect(err).ToNot(HaveOccurred())

		answer, ok := apimdictionary.StoredAnswer(resp)

		Expect(ok).To(BeTrue())
		Expect(answer).To(MatchJSON(manualDictAnswer))
		Expect(fake.lastRequest().Method).To(Equal(http.MethodPut), "no call to APIM after the PUT")
	})

	It("has no answer to keep when the upsert reached no remote", func() {
		_, ok := apimdictionary.StoredAnswer(apimdictionary.Response{})

		Expect(ok).To(BeFalse())
	})
})

var _ = Describe("apimdictionary.StoredRemote", func() {
	It("maps the stored answer as a fetched remote is mapped", func() {
		old := dict("manual", "dictionary_manual_spec.json")
		payload, err := remote.Encode([]byte(manualDictAnswer))
		Expect(err).ToNot(HaveOccurred())
		old.SetRemotePayload(payload)

		stored, ok, err := apimdictionary.StoredRemote(old, toDictDTO(old))

		Expect(err).ToNot(HaveOccurred())
		Expect(ok).To(BeTrue())
		Expect(stored).To(Equal(dictAnswer(manualDictAnswer)))
	})

	DescribeTable("has nothing to compare with",
		func(payload string) {
			old := dict("manual", "dictionary_manual_spec.json")
			old.SetRemotePayload(payload)

			_, ok, err := apimdictionary.StoredRemote(old, toDictDTO(old))

			Expect(err).ToNot(HaveOccurred())
			Expect(ok).To(BeFalse())
		},
		Entry("when no answer is stored", ""),
		Entry("when the answer was stored by another version", "v0:H4sI"),
		Entry("when the answer was stored before the version prefix", "H4sI"),
	)

	It("fails on a stored answer it cannot read", func() {
		old := dict("manual", "dictionary_manual_spec.json")
		old.SetRemotePayload("v1:not a payload")

		_, _, err := apimdictionary.StoredRemote(old, toDictDTO(old))

		Expect(err).To(HaveOccurred())
	})
})

var _ = Describe("apimdictionary.DriftSpecs", func() {
	// Nothing stored makes every path APIM holds a change: the resource must match APIM on every field it sets.
	DescribeTable("maps the resource as APIM answers it",
		func(name, specFile, answer string) {
			Expect(compareDicts(apimdictionary.DTO{}, toDictDTO(dict(name, specFile)), dictAnswer(answer)).Changes).
				To(BeEmpty())
		},
		Entry("a manual dictionary, encrypted values included", "manual", "dictionary_manual_spec.json", manualDictAnswer),
		Entry("a dynamic dictionary", "dynamic", "dictionary_dynamic_spec.json", dynamicDictAnswer),
	)

	Describe("encrypted properties", func() {
		manual := func(properties map[string]string, encrypted ...string) apimdictionary.DTO {
			values := map[string]sdk.EncryptableValue{}
			for _, key := range encrypted {
				values[key] = sdk.EncryptableValue{Value: apimdictionary.EncryptedValueMask}
			}
			return apimdictionary.DTO{Dictionary: sdk.Dictionary{
				Name:   "manual",
				Manual: &sdk.ManualDictionary{Properties: properties, EncryptedProperties: values},
			}}
		}
		resource := func() apimdictionary.DTO {
			return apimdictionary.DTO{Dictionary: sdk.Dictionary{Name: "manual", Manual: &sdk.ManualDictionary{
				Properties:          map[string]string{"env": "test"},
				EncryptedProperties: map[string]sdk.EncryptableValue{"apiKey": {Value: "my secret API key"}},
			}}}
		}

		It("admits an update after a console change of an encrypted value: APIM never answers it", func() {
			stored := manual(map[string]string{"env": "test"}, "apiKey")

			Expect(compareDicts(stored, resource(), stored).Drifted()).To(BeFalse())
		})

		It("names a key the console made plain, and prints neither its value in the resource nor in APIM", func() {
			stored := manual(map[string]string{"env": "test"}, "apiKey")
			inAPIM := manual(map[string]string{"env": "test", "apiKey": "now plain in APIM"})

			Expect(compareDicts(stored, resource(), inAPIM).String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
				"-manual.encryptedProperties.apiKey.value: ••••••••••••\n@@\n" +
				"+manual.properties.apiKey: ••••••••••••\n"))
		})

		It("refuses a plain key the console made encrypted, naming it", func() {
			stored := manual(map[string]string{"env": "test", "region": "eu"})
			inAPIM := manual(map[string]string{"env": "test"}, "region")
			newer := apimdictionary.DTO{Dictionary: sdk.Dictionary{Name: "manual", Manual: &sdk.ManualDictionary{
				Properties: map[string]string{"env": "test", "region": "eu"},
			}}}

			Expect(compareDicts(stored, newer, inAPIM).String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
				"-manual.properties.region: eu\n"))
		})

		It("refuses a console change of a plain key the resource makes encrypted, without printing the resource's value", func() {
			stored := manual(map[string]string{"env": "test", "region": "eu"})
			inAPIM := manual(map[string]string{"env": "test", "region": "us"})
			newer := apimdictionary.DTO{Dictionary: sdk.Dictionary{Name: "manual", Manual: &sdk.ManualDictionary{
				Properties:          map[string]string{"env": "test"},
				EncryptedProperties: map[string]sdk.EncryptableValue{"region": {Value: "secret region"}},
			}}}

			report := compareDicts(stored, newer, inAPIM).String()

			Expect(report).To(Equal("--- GKO\n+++ Remote\n@@\n+manual.properties.region: us\n"))
			Expect(report).ToNot(ContainSubstring("secret region"))
		})

		It("refuses keys added in the console, plain or encrypted, that the resource does not list, naming them", func() {
			stored := manual(map[string]string{"env": "test"}, "apiKey")
			inAPIM := manual(map[string]string{"env": "test", "addedInConsole": "hello"}, "apiKey", "alsoAddedInConsole")

			Expect(compareDicts(stored, resource(), inAPIM).String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
				"+manual.encryptedProperties.alsoAddedInConsole.value: ••••••••••••\n@@\n" +
				"+manual.properties.addedInConsole: hello\n"))
		})

		It("leaves the DTOs it was given unchanged", func() {
			newer := resource()

			apimdictionary.DriftSpecs(newer, newer, newer)

			Expect(newer).To(Equal(resource()))
		})
	})

	It("never compares what a dynamic dictionary's provider fetches: the resource leaves those properties out", func() {
		stored := dictAnswer(dynamicDictAnswer)
		inAPIM := dictAnswer(dynamicDictAnswer)
		inAPIM.Manual = &sdk.ManualDictionary{Properties: map[string]string{"fetched": "by the provider"}}

		Expect(compareDicts(stored, toDictDTO(dict("dynamic", "dictionary_dynamic_spec.json")), inAPIM).Drifted()).
			To(BeFalse())
	})

	DescribeTable("refuses an update after the console changed what the resource sets",
		func(change func(*sdk.Dictionary), report string) {
			stored := dictAnswer(dynamicDictAnswer)
			inAPIM := dictAnswer(dynamicDictAnswer)
			change(&inAPIM.Dictionary)

			Expect(compareDicts(stored, toDictDTO(dict("dynamic", "dictionary_dynamic_spec.json")), inAPIM).String()).
				To(Equal("--- GKO\n+++ Remote\n@@\n" + report))
		},
		Entry("the dictionary stopped", func(d *sdk.Dictionary) { d.Deployed = false },
			"-deployed: true\n+deployed: false\n"),
		Entry("the description", func(d *sdk.Dictionary) { d.Description = new("console description") },
			"-description: dynamic description\n+description: console description\n"),
		Entry("encrypt on fetch turned off", func(d *sdk.Dictionary) {
			d.Dynamic = &sdk.DynamicDictionary{Provider: d.Dynamic.Provider, Trigger: d.Dynamic.Trigger,
				Encryption: &sdk.DictionaryEncryptionPolicy{EncryptOnFetch: new(false)}}
		}, "-dynamic.encryption.encryptOnFetch: true\n+dynamic.encryption.encryptOnFetch: false\n"),
	)

	Describe("provider headers pair by name", func() {
		withHeaders := func(headers ...[2]string) apimdictionary.DTO {
			dto := dictAnswer(dynamicDictAnswer)
			provider := dto.Dynamic.Provider
			provider.Headers = nil
			for _, h := range headers {
				provider.Headers = append(provider.Headers, struct {
					Name  string `json:"name"`
					Value string `json:"value"`
				}{Name: h[0], Value: h[1]})
			}
			dto.Dynamic = &sdk.DynamicDictionary{Provider: provider, Trigger: dto.Dynamic.Trigger,
				Encryption: dto.Dynamic.Encryption}
			return dto
		}
		auth, accept := [2]string{"Authorization", "Bearer token"}, [2]string{"Accept", "application/json"}

		It("admits headers the console reordered", func() {
			Expect(compareDicts(withHeaders(auth, accept), withHeaders(auth, accept), withHeaders(accept, auth)).
				Drifted()).To(BeFalse())
		})

		It("names the header whose value the console changed, though the resource adds one before it", func() {
			changed := [2]string{"Authorization", "Bearer console"}

			Expect(compareDicts(withHeaders(auth), withHeaders(accept, auth), withHeaders(changed)).String()).
				To(Equal("--- GKO\n+++ Remote\n@@\n" +
					"-dynamic.provider.headers[Authorization].value: Bearer token\n" +
					"+dynamic.provider.headers[Authorization].value: Bearer console\n"))
		})
	})
})
