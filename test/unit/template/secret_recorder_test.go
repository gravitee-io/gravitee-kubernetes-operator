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


package template_test

import (
	"context"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/dictionary"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/template"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

var _ = Describe("Secret recorder", func() {
	var prevEnableTempl bool

	BeforeEach(func() {
		prevEnableTempl = env.Config.EnableTemplating
		env.Config.EnableTemplating = true
		scheme := runtime.NewScheme()
		Expect(clientgoscheme.AddToScheme(scheme)).To(Succeed())
		Expect(v1alpha1.AddToScheme(scheme)).To(Succeed())
		k8s.RegisterClient(fake.NewClientBuilder().WithScheme(scheme).WithObjects(&corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "creds", Namespace: testNamespace},
			Data:       map[string][]byte{"token": []byte("s3cret")},
		}).Build())
	})

	AfterEach(func() {
		env.Config.EnableTemplating = prevEnableTempl
	})

	withSecret := func() *v1alpha1.Dictionary {
		return &v1alpha1.Dictionary{
			TypeMeta:   metav1.TypeMeta{APIVersion: v1alpha1.GroupVersion.String(), Kind: "Dictionary"},
			ObjectMeta: metav1.ObjectMeta{Name: "dict", Namespace: testNamespace},
			Spec: v1alpha1.DictionarySpec{Type: dictionary.Type{
				Name:           "dict",
				DictionaryType: dictionary.ManualType,
				Manual:         &dictionary.ManualSpec{Properties: map[string]string{"token": "[[ secret `creds/token` ]]"}},
			}},
		}
	}

	It("records the value a secret template resolves to", func() {
		ctx, secrets := template.WithSecretRecorder(context.Background())

		Expect(template.Compile(ctx, withSecret(), false)).To(Succeed())

		Expect(secrets()).To(ConsistOf("s3cret"))
	})

	It("records nothing compiled under WithoutSecretRecorder, such as a context's credentials", func() {
		ctx, secrets := template.WithSecretRecorder(context.Background())
		dict := withSecret()

		Expect(template.Compile(template.WithoutSecretRecorder(ctx), dict, false)).To(Succeed())

		Expect(dict.Spec.Manual.Properties["token"]).To(Equal("s3cret"))
		Expect(secrets()).To(BeEmpty())
	})
})
