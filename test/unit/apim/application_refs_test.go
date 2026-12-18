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

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/application"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	apimapp "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/application"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s/dynamic"
)

var _ = Describe("Application ResolveRefs", func() {
	withCertificateFromMissingSecret := func() *v1alpha1.Application {
		app := newApplication("", "", true)
		app.Spec.Settings = &application.Setting{
			TLS: &application.TLSSettings{
				ClientCertificates: []application.ClientCertificate{
					{Ref: &application.CertificateRef{Name: "deleted-cert"}},
				},
			},
		}
		return app
	}

	BeforeEach(func() {
		registerGraviteeK8s()
	})

	It("refuses an application whose certificate Secret is missing", func() {
		app := withCertificateFromMissingSecret()

		Expect(apimapp.ResolveRefs(context.Background(), app, app.Namespace)).To(HaveOccurred())
	})

	It("lets a deleted application go without its certificate Secret, so the delete still reaches APIM", func() {
		app := withCertificateFromMissingSecret()
		now := metav1.Now()
		app.DeletionTimestamp = &now

		Expect(apimapp.ResolveRefs(context.Background(), app, app.Namespace)).To(Succeed())
	})
})

var _ = Describe("Application certificate refs to another namespace", func() {
	const pem = "-----BEGIN CERTIFICATE-----"

	withCertificateRef := func(kind, namespace string) *v1alpha1.Application {
		app := newApplication("", "", true)
		app.Spec.Settings = &application.Setting{
			TLS: &application.TLSSettings{
				ClientCertificates: []application.ClientCertificate{
					{Ref: &application.CertificateRef{Kind: kind, Name: "cert", Namespace: namespace, Key: "tls.crt"}},
				},
			},
		}
		return app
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
		registerGraviteeK8s(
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
		)
	})

	DescribeTable("resolves them when refs to that kind are allowed",
		func(kind string, denySecrets, denyConfigMaps bool) {
			deny(denySecrets, denyConfigMaps)
			app := withCertificateRef(kind, "platform")

			Expect(apimapp.ResolveRefs(context.Background(), app, app.Namespace)).To(Succeed())
			Expect(app.Spec.Settings.TLS.ClientCertificates[0].Content).To(Equal(pem))
		},
		Entry("Secret, by default", "secrets", false, false),
		Entry("ConfigMap, by default", "configmaps", false, false),
		Entry("Secret, when only ConfigMap refs are denied", "secrets", false, true),
		Entry("ConfigMap, when only Secret refs are denied", "configmaps", true, false),
	)

	DescribeTable("refuses them when refs to that kind are denied",
		func(kind, name string, denySecrets, denyConfigMaps bool) {
			deny(denySecrets, denyConfigMaps)
			app := withCertificateRef(kind, "platform")

			err := apimapp.ResolveRefs(context.Background(), app, app.Namespace)

			Expect(err).To(MatchError(dynamic.ErrRefInOtherNamespace))
			Expect(err).To(MatchError(ContainSubstring(
				name + " [platform/cert] is not in namespace [default]: cross-namespace " + name + " refs are denied")))
			Expect(app.Spec.Settings.TLS.ClientCertificates[0].Content).To(BeEmpty())
		},
		Entry("Secret", "secrets", "Secret", true, false),
		Entry("Secret, kind left out", "", "Secret", true, false),
		Entry("ConfigMap", "configmaps", "ConfigMap", false, true),
	)

	DescribeTable("resolves a ref in the application's namespace when both kinds are denied",
		func(kind string) {
			deny(true, true)
			app := withCertificateRef(kind, "default")

			Expect(apimapp.ResolveRefs(context.Background(), app, app.Namespace)).To(Succeed())
			Expect(app.Spec.Settings.TLS.ClientCertificates[0].Content).To(Equal(pem))
		},
		Entry("Secret", "secrets"),
		Entry("ConfigMap", "configmaps"),
	)
})
