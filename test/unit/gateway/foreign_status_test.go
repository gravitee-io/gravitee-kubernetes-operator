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
	"slices"

	gatewayctrl "github.com/gravitee-io/gravitee-kubernetes-operator/controllers/gateway-api/gateway"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	kErrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

const foreignController = gwAPIv1.GatewayController("example.com/other")

func parentStatus(
	controller gwAPIv1.GatewayController, ref gwAPIv1.ParentReference, accepted metaV1.ConditionStatus,
) gwAPIv1.RouteParentStatus {
	return gwAPIv1.RouteParentStatus{
		ParentRef:      ref,
		ControllerName: controller,
		Conditions:     []metaV1.Condition{foreignCondition(string(gwAPIv1.RouteConditionAccepted), accepted)},
	}
}

func foreignCondition(conditionType string, status metaV1.ConditionStatus) metaV1.Condition {
	return metaV1.Condition{
		Type: conditionType, Status: status, Reason: "Seeded", ObservedGeneration: 1,
		LastTransitionTime: metaV1.Unix(1700000000, 0),
	}
}

func controllersOf(route *gwAPIv1.HTTPRoute) []gwAPIv1.GatewayController {
	controllers := make([]gwAPIv1.GatewayController, 0, len(route.Status.Parents))
	for _, parent := range route.Status.Parents {
		controllers = append(controllers, parent.ControllerName)
	}
	return controllers
}

var _ = Describe("HTTPRoute with the parent statuses of another controller", func() {
	const own = gwAPIv1.GatewayController(core.GraviteeGatewayClassController)

	ctx := context.Background()
	listener := newHTTPListener("http", 80, "", namespacesFrom(gwAPIv1.NamespacesFromAll))
	foreign := parentStatus(foreignController, gatewayParent("theirs"), metaV1.ConditionTrue)
	stale := parentStatus(own, gatewayParent("gw"), metaV1.ConditionFalse)
	removed := parentStatus(own, gatewayParent("removed"), metaV1.ConditionTrue)

	DescribeTable("keeps them as they are, in the same order, when they are",
		func(before []gwAPIv1.RouteParentStatus, after ...gwAPIv1.GatewayController) {
			orders := newHTTPRoute(teamNs, "orders", gatewayParent("gw"))
			orders.Status.Parents = before
			cli := newHTTPRouteClient(newGateway("gw", listener), orders)

			Expect(cli.reconcile(orders)).To(Succeed())
			Expect(cli.Get(ctx, client.ObjectKeyFromObject(orders), orders)).To(Succeed())

			Expect(controllersOf(orders)).To(Equal(after))
			kept := orders.Status.Parents[slices.Index(after, foreignController)]
			Expect(asJSON(kept)).To(Equal(asJSON(foreign)))
			status := k8s.FindRouteParentStatus(orders, gatewayParent("gw"))
			Expect(meta.IsStatusConditionTrue(status.Conditions, string(gwAPIv1.RouteConditionAccepted))).To(BeTrue())

			Expect(cli.reconcile(orders)).To(Succeed())
			Expect(cli.Get(ctx, client.ObjectKeyFromObject(orders), orders)).To(Succeed())
			Expect(controllersOf(orders)).To(Equal(after))
		},
		Entry("alone", []gwAPIv1.RouteParentStatus{foreign}, foreignController, own),
		Entry("first", []gwAPIv1.RouteParentStatus{foreign, stale}, foreignController, own),
		Entry("last", []gwAPIv1.RouteParentStatus{stale, foreign}, own, foreignController),
		Entry("after the status of a removed parent",
			[]gwAPIv1.RouteParentStatus{removed, stale, foreign}, own, foreignController),
	)

	It("keeps the one written while it is being reconciled", func() {
		orders := newHTTPRoute(teamNs, "orders", gatewayParent("gw"))
		written := false
		cli := httpRouteClient{registerReconcileClient(interceptor.Funcs{
			SubResourceUpdate: func(
				ctx context.Context, c client.Client, sub string, obj client.Object, opts ...client.SubResourceUpdateOption,
			) error {
				if written {
					return c.SubResource(sub).Update(ctx, obj, opts...)
				}
				written = true
				latest := &gwAPIv1.HTTPRoute{}
				Expect(c.Get(ctx, client.ObjectKeyFromObject(obj), latest)).To(Succeed())
				latest.Status.Parents = []gwAPIv1.RouteParentStatus{foreign}
				Expect(c.SubResource(sub).Update(ctx, latest)).To(Succeed())
				return kErrors.NewConflict(schema.GroupResource{Resource: "httproutes"}, obj.GetName(), nil)
			},
		}, newGateway("gw", listener), orders, newNamespace(teamNs, nil), newService(teamNs, "orders"))}

		Expect(cli.reconcile(orders)).To(Succeed())

		Expect(cli.Get(ctx, client.ObjectKeyFromObject(orders), orders)).To(Succeed())
		Expect(controllersOf(orders)).To(Equal([]gwAPIv1.GatewayController{foreignController, own}))
	})

	DescribeTable("is attached to a listener by the status GKO wrote only",
		func(expected bool, parents ...gwAPIv1.RouteParentStatus) {
			gw := newGateway("gw", listener)
			gw.Kind, gw.APIVersion = "Gateway", gwAPIv1.GroupVersion.String()
			orders := newHTTPRoute(teamNs, "orders", gatewayParent("gw"))
			orders.Status.Parents = parents
			newHTTPRouteClient(gw, orders)

			Expect(k8s.IsAttachedHTTPRoute(ctx, gw, listener, *orders)).To(Equal(expected))
		},
		Entry("accepted, after a foreign one", true,
			foreign, parentStatus(own, gatewayParent("gw"), metaV1.ConditionTrue)),
		Entry("refused, and accepted by another controller for the same parent", false,
			parentStatus(foreignController, gatewayParent("gw"), metaV1.ConditionTrue), stale),
		Entry("missing, and accepted by another controller for the same parent", false,
			parentStatus(foreignController, gatewayParent("gw"), metaV1.ConditionTrue)),
		Entry("accepted for a parent the route no longer has", false, removed),
	)
})

