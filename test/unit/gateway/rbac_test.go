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
	"fmt"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/gateway"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	rbacV1 "k8s.io/api/rbac/v1"
	kErrors "k8s.io/apimachinery/pkg/api/errors"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

const (
	rbacGatewayNS   = "gateways"
	rbacGatewayName = "my-gateway"
	rbacGatewayUID  = types.UID("6f1c2b3a-0000-4000-8000-000000000001")
	earlierUID      = types.UID("6f1c2b3a-0000-4000-8000-0000000000ff")
)

func rbacGateway(listeners ...gwAPIv1.Listener) *gateway.Gateway {
	gw := &gwAPIv1.Gateway{
		TypeMeta: metaV1.TypeMeta{Kind: "Gateway", APIVersion: gwAPIv1.GroupVersion.String()},
		ObjectMeta: metaV1.ObjectMeta{
			Name:      rbacGatewayName,
			Namespace: rbacGatewayNS,
			UID:       rbacGatewayUID,
		},
		Spec: gwAPIv1.GatewaySpec{Listeners: listeners},
	}
	for _, l := range listeners {
		gw.Status.Listeners = append(gw.Status.Listeners, listenerStatus(l.Name, metaV1.ConditionTrue))
	}
	return gateway.WrapGateway(gw)
}

func listenerStatus(name gwAPIv1.SectionName, accepted metaV1.ConditionStatus) gwAPIv1.ListenerStatus {
	return gwAPIv1.ListenerStatus{
		Name: name,
		Conditions: []metaV1.Condition{
			{Type: string(gwAPIv1.ListenerConditionAccepted), Status: accepted},
		},
	}
}

func tlsListener(name string, refs ...gwAPIv1.SecretObjectReference) gwAPIv1.Listener {
	return gwAPIv1.Listener{
		Name:     gwAPIv1.SectionName(name),
		Protocol: gwAPIv1.HTTPSProtocolType,
		Port:     443,
		TLS:      &gwAPIv1.ListenerTLSConfig{CertificateRefs: refs},
	}
}

func certRef(name string, namespace ...string) gwAPIv1.SecretObjectReference {
	ref := gwAPIv1.SecretObjectReference{Name: gwAPIv1.ObjectName(name)}
	if len(namespace) > 0 {
		ns := gwAPIv1.Namespace(namespace[0])
		ref.Namespace = &ns
	}
	return ref
}

func legacyOwner(uid types.UID) []metaV1.OwnerReference {
	return []metaV1.OwnerReference{{
		APIVersion: gwAPIv1.GroupVersion.String(), Kind: "Gateway", Name: rbacGatewayName, UID: uid,
	}}
}

// legacyClusterRole and legacyClusterRoleBinding are the objects older versions created for a
// Gateway: named after it, owned by it, reading every ConfigMap and Secret.
func legacyClusterRole(uid types.UID) *rbacV1.ClusterRole {
	return &rbacV1.ClusterRole{
		ObjectMeta: metaV1.ObjectMeta{Name: rbacGatewayName, OwnerReferences: legacyOwner(uid)},
		Rules: []rbacV1.PolicyRule{{
			APIGroups: []string{""}, Verbs: []string{"get", "list", "watch"}, Resources: []string{"configmaps", "secrets"},
		}},
	}
}

func legacyClusterRoleBinding(uid types.UID) *rbacV1.ClusterRoleBinding {
	return &rbacV1.ClusterRoleBinding{
		ObjectMeta: metaV1.ObjectMeta{Name: rbacGatewayName, OwnerReferences: legacyOwner(uid)},
		Subjects: []rbacV1.Subject{{
			Kind: rbacV1.ServiceAccountKind, Name: rbacGatewayName, Namespace: rbacGatewayNS,
		}},
		RoleRef: rbacV1.RoleRef{APIGroup: rbacV1.GroupName, Kind: "ClusterRole", Name: rbacGatewayName},
	}
}

func roleRef(obj client.Object) rbacV1.RoleRef {
	switch o := obj.(type) {
	case *rbacV1.RoleBinding:
		return o.RoleRef
	case *rbacV1.ClusterRoleBinding:
		return o.RoleRef
	default:
		return rbacV1.RoleRef{}
	}
}

