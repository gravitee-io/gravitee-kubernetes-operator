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

package webhook_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	wk "github.com/gravitee-io/gravitee-kubernetes-operator/internal/webhook"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	admissionregistrationV1 "k8s.io/api/admissionregistration/v1"
	coreV1 "k8s.io/api/core/v1"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
)

const token = "t0ken"

func graviteeScheme() *runtime.Scheme {
	scheme := runtime.NewScheme()
	Expect(v1alpha1.AddToScheme(scheme)).To(Succeed())
	return scheme
}

func graviteeResource(resource string) schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: "gravitee.io", Version: "v1alpha1", Resource: resource}
}

var _ = Describe("Serving webhooks under the path token", func() {
	post := func(server webhook.Server, path string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, path, strings.NewReader("{}"))
		server.WebhookMux().ServeHTTP(recorder, request)
		return recorder
	}

	var server webhook.Server

	BeforeEach(func() {
		server = wk.NewPathTokenServer(webhook.NewServer(webhook.Options{}), token)
		server.Register("/validate-gravitee-io-v1alpha1-apidefinition", http.HandlerFunc(
			func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("handled")) },
		))
	})

	It("serves a webhook under the token", func() {
		response := post(server, "/"+token+"/validate-gravitee-io-v1alpha1-apidefinition")

		Expect(response.Code).To(Equal(http.StatusOK))
		Expect(response.Body.String()).To(Equal("handled"))
	})

	It("does not serve a webhook without the token", func() {
		Expect(post(server, "/validate-gravitee-io-v1alpha1-apidefinition").Code).To(Equal(http.StatusNotFound))
	})

	It("does not serve a webhook under another token", func() {
		Expect(post(server, "/other/validate-gravitee-io-v1alpha1-apidefinition").Code).To(Equal(http.StatusNotFound))
	})
})

