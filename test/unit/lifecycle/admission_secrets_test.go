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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/group"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/template"
)

const secretWithDriftMessage = "secret templates are not allowed when drift detection is enabled"

// withSecretTemplates turns templating on and adds the Secret client/token to a fresh cluster.
func withSecretTemplates(ns string) {
	GinkgoHelper()
	templating := env.Config.EnableTemplating
	env.Config.EnableTemplating = true
	DeferCleanup(func() { env.Config.EnableTemplating = templating })
	newCluster(&corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "client", Namespace: ns},
		Data:       map[string][]byte{"token": []byte("s3cr3t")},
	})
}

func withGlobalDrift(enabled bool) {
	previous := env.Config.DriftDetection.Enabled
	env.Config.DriftDetection.Enabled = enabled
	DeferCleanup(func() { env.Config.DriftDetection.Enabled = previous })
}

func groupWithSecret(drift string) *v1alpha1.Group {
	g := newGroup("g1", "ns")
	g.Spec.Context = &refs.NamespacedName{Name: "dev-ctx", Namespace: "ns"}
	g.Spec.Type = &group.Type{Name: "[[ secret `client/token` ]]"}
	if drift != "" {
		g.Annotations = map[string]string{core.DriftDetectionAnnotation: drift}
	}
	return g
}

func storingAdmission() groupAdmission {
	a := minimalAdmission(&testClient{})
	a.StoredRemote = func(*v1alpha1.Group, testDTO) (testDTO, bool, error) { return testDTO{}, false, nil }
	return a
}

var _ = Describe("AdmissionLifecycle with a stored answer refuses secret templates while drift detection is on", func() {
	ctx := context.Background()

	BeforeEach(func() {
		withSecretTemplates("ns")
		withGlobalDrift(false)
	})

	It("refuses a create with drift detection on by annotation", func() {
		errs := storingAdmission().ValidateCreate(ctx, groupWithSecret(env.TrueString))

		Expect(errs.Severe).To(ConsistOf(HaveField("Message", ContainSubstring(secretWithDriftMessage))))
	})

	It("refuses a create with drift detection on in the global configuration", func() {
		withGlobalDrift(true)

		errs := storingAdmission().ValidateCreate(ctx, groupWithSecret(""))

		Expect(errs.Severe).To(ConsistOf(HaveField("Message", ContainSubstring(secretWithDriftMessage))))
	})

	It("refuses an update with drift detection on", func() {
		old := synced(newGroup("g1", "ns"))
		old.Annotations = map[string]string{core.DriftDetectionAnnotation: env.TrueString}
		edited := synced(groupWithSecret(env.TrueString))

		errs := storingAdmission().ValidateUpdate(ctx, old, edited)

		Expect(errs.Severe).To(ContainElement(HaveField("Message", ContainSubstring(secretWithDriftMessage))))
	})

	It("refuses a secret template in a referenced object", func() {
		a := storingAdmission()
		a.ResolveRefs = func(ctx context.Context, _ *v1alpha1.Group, _ string) error {
			return template.Compile(ctx, groupWithSecret(""), false)
		}
		g := newGroup("g1", "ns")
		g.Annotations = map[string]string{core.DriftDetectionAnnotation: env.TrueString}

		errs := a.ValidateCreate(ctx, g)

		Expect(errs.Severe).To(ConsistOf(HaveField("Message", ContainSubstring(secretWithDriftMessage))))
	})

	It("refuses a secret template on a resource that reaches APIM through another resource's context", func() {
		g := groupWithSecret(env.TrueString)
		g.Spec.Context = nil

		errs := storingAdmission().ValidateCreate(ctx, g)

		Expect(errs.Severe).To(ConsistOf(HaveField("Message", ContainSubstring(secretWithDriftMessage))))
	})

	It("admits a secret template on a resource that reaches no APIM: nothing is stored", func() {
		a := storingAdmission()
		a.ClientFactory = func(context.Context, *v1alpha1.Group) (*testClient, error) { return nil, nil }
		g := groupWithSecret(env.TrueString)
		g.Spec.Context = nil

		errs := a.ValidateCreate(ctx, g)

		Expect(errs.IsSevere()).To(BeFalse())
	})

	It("admits a secret template with drift detection off", func() {
		errs := storingAdmission().ValidateCreate(ctx, groupWithSecret(env.FalseString))

		Expect(errs.IsSevere()).To(BeFalse())
	})

	It("admits a configmap template with drift detection on", func() {
		newCluster(&corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{Name: "settings", Namespace: "ns"},
			Data:       map[string]string{"name": "developers"},
		})
		g := newGroup("g1", "ns")
		g.Spec.Type = &group.Type{Name: "[[ configmap `settings/name` ]]"}
		g.Annotations = map[string]string{core.DriftDetectionAnnotation: env.TrueString}

		errs := storingAdmission().ValidateCreate(ctx, g)

		Expect(errs.IsSevere()).To(BeFalse())
	})

	It("leaves a resource without a stored answer alone", func() {
		errs := minimalAdmission(&testClient{}).ValidateCreate(ctx, groupWithSecret(env.TrueString))

		Expect(errs.IsSevere()).To(BeFalse())
	})
})
