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

package apim_test

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/application"
	apimapp "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/application"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s/dynamic"
)

var _ = Describe("Application certificate refs to another namespace", func() {
	const pem = "-----BEGIN CERTIFICATE-----"

	withCertificateRef := func(kind, namespace string) *application.Setting {
		return &application.Setting{
			TLS: &application.TLSSettings{
				ClientCertificates: []application.ClientCertificate{
					{Ref: &application.CertificateRef{Kind: kind, Name: "cert", Namespace: namespace, Key: "tls.crt"}},
				},
			},
		}
	}

	resolve := func(settings *application.Setting) error {
		return apimapp.ResolveClientCertificates(context.Background(), settings, "default", "app")
	}

	deny := func(secrets, configMaps bool) {
		previousSecrets, previousConfigMaps :=
			env.Config.DenyCrossNamespaceSecretRefs, env.Config.DenyCrossNamespaceConfigMapRefs
		env.Config.DenyCrossNamespaceSecretRefs, env.Config.DenyCrossNamespaceConfigMapRefs = secrets, configMaps
		DeferCleanup(func() {
			env.Config.DenyCrossNamespaceSecretRefs, env.Config.DenyCrossNamespaceConfigMapRefs =
				previousSecrets, previousConfigMaps
		})
	}

	BeforeEach(func() {
		k8s.RegisterClient(fake.NewClientBuilder().WithObjects(
			&corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{Name: "cert", Namespace: "platform"},
				Data:       map[string][]byte{"tls.crt": []byte(pem)},
			},
			&corev1.ConfigMap{
				ObjectMeta: metav1.ObjectMeta{Name: "cert", Namespace: "platform"},
				Data:       map[string]string{"tls.crt": pem},
			},
			&corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{Name: "cert", Namespace: "default"},
				Data:       map[string][]byte{"tls.crt": []byte(pem)},
			},
			&corev1.ConfigMap{
				ObjectMeta: metav1.ObjectMeta{Name: "cert", Namespace: "default"},
				Data:       map[string]string{"tls.crt": pem},
			},
		).Build())
	})

	DescribeTable("resolves them when refs to that kind are allowed",
		func(kind string, denySecrets, denyConfigMaps bool) {
			deny(denySecrets, denyConfigMaps)
			settings := withCertificateRef(kind, "platform")

			Expect(resolve(settings)).To(Succeed())
			Expect(settings.TLS.ClientCertificates[0].Content).To(Equal(pem))
		},
		Entry("Secret, by default", "secrets", false, false),
		Entry("ConfigMap, by default", "configmaps", false, false),
		Entry("Secret, when only ConfigMap refs are denied", "secrets", false, true),
		Entry("ConfigMap, when only Secret refs are denied", "configmaps", true, false),
	)

	DescribeTable("refuses them when refs to that kind are denied",
		func(kind, name string, denySecrets, denyConfigMaps bool) {
			deny(denySecrets, denyConfigMaps)
			settings := withCertificateRef(kind, "platform")

			err := resolve(settings)

			Expect(err).To(MatchError(dynamic.ErrRefInOtherNamespace))
			Expect(err).To(MatchError(ContainSubstring(
				name + " [platform/cert] is not in namespace [default]: cross-namespace " + name + " refs are denied")))
			Expect(settings.TLS.ClientCertificates[0].Content).To(BeEmpty())
		},
		Entry("Secret", "secrets", "Secret", true, false),
		Entry("Secret, kind left out", "", "Secret", true, false),
		Entry("ConfigMap", "configmaps", "ConfigMap", false, true),
	)

	DescribeTable("resolves a ref in the application's namespace when both kinds are denied",
		func(kind string) {
			deny(true, true)
			settings := withCertificateRef(kind, "default")

			Expect(resolve(settings)).To(Succeed())
			Expect(settings.TLS.ClientCertificates[0].Content).To(Equal(pem))
		},
		Entry("Secret", "secrets"),
		Entry("ConfigMap", "configmaps"),
	)
})
