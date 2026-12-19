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
	"strings"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	gatewayctrl "github.com/gravitee-io/gravitee-kubernetes-operator/controllers/gateway-api/gateway"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appV1 "k8s.io/api/apps/v1"
	coreV1 "k8s.io/api/core/v1"
	rbacV1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
	gwAPIv1beta1 "sigs.k8s.io/gateway-api/apis/v1beta1"
)

const (
	testClassName  = "gravitee"
	testParamsName = "gravitee-params"
)

func testClass(accepted metaV1.ConditionStatus) *gwAPIv1.GatewayClass {
	ns := gwAPIv1.Namespace(rbacGatewayNS)
	return &gwAPIv1.GatewayClass{
		ObjectMeta: metaV1.ObjectMeta{Name: testClassName},
		Spec: gwAPIv1.GatewayClassSpec{
			ControllerName: core.GraviteeGatewayClassController,
			ParametersRef: &gwAPIv1.ParametersReference{
				Group:     gwAPIv1.Group(v1alpha1.GroupVersion.Group),
				Kind:      "GatewayClassParameters",
				Name:      testParamsName,
				Namespace: &ns,
			},
		},
		Status: gwAPIv1.GatewayClassStatus{
			Conditions: []metaV1.Condition{
				{Type: string(gwAPIv1.GatewayClassConditionStatusAccepted), Status: accepted},
			},
		},
	}
}

func testParams() *v1alpha1.GatewayClassParameters {
	return &v1alpha1.GatewayClassParameters{
		ObjectMeta: metaV1.ObjectMeta{Name: testParamsName, Namespace: rbacGatewayNS},
	}
}

// deployedGateway returns a Gateway as the API server holds it before its first reconcile: without
// any status, the allowed routes and certificate refs of its listeners defaulted.
func deployedGateway(listeners ...gwAPIv1.Listener) *gwAPIv1.Gateway {
	gw := rbacGateway(listeners...).Object
	from := gwAPIv1.NamespacesFromSame
	group, kind := gwAPIv1.Group(""), gwAPIv1.Kind("Secret")
	for i := range gw.Spec.Listeners {
		l := &gw.Spec.Listeners[i]
		l.AllowedRoutes = &gwAPIv1.AllowedRoutes{Namespaces: &gwAPIv1.RouteNamespaces{From: &from}}
		if l.TLS == nil {
			continue
		}
		for j := range l.TLS.CertificateRefs {
			l.TLS.CertificateRefs[j].Group, l.TLS.CertificateRefs[j].Kind = &group, &kind
		}
	}
	gw.Spec.GatewayClassName = testClassName
	gw.Status = gwAPIv1.GatewayStatus{}
	return gw
}

func httpListener() gwAPIv1.Listener {
	return gwAPIv1.Listener{Name: "http", Protocol: gwAPIv1.HTTPProtocolType, Port: 80}
}

func certificate(name string) *coreV1.Secret {
	return certificateIn(rbacGatewayNS, name)
}

func certificateIn(namespace, name string) *coreV1.Secret {
	pem := []byte("-----BEGIN TEST-----\nAAAA\n-----END TEST-----\n")
	return &coreV1.Secret{
		ObjectMeta: metaV1.ObjectMeta{Name: name, Namespace: namespace},
		Data:       map[string][]byte{"tls.crt": pem, "tls.key": pem},
	}
}

