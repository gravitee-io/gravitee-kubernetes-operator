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
	coreV1 "k8s.io/api/core/v1"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

var _ = Describe("HTTPRoute ConfigMaps", func() {
	var (
		ctx   = context.Background()
		saved = env.Config
		cli   httpRouteClient
	)

	all := namespacesFrom(gwAPIv1.NamespacesFromAll)

	AfterEach(func() {
		env.Config = saved
	})

	labels := func() map[string]string {
		return map[string]string{"managed-by": "gravitee.io", "gio-type": "apidefinitions.gravitee.io"}
	}

	BeforeEach(func() {
		env.Config.GatewayAPISkipAPIDefinition = true
	})

	It("leaves a ConfigMap with the operator's labels and no owner unchanged", func() {
		orders := newHTTPRoute(teamNs, "orders", gatewayParent("gw"))
		cm := &coreV1.ConfigMap{
			ObjectMeta: metaV1.ObjectMeta{Name: "httproute-orders", Namespace: teamNs, Labels: labels()},
			Data:       map[string]string{"definition": "by hand"},
		}
		cli = newHTTPRouteClient(newGateway("gw", newHTTPListener("http", 80, "", all)), orders, cm)

		Expect(cli.reconcile(orders)).To(MatchError(ContainSubstring("not managed by the operator")))

		Expect(cli.Get(ctx, client.ObjectKeyFromObject(cm), cm)).To(Succeed())
		Expect(cm.Data).To(HaveKeyWithValue("definition", "by hand"))
	})

	It("rewrites a merged ConfigMap without owner, its routes being in other namespaces", func() {
		env.Config.GatewayAPIMatchAcrossRoutes = true
		orders := newHTTPRoute(teamNs, "orders", gatewayParent("gw"))
		cli = newHTTPRouteClient(newGateway("gw", newHTTPListener("http", 80, "", all)), orders)
		cli.reconciled(orders)
		list := &coreV1.ConfigMapList{}
		Expect(cli.List(ctx, list, client.InNamespace(infraNs))).To(Succeed())
		Expect(list.Items).To(HaveLen(1))
		Expect(list.Items[0].OwnerReferences).To(BeEmpty())

		cli.change(orders, func() { orders.Spec.Rules[0].Matches[0].Path.Value = ptr.To("/moved") })
		cli.reconciled(orders)

		Expect(cli.mergedConfigMaps()).To(ConsistOf(ContainSubstring("/moved")))
	})

	It("leaves a merged ConfigMap without the label of its Gateway unchanged", func() {
		env.Config.GatewayAPIMatchAcrossRoutes = true
		orders := newHTTPRoute(teamNs, "orders", gatewayParent("gw"))
		cli = newHTTPRouteClient(newGateway("gw", newHTTPListener("http", 80, "", all)), orders)
		cli.reconciled(orders)
		list := &coreV1.ConfigMapList{}
		Expect(cli.List(ctx, list, client.InNamespace(infraNs))).To(Succeed())
		cm := &list.Items[0]
		cli.change(cm, func() {
			cm.Labels = labels()
			cm.Data["definition"] = "by hand"
		})

		Expect(cli.reconcile(orders)).To(MatchError(ContainSubstring("not managed by the operator")))
		Expect(cli.mergedConfigMaps()).To(ConsistOf("by hand"))
	})
})

// mergedConfigMaps returns the gateway definitions of the ConfigMaps in the namespace of the Gateways.
func (c httpRouteClient) mergedConfigMaps() []string {
	list := &coreV1.ConfigMapList{}
	ExpectWithOffset(1, c.List(context.Background(), list, client.InNamespace(infraNs))).To(Succeed())
	specs := make([]string, len(list.Items))
	for i := range list.Items {
		specs[i] = list.Items[i].Data["definition"]
	}
	return specs
}
