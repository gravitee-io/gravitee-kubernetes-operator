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

package lifecycle_test

import (
	"context"
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
)

var _ = Describe("AdmissionLifecycle drift with a stored answer", func() {
	ctx := context.Background()

	BeforeEach(func() {
		withGlobalDrift(true)
	})

	// comparing returns a webhook whose remote is inAPIM and whose stored answer, from the last write, is stored.
	comparing := func(stored, inAPIM testDTO) groupAdmission {
		a := minimalAdmission(&testClient{})
		a.GetRemote = func(context.Context, *testClient, testDTO) (testDTO, error) { return inAPIM, nil }
		a.StoredRemote = func(*v1alpha1.Group, testDTO) (testDTO, bool, error) { return stored, true, nil }
		return a
	}

	It("admits an update when APIM only holds what it rewrote at the last write", func() {
		a := comparing(testDTO{Key: "g1", Name: "G1"}, testDTO{Key: "g1", Name: "G1"})
		g := synced(newGroup("g1", "ns"))

		errs := a.ValidateUpdate(ctx, g, g.DeepCopy())

		Expect(errs.IsSevere()).To(BeFalse())
	})

	It("refuses an update when APIM changed since the last write", func() {
		a := comparing(testDTO{Key: "g1", Name: "G1"}, testDTO{Key: "g1", Name: "changed in the console"})
		g := synced(newGroup("g1", "ns"))

		errs := a.ValidateUpdate(ctx, g, g.DeepCopy())

		Expect(errs.Severe).To(ConsistOf(HaveField("Message", And(
			ContainSubstring("drift detected"),
			ContainSubstring("changed in the console")))))
	})

	It("admits an update whose resource already holds the change made in APIM", func() {
		a := comparing(testDTO{Key: "g1", Name: "G1"}, testDTO{Key: "g1", Name: "g1"})
		g := synced(newGroup("g1", "ns"))

		errs := a.ValidateUpdate(ctx, g, g.DeepCopy())

		Expect(errs.IsSevere()).To(BeFalse())
	})

	It("admits an update without comparing fields when APIM still holds its answer to the last write", func() {
		a := comparing(testDTO{Key: "g1", Name: "G1"}, testDTO{Key: "g1", Name: "G1"})
		a.RemoteUnchanged = func(*v1alpha1.Group, testDTO) bool { return true }
		compared := false
		a.StoredRemote = func(*v1alpha1.Group, testDTO) (testDTO, bool, error) {
			compared = true
			return testDTO{Key: "g1", Name: "G1"}, true, nil
		}
		g := synced(newGroup("g1", "ns"))

		errs := a.ValidateUpdate(ctx, g, g.DeepCopy())

		Expect(errs.IsSevere()).To(BeFalse())
		Expect(compared).To(BeFalse())
	})

	It("compares fields when APIM changed since the last write", func() {
		a := comparing(testDTO{Key: "g1", Name: "G1"}, testDTO{Key: "g1", Name: "changed in the console"})
		a.RemoteUnchanged = func(*v1alpha1.Group, testDTO) bool { return false }
		g := synced(newGroup("g1", "ns"))

		errs := a.ValidateUpdate(ctx, g, g.DeepCopy())

		Expect(errs.Severe).To(ConsistOf(HaveField("Message", ContainSubstring("changed in the console"))))
	})

	It("compares with the stored answer even when the previous version no longer resolves: it is not needed", func() {
		a := comparing(testDTO{Key: "g1", Name: "G1"}, testDTO{Key: "g1", Name: "changed in the console"})
		a.ResolveRefs = func(_ context.Context, g *v1alpha1.Group, _ string) error {
			if g.GetAnnotations()["test/previous"] == "true" {
				return apierrors.NewNotFound(schema.GroupResource{Resource: "configmaps"}, "removed-since")
			}
			return nil
		}
		old := synced(newGroup("g1", "ns"))
		updated := old.DeepCopy()
		old.SetAnnotations(map[string]string{"test/previous": "true"})

		errs := a.ValidateUpdate(ctx, old, updated)

		Expect(errs.Severe).To(ConsistOf(HaveField("Message", ContainSubstring("changed in the console"))))
	})

	It("admits an update with a warning when no answer is stored: the next sync stores one", func() {
		a := comparing(testDTO{}, testDTO{Key: "g1", Name: "changed in the console"})
		a.StoredRemote = func(*v1alpha1.Group, testDTO) (testDTO, bool, error) { return testDTO{}, false, nil }
		g := synced(newGroup("g1", "ns"))

		errs := a.ValidateUpdate(ctx, g, g.DeepCopy())

		Expect(errs.IsSevere()).To(BeFalse())
		Expect(errs.Warning).To(ContainElement(HaveField("Message", ContainSubstring("no answer from APIM is stored"))))
	})

	It("admits an update with a warning when the stored answer cannot be read", func() {
		a := comparing(testDTO{}, testDTO{Key: "g1", Name: "changed in the console"})
		a.StoredRemote = func(*v1alpha1.Group, testDTO) (testDTO, bool, error) {
			return testDTO{}, false, errors.New("unable to decode the stored payload")
		}
		g := synced(newGroup("g1", "ns"))

		errs := a.ValidateUpdate(ctx, g, g.DeepCopy())

		Expect(errs.IsSevere()).To(BeFalse())
		Expect(errs.Warning).To(ContainElement(HaveField("Message", ContainSubstring("unable to decode the stored payload"))))
	})

	It("skips the comparison, with a warning, while the previous version is not synced yet: its answer may predate GKO's own write", func() {
		a := comparing(testDTO{Key: "g1", Name: "G1"}, testDTO{Key: "g1", Name: "written by GKO, answer not stored yet"})
		g := synced(newGroup("g1", "ns"))
		g.Generation = 2
		g.SetConditions([]metav1.Condition{{Type: k8s.ConditionAccepted, Status: metav1.ConditionTrue, ObservedGeneration: 1, Reason: "Accepted"}})

		errs := a.ValidateUpdate(ctx, g, g.DeepCopy())

		Expect(errs.IsSevere()).To(BeFalse())
		Expect(errs.Warning).To(ContainElement(HaveField("Message", ContainSubstring("not synced yet"))))
	})

	It("compares as usual once the previous version is synced", func() {
		a := comparing(testDTO{Key: "g1", Name: "G1"}, testDTO{Key: "g1", Name: "changed in the console"})
		g := synced(newGroup("g1", "ns"))
		g.Generation = 2
		g.SetConditions([]metav1.Condition{{Type: k8s.ConditionAccepted, Status: metav1.ConditionTrue, ObservedGeneration: 2, Reason: "Accepted"}})

		errs := a.ValidateUpdate(ctx, g, g.DeepCopy())

		Expect(errs.IsSevere()).To(BeTrue())
	})

	It("reads the stored answer from the previous version of the resource", func() {
		var read *v1alpha1.Group
		a := comparing(testDTO{Key: "g1", Name: "g1"}, testDTO{Key: "g1", Name: "g1"})
		a.StoredRemote = func(old *v1alpha1.Group, _ testDTO) (testDTO, bool, error) {
			read = old
			return testDTO{Key: "g1", Name: "g1"}, true, nil
		}
		old := synced(newGroup("g1", "ns"))

		a.ValidateUpdate(ctx, old, old.DeepCopy())

		Expect(read).To(BeIdenticalTo(old))
	})
})
