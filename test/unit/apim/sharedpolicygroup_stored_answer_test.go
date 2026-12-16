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
	"reflect"
	"strings"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/sharedpolicygroups"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/policygroups"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	spg "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/sharedpolicygroup"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
)

// spgAnswer is APIM's answer to the PUT of spgSpecFile, as SharedPolicyGroupState: the step configuration holds the
// defaults of the rate-limit schema APIM fills in when it stores it.
const (
	spgSpecFile   = "testdata/sharedpolicygroup_spec.json"
	spgAnswerFile = "testdata/sharedpolicygroup_answer.json"
)

func readSPGTestdata(name string) []byte {
	GinkgoHelper()
	data, err := os.ReadFile(name)
	Expect(err).ToNot(HaveOccurred())
	return data
}

// completeLimits is a shared policy group whose spec sets every field the SDK payload has.
func completeLimits() *v1alpha1.SharedPolicyGroup {
	GinkgoHelper()
	obj := limits()
	spec := &sharedpolicygroups.SharedPolicyGroup{}
	Expect(json.Unmarshal(readSPGTestdata(spgSpecFile), spec)).To(Succeed())
	obj.Spec.SharedPolicyGroup = spec
	return obj
}

// spgAnswerDTO returns the answer, changed by edit as a console user would change it, mapped as a fetched remote.
func spgAnswerDTO(dto spg.DTO, edit func(state map[string]any)) spg.DTO {
	GinkgoHelper()
	var state map[string]any
	Expect(json.Unmarshal(readSPGTestdata(spgAnswerFile), &state)).To(Succeed())
	if edit != nil {
		edit(state)
	}
	body, err := json.Marshal(state)
	Expect(err).ToNot(HaveOccurred())
	var answer sdk.SharedPolicyGroupState
	Expect(json.Unmarshal(body, &answer)).To(Succeed())
	return spg.RemoteDTO(dto, answer)
}

func firstStepOf(state map[string]any) map[string]any {
	GinkgoHelper()
	steps, ok := state["steps"].([]any)
	Expect(ok).To(BeTrue())
	step, ok := steps[0].(map[string]any)
	Expect(ok).To(BeTrue())
	return step
}

func configurationOf(step map[string]any) map[string]any {
	GinkgoHelper()
	configuration, ok := step["configuration"].(map[string]any)
	Expect(ok).To(BeTrue())
	return configuration
}

// compareSPG compares as the shared policy group webhook does when the status keeps APIM's answer.
func compareSPG(stored, newer, inAPIM spg.DTO) plain.Report {
	GinkgoHelper()
	l := policygroups.NewAdmissionCtrl().Lifecycle
	Expect(l.StoredRemote).ToNot(BeNil())
	var s, n, r any = stored, newer, inAPIM
	if l.DriftSpecs != nil {
		s, n, r = l.DriftSpecs(stored, newer, inAPIM, "default")
	}
	report, err := plain.Compare(s, n, r, l.DriftKeys...)
	Expect(err).ToNot(HaveOccurred())
	return report
}

// jsonFields returns the JSON names of the fields of t.
func jsonFields(t reflect.Type) []string {
	var names []string
	for i := range t.NumField() {
		f := t.Field(i)
		if name, _, _ := strings.Cut(f.Tag.Get("json"), ","); name != "" && name != "-" {
			names = append(names, name)
		}
	}
	return names
}

var _ = Describe("spg.StoredAnswer", func() {
	It("keeps APIM's answer to the upsert as received, with no call after the PUT", func() {
		ctx := context.Background()
		fake := newFakeAutomationAPI()
		fake.response = spgState
		DeferCleanup(fake.Close)
		client, err := apim.NewSDKClient(ctx, managementContext(fake.URL, bearer("token")))
		Expect(err).ToNot(HaveOccurred())

		resp, err := spg.Upsert(ctx, client, toSPGDTO(limits()))
		Expect(err).ToNot(HaveOccurred())

		answer, ok := spg.StoredAnswer(resp)

		Expect(ok).To(BeTrue())
		Expect(answer).To(MatchJSON(spgState))
		Expect(fake.lastRequest().Method).To(Equal(http.MethodPut), "no call to APIM after the PUT")
	})

	It("keeps no answer that APIM does not mark as the stored state: an older APIM answers the request back", func() {
		ctx := context.Background()
		fake := newFakeAutomationAPI()
		fake.response = spgState
		fake.headers = http.Header{}
		DeferCleanup(fake.Close)
		client, err := apim.NewSDKClient(ctx, managementContext(fake.URL, bearer("token")))
		Expect(err).ToNot(HaveOccurred())

		resp, err := spg.Upsert(ctx, client, toSPGDTO(limits()))
		Expect(err).ToNot(HaveOccurred())

		_, ok := spg.StoredAnswer(resp)

		Expect(ok).To(BeFalse())
	})

	It("has no answer to keep for an upsert that reached no remote", func() {
		_, ok := spg.StoredAnswer(spg.Response{})

		Expect(ok).To(BeFalse())
	})
})