var _ = Describe("Gateway reconciler", func() {
	var cli client.Client

	ctx := context.Background()
	key := client.ObjectKey{Namespace: rbacGatewayNS, Name: rbacGatewayName}
	clusterKey := client.ObjectKey{Name: k8s.GatewayClusterRBACPrefix + string(rbacGatewayUID)}
	legacyKey := client.ObjectKey{Name: rbacGatewayName}

	registerWith := func(funcs interceptor.Funcs, objects ...client.Object) {
		scheme := runtime.NewScheme()
		Expect(clientgoscheme.AddToScheme(scheme)).To(Succeed())
		Expect(gwAPIv1.Install(scheme)).To(Succeed())
		Expect(gwAPIv1beta1.Install(scheme)).To(Succeed())
		Expect(v1alpha1.AddToScheme(scheme)).To(Succeed())
		cli = fake.NewClientBuilder().WithScheme(scheme).WithObjects(objects...).
			WithStatusSubresource(&gwAPIv1.Gateway{}).WithInterceptorFuncs(funcs).Build()
		k8s.RegisterClient(cli)
	}

	register := func(objects ...client.Object) {
		registerWith(interceptor.Funcs{}, objects...)
	}

	AfterEach(func() {
		k8s.RegisterClient(nil)
	})

	reconcile := func() error {
		r := &gatewayctrl.Reconciler{Recorder: record.NewFakeRecorder(100)}
		_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: key})
		return err
	}

	exists := func(key client.ObjectKey, obj client.Object) bool {
		err := cli.Get(ctx, key, obj)
		Expect(client.IgnoreNotFound(err)).To(Succeed())
		return err == nil
	}

	expectClusterRBAC := func(key client.ObjectKey, expected bool) {
		GinkgoHelper()
		Expect(exists(key, &rbacV1.ClusterRole{})).To(Equal(expected), "ClusterRole "+key.Name)
		Expect(exists(key, &rbacV1.ClusterRoleBinding{})).To(Equal(expected), "ClusterRoleBinding "+key.Name)
	}

	condition := func(conditionType gwAPIv1.GatewayConditionType) *metaV1.Condition {
		gw := &gwAPIv1.Gateway{}
		Expect(cli.Get(ctx, key, gw)).To(Succeed())
		return meta.FindStatusCondition(gw.Status.Conditions, string(conditionType))
	}

	It("programs an accepted Gateway and deletes its cluster-wide objects with it", func() {
		register(testClass(metaV1.ConditionTrue), testParams(), deployedGateway(httpListener()))

		Expect(reconcile()).To(Succeed())

		Expect(condition(gwAPIv1.GatewayConditionAccepted).Status).To(Equal(metaV1.ConditionTrue))
		Expect(exists(key, &appV1.Deployment{})).To(BeTrue())
		expectClusterRBAC(clusterKey, true)

		Expect(cli.Delete(ctx, deployedGateway())).To(Succeed())
		Expect(reconcile()).To(Succeed())

		Expect(exists(key, &gwAPIv1.Gateway{})).To(BeFalse())
		expectClusterRBAC(clusterKey, false)
	})

	DescribeTable("reports RefNotPermitted for a certificate of another namespace without a grant when the Secret",
		func(secrets ...client.Object) {
			register(append(secrets, testClass(metaV1.ConditionTrue), testParams(),
				deployedGateway(tlsListener("https", certRef("cert", "elsewhere"))))...)

			Expect(reconcile()).To(Succeed())

			gw := &gwAPIv1.Gateway{}
			Expect(cli.Get(ctx, key, gw)).To(Succeed())
			Expect(gw.Status.Listeners).To(HaveLen(1))
			resolved := meta.FindStatusCondition(
				gw.Status.Listeners[0].Conditions, string(gwAPIv1.ListenerConditionResolvedRefs))
			Expect(resolved.Status).To(Equal(metaV1.ConditionFalse))
			Expect(resolved.Reason).To(Equal(string(gwAPIv1.ListenerReasonRefNotPermitted)))
			Expect(resolved.Message).NotTo(ContainSubstring("elsewhere/cert"))
		},
		Entry("is missing"),
		Entry("exists", certificateIn("elsewhere", "cert")),
		Entry("is malformed", &coreV1.Secret{ObjectMeta: metaV1.ObjectMeta{Name: "cert", Namespace: "elsewhere"}}),
	)

	It("leaves nothing cluster-wide behind when the first deployment never succeeds", func() {
		failed := errors.New("provided port is already allocated")
		registerWith(interceptor.Funcs{
			Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
				if _, ok := obj.(*coreV1.Service); ok {
					return failed
				}
				return c.Create(ctx, obj, opts...)
			},
		}, testClass(metaV1.ConditionTrue), testParams(), deployedGateway(httpListener()))

		Expect(reconcile()).To(MatchError(failed))
		expectClusterRBAC(clusterKey, true)

		Expect(cli.Delete(ctx, deployedGateway())).To(Succeed())
		Expect(reconcile()).To(Succeed())

		Expect(exists(key, &gwAPIv1.Gateway{})).To(BeFalse())
		expectClusterRBAC(clusterKey, false)
	})

	It("creates nothing cluster-wide when the finalizer cannot be saved", func() {
		failed := errors.New("unavailable")
		registerWith(interceptor.Funcs{
			Update: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.UpdateOption) error {
				if _, ok := obj.(*gwAPIv1.Gateway); ok {
					return failed
				}
				return c.Update(ctx, obj, opts...)
			},
		}, testClass(metaV1.ConditionTrue), testParams(), deployedGateway(httpListener()))

		Expect(reconcile()).To(MatchError(failed))

		expectClusterRBAC(clusterKey, false)
	})

	DescribeTable("finalizes a Gateway deleted after",
		func(deletedFirst client.Object) {
			register(testClass(metaV1.ConditionTrue), testParams(), deployedGateway(httpListener()))
			Expect(reconcile()).To(Succeed())

			Expect(cli.Delete(ctx, deletedFirst)).To(Succeed())
			Expect(cli.Delete(ctx, deployedGateway())).To(Succeed())
			Expect(reconcile()).To(Succeed())

			Expect(exists(key, &gwAPIv1.Gateway{})).To(BeFalse())
			expectClusterRBAC(clusterKey, false)
		},
		Entry("its class", testClass(metaV1.ConditionTrue)),
		Entry("its parameters", testParams()),
	)

	It("keeps the finalizer of a deleted Gateway until its cluster-wide objects are gone", func() {
		failed := errors.New("unavailable")
		registerWith(interceptor.Funcs{
			Delete: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.DeleteOption) error {
				if _, ok := obj.(*rbacV1.ClusterRoleBinding); ok {
					return failed
				}
				return c.Delete(ctx, obj, opts...)
			},
		}, testClass(metaV1.ConditionTrue), testParams(), deployedGateway(httpListener()))
		Expect(reconcile()).To(Succeed())

		Expect(cli.Delete(ctx, deployedGateway())).To(Succeed())
		Expect(reconcile()).To(MatchError(failed))

		gw := &gwAPIv1.Gateway{}
		Expect(cli.Get(ctx, key, gw)).To(Succeed())
		Expect(gw.Finalizers).To(ContainElement(core.GatewayFinalizer))
	})

	It("leaves a deleted Gateway without its finalizer alone, and the objects named after it", func() {
		gw := deployedGateway(httpListener())
		gw.Finalizers = []string{"example.com/other"}
		register(testClass(metaV1.ConditionTrue), testParams(), gw,
			legacyClusterRole(rbacGatewayUID), legacyClusterRoleBinding(rbacGatewayUID))
		Expect(cli.Delete(ctx, deployedGateway())).To(Succeed())

		Expect(reconcile()).To(Succeed())

		left := &gwAPIv1.Gateway{}
		Expect(cli.Get(ctx, key, left)).To(Succeed())
		Expect(left.Finalizers).To(Equal([]string{"example.com/other"}))
		expectClusterRBAC(legacyKey, true)
	})

	It("reports a Role it did not create as Programmed=False, without an error", func() {
		foreign := &rbacV1.Role{ObjectMeta: metaV1.ObjectMeta{Name: rbacGatewayName, Namespace: rbacGatewayNS}}
		register(testClass(metaV1.ConditionTrue), testParams(), deployedGateway(httpListener()), foreign)

		Expect(reconcile()).To(Succeed())

		programmed := condition(gwAPIv1.GatewayConditionProgrammed)
		Expect(programmed.Status).To(Equal(metaV1.ConditionFalse))
		Expect(programmed.Reason).To(Equal(string(gwAPIv1.GatewayReasonInvalid)))
		Expect(exists(key, &appV1.Deployment{})).To(BeFalse())
	})

	Describe("with the cluster-wide objects of an older version", func() {
		legacy := func(objects ...client.Object) []client.Object {
			return append(objects, legacyClusterRole(rbacGatewayUID), legacyClusterRoleBinding(rbacGatewayUID))
		}

		DescribeTable("replaces them by the ConfigMap ones when",
			func(objects func() []client.Object) {
				register(legacy(objects()...)...)

				Expect(reconcile()).To(Succeed())

				expectClusterRBAC(legacyKey, false)
				expectClusterRBAC(clusterKey, true)
				Expect(exists(key, &rbacV1.Role{})).To(BeFalse())
			},
			Entry("the Gateway is not accepted", func() []client.Object {
				return []client.Object{
					testClass(metaV1.ConditionTrue), testParams(),
					deployedGateway(tlsListener("https", certRef("missing"))),
				}
			}),
			Entry("the GatewayClass is not accepted", func() []client.Object {
				return []client.Object{testClass(metaV1.ConditionFalse), testParams(), deployedGateway(httpListener())}
			}),
			Entry("the parameters of the GatewayClass are missing", func() []client.Object {
				return []client.Object{testClass(metaV1.ConditionTrue), deployedGateway(httpListener())}
			}),
		)

		It("keeps them while the ConfigMap ClusterRole is refused", func() {
			foreign := &rbacV1.ClusterRole{ObjectMeta: metaV1.ObjectMeta{Name: clusterKey.Name}}
			register(legacy(testClass(metaV1.ConditionFalse), testParams(), deployedGateway(httpListener()), foreign)...)

			Expect(reconcile()).To(Succeed())

			expectClusterRBAC(legacyKey, true)
		})

		It("removes a ClusterRole left without its binding, and grants nothing", func() {
			register(testClass(metaV1.ConditionFalse), testParams(), deployedGateway(httpListener()),
				legacyClusterRole(rbacGatewayUID))

			Expect(reconcile()).To(Succeed())

			expectClusterRBAC(legacyKey, false)
			expectClusterRBAC(clusterKey, false)
		})

		It("leaves them alone when another controller handles the class", func() {
			class := testClass(metaV1.ConditionTrue)
			class.Spec.ControllerName = "example.com/other"
			register(legacy(class, testParams(), deployedGateway(httpListener()))...)

			Expect(reconcile()).To(Succeed())

			expectClusterRBAC(legacyKey, true)
		})
	})

	It("grants nothing cluster-wide to a Gateway that is not accepted and was never deployed", func() {
		register(testClass(metaV1.ConditionTrue), testParams(), deployedGateway(tlsListener("https", certRef("missing"))))

		Expect(reconcile()).To(Succeed())

		Expect(condition(gwAPIv1.GatewayConditionAccepted).Status).To(Equal(metaV1.ConditionFalse))
		expectClusterRBAC(clusterKey, false)
	})

	It("mounts no certificate when only one listener of the port is accepted", func() {
		first, second := gwAPIv1.Hostname("a.example.com"), gwAPIv1.Hostname("b.example.com")
		a, b := tlsListener("a", certRef("cert-a")), tlsListener("b", certRef("missing"))
		a.Hostname, b.Hostname = &first, &second
		register(testClass(metaV1.ConditionTrue), testParams(), certificate("cert-a"), deployedGateway(a, b))

		Expect(reconcile()).To(Succeed())

		deployment := &appV1.Deployment{}
		Expect(cli.Get(ctx, key, deployment)).To(Succeed())
		for _, v := range deployment.Spec.Template.Spec.Volumes {
			Expect(v.Name).NotTo(HavePrefix("tls-"))
		}
	})

	It("gives the pod no access to the Secret of a listener that is not accepted, until it is", func() {
		password := &coreV1.Secret{
			ObjectMeta: metaV1.ObjectMeta{Name: "db-password", Namespace: rbacGatewayNS},
			Data:       map[string][]byte{"password": []byte("x")},
		}
		host := func(l gwAPIv1.Listener, name gwAPIv1.Hostname) gwAPIv1.Listener {
			l.Hostname = &name
			return l
		}
		register(testClass(metaV1.ConditionTrue), testParams(), certificate("cert-a"), certificate("cert-b"), password,
			deployedGateway(
				host(tlsListener("a", certRef("cert-a")), "a.example.com"),
				host(tlsListener("b", certRef("cert-b")), "b.example.com"),
				host(tlsListener("c", certRef("db-password")), "c.example.com"),
			))

		granted := func() []string {
			role := &rbacV1.Role{}
			Expect(cli.Get(ctx, key, role)).To(Succeed())
			return role.Rules[0].ResourceNames
		}
		// tlsVolumesAndMounts returns the names of the TLS volumes of the pod and of their mounts.
		tlsVolumesAndMounts := func() ([]string, []string) {
			deployment := &appV1.Deployment{}
			Expect(cli.Get(ctx, key, deployment)).To(Succeed())
			var volumes, mounts []string
			for _, v := range deployment.Spec.Template.Spec.Volumes {
				if strings.HasPrefix(v.Name, "tls-") {
					volumes = append(volumes, v.Name+"="+v.Secret.SecretName)
				}
			}
			for _, m := range deployment.Spec.Template.Spec.Containers[0].VolumeMounts {
				if strings.HasPrefix(m.Name, "tls-") {
					mounts = append(mounts, m.Name)
				}
			}
			return volumes, mounts
		}

		Expect(reconcile()).To(Succeed())
		Expect(granted()).To(Equal([]string{"cert-a", "cert-b"}))
		volumes, mounts := tlsVolumesAndMounts()
		Expect(volumes).To(ConsistOf("tls-a=cert-a", "tls-b=cert-b"))
		Expect(mounts).To(ConsistOf("tls-a", "tls-b"))

		password.Data = certificate("db-password").Data
		Expect(cli.Update(ctx, password)).To(Succeed())
		Expect(reconcile()).To(Succeed())
		Expect(granted()).To(ContainElement("db-password"))
		volumes, mounts = tlsVolumesAndMounts()
		Expect(volumes).To(ContainElement("tls-c=db-password"))
		Expect(mounts).To(ContainElement("tls-c"))
	})
})
