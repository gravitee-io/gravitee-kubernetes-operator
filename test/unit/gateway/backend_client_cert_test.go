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
	"encoding/json"
	"slices"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/gateway-api/gateway"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/gateway-api/httproute"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appV1 "k8s.io/api/apps/v1"
	coreV1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

const (
	clientCertGatewayNS  = "gateways"
	clientCertRouteNS    = "team-a"
	clientCertSecretName = "backend-client"
	clientCertVolume     = "backend-client-cert"
)

func certificatePEM(body string) []byte {
	return []byte("-----BEGIN CERTIFICATE-----\n" + body + "\n-----END CERTIFICATE-----\n")
}

func clientCertSecret(namespace string) *coreV1.Secret {
	return &coreV1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: clientCertSecretName, Namespace: namespace},
		Type:       coreV1.SecretTypeTLS,
		Data: map[string][]byte{
			coreV1.TLSCertKey:       certificatePEM("AAAA"),
			coreV1.TLSPrivateKeyKey: []byte("-----BEGIN PRIVATE KEY-----\nBBBB\n-----END PRIVATE KEY-----\n"),
		},
	}
}

// clientCertRef is a ref as the API server stores it, with group and kind defaulted.
func clientCertRef() *gwAPIv1.SecretObjectReference {
	return &gwAPIv1.SecretObjectReference{
		Group: new(gwAPIv1.Group("")), Kind: new(gwAPIv1.Kind("Secret")), Name: clientCertSecretName,
	}
}

// clientCertGateway accepts routes of any namespace, or of its own one only when closed is set.
func clientCertGateway(name string, ref *gwAPIv1.SecretObjectReference, closed bool) *gwAPIv1.Gateway {
	from := gwAPIv1.NamespacesFromAll
	if closed {
		from = gwAPIv1.NamespacesFromSame
	}
	gw := &gwAPIv1.Gateway{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: clientCertGatewayNS, UID: types.UID(name)},
		Spec: gwAPIv1.GatewaySpec{
			GatewayClassName: "gravitee-gateway",
			Listeners: []gwAPIv1.Listener{{
				Name: "http", Port: 80, Protocol: gwAPIv1.HTTPProtocolType,
				AllowedRoutes: &gwAPIv1.AllowedRoutes{Namespaces: &gwAPIv1.RouteNamespaces{From: &from}},
			}},
		},
	}
	if ref != nil {
		gw.Spec.TLS = &gwAPIv1.GatewayTLSConfig{Backend: &gwAPIv1.GatewayBackendTLS{ClientCertificateRef: ref}}
	}
	return gw
}

// clientCertRoute is an HTTPRoute naming the Gateways, to a Service behind a BackendTLSPolicy.
func clientCertRoute(gateways ...string) *gwAPIv1.HTTPRoute {
	route := &gwAPIv1.HTTPRoute{
		ObjectMeta: metav1.ObjectMeta{Name: "route", Namespace: clientCertRouteNS, UID: "route-uid"},
		Spec: gwAPIv1.HTTPRouteSpec{Rules: []gwAPIv1.HTTPRouteRule{{
			Matches: []gwAPIv1.HTTPRouteMatch{{Path: &gwAPIv1.HTTPPathMatch{
				Type: new(gwAPIv1.PathMatchPathPrefix), Value: new("/team-a"),
			}}},
			BackendRefs: []gwAPIv1.HTTPBackendRef{{BackendRef: gwAPIv1.BackendRef{
				BackendObjectReference: gwAPIv1.BackendObjectReference{
					Group: new(gwAPIv1.Group("")), Kind: new(gwAPIv1.Kind("Service")),
					Name: "backend", Port: new(gwAPIv1.PortNumber(443)),
				},
				Weight: new(int32(1)),
			}}},
		}}},
	}
	for _, name := range gateways {
		route.Spec.ParentRefs = append(route.Spec.ParentRefs, gwAPIv1.ParentReference{
			Group: new(gwAPIv1.Group(gwAPIv1.GroupName)), Kind: new(gwAPIv1.Kind("Gateway")),
			Namespace: new(gwAPIv1.Namespace(clientCertGatewayNS)), Name: gwAPIv1.ObjectName(name),
		})
	}
	return route
}

