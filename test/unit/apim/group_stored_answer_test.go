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

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/group"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	apimgroup "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/group"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
)

var _ = Describe("apimgroup.StoredAnswer", func() {
	It("keeps APIM's answer to the upsert as received, and the spec it holds, with no call after the PUT", func() {
		ctx := context.Background()
		fake := newFakeAutomationAPI()
		DeferCleanup(fake.Close)
		client, err := apim.NewSDKClient(ctx, managementContext(fake.URL, bearer("token")))
		Expect(err).ToNot(HaveOccurred())

		resp, err := apimgroup.Upsert(ctx, client, toDTO(developers()))
		Expect(err).ToNot(HaveOccurred())

		answer, spec, ok := apimgroup.StoredAnswer(resp)

		Expect(ok).To(BeTrue())
		Expect(answer).To(MatchJSON(groupState))
		Expect(spec).To(Equal(resp.State.Spec()))
		Expect(fake.lastRequest().Method).To(Equal(http.MethodPut), "no call to APIM after the PUT")
	})
})

var _ = Describe("apimgroup.StoredRemote", func() {
	storedState := `{"hrid": "default-developers", "name": "Developers", "notifyMembers": true,
		"members": [{"source": "memory", "sourceId": "console-added", "roles": {"API": "USER"}}],
		"defaultMemberRoles": {"api": "USER"}}`

	withStoredAnswer := func(grp *v1alpha1.Group) *v1alpha1.Group {
		GinkgoHelper()
		var state sdk.GroupState
		Expect(json.Unmarshal([]byte(storedState), &state)).To(Succeed())
		payload, err := remote.Encode([]byte(storedState))
		Expect(err).ToNot(HaveOccurred())
		hash, err := remote.Hash(state.Spec())
		Expect(err).ToNot(HaveOccurred())
		grp.SetRemotePayload(payload, hash)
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
		func(payload, hash string) {
			old := developers()
			old.SetRemotePayload(payload, hash)

			_, ok, err := apimgroup.StoredRemote(old, toDTO(developers()))

			Expect(err).ToNot(HaveOccurred())
			Expect(ok).To(BeFalse())
		},
		Entry("when no answer is stored", "", ""),
		Entry("when only the hash is stored", "", "v1:sha256:00"),
		Entry("when the answer was stored by another version", "H4sI", "v0:sha256:00"),
	)

	It("fails on a stored answer it cannot read", func() {
		old := developers()
		old.SetRemotePayload("not a payload", "v1:sha256:00")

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

	It("still refuses a member added in the console that the resource does not list", func() {
		stored := withMembers(member("known"))
		inAPIM := withMembers(member("known"), member("console-added"))

		report := compare(stored, stored, inAPIM)

		Expect(report.Drifted()).To(BeTrue())
		Expect(report.String()).To(ContainSubstring("console-added"))
	})
})

var _ = Describe("apimgroup.RemoteUnchanged", func() {
	lastWrite := `{"hrid": "default-developers", "name": "Developers", "notifyMembers": true}`

	// fetched returns APIM's current state of the group, as the webhook maps it.
	fetched := func(state string) apimgroup.DTO {
		GinkgoHelper()
		var s sdk.GroupState
		Expect(json.Unmarshal([]byte(state), &s)).To(Succeed())
		return apimgroup.RemoteDTO(toDTO(developers()), s)
	}
	// withHashOnly returns the group with only the hash of APIM's answer to its last write in its status.
	withHashOnly := func() *v1alpha1.Group {
		GinkgoHelper()
		var s sdk.GroupState
		Expect(json.Unmarshal([]byte(lastWrite), &s)).To(Succeed())
		hash, err := remote.Hash(s.Spec())
		Expect(err).ToNot(HaveOccurred())
		grp := developers()
		grp.SetRemotePayload("", hash)
		return grp
	}

	It("is true when APIM holds what it answered at the last write", func() {
		Expect(apimgroup.RemoteUnchanged(withHashOnly(), fetched(lastWrite))).To(BeTrue())
	})

	It("is false when APIM changed since the last write", func() {
		changed := `{"hrid": "default-developers", "name": "Changed in the console", "notifyMembers": true}`

		Expect(apimgroup.RemoteUnchanged(withHashOnly(), fetched(changed))).To(BeFalse())
	})

	It("is false when the status keeps no hash", func() {
		Expect(apimgroup.RemoteUnchanged(developers(), fetched(lastWrite))).To(BeFalse())
	})
})
