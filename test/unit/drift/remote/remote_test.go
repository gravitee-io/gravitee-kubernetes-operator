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

package remote

import (
	"net/http"

	"os"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
)

// testdata/apiv4-put-answer.json is the answer of PUT /apis on APIM with GKO-3504's change, recorded from the
// cluster: listener path sent as `qa-x`, CORS allowHeaders sent as `Content-Type`, two plans.
const putAnswer = "testdata/apiv4-put-answer.json"

var _ = Describe("Remote payload", func() {
	It("decodes the answer it encoded, with APIM's rewrites", func() {
		stored := storedSpec()

		listener := stored.Listeners[0].Http
		Expect(listener.Paths[0].Path).To(Equal("/qa-x/"))
		Expect(listener.Cors.AllowHeaders).To(ConsistOf("content-type"))
	})

	It("encodes the recorded answer under the size limit", func() {
		payload, err := remote.Encode(recordedAnswer())

		Expect(err).ToNot(HaveOccurred())
		Expect(len(payload)).To(BeNumerically("<", remote.MaxEncodedSize))
	})

	It("prefixes the payload with its version: a payload of another version is not read", func() {
		payload, err := remote.Encode(recordedAnswer())
		Expect(err).ToNot(HaveOccurred())

		Expect(payload).To(HavePrefix("v1:"))
		Expect(remote.IsCurrentVersion(payload)).To(BeTrue())
		Expect(remote.IsCurrentVersion("v0:" + payload[len("v1:"):])).To(BeFalse())
		Expect(remote.IsCurrentVersion("")).To(BeFalse())
		var stored sdk.ApiV4State
		Expect(remote.Decode("v0:"+payload[len("v1:"):], &stored)).ToNot(Succeed())
	})

	It("fails on a payload it did not encode", func() {
		var stored sdk.ApiV4State
		Expect(remote.Decode("not a payload", &stored)).ToNot(Succeed())
	})
})

func recordedAnswer() []byte {
	GinkgoHelper()
	raw, err := os.ReadFile(putAnswer)
	Expect(err).ToNot(HaveOccurred())
	return raw
}

// storedSpec is the spec as the stored side reads it, after a round trip through the status.
func storedSpec() sdk.ApiV4 {
	GinkgoHelper()
	payload, err := remote.Encode(recordedAnswer())
	Expect(err).ToNot(HaveOccurred())
	var state sdk.ApiV4State
	Expect(remote.Decode(payload, &state)).To(Succeed())
	return state.Spec()
}

var _ = Describe("Stored state", func() {
	It("keeps an answer APIM marks as the stored state", func() {
		header := http.Header{remote.StoredStateHeader: []string{"true"}}

		Expect(remote.StoredState(header, []byte(`{"name":"a"}`))).To(MatchJSON(`{"name":"a"}`))
	})

	It("keeps no answer APIM does not mark: an older APIM answers the request back", func() {
		Expect(remote.StoredState(http.Header{}, []byte(`{"name":"a"}`))).To(BeNil())
		Expect(remote.StoredState(nil, []byte(`{"name":"a"}`))).To(BeNil())
	})
})
