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
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/dictionary"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	apimdictionary "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/dictionary"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
)

const (
	dictPath    = "/automation/organizations/org1/environments/env1/dictionaries"
	dictSpecDir = "../drift/apim/testdata"
	dictWireDir = "testdata"
	dictState   = `{
		"id": "7f3b9d2e-0000-0000-0000-000000000001",
		"organizationId": "DEFAULT",
		"environmentId": "DEFAULT",
		"hrid": "default-manual",
		"name": "Manual Dictionary",
		"description": "manual description",
		"deployed": true,
		"type": "MANUAL",
		"manual": {
			"properties": {},
			"encryptedProperties": {"apiKey": {"value": "••••••••••••"}}
		},
		"errors": {"severe": ["severe one"], "warning": ["warning one"]}
	}`
)

// dict loads a Dictionary from the drift suite's spec fixtures, named so that its hrid is default-<name>.
func dict(name, specFile string) *v1alpha1.Dictionary {
	GinkgoHelper()
	data, err := os.ReadFile(filepath.Join(dictSpecDir, specFile))
	Expect(err).ToNot(HaveOccurred())
	var spec dictionary.Type
	Expect(json.Unmarshal(data, &spec)).To(Succeed())
	return &v1alpha1.Dictionary{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec: v1alpha1.DictionarySpec{
			Type:    spec,
			Context: &refs.NamespacedName{Name: "dev", Namespace: "default"},
		},
	}
}

func toDictDTO(obj *v1alpha1.Dictionary) apimdictionary.DTO {
	GinkgoHelper()
	dto, err := apimdictionary.ToDTO(obj)
	Expect(err).ToNot(HaveOccurred())
	return dto
}

func dictWire(obj *v1alpha1.Dictionary) string {
	GinkgoHelper()
	data, err := json.Marshal(toDictDTO(obj).Dictionary)
	Expect(err).ToNot(HaveOccurred())
	return string(data)
}

func dictGolden(file string) string {
	GinkgoHelper()
	data, err := os.ReadFile(filepath.Join(dictWireDir, file))
	Expect(err).ToNot(HaveOccurred())
	return string(data)
}

// The goldens were written once from GKO's hand-written mapper, before the SDK: the SDK payload must send the
// same JSON.
var _ = Describe("Dictionary payload through the APIM SDK", func() {
	It("sends a manual dictionary as before the SDK", func() {
		Expect(dictWire(dict("manual", "dictionary_manual_spec.json"))).
			To(MatchJSON(dictGolden("dictionary_manual_wire.json")))
	})

	It("sends a dynamic dictionary as before the SDK", func() {
		Expect(dictWire(dict("dynamic", "dictionary_dynamic_spec.json"))).
			To(MatchJSON(dictGolden("dictionary_dynamic_wire.json")))
	})

	It("sends an empty properties map, so that APIM clears the stored properties", func() {
		obj := dict("manual", "dictionary_manual_spec.json")
		obj.Spec.Manual.Properties = map[string]string{}
		obj.Spec.Manual.EncryptedProperties = nil
		Expect(dictWire(obj)).To(MatchJSON(dictGolden("dictionary_manual_empty_wire.json")))
	})

	It("sends an omitted encryption policy as an empty one", func() {
		obj := dict("dynamic", "dictionary_dynamic_spec.json")
		obj.Spec.Dynamic.Encryption = nil
		Expect(dictWire(obj)).To(MatchJSON(dictGolden("dictionary_dynamic_noencryption_wire.json")))
	})

	It("sends properties left out of the CR as null", func() {
		obj := dict("manual", "dictionary_manual_spec.json")
		obj.Spec.Manual.Properties = nil
		obj.Spec.Manual.EncryptedProperties = nil

		var body struct {
			Manual map[string]any `json:"manual"`
		}
		Expect(json.Unmarshal([]byte(dictWire(obj)), &body)).To(Succeed())
		Expect(body.Manual).To(HaveKeyWithValue("properties", BeNil()))
	})
})

