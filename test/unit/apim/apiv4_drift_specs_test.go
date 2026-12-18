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
	"encoding/json"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/apiv4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
)

// apiV4DTO is a DTO whose spec the test fills; stored, new and remote start from it.
func apiV4DTO(spec sdk.ApiV4) apiv4.DTO {
	return apiv4.DTO{ApiV4: spec}
}

var _ = Describe("apiv4.DriftSpecs", func() {
	// compare runs the stored-answer comparison the webhook runs, rules and identity keys included.
	compare := func(stored, newer, remote sdk.ApiV4) plain.Report {
		GinkgoHelper()
		s, n, r := apiv4.DriftSpecs(apiV4DTO(stored), apiV4DTO(newer), apiV4DTO(remote), "ns")
		report, err := plain.Compare(s, n, r, apiv4.DriftKeys...)
		Expect(err).ToNot(HaveOccurred())
		return report
	}

	Describe("plans pair by hrid, whatever their positions", func() {
		free := sdk.PlanV4{Hrid: "a-free", Name: "Free", Description: new("No key")}
		gold := sdk.PlanV4{Hrid: "c-gold", Name: "Gold", Description: new("Paid tier")}
		goldInConsole := gold
		goldInConsole.Description = new("Changed in the console")
		silver := sdk.PlanV4{Hrid: "b-silver", Name: "Silver"}

		It("refuses a console change to a plan when the resource adds a plan before it", func() {
			report := compare(
				sdk.ApiV4{Plans: []sdk.PlanV4{free, gold}},
				sdk.ApiV4{Plans: []sdk.PlanV4{free, silver, gold}},
				sdk.ApiV4{Plans: []sdk.PlanV4{free, goldInConsole}},
			)

			Expect(report.String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
				"-plans[c-gold].description: Paid tier\n+plans[c-gold].description: Changed in the console\n"))
		})

		It("admits a resource that adds a plan and holds the console change", func() {
			report := compare(
				sdk.ApiV4{Plans: []sdk.PlanV4{free, gold}},
				sdk.ApiV4{Plans: []sdk.PlanV4{free, silver, goldInConsole}},
				sdk.ApiV4{Plans: []sdk.PlanV4{free, goldInConsole}},
			)

			Expect(report.Drifted()).To(BeFalse())
		})
	})

	Describe("response templates, Go maps of the SDK type", func() {
		withTemplates := func(templates map[string]map[string]sdk.ResponseTemplate) sdk.ApiV4 {
			return sdk.ApiV4{ResponseTemplates: templates}
		}
		jsonTemplate := func(headers map[string]string) map[string]sdk.ResponseTemplate {
			return map[string]sdk.ResponseTemplate{"application/json": {Status: 504, Headers: headers}}
		}
		declared := map[string]map[string]sdk.ResponseTemplate{
			"GATEWAY_TIMEOUT": jsonTemplate(map[string]string{"x-reason": "timeout"}),
		}

		It("refuses a template the console added: a key missing from a map the resource sets is drift", func() {
			inAPIM := map[string]map[string]sdk.ResponseTemplate{
				"GATEWAY_TIMEOUT": declared["GATEWAY_TIMEOUT"],
				"API_KEY_MISSING": {"*/*": {Status: 401}},
			}

			report := compare(withTemplates(declared), withTemplates(declared), withTemplates(inAPIM))

			Expect(report.String()).To(Equal("--- GKO\n+++ Remote\n@@\n+responseTemplates.API_KEY_MISSING.*/*.status: 401\n"))
		})

		It("refuses a header the console added to a template the resource sets", func() {
			inAPIM := map[string]map[string]sdk.ResponseTemplate{
				"GATEWAY_TIMEOUT": jsonTemplate(map[string]string{"x-reason": "timeout", "retry-after": "5"}),
			}

			report := compare(withTemplates(declared), withTemplates(declared), withTemplates(inAPIM))

			Expect(report.String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
				"+responseTemplates.GATEWAY_TIMEOUT.application/json.headers.retry-after: \"5\"\n"))
		})
	})

	Describe("plan order, when the resource gives every plan one", func() {
		a, b, c := sdk.PlanV4{Hrid: "a"}, sdk.PlanV4{Hrid: "b"}, sdk.PlanV4{Hrid: "c"}
		compareOrder := func(stored, remote []sdk.PlanV4, planOrder []string) plain.Report {
			GinkgoHelper()
			newer := apiV4DTO(sdk.ApiV4{Plans: []sdk.PlanV4{a, b}})
			newer.PlanOrder = planOrder
			s, n, r := apiv4.DriftSpecs(apiV4DTO(sdk.ApiV4{Plans: stored}), newer, apiV4DTO(sdk.ApiV4{Plans: remote}), "ns")
			report, err := plain.Compare(s, n, r, apiv4.DriftKeys...)
			Expect(err).ToNot(HaveOccurred())
			return report
		}

		It("refuses an update after the console reordered the plans", func() {
			report := compareOrder([]sdk.PlanV4{a, b}, []sdk.PlanV4{b, a}, []string{"a", "b"})

			Expect(report.String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
				"-planOrder:\n-- a\n-- b\n+planOrder:\n+- b\n+- a\n"))
		})

		It("admits a resource that reorders the plans itself", func() {
			Expect(compareOrder([]sdk.PlanV4{a, b}, []sdk.PlanV4{a, b}, []string{"b", "a"}).Drifted()).To(BeFalse())
		})

		It("admits a console reorder when the resource gives no plan order", func() {
			Expect(compareOrder([]sdk.PlanV4{a, b}, []sdk.PlanV4{b, a}, nil).Drifted()).To(BeFalse())
		})

		It("reports a plan added in the console as the plan, not as a change of order", func() {
			report := compareOrder([]sdk.PlanV4{a, b}, []sdk.PlanV4{c, a, b}, []string{"a", "b"})

			Expect(report.String()).To(SatisfyAll(ContainSubstring("plans[c]"), Not(ContainSubstring("planOrder"))))
		})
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

	It("leaves out the members, categories and groups neither the stored answer nor APIM holds: APIM drops the unknown ones", func() {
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

	It("refuses an update after the console removed a member, a category and a group the resource lists", func() {
		alice := sdk.Member{Source: "memory", SourceId: "alice", Role: "USER"}
		bob := sdk.Member{Source: "memory", SourceId: "bob", Role: "USER"}
		resource := sdk.ApiV4{
			Members: []sdk.Member{alice, bob}, Categories: []string{"finance", "orders"}, Groups: []string{"ns-dev", "ns-ops"},
		}

		report := compare(
			resource,
			resource,
			sdk.ApiV4{Members: []sdk.Member{alice}, Categories: []string{"orders"}, Groups: []string{"ns-dev"}},
		)

		Expect(report.String()).To(SatisfyAll(
			ContainSubstring("-members[memory:bob].sourceId: bob"),
			ContainSubstring("-categories:\n-- finance\n-- orders\n+categories:\n+- orders"),
			ContainSubstring("-groups:\n-- dev\n-- ops\n+groups:\n+- dev"),
		))
	})

	It("refuses a member, a category and a group added in the console when the resource lists only unknown ones", func() {
		ops := sdk.Member{Source: "memory", SourceId: "ops", Role: "USER"}
		resource := sdk.ApiV4{
			Members:    []sdk.Member{{Source: "memory", SourceId: "typo", Role: "USER"}},
			Categories: []string{"typo"},
			Groups:     []string{"ns-typo"},
		}

		report := compare(
			sdk.ApiV4{},
			resource,
			sdk.ApiV4{Members: []sdk.Member{ops}, Categories: []string{"ops"}, Groups: []string{"ops"}},
		)

		Expect(report.String()).To(SatisfyAll(
			ContainSubstring("+members[memory:ops].sourceId: ops"),
			ContainSubstring("+categories:\n+- ops"),
			ContainSubstring("+groups:\n+- ops"),
		))
	})

	Describe("members, categories and groups a resource leaves out or empty: APIM's write clears them", func() {
		ops := sdk.Member{Source: "memory", SourceId: "ops", Role: "USER"}
		atLastWrite := sdk.ApiV4{Description: new("v1")}
		addedInAPIM := map[string]sdk.ApiV4{
			"members":    {Description: new("v1"), Members: []sdk.Member{ops}},
			"categories": {Description: new("v1"), Categories: []string{"ops"}},
			"groups":     {Description: new("v1"), Groups: []string{"ops"}},
		}
		resource := func(empty bool) sdk.ApiV4 {
			spec := sdk.ApiV4{Description: new("v2")}
			if empty {
				spec.Members, spec.Categories, spec.Groups = []sdk.Member{}, []string{}, []string{}
			}
			return spec
		}

		DescribeTable("refuses an update after the console added one",
			func(list string, empty bool, reported string) {
				report := compare(atLastWrite, resource(empty), addedInAPIM[list])

				Expect(report.String()).To(ContainSubstring(reported))
			},
			Entry("a member, resource without members", "members", false, "+members[memory:ops]"),
			Entry("a member, resource with no members", "members", true, "+members[memory:ops]"),
			Entry("a category, resource without categories", "categories", false, "+categories:\n+- ops"),
			Entry("a category, resource with no categories", "categories", true, "+categories:\n+- ops"),
			Entry("a group, resource without groups", "groups", false, "+groups:\n+- ops"),
			Entry("a group, resource with no groups", "groups", true, "+groups:\n+- ops"),
		)

		DescribeTable("admits the update when the console added none",
			func(empty bool) {
				Expect(compare(atLastWrite, resource(empty), atLastWrite).Drifted()).To(BeFalse())
			},
			Entry("resource without them", false),
			Entry("resource with empty lists", true),
		)

		It("admits the update when APIM added one at the last write: its answer holds it", func() {
			withOps := addedInAPIM["members"]

			Expect(compare(withOps, resource(false), withOps).Drifted()).To(BeFalse())
		})
	})

	Describe("groups of a resource without groups, through the stored answer and the fetched remote", func() {
		// stateOf is APIM's state of the API dto describes, holding groups.
		stateOf := func(dto apiv4.DTO, groups ...string) sdk.ApiV4State {
			GinkgoHelper()
			raw, err := json.Marshal(dto.ApiV4)
			Expect(err).ToNot(HaveOccurred())
			var state sdk.ApiV4State
			Expect(json.Unmarshal(raw, &state)).To(Succeed())
			state.Groups = groups
			return state
		}

		DescribeTable("after the console added a group",
			func(annotations map[string]string, drifted bool) {
				old := apiV4ForSDK()
				old.Spec.Groups = nil
				old.Annotations = annotations
				answer, err := json.Marshal(stateOf(toAPIV4DTO(old), "dev"))
				Expect(err).ToNot(HaveOccurred())
				payload, err := remote.Encode(answer)
				Expect(err).ToNot(HaveOccurred())
				old.SetRemotePayload(payload)
				edited := old.DeepCopy()
				edited.Spec.Description = new("v2")
				newer := toAPIV4DTO(edited)

				stored, ok, err := apiv4.StoredRemote(old, newer)
				Expect(err).ToNot(HaveOccurred())
				Expect(ok).To(BeTrue())
				inAPIM := apiv4.RemoteDTO(newer, stateOf(toAPIV4DTO(old), "dev", "ops"))
				s, n, r := apiv4.DriftSpecs(stored, newer, inAPIM, edited.Namespace)
				report, err := plain.Compare(s, n, r, apiv4.DriftKeys...)

				Expect(err).ToNot(HaveOccurred())
				Expect(report.Drifted()).To(Equal(drifted), report.String())
			},
			Entry("admits it under gravitee.io/ignore-groups: APIM owns the groups",
				map[string]string{core.IgnoreGroupsAnnotation: "true"}, false),
			Entry("refuses it without the annotation: the next sync would clear the group", nil, true),
		)
	})

	It("admits a resource listing only unknown groups after the console removed every group", func() {
		report := compare(
			sdk.ApiV4{Groups: []string{"dev"}},
			sdk.ApiV4{Groups: []string{"ns-typo"}},
			sdk.ApiV4{},
		)

		Expect(report.Drifted()).To(BeFalse())
	})

	It("compares groups without the namespace prefix, as a set", func() {
		inAPIM := apiV4DTO(sdk.ApiV4{Groups: []string{"b", "a"}})
		newer := apiV4DTO(sdk.ApiV4{Groups: []string{"ns-a", "ns-b"}})

		_, spec, remote := apiv4.DriftSpecs(inAPIM, newer, inAPIM, "ns")

		Expect(spec.Groups).To(Equal([]string{"a", "b"}))
		Expect(remote.Groups).To(Equal([]string{"a", "b"}))
	})

	It("orders categories, labels and tags on every side: they are sets to APIM", func() {
		dto := apiV4DTO(sdk.ApiV4{
			Categories: []string{"orders", "finance"},
			Labels:     []string{"internal", "beta"},
			Tags:       []string{"public", "eu"},
		})

		stored, newer, remote := apiv4.DriftSpecs(dto, dto, dto, "ns")

		for _, spec := range []apiv4.DriftSpec{stored, newer, remote} {
			Expect(spec.Categories).To(Equal([]string{"finance", "orders"}))
			Expect(spec.Labels).To(Equal([]string{"beta", "internal"}))
			Expect(spec.Tags).To(Equal([]string{"eu", "public"}))
		}
	})

	It("pairs metadata by name and properties by key: their order means nothing to APIM", func() {
		resource := sdk.ApiV4{
			Metadata:   []sdk.Metadata{{Name: "team", Value: new("orders")}, {Name: "owner", Value: new("ops")}},
			Properties: []sdk.Property{{Key: "b", Value: "2"}, {Key: "a", Value: "1"}},
		}
		inAPIM := sdk.ApiV4{
			Metadata:   []sdk.Metadata{{Name: "owner", Value: new("ops")}, {Name: "team", Value: new("orders")}},
			Properties: []sdk.Property{{Key: "a", Value: "1"}, {Key: "b", Value: "2"}},
		}
		changed := inAPIM
		changed.Metadata = []sdk.Metadata{{Name: "owner", Value: new("ops")}, {Name: "team", Value: new("console")}}

		Expect(compare(inAPIM, resource, changed).String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
			"-metadata[team].value: orders\n+metadata[team].value: console\n"))
	})

	It("leaves the DTOs it was given unchanged", func() {
		dto := apiV4DTO(sdk.ApiV4{Plans: []sdk.PlanV4{{Hrid: "b"}, {Hrid: "a"}}, Groups: []string{"ns-a"}})

		apiv4.DriftSpecs(dto, dto, dto, "ns")

		Expect(dto.Plans).To(HaveExactElements(HaveField("Hrid", "b"), HaveField("Hrid", "a")))
		Expect(dto.Groups).To(Equal([]string{"ns-a"}))
	})
})
