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

package apidefinition_test

import (
	"context"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/base"
	v4 "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/v4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/apidefinition"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
)

var _ = Describe("API gateway ConfigMap ownership", func() {
	const (
		ns      = "default"
		apiName = "orders"
	)

	var (
		ctx context.Context
		cli client.Client
	)

	newAPI := func(uid types.UID, state base.ApiState) *v1alpha1.ApiV4Definition {
		api := &v1alpha1.ApiV4Definition{
			TypeMeta:   metav1.TypeMeta{APIVersion: v1alpha1.GroupVersion.String(), Kind: "ApiV4Definition"},
			ObjectMeta: metav1.ObjectMeta{Name: apiName, Namespace: ns, UID: uid},
		}
		api.Spec.V4BaseApi = &v4.V4BaseApi{ApiBase: &base.ApiBase{Name: apiName, State: state}}
		return api
	}

	configMap := func() *corev1.ConfigMap {
		cm := &corev1.ConfigMap{}
		Expect(cli.Get(ctx, types.NamespacedName{Name: apiName, Namespace: ns}, cm)).To(Succeed())
		return cm
	}

	foreign := func() *corev1.ConfigMap {
		return &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{Name: apiName, Namespace: ns},
			Data:       map[string]string{"app.properties": "kept"},
		}
	}

	register := func(objects ...client.Object) {
		scheme := runtime.NewScheme()
		Expect(clientgoscheme.AddToScheme(scheme)).To(Succeed())
		Expect(v1alpha1.AddToScheme(scheme)).To(Succeed())
		cli = fake.NewClientBuilder().WithScheme(scheme).WithObjects(objects...).Build()
		k8s.RegisterClient(cli)
	}

	BeforeEach(func() {
		ctx = context.Background()
	})

	It("writes, rewrites and deletes the ConfigMap of the API", func() {
		register()

		Expect(apidefinition.UpdateConfigMap(ctx, newAPI("uid-1", base.StateStarted))).To(Succeed())
		Expect(configMap().Data).To(HaveKey("definition"))

		Expect(apidefinition.UpdateConfigMap(ctx, newAPI("uid-1", base.StateStarted))).To(Succeed())

		Expect(apidefinition.UpdateConfigMap(ctx, newAPI("uid-1", base.StateStopped))).To(Succeed())
		err := cli.Get(ctx, types.NamespacedName{Name: apiName, Namespace: ns}, &corev1.ConfigMap{})
		Expect(errors.IsNotFound(err)).To(BeTrue())
	})

	It("rewrites the ConfigMap left by an API of the same name created again", func() {
		register()

		Expect(apidefinition.UpdateConfigMap(ctx, newAPI("uid-1", base.StateStarted))).To(Succeed())
		Expect(apidefinition.UpdateConfigMap(ctx, newAPI("uid-2", base.StateStarted))).To(Succeed())
		Expect(configMap().OwnerReferences).To(ConsistOf(HaveField("UID", types.UID("uid-2"))))
	})

	It("keeps a ConfigMap with the operator's labels and no owner", func() {
		cm := foreign()
		cm.Labels = map[string]string{"managed-by": "gravitee.io", "gio-type": "apiv4definitions.gravitee.io"}
		register(cm)

		Expect(apidefinition.UpdateConfigMap(ctx, newAPI("uid-1", base.StateStarted))).
			To(MatchError("ConfigMap [default/orders] already exists and is not managed by the operator"))
		Expect(configMap().Data).To(Equal(map[string]string{"app.properties": "kept"}))

		Expect(apidefinition.UpdateConfigMap(ctx, newAPI("uid-1", base.StateStopped))).To(Succeed())
		Expect(apidefinition.DeleteConfigMap(ctx, newAPI("uid-1", base.StateStarted))).To(Succeed())
		Expect(configMap().Data).To(Equal(map[string]string{"app.properties": "kept"}))
	})

	It("refuses to overwrite a ConfigMap it did not write", func() {
		register(foreign())

		err := apidefinition.UpdateConfigMap(ctx, newAPI("uid-1", base.StateStarted))

		Expect(err).To(MatchError("ConfigMap [default/orders] already exists and is not managed by the operator"))
		Expect(configMap().Data).To(Equal(map[string]string{"app.properties": "kept"}))
	})

	It("refuses to overwrite a ConfigMap that replaced its own after the ownership check", func() {
		register()
		Expect(apidefinition.UpdateConfigMap(ctx, newAPI("uid-1", base.StateStarted))).To(Succeed())

		stored := cli
		replaced := false
		k8s.RegisterClient(interceptor.NewClient(stored.(client.WithWatch), interceptor.Funcs{
			Get: func(
				ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption,
			) error {
				err := c.Get(ctx, key, obj, opts...)
				if _, ok := obj.(*corev1.ConfigMap); !ok || replaced {
					return err
				}
				replaced = true
				Expect(stored.Delete(ctx, configMap())).To(Succeed())
				other := foreign()
				Expect(stored.Create(ctx, other)).To(Succeed())
				Expect(stored.Update(ctx, other)).To(Succeed())
				return err
			},
		}))

		err := apidefinition.UpdateConfigMap(ctx, newAPI("uid-1", base.StateStarted))

		Expect(replaced).To(BeTrue())
		Expect(err).To(MatchError("ConfigMap [default/orders] already exists and is not managed by the operator"))
		Expect(configMap().Data).To(Equal(map[string]string{"app.properties": "kept"}))
	})

	It("refuses to overwrite the ConfigMap of another API kind", func() {
		cm := foreign()
		cm.Labels = map[string]string{"managed-by": "gravitee.io", "gio-type": "apidefinitions.gravitee.io"}
		cm.OwnerReferences = []metav1.OwnerReference{
			{APIVersion: v1alpha1.GroupVersion.String(), Kind: "ApiDefinition", Name: apiName, UID: "uid-v2"},
		}
		register(cm)

		Expect(apidefinition.UpdateConfigMap(ctx, newAPI("uid-1", base.StateStarted))).ToNot(Succeed())
	})

	It("keeps a ConfigMap it did not write when the API stops", func() {
		register(foreign())

		Expect(apidefinition.UpdateConfigMap(ctx, newAPI("uid-1", base.StateStopped))).To(Succeed())
		Expect(configMap().Data).To(Equal(map[string]string{"app.properties": "kept"}))
	})

	It("keeps a ConfigMap it did not write when asked to delete it", func() {
		register(foreign())

		Expect(apidefinition.DeleteConfigMap(ctx, newAPI("uid-1", base.StateStarted))).To(Succeed())
		Expect(configMap().Data).To(Equal(map[string]string{"app.properties": "kept"}))
	})
})
