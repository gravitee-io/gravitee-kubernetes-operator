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
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	coreV1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

const (
	infraNs     = "infra"
	teamNs      = "team-a"
	otherTeamNs = "team-b"
)

// The conflict check of an HTTPRoute lists the APIs with the operator's uncached client, which the fake
// client does not replace: it reads an API server that has none.
var _ = BeforeSuite(func() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"apiVersion":"gravitee.io/v1alpha1","kind":"List","items":[]}`))
	}))
	DeferCleanup(server.Close)

	config := clientcmdapi.NewConfig()
	config.Clusters["none"] = &clientcmdapi.Cluster{Server: server.URL}
	config.Contexts["none"] = &clientcmdapi.Context{Cluster: "none"}
	config.CurrentContext = "none"
	path := filepath.Join(GinkgoT().TempDir(), "kubeconfig")
	Expect(clientcmd.WriteToFile(*config, path)).To(Succeed())
	GinkgoT().Setenv("KUBECONFIG", path)
})

// registerReconcileClient makes a fake client that serves routes as the manager's cache does, with a
// status subresource and the kind set on what it reads, the operator's client. A Delete interceptor in
// funcs is kept.
func registerReconcileClient(funcs interceptor.Funcs, objects ...client.Object) client.Client {
	scheme := runtime.NewScheme()
	Expect(clientgoscheme.AddToScheme(scheme)).To(Succeed())
	Expect(v1alpha1.AddToScheme(scheme)).To(Succeed())
	Expect(gwAPIv1.Install(scheme)).To(Succeed())

	setKind := func(obj runtime.Object) error {
		gvk, err := apiutil.GVKForObject(obj, scheme)
		if err != nil {
			return err
		}
		obj.GetObjectKind().SetGroupVersionKind(gvk)
		return nil
	}
	funcs.Get = func(
		ctx context.Context, cli client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption,
	) error {
		if err := cli.Get(ctx, key, obj, opts...); err != nil {
			return err
		}
		return setKind(obj)
	}
	funcs.List = func(
		ctx context.Context, cli client.WithWatch, list client.ObjectList, opts ...client.ListOption,
	) error {
		if err := cli.List(ctx, list, opts...); err != nil {
			return err
		}
		return meta.EachListItem(list, setKind)
	}

	funcs.Create = func(
		ctx context.Context, cli client.WithWatch, obj client.Object, opts ...client.CreateOption,
	) error {
		return sendAsJSON(obj, func(sent client.Object) error { return cli.Create(ctx, sent, opts...) })
	}
	funcs.Update = func(
		ctx context.Context, cli client.WithWatch, obj client.Object, opts ...client.UpdateOption,
	) error {
		return sendAsJSON(obj, func(sent client.Object) error { return cli.Update(ctx, sent, opts...) })
	}

	cli := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(objects...).
		WithStatusSubresource(&v1alpha1.KafkaRoute{}, &gwAPIv1.HTTPRoute{}, &gwAPIv1.Gateway{}).
		WithInterceptorFuncs(funcs).
		Build()
	k8s.RegisterClient(cli)
	return cli
}

// sendAsJSON gives send a copy of an ApiV4Definition read from its JSON, as the API server gets it: the
// fake client deep copies what it stores, and the mapped configurations hold typed maps that cannot be.
func sendAsJSON(obj client.Object, send func(client.Object) error) error {
	api, ok := obj.(*v1alpha1.ApiV4Definition)
	if !ok {
		return send(obj)
	}
	raw, err := json.Marshal(api)
	if err != nil {
		return err
	}
	sent := &v1alpha1.ApiV4Definition{}
	if err := json.Unmarshal(raw, sent); err != nil {
		return err
	}
	if err := send(sent); err != nil {
		return err
	}
	api.ObjectMeta = sent.ObjectMeta
	return nil
}

func newNamespace(name string, labels map[string]string) *coreV1.Namespace {
	return &coreV1.Namespace{ObjectMeta: metaV1.ObjectMeta{Name: name, Labels: labels}}
}

func newService(ns, name string) *coreV1.Service {
	return &coreV1.Service{ObjectMeta: metaV1.ObjectMeta{Name: name, Namespace: ns}}
}

func namespacesFrom(from gwAPIv1.FromNamespaces) *gwAPIv1.RouteNamespaces {
	return &gwAPIv1.RouteNamespaces{From: ptr.To(from)}
}

func newKafkaListener(name string, port gwAPIv1.PortNumber, namespaces *gwAPIv1.RouteNamespaces) gwAPIv1.Listener {
	return gwAPIv1.Listener{
		Name:     gwAPIv1.SectionName(name),
		Protocol: gwAPIv1.TLSProtocolType,
		Port:     port,
		AllowedRoutes: &gwAPIv1.AllowedRoutes{
			Namespaces: namespaces,
			Kinds:      []gwAPIv1.RouteGroupKind{{Group: ptr.To(gwAPIv1.Group("gravitee.io")), Kind: "KafkaRoute"}},
		},
	}
}

func newHTTPListener(
	name string, port gwAPIv1.PortNumber, hostname string, namespaces *gwAPIv1.RouteNamespaces,
) gwAPIv1.Listener {
	listener := gwAPIv1.Listener{
		Name:          gwAPIv1.SectionName(name),
		Protocol:      gwAPIv1.HTTPProtocolType,
		Port:          port,
		AllowedRoutes: &gwAPIv1.AllowedRoutes{Namespaces: namespaces},
	}
	if hostname != "" {
		listener.Hostname = ptr.To(gwAPIv1.Hostname(hostname))
	}
	return listener
}

// newGateway returns an accepted Gateway whose status reports every listener.
func newGateway(name string, listeners ...gwAPIv1.Listener) *gwAPIv1.Gateway {
	gw := &gwAPIv1.Gateway{
		ObjectMeta: metaV1.ObjectMeta{Name: name, Namespace: infraNs, UID: "gateway-uid"},
		Spec:       gwAPIv1.GatewaySpec{GatewayClassName: "gravitee", Listeners: listeners},
	}
	setGatewayAccepted(gw, metaV1.ConditionTrue)
	for _, l := range listeners {
		kinds := l.AllowedRoutes.Kinds
		if len(kinds) == 0 {
			kinds = k8s.GetSupportedRouteKinds(l)
		}
		gw.Status.Listeners = append(gw.Status.Listeners, gwAPIv1.ListenerStatus{Name: l.Name, SupportedKinds: kinds})
	}
	return gw
}

func setGatewayAccepted(gw *gwAPIv1.Gateway, status metaV1.ConditionStatus) {
	gw.Status.Conditions = []metaV1.Condition{{
		Type: string(gwAPIv1.GatewayConditionAccepted), Status: status, Reason: "Test",
	}}
}

func gatewayParent(name string) gwAPIv1.ParentReference {
	return gwAPIv1.ParentReference{
		Group:     ptr.To(gwAPIv1.Group(gwAPIv1.GroupName)),
		Kind:      ptr.To(gwAPIv1.Kind("Gateway")),
		Name:      gwAPIv1.ObjectName(name),
		Namespace: ptr.To(gwAPIv1.Namespace(infraNs)),
	}
}

func onPort(ref gwAPIv1.ParentReference, port gwAPIv1.PortNumber) gwAPIv1.ParentReference {
	ref.Port = ptr.To(port)
	return ref
}

// conditionOf returns "<status> <reason>" of a condition of the parent at index.
func conditionOf(status gwAPIv1.RouteStatus, index int, conditionType gwAPIv1.RouteConditionType) string {
	ExpectWithOffset(1, len(status.Parents)).To(BeNumerically(">", index))
	condition := meta.FindStatusCondition(status.Parents[index].Conditions, string(conditionType))
	if condition == nil {
		return ""
	}
	return string(condition.Status) + " " + condition.Reason
}
