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

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/base"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/utils"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/resource"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

const namespace = "default"

var _ = Describe("CompileAndValidateTemplate", func() {
	ctx := context.Background()

	BeforeEach(func() {
		templating := env.Config.EnableTemplating
		env.Config.EnableTemplating = true
		DeferCleanup(func() { env.Config.EnableTemplating = templating })

		scheme := runtime.NewScheme()
		Expect(clientgoscheme.AddToScheme(scheme)).To(Succeed())
		k8s.RegisterClient(fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(&corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{Name: "kafka-auth", Namespace: namespace},
				Data:       map[string][]byte{"password": []byte("s3cret"), "user": []byte("orders")},
			}).
			Build())
	})

	newAPI := func(configuration map[string]interface{}) *unstructured.Unstructured {
		return &unstructured.Unstructured{Object: map[string]interface{}{
			"apiVersion": "gravitee.io/v1alpha1",
			"kind":       "ApiV4Definition",
			"metadata":   map[string]interface{}{"name": "orders", "namespace": namespace},
			"spec": map[string]interface{}{
				"name": "orders",
				"endpointGroups": []interface{}{map[string]interface{}{
					"endpoints": []interface{}{map[string]interface{}{"configuration": configuration}},
				}},
			},
		}}
	}

	It("admits a templated resource with a warning naming each templated field", func() {
		api := newAPI(map[string]interface{}{
			"password": "[[ secret `kafka-auth/password` ]]",
			"username": "[[ secret `kafka-auth/user` ]]",
			"topic":    "orders",
		})

		errs := admission.CompileAndValidateTemplate(ctx, api)

		Expect(errs.IsSevere()).To(BeFalse())
		warnings, err := errs.Map()
		Expect(err).ToNot(HaveOccurred())
		Expect(warnings).To(HaveExactElements(
			"spec.endpointGroups[0].endpoints[0].configuration.password: "+
				"templating is deprecated. Use a secret provider.",
			"spec.endpointGroups[0].endpoints[0].configuration.username: "+
				"templating is deprecated. Use a secret provider.",
		))
	})

	It("warns once when a webhook compiles the object again after a first pass", func() {
		api := newAPI(map[string]interface{}{"password": "[[ secret `kafka-auth/password` ]]"})

		first := admission.CompileAndValidateTemplate(ctx, api)
		second := admission.CompileAndValidateTemplate(ctx, api)

		Expect(first.Warning).To(HaveLen(1))
		Expect(second.IsSevere()).To(BeFalse())
		Expect(second.Warning).To(BeEmpty())
	})

	It("warns on a templated ApiResource and still runs its model checks", func() {
		configuration := utils.NewGenericStringMap()
		configuration.Object["password"] = "[[ secret `kafka-auth/password` ]]"
		res := &v1alpha1.ApiResource{
			ObjectMeta: metav1.ObjectMeta{Name: "redis", Namespace: namespace},
			Spec: v1alpha1.ApiResourceSpec{Resource: &base.Resource{
				Type:          new("cache-redis"),
				Configuration: configuration,
			}},
		}

		warnings, err := resource.AdmissionCtrl{}.ValidateCreate(ctx, res)

		Expect(warnings).To(HaveExactElements(
			"spec.configuration.password: templating is deprecated. Use a secret provider."))
		Expect(err).To(MatchError("missing required value in property [name]"))
	})

	It("admits a resource without templates with no warning", func() {
		errs := admission.CompileAndValidateTemplate(ctx, newAPI(map[string]interface{}{"topic": "orders"}))

		Expect(errs.IsSevere()).To(BeFalse())
		Expect(errs.Warning).To(BeEmpty())
	})

	It("refuses a template that does not resolve, with no warning", func() {
		errs := admission.CompileAndValidateTemplate(ctx, newAPI(map[string]interface{}{
			"password": "[[ secret `missing/password` ]]",
		}))

		Expect(errs.Severe).To(ConsistOf(HaveField("Message", "secret [default/missing] not found")))
		Expect(errs.Warning).To(BeEmpty())
	})

	It("sends no warning when templating is disabled", func() {
		env.Config.EnableTemplating = false

		errs := admission.CompileAndValidateTemplate(ctx, newAPI(map[string]interface{}{
			"password": "[[ secret `kafka-auth/password` ]]",
		}))

		Expect(errs.IsSevere()).To(BeFalse())
		Expect(errs.Warning).To(BeEmpty())
	})
})