var _ = Describe("spg.StoredRemote", func() {
	withStoredAnswer := func(obj *v1alpha1.SharedPolicyGroup) *v1alpha1.SharedPolicyGroup {
		GinkgoHelper()
		payload, err := remote.Encode(readSPGTestdata(spgAnswerFile))
		Expect(err).ToNot(HaveOccurred())
		obj.SetRemotePayload(payload)
		return obj
	}

	It("maps the stored answer as a fetched remote is mapped", func() {
		dto := toSPGDTO(completeLimits())

		stored, ok, err := spg.StoredRemote(withStoredAnswer(completeLimits()), dto)

		Expect(err).ToNot(HaveOccurred())
		Expect(ok).To(BeTrue())
		Expect(stored).To(Equal(spgAnswerDTO(dto, nil)))
		Expect(stored.Steps[0].Configuration.Object).To(HaveKeyWithValue("async", false))
	})

	It("carries the legacy addressing of the resource, as a fetched remote does", func() {
		dto := toSPGDTO(legacyLimits())

		stored, ok, err := spg.StoredRemote(withStoredAnswer(legacyLimits()), dto)

		Expect(err).ToNot(HaveOccurred())
		Expect(ok).To(BeTrue())
		Expect(stored.HridContainsUUID).To(BeTrue())
	})

	DescribeTable("has nothing to compare with",
		func(payload string) {
			old := limits()
			old.SetRemotePayload(payload)

			_, ok, err := spg.StoredRemote(old, toSPGDTO(limits()))

			Expect(err).ToNot(HaveOccurred())
			Expect(ok).To(BeFalse())
		},
		Entry("when no answer is stored", ""),
		Entry("when the answer was stored by another version", "v0:H4sI"),
		Entry("when the answer was stored before the version prefix", "H4sI"),
	)

	It("fails on a stored answer it cannot read", func() {
		old := limits()
		old.SetRemotePayload("v1:not a payload")

		_, _, err := spg.StoredRemote(old, toSPGDTO(limits()))

		Expect(err).To(HaveOccurred())
	})
})

var _ = Describe("SharedPolicyGroup drift on APIM's answer at the last write", func() {
	var resource spg.DTO

	BeforeEach(func() {
		resource = toSPGDTO(completeLimits())
	})

	It("maps a resource that sets every field of the payload", func() {
		var payload map[string]any
		body, err := json.Marshal(resource)
		Expect(err).ToNot(HaveOccurred())
		Expect(json.Unmarshal(body, &payload)).To(Succeed())

		Expect(payload).To(HaveEach(Not(BeZero())))
		Expect(payload).To(HaveLen(len(jsonFields(reflect.TypeFor[sdk.SharedPolicyGroup]()))))
		Expect(firstStepOf(payload)).To(HaveLen(len(jsonFields(reflect.TypeFor[sdk.StepV4]()))))
	})

	It("maps the resource as APIM answers it, on every field the resource sets", func() {
		// Nothing stored: every path APIM holds is compared with the resource.
		report := compareSPG(spg.DTO{}, resource, spgAnswerDTO(resource, nil))

		Expect(report.Drifted()).To(BeFalse(), report.String())
	})

	It("admits an update when APIM holds what it stored, plugin defaults included", func() {
		answer := spgAnswerDTO(resource, nil)
		resource.Description = new("updated description")

		Expect(compareSPG(answer, resource, answer).Drifted()).To(BeFalse())
	})

	It("admits a resource without steps when APIM answers an empty list", func() {
		answer := spgAnswerDTO(resource, func(state map[string]any) { state["steps"] = []any{} })
		resource.Steps = nil

		Expect(compareSPG(answer, resource, answer).Drifted()).To(BeFalse())
	})

	It("admits a console change to a plugin default the resource leaves out", func() {
		stored := spgAnswerDTO(resource, nil)
		inAPIM := spgAnswerDTO(resource, func(state map[string]any) {
			configurationOf(firstStepOf(state))["async"] = true
		})

		Expect(compareSPG(stored, resource, inAPIM).Drifted()).To(BeFalse())
	})

	It("refuses a console change to a configuration value the resource sets, naming it", func() {
		stored := spgAnswerDTO(resource, nil)
		inAPIM := spgAnswerDTO(resource, func(state map[string]any) {
			rate, ok := configurationOf(firstStepOf(state))["rate"].(map[string]any)
			Expect(ok).To(BeTrue())
			rate["limit"] = 20
		})

		Expect(compareSPG(stored, resource, inAPIM).String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
			"-steps[0].configuration.rate.limit: 10\n+steps[0].configuration.rate.limit: 20\n"))

		resource.Steps[0].Configuration.Object["rate"].(map[string]any)["limit"] = int64(20)
		Expect(compareSPG(stored, resource, inAPIM).Drifted()).To(BeFalse(), "the resource holds the console change")
	})

	It("refuses a step the console inserted before the resource's, and admits the resource that inserts it", func() {
		headers := map[string]any{"enabled": true, "policy": "transform-headers", "name": "Headers",
			"configuration": map[string]any{"scope": "REQUEST"}}
		stored := spgAnswerDTO(resource, nil)
		inAPIM := spgAnswerDTO(resource, func(state map[string]any) {
			state["steps"] = append([]any{headers}, state["steps"].([]any)...)
		})

		Expect(compareSPG(stored, resource, inAPIM).Drifted()).To(BeTrue())

		withHeaders := spgAnswerDTO(resource, func(state map[string]any) {
			state["steps"] = []any{headers, map[string]any{"enabled": true, "policy": "rate-limit", "name": "Rate Limit",
				"description": "k8s rate limit", "configuration": map[string]any{"addHeaders": true,
					"rate": map[string]any{"limit": 10, "periodTime": 1, "periodTimeUnit": "MINUTES"}},
				"condition":        "{#request.headers['x-limited'] != null}",
				"messageCondition": "{#message.headers['x-limited'] != null}"}}
		})
		resource.Steps = withHeaders.Steps
		Expect(compareSPG(stored, resource, inAPIM).Drifted()).To(BeFalse())
	})
})
