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

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/template"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

var _ = Describe("Template field recorder", func() {
	var (
		ctx             context.Context
		prevEnableTempl bool
	)

	BeforeEach(func() {
		ctx = context.Background()
		prevEnableTempl = env.Config.EnableTemplating
		env.Config.EnableTemplating = true

		scheme := runtime.NewScheme()
		Expect(clientgoscheme.AddToScheme(scheme)).To(Succeed())

		k8s.RegisterClient(fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(
				&corev1.Secret{
					ObjectMeta: metav1.ObjectMeta{Name: "creds", Namespace: testNamespace},
					Data:       map[string][]byte{"password": []byte("s3cret"), "odd": []byte("ab[[cd")},
				},
				&corev1.ConfigMap{
					ObjectMeta: metav1.ObjectMeta{Name: "settings", Namespace: testNamespace},
					Data:       map[string]string{"host": "kafka:9092"},
				},
			).
			Build())
	})

	AfterEach(func() {
		env.Config.EnableTemplating = prevEnableTempl
	})

	newObject := func(spec map[string]interface{}) *unstructured.Unstructured {
		return &unstructured.Unstructured{Object: map[string]interface{}{
			"apiVersion": "gravitee.io/v1alpha1",
			"kind":       "ApiV4Definition",
			"metadata":   map[string]interface{}{"name": "orders", "namespace": testNamespace},
			"spec":       spec,
		}}
	}

	It("records the path of every templated field, sorted", func() {
		obj := newObject(map[string]interface{}{
			"name": "orders",
			"endpointGroups": []interface{}{
				map[string]interface{}{
					"endpoints": []interface{}{
						map[string]interface{}{"name": "plain"},
						map[string]interface{}{
							"configuration": map[string]interface{}{
								"password":         "[[ secret `creds/password` ]]",
								"bootstrapServers": "[[ configmap `settings/host` ]]",
							},
						},
					},
				},
			},
		})
		recCtx, fields := template.WithFieldRecorder(ctx)

		Expect(template.Compile(recCtx, obj, false)).To(Succeed())

		Expect(fields()).To(Equal([]string{
			"spec.endpointGroups[0].endpoints[1].configuration.bootstrapServers",
			"spec.endpointGroups[0].endpoints[1].configuration.password",
		}))
		groups, _, _ := unstructured.NestedSlice(obj.Object, "spec", "endpointGroups")
		endpoint := groups[0].(map[string]interface{})["endpoints"].([]interface{})[1].(map[string]interface{})
		Expect(endpoint["configuration"]).To(HaveKeyWithValue("password", "s3cret"))
	})

	It("records a field holding two templates once", func() {
		obj := newObject(map[string]interface{}{
			"description": "[[ secret `creds/password` ]]@[[ configmap `settings/host` ]]",
		})
		recCtx, fields := template.WithFieldRecorder(ctx)

		Expect(template.Compile(recCtx, obj, false)).To(Succeed())

		Expect(fields()).To(Equal([]string{"spec.description"}))
	})

	It("records only the templated field, and keeps a resolved value holding brackets", func() {
		obj := newObject(map[string]interface{}{
			"name":        "orders",
			"description": "[[ secret `creds/odd` ]]",
			"labels":      []interface{}{"a", "b"},
		})
		recCtx, fields := template.WithFieldRecorder(ctx)

		Expect(template.Compile(recCtx, obj, false)).To(Succeed())

		Expect(fields()).To(Equal([]string{"spec.description"}))
		Expect(obj.Object["spec"]).To(HaveKeyWithValue("description", "ab[[cd"))
	})

	It("records each field once across compiles sharing a recorder", func() {
		recCtx, fields := template.WithFieldRecorder(ctx)

		for range 2 {
			obj := newObject(map[string]interface{}{"description": "[[ secret `creds/password` ]]"})
			Expect(template.Compile(recCtx, obj, false)).To(Succeed())
		}

		Expect(fields()).To(Equal([]string{"spec.description"}))
	})

	It("records nothing when templating is disabled", func() {
		env.Config.EnableTemplating = false
		obj := newObject(map[string]interface{}{"description": "[[ secret `creds/password` ]]"})
		recCtx, fields := template.WithFieldRecorder(ctx)

		Expect(template.Compile(recCtx, obj, false)).To(Succeed())

		Expect(fields()).To(BeEmpty())
		Expect(obj.Object["spec"]).To(HaveKeyWithValue("description", "[[ secret `creds/password` ]]"))
	})

	It("compiles as before without a recorder", func() {
		obj := newObject(map[string]interface{}{"description": "[[ secret `creds/password` ]]"})

		Expect(template.Compile(ctx, obj, false)).To(Succeed())

		Expect(obj.Object["spec"]).To(HaveKeyWithValue("description", "s3cret"))
	})
})
