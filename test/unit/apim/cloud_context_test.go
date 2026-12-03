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
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/management"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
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

// forbiddenSecretPath is a Secret the cluster stub refuses to read (403), as RBAC would.
const forbiddenSecretPath = "/api/v1/namespaces/gravitee/secrets/forbidden-token"

// cloudToken is an unsigned JWT carrying the claims the Cloud defaulting reads; it does not verify signatures.
func cloudToken(org string, envs []string, cpg string) string {
	enc := base64.RawURLEncoding
	header := enc.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	claims, _ := json.Marshal(map[string]any{"org": org, "envs": envs, "cpg": cpg})
	return header + "." + enc.EncodeToString(claims) + "." + enc.EncodeToString([]byte("signature"))
}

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

// webhookCompletedContext is the context cloudOnlyContext stores once the admission webhook completed it.
func webhookCompletedContext() *v1alpha1.ManagementContext {
	mctx := cloudOnlyContext(cloudSecretRef("cloud-token"))
	mctx.Spec.OrgID, mctx.Spec.EnvID = "cloud-org", "cloud-env"
	mctx.Spec.Auth = &management.Auth{SecretRef: &refs.NamespacedName{Name: "cloud-token"}}
	return mctx
}

func cloudSecretRef(name string) *management.Cloud {
	return &management.Cloud{SecretRef: &refs.NamespacedName{Name: name}}
}

func cloudContextRef(name string) *refs.NamespacedName {
	return &refs.NamespacedName{Name: name, Namespace: "gravitee"}
}

// fakeAPIM records the path and Authorization header of the last request and answers an empty object.
type fakeAPIM struct {
	*httptest.Server
	mu                  sync.Mutex
	path, authorization string
}

func newFakeAPIM() *fakeAPIM {
	f := &fakeAPIM{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.path, f.authorization = r.URL.Path, r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	return f
}

func (f *fakeAPIM) last() (string, string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.path, f.authorization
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

	DescribeTable("sends the Cloud token to the token's organization and environment",
		func(mctx *v1alpha1.ManagementContext) {
			fake := newFakeAPIM()
			DeferCleanup(fake.Close)
			mctx.Spec.BaseUrl = fake.URL

			client, err := apim.FromContext(ctx, mctx, "gravitee")
			Expect(err).ToNot(HaveOccurred())
			_, _ = client.Env.Get()

			path, authorization := fake.last()
			Expect(path).To(HavePrefix("/apim/rest/"))
			Expect(path).To(ContainSubstring("/organizations/cloud-org/environments/cloud-env"))
			Expect(authorization).To(Equal("Bearer " + cloudToken("cloud-org", []string{"cloud-env"}, "eu")))
		},
		Entry("context with only spec.cloud.secretRef", cloudOnlyContext(cloudSecretRef("cloud-token"))),
		Entry("context with only spec.cloud.token",
			cloudOnlyContext(&management.Cloud{Token: cloudToken("cloud-org", []string{"cloud-env"}, "eu")})),
		Entry("context the admission webhook already completed", webhookCompletedContext()),
	)
})
