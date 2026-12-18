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
	"errors"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/kafka"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/gateway-api/kafkaroute"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	kErrors "k8s.io/apimachinery/pkg/api/errors"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/record"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

var _ = Describe("KafkaRoute reconcile", func() {
	const (
		accepted     = gwAPIv1.RouteConditionAccepted
		resolvedRefs = gwAPIv1.RouteConditionResolvedRefs
	)

	var (
		ctx = context.Background()
		key = types.NamespacedName{Namespace: teamNs, Name: "orders"}
		cli client.Client
	)

	all := namespacesFrom(gwAPIv1.NamespacesFromAll)
	same := namespacesFrom(gwAPIv1.NamespacesFromSame)

	backend := func(ns, name string) kafka.KafkaBackendRef {
		return kafka.KafkaBackendRef{BackendObjectReference: gwAPIv1.BackendObjectReference{
			Group:     ptr.To(gwAPIv1.Group("")),
			Kind:      ptr.To(gwAPIv1.Kind("Service")),
			Name:      gwAPIv1.ObjectName(name),
			Namespace: ptr.To(gwAPIv1.Namespace(ns)),
			Port:      ptr.To(gwAPIv1.PortNumber(9092)),
		}}
	}

	newRoute := func(refs ...gwAPIv1.ParentReference) *v1alpha1.KafkaRoute {
		return &v1alpha1.KafkaRoute{
			ObjectMeta: metaV1.ObjectMeta{Name: key.Name, Namespace: key.Namespace, UID: "route-uid"},
			Spec: v1alpha1.KafkaRouteSpec{KafKaRoute: kafka.KafKaRoute{
				CommonRouteSpec: gwAPIv1.CommonRouteSpec{ParentRefs: refs},
				Hostname:        ptr.To(gwAPIv1.Hostname("orders.kafka.local")),
				BackendRefs:     []kafka.KafkaBackendRef{backend(teamNs, "kafka")},
			}},
		}
	}

	register := func(objects ...client.Object) {
		cli = registerReconcileClient(interceptor.Funcs{}, append(objects, newNamespace(teamNs, nil))...)
	}

	reconcileRoute := func() (ctrl.Result, error) {
		return (&kafkaroute.Reconciler{Recorder: &record.FakeRecorder{}}).
			Reconcile(ctx, ctrl.Request{NamespacedName: key})
	}

	reconciled := func() gwAPIv1.RouteStatus {
		result, err := reconcileRoute()
		ExpectWithOffset(1, err).ToNot(HaveOccurred())
		ExpectWithOffset(1, result.RequeueAfter).To(BeZero())
		route := &v1alpha1.KafkaRoute{}
		ExpectWithOffset(1, cli.Get(ctx, key, route)).To(Succeed())
		return route.Status.RouteStatus
	}

	api := func() *v1alpha1.ApiV4Definition {
		found := &v1alpha1.ApiV4Definition{}
		err := cli.Get(ctx, key, found)
		if kErrors.IsNotFound(err) {
			return nil
		}
		ExpectWithOffset(1, err).ToNot(HaveOccurred())
		return found
	}

	update := func(obj client.Object, change func()) {
		ExpectWithOffset(1, cli.Get(ctx, client.ObjectKeyFromObject(obj), obj)).To(Succeed())
		change()
		ExpectWithOffset(1, cli.Update(ctx, obj)).To(Succeed())
	}

	It("keeps the API while the backend Service is missing", func() {
		service := newService(teamNs, "kafka")
		register(newGateway("gw", newKafkaListener("kafka", 9092, all)), newRoute(gatewayParent("gw")), service)
		status := reconciled()
		Expect(conditionOf(status, 0, accepted)).To(Equal("True Accepted"))
		Expect(conditionOf(status, 0, resolvedRefs)).To(Equal("True ResolvedRefs"))
		Expect(api()).ToNot(BeNil())

		Expect(cli.Delete(ctx, service)).To(Succeed())

		status = reconciled()
		Expect(conditionOf(status, 0, accepted)).To(Equal("True Accepted"))
		Expect(conditionOf(status, 0, resolvedRefs)).To(Equal("False BackendNotFound"))
		Expect(api()).ToNot(BeNil())
	})

	It("keeps the API while its Gateway is not accepted", func() {
		gw := newGateway("gw", newKafkaListener("kafka", 9092, all))
		register(gw, newRoute(gatewayParent("gw")), newService(teamNs, "kafka"))
		reconciled()

		Expect(cli.Get(ctx, client.ObjectKeyFromObject(gw), gw)).To(Succeed())
		setGatewayAccepted(gw, metaV1.ConditionFalse)
		Expect(cli.Status().Update(ctx, gw)).To(Succeed())

		Expect(conditionOf(reconciled(), 0, accepted)).To(Equal("True Accepted"))
		Expect(api()).ToNot(BeNil())
	})

	It("deletes the API of a route whose backend is not granted", func() {
		route := newRoute(gatewayParent("gw"))
		register(newGateway("gw", newKafkaListener("kafka", 9092, all)), route, newService(teamNs, "kafka"))
		reconciled()

		update(route, func() { route.Spec.BackendRefs = []kafka.KafkaBackendRef{backend(otherTeamNs, "kafka")} })

		status := reconciled()
		Expect(conditionOf(status, 0, accepted)).To(HavePrefix("False"))
		Expect(conditionOf(status, 0, resolvedRefs)).To(Equal("False RefNotPermitted"))
		Expect(api()).To(BeNil())
	})

	It("reports the refused backend whatever backends follow it", func() {
		route := newRoute(gatewayParent("gw"))
		route.Spec.BackendRefs = []kafka.KafkaBackendRef{backend(otherTeamNs, "kafka"), backend(teamNs, "missing")}
		register(newGateway("gw", newKafkaListener("kafka", 9092, all)), route)

		status := reconciled()
		Expect(conditionOf(status, 0, accepted)).To(HavePrefix("False"))
		Expect(conditionOf(status, 0, resolvedRefs)).To(Equal("False RefNotPermitted"))
		Expect(api()).To(BeNil())
	})

	It("deletes the API of a route its listener refuses", func() {
		gw := newGateway("gw", newKafkaListener("kafka", 9092, all))
		register(gw, newRoute(gatewayParent("gw")), newService(teamNs, "kafka"))
		reconciled()

		update(gw, func() { gw.Spec.Listeners[0].AllowedRoutes.Namespaces = same })

		Expect(conditionOf(reconciled(), 0, accepted)).To(Equal("False NotAllowedByListeners"))
		Expect(api()).To(BeNil())
	})

	It("deletes the API of a route whose Gateway is deleted, even without its backend Service", func() {
		gw := newGateway("gw", newKafkaListener("kafka", 9092, all))
		service := newService(teamNs, "kafka")
		register(gw, newRoute(gatewayParent("gw")), service)
		reconciled()

		Expect(cli.Delete(ctx, gw)).To(Succeed())
		Expect(cli.Delete(ctx, service)).To(Succeed())

		status := reconciled()
		Expect(conditionOf(status, 0, accepted)).To(Equal("False NoMatchingParent"))
		Expect(conditionOf(status, 0, resolvedRefs)).To(Equal("False NoMatchingParent"))
		Expect(api()).To(BeNil())
	})

	It("serves the route on the Gateways that accept it only", func() {
		refusing := newGateway("refusing", newKafkaListener("kafka", 9092, all))
		register(
			newGateway("accepting", newKafkaListener("kafka", 9092, all)), refusing,
			newRoute(gatewayParent("accepting"), gatewayParent("refusing")), newService(teamNs, "kafka"),
		)
		reconciled()
		Expect(api().Spec.Tags).To(ConsistOf("infra/accepting", "infra/refusing"))

		update(refusing, func() { refusing.Spec.Listeners[0].AllowedRoutes.Namespaces = same })

		status := reconciled()
		Expect(conditionOf(status, 0, accepted)).To(Equal("True Accepted"))
		Expect(conditionOf(status, 1, accepted)).To(Equal("False NotAllowedByListeners"))
		Expect(api()).ToNot(BeNil())
		Expect(api().Spec.Tags).To(ConsistOf("infra/accepting"))
	})

	It("keeps an API of the same name the route does not own", func() {
		foreign := &v1alpha1.ApiV4Definition{ObjectMeta: metaV1.ObjectMeta{Name: key.Name, Namespace: key.Namespace}}
		register(newGateway("gw", newKafkaListener("kafka", 9092, same)), newRoute(gatewayParent("gw")),
			newService(teamNs, "kafka"), foreign)

		Expect(conditionOf(reconciled(), 0, accepted)).To(Equal("False NotAllowedByListeners"))
		Expect(api()).ToNot(BeNil())
	})

	It("waits for a Gateway whose status does not list the listener yet", func() {
		gw := newGateway("gw", newKafkaListener("kafka", 9092, all))
		gw.Status.Listeners = nil
		register(gw, newRoute(gatewayParent("gw")), newService(teamNs, "kafka"))

		result, err := reconcileRoute()

		Expect(err).ToNot(HaveOccurred())
		Expect(result.RequeueAfter).ToNot(BeZero())
		Expect(api()).To(BeNil())
	})

	It("returns the error of a failed delete, so that the reconcile is retried", func() {
		refused := errors.New("delete refused")
		owned := &v1alpha1.ApiV4Definition{ObjectMeta: metaV1.ObjectMeta{
			Name: key.Name, Namespace: key.Namespace,
			OwnerReferences: []metaV1.OwnerReference{{Kind: "KafkaRoute", Name: key.Name, UID: "route-uid"}},
		}}
		cli = registerReconcileClient(interceptor.Funcs{
			Delete: func(context.Context, client.WithWatch, client.Object, ...client.DeleteOption) error {
				return refused
			},
		}, newGateway("gw", newKafkaListener("kafka", 9092, same)), newRoute(gatewayParent("gw")),
			newService(teamNs, "kafka"), newNamespace(teamNs, nil), owned)

		_, err := reconcileRoute()

		Expect(err).To(MatchError(refused))
	})

	It("refuses a port no Kafka listener has", func() {
		register(
			newGateway("gw", newKafkaListener("kafka", 9092, all), newHTTPListener("http", 443, "", all)),
			newRoute(onPort(gatewayParent("gw"), 443)), newService(teamNs, "kafka"),
		)

		Expect(conditionOf(reconciled(), 0, accepted)).To(Equal("False NoMatchingParent"))
		Expect(api()).To(BeNil())
	})

	It("admits no namespace through an invalid selector", func() {
		invalid := namespacesFrom(gwAPIv1.NamespacesFromSelector)
		invalid.Selector = &metaV1.LabelSelector{
			MatchExpressions: []metaV1.LabelSelectorRequirement{{Key: "team", Operator: "Unknown"}},
		}
		register(newGateway("gw", newKafkaListener("kafka", 9092, invalid)), newRoute(gatewayParent("gw")),
			newService(teamNs, "kafka"))

		Expect(conditionOf(reconciled(), 0, accepted)).To(Equal("False NotAllowedByListeners"))
		Expect(api()).To(BeNil())
	})
})
