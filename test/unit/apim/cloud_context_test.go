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
	"encoding/base64"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/management"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	apimgroup "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/group"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s/dynamic"
)

// cloudObjects are what the cluster stub serves for Gravitee Cloud contexts the admission webhook did not
// complete: Secrets holding a Cloud token, and ManagementContexts with only spec.cloud.secretRef.
var cloudObjects = map[string]string{
	"/api/v1/namespaces/gravitee/secrets/cloud-token": secretBody("cloud-token",
		cloudToken("cloud-org", []string{"cloud-env"}, "eu")),
	"/api/v1/namespaces/gravitee/secrets/cloud-token-two-envs": secretBody("cloud-token-two-envs",
		cloudToken("cloud-org", []string{"env-a", "env-b"}, "eu")),
	"/apis/gravitee.io/v1alpha1/namespaces/gravitee/managementcontexts/cloud-ctx": cloudContextBody(
		"cloud-ctx", "cloud-token"),
	"/apis/gravitee.io/v1alpha1/namespaces/gravitee/managementcontexts/cloud-ctx-two-envs": cloudContextBody(
		"cloud-ctx-two-envs", "cloud-token-two-envs"),
}

// contextRefObjects are what the cluster stub serves for the context reference specs: a context whose
// credentials Secret exists, and one whose Secret was deleted.
var contextRefObjects = map[string]string{
	"/api/v1/namespaces/gravitee/secrets/apim-token": `{"apiVersion":"v1","kind":"Secret",` +
		`"metadata":{"name":"apim-token","namespace":"gravitee"},` +
		`"data":{"bearerToken":"` + base64.StdEncoding.EncodeToString([]byte("token")) + `"}}`,
	"/apis/gravitee.io/v1alpha1/namespaces/gravitee/managementcontexts/token-ctx": secretRefContextBody(
		"token-ctx", "apim-token"),
	"/apis/gravitee.io/v1alpha1/namespaces/gravitee/managementcontexts/deleted-token-ctx": secretRefContextBody(
		"deleted-token-ctx", "deleted-token"),
}

func secretRefContextBody(name, secret string) string {
	return `{"apiVersion":"gravitee.io/v1alpha1","kind":"ManagementContext",` +
		`"metadata":{"name":"` + name + `","namespace":"gravitee"},` +
		`"spec":{"baseUrl":"http://apim.example.com","organizationId":"DEFAULT","environmentId":"DEFAULT",` +
		`"auth":{"secretRef":{"name":"` + secret + `"}}}}`
}

// forbiddenSecretPath is a Secret the cluster stub refuses to read (403), as RBAC would.
const forbiddenSecretPath = "/api/v1/namespaces/gravitee/secrets/forbidden-token"

func secretBody(name, token string) string {
	return `{"apiVersion":"v1","kind":"Secret","metadata":{"name":"` + name + `","namespace":"gravitee"},` +
		`"data":{"cloudToken":"` + base64.StdEncoding.EncodeToString([]byte(token)) + `"}}`
}

func cloudContextBody(name, secret string) string {
	return `{"apiVersion":"gravitee.io/v1alpha1","kind":"ManagementContext",` +
		`"metadata":{"name":"` + name + `","namespace":"gravitee"},` +
		`"spec":{"cloud":{"secretRef":{"name":"` + secret + `"}}}}`
}

// cloudOnlyContext is a Gravitee Cloud context as stored without the admission webhook: no URL,
// organization, environment or auth.
func cloudOnlyContext(cloud *management.Cloud) *v1alpha1.ManagementContext {
	return &v1alpha1.ManagementContext{
		ObjectMeta: metav1.ObjectMeta{Name: "cloud-ctx", Namespace: "gravitee"},
		Spec:       v1alpha1.ManagementContextSpec{Context: &management.Context{Cloud: cloud}},
	}
}

func cloudSecretRef(name string) *management.Cloud {
	return &management.Cloud{SecretRef: &refs.NamespacedName{Name: name}}
}

func cloudContextRef(name string) *refs.NamespacedName {
	return &refs.NamespacedName{Name: name, Namespace: "gravitee"}
}

