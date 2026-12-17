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

package gateway_test

import (
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	coreV1 "k8s.io/api/core/v1"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var _ = Describe("OwnsConfigMap", func() {
	isOrders := func(ref metaV1.OwnerReference) bool {
		return ref.Kind == "HTTPRoute" && ref.Name == "orders"
	}

	owner := func(kind, name string) metaV1.OwnerReference {
		return metaV1.OwnerReference{Kind: kind, Name: name}
	}

	operatorLabels := map[string]string{"managed-by": "gravitee.io", "gio-type": "apidefinitions.gravitee.io"}

	DescribeTable("tells the ConfigMaps the operator wrote",
		func(refs []metaV1.OwnerReference, labels map[string]string, owned bool) {
			cm := &coreV1.ConfigMap{ObjectMeta: metaV1.ObjectMeta{OwnerReferences: refs, Labels: labels}}

			Expect(k8s.OwnsConfigMap(cm, isOrders)).To(Equal(owned))
		},
		Entry("owned by the route", []metaV1.OwnerReference{owner("HTTPRoute", "orders")}, nil, true),
		Entry("owned by another route", []metaV1.OwnerReference{owner("HTTPRoute", "billing")}, operatorLabels, false),
		Entry("owned by an object of another kind", []metaV1.OwnerReference{owner("Deployment", "orders")}, nil, false),
		Entry("owned by the route and another object",
			[]metaV1.OwnerReference{owner("HTTPRoute", "orders"), owner("Deployment", "orders")}, nil, false),
		Entry("no owner, the operator's labels", nil, operatorLabels, false),
		Entry("no owner, no labels", nil, nil, false),
	)
})
