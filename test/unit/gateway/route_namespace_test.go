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

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	coreV1 "k8s.io/api/core/v1"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

var _ = Describe("Route namespaces and backend grants", func() {
	const (
		gatewayNs = "gateway"
		appNs     = "team-a"
		otherNs   = "team-b"
	)

	ctx := context.Background()

	register := func(objects ...client.Object) {
		registerFakeClient(objects...)
	}

	namespace := func(name string, labels map[string]string) *coreV1.Namespace {
		return &coreV1.Namespace{ObjectMeta: metaV1.ObjectMeta{Name: name, Labels: labels}}
	}

	kafkaRoute := func(ns string) *v1alpha1.KafkaRoute {
		return &v1alpha1.KafkaRoute{
			TypeMeta:   metaV1.TypeMeta{APIVersion: v1alpha1.GroupVersion.String(), Kind: "KafkaRoute"},
			ObjectMeta: metaV1.ObjectMeta{Name: "orders", Namespace: ns},
		}
	}

	kafkaListener := func(name string, namespaces *gwAPIv1.RouteNamespaces) gwAPIv1.Listener {
		return gwAPIv1.Listener{
			Name:     gwAPIv1.SectionName(name),
			Protocol: gwAPIv1.TLSProtocolType,
			Port:     9092,
			AllowedRoutes: &gwAPIv1.AllowedRoutes{
				Namespaces: namespaces,
				Kinds:      []gwAPIv1.RouteGroupKind{{Group: ptr.To(gwAPIv1.Group("gravitee.io")), Kind: "KafkaRoute"}},
			},
		}
	}

	httpListener := func(namespaces *gwAPIv1.RouteNamespaces) gwAPIv1.Listener {
		return gwAPIv1.Listener{
			Name:          "http",
			Protocol:      gwAPIv1.HTTPProtocolType,
			Port:          80,
			AllowedRoutes: &gwAPIv1.AllowedRoutes{Namespaces: namespaces},
		}
	}

	from := func(from gwAPIv1.FromNamespaces, selector *metaV1.LabelSelector) *gwAPIv1.RouteNamespaces {
		return &gwAPIv1.RouteNamespaces{From: ptr.To(from), Selector: selector}
	}

	// gatewayWith returns a Gateway whose status reports every listener, as once it is programmed.
	gatewayWith := func(listeners ...gwAPIv1.Listener) *gwAPIv1.Gateway {
		gw := &gwAPIv1.Gateway{
			TypeMeta:   metaV1.TypeMeta{APIVersion: gwAPIv1.GroupVersion.String(), Kind: "Gateway"},
			ObjectMeta: metaV1.ObjectMeta{Name: "gw", Namespace: gatewayNs},
			Spec:       gwAPIv1.GatewaySpec{Listeners: listeners},
		}
		for _, l := range listeners {
			status := gwAPIv1.ListenerStatus{Name: l.Name}
			if l.AllowedRoutes != nil {
				status.SupportedKinds = l.AllowedRoutes.Kinds
			}
			gw.Status.Listeners = append(gw.Status.Listeners, status)
		}
		return gw
	}

	parentRef := func() gwAPIv1.ParentReference {
		return gwAPIv1.ParentReference{Name: "gw", Namespace: ptr.To(gwAPIv1.Namespace(gatewayNs))}
	}

	admitted := func(
		gw *gwAPIv1.Gateway, ref gwAPIv1.ParentReference, route client.Object, filter func(gwAPIv1.Listener) bool,
	) bool {
		listeners, err := k8s.AdmittingListeners(ctx, gw, ref, route, filter)
		ExpectWithOffset(1, err).ToNot(HaveOccurred())
		return len(listeners) > 0
	}

	DescribeTable("AdmittingListeners for a KafkaRoute",
		func(namespaces *gwAPIv1.RouteNamespaces, routeNs string, supported bool) {
			register(namespace(appNs, map[string]string{"team": "a", "env": "prod"}),
				namespace(otherNs, map[string]string{"team": "b"}))
			gw := gatewayWith(kafkaListener("kafka", namespaces))

			Expect(admitted(gw, parentRef(), kafkaRoute(routeNs), k8s.IsKafkaListener)).To(Equal(supported))
		},
		Entry("All, another namespace", from(gwAPIv1.NamespacesFromAll, nil), appNs, true),
		Entry("Same, another namespace", from(gwAPIv1.NamespacesFromSame, nil), appNs, false),
		Entry("Same, the gateway namespace", from(gwAPIv1.NamespacesFromSame, nil), gatewayNs, true),
		Entry("no namespaces policy (Same)", nil, appNs, false),
		Entry("Selector, matching labels",
			from(gwAPIv1.NamespacesFromSelector, &metaV1.LabelSelector{MatchLabels: map[string]string{"team": "a"}}),
			appNs, true),
		Entry("Selector, other labels",
			from(gwAPIv1.NamespacesFromSelector, &metaV1.LabelSelector{MatchLabels: map[string]string{"team": "a"}}),
			otherNs, false),
		Entry("Selector, In",
			from(gwAPIv1.NamespacesFromSelector, &metaV1.LabelSelector{MatchExpressions: []metaV1.LabelSelectorRequirement{
				{Key: "team", Operator: metaV1.LabelSelectorOpIn, Values: []string{"a", "c"}},
			}}),
			appNs, true),
		Entry("Selector, NotIn",
			from(gwAPIv1.NamespacesFromSelector, &metaV1.LabelSelector{MatchExpressions: []metaV1.LabelSelectorRequirement{
				{Key: "team", Operator: metaV1.LabelSelectorOpNotIn, Values: []string{"b"}},
			}}),
			otherNs, false),
		Entry("Selector, Exists",
			from(gwAPIv1.NamespacesFromSelector, &metaV1.LabelSelector{MatchExpressions: []metaV1.LabelSelectorRequirement{
				{Key: "env", Operator: metaV1.LabelSelectorOpExists},
			}}),
			otherNs, false),
		Entry("Selector, DoesNotExist",
			from(gwAPIv1.NamespacesFromSelector, &metaV1.LabelSelector{MatchExpressions: []metaV1.LabelSelectorRequirement{
				{Key: "env", Operator: metaV1.LabelSelectorOpDoesNotExist},
			}}),
			otherNs, true),
		Entry("Selector, labels and expressions both required",
			from(gwAPIv1.NamespacesFromSelector, &metaV1.LabelSelector{
				MatchLabels: map[string]string{"team": "a"},
				MatchExpressions: []metaV1.LabelSelectorRequirement{
					{Key: "env", Operator: metaV1.LabelSelectorOpNotIn, Values: []string{"prod"}},
				},
			}),
			appNs, false),
		Entry("Selector without a selector", from(gwAPIv1.NamespacesFromSelector, nil), appNs, false),
	)

	It("checks only Kafka listeners for a KafkaRoute", func() {
		register(namespace(appNs, nil))
		gw := gatewayWith(
			httpListener(from(gwAPIv1.NamespacesFromAll, nil)),
			kafkaListener("kafka", from(gwAPIv1.NamespacesFromSame, nil)),
		)

		Expect(admitted(gw, parentRef(), kafkaRoute(appNs), k8s.IsKafkaListener)).To(BeFalse())
	})

	DescribeTable("a section name for a KafkaRoute",
		func(section string, supported bool) {
			register(namespace(appNs, nil))
			gw := gatewayWith(
				httpListener(from(gwAPIv1.NamespacesFromAll, nil)),
				kafkaListener("kafka", from(gwAPIv1.NamespacesFromAll, nil)),
			)
			ref := parentRef()
			ref.SectionName = ptr.To(gwAPIv1.SectionName(section))

			Expect(admitted(gw, ref, kafkaRoute(appNs), k8s.IsKafkaListener)).To(Equal(supported))
		},
		Entry("a Kafka listener allowing the namespace", "kafka", true),
		Entry("an HTTP listener allowing every namespace", "http", false),
	)

	It("reads the section name in the spec, whatever the order of the status", func() {
		register(namespace(appNs, nil))
		gw := gatewayWith(
			kafkaListener("kafka", from(gwAPIv1.NamespacesFromAll, nil)),
			kafkaListener("internal", from(gwAPIv1.NamespacesFromSame, nil)),
		)
		gw.Status.Listeners[0], gw.Status.Listeners[1] = gw.Status.Listeners[1], gw.Status.Listeners[0]
		ref := parentRef()
		ref.SectionName = ptr.To(gwAPIv1.SectionName("internal"))

		Expect(admitted(gw, ref, kafkaRoute(appNs), k8s.IsKafkaListener)).To(BeFalse())
	})

	It("checks only HTTP listeners for an HTTPRoute", func() {
		register(namespace(appNs, nil))
		gw := gatewayWith(
			httpListener(from(gwAPIv1.NamespacesFromSame, nil)),
			kafkaListener("kafka", from(gwAPIv1.NamespacesFromAll, nil)),
		)
		route := &gwAPIv1.HTTPRoute{ObjectMeta: metaV1.ObjectMeta{Name: "orders", Namespace: appNs}}

		Expect(admitted(gw, parentRef(), route, k8s.IsHTTPListener)).To(BeFalse())
	})

	Describe("IsAttachedKafkaRoute", func() {
		attachedTo := func(listener gwAPIv1.SectionName, ref gwAPIv1.ParentReference, status metaV1.ConditionStatus) bool {
			register(namespace(appNs, nil))
			open := kafkaListener("open", from(gwAPIv1.NamespacesFromAll, nil))
			closed := kafkaListener("closed", from(gwAPIv1.NamespacesFromSame, nil))
			gw := gatewayWith(open, closed)
			route := kafkaRoute(appNs)
			route.Spec.ParentRefs = []gwAPIv1.ParentReference{ref}
			route.Status.Parents = []gwAPIv1.RouteParentStatus{{
				ParentRef:  ref,
				Conditions: []metaV1.Condition{{Type: string(gwAPIv1.RouteConditionAccepted), Status: status}},
			}}
			index := k8s.FindListenerIndexBySectionNameInSpec(gw, listener)

			attached, err := k8s.IsAttachedKafkaRoute(ctx, gw, gw.Spec.Listeners[index], *route)

			ExpectWithOffset(1, err).ToNot(HaveOccurred())
			return attached
		}

		It("counts an accepted route", func() {
			Expect(attachedTo("open", parentRef(), metaV1.ConditionTrue)).To(BeTrue())
		})

		It("does not count a route its Gateway refused", func() {
			Expect(attachedTo("open", parentRef(), metaV1.ConditionFalse)).To(BeFalse())
		})

		It("does not count on a listener a route that another listener admitted", func() {
			Expect(attachedTo("closed", parentRef(), metaV1.ConditionTrue)).To(BeFalse())
		})
	})

	DescribeTable("ReferencesGateway",
		func(ref gwAPIv1.ParentReference, routeNs string, references bool) {
			gw := gatewayWith()

			Expect(k8s.ReferencesGateway(kafkaRoute(routeNs), []gwAPIv1.ParentReference{ref}, gw)).To(Equal(references))
		},
		Entry("the gateway in its namespace", gwAPIv1.ParentReference{
			Group: ptr.To(gwAPIv1.Group(gwAPIv1.GroupName)), Kind: ptr.To(gwAPIv1.Kind("Gateway")), Name: "gw",
			Namespace: ptr.To(gwAPIv1.Namespace(gatewayNs)),
		}, appNs, true),
		Entry("no namespace, from the gateway namespace", gwAPIv1.ParentReference{
			Group: ptr.To(gwAPIv1.Group(gwAPIv1.GroupName)), Kind: ptr.To(gwAPIv1.Kind("Gateway")), Name: "gw",
		}, gatewayNs, true),
		Entry("no namespace, from another namespace", gwAPIv1.ParentReference{
			Group: ptr.To(gwAPIv1.Group(gwAPIv1.GroupName)), Kind: ptr.To(gwAPIv1.Kind("Gateway")), Name: "gw",
		}, appNs, false),
		Entry("a gateway of that name in another namespace", gwAPIv1.ParentReference{
			Group: ptr.To(gwAPIv1.Group(gwAPIv1.GroupName)), Kind: ptr.To(gwAPIv1.Kind("Gateway")), Name: "gw",
			Namespace: ptr.To(gwAPIv1.Namespace(otherNs)),
		}, appNs, false),
	)

	It("refuses a section name no listener has", func() {
		register(namespace(appNs, nil))
		gw := gatewayWith(kafkaListener("kafka", from(gwAPIv1.NamespacesFromAll, nil)))
		ref := parentRef()
		ref.SectionName = ptr.To(gwAPIv1.SectionName("missing"))

		Expect(admitted(gw, ref, kafkaRoute(appNs), k8s.IsKafkaListener)).To(BeFalse())
	})

	Describe("IsGrantedReference from a KafkaRoute", func() {
		service := gwAPIv1.ObjectReference{Kind: "Service", Name: "kafka", Namespace: ptr.To(gwAPIv1.Namespace(otherNs))}

		grant := func(fromKind gwAPIv1.Kind) *gwAPIv1.ReferenceGrant {
			return &gwAPIv1.ReferenceGrant{
				ObjectMeta: metaV1.ObjectMeta{Name: "allow", Namespace: otherNs},
				Spec: gwAPIv1.ReferenceGrantSpec{
					From: []gwAPIv1.ReferenceGrantFrom{{Group: "gravitee.io", Kind: fromKind, Namespace: appNs}},
					To:   []gwAPIv1.ReferenceGrantTo{{Group: "", Kind: "Service"}},
				},
			}
		}

		It("needs no grant in its own namespace", func() {
			register()
			local := service
			local.Namespace = nil

			Expect(k8s.IsGrantedReference(ctx, kafkaRoute(appNs), local)).To(BeTrue())
		})

		It("is refused without a grant", func() {
			register()

			Expect(k8s.IsGrantedReference(ctx, kafkaRoute(appNs), service)).To(BeFalse())
		})

		It("is allowed by a grant from KafkaRoute", func() {
			register(grant("KafkaRoute"))

			Expect(k8s.IsGrantedReference(ctx, kafkaRoute(appNs), service)).To(BeTrue())
		})

		It("is refused by a grant from another kind", func() {
			register(grant("HTTPRoute"))

			Expect(k8s.IsGrantedReference(ctx, kafkaRoute(appNs), service)).To(BeFalse())
		})
	})
})