var _ = Describe("Gravitee Cloud context not completed by the admission webhook", func() {
	var ctx context.Context

	BeforeEach(func() {
		ctx = context.Background()
	})

	It("says a missing Cloud token Secret does not exist", func() {
		err := apim.ApplyCloudDefaults(ctx, cloudOnlyContext(cloudSecretRef("missing-token")))
		Expect(err).To(MatchError("secret [gravitee/missing-token] doesn't exist in the cluster"))
	})

	It("gives the reason when the Cloud token Secret cannot be read", func() {
		err := apim.ApplyCloudDefaults(ctx, cloudOnlyContext(cloudSecretRef("forbidden-token")))
		Expect(err).To(MatchError(ContainSubstring("cannot read secret [gravitee/forbidden-token]: ")))
		Expect(err).To(MatchError(ContainSubstring("is forbidden")))
	})

	It("injects secrets without panicking when the context has no auth", func() {
		mctx := cloudOnlyContext(cloudSecretRef("cloud-token"))

		Expect(func() {
			_, err := dynamic.InjectSecretIfAny(ctx, mctx)
			Expect(err).ToNot(HaveOccurred())
		}).ToNot(Panic())
		Expect(mctx.Spec.Auth).To(BeNil())
	})

	Describe("legacy APIM client", func() {
		It("reads the organization and environment from the Cloud token", func() {
			client, err := apim.FromContextRef(ctx, cloudContextRef("cloud-ctx"), "gravitee")
			Expect(err).ToNot(HaveOccurred())
			Expect(client.OrgID()).To(Equal("cloud-org"))
			Expect(client.EnvID()).To(Equal("cloud-env"))
		})

		It("requires an environment when the Cloud token grants several", func() {
			_, err := apim.FromContextRef(ctx, cloudContextRef("cloud-ctx-two-envs"), "gravitee")
			Expect(err).To(MatchError(ContainSubstring("more than one environment")))
		})

		It("sends the Cloud token to the token's organization and environment", func() {
			fake := newFakeAutomationAPI()
			DeferCleanup(fake.Close)
			mctx := cloudOnlyContext(cloudSecretRef("cloud-token"))
			mctx.Spec.BaseUrl = fake.URL

			client, err := apim.FromContext(ctx, mctx, "gravitee")
			Expect(err).ToNot(HaveOccurred())
			_, _ = client.Env.Get()

			req := fake.lastRequest()
			Expect(req.Path).To(HavePrefix("/apim/rest/"))
			Expect(req.Path).To(ContainSubstring("/organizations/cloud-org/environments/cloud-env"))
			Expect(req.Authorization).To(Equal("Bearer " + cloudToken("cloud-org", []string{"cloud-env"}, "eu")))
		})

		It("sends the same request for a context the admission webhook already completed", func() {
			fake := newFakeAutomationAPI()
			DeferCleanup(fake.Close)
			mctx := cloudOnlyContext(cloudSecretRef("cloud-token"))
			mctx.Spec.BaseUrl = fake.URL
			mctx.Spec.OrgID, mctx.Spec.EnvID = "cloud-org", "cloud-env"
			mctx.Spec.Auth = &management.Auth{SecretRef: &refs.NamespacedName{Name: "cloud-token"}}

			client, err := apim.FromContext(ctx, mctx, "gravitee")
			Expect(err).ToNot(HaveOccurred())
			_, _ = client.Env.Get()

			req := fake.lastRequest()
			Expect(req.Path).To(HavePrefix("/apim/rest/"))
			Expect(req.Path).To(ContainSubstring("/organizations/cloud-org/environments/cloud-env"))
			Expect(req.Authorization).To(Equal("Bearer " + cloudToken("cloud-org", []string{"cloud-env"}, "eu")))
		})
	})

	Describe("APIM SDK client", func() {
		var fake *fakeAutomationAPI

		BeforeEach(func() {
			fake = newFakeAutomationAPI()
			DeferCleanup(fake.Close)
		})

		upsertDevelopers := func(mctx *v1alpha1.ManagementContext) *apim.SDKClient {
			GinkgoHelper()
			client, err := apim.NewSDKClient(ctx, mctx)
			Expect(err).ToNot(HaveOccurred())
			_, err = apimgroup.Upsert(ctx, client, toDTO(developers()))
			Expect(err).ToNot(HaveOccurred())
			return client
		}

		It("reads the token from the Cloud secret", func() {
			mctx := cloudOnlyContext(cloudSecretRef("cloud-token"))
			mctx.Spec.BaseUrl = fake.URL

			client := upsertDevelopers(mctx)

			req := fake.lastRequest()
			Expect(req.Path).To(Equal("/apim/automation/organizations/cloud-org/environments/cloud-env/groups"))
			Expect(req.Authorization).To(Equal("Bearer " + cloudToken("cloud-org", []string{"cloud-env"}, "eu")))
			Expect(client.GetOrgID()).To(Equal("cloud-org"))
			Expect(client.GetEnvID()).To(Equal("cloud-env"))
		})

		It("reads the token inline", func() {
			token := cloudToken("cloud-org", []string{"cloud-env"}, "eu")
			mctx := cloudOnlyContext(&management.Cloud{Token: token})
			mctx.Spec.BaseUrl = fake.URL

			upsertDevelopers(mctx)

			req := fake.lastRequest()
			Expect(req.Path).To(Equal("/apim/automation/organizations/cloud-org/environments/cloud-env/groups"))
			Expect(req.Authorization).To(Equal("Bearer " + token))
		})

		It("targets the token's Cloud gate when the context has no URL", func() {
			client, err := apim.NewSDKClient(ctx, cloudOnlyContext(cloudSecretRef("cloud-token")))
			Expect(err).ToNot(HaveOccurred())
			Expect(client.Context.GetURL()).To(Equal("https://eu.cloudgate.gravitee.io"))
			Expect(client.Context.GetPath()).To(BeNil())
		})

		It("keeps the context path behind the token's Cloud gate when the context has no URL", func() {
			mctx := cloudOnlyContext(cloudSecretRef("cloud-token"))
			mctx.Spec.Path = new("/custom")
			client, err := apim.NewSDKClient(ctx, mctx)
			Expect(err).ToNot(HaveOccurred())
			Expect(client.Context.GetURL()).To(Equal("https://eu.cloudgate.gravitee.io"))
			Expect(client.Context.GetPath()).To(HaveValue(Equal("/custom")))
		})

		It("requires an environment when the Cloud token grants several", func() {
			_, err := apim.NewSDKClient(ctx, cloudOnlyContext(cloudSecretRef("cloud-token-two-envs")))
			Expect(err).To(MatchError(ContainSubstring("more than one environment")))
		})

		It("words a missing Cloud token Secret as the legacy client does", func() {
			_, err := apim.NewSDKClient(ctx, cloudOnlyContext(cloudSecretRef("missing-token")))
			Expect(err).To(MatchError("secret [gravitee/missing-token] doesn't exist in the cluster"))
		})

		It("refuses an environment the Cloud token does not grant", func() {
			mctx := cloudOnlyContext(cloudSecretRef("cloud-token"))
			mctx.Spec.EnvID = "other-env"
			_, err := apim.NewSDKClient(ctx, mctx)
			Expect(err).To(MatchError(ContainSubstring("cloud token does not contain environment [other-env]")))
		})
	})
})