var _ = Describe("Gateway RBAC", func() {
	ctx := context.Background()

	Describe("GatewaySecretsRole", func() {
		It("grants the certificate Secrets of the TLS listeners, sorted and de-duplicated", func() {
			gw := rbacGateway(
				tlsListener("b", certRef("cert-b")),
				tlsListener("a", certRef("cert-a", rbacGatewayNS), certRef("ignored")),
				tlsListener("c", certRef("cert-b")),
				tlsListener("other-ns", certRef("cert-x", "elsewhere")),
				gwAPIv1.Listener{Name: "http", Protocol: gwAPIv1.HTTPProtocolType, Port: 80},
			)

			role := k8s.GatewaySecretsRole(gw)

			Expect(role.Namespace).To(Equal(rbacGatewayNS))
			Expect(role.Name).To(Equal(rbacGatewayName))
			Expect(role.Rules).To(Equal([]rbacV1.PolicyRule{{
				APIGroups:     []string{""},
				Resources:     []string{"secrets"},
				ResourceNames: []string{"cert-a", "cert-b"},
				Verbs:         []string{"get", "list", "watch"},
			}}))
			Expect(k8s.IsGatewayDependent(gw, role)).To(BeTrue())
		})

		It("leaves out the Secret of a listener that is not accepted", func() {
			gw := rbacGateway(tlsListener("a", certRef("cert-a")), tlsListener("b", certRef("db-password")))
			gw.Object.Status.Listeners[1] = listenerStatus("b", metaV1.ConditionFalse)

			Expect(k8s.GatewaySecretsRole(gw).Rules[0].ResourceNames).To(Equal([]string{"cert-a"}))
		})

		It("has no rule when the listeners have no status yet", func() {
			gw := rbacGateway(tlsListener("a", certRef("cert-a")))
			gw.Object.Status.Listeners = nil

			Expect(k8s.GatewaySecretsRole(gw).Rules).To(BeEmpty())
		})

		It("has no rule when the Gateway has no TLS listener", func() {
			gw := rbacGateway(
				gwAPIv1.Listener{Name: "http", Protocol: gwAPIv1.HTTPProtocolType, Port: 80},
				tlsListener("other-ns", certRef("cert-x", "elsewhere")),
			)

			Expect(k8s.GatewaySecretsRole(gw).Rules).To(BeEmpty())
		})
	})

	It("binds the Gateway service account to its Role", func() {
		binding := k8s.GatewaySecretsRoleBinding(rbacGateway())

		Expect(binding.Namespace).To(Equal(rbacGatewayNS))
		Expect(binding.Subjects).To(Equal([]rbacV1.Subject{{
			Kind: rbacV1.ServiceAccountKind, Name: rbacGatewayName, Namespace: rbacGatewayNS,
		}}))
		Expect(binding.RoleRef).To(Equal(rbacV1.RoleRef{
			APIGroup: rbacV1.GroupName, Kind: "Role", Name: rbacGatewayName,
		}))
	})

	It("names the ClusterRole after the Gateway UID and grants ConfigMaps only", func() {
		gw := rbacGateway(tlsListener("a", certRef("cert-a")))

		role := k8s.GatewayConfigMapsClusterRole(gw)
		binding := k8s.GatewayConfigMapsClusterRoleBinding(gw)

		name := "gko-gateway-" + string(rbacGatewayUID)
		Expect(role.Name).To(Equal(name))
		Expect(role.Labels).To(Equal(map[string]string{
			k8s.GatewayNamespaceLabelKey: rbacGatewayNS,
			k8s.GatewayNameLabelKey:      rbacGatewayName,
		}))
		Expect(role.Rules).To(Equal([]rbacV1.PolicyRule{{
			APIGroups: []string{""},
			Resources: []string{"configmaps"},
			Verbs:     []string{"get", "list", "watch"},
		}}))
		Expect(binding.Name).To(Equal(name))
		Expect(binding.RoleRef).To(Equal(rbacV1.RoleRef{
			APIGroup: rbacV1.GroupName, Kind: "ClusterRole", Name: name,
		}))
		Expect(binding.Subjects).To(ConsistOf(rbacV1.Subject{
			Kind: rbacV1.ServiceAccountKind, Name: rbacGatewayName, Namespace: rbacGatewayNS,
		}))
	})

	Describe("with a cluster", func() {
		var cli client.Client

		// registerWith registers a fake client holding objects, its calls going through funcs.
		registerWith := func(funcs interceptor.Funcs, objects ...client.Object) {
			scheme := runtime.NewScheme()
			Expect(rbacV1.AddToScheme(scheme)).To(Succeed())
			cli = fake.NewClientBuilder().WithScheme(scheme).WithObjects(objects...).WithInterceptorFuncs(funcs).Build()
			k8s.RegisterClient(cli)
		}

		register := func(objects ...client.Object) {
			registerWith(interceptor.Funcs{}, objects...)
		}

		AfterEach(func() {
			k8s.RegisterClient(nil)
		})

		// registerWithImmutableRoleRef registers a client that refuses an update changing a binding's
		// roleRef, as the API server does.
		registerWithImmutableRoleRef := func(objects ...client.Object) {
			registerWith(interceptor.Funcs{
				Update: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.UpdateOption) error {
					current, ok := obj.DeepCopyObject().(client.Object)
					Expect(ok).To(BeTrue())
					if err := c.Get(ctx, client.ObjectKeyFromObject(obj), current); err != nil {
						return err
					}
					if roleRef(current) != roleRef(obj) {
						return kErrors.NewInvalid(obj.GetObjectKind().GroupVersionKind().GroupKind(), obj.GetName(), nil)
					}
					return c.Update(ctx, obj, opts...)
				},
			}, objects...)
		}

		It("creates the Role, the ClusterRole and their bindings", func() {
			register()
			gw := rbacGateway(tlsListener("a", certRef("cert-a")))

			Expect(k8s.DeployGatewayRBAC(ctx, gw)).To(Succeed())

			role := &rbacV1.Role{}
			Expect(cli.Get(ctx, client.ObjectKey{Namespace: rbacGatewayNS, Name: rbacGatewayName}, role)).To(Succeed())
			Expect(role.Rules[0].ResourceNames).To(Equal([]string{"cert-a"}))
			Expect(cli.Get(ctx, client.ObjectKey{Namespace: rbacGatewayNS, Name: rbacGatewayName},
				&rbacV1.RoleBinding{})).To(Succeed())
			name := k8s.GatewayClusterRBACName(gw)
			Expect(cli.Get(ctx, client.ObjectKey{Name: name}, &rbacV1.ClusterRole{})).To(Succeed())
			Expect(cli.Get(ctx, client.ObjectKey{Name: name}, &rbacV1.ClusterRoleBinding{})).To(Succeed())
		})

		It("writes the same objects again on a second deploy", func() {
			register()
			gw := rbacGateway(tlsListener("a", certRef("cert-a")))

			Expect(k8s.DeployGatewayRBAC(ctx, gw)).To(Succeed())
			Expect(k8s.DeployGatewayRBAC(ctx, gw)).To(Succeed())

			role := &rbacV1.ClusterRole{}
			Expect(cli.Get(ctx, client.ObjectKey{Name: k8s.GatewayClusterRBACName(gw)}, role)).To(Succeed())
			Expect(role.Rules).To(Equal(k8s.GatewayConfigMapsClusterRole(gw).Rules))
		})

		It("updates a ClusterRole created for the Gateway", func() {
			gw := rbacGateway()
			stale := k8s.GatewayConfigMapsClusterRole(gw)
			stale.Rules[0].Resources = []string{"configmaps", "secrets"}
			register(stale)

			Expect(k8s.CreateOrUpdateGatewayRBAC(ctx, gw, k8s.GatewayConfigMapsClusterRole(gw))).To(Succeed())

			role := &rbacV1.ClusterRole{}
			Expect(cli.Get(ctx, client.ObjectKeyFromObject(stale), role)).To(Succeed())
			Expect(role.Rules[0].Resources).To(Equal([]string{"configmaps"}))
		})

		It("refuses a ClusterRole with the Gateway's UID name labelled for another namespace", func() {
			gw := rbacGateway()
			foreign := k8s.GatewayConfigMapsClusterRole(gw)
			foreign.Labels[k8s.GatewayNamespaceLabelKey] = "elsewhere"
			register(foreign)

			err := k8s.CreateOrUpdateGatewayRBAC(ctx, gw, k8s.GatewayConfigMapsClusterRole(gw))

			Expect(err).To(MatchError(k8s.ErrGatewayRBACConflict))
		})

		It("removes the legacy ClusterRole only after the new objects are written", func() {
			gw := rbacGateway()
			var calls []string
			record := func(verb string, obj client.Object) {
				calls = append(calls, verb+" "+obj.GetName())
			}
			registerWith(interceptor.Funcs{
				Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
					record("create", obj)
					return c.Create(ctx, obj, opts...)
				},
				Delete: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.DeleteOption) error {
					record("delete", obj)
					return c.Delete(ctx, obj, opts...)
				},
			}, legacyClusterRole(rbacGatewayUID))

			Expect(k8s.DeployGatewayRBAC(ctx, gw)).To(Succeed())

			Expect(calls).To(Equal([]string{
				"create " + rbacGatewayName,
				"create " + rbacGatewayName,
				"create " + k8s.GatewayClusterRBACName(gw),
				"create " + k8s.GatewayClusterRBACName(gw),
				"delete " + rbacGatewayName,
			}))
		})

		It("does not bind the service account to a Role it did not create", func() {
			gw := rbacGateway()
			foreign := &rbacV1.Role{ObjectMeta: metaV1.ObjectMeta{Name: rbacGatewayName, Namespace: rbacGatewayNS}}
			register(foreign, k8s.GatewaySecretsRoleBinding(gw), legacyClusterRole(rbacGatewayUID))

			Expect(k8s.DeployGatewayRBAC(ctx, gw)).To(MatchError(k8s.ErrGatewayRBACConflict))

			key := client.ObjectKey{Namespace: rbacGatewayNS, Name: rbacGatewayName}
			Expect(kErrors.IsNotFound(cli.Get(ctx, key, &rbacV1.RoleBinding{}))).To(BeTrue())
			Expect(cli.Get(ctx, client.ObjectKey{Name: k8s.GatewayClusterRBACName(gw)},
				&rbacV1.ClusterRoleBinding{})).To(Succeed())
			Expect(kErrors.IsNotFound(cli.Get(ctx, client.ObjectKey{Name: rbacGatewayName}, &rbacV1.ClusterRole{}))).To(BeTrue())
		})

		It("leaves a RoleBinding it did not create when the Role is refused", func() {
			gw := rbacGateway()
			foreign := &rbacV1.Role{ObjectMeta: metaV1.ObjectMeta{Name: rbacGatewayName, Namespace: rbacGatewayNS}}
			foreignBinding := &rbacV1.RoleBinding{ObjectMeta: metaV1.ObjectMeta{Name: rbacGatewayName, Namespace: rbacGatewayNS}}
			register(foreign, foreignBinding)

			Expect(k8s.DeployGatewayRBAC(ctx, gw)).To(MatchError(k8s.ErrGatewayRBACConflict))

			Expect(cli.Get(ctx, client.ObjectKeyFromObject(foreignBinding), &rbacV1.RoleBinding{})).To(Succeed())
		})

		It("writes the Role pair and keeps the legacy objects when the ClusterRole is refused", func() {
			gw := rbacGateway(tlsListener("a", certRef("cert-a")))
			foreign := &rbacV1.ClusterRole{ObjectMeta: metaV1.ObjectMeta{Name: k8s.GatewayClusterRBACName(gw)}}
			register(foreign, legacyClusterRole(rbacGatewayUID), legacyClusterRoleBinding(rbacGatewayUID))

			err := k8s.DeployGatewayRBAC(ctx, gw)

			Expect(err).To(MatchError(k8s.ErrGatewayRBACConflict))
			Expect(err).To(MatchError(ContainSubstring("ClusterRole " + k8s.GatewayClusterRBACName(gw) + " already exists")))
			key := client.ObjectKey{Namespace: rbacGatewayNS, Name: rbacGatewayName}
			Expect(cli.Get(ctx, key, &rbacV1.Role{})).To(Succeed())
			Expect(cli.Get(ctx, key, &rbacV1.RoleBinding{})).To(Succeed())
			Expect(kErrors.IsNotFound(cli.Get(ctx, client.ObjectKey{Name: k8s.GatewayClusterRBACName(gw)},
				&rbacV1.ClusterRoleBinding{}))).To(BeTrue())
			Expect(cli.Get(ctx, client.ObjectKey{Name: rbacGatewayName}, &rbacV1.ClusterRole{})).To(Succeed())
			Expect(cli.Get(ctx, client.ObjectKey{Name: rbacGatewayName}, &rbacV1.ClusterRoleBinding{})).To(Succeed())
		})

		It("removes the legacy objects of an earlier Gateway with the same name", func() {
			register(legacyClusterRole(earlierUID), legacyClusterRoleBinding(earlierUID))

			Expect(k8s.DeployGatewayRBAC(ctx, rbacGateway())).To(Succeed())

			Expect(kErrors.IsNotFound(cli.Get(ctx, client.ObjectKey{Name: rbacGatewayName}, &rbacV1.ClusterRole{}))).To(BeTrue())
			Expect(kErrors.IsNotFound(
				cli.Get(ctx, client.ObjectKey{Name: rbacGatewayName}, &rbacV1.ClusterRoleBinding{}),
			)).To(BeTrue())
		})

		DescribeTable("leaves a binding of an earlier Gateway with the same name unchanged when",
			func(change func(*rbacV1.ClusterRoleBinding), roleKept bool) {
				binding := legacyClusterRoleBinding(earlierUID)
				change(binding)
				register(legacyClusterRole(earlierUID), binding)
				registered := &rbacV1.ClusterRoleBinding{}
				Expect(cli.Get(ctx, client.ObjectKey{Name: rbacGatewayName}, registered)).To(Succeed())

				Expect(k8s.DeployGatewayRBAC(ctx, rbacGateway())).To(Succeed())

				left := &rbacV1.ClusterRoleBinding{}
				Expect(cli.Get(ctx, client.ObjectKey{Name: rbacGatewayName}, left)).To(Succeed())
				Expect(left).To(Equal(registered))
				err := cli.Get(ctx, client.ObjectKey{Name: rbacGatewayName}, &rbacV1.ClusterRole{})
				if roleKept {
					Expect(err).To(Succeed())
				} else {
					Expect(kErrors.IsNotFound(err)).To(BeTrue())
				}
			},
			Entry("it binds the service account of a Gateway of the same name in another namespace, keeping its role",
				func(b *rbacV1.ClusterRoleBinding) { b.Subjects[0].Namespace = "elsewhere" }, true),
			Entry("it points to another ClusterRole, the role going",
				func(b *rbacV1.ClusterRoleBinding) { b.RoleRef.Name = "view" }, false),
			Entry("its owner has another name, keeping its role",
				func(b *rbacV1.ClusterRoleBinding) { b.OwnerReferences[0].Name = "other" }, true),
			Entry("its owner is not a Gateway, keeping its role",
				func(b *rbacV1.ClusterRoleBinding) { b.OwnerReferences[0].Kind = "Other" }, true),
			Entry("its owner is in another API group, keeping its role", func(b *rbacV1.ClusterRoleBinding) {
				b.OwnerReferences[0].APIVersion = "example.com/v1"
			}, true),
		)

		DescribeTable("removes only the Gateway's service account from a legacy binding that binds others too",
			func(uid types.UID) {
				binding := legacyClusterRoleBinding(uid)
				other := rbacV1.Subject{Kind: rbacV1.ServiceAccountKind, Name: "other", Namespace: "elsewhere"}
				binding.Subjects = append(binding.Subjects, other)
				register(legacyClusterRole(uid), binding)

				Expect(k8s.DeployGatewayRBAC(ctx, rbacGateway())).To(Succeed())

				left := &rbacV1.ClusterRoleBinding{}
				Expect(cli.Get(ctx, client.ObjectKey{Name: rbacGatewayName}, left)).To(Succeed())
				Expect(left.Subjects).To(Equal([]rbacV1.Subject{other}))
				Expect(cli.Get(ctx, client.ObjectKey{Name: rbacGatewayName}, &rbacV1.ClusterRole{})).To(Succeed())
			},
			Entry("created for this Gateway", rbacGatewayUID),
			Entry("created for an earlier Gateway with the same name", earlierUID),
		)

		DescribeTable("leaves a ClusterRole of an earlier Gateway with the same name when",
			func(change func(*rbacV1.ClusterRole)) {
				role := legacyClusterRole(earlierUID)
				change(role)
				register(role)

				Expect(k8s.DeployGatewayRBAC(ctx, rbacGateway())).To(Succeed())

				Expect(cli.Get(ctx, client.ObjectKey{Name: rbacGatewayName}, &rbacV1.ClusterRole{})).To(Succeed())
			},
			Entry("its rule differs", func(r *rbacV1.ClusterRole) { r.Rules[0].Resources = []string{"pods"} }),
			Entry("it has another rule too", func(r *rbacV1.ClusterRole) { r.Rules = append(r.Rules, r.Rules[0]) }),
			Entry("its owner has another name", func(r *rbacV1.ClusterRole) { r.OwnerReferences[0].Name = "other" }),
			Entry("its owner is not a Gateway", func(r *rbacV1.ClusterRole) { r.OwnerReferences[0].Kind = "Other" }),
			Entry("its owner is in another API group", func(r *rbacV1.ClusterRole) {
				r.OwnerReferences[0].APIVersion = "example.com/v1"
			}),
		)

		It("keeps the legacy ClusterRole of the Gateway while a binding of that name points to it", func() {
			binding := legacyClusterRoleBinding(rbacGatewayUID)
			binding.Subjects[0].Namespace = "elsewhere"
			register(legacyClusterRole(rbacGatewayUID), binding)

			Expect(k8s.DeployGatewayRBAC(ctx, rbacGateway())).To(Succeed())

			Expect(cli.Get(ctx, client.ObjectKey{Name: rbacGatewayName}, &rbacV1.ClusterRole{})).To(Succeed())
		})

		It("refuses a ClusterRole with the Gateway's UID name labelled for another Gateway name", func() {
			gw := rbacGateway()
			foreign := k8s.GatewayConfigMapsClusterRole(gw)
			foreign.Labels[k8s.GatewayNameLabelKey] = "other"
			register(foreign)

			err := k8s.CreateOrUpdateGatewayRBAC(ctx, gw, k8s.GatewayConfigMapsClusterRole(gw))

			Expect(err).To(MatchError(k8s.ErrGatewayRBACConflict))
		})

		It("recreates a ClusterRoleBinding created for the Gateway whose roleRef differs", func() {
			gw := rbacGateway()
			stale := k8s.GatewayConfigMapsClusterRoleBinding(gw)
			stale.RoleRef.Name = "view"
			registerWithImmutableRoleRef(stale)

			Expect(k8s.CreateOrUpdateGatewayRBAC(ctx, gw, k8s.GatewayConfigMapsClusterRoleBinding(gw))).To(Succeed())

			binding := &rbacV1.ClusterRoleBinding{}
			Expect(cli.Get(ctx, client.ObjectKeyFromObject(stale), binding)).To(Succeed())
			Expect(binding.RoleRef.Name).To(Equal(k8s.GatewayClusterRBACName(gw)))
		})

		It("updates a Role created for the Gateway", func() {
			gw := rbacGateway(tlsListener("a", certRef("cert-a")))
			register(k8s.GatewaySecretsRole(gw))

			gw = rbacGateway(tlsListener("a", certRef("cert-b")))
			Expect(k8s.CreateOrUpdateGatewayRBAC(ctx, gw, k8s.GatewaySecretsRole(gw))).To(Succeed())

			role := &rbacV1.Role{}
			Expect(cli.Get(ctx, client.ObjectKey{Namespace: rbacGatewayNS, Name: rbacGatewayName}, role)).To(Succeed())
			Expect(role.Rules[0].ResourceNames).To(Equal([]string{"cert-b"}))
		})

		It("refuses a Role it did not create and leaves it unchanged", func() {
			foreign := &rbacV1.Role{
				ObjectMeta: metaV1.ObjectMeta{Name: rbacGatewayName, Namespace: rbacGatewayNS},
				Rules: []rbacV1.PolicyRule{{
					APIGroups: []string{""}, Resources: []string{"pods"}, Verbs: []string{"get"},
				}},
			}
			register(foreign)
			gw := rbacGateway(tlsListener("a", certRef("cert-a")))

			err := k8s.CreateOrUpdateGatewayRBAC(ctx, gw, k8s.GatewaySecretsRole(gw))

			Expect(err).To(MatchError(k8s.ErrGatewayRBACConflict))
			Expect(err).To(MatchError(ContainSubstring("Role gateways/my-gateway already exists")))
			role := &rbacV1.Role{}
			Expect(cli.Get(ctx, client.ObjectKeyFromObject(foreign), role)).To(Succeed())
			Expect(role.Rules).To(Equal(foreign.Rules))
		})

		It("refuses a ClusterRoleBinding with the Gateway's name it did not create", func() {
			gw := rbacGateway()
			foreign := &rbacV1.ClusterRoleBinding{
				ObjectMeta: metaV1.ObjectMeta{Name: k8s.GatewayClusterRBACName(gw)},
				RoleRef:    rbacV1.RoleRef{APIGroup: rbacV1.GroupName, Kind: "ClusterRole", Name: "admin"},
			}
			register(foreign)

			err := k8s.CreateOrUpdateGatewayRBAC(ctx, gw, k8s.GatewayConfigMapsClusterRoleBinding(gw))

			Expect(err).To(MatchError(k8s.ErrGatewayRBACConflict))
			binding := &rbacV1.ClusterRoleBinding{}
			Expect(cli.Get(ctx, client.ObjectKeyFromObject(foreign), binding)).To(Succeed())
			Expect(binding.RoleRef.Name).To(Equal("admin"))
		})

		It("recreates a RoleBinding created for the Gateway whose roleRef differs", func() {
			gw := rbacGateway()
			stale := k8s.GatewaySecretsRoleBinding(gw)
			stale.RoleRef = rbacV1.RoleRef{APIGroup: rbacV1.GroupName, Kind: "ClusterRole", Name: rbacGatewayName}
			registerWithImmutableRoleRef(stale)

			Expect(k8s.CreateOrUpdateGatewayRBAC(ctx, gw, k8s.GatewaySecretsRoleBinding(gw))).To(Succeed())

			binding := &rbacV1.RoleBinding{}
			Expect(cli.Get(ctx, client.ObjectKeyFromObject(stale), binding)).To(Succeed())
			Expect(binding.RoleRef.Kind).To(Equal("Role"))
		})

		Describe("DeleteGatewayClusterRBAC", func() {
			legacyOwned := func(gw *gateway.Gateway) []client.Object {
				return []client.Object{legacyClusterRole(gw.Object.UID), legacyClusterRoleBinding(gw.Object.UID)}
			}

			It("deletes the UID-named objects and the ones older versions created for the Gateway", func() {
				gw := rbacGateway()
				register(append(legacyOwned(gw),
					k8s.GatewayConfigMapsClusterRole(gw),
					k8s.GatewayConfigMapsClusterRoleBinding(gw),
				)...)

				Expect(k8s.DeleteGatewayClusterRBAC(ctx, gw)).To(Succeed())

				for _, name := range []string{rbacGatewayName, k8s.GatewayClusterRBACName(gw)} {
					Expect(kErrors.IsNotFound(cli.Get(ctx, client.ObjectKey{Name: name}, &rbacV1.ClusterRole{}))).To(BeTrue())
					Expect(kErrors.IsNotFound(
						cli.Get(ctx, client.ObjectKey{Name: name}, &rbacV1.ClusterRoleBinding{}),
					)).To(BeTrue())
				}
			})

			It("leaves a ClusterRole with the Gateway's name that it did not create", func() {
				unowned := &rbacV1.ClusterRole{ObjectMeta: metaV1.ObjectMeta{Name: rbacGatewayName}}
				register(unowned)

				Expect(k8s.DeleteGatewayClusterRBAC(ctx, rbacGateway())).To(Succeed())

				Expect(cli.Get(ctx, client.ObjectKey{Name: rbacGatewayName}, &rbacV1.ClusterRole{})).To(Succeed())
			})

			It("succeeds when nothing is left to delete", func() {
				register()
				Expect(k8s.DeleteGatewayClusterRBAC(ctx, rbacGateway())).To(Succeed())
			})
		})

		It("removes the legacy ClusterRole of the Gateway when it deploys", func() {
			gw := rbacGateway()
			register(legacyClusterRole(rbacGatewayUID))

			Expect(k8s.DeployGatewayRBAC(ctx, gw)).To(Succeed())

			Expect(kErrors.IsNotFound(cli.Get(ctx, client.ObjectKey{Name: rbacGatewayName}, &rbacV1.ClusterRole{}))).To(BeTrue())
		})
		Describe("FinalizeGateway", func() {
			finalized := func() *gateway.Gateway {
				gw := rbacGateway()
				gw.Object.Finalizers = []string{core.GatewayFinalizer}
				return gw
			}

			It("deletes the cluster-scoped objects, then releases the finalizer", func() {
				gw := finalized()
				register(k8s.GatewayConfigMapsClusterRole(gw), k8s.GatewayConfigMapsClusterRoleBinding(gw),
					legacyClusterRole(rbacGatewayUID), legacyClusterRoleBinding(rbacGatewayUID))

				Expect(k8s.FinalizeGateway(ctx, gw)).To(Succeed())

				Expect(gw.Object.Finalizers).To(BeEmpty())
				for _, name := range []string{rbacGatewayName, k8s.GatewayClusterRBACName(gw)} {
					Expect(kErrors.IsNotFound(cli.Get(ctx, client.ObjectKey{Name: name}, &rbacV1.ClusterRole{}))).To(BeTrue())
					Expect(kErrors.IsNotFound(
						cli.Get(ctx, client.ObjectKey{Name: name}, &rbacV1.ClusterRoleBinding{}),
					)).To(BeTrue())
				}
			})

			It("deletes the objects named after its UID even without their labels", func() {
				gw := finalized()
				role, binding := k8s.GatewayConfigMapsClusterRole(gw), k8s.GatewayConfigMapsClusterRoleBinding(gw)
				role.Labels, binding.Labels = nil, nil
				register(role, binding)

				Expect(k8s.FinalizeGateway(ctx, gw)).To(Succeed())

				key := client.ObjectKey{Name: k8s.GatewayClusterRBACName(gw)}
				Expect(kErrors.IsNotFound(cli.Get(ctx, key, &rbacV1.ClusterRole{}))).To(BeTrue())
				Expect(kErrors.IsNotFound(cli.Get(ctx, key, &rbacV1.ClusterRoleBinding{}))).To(BeTrue())
			})

			DescribeTable("keeps the finalizer when a legacy binding cannot be",
				func(others ...rbacV1.Subject) {
					gw := finalized()
					binding := legacyClusterRoleBinding(rbacGatewayUID)
					binding.Subjects = append(binding.Subjects, others...)
					failed := errors.New("unavailable")
					isLegacy := func(obj client.Object) bool {
						_, ok := obj.(*rbacV1.ClusterRoleBinding)
						return ok && obj.GetName() == rbacGatewayName
					}
					registerWith(interceptor.Funcs{
						Update: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.UpdateOption) error {
							if isLegacy(obj) {
								return failed
							}
							return c.Update(ctx, obj, opts...)
						},
						Delete: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.DeleteOption) error {
							if isLegacy(obj) {
								return failed
							}
							return c.Delete(ctx, obj, opts...)
						},
					}, legacyClusterRole(rbacGatewayUID), binding)

					Expect(k8s.DeployGatewayRBAC(ctx, gw)).To(MatchError(failed))
					Expect(k8s.FinalizeGateway(ctx, gw)).To(MatchError(failed))

					Expect(gw.Object.Finalizers).To(ConsistOf(core.GatewayFinalizer))
				},
				Entry("deleted"),
				Entry("updated", rbacV1.Subject{Kind: rbacV1.ServiceAccountKind, Name: "other", Namespace: "elsewhere"}),
			)

			It("keeps the finalizer when a delete fails", func() {
				gw := finalized()
				failed := errors.New("unavailable")
				registerWith(interceptor.Funcs{
					Delete: func(context.Context, client.WithWatch, client.Object, ...client.DeleteOption) error {
						return failed
					},
				}, k8s.GatewayConfigMapsClusterRole(gw))

				Expect(k8s.FinalizeGateway(ctx, gw)).To(MatchError(failed))

				Expect(gw.Object.Finalizers).To(ConsistOf(core.GatewayFinalizer))
			})
		})
	})

	Describe("SetGatewayRBACConflict", func() {
		It("reports the refusals as Programmed=False with reason Invalid, on one line", func() {
			gw := rbacGateway()
			gw.Object.Generation = 3
			err := errors.Join(
				fmt.Errorf("Role gateways/my-gateway %w", k8s.ErrGatewayRBACConflict),
				fmt.Errorf("ClusterRole gko-gateway-x %w", k8s.ErrGatewayRBACConflict),
			)

			Expect(k8s.SetGatewayRBACConflict(gw, err)).To(BeTrue())

			condition := k8s.GetCondition(gw, string(gwAPIv1.GatewayConditionProgrammed))
			Expect(condition).NotTo(BeNil())
			Expect(condition.Status).To(Equal(metaV1.ConditionFalse))
			Expect(condition.Reason).To(Equal(string(gwAPIv1.GatewayReasonInvalid)))
			Expect(condition.ObservedGeneration).To(Equal(int64(3)))
			Expect(condition.Message).To(Equal(
				"Role gateways/my-gateway already exists and is not managed by this Gateway; " +
					"ClusterRole gko-gateway-x already exists and is not managed by this Gateway",
			))
		})

		DescribeTable("leaves the conditions alone for",
			func(err error) {
				gw := rbacGateway()

				Expect(k8s.SetGatewayRBACConflict(gw, err)).To(BeFalse())

				Expect(gw.Object.Status.Conditions).To(BeEmpty())
			},
			Entry("no error", nil),
			Entry("another error", errors.New("unavailable")),
		)
	})
})
