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

package k8s_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/group"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
)

var _ = Describe("MetadataOnlyUpdate", func() {
	stored := func() *v1alpha1.Group {
		return &v1alpha1.Group{
			ObjectMeta: metav1.ObjectMeta{
				Name:        "g1",
				Namespace:   "default",
				Labels:      map[string]string{"team": "a"},
				Annotations: map[string]string{"note": "kept", core.LastSpecHashAnnotation: "old-hash"},
			},
			Spec: v1alpha1.GroupSpec{Type: &group.Type{Name: "g1"}},
		}
	}

	DescribeTable("reports",
		func(change func(*v1alpha1.Group), expected bool) {
			oldObj := stored()
			newObj := oldObj.DeepCopy()
			change(newObj)

			Expect(k8s.MetadataOnlyUpdate(oldObj, newObj, &oldObj.Spec, &newObj.Spec)).To(Equal(expected))
		},
		Entry("a finalizer added", func(g *v1alpha1.Group) {
			g.Finalizers = []string{"finalizers.gravitee.io/groups"}
		}, true),
		Entry("an owner reference added", func(g *v1alpha1.Group) {
			g.OwnerReferences = []metav1.OwnerReference{{APIVersion: "v1", Kind: "ConfigMap", Name: "owner", UID: "uid"}}
		}, true),
		Entry("the spec hash changed", func(g *v1alpha1.Group) {
			g.Annotations[core.LastSpecHashAnnotation] = "new-hash"
		}, true),
		Entry("nothing changed", func(*v1alpha1.Group) {}, false),
		Entry("a label changed", func(g *v1alpha1.Group) {
			g.Finalizers = []string{"finalizers.gravitee.io/groups"}
			g.Labels["team"] = "b"
		}, false),
		Entry("another annotation changed", func(g *v1alpha1.Group) {
			g.Finalizers = []string{"finalizers.gravitee.io/groups"}
			g.Annotations["note"] = "changed"
		}, false),
		Entry("the spec changed", func(g *v1alpha1.Group) {
			g.Finalizers = []string{"finalizers.gravitee.io/groups"}
			g.Spec.Name = "renamed"
		}, false),
	)

	It("reads nil and empty annotations as equal", func() {
		oldObj := &v1alpha1.Group{ObjectMeta: metav1.ObjectMeta{Name: "g1"}}
		newObj := oldObj.DeepCopy()
		newObj.Annotations = map[string]string{}
		newObj.Finalizers = []string{"finalizers.gravitee.io/groups"}

		Expect(k8s.MetadataOnlyUpdate(oldObj, newObj, &oldObj.Spec, &newObj.Spec)).To(BeTrue())
	})
})
