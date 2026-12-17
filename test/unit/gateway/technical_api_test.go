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
	"encoding/base64"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/gateway"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appV1 "k8s.io/api/apps/v1"
	coreV1 "k8s.io/api/core/v1"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

var _ = Describe("Gateway technical API credentials", func() {
	const secretName = "gw-technical-api"

	header := func(password string) string {
		return "Basic " + base64.StdEncoding.EncodeToString([]byte(k8s.TechnicalAPIUser+":"+password))
	}

	gatewayContainer := func(template *coreV1.PodTemplateSpec) coreV1.Container {
		for _, c := range template.Spec.Containers {
			if c.Name == k8s.GatewayContainerName {
				return c
			}
		}
		Fail("no gateway container")
		return coreV1.Container{}
	}

	authorization := func(probe *coreV1.Probe) string {
		for _, h := range probe.HTTPGet.HTTPHeaders {
			if h.Name == "Authorization" {
				return h.Value
			}
		}
		return ""
	}

	Describe("SetTechnicalAPICredentials", func() {
		It("reads the password from the Secret and sends it from every probe", func() {
			template := k8s.DefaultGatewayPodTemplate.DeepCopy()

			k8s.SetTechnicalAPICredentials(template, secretName, "s3cret")

			container := gatewayContainer(template)
			Expect(container.Env).To(ContainElement(coreV1.EnvVar{
				Name: k8s.TechnicalAPIPasswordEnv,
				ValueFrom: &coreV1.EnvVarSource{SecretKeyRef: &coreV1.SecretKeySelector{
					LocalObjectReference: coreV1.LocalObjectReference{Name: secretName},
					Key:                  k8s.TechnicalAPIPasswordKey,
				}},
			}))
			Expect(authorization(container.LivenessProbe)).To(Equal(header("s3cret")))
			Expect(authorization(container.ReadinessProbe)).To(Equal(header("s3cret")))
			Expect(authorization(container.StartupProbe)).To(Equal(header("s3cret")))
		})

		It("does not change the shared default probes", func() {
			template := k8s.DefaultGatewayPodTemplate.DeepCopy()

			k8s.SetTechnicalAPICredentials(template, secretName, "s3cret")

			Expect(authorization(k8s.DefaultReadinessProbe)).To(Equal(header("admin")))
		})

		It("leaves a template that sets the password variable to its user", func() {
			template := k8s.DefaultGatewayPodTemplate.DeepCopy()
			for i := range template.Spec.Containers {
				if template.Spec.Containers[i].Name == k8s.GatewayContainerName {
					template.Spec.Containers[i].Env = append(template.Spec.Containers[i].Env, coreV1.EnvVar{
						Name: "GRAVITEE_SERVICES_CORE_HTTP_AUTHENTICATION_USERS_ADMIN", Value: "mine",
					})
				}
			}

			k8s.SetTechnicalAPICredentials(template, secretName, "s3cret")

			container := gatewayContainer(template)
			Expect(container.Env).To(HaveLen(1))
			Expect(authorization(container.ReadinessProbe)).To(Equal(header("admin")))
		})

		It("sends the password from a probe that names the technical API port", func() {
			template := k8s.DefaultGatewayPodTemplate.DeepCopy()
			for i := range template.Spec.Containers {
				if template.Spec.Containers[i].Name == k8s.GatewayContainerName {
					c := &template.Spec.Containers[i]
					c.Ports = append(c.Ports, coreV1.ContainerPort{Name: "technical", ContainerPort: k8s.DefaultProbePort})
					probe := c.LivenessProbe.DeepCopy()
					probe.HTTPGet.Port = intstr.FromString("technical")
					c.LivenessProbe = probe
				}
			}

			k8s.SetTechnicalAPICredentials(template, secretName, "s3cret")

			Expect(authorization(gatewayContainer(template).LivenessProbe)).To(Equal(header("s3cret")))
		})

		DescribeTable("sends one Authorization header, whatever the case of the template's",
			func(given, expected []coreV1.HTTPHeader) {
				template := k8s.DefaultGatewayPodTemplate.DeepCopy()
				for i := range template.Spec.Containers {
					if template.Spec.Containers[i].Name == k8s.GatewayContainerName {
						probe := template.Spec.Containers[i].ReadinessProbe.DeepCopy()
						probe.HTTPGet.HTTPHeaders = given
						template.Spec.Containers[i].ReadinessProbe = probe
					}
				}

				k8s.SetTechnicalAPICredentials(template, secretName, "s3cret")

				Expect(gatewayContainer(template).ReadinessProbe.HTTPGet.HTTPHeaders).To(Equal(expected))
			},
			Entry("lowercase",
				[]coreV1.HTTPHeader{{Name: "X-First", Value: "1"}, {Name: "authorization", Value: "old"}, {Name: "X-Last", Value: "2"}},
				[]coreV1.HTTPHeader{
					{Name: "X-First", Value: "1"}, {Name: "Authorization", Value: header("s3cret")}, {Name: "X-Last", Value: "2"},
				}),
			Entry("none",
				[]coreV1.HTTPHeader{{Name: "X-First", Value: "1"}},
				[]coreV1.HTTPHeader{{Name: "X-First", Value: "1"}, {Name: "Authorization", Value: header("s3cret")}}),
			Entry("two",
				[]coreV1.HTTPHeader{
					{Name: "Authorization", Value: "old"}, {Name: "X-Last", Value: "2"}, {Name: "AUTHORIZATION", Value: "older"},
				},
				[]coreV1.HTTPHeader{{Name: "Authorization", Value: header("s3cret")}, {Name: "X-Last", Value: "2"}}),
		)

		It("leaves a probe on another port alone", func() {
			template := k8s.DefaultGatewayPodTemplate.DeepCopy()
			for i := range template.Spec.Containers {
				if template.Spec.Containers[i].Name == k8s.GatewayContainerName {
					probe := template.Spec.Containers[i].LivenessProbe.DeepCopy()
					probe.HTTPGet.Port = intstr.FromInt32(8080)
					probe.HTTPGet.HTTPHeaders = nil
					template.Spec.Containers[i].LivenessProbe = probe
				}
			}

			k8s.SetTechnicalAPICredentials(template, secretName, "s3cret")

			Expect(gatewayContainer(template).LivenessProbe.HTTPGet.HTTPHeaders).To(BeEmpty())
		})
	})

	DescribeTable("IsTechnicalAPISecret",
		func(namespace, name string, expected bool) {
			gw := &gwAPIv1.Gateway{ObjectMeta: metaV1.ObjectMeta{Name: "gw", Namespace: "default"}}
			secret := &coreV1.Secret{ObjectMeta: metaV1.ObjectMeta{Name: name, Namespace: namespace}}

			Expect(k8s.IsTechnicalAPISecret(secret, gw)).To(Equal(expected))
		},
		Entry("the Secret of the Gateway", "default", secretName, true),
		Entry("another Secret of its namespace", "default", "gw-tls", false),
		Entry("a Secret of that name in another namespace", "other", secretName, false),
	)

	Describe("EnsureTechnicalAPISecret", func() {
		ctx := context.Background()

		var cli client.Client

		gw := func() *gateway.Gateway {
			return gateway.WrapGateway(&gwAPIv1.Gateway{
				TypeMeta:   metaV1.TypeMeta{APIVersion: gwAPIv1.GroupVersion.String(), Kind: "Gateway"},
				ObjectMeta: metaV1.ObjectMeta{Name: "gw", Namespace: "default", UID: "gw-uid"},
			})
		}

		register := func(objects ...client.Object) {
			cli = registerFakeClient(objects...)
		}

		It("creates a random password once and keeps it", func() {
			register()

			first, err := k8s.EnsureTechnicalAPISecret(ctx, gw())
			Expect(err).ToNot(HaveOccurred())
			Expect(len(first)).To(BeNumerically(">=", 40))
			Expect(first).ToNot(Equal("admin"))

			second, err := k8s.EnsureTechnicalAPISecret(ctx, gw())
			Expect(err).ToNot(HaveOccurred())
			Expect(second).To(Equal(first))

			secret := &coreV1.Secret{}
			Expect(cli.Get(ctx, types.NamespacedName{Namespace: "default", Name: secretName}, secret)).To(Succeed())
			Expect(secret.OwnerReferences).To(ConsistOf(HaveField("UID", types.UID("gw-uid"))))
		})

		It("wires the password into the Deployment of the Gateway", func() {
			register()

			Expect(k8s.DeployGateway(ctx, gw(), &v1alpha1.GatewayClassParameters{})).To(Succeed())

			password, err := k8s.EnsureTechnicalAPISecret(ctx, gw())
			Expect(err).ToNot(HaveOccurred())
			deployment := &appV1.Deployment{}
			Expect(cli.Get(ctx, types.NamespacedName{Namespace: "default", Name: "gw"}, deployment)).To(Succeed())
			container := gatewayContainer(&deployment.Spec.Template)
			Expect(container.Env).To(ContainElement(HaveField("Name", k8s.TechnicalAPIPasswordEnv)))
			Expect(authorization(container.ReadinessProbe)).To(Equal(header(password)))
		})

		It("refuses a Secret without a password", func() {
			register(&coreV1.Secret{
				ObjectMeta: metaV1.ObjectMeta{Name: secretName, Namespace: "default"},
				Data:       map[string][]byte{"other": []byte("value")},
			})

			_, err := k8s.EnsureTechnicalAPISecret(ctx, gw())

			Expect(err).To(HaveOccurred())
		})

		It("reads the password of an existing Secret", func() {
			register(&coreV1.Secret{
				ObjectMeta: metaV1.ObjectMeta{Name: secretName, Namespace: "default"},
				Data:       map[string][]byte{"password": []byte("rotated")},
			})

			Expect(k8s.EnsureTechnicalAPISecret(ctx, gw())).To(Equal("rotated"))
		})
	})
})
