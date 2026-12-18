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
	"fmt"
	"net/http"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/group"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	admissiongroup "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/group"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	apimgroup "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/group"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
)

var _ = Describe("apimgroup.StoredAnswer", func() {
	It("keeps APIM's answer to the upsert as received, with no call after the PUT", func() {
		ctx := context.Background()
		fake := newFakeAutomationAPI()
		DeferCleanup(fake.Close)
		client, err := apim.NewSDKClient(ctx, managementContext(fake.URL, bearer("token")))
		Expect(err).ToNot(HaveOccurred())

		resp, err := apimgroup.Upsert(ctx, client, toDTO(developers()))
		Expect(err).ToNot(HaveOccurred())

		answer, ok := apimgroup.StoredAnswer(resp)

		Expect(ok).To(BeTrue())
		Expect(answer).To(MatchJSON(groupState))
		Expect(fake.lastRequest().Method).To(Equal(http.MethodPut), "no call to APIM after the PUT")
	})
})

var _ = Describe("apimgroup.StoredRemote", func() {
	storedState := `{"hrid": "default-developers", "name": "Developers", "notifyMembers": true,
		"members": [{"source": "memory", "sourceId": "console-added", "roles": {"API": "USER"}}],
		"defaultMemberRoles": {"api": "USER"}}`

	withStoredAnswer := func(grp *v1alpha1.Group) *v1alpha1.Group {
		GinkgoHelper()
		payload, err := remote.Encode([]byte(storedState))
		Expect(err).ToNot(HaveOccurred())
		grp.SetRemotePayload(payload)
		return grp
	}

	It("maps the stored answer as a fetched remote is mapped", func() {
		dto := toDTO(developers())

		stored, ok, err := apimgroup.StoredRemote(withStoredAnswer(developers()), dto)

		Expect(err).ToNot(HaveOccurred())
		Expect(ok).To(BeTrue())
		var state sdk.GroupState
		Expect(json.Unmarshal([]byte(storedState), &state)).To(Succeed())
		Expect(stored).To(Equal(apimgroup.RemoteDTO(dto, state)))
		Expect(stored.Members).To(ConsistOf(HaveField("SourceId", "console-added")))
	})

	It("carries the resource's members under ignore-members, as a fetched remote does", func() {
		edited := developers()
		edited.Spec.Members = []group.Member{{Source: "memory", SourceID: "api1"}}
		edited.Annotations = map[string]string{core.IgnoreMembersAnnotation: "true"}

		stored, ok, err := apimgroup.StoredRemote(withStoredAnswer(developers()), toDTO(edited))

		Expect(err).ToNot(HaveOccurred())
		Expect(ok).To(BeTrue())
		Expect(stored.Members).To(Equal(toDTO(edited).Members))
	})

	DescribeTable("has nothing to compare with",
		func(payload string) {
			old := developers()
			old.SetRemotePayload(payload)

			_, ok, err := apimgroup.StoredRemote(old, toDTO(developers()))

			Expect(err).ToNot(HaveOccurred())
			Expect(ok).To(BeFalse())
		},
		Entry("when no answer is stored", ""),
		Entry("when the answer was stored by another version", "v0:H4sI"),
		Entry("when the answer was stored before the version prefix", "H4sI"),
	)

	It("fails on a stored answer it cannot read", func() {
		old := developers()
		old.SetRemotePayload("v1:not a payload")

		_, _, err := apimgroup.StoredRemote(old, toDTO(developers()))

		Expect(err).To(HaveOccurred())
	})
})

