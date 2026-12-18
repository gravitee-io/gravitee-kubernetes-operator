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
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

var _ = Describe("HTTPRoute parent reference", func() {
	var cli httpRouteClient

	all := namespacesFrom(gwAPIv1.NamespacesFromAll)
	same := namespacesFrom(gwAPIv1.NamespacesFromSame)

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
})
