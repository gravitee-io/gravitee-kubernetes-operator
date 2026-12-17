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

package env_test

import (
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = DescribeTable("Reading the cross-namespace refs setting",
	func(value string, denied bool) {
		Expect(env.DenyCrossNamespaceRefs(value)).To(Equal(denied))
	},
	Entry("allows when unset", "", false),
	Entry("allows on allow", "allow", false),
	Entry("allows on allow in any case, with spaces", " Allow ", false),
	Entry("denies on deny", "deny", true),
	Entry("denies on deny in any case", "Deny", true),
	Entry("denies on an unknown value", "denied", true),
)