var _ = Describe("apimgroup.DriftSpecs", func() {
	member := func(sourceID string) sdk.GroupMember {
		return sdk.GroupMember{Source: "memory", SourceId: sourceID, Roles: map[string]string{"API": "USER"}}
	}
	withMembers := func(members ...sdk.GroupMember) apimgroup.DTO {
		return apimgroup.DTO{Group: sdk.Group{Name: "Developers", Members: members}}
	}
	compare := func(stored, newer, inAPIM apimgroup.DTO) plain.Report {
		GinkgoHelper()
		s, n, r := apimgroup.DriftSpecs(stored, newer, inAPIM, "default")
		report, err := plain.Compare(s, n, r, apimgroup.DriftKeys...)
		Expect(err).ToNot(HaveOccurred())
		return report
	}

	It("pairs members by identity: APIM answers them in no set order", func() {
		stored := withMembers(member("a"), member("b"))
		inAPIM := withMembers(member("b"), member("a"))

		Expect(compare(stored, stored, inAPIM).Drifted()).To(BeFalse())
	})

	It("admits a resource that adds a member added in the console, though it lists one APIM dropped", func() {
		stored := withMembers(member("known"))
		inAPIM := withMembers(member("known"), member("console-added"))
		newer := withMembers(member("known"), member("dropped-by-apim"), member("console-added"))

		Expect(compare(stored, newer, inAPIM).Drifted()).To(BeFalse())
	})

	It("refuses a member removed in the console that the resource still lists", func() {
		stored := withMembers(member("a"), member("b"))
		inAPIM := withMembers(member("a"))

		Expect(compare(stored, stored, inAPIM).Drifted()).To(BeTrue())
	})

	It("admits a resource that removes a member and adds the one added in the console", func() {
		stored := withMembers(member("alice"), member("bob"))
		inAPIM := withMembers(member("alice"), member("bob"), member("carol"))
		newer := withMembers(member("bob"), member("carol"))

		Expect(compare(stored, newer, inAPIM).Drifted()).To(BeFalse())
	})

	It("names the member whose role the console changed, though the resource removed another one", func() {
		owner := member("bob")
		owner.Roles = map[string]string{"API": "OWNER"}
		stored := withMembers(member("alice"), member("bob"))
		inAPIM := withMembers(member("alice"), owner)

		Expect(compare(stored, withMembers(member("bob")), inAPIM).String()).To(Equal("--- GKO\n+++ Remote\n@@\n" +
			"-members[memory:bob].roles.API: USER\n+members[memory:bob].roles.API: OWNER\n"))
		Expect(compare(stored, withMembers(owner), inAPIM).Drifted()).To(BeFalse())
	})

	DescribeTable("refuses a member added in the console when the resource sets none: APIM's write clears them",
		func(members []sdk.GroupMember) {
			stored := apimgroup.DTO{Group: sdk.Group{Name: "Developers"}}
			newer := apimgroup.DTO{Group: sdk.Group{Name: "Devs", Members: members}}

			report := compare(stored, newer, withMembers(member("console-added")))

			Expect(report.String()).To(ContainSubstring("+members[memory:console-added].sourceId: console-added\n"))
		},
		Entry("resource without members", nil),
		Entry("resource with an empty list", []sdk.GroupMember{}),
	)

	DescribeTable("admits a resource that sets no members when the console added none",
		func(members []sdk.GroupMember) {
			stored := apimgroup.DTO{Group: sdk.Group{Name: "Developers"}}
			newer := apimgroup.DTO{Group: sdk.Group{Name: "Devs", Members: members}}

			Expect(compare(stored, newer, stored).Drifted()).To(BeFalse())
		},
		Entry("resource without members", nil),
		Entry("resource with an empty list", []sdk.GroupMember{}),
	)

	DescribeTable("compares a group without members after the console added one, through the stored answer and "+
		"the fetched remote",
		func(annotations map[string]string, drifted bool) {
			// stateWith is APIM's state of the group, holding members.
			stateWith := func(members ...sdk.GroupMember) sdk.GroupState {
				return sdk.GroupState{Hrid: "default-developers", Name: "Developers", NotifyMembers: new(true),
					Members: members}
			}
			old := developers()
			old.Annotations = annotations
			answer, err := json.Marshal(stateWith(member("alice")))
			Expect(err).ToNot(HaveOccurred())
			payload, err := remote.Encode(answer)
			Expect(err).ToNot(HaveOccurred())
			old.SetRemotePayload(payload)
			edited := old.DeepCopy()
			edited.Spec.Name = "Devs"
			newer := toDTO(edited)

			stored, ok, err := apimgroup.StoredRemote(old, newer)
			Expect(err).ToNot(HaveOccurred())
			Expect(ok).To(BeTrue())
			report := compare(stored, newer, apimgroup.RemoteDTO(newer, stateWith(member("alice"), member("console-added"))))

			Expect(report.Drifted()).To(Equal(drifted), report.String())
		},
		Entry("admits it under gravitee.io/ignore-members: APIM owns the members",
			map[string]string{core.IgnoreMembersAnnotation: "true"}, false),
		Entry("refuses it without the annotation: the next sync would clear the member", nil, true),
	)

	It("still refuses a member added in the console that the resource does not list", func() {
		stored := withMembers(member("known"))
		inAPIM := withMembers(member("known"), member("console-added"))

		report := compare(stored, stored, inAPIM)

		Expect(report.Drifted()).To(BeTrue())
		Expect(report.String()).To(ContainSubstring("console-added"))
	})
})

