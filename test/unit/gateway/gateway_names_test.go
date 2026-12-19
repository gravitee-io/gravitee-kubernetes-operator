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

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/gateway"
	gatewayctrl "github.com/gravitee-io/gravitee-kubernetes-operator/controllers/gateway-api/gateway"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appV1 "k8s.io/api/apps/v1"
	autoscalingV2 "k8s.io/api/autoscaling/v2"
	coreV1 "k8s.io/api/core/v1"
	policyV1 "k8s.io/api/policy/v1"
	rbacV1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

var _ = Describe("GatewayResourceName", func() {
	DescribeTable("keeps a name that fits in a label",
		func(name string) {
			Expect(k8s.GatewayResourceName(name)).To(Equal(name))
		},
		Entry("short", "my-gateway"),
		Entry("with a dot", "my.gateway"),
		Entry("of 63 characters", strings.Repeat("a", 63)),
	)

	DescribeTable("cuts a longer name to a valid one, and keeps its own result",
		func(name string) {
			cut := k8s.GatewayResourceName(name)

			Expect(len(cut)).To(BeNumerically("<=", 63))
			Expect(validation.IsDNS1035Label(cut)).To(BeEmpty())
			Expect(k8s.GatewayResourceName(cut)).To(Equal(cut))
		},
		Entry("of 64 characters", strings.Repeat("a", 64)),
		Entry("of 253 characters", strings.Repeat("a", 253)),
		Entry("cut after a dash", strings.Repeat("a", 53)+"-"+strings.Repeat("b", 53)),
	)

	It("tells apart two names with the same first 63 characters", func() {
		start := strings.Repeat("a", 63)

		Expect(k8s.GatewayResourceName(start + "b")).NotTo(Equal(k8s.GatewayResourceName(start + "c")))
	})
})

var _ = Describe("A Gateway with a name of 253 characters", func() {
	ctx := context.Background()

	It("is programmed with object names and labels the API server accepts", func() {
		gw := deployedGateway(httpListener())
		gw.Name = strings.Repeat("a", 253)
		key := client.ObjectKeyFromObject(gw)
		params := testParams()
		params.Spec.Kubernetes = &gateway.KubernetesConfig{
			Autoscaling:         &gateway.Autoscaling{Enabled: true},
			PodDisruptionBudget: &gateway.PodDisruptionBudget{Enabled: true},
		}
		cli := registerReconcileClient(interceptor.Funcs{}, testClass(metaV1.ConditionTrue), params, gw)
		DeferCleanup(func() { k8s.RegisterClient(nil) })
		reconcile := func() {
			GinkgoHelper()
			r := &gatewayctrl.Reconciler{Recorder: record.NewFakeRecorder(100)}
			_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: key})
			Expect(err).NotTo(HaveOccurred())
		}

		reconcile()

		for _, list := range []client.ObjectList{
			&appV1.DeploymentList{}, &autoscalingV2.HorizontalPodAutoscalerList{}, &policyV1.PodDisruptionBudgetList{},
			&coreV1.ServiceList{}, &coreV1.ServiceAccountList{}, &coreV1.ConfigMapList{}, &coreV1.SecretList{},
			&rbacV1.RoleList{}, &rbacV1.RoleBindingList{}, &rbacV1.ClusterRoleList{}, &rbacV1.ClusterRoleBindingList{},
		} {
			Expect(cli.List(ctx, list)).To(Succeed())
			Expect(meta.LenList(list)).To(BeNumerically(">", 0), "%T", list)
			Expect(meta.EachListItem(list, func(item runtime.Object) error {
				obj, ok := item.(client.Object)
				Expect(ok).To(BeTrue())
				Expect(obj.GetName()).NotTo(ContainSubstring(gw.Name), "%T", item)
				for label, value := range obj.GetLabels() {
					Expect(validation.IsValidLabelValue(value)).To(BeEmpty(), "label %s of %T", label, item)
				}
				return nil
			})).To(Succeed())
		}

		name := k8s.GatewayResourceName(gw.Name)
		deployment := &appV1.Deployment{}
		Expect(cli.Get(ctx, client.ObjectKey{Namespace: gw.Namespace, Name: name}, deployment)).To(Succeed())
		Expect(deployment.Spec.Template.Spec.ServiceAccountName).To(Equal(name))
		for label, value := range deployment.Spec.Template.Labels {
			Expect(validation.IsValidLabelValue(value)).To(BeEmpty(), "pod label %s", label)
		}

		deployment.Status.ReadyReplicas = 1
		Expect(cli.Status().Update(ctx, deployment)).To(Succeed())
		reconcile()

		Expect(cli.Get(ctx, key, gw)).To(Succeed())
		Expect(meta.IsStatusConditionTrue(gw.Status.Conditions, string(gwAPIv1.GatewayConditionProgrammed))).To(BeTrue())
	})
})