var _ = Describe("Webhook paths", func() {
	paths := wk.NewPaths(graviteeScheme(), token)

	DescribeTable("match the paths controller-runtime registers for every webhook of the chart",
		func(operation wk.Operation, resource, registered string) {
			path, err := paths.For(operation, graviteeResource(resource))

			Expect(err).NotTo(HaveOccurred())
			Expect(path).To(Equal("/" + token + registered))
		},
		Entry("apidefinitions (validation)", wk.Validate, "apidefinitions", "/validate-gravitee-io-v1alpha1-apidefinition"),
		Entry("apiv4definitions (validation)", wk.Validate, "apiv4definitions", "/validate-gravitee-io-v1alpha1-apiv4definition"),
		Entry("applications (validation)", wk.Validate, "applications", "/validate-gravitee-io-v1alpha1-application"),
		Entry("apiresources (validation)", wk.Validate, "apiresources", "/validate-gravitee-io-v1alpha1-apiresource"),
		Entry("managementcontexts (validation)", wk.Validate, "managementcontexts", "/validate-gravitee-io-v1alpha1-managementcontext"),
		Entry("amcontexts (validation)", wk.Validate, "amcontexts", "/validate-gravitee-io-v1alpha1-amcontext"),
		Entry("amsecuritydomains (validation)", wk.Validate, "amsecuritydomains", "/validate-gravitee-io-v1alpha1-amsecuritydomain"),
		Entry("amidentityproviders (validation)", wk.Validate, "amidentityproviders", "/validate-gravitee-io-v1alpha1-amidentityprovider"),
		Entry("amcertificates (validation)", wk.Validate, "amcertificates", "/validate-gravitee-io-v1alpha1-amcertificate"),
		Entry("amreporters (validation)", wk.Validate, "amreporters", "/validate-gravitee-io-v1alpha1-amreporter"),
		Entry("amapplications (validation)", wk.Validate, "amapplications", "/validate-gravitee-io-v1alpha1-amapplication"),
		Entry("amclientsecrets (validation)", wk.Validate, "amclientsecrets", "/validate-gravitee-io-v1alpha1-amclientsecret"),
		Entry("subscriptions (validation)", wk.Validate, "subscriptions", "/validate-gravitee-io-v1alpha1-subscription"),
		Entry("groups (validation)", wk.Validate, "groups", "/validate-gravitee-io-v1alpha1-group"),
		Entry("dictionaries (validation)", wk.Validate, "dictionaries", "/validate-gravitee-io-v1alpha1-dictionary"),
		Entry("portals (validation)", wk.Validate, "portals", "/validate-gravitee-io-v1alpha1-portal"),
		Entry("portallistings (validation)", wk.Validate, "portallistings", "/validate-gravitee-io-v1alpha1-portallisting"),
		Entry("portallinks (validation)", wk.Validate, "portallinks", "/validate-gravitee-io-v1alpha1-portallink"),
		Entry("documentations (validation)", wk.Validate, "documentations", "/validate-gravitee-io-v1alpha1-documentation"),
		Entry("portalthemes (validation)", wk.Validate, "portalthemes", "/validate-gravitee-io-v1alpha1-portaltheme"),
		Entry("catalogmcpservers (validation)", wk.Validate, "catalogmcpservers", "/validate-gravitee-io-v1alpha1-catalogmcpserver"),
		Entry("mcpproxies (validation)", wk.Validate, "mcpproxies", "/validate-gravitee-io-v1alpha1-mcpproxy"),
		Entry("authzpdps (validation)", wk.Validate, "authzpdps", "/validate-gravitee-io-v1alpha1-authzpdp"),
		Entry("authzschemas (validation)", wk.Validate, "authzschemas", "/validate-gravitee-io-v1alpha1-authzschema"),
		Entry("authzentities (validation)", wk.Validate, "authzentities", "/validate-gravitee-io-v1alpha1-authzentity"),
		Entry("authzpolicies (validation)", wk.Validate, "authzpolicies", "/validate-gravitee-io-v1alpha1-authzpolicy"),
		Entry("sharedpolicygroups (validation)", wk.Validate, "sharedpolicygroups", "/validate-gravitee-io-v1alpha1-sharedpolicygroup"),
		Entry("managementcontexts (mutation)", wk.Mutate, "managementcontexts", "/mutate-gravitee-io-v1alpha1-managementcontext"),
		Entry("subscriptions (mutation)", wk.Mutate, "subscriptions", "/mutate-gravitee-io-v1alpha1-subscription"),
		Entry("groups (mutation)", wk.Mutate, "groups", "/mutate-gravitee-io-v1alpha1-group"),
		Entry("dictionaries (mutation)", wk.Mutate, "dictionaries", "/mutate-gravitee-io-v1alpha1-dictionary"),
		Entry("portals (mutation)", wk.Mutate, "portals", "/mutate-gravitee-io-v1alpha1-portal"),
		Entry("portallistings (mutation)", wk.Mutate, "portallistings", "/mutate-gravitee-io-v1alpha1-portallisting"),
		Entry("portallinks (mutation)", wk.Mutate, "portallinks", "/mutate-gravitee-io-v1alpha1-portallink"),
		Entry("documentations (mutation)", wk.Mutate, "documentations", "/mutate-gravitee-io-v1alpha1-documentation"),
		Entry("portalthemes (mutation)", wk.Mutate, "portalthemes", "/mutate-gravitee-io-v1alpha1-portaltheme"),
		Entry("catalogmcpservers (mutation)", wk.Mutate, "catalogmcpservers", "/mutate-gravitee-io-v1alpha1-catalogmcpserver"),
		Entry("mcpproxies (mutation)", wk.Mutate, "mcpproxies", "/mutate-gravitee-io-v1alpha1-mcpproxy"),
		Entry("authzpdps (mutation)", wk.Mutate, "authzpdps", "/mutate-gravitee-io-v1alpha1-authzpdp"),
		Entry("authzschemas (mutation)", wk.Mutate, "authzschemas", "/mutate-gravitee-io-v1alpha1-authzschema"),
		Entry("authzentities (mutation)", wk.Mutate, "authzentities", "/mutate-gravitee-io-v1alpha1-authzentity"),
		Entry("authzpolicies (mutation)", wk.Mutate, "authzpolicies", "/mutate-gravitee-io-v1alpha1-authzpolicy"),
	)

	It("fails for a resource the operator does not serve", func() {
		_, err := paths.For(wk.Validate, graviteeResource("unknowns"))

		Expect(err).To(HaveOccurred())
	})
})

