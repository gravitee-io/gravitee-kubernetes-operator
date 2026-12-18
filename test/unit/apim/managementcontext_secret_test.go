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

package apim_test

import (
	"context"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/management"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/managementcontext"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/search"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
)

var _ = Describe("ManagementContext Secret finalizer", func() {
	ctx := context.Background()
	var cli client.Client

	newContext := func(namespace, name string, ref *refs.NamespacedName) *v1alpha1.ManagementContext {
		obj := &v1alpha1.ManagementContext{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name}}
		obj.Spec.Context = &management.Context{BaseUrl: "http://localhost", Auth: &management.Auth{SecretRef: ref}}
		return obj
	}

	newSecret := func(namespace, name string) *corev1.Secret {
		return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{
			Namespace: namespace, Name: name, Finalizers: []string{core.ManagementContextSecretFinalizer},
		}}
	}

	start := func(objects ...client.Object) {
		scheme := runtime.NewScheme()
		Expect(clientgoscheme.AddToScheme(scheme)).To(Succeed())
		Expect(v1alpha1.AddToScheme(scheme)).To(Succeed())
		cli = fake.NewClientBuilder().WithScheme(scheme).WithObjects(objects...).
			WithStatusSubresource(&v1alpha1.ManagementContext{}).
			WithIndex(&v1alpha1.ManagementContext{}, search.SecretRefField.String(), func(obj client.Object) []string {
				ref := obj.(*v1alpha1.ManagementContext).Spec.Auth.SecretRef //nolint:errcheck // indexed type
				namespace := ref.Namespace
				if namespace == "" {
					namespace = obj.GetNamespace()
				}
				return []string{namespace + "/" + ref.Name}
			}).
			WithInterceptorFuncs(interceptor.Funcs{
				// no other resource uses the contexts, so the delete has nothing to wait for
				List: func(ctx context.Context, c client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
					if _, ok := list.(*v1alpha1.ManagementContextList); !ok {
						return nil
					}
					return c.List(ctx, list, opts...)
				},
			}).Build()
		k8s.RegisterClient(cli)
	}

	reconcile := func(obj client.Object) {
		reconciler := &managementcontext.Reconciler{Client: cli, Scheme: cli.Scheme(), Recorder: record.NewFakeRecorder(10)}
		_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(obj)})
		Expect(err).NotTo(HaveOccurred())
	}

	finalizers := func(namespace, name string) []string {
		secret := &corev1.Secret{}
		Expect(cli.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, secret)).To(Succeed())
		return secret.Finalizers
	}

	It("stays when a context stops using the Secret and another one still does", func() {
		moved := newContext("team-a", "moved", &refs.NamespacedName{Name: "own"})
		moved.Annotations = map[string]string{core.ManagementContextLastSecretRefAnnotation: "platform/creds"}
		start(moved, newContext("platform", "prod", &refs.NamespacedName{Name: "creds"}),
			newSecret("platform", "creds"), newSecret("team-a", "own"))

		reconcile(moved)

		Expect(finalizers("platform", "creds")).To(ContainElement(core.ManagementContextSecretFinalizer))
	})

	It("goes when the last context stops using the Secret", func() {
		moved := newContext("team-a", "moved", &refs.NamespacedName{Name: "own"})
		moved.Annotations = map[string]string{core.ManagementContextLastSecretRefAnnotation: "platform/creds"}
		start(moved, newSecret("platform", "creds"), newSecret("team-a", "own"))

		reconcile(moved)

		Expect(finalizers("platform", "creds")).To(BeEmpty())
	})

	DescribeTable("on delete of a context",
		func(ref *refs.NamespacedName, others int, kept bool) {
			deleted := newContext("platform", "deleted", ref)
			deleted.Finalizers = []string{core.ManagementContextFinalizer}
			objects := []client.Object{deleted, newSecret("platform", "creds")}
			if others > 0 {
				objects = append(objects, newContext("platform", "prod", &refs.NamespacedName{Name: "creds"}))
			}
			start(objects...)
			Expect(cli.Delete(ctx, deleted)).To(Succeed())

			reconcile(deleted)

			err := cli.Get(ctx, client.ObjectKeyFromObject(deleted), &v1alpha1.ManagementContext{})
			Expect(apierrors.IsNotFound(err)).To(BeTrue(), "the context is still there: %v", err)
			if kept {
				Expect(finalizers("platform", "creds")).To(ContainElement(core.ManagementContextSecretFinalizer))
			} else {
				Expect(finalizers("platform", "creds")).To(BeEmpty())
			}
		},
		Entry("stays when another context uses the Secret",
			&refs.NamespacedName{Name: "creds", Namespace: "platform"}, 1, true),
		Entry("stays when another context uses the Secret, ref without a namespace",
			&refs.NamespacedName{Name: "creds"}, 1, true),
		Entry("goes when no other context uses the Secret",
			&refs.NamespacedName{Name: "creds"}, 0, false),
	)
})
