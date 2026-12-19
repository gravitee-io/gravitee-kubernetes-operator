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

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

var _ = Describe("HTTPRoute parent reference", func() {
	var cli httpRouteClient

	all := namespacesFrom(gwAPIv1.NamespacesFromAll)
	same := namespacesFrom(gwAPIv1.NamespacesFromSame)
	missingSection := gatewayParent("missing")
	missingSection.SectionName = ptr.To(gwAPIv1.SectionName("http"))

	DescribeTable("naming a port is held to the policy of the listeners of that port",
		func(port gwAPIv1.PortNumber, expected string) {
			orders := newHTTPRoute(teamNs, "orders", onPort(gatewayParent("gw"), port))
			cli = newHTTPRouteClient(newGateway("gw",
				newHTTPListener("http", 80, "", all), newHTTPListener("private", 443, "", same)), orders)

			Expect(cli.reconciled(orders)).To(Equal(expected))
		},
		Entry("open to every namespace", gwAPIv1.PortNumber(80), "True Accepted"),
		Entry("closed to the namespace", gwAPIv1.PortNumber(443), "False NotAllowedByListeners"),
		Entry("absent from the Gateway", gwAPIv1.PortNumber(8080), "False NoMatchingParent"),
	)

	It("needs one listener that admits both the namespace and the hostname", func() {
		orders := newHTTPRoute(teamNs, "orders", gatewayParent("gw"))
		cli = newHTTPRouteClient(newGateway("gw",
			newHTTPListener("public", 80, "public.example.com", all),
			newHTTPListener("private", 80, "api.example.com", same)), orders)

		Expect(cli.reconciled(orders)).To(Equal("False NoMatchingListenerHostname"))
	})

	DescribeTable("reports the state of each parent when the Gateway of one does not exist",
		func(skipAPIDefinition, matchAcrossRoutes bool, refs ...gwAPIv1.ParentReference) {
			saved := env.Config
			DeferCleanup(func() { env.Config = saved })
			env.Config.GatewayAPISkipAPIDefinition = skipAPIDefinition
			env.Config.GatewayAPIMatchAcrossRoutes = matchAcrossRoutes
			orders := newHTTPRoute(teamNs, "orders", refs...)
			orders.Spec.Hostnames = nil
			cli = newHTTPRouteClient(newGateway("gw", newHTTPListener("http", 80, "", all)), orders)

			Expect(cli.reconcile(orders)).To(Succeed())

			Expect(cli.Get(context.Background(), client.ObjectKeyFromObject(orders), orders)).To(Succeed())
			for i, ref := range refs {
				expected := "True Accepted"
				if ref.Name == "missing" {
					expected = "False NoMatchingParent"
				}
				Expect(conditionOf(orders.Status.RouteStatus, i, gwAPIv1.RouteConditionAccepted)).To(Equal(expected))
			}
		},
		Entry("default, listed last", false, false, gatewayParent("gw"), gatewayParent("missing")),
		Entry("default, listed first with a section", false, false, missingSection, gatewayParent("gw")),
		Entry("default, the only one", false, false, gatewayParent("missing")),
		Entry("skipAPIDefinition, listed last", true, false, gatewayParent("gw"), gatewayParent("missing")),
		Entry("skipAPIDefinition, listed first with a section", true, false, missingSection, gatewayParent("gw")),
		Entry("skipAPIDefinition, the only one", true, false, gatewayParent("missing")),
		Entry("matchAcrossRoutes, listed last", false, true, gatewayParent("gw"), gatewayParent("missing")),
		Entry("matchAcrossRoutes, listed first with a section", false, true, missingSection, gatewayParent("gw")),
		Entry("matchAcrossRoutes, the only one", false, true, gatewayParent("missing")),
		Entry("both, listed last", true, true, gatewayParent("gw"), gatewayParent("missing")),
		Entry("both, listed first with a section", true, true, missingSection, gatewayParent("gw")),
		Entry("both, the only one", true, true, gatewayParent("missing")),
	)
})