var _ = Describe("Gateway with the conditions of another controller", func() {
	ctx := context.Background()
	foreign := foreignCondition("example.com/Scanned", metaV1.ConditionTrue)

	It("keeps them as they are on the Gateway and on its listeners", func() {
		gw := deployedGateway(httpListener())
		gw.Status.Conditions = []metaV1.Condition{foreign}
		gw.Status.Listeners = []gwAPIv1.ListenerStatus{
			{Name: "removed", Conditions: []metaV1.Condition{foreign}},
			{Name: "http", Conditions: []metaV1.Condition{foreign}},
		}
		cli := registerReconcileClient(interceptor.Funcs{}, testClass(metaV1.ConditionTrue), testParams(), gw)
		DeferCleanup(func() { k8s.RegisterClient(nil) })

		r := &gatewayctrl.Reconciler{Recorder: record.NewFakeRecorder(100)}
		_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(gw)})
		Expect(err).NotTo(HaveOccurred())

		Expect(cli.Get(ctx, client.ObjectKeyFromObject(gw), gw)).To(Succeed())
		Expect(gw.Status.Listeners).To(HaveLen(1))
		for _, conditions := range [][]metaV1.Condition{gw.Status.Conditions, gw.Status.Listeners[0].Conditions} {
			Expect(meta.IsStatusConditionTrue(conditions, k8s.ConditionAccepted)).To(BeTrue())
			Expect(asJSON(meta.FindStatusCondition(conditions, foreign.Type))).To(Equal(asJSON(foreign)))
		}
	})

	It("drops a GKO condition that no longer applies", func() {
		accepted := foreignCondition(k8s.ConditionAccepted, metaV1.ConditionTrue)
		last, next := deployedGateway(httpListener()), deployedGateway(httpListener())
		last.Status.Conditions = []metaV1.Condition{
			foreignCondition(k8s.ConditionAutoscalingSync, metaV1.ConditionTrue), foreign, accepted,
		}
		next.Status.Conditions = []metaV1.Condition{accepted}

		k8s.KeepForeignGatewayConditions(last, next)

		Expect(next.Status.Conditions).To(Equal([]metaV1.Condition{accepted, foreign}))
	})
})
