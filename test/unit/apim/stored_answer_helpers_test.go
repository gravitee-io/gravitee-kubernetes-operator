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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
)

// fromJSON decodes a resource or an answer written as JSON.
func fromJSON[T any](body string) T {
	GinkgoHelper()
	var value T
	Expect(json.Unmarshal([]byte(body), &value)).To(Succeed())
	return value
}

// encodedAnswer is the status form of an answer APIM gave at the last write.
func encodedAnswer(answer string) string {
	GinkgoHelper()
	payload, err := remote.Encode([]byte(answer))
	Expect(err).ToNot(HaveOccurred())
	return payload
}

// compareSinceLastWrite compares as the admission does once DriftSpecs has run.
func compareSinceLastWrite(stored, newer, inAPIM any, keys ...plain.ListKey) plain.Report {
	GinkgoHelper()
	report, err := plain.Compare(stored, newer, inAPIM, keys...)
	Expect(err).ToNot(HaveOccurred())
	return report
}

// noAnswerStored lists the status payloads that leave drift detection nothing to compare with.
var noAnswerStored = []TableEntry{
	Entry("when no answer is stored", ""),
	Entry("when the answer was stored by another version", "v0:H4sI"),
	Entry("when the answer was stored before the version prefix", "H4sI"),
}
