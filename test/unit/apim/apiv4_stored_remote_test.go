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

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/apiv4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
)

var _ = Describe("apiv4.StoredRemote", func() {
	// withStoredAnswer returns an API whose status keeps apiV4State as the answer of its last write.
	withStoredAnswer := func() *v1alpha1.ApiV4Definition {
		GinkgoHelper()
		var state sdk.ApiV4State
		Expect(json.Unmarshal([]byte(apiV4State), &state)).To(Succeed())
		payload, err := remote.Encode([]byte(apiV4State))
		Expect(err).ToNot(HaveOccurred())
		hash, err := remote.Hash(state.Spec())
		Expect(err).ToNot(HaveOccurred())
		api := apiV4ForSDK()
		api.SetRemotePayload(payload, hash)
		return api
	}

	It("maps the stored answer as a fetched remote is mapped", func() {
		old := withStoredAnswer()
		dto := toAPIV4DTO(apiV4ForSDK())
		var state sdk.ApiV4State
		Expect(json.Unmarshal([]byte(apiV4State), &state)).To(Succeed())

		stored, ok, err := apiv4.StoredRemote(old, dto)

		Expect(err).ToNot(HaveOccurred())
		Expect(ok).To(BeTrue())
		Expect(stored).To(Equal(apiv4.RemoteDTO(dto, state)))
	})

	It("carries the resource's groups under ignore-groups, as a fetched remote does", func() {
		edited := apiV4ForSDK()
		edited.Annotations = map[string]string{core.IgnoreGroupsAnnotation: "true"}

		stored, ok, err := apiv4.StoredRemote(withStoredAnswer(), toAPIV4DTO(edited))

		Expect(err).ToNot(HaveOccurred())
		Expect(ok).To(BeTrue())
		Expect(stored.Groups).To(Equal(toAPIV4DTO(edited).Groups))
	})

	DescribeTable("has nothing to compare with",
		func(payload, hash string) {
			old := apiV4ForSDK()
			old.SetRemotePayload(payload, hash)

			_, ok, err := apiv4.StoredRemote(old, toAPIV4DTO(apiV4ForSDK()))

			Expect(err).ToNot(HaveOccurred())
			Expect(ok).To(BeFalse())
		},
		Entry("when no answer is stored", "", ""),
		Entry("when only the hash is stored", "", "v1:sha256:00"),
		Entry("when the answer was stored by another version", "H4sI", "v0:sha256:00"),
	)

	It("fails on a stored answer it cannot read", func() {
		old := apiV4ForSDK()
		old.SetRemotePayload("not a payload", "v1:sha256:00")

		_, _, err := apiv4.StoredRemote(old, toAPIV4DTO(apiV4ForSDK()))

		Expect(err).To(HaveOccurred())
	})
})

var _ = Describe("apiv4.RemoteUnchanged", func() {
	// fetched returns APIM's current state of the API, as the webhook maps it.
	fetched := func(edit func(*sdk.ApiV4State)) apiv4.DTO {
		GinkgoHelper()
		var state sdk.ApiV4State
		Expect(json.Unmarshal([]byte(apiV4State), &state)).To(Succeed())
		if edit != nil {
			edit(&state)
		}
		return apiv4.RemoteDTO(toAPIV4DTO(apiV4ForSDK()), state)
	}
	// withHashOnly returns an API whose status keeps only the hash of the answer to its last write.
	withHashOnly := func() *v1alpha1.ApiV4Definition {
		GinkgoHelper()
		var state sdk.ApiV4State
		Expect(json.Unmarshal([]byte(apiV4State), &state)).To(Succeed())
		hash, err := remote.Hash(state.Spec())
		Expect(err).ToNot(HaveOccurred())
		api := apiV4ForSDK()
		api.SetRemotePayload("", hash)
		return api
	}

	It("is true when APIM holds what it answered at the last write", func() {
		Expect(apiv4.RemoteUnchanged(withHashOnly(), fetched(nil))).To(BeTrue())
	})

	It("is false when APIM changed since the last write", func() {
		changed := fetched(func(s *sdk.ApiV4State) {
			description := "changed in the console"
			s.Description = &description
		})

		Expect(apiv4.RemoteUnchanged(withHashOnly(), changed)).To(BeFalse())
	})

	It("is false when the status keeps no hash", func() {
		Expect(apiv4.RemoteUnchanged(apiV4ForSDK(), fetched(nil))).To(BeFalse())
	})
})
