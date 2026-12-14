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
	"encoding/json"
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

	It("hashes the stored spec as the same spec read from APIM", func() {
		Expect(hashOf(storedSpec())).To(MatchRegexp(`^v1:sha256:[0-9a-f]{64}$`))
		Expect(hashOf(storedSpec())).To(Equal(hashOf(recordedSpec())))
	})

	It("hashes another spec differently", func() {
		changed := recordedSpec()
		changed.Description = new("Changed in the console")

		Expect(hashOf(changed)).ToNot(Equal(hashOf(recordedSpec())))
	})

	It("tells a hash of another version", func() {
		Expect(remote.IsCurrentVersion(hashOf(recordedSpec()))).To(BeTrue())
		Expect(remote.IsCurrentVersion("v0:sha256:00")).To(BeFalse())
	})

	It("tells a spec APIM did not change since the hash of the last write", func() {
		changed := recordedSpec()
		changed.Description = new("Changed in the console")

		Expect(remote.Unchanged(hashOf(storedSpec()), recordedSpec())).To(BeTrue())
		Expect(remote.Unchanged(hashOf(storedSpec()), changed)).To(BeFalse())
		Expect(remote.Unchanged("", recordedSpec())).To(BeFalse())
		Expect(remote.Unchanged("v0:sha256:00", recordedSpec())).To(BeFalse())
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

// recordedSpec is the spec as the remote side reads it.
func recordedSpec() sdk.ApiV4 {
	GinkgoHelper()
	var state sdk.ApiV4State
	Expect(json.Unmarshal(recordedAnswer(), &state)).To(Succeed())
	return state.Spec()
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

func hashOf(spec sdk.ApiV4) string {
	GinkgoHelper()
	hash, err := remote.Hash(spec)
	Expect(err).ToNot(HaveOccurred())
	return hash
}
