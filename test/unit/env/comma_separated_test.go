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

var _ = DescribeTable("Splitting a comma-separated list",
	func(value string, expected []string) {
		Expect(env.CommaSeparated(value)).To(Equal(expected))
	},
	Entry("keeps spaces inside an entry", "Kubernetes API Server,kube-apiserver",
		[]string{"Kubernetes API Server", "kube-apiserver"}),
	Entry("trims each entry", " kube-apiserver , other ", []string{"kube-apiserver", "other"}),
	Entry("drops empty entries", "kube-apiserver,, ,", []string{"kube-apiserver"}),
	Entry("is empty for an unset variable", "", []string(nil)),
)