var _ = Describe("Patching the webhook configurations", func() {
	const secretName, namespace = "gko-webhook-cert", "gko"

	var (
		ctx     context.Context
		client  *fake.Clientset
		patcher *wk.Patcher
	)

	webhookEntry := func(resource string) admissionregistrationV1.ValidatingWebhook {
		return admissionregistrationV1.ValidatingWebhook{
			Name: "v1alpha1.gravitee.io." + resource,
			ClientConfig: admissionregistrationV1.WebhookClientConfig{
				Service: &admissionregistrationV1.ServiceReference{Name: "gko-webhook", Namespace: namespace},
			},
			Rules: []admissionregistrationV1.RuleWithOperations{{Rule: admissionregistrationV1.Rule{
				APIGroups: []string{"gravitee.io"}, APIVersions: []string{"v1alpha1"}, Resources: []string{resource},
			}}},
		}
	}

	BeforeEach(func() {
		ctx = context.Background()
		client = fake.NewClientset(&coreV1.Secret{
			ObjectMeta: metaV1.ObjectMeta{Name: secretName, Namespace: namespace},
			Data:       map[string][]byte{"ca": []byte("ca"), "cert": []byte("cert"), "key": []byte("key")},
		})
		patcher = wk.NewWebhookPatcherFor(client)
	})

	It("stores a path token in the webhook certificate Secret and keeps it across restarts", func() {
		first, err := patcher.PathToken(ctx, secretName, namespace)
		Expect(err).NotTo(HaveOccurred())
		Expect(first).To(HaveLen(64))

		second, err := patcher.PathToken(ctx, secretName, namespace)
		Expect(err).NotTo(HaveOccurred())
		Expect(second).To(Equal(first))

		secret, err := client.CoreV1().Secrets(namespace).Get(ctx, secretName, metaV1.GetOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(secret.Data).To(HaveKeyWithValue("ca", []byte("ca")))
	})

	It("sets the CA bundle and the token path of every mutating webhook", func() {
		configurations := client.AdmissionregistrationV1().MutatingWebhookConfigurations()
		entry := webhookEntry("managementcontexts")
		_, err := configurations.Create(ctx, &admissionregistrationV1.MutatingWebhookConfiguration{
			ObjectMeta: metaV1.ObjectMeta{Name: "gko-mutating"},
			Webhooks: []admissionregistrationV1.MutatingWebhook{
				{Name: entry.Name, ClientConfig: entry.ClientConfig, Rules: entry.Rules},
			},
		}, metaV1.CreateOptions{})
		Expect(err).NotTo(HaveOccurred())

		paths := wk.NewPaths(graviteeScheme(), token)
		Expect(patcher.UpdateMutatingWebhooks(ctx, "gko-mutating", secretName, namespace, paths)).To(Succeed())

		patched, err := configurations.Get(ctx, "gko-mutating", metaV1.GetOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(*patched.Webhooks[0].ClientConfig.Service.Path).
			To(Equal("/" + token + "/mutate-gravitee-io-v1alpha1-managementcontext"))
		Expect(patched.Webhooks[0].ClientConfig.CABundle).To(Equal([]byte("ca")))
	})

	DescribeTable("refuses a webhook it cannot derive a path for",
		func(change func(*admissionregistrationV1.ValidatingWebhook)) {
			entry := webhookEntry("apidefinitions")
			change(&entry)
			_, err := client.AdmissionregistrationV1().ValidatingWebhookConfigurations().Create(ctx,
				&admissionregistrationV1.ValidatingWebhookConfiguration{
					ObjectMeta: metaV1.ObjectMeta{Name: "gko-validating"},
					Webhooks:   []admissionregistrationV1.ValidatingWebhook{entry},
				}, metaV1.CreateOptions{})
			Expect(err).NotTo(HaveOccurred())

			paths := wk.NewPaths(graviteeScheme(), token)
			Expect(patcher.UpdateValidatingWebhooks(ctx, "gko-validating", secretName, namespace, paths)).
				To(MatchError(ContainSubstring(entry.Name)))
		},
		Entry("no service", func(entry *admissionregistrationV1.ValidatingWebhook) { entry.ClientConfig.Service = nil }),
		Entry("no rule", func(entry *admissionregistrationV1.ValidatingWebhook) { entry.Rules = nil }),
		Entry("an unknown resource", func(entry *admissionregistrationV1.ValidatingWebhook) {
			entry.Rules[0].Resources = []string{"unknowns"}
		}),
	)

	It("sets the CA bundle and the token path of every webhook", func() {
		configurations := client.AdmissionregistrationV1().ValidatingWebhookConfigurations()
		_, err := configurations.Create(ctx, &admissionregistrationV1.ValidatingWebhookConfiguration{
			ObjectMeta: metaV1.ObjectMeta{Name: "gko-validating"},
			Webhooks: []admissionregistrationV1.ValidatingWebhook{
				webhookEntry("apidefinitions"), webhookEntry("sharedpolicygroups"),
			},
		}, metaV1.CreateOptions{})
		Expect(err).NotTo(HaveOccurred())

		paths := wk.NewPaths(graviteeScheme(), token)
		Expect(patcher.UpdateValidatingWebhooks(ctx, "gko-validating", secretName, namespace, paths)).To(Succeed())

		patched, err := configurations.Get(ctx, "gko-validating", metaV1.GetOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(*patched.Webhooks[0].ClientConfig.Service.Path).
			To(Equal("/" + token + "/validate-gravitee-io-v1alpha1-apidefinition"))
		Expect(*patched.Webhooks[1].ClientConfig.Service.Path).
			To(Equal("/" + token + "/validate-gravitee-io-v1alpha1-sharedpolicygroup"))
		Expect(patched.Webhooks[0].ClientConfig.CABundle).To(Equal([]byte("ca")))
	})
})