// clientCertCluster makes the operator's client a fake one holding the Gateway class, a TLS backend
// and the given objects.
func clientCertCluster(objects ...client.Object) client.Client {
	scheme := runtime.NewScheme()
	Expect(clientgoscheme.AddToScheme(scheme)).To(Succeed())
	Expect(v1alpha1.AddToScheme(scheme)).To(Succeed())
	Expect(gwAPIv1.Install(scheme)).To(Succeed())

	accepted := []metav1.Condition{{
		Type: k8s.ConditionAccepted, Status: metav1.ConditionTrue, Reason: "Accepted", LastTransitionTime: metav1.Now(),
	}}
	class := &gwAPIv1.GatewayClass{
		ObjectMeta: metav1.ObjectMeta{Name: "gravitee-gateway"},
		Spec: gwAPIv1.GatewayClassSpec{
			ControllerName: "apim.gravitee.io/gateway",
			ParametersRef: &gwAPIv1.ParametersReference{
				Group: "gravitee.io", Kind: "GatewayClassParameters",
				Name: "gravitee-gateway", Namespace: new(gwAPIv1.Namespace("default")),
			},
		},
		Status: gwAPIv1.GatewayClassStatus{Conditions: accepted},
	}
	params := &v1alpha1.GatewayClassParameters{
		ObjectMeta: metav1.ObjectMeta{Name: "gravitee-gateway", Namespace: "default"},
	}
	params.Status.Conditions = accepted
	backendMeta := metav1.ObjectMeta{Name: "backend", Namespace: clientCertRouteNS}
	objects = append(objects, class, params,
		&coreV1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: clientCertGatewayNS}},
		&coreV1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: clientCertRouteNS}},
		&coreV1.Service{ObjectMeta: backendMeta, Spec: coreV1.ServiceSpec{
			Ports: []coreV1.ServicePort{{Name: "https", Port: 443}},
		}},
		&coreV1.ConfigMap{ObjectMeta: backendMeta, Data: map[string]string{"ca.crt": string(certificatePEM("CCCC"))}},
		&gwAPIv1.BackendTLSPolicy{ObjectMeta: backendMeta, Spec: gwAPIv1.BackendTLSPolicySpec{
			TargetRefs: []gwAPIv1.LocalPolicyTargetReferenceWithSectionName{{
				LocalPolicyTargetReference: gwAPIv1.LocalPolicyTargetReference{Kind: "Service", Name: "backend"},
			}},
			Validation: gwAPIv1.BackendTLSPolicyValidation{
				CACertificateRefs: []gwAPIv1.LocalObjectReference{{Kind: "ConfigMap", Name: "backend"}},
				Hostname:          "backend.example",
			},
		}},
	)
	cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objects...).
		WithStatusSubresource(&gwAPIv1.Gateway{}, &gwAPIv1.GatewayClass{}, &gwAPIv1.HTTPRoute{}, &appV1.Deployment{}).
		WithInterceptorFuncs(interceptor.Funcs{
			Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
				return c.Create(ctx, throughJSON(o), opts...)
			},
			Update: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.UpdateOption) error {
				return c.Update(ctx, throughJSON(o), opts...)
			},
		}).Build()
	k8s.RegisterClient(cli)
	return cli
}

// throughJSON returns the object as a real client sends it. The fake client deep copies objects
// instead, which a generated API does not support before it is serialized.
func throughJSON(obj client.Object) client.Object {
	GinkgoHelper()
	api, ok := obj.(*v1alpha1.ApiV4Definition)
	if !ok {
		return obj
	}
	b, err := json.Marshal(api)
	Expect(err).NotTo(HaveOccurred())
	sent := &v1alpha1.ApiV4Definition{}
	Expect(json.Unmarshal(b, sent)).To(Succeed())
	return sent
}

func reconcileGateway(name string) {
	GinkgoHelper()
	reconciler := &gateway.Reconciler{Recorder: record.NewFakeRecorder(100)}
	_, err := reconciler.Reconcile(context.Background(), ctrl.Request{
		NamespacedName: client.ObjectKey{Namespace: clientCertGatewayNS, Name: name},
	})
	Expect(err).NotTo(HaveOccurred())
}

func reconcileRoute() {
	GinkgoHelper()
	Expect(tryReconcileRoute(clientCertRouteNS).RequeueAfter).To(BeZero())
}

func tryReconcileRoute(namespace string) ctrl.Result {
	GinkgoHelper()
	return tryReconcileRouteNamed(namespace, "route")
}

