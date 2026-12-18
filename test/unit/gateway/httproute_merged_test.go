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
	"strings"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

var _ = Describe("HTTPRoute with matchAcrossRoutes", func() {
	var (
		saved = env.Config
		cli   httpRouteClient
	)

	all := namespacesFrom(gwAPIv1.NamespacesFromAll)
	exceptTeamB := namespacesFrom(gwAPIv1.NamespacesFromSelector)
	exceptTeamB.Selector = &metaV1.LabelSelector{MatchExpressions: []metaV1.LabelSelectorRequirement{
		{Key: "team", Operator: metaV1.LabelSelectorOpNotIn, Values: []string{"b"}},
	}}

	AfterEach(func() {
		env.Config = saved
	})

	for _, mode := range []struct {
		name              string
		skipAPIDefinition bool
		merged            func(httpRouteClient) []string
	}{
		{"one ApiV4Definition", false, httpRouteClient.mergedAPIs},
		{"one ConfigMap", true, httpRouteClient.mergedConfigMaps},
	} {
		Describe("into "+mode.name, func() {
			BeforeEach(func() {
				env.Config.GatewayAPIMatchAcrossRoutes = true
				env.Config.GatewayAPISkipAPIDefinition = mode.skipAPIDefinition
			})

			It("merges the accepted routes", func() {
				orders := newHTTPRoute(teamNs, "orders", gatewayParent("gw"))
				reports := newHTTPRoute(otherTeamNs, "reports", gatewayParent("gw"))
				cli = newHTTPRouteClient(newGateway("gw", newHTTPListener("http", 80, "", all)), orders, reports)

				cli.reconciled(orders)
				cli.reconciled(reports)

				Expect(mode.merged(cli)).To(ConsistOf(And(
					ContainSubstring("orders.team-a.svc"), ContainSubstring("reports.team-b.svc"))))
			})

			It("leaves a refused route out, whichever route is reconciled last", func() {
				orders := newHTTPRoute(teamNs, "orders", gatewayParent("gw"))
				reports := newHTTPRoute(otherTeamNs, "reports", gatewayParent("gw"))
				cli = newHTTPRouteClient(newGateway("gw", newHTTPListener("http", 80, "", exceptTeamB)), orders, reports)

				for range 2 {
					Expect(cli.reconciled(orders)).To(Equal("True Accepted"))
					Expect(cli.reconciled(reports)).To(Equal("False NotAllowedByListeners"))

					Expect(mode.merged(cli)).To(ConsistOf(And(
						ContainSubstring("orders.team-a.svc"), Not(ContainSubstring("reports")))))
				}
			})

			It("removes a route that is no longer accepted", func() {
				orders := newHTTPRoute(teamNs, "orders", gatewayParent("gw"))
				reports := newHTTPRoute(otherTeamNs, "reports", gatewayParent("gw"))
				gw := newGateway("gw", newHTTPListener("http", 80, "", all))
				cli = newHTTPRouteClient(gw, orders, reports)
				cli.reconciled(orders)
				cli.reconciled(reports)

				cli.change(gw, func() { gw.Spec.Listeners[0].AllowedRoutes.Namespaces = exceptTeamB })
				cli.reconciled(reports)

				Expect(mode.merged(cli)).To(ConsistOf(And(
					ContainSubstring("orders.team-a.svc"), Not(ContainSubstring("reports")))))
			})

			It("deletes the merged output of the only route when it is refused", func() {
				reports := newHTTPRoute(otherTeamNs, "reports", gatewayParent("gw"))
				gw := newGateway("gw", newHTTPListener("http", 80, "", all))
				cli = newHTTPRouteClient(gw, reports)
				cli.reconciled(reports)
				Expect(mode.merged(cli)).To(HaveLen(1))

				cli.change(gw, func() { gw.Spec.Listeners[0].AllowedRoutes.Namespaces = exceptTeamB })
				cli.reconciled(reports)

				Expect(mode.merged(cli)).To(BeEmpty())
			})

			It("serves a route only on the Gateway that accepts it", func() {
				orders := newHTTPRoute(teamNs, "orders", gatewayParent("open"), gatewayParent("restricted"))
				reports := newHTTPRoute(otherTeamNs, "reports", gatewayParent("open"), gatewayParent("restricted"))
				cli = newHTTPRouteClient(
					newGateway("open", newHTTPListener("http", 80, "", all)),
					newGateway("restricted", newHTTPListener("http", 80, "", exceptTeamB)),
					orders, reports,
				)

				cli.reconciled(orders)
				cli.reconciled(reports)

				for _, spec := range mode.merged(cli) {
					if strings.Contains(spec, "infra/restricted") {
						Expect(spec).ToNot(ContainSubstring("reports"))
						Expect(spec).ToNot(ContainSubstring("infra/open"))
					} else {
						Expect(spec).To(ContainSubstring("infra/open"))
					}
				}
				Expect(mode.merged(cli)).To(HaveLen(2))
			})
		})
	}
})

// mergedAPIs returns the specs of the ApiV4Definitions in the namespace of the Gateways, as JSON.
func (c httpRouteClient) mergedAPIs() []string {
	list := &v1alpha1.ApiV4DefinitionList{}
	ExpectWithOffset(1, c.List(context.Background(), list, client.InNamespace(infraNs))).To(Succeed())
	specs := make([]string, len(list.Items))
	for i := range list.Items {
		specs[i] = asJSON(list.Items[i].Spec)
	}
	return specs
}
