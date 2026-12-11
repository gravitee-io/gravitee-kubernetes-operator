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

package framework

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift"
)

type plainSubject struct {
	Labels []string `json:"labels" drift:"empty-is-nil"`
	ID     string   `json:"id" drift:"ignore"`
}

var _ = Describe("Plain detection", func() {
	It("reports what an equivalence would hide", func() {
		crd := plainSubject{Labels: []string{}}
		remote := plainSubject{}

		withEquivalences := drift.DetectWithNamespace(crd, remote, "ns")
		plain := drift.DetectPlainWithNamespace(crd, remote, "ns")

		Expect(withEquivalences.DriftDetected()).To(BeFalse())
		Expect(plain.DriftDetected()).To(BeTrue())
	})

	It("still skips what is tagged ignore", func() {
		result := drift.DetectPlainWithNamespace(plainSubject{ID: "a"}, plainSubject{ID: "b"}, "ns")

		Expect(result.DriftDetected()).To(BeFalse())
	})
})
