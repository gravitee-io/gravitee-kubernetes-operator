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
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/gateway-api/httproute"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/client-go/tools/record"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

var _ = Describe("HTTPRoute naming a listener while the Gateway status is behind its spec", func() {
	const (
		accepted = "True Accepted"
		resolved = "True ResolvedRefs"
		noParent = "False NoMatchingParent"
	)

	type listeners = []gwAPIv1.Listener

	all := namespacesFrom(gwAPIv1.NamespacesFromAll)
	a := newHTTPListener("a", 80, "", all)
	b := newHTTPListener("b", 8080, "*.example.com", all)
	c := newHTTPListener("c", 80, "shop.other.com", all)
	secure := newHTTPListener("secure", 443, "", all)
	secure.Protocol = gwAPIv1.HTTPSProtocolType
	kafka := newKafkaListener("kafka", 9092, all)
	kafka.Hostname = ptr.To(gwAPIv1.Hostname("*.kafka.local"))

	gatewayWithStatusOf := func(status, spec listeners) *gwAPIv1.Gateway {
		gw := newGateway("gw", status...)
		gw.Spec.Listeners = spec
		return gw
	}

	onB := onSection(gatewayParent("gw"), "b")

	DescribeTable("reports the state of the listener it names",
		func(status, spec listeners, ref gwAPIv1.ParentReference, acceptedCondition, resolvedCondition string) {
			orders := newHTTPRoute(teamNs, "orders", ref)
			cli := newHTTPRouteClient(gatewayWithStatusOf(status, spec), orders)

			Expect(cli.reconciled(orders)).To(Equal(acceptedCondition))
			Expect(conditionOf(orders.Status.RouteStatus, 0, gwAPIv1.RouteConditionResolvedRefs)).
				To(Equal(resolvedCondition))
		},
		Entry("removed, it was the last one", listeners{a, b}, listeners{a}, onB, noParent, noParent),
		Entry("removed, it was the first one", listeners{b, a}, listeners{a}, onB, noParent, noParent),
		Entry("removed, the status being up to date", listeners{a}, listeners{a}, onB, noParent, noParent),
		Entry("kept, the one before it being removed", listeners{a, b}, listeners{b}, onB, accepted, resolved),
		Entry("moved, the ref having its port", listeners{a, b}, listeners{b, a}, onPort(onB, 8080), accepted, resolved),
		Entry("moved, the ref having the port of another one",
			listeners{a, b}, listeners{b, a}, onPort(onB, 80), noParent, noParent),
	)

	DescribeTable("is requeued, its status unchanged, until the Gateway status has the listener",
		func(status, spec listeners) {
			orders := newHTTPRoute(teamNs, "orders", onB)
			cli := newHTTPRouteClient(gatewayWithStatusOf(status, spec), orders)

			result, err := (&httproute.Reconciler{Recorder: &record.FakeRecorder{}}).
				Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(orders)})

			Expect(err).ToNot(HaveOccurred())
			Expect(result.RequeueAfter).ToNot(BeZero())
			Expect(cli.Get(context.Background(), client.ObjectKeyFromObject(orders), orders)).To(Succeed())
			Expect(orders.Status.Parents).To(BeEmpty())
		},
		Entry("added", listeners{a}, listeners{a, b}),
		Entry("put in place of another one", listeners{a, c}, listeners{a, b}),
	)

	DescribeTable("is served on the hostnames of the listener it names",
		func(status, spec listeners, ref gwAPIv1.ParentReference) {
			orders := newHTTPRoute(teamNs, "orders", ref)
			cli := newHTTPRouteClient(gatewayWithStatusOf(status, spec), orders)

			Expect(cli.reconciled(orders)).To(Equal(accepted))

			Expect(cli.apiOf(orders)).To(ContainSubstring(`"paths":[{"host":"api.example.com","path":"/shared/"}]`))
		},
		Entry("moved", listeners{c, b}, listeners{b, c}, onB),
		Entry("moved around a Kafka listener, without a section name",
			listeners{b, kafka}, listeners{kafka, b}, gatewayParent("gw")),
	)

	DescribeTable("redirects with the port and the protocol of the listener it names",
		func(status, spec listeners, ref gwAPIv1.ParentReference, port *gwAPIv1.PortNumber, location string) {
			orders := newHTTPRoute(teamNs, "orders", ref)
			orders.Spec.Rules[0].BackendRefs = nil
			orders.Spec.Rules[0].Filters = []gwAPIv1.HTTPRouteFilter{{
				Type: gwAPIv1.HTTPRouteFilterRequestRedirect,
				RequestRedirect: &gwAPIv1.HTTPRequestRedirectFilter{
					Hostname: ptr.To(gwAPIv1.PreciseHostname("new.example.com")), Port: port, StatusCode: ptr.To(302),
				},
			}}
			cli := newHTTPRouteClient(gatewayWithStatusOf(status, spec), orders)

			Expect(cli.reconciled(orders)).To(Equal(accepted))

			Expect(cli.apiOf(orders)).To(ContainSubstring(location))
		},
		Entry("the port being the one of the listener",
			listeners{a, b}, listeners{b, a}, onB, nil, "://new.example.com:8080{#request"),
		Entry("the port being the default one of HTTPS",
			listeners{a, secure}, listeners{secure, a}, onSection(gatewayParent("gw"), "secure"),
			ptr.To(gwAPIv1.PortNumber(443)), "://new.example.com{#request"),
	)

	Describe("with matchAcrossRoutes", func() {
		saved := env.Config

		BeforeEach(func() {
			env.Config.GatewayAPIMatchAcrossRoutes = true
		})

		AfterEach(func() {
			env.Config = saved
		})

		DescribeTable("does not serve the other route of a removed listener",
			func(status listeners) {
				orders := newHTTPRoute(teamNs, "orders", onSection(gatewayParent("gw"), "a"))
				reports := newHTTPRoute(otherTeamNs, "reports", onB)
				gw := newGateway("gw", a, b)
				cli := newHTTPRouteClient(gw, orders, reports)
				Expect(cli.reconciled(orders)).To(Equal(accepted))
				Expect(cli.reconciled(reports)).To(Equal(accepted))
				Expect(cli.mergedAPIs()).To(ContainElement(ContainSubstring("reports.team-b.svc")))

				cli.change(gw, func() { gw.Spec.Listeners = listeners{a} })
				gw.Status = gatewayWithStatusOf(status, nil).Status
				Expect(cli.Status().Update(context.Background(), gw)).To(Succeed())

				Expect(cli.reconciled(orders)).To(Equal(accepted))
				Expect(cli.mergedAPIs()).To(ConsistOf(And(
					ContainSubstring("orders.team-a.svc"), Not(ContainSubstring("reports")))))
			},
			Entry("before the Gateway status is updated", listeners{a, b}),
			Entry("after the Gateway status is updated", listeners{a}),
		)
	})
})

func onSection(ref gwAPIv1.ParentReference, name gwAPIv1.SectionName) gwAPIv1.ParentReference {
	ref.SectionName = ptr.To(name)
	return ref
}

// apiOf returns the spec of the ApiV4Definition generated for route, as JSON.
func (c httpRouteClient) apiOf(route *gwAPIv1.HTTPRoute) string {
	api := &v1alpha1.ApiV4Definition{}
	ExpectWithOffset(1, c.Get(context.Background(), client.ObjectKeyFromObject(route), api)).To(Succeed())
	return asJSON(api.Spec)
}
