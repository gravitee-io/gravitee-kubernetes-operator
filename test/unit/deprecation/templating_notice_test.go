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

package deprecation_test

import (
	"os"
	"strings"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/deprecation"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Templating notice", func() {
	It("names the Helm value that turns templating off and links the templating guide", func() {
		Expect(deprecation.TemplatingNotice).To(ContainSubstring("manager.templating.enabled=false"))
		Expect(deprecation.TemplatingNotice).To(ContainSubstring(
			"https://documentation.gravitee.io/gravitee-kubernetes-operator-gko/guides/templating"))
	})

	It("is printed word for word in the chart's install notes", func() {
		notes, err := os.ReadFile("../../../helm/gko/templates/NOTES.txt")
		Expect(err).ToNot(HaveOccurred())

		words := func(text string) string { return strings.Join(strings.Fields(text), " ") }
		Expect(words(string(notes))).To(ContainSubstring("WARNING: " + words(deprecation.TemplatingNotice)))
	})
})