func tryReconcileRouteNamed(namespace, name string) ctrl.Result {
	GinkgoHelper()
	reconciler := &httproute.Reconciler{Recorder: record.NewFakeRecorder(100)}
	result, err := reconciler.Reconcile(context.Background(), ctrl.Request{
		NamespacedName: client.ObjectKey{Namespace: namespace, Name: name},
	})
	Expect(err).NotTo(HaveOccurred())
	return result
}

func gatewayPod(cli client.Client) coreV1.PodTemplateSpec {
	GinkgoHelper()
	deployment := &appV1.Deployment{}
	key := client.ObjectKey{Namespace: clientCertGatewayNS, Name: "gw"}
	Expect(cli.Get(context.Background(), key, deployment)).To(Succeed())
	return deployment.Spec.Template
}

func setGatewayReplicas(cli client.Client, total, updated int32) {
	GinkgoHelper()
	deployment := &appV1.Deployment{}
	key := client.ObjectKey{Namespace: clientCertGatewayNS, Name: "gw"}
	Expect(cli.Get(context.Background(), key, deployment)).To(Succeed())
	deployment.Status.Replicas, deployment.Status.UpdatedReplicas = total, updated
	Expect(cli.Status().Update(context.Background(), deployment)).To(Succeed())
}

func setGatewayGeneration(cli client.Client, generation, observed int64) {
	GinkgoHelper()
	deployment := &appV1.Deployment{}
	key := client.ObjectKey{Namespace: clientCertGatewayNS, Name: "gw"}
	Expect(cli.Get(context.Background(), key, deployment)).To(Succeed())
	deployment.Generation = generation
	Expect(cli.Update(context.Background(), deployment)).To(Succeed())
	deployment.Status.ObservedGeneration = observed
	Expect(cli.Status().Update(context.Background(), deployment)).To(Succeed())
}

func haveClientCertVolume() OmegaMatcher {
	return ContainElement(HaveField("Name", clientCertVolume))
}

// programmedObject is what the operator generated for the route, whatever the mode.
type programmedObject struct {
	Tags     []string
	KeyStore map[string]any
}

// programmedFor returns the generated objects by name, after checking that none carries key content.
func programmedFor(cli client.Client) map[string]programmedObject {
	GinkgoHelper()
	raw := map[string][]byte{}

	apis := &v1alpha1.ApiV4DefinitionList{}
	Expect(cli.List(context.Background(), apis)).To(Succeed())
	for _, api := range apis.Items {
		b, err := json.Marshal(api.Spec.ToGatewayDefinition())
		Expect(err).NotTo(HaveOccurred())
		raw[api.Name] = b
	}
	configMaps := &coreV1.ConfigMapList{}
	Expect(cli.List(context.Background(), configMaps)).To(Succeed())
	for _, cm := range configMaps.Items {
		if definition, ok := cm.Data["definition"]; ok {
			raw[cm.Name] = []byte(definition)
		}
	}

	programmed := map[string]programmedObject{}
	for name, b := range raw {
		Expect(string(b)).NotTo(ContainSubstring("PRIVATE KEY"))
		Expect(string(b)).NotTo(ContainSubstring("AAAA"))
		definition := struct {
			Tags           []string `json:"tags"`
			EndpointGroups []struct {
				Endpoints []struct {
					Shared struct {
						SSL map[string]any `json:"ssl"`
					} `json:"sharedConfigurationOverride"`
				} `json:"endpoints"`
			} `json:"endpointGroups"`
		}{}
		Expect(json.Unmarshal(b, &definition)).To(Succeed())
		ssl := definition.EndpointGroups[0].Endpoints[0].Shared.SSL
		Expect(ssl).To(HaveKey("trustStore"), "the BackendTLSPolicy applies")
		keyStore, _ := ssl["keyStore"].(map[string]any)
		programmed[name] = programmedObject{Tags: definition.Tags, KeyStore: keyStore}
	}
	return programmed
}

// mergedObjects returns the generated definitions as JSON.
func mergedObjects(cli client.Client) []string {
	GinkgoHelper()
	objects := []string{}
	apis := &v1alpha1.ApiV4DefinitionList{}
	Expect(cli.List(context.Background(), apis)).To(Succeed())
	for _, api := range apis.Items {
		b, err := json.Marshal(api.Spec)
		Expect(err).NotTo(HaveOccurred())
		objects = append(objects, string(b))
	}
	configMaps := &coreV1.ConfigMapList{}
	Expect(cli.List(context.Background(), configMaps)).To(Succeed())
	for _, cm := range configMaps.Items {
		if definition, ok := cm.Data["definition"]; ok {
			objects = append(objects, definition)
		}
	}
	return objects
}