var _ = Describe("Group webhook drift with a stored answer", func() {
	member := func(sourceID string) sdk.GroupMember {
		return sdk.GroupMember{Source: "memory", SourceId: sourceID, Roles: map[string]string{"API": "USER"}}
	}

	// webhook is the Group webhook's lifecycle, with its own drift rules, against an APIM that answers inAPIM.
	webhook := func(inAPIM ...sdk.GroupMember) admissiongroup.Lifecycle {
		a := admissiongroup.NewAdmissionCtrl().Lifecycle
		a.ClientFactory = func(context.Context, *v1alpha1.Group) (*apim.SDKClient, error) { return nil, nil }
		a.DryRun = func(context.Context, *apim.SDKClient, apimgroup.DTO) (*errors.AdmissionErrors, error) {
			return errors.NewAdmissionErrors(), nil
		}
		a.GetRemote = func(_ context.Context, _ *apim.SDKClient, dto apimgroup.DTO) (apimgroup.DTO, error) {
			dto.Members = inAPIM
			return dto, nil
		}
		return a
	}

	BeforeEach(func() {
		enabled := env.Config.DriftDetection.Enabled
		env.Config.DriftDetection.Enabled = true
		DeferCleanup(func() { env.Config.DriftDetection.Enabled = enabled })
	})

	// storedWith returns a synced group whose status keeps an answer listing members.
	storedWith := func(members ...sdk.GroupMember) *v1alpha1.Group {
		GinkgoHelper()
		grp := developers()
		grp.Status.ID = "4d1c5f0a-0000-0000-0000-000000000001"
		answer, err := json.Marshal(sdk.GroupState{Hrid: "default-developers", Name: "Developers", Members: members})
		Expect(err).ToNot(HaveOccurred())
		payload, err := remote.Encode(answer)
		Expect(err).ToNot(HaveOccurred())
		grp.SetRemotePayload(payload)
		return grp
	}

	It("refuses a rename of a group without members after the console added one", func() {
		old := storedWith()
		updated := old.DeepCopy()
		updated.Spec.Name = "Devs"

		errs := webhook(member("console-added")).ValidateUpdate(context.Background(), old, updated)

		Expect(fmt.Sprint(errs.Severe)).To(ContainSubstring("members[memory:console-added]"))
	})

	It("admits a rename of a group without members when the console added none", func() {
		old := storedWith()
		updated := old.DeepCopy()
		updated.Spec.Name = "Devs"

		errs := webhook().ValidateUpdate(context.Background(), old, updated)

		Expect(errs.Severe).To(BeEmpty())
	})

	It("pairs members by identity: an order APIM changed on its own is not drift", func() {
		old := storedWith(member("a"), member("b"))
		updated := old.DeepCopy()
		updated.Spec.Members = []group.Member{
			{Source: "memory", SourceID: "a", Roles: map[group.RoleScope]string{group.APIRoleScope: "USER"}},
			{Source: "memory", SourceID: "b", Roles: map[group.RoleScope]string{group.APIRoleScope: "USER"}},
		}
		old.Spec.Members = updated.Spec.Members

		errs := webhook(member("b"), member("a")).ValidateUpdate(context.Background(), old, updated)

		Expect(errs.Severe).To(BeEmpty())
	})
})
