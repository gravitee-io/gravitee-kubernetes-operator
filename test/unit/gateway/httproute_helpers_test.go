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

	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/gateway-api/httproute"
	. "github.com/onsi/gomega"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/record"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

// httpRouteClient reconciles HTTPRoutes against a fake client holding the objects given, the namespaces
// team-a (label team=a) and team-b (label team=b), and one Service in each.
type httpRouteClient struct {
	client.Client
}

func newHTTPRouteClient(objects ...client.Object) httpRouteClient {
	return httpRouteClient{registerReconcileClient(interceptor.Funcs{}, append(objects,
		newNamespace(teamNs, map[string]string{"team": "a"}),
		newNamespace(otherTeamNs, map[string]string{"team": "b"}),
		newService(teamNs, "orders"),
		newService(otherTeamNs, "reports"),
	)...)}
}

func (c httpRouteClient) reconcile(route *gwAPIv1.HTTPRoute) error {
	_, err := (&httproute.Reconciler{Recorder: &record.FakeRecorder{}}).
		Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(route)})
	return err
}

// reconciled reconciles route and returns its Accepted condition on its first parent.
func (c httpRouteClient) reconciled(route *gwAPIv1.HTTPRoute) string {
	ExpectWithOffset(1, c.reconcile(route)).To(Succeed())
	ExpectWithOffset(1, c.Get(context.Background(), client.ObjectKeyFromObject(route), route)).To(Succeed())
	return conditionOf(route.Status.RouteStatus, 0, gwAPIv1.RouteConditionAccepted)
}

func (c httpRouteClient) change(obj client.Object, change func()) {
	ctx := context.Background()
	ExpectWithOffset(1, c.Get(ctx, client.ObjectKeyFromObject(obj), obj)).To(Succeed())
	change()
	ExpectWithOffset(1, c.Update(ctx, obj)).To(Succeed())
}

// newHTTPRoute returns a route of /shared to the Service of its name.
func newHTTPRoute(ns, name string, refs ...gwAPIv1.ParentReference) *gwAPIv1.HTTPRoute {
	return &gwAPIv1.HTTPRoute{
		ObjectMeta: metaV1.ObjectMeta{Name: name, Namespace: ns, UID: types.UID(name + "-uid")},
		Spec: gwAPIv1.HTTPRouteSpec{
			CommonRouteSpec: gwAPIv1.CommonRouteSpec{ParentRefs: refs},
			Hostnames:       []gwAPIv1.Hostname{"api.example.com"},
			Rules: []gwAPIv1.HTTPRouteRule{{
				Matches: []gwAPIv1.HTTPRouteMatch{{Path: &gwAPIv1.HTTPPathMatch{
					Type: ptr.To(gwAPIv1.PathMatchPathPrefix), Value: ptr.To("/shared"),
				}}},
				BackendRefs: []gwAPIv1.HTTPBackendRef{{BackendRef: gwAPIv1.BackendRef{
					BackendObjectReference: gwAPIv1.BackendObjectReference{
						Group: ptr.To(gwAPIv1.Group("")), Kind: ptr.To(gwAPIv1.Kind("Service")),
						Name: gwAPIv1.ObjectName(name), Port: ptr.To(gwAPIv1.PortNumber(80)),
					},
					Weight: ptr.To(int32(1)),
				}}},
			}},
		},
	}
}