var _ = Describe("Dictionary through the APIM SDK", func() {
	var (
		ctx    context.Context
		fake   *fakeAutomationAPI
		client *apim.SDKClient
	)

	BeforeEach(func() {
		ctx = context.Background()
		fake = newFakeAutomationAPI()
		fake.response = dictState
		DeferCleanup(fake.Close)

		var err error
		client, err = apim.NewSDKClient(ctx, managementContext(fake.URL, bearer("token")))
		Expect(err).ToNot(HaveOccurred())
	})

	It("upserts by hrid, reporting the org and env APIM answers", func() {
		resp, err := apimdictionary.Upsert(ctx, client, toDictDTO(dict("manual", "dictionary_manual_spec.json")))
		Expect(err).ToNot(HaveOccurred())

		sent := fake.lastRequest()
		Expect(sent.Method).To(Equal(http.MethodPut))
		Expect(sent.Path).To(Equal(dictPath))
		Expect(sent.Query.Get("dryRun")).To(Equal("false"))
		Expect(sent.Body).To(HaveKeyWithValue("hrid", "default-manual"))
		Expect(resp.GetOrgID()).To(Equal("DEFAULT"))
		Expect(resp.GetEnvID()).To(Equal("DEFAULT"))
	})

	It("dry-runs, reporting APIM's severe errors and warnings", func() {
		errs, err := apimdictionary.DryRun(ctx, client, toDictDTO(dict("manual", "dictionary_manual_spec.json")))
		Expect(err).ToNot(HaveOccurred())

		Expect(fake.lastRequest().Query.Get("dryRun")).To(Equal("true"))
		Expect(errs.Severe).To(ConsistOf(HaveField("Message", "severe one")))
		Expect(errs.Warning).To(ConsistOf(HaveField("Message", "warning one")))
	})

	It("reports a dry run APIM refuses as a severe finding with APIM's message", func() {
		fake.status = http.StatusBadRequest
		errs, err := apimdictionary.DryRun(ctx, client, toDictDTO(dict("manual", "dictionary_manual_spec.json")))
		Expect(err).ToNot(HaveOccurred())
		Expect(errs.Severe).To(ConsistOf(HaveField("Message", And(
			HavePrefix("request [PUT] "),
			ContainSubstring("failed with status 400 (HRID [x] cannot be found.)"),
		))))
	})

	It("reads the remote dictionary as the payload a PUT sends", func() {
		remote, err := apimdictionary.GetRemote(ctx, client, toDictDTO(dict("manual", "dictionary_manual_spec.json")))
		Expect(err).ToNot(HaveOccurred())

		sent := fake.lastRequest()
		Expect(sent.Method).To(Equal(http.MethodGet))
		Expect(sent.Path).To(Equal(dictPath + "/default-manual"))
		Expect(remote.Dictionary).To(Equal(sdk.Dictionary{
			Hrid:        "default-manual",
			Name:        "Manual Dictionary",
			Description: new("manual description"),
			Deployed:    true,
			Type:        "MANUAL",
			Manual: &sdk.ManualDictionary{
				Properties:          map[string]string{},
				EncryptedProperties: map[string]sdk.EncryptableValue{"apiKey": {Value: "••••••••••••"}},
			},
		}))
	})

	It("reports a dictionary missing from APIM as not found", func() {
		fake.status = http.StatusNotFound
		_, err := apimdictionary.GetState(ctx, client, toDictDTO(dict("manual", "dictionary_manual_spec.json")))
		Expect(errors.IsNotFound(err)).To(BeTrue())
	})

	It("deletes by hrid", func() {
		fake.status = http.StatusNoContent
		Expect(apimdictionary.Delete(ctx, client, toDictDTO(dict("manual", "dictionary_manual_spec.json")))).
			To(Succeed())

		sent := fake.lastRequest()
		Expect(sent.Method).To(Equal(http.MethodDelete))
		Expect(sent.Path).To(Equal(dictPath + "/default-manual"))
	})

	It("counts a dictionary already gone from APIM as deleted", func() {
		fake.status = http.StatusNotFound
		Expect(apimdictionary.Delete(ctx, client, toDictDTO(dict("manual", "dictionary_manual_spec.json")))).
			To(Succeed())
	})
})

var _ = Describe("Dictionary status", func() {
	It("copies the id, org and env, and marks the dictionary Automation API managed", func() {
		obj := dict("manual", "dictionary_manual_spec.json")
		resp := apimdictionary.Response{
			State: sdk.DictionaryState{Id: new("7f3b9d2e")},
			OrgID: "DEFAULT",
			EnvID: "DEV",
		}
		Expect(apimdictionary.UpdateStatus(context.Background(), obj, resp)).To(Succeed())

		Expect(obj.Status.ID).To(Equal("7f3b9d2e"))
		Expect(obj.Status.OrgID).To(Equal("DEFAULT"))
		Expect(obj.Status.EnvID).To(Equal("DEV"))
		Expect(k8s.IsAutomationAPIManaged(obj)).To(BeTrue())
	})

	It("reads a state without an id as an empty id", func() {
		obj := dict("manual", "dictionary_manual_spec.json")
		Expect(apimdictionary.UpdateStatus(context.Background(), obj, apimdictionary.Response{})).To(Succeed())
		Expect(obj.Status.ID).To(BeEmpty())
	})
})

var _ core.OrgEnvIDGetter = apimdictionary.Response{}
