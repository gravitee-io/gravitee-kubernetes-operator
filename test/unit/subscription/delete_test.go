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

package subscription_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/base"
	v4 "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/v4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/management"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/subscription"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
)

const (
	ns      = "default"
	crdPath = "/apis/gravitee.io/v1alpha1/namespaces/default/"
)

// The reconciler reads the Subscription with the controller client, and its references from the API
// server with the dynamic client: one server stands for the API server and for APIM.
var _ = Describe("Deleting a Subscription", func() {
	ctx := context.Background()
	key := types.NamespacedName{Namespace: ns, Name: "sub"}

	var (
		served      map[string]any
		failing     map[string]bool
		apimDeletes []string
		cli         client.Client
	)

	meta := func(kind, name string) (metav1.TypeMeta, metav1.ObjectMeta) {
		return metav1.TypeMeta{APIVersion: v1alpha1.GroupVersion.String(), Kind: kind},
			metav1.ObjectMeta{Namespace: ns, Name: name}
	}

	newAPI := func() *v1alpha1.ApiV4Definition {
		api := &v1alpha1.ApiV4Definition{}
		api.TypeMeta, api.ObjectMeta = meta("ApiV4Definition", "api")
		api.Spec.Api = v4.Api{ApiBase: &base.ApiBase{Name: "api"}}
		api.Spec.Context = &refs.NamespacedName{Namespace: ns, Name: "ctx"}
		api.Status.ID = "api-id"
		api.Status.SubscriptionCount = 1
		return api
	}

	newApp := func() *v1alpha1.Application {
		app := &v1alpha1.Application{}
		app.TypeMeta, app.ObjectMeta = meta("Application", "app")
		app.Status.SubscriptionCount = 1
		return app
	}

	serveContext := func() {
		mctx := &v1alpha1.ManagementContext{}
		mctx.TypeMeta, mctx.ObjectMeta = meta("ManagementContext", "ctx")
		mctx.Spec.Context = &management.Context{BaseUrl: server.URL, OrgID: "DEFAULT", EnvID: "DEFAULT"}
		served[crdPath+"managementcontexts/ctx"] = mctx
	}

	// reconcileDeleted registers the objects with a Subscription being deleted, and reconciles it once.
	reconcileDeleted := func(objects ...client.Object) error {
		sub := &v1alpha1.Subscription{}
		sub.TypeMeta, sub.ObjectMeta = meta("Subscription", key.Name)
		sub.Finalizers = []string{core.SubscriptionFinalizer}
		sub.Spec.API = refs.NamespacedName{Name: "api", Kind: core.CRDApiV4DefinitionResource}
		sub.Spec.App = refs.NamespacedName{Name: "app"}
		sub.Status.ID = "sub-id"

		scheme := runtime.NewScheme()
		Expect(v1alpha1.AddToScheme(scheme)).To(Succeed())
		cli = fake.NewClientBuilder().WithScheme(scheme).
			WithObjects(append(objects, sub)...).
			WithStatusSubresource(sub, &v1alpha1.ApiV4Definition{}, &v1alpha1.Application{}).
			Build()
		k8s.RegisterClient(cli)
		Expect(cli.Delete(ctx, sub)).To(Succeed())

		r := &subscription.Reconciler{Client: cli, Scheme: scheme, Recorder: record.NewFakeRecorder(10)}
		_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: key})
		return err
	}

	stored := func() error { return cli.Get(ctx, key, &v1alpha1.Subscription{}) }

	BeforeEach(func() {
		served, failing, apimDeletes = map[string]any{}, map[string]bool{}, nil
		handler = func(w http.ResponseWriter, r *http.Request) {
			if failing[r.URL.Path] {
				http.Error(w, "unavailable", http.StatusInternalServerError)
				return
			}
			if r.Method == http.MethodDelete {
				apimDeletes = append(apimDeletes, r.URL.Path)
				w.WriteHeader(http.StatusNoContent)
				return
			}
			obj, found := served[r.URL.Path]
			if !found {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(obj)
		}
	})

	It("releases it when its API is gone", func() {
		app := newApp()
		served[crdPath+"applications/app"] = app

		Expect(reconcileDeleted(app)).To(Succeed())

		Expect(apierrors.IsNotFound(stored())).To(BeTrue())
		Expect(apimDeletes).To(BeEmpty())
		Expect(cli.Get(ctx, client.ObjectKeyFromObject(app), app)).To(Succeed())
		Expect(app.Status.SubscriptionCount).To(BeZero())
	})

	It("deletes it in APIM and releases it when its application is gone", func() {
		api := newAPI()
		served[crdPath+"apiv4definitions/api"] = api
		serveContext()

		Expect(reconcileDeleted(api)).To(Succeed())

		Expect(apierrors.IsNotFound(stored())).To(BeTrue())
		Expect(apimDeletes).To(ConsistOf(HaveSuffix("/subscriptions/spec/sub-id")))
		Expect(cli.Get(ctx, client.ObjectKeyFromObject(api), api)).To(Succeed())
		Expect(api.Status.SubscriptionCount).To(BeZero())
	})

	It("releases it when both its API and its application are gone", func() {
		Expect(reconcileDeleted()).To(Succeed())

		Expect(apierrors.IsNotFound(stored())).To(BeTrue())
	})

	It("keeps it when its API cannot be read", func() {
		failing[crdPath+"apiv4definitions/api"] = true

		Expect(reconcileDeleted()).NotTo(Succeed())

		Expect(stored()).To(Succeed())
	})
})

// The dynamic client is built once, from the default kubeconfig loading rules: every spec uses the
// same server, and sets its handler.
var (
	server  *httptest.Server
	handler http.HandlerFunc
)

var _ = BeforeSuite(func() {
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handler(w, r) }))
	DeferCleanup(server.Close)

	kubeconfig := filepath.Join(GinkgoT().TempDir(), "kubeconfig")
	Expect(clientcmd.WriteToFile(clientcmdapi.Config{
		Clusters:       map[string]*clientcmdapi.Cluster{"test": {Server: server.URL}},
		AuthInfos:      map[string]*clientcmdapi.AuthInfo{"test": {}},
		Contexts:       map[string]*clientcmdapi.Context{"test": {Cluster: "test", AuthInfo: "test"}},
		CurrentContext: "test",
	}, kubeconfig)).To(Succeed())
	GinkgoT().Setenv("KUBECONFIG", kubeconfig)
})