var mountedKeyStore = map[string]any{
	"type":     "PEM",
	"certPath": "/opt/graviteeio-gateway/backend-client/tls.crt",
	"keyPath":  "/opt/graviteeio-gateway/backend-client/tls.key",
}

var _ = Describe("Backend client certificate", func() {
	BeforeEach(func() {
		previous, config := k8s.GetClient(), env.Config
		DeferCleanup(func() {
			k8s.RegisterClient(previous)
			env.Config = config
		})
	})

	Describe("gateway pod", func() {
		It("mounts the Secret in the gateway container", func() {
			cli := clientCertCluster(clientCertGateway("gw", clientCertRef(), false), clientCertSecret(clientCertGatewayNS))

			reconcileGateway("gw")

			pod := gatewayPod(cli)
			i := slices.IndexFunc(pod.Spec.Volumes, func(v coreV1.Volume) bool { return v.Name == clientCertVolume })
			Expect(i).NotTo(Equal(-1))
			Expect(pod.Spec.Volumes[i].Secret.SecretName).To(Equal(clientCertSecretName))
			Expect(pod.Spec.Containers[0].Name).To(Equal(k8s.GatewayContainerName))
			Expect(pod.Spec.Containers[0].VolumeMounts).To(ContainElement(coreV1.VolumeMount{
				Name: clientCertVolume, MountPath: "/opt/graviteeio-gateway/backend-client/", ReadOnly: true,
			}))
		})

		It("replaces the pods when the certificate is rotated, and only then", func() {
			secret := clientCertSecret(clientCertGatewayNS)
			cli := clientCertCluster(clientCertGateway("gw", clientCertRef(), false), secret)
			reconcileGateway("gw")
			before := gatewayPod(cli)
			Expect(before.Annotations[k8s.BackendClientCertAnnotation]).NotTo(BeEmpty())

			reconcileGateway("gw")
			Expect(gatewayPod(cli)).To(Equal(before))

			Expect(cli.Get(context.Background(), client.ObjectKeyFromObject(secret), secret)).To(Succeed())
			secret.Data[coreV1.TLSCertKey] = certificatePEM("DDDD")
			Expect(cli.Update(context.Background(), secret)).To(Succeed())
			reconcileGateway("gw")
			Expect(gatewayPod(cli).Annotations[k8s.BackendClientCertAnnotation]).
				NotTo(Equal(before.Annotations[k8s.BackendClientCertAnnotation]))
		})

		It("mounts a Secret created after the Gateway", func() {
			cli := clientCertCluster(clientCertGateway("gw", clientCertRef(), false))
			reconcileGateway("gw")
			Expect(gatewayPod(cli).Spec.Volumes).NotTo(haveClientCertVolume())

			Expect(cli.Create(context.Background(), clientCertSecret(clientCertGatewayNS))).To(Succeed())
			reconcileGateway("gw")
			Expect(gatewayPod(cli).Spec.Volumes).To(haveClientCertVolume())
		})
	})

	DescribeTable("a certificate that cannot be used is reported, not mounted and not referenced",
		func(prepare func(*gwAPIv1.SecretObjectReference, *coreV1.Secret), message string) {
			ref, secret := clientCertRef(), clientCertSecret(clientCertGatewayNS)
			prepare(ref, secret)
			cli := clientCertCluster(clientCertGateway("gw", ref, false), secret, clientCertRoute("gw"))

			reconcileGateway("gw")
			reconcileRoute()

			gw := &gwAPIv1.Gateway{}
			Expect(cli.Get(context.Background(), client.ObjectKey{Namespace: clientCertGatewayNS, Name: "gw"}, gw)).
				To(Succeed())
			resolved := meta.FindStatusCondition(gw.Status.Conditions, k8s.ConditionResolvedRefs)
			Expect(resolved).NotTo(BeNil())
			Expect(resolved.Status).To(Equal(metav1.ConditionFalse))
			Expect(resolved.Reason).To(Equal(string(gwAPIv1.GatewayReasonInvalidClientCertificateRef)))
			Expect(resolved.Message).To(Equal("ClientCertificateRef " + message))
			Expect(gatewayPod(cli).Spec.Volumes).NotTo(haveClientCertVolume())
			Expect(programmedFor(cli)).To(HaveEach(HaveField("KeyStore", BeEmpty())))
		},
		Entry("missing Secret", func(_ *gwAPIv1.SecretObjectReference, s *coreV1.Secret) { s.Name = "other" },
			"secret [gateways/backend-client] not found"),
		Entry("Secret without a key", func(_ *gwAPIv1.SecretObjectReference, s *coreV1.Secret) {
			delete(s.Data, coreV1.TLSPrivateKeyKey)
		}, "secret [gateways/backend-client] is malformed"),
		Entry("Secret of another namespace", func(r *gwAPIv1.SecretObjectReference, s *coreV1.Secret) {
			s.Namespace = clientCertRouteNS
			r.Namespace = new(gwAPIv1.Namespace(clientCertRouteNS))
		}, "must be in the Gateway namespace"),
		Entry("ref of a non-core group", func(r *gwAPIv1.SecretObjectReference, _ *coreV1.Secret) {
			r.Group = new(gwAPIv1.Group("example.com"))
		}, "group [example.com] is invalid"),
		Entry("ref of another kind", func(r *gwAPIv1.SecretObjectReference, _ *coreV1.Secret) {
			r.Kind = new(gwAPIv1.Kind("ConfigMap"))
		}, "kind [ConfigMap] is invalid"),
	)

	It("keeps the certificate when only a listener is not resolved", func() {
		missing := clientCertRef()
		missing.Name = "missing"
		gw := clientCertGateway("gw", clientCertRef(), false)
		gw.Spec.Listeners = append(gw.Spec.Listeners, gwAPIv1.Listener{
			Name: "https", Port: 443, Protocol: gwAPIv1.HTTPSProtocolType,
			AllowedRoutes: gw.Spec.Listeners[0].AllowedRoutes,
			TLS: &gwAPIv1.ListenerTLSConfig{
				Mode: new(gwAPIv1.TLSModeTerminate), CertificateRefs: []gwAPIv1.SecretObjectReference{*missing},
			},
		})
		cli := clientCertCluster(gw, clientCertSecret(clientCertGatewayNS), clientCertRoute("gw"))

		reconcileGateway("gw")
		reconcileRoute()

		Expect(cli.Get(context.Background(), client.ObjectKeyFromObject(gw), gw)).To(Succeed())
		Expect(meta.IsStatusConditionFalse(gw.Status.Conditions, k8s.ConditionResolvedRefs)).To(BeTrue())
		Expect(programmedFor(cli)).To(HaveEach(HaveField("KeyStore", Equal(mountedKeyStore))))
	})

	DescribeTable("generated objects",
		func(skipAPIDefinition, matchAcrossRoutes bool) {
			env.Config.GatewayAPISkipAPIDefinition = skipAPIDefinition
			env.Config.GatewayAPIMatchAcrossRoutes = matchAcrossRoutes

			By("naming the mounted files on the first reconcile of an accepted route")
			cli := clientCertCluster(
				clientCertGateway("gw", clientCertRef(), false), clientCertSecret(clientCertGatewayNS), clientCertRoute("gw"),
			)
			reconcileGateway("gw")
			reconcileRoute()
			programmed := programmedFor(cli)
			Expect(programmed).To(HaveLen(1))
			Expect(programmed).To(HaveEach(Equal(programmedObject{
				Tags: []string{"gateways/gw"}, KeyStore: mountedKeyStore,
			})))

			By("leaving out the certificate of a Gateway that rejects the route")
			cli = clientCertCluster(
				clientCertGateway("closed", clientCertRef(), true), clientCertGateway("open", nil, false),
				clientCertSecret(clientCertGatewayNS), clientCertRoute("closed", "open"),
			)
			reconcileGateway("closed")
			reconcileGateway("open")
			reconcileRoute()
			programmed = programmedFor(cli)
			Expect(programmed).To(HaveLen(1))
			Expect(programmed).To(HaveEach(HaveField("Tags", Equal([]string{"gateways/open"}))))
			Expect(programmed).To(HaveEach(HaveField("KeyStore", BeEmpty())))
		},
		Entry("ApiV4Definition per route", false, false),
		Entry("ConfigMap per route", true, false),
		Entry("merged ApiV4Definition", false, true),
		Entry("merged ConfigMap", true, true),
	)

	It("leaves the route as it is until every gateway pod mounts the certificate", func() {
		cli := clientCertCluster(clientCertGateway("gw", clientCertRef(), false), clientCertRoute("gw"))
		reconcileGateway("gw")
		reconcileRoute()
		withoutKeyStore := HaveEach(HaveField("KeyStore", BeEmpty()))
		Expect(programmedFor(cli)).To(And(HaveLen(1), withoutKeyStore))

		By("creating the Secret, which the Deployment does not mount yet")
		Expect(cli.Create(context.Background(), clientCertSecret(clientCertGatewayNS))).To(Succeed())
		Expect(tryReconcileRoute(clientCertRouteNS).RequeueAfter).NotTo(BeZero())
		Expect(programmedFor(cli)).To(And(HaveLen(1), withoutKeyStore))

		By("rolling out the Deployment, with a pod of the previous template left")
		reconcileGateway("gw")
		setGatewayReplicas(cli, 2, 1)
		Expect(tryReconcileRoute(clientCertRouteNS).RequeueAfter).NotTo(BeZero())
		Expect(programmedFor(cli)).To(And(HaveLen(1), withoutKeyStore))

		By("finishing the rollout")
		setGatewayReplicas(cli, 1, 1)
		reconcileRoute()
		Expect(programmedFor(cli)).To(And(HaveLen(1), HaveEach(HaveField("KeyStore", Equal(mountedKeyStore)))))
	})

	It("waits until the Deployment controller has seen the latest pod template", func() {
		cli := clientCertCluster(
			clientCertGateway("gw", clientCertRef(), false), clientCertRoute("gw"), clientCertSecret(clientCertGatewayNS),
		)
		reconcileGateway("gw")
		setGatewayGeneration(cli, 2, 1)
		Expect(tryReconcileRoute(clientCertRouteNS).RequeueAfter).NotTo(BeZero())

		setGatewayGeneration(cli, 2, 2)
		reconcileRoute()
	})

	It("waits while the Deployment still mounts the Secret the Gateway named before", func() {
		ctx := context.Background()
		renamed := clientCertSecret(clientCertGatewayNS)
		renamed.Name = "renamed"
		cli := clientCertCluster(
			clientCertGateway("gw", clientCertRef(), false), clientCertRoute("gw"),
			clientCertSecret(clientCertGatewayNS), renamed,
		)
		reconcileGateway("gw")
		gw := &gwAPIv1.Gateway{}
		Expect(cli.Get(ctx, client.ObjectKey{Namespace: clientCertGatewayNS, Name: "gw"}, gw)).To(Succeed())
		gw.Spec.TLS.Backend.ClientCertificateRef.Name = "renamed"
		Expect(cli.Update(ctx, gw)).To(Succeed())
		Expect(tryReconcileRoute(clientCertRouteNS).RequeueAfter).NotTo(BeZero())

		reconcileGateway("gw")
		reconcileRoute()
	})

	It("does not wait for a Gateway without a Deployment: no pod would miss the files", func() {
		cli := clientCertCluster(
			clientCertGateway("gw", clientCertRef(), false), clientCertRoute("gw"), clientCertSecret(clientCertGatewayNS),
		)
		reconcileGateway("gw")
		Expect(cli.Delete(context.Background(), &appV1.Deployment{
			ObjectMeta: metav1.ObjectMeta{Namespace: clientCertGatewayNS, Name: "gw"},
		})).To(Succeed())
		reconcileRoute()
	})

	It("matches only the Secret a Gateway names, which the Secret watch relies on", func() {
		gw := clientCertGateway("gw", clientCertRef(), false)
		other := clientCertSecret(clientCertGatewayNS)
		other.Name = "other"
		Expect(k8s.IsBackendClientCertificate(gw, clientCertSecret(clientCertGatewayNS))).To(BeTrue())
		Expect(k8s.IsBackendClientCertificate(gw, clientCertSecret(clientCertRouteNS))).To(BeFalse())
		Expect(k8s.IsBackendClientCertificate(gw, other)).To(BeFalse())
		Expect(k8s.IsBackendClientCertificate(
			clientCertGateway("gw", nil, false), clientCertSecret(clientCertGatewayNS),
		)).To(BeFalse())
	})

	It("leaves a route its Gateway rejects out of the merged objects of that Gateway", func() {
		env.Config.GatewayAPIMatchAcrossRoutes = true
		accepted := clientCertRoute("closed")
		accepted.Namespace = clientCertGatewayNS
		accepted.Spec.Rules[0].Matches[0].Path.Value = new("/own")
		cli := clientCertCluster(
			clientCertGateway("closed", clientCertRef(), true), clientCertSecret(clientCertGatewayNS),
			clientCertRoute("closed"), accepted,
		)
		reconcileGateway("closed")
		reconcileRoute()
		Expect(tryReconcileRoute(clientCertGatewayNS).RequeueAfter).To(BeZero())

		apis := &v1alpha1.ApiV4DefinitionList{}
		Expect(cli.List(context.Background(), apis)).To(Succeed())
		Expect(apis.Items).To(HaveLen(1))
		Expect(apis.Items[0].Spec.Tags).To(Equal([]string{"gateways/closed"}))
		definition, err := json.Marshal(apis.Items[0].Spec)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(definition)).To(ContainSubstring("/own"))
		Expect(string(definition)).NotTo(ContainSubstring("/team-a"))
	})

	DescribeTable("a Gateway whose rollout is stuck, with merged objects",
		func(skipAPIDefinition bool) {
			env.Config.GatewayAPISkipAPIDefinition = skipAPIDefinition
			env.Config.GatewayAPIMatchAcrossRoutes = true
			ctx := context.Background()
			plain := func(name string) *gwAPIv1.HTTPRoute {
				route := clientCertRoute("gw")
				route.Name, route.UID = name, types.UID(name)
				route.Spec.Rules[0].Matches[0].Path.Value = new("/" + name)
				route.Spec.Rules[0].BackendRefs[0].Name = "plain"
				return route
			}
			cli := clientCertCluster(
				clientCertGateway("gw", clientCertRef(), false), clientCertGateway("other", clientCertRef(), false),
				clientCertRoute("gw", "other"), plain("deleted"),
				&coreV1.Service{
					ObjectMeta: metav1.ObjectMeta{Name: "plain", Namespace: clientCertRouteNS},
					Spec:       coreV1.ServiceSpec{Ports: []coreV1.ServicePort{{Name: "http", Port: 443}}},
				},
			)
			reconcileGateway("gw")
			reconcileGateway("other")
			reconcileRoute()
			Expect(tryReconcileRouteNamed(clientCertRouteNS, "deleted").RequeueAfter).To(BeZero())
			Expect(mergedObjects(cli)).To(ConsistOf(
				And(ContainSubstring("/team-a"), ContainSubstring("gateways/gw"), Not(ContainSubstring("keyStore"))),
				And(ContainSubstring("/team-a"), ContainSubstring("gateways/other"), Not(ContainSubstring("keyStore"))),
				ContainSubstring("/deleted"),
			))

			By("creating the Secret, which only the other Gateway gets to mount")
			Expect(cli.Create(ctx, clientCertSecret(clientCertGatewayNS))).To(Succeed())
			reconcileGateway("other")
			Expect(tryReconcileRoute(clientCertRouteNS).RequeueAfter).NotTo(BeZero())

			By("deleting a route and adding one that needs no certificate")
			deleted := plain("deleted")
			Expect(cli.Delete(ctx, deleted)).To(Succeed())
			Expect(tryReconcileRouteNamed(clientCertRouteNS, "deleted").RequeueAfter).To(BeZero())
			Expect(cli.Get(ctx, client.ObjectKeyFromObject(deleted), deleted)).NotTo(Succeed())
			Expect(cli.Create(ctx, plain("added"))).To(Succeed())
			Expect(tryReconcileRouteNamed(clientCertRouteNS, "added").RequeueAfter).To(BeZero())

			Expect(mergedObjects(cli)).To(ConsistOf(
				And(ContainSubstring("/team-a"), ContainSubstring("gateways/gw"), Not(ContainSubstring("keyStore"))),
				And(ContainSubstring("/team-a"), ContainSubstring("gateways/other"), ContainSubstring("keyStore")),
				ContainSubstring("/added"),
			))

			By("finishing the rollout")
			reconcileGateway("gw")
			reconcileRoute()
			Expect(mergedObjects(cli)).To(ConsistOf(
				And(ContainSubstring("/team-a"), ContainSubstring("keyStore")),
				And(ContainSubstring("/team-a"), ContainSubstring("keyStore")),
				ContainSubstring("/added"),
			))
		},
		Entry("ApiV4Definition", false),
		Entry("ConfigMap", true),
	)

	It("still deletes a route that shares its path with one waiting for a stuck rollout", func() {
		env.Config.GatewayAPISkipAPIDefinition = true
		env.Config.GatewayAPIMatchAcrossRoutes = true
		ctx := context.Background()
		sharing := clientCertRoute("gw")
		sharing.Name, sharing.UID = "sharing", "sharing-uid"
		sharing.Spec.Rules[0].Matches[0].Method = new(gwAPIv1.HTTPMethodPost)
		cli := clientCertCluster(clientCertGateway("gw", clientCertRef(), false), clientCertRoute("gw"), sharing)
		reconcileGateway("gw")
		reconcileRoute()
		Expect(tryReconcileRouteNamed(clientCertRouteNS, "sharing").RequeueAfter).To(BeZero())
		Expect(mergedObjects(cli)).To(ConsistOf(ContainSubstring("sharing")))

		Expect(cli.Create(ctx, clientCertSecret(clientCertGatewayNS))).To(Succeed())
		Expect(cli.Delete(ctx, sharing)).To(Succeed())
		Expect(tryReconcileRouteNamed(clientCertRouteNS, "sharing").RequeueAfter).To(BeZero())
		Expect(cli.Get(ctx, client.ObjectKeyFromObject(sharing), sharing)).NotTo(Succeed())
		Expect(mergedObjects(cli)).To(ConsistOf(
			And(ContainSubstring("/team-a"), Not(ContainSubstring("sharing"))),
		))
	})

	DescribeTable("still removes a refused route that shares its path with one waiting for a stuck rollout",
		func(skipAPIDefinition bool) {
			env.Config.GatewayAPISkipAPIDefinition = skipAPIDefinition
			env.Config.GatewayAPIMatchAcrossRoutes = true
			ctx := context.Background()
			gw := clientCertGateway("gw", clientCertRef(), false)
			extra := gw.Spec.Listeners[0]
			extra.Name, extra.Port = "extra", 81
			gw.Spec.Listeners = append(gw.Spec.Listeners, extra)
			refused := clientCertRoute("gw")
			refused.Name, refused.UID = "refused", "refused-uid"
			refused.Spec.ParentRefs[0].SectionName = new(gwAPIv1.SectionName("extra"))
			cli := clientCertCluster(gw, clientCertRoute("gw"), refused)
			reconcileGateway("gw")
			reconcileRoute()
			Expect(tryReconcileRouteNamed(clientCertRouteNS, "refused").RequeueAfter).To(BeZero())
			Expect(mergedObjects(cli)).To(ConsistOf(ContainSubstring("refused")))

			By("creating the Secret, not mounted yet, and closing the listener of one route")
			Expect(cli.Create(ctx, clientCertSecret(clientCertGatewayNS))).To(Succeed())
			Expect(cli.Get(ctx, client.ObjectKeyFromObject(gw), gw)).To(Succeed())
			gw.Spec.Listeners[1].AllowedRoutes.Namespaces.From = new(gwAPIv1.NamespacesFromSame)
			Expect(cli.Update(ctx, gw)).To(Succeed())
			Expect(tryReconcileRoute(clientCertRouteNS).RequeueAfter).NotTo(BeZero())
			Expect(tryReconcileRouteNamed(clientCertRouteNS, "refused").RequeueAfter).To(BeZero())

			Expect(mergedObjects(cli)).To(ConsistOf(
				And(ContainSubstring("/team-a"), Not(ContainSubstring("refused"))),
			))
		},
		Entry("ApiV4Definition", false),
		Entry("ConfigMap", true),
	)

	DescribeTable("a route shared by two Gateways gets one merged object per Gateway",
		func(skipAPIDefinition bool) {
			env.Config.GatewayAPISkipAPIDefinition = skipAPIDefinition
			env.Config.GatewayAPIMatchAcrossRoutes = true
			cli := clientCertCluster(
				clientCertGateway("with", clientCertRef(), false), clientCertGateway("without", nil, false),
				clientCertSecret(clientCertGatewayNS), clientCertRoute("with", "without"),
			)
			reconcileGateway("with")
			reconcileGateway("without")
			reconcileRoute()

			byTag := map[string]map[string]any{}
			for _, object := range programmedFor(cli) {
				Expect(object.Tags).To(HaveLen(1))
				byTag[object.Tags[0]] = object.KeyStore
			}
			Expect(byTag).To(HaveLen(2))
			Expect(byTag["gateways/with"]).To(Equal(mountedKeyStore))
			Expect(byTag["gateways/without"]).To(BeEmpty())
		},
		Entry("ApiV4Definition", false),
		Entry("ConfigMap", true),
	)
})
