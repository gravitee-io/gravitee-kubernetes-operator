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

package lifecycle_test

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/base"
	v4 "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/v4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	remotepayload "github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/lifecycle"
)

// answerResponse is an upsert response that carries APIM's answer.
type answerResponse struct {
	Body []byte
}

func (answerResponse) GetOrgID() string { return "" }
func (answerResponse) GetEnvID() string { return "" }

type apiV4Lifecycle = lifecycle.ResourceLifecycle[*v1alpha1.ApiV4Definition, testDTO, *testClient, answerResponse]

func newAPIV4Lifecycle(resp answerResponse) apiV4Lifecycle {
	return apiV4Lifecycle{
		ClientFactory: func(context.Context, *v1alpha1.ApiV4Definition) (*testClient, error) {
			return &testClient{}, nil
		},
		ToDTO: func(api *v1alpha1.ApiV4Definition) (testDTO, error) {
			return testDTO{Key: api.Name, Name: api.Name}, nil
		},
		Upsert: func(context.Context, *testClient, testDTO) (answerResponse, error) {
			return resp, nil
		},
		StoredAnswer: func(resp answerResponse) ([]byte, bool) {
			return resp.Body, resp.Body != nil
		},
	}
}

func answerWith(description string) answerResponse {
	body, err := json.Marshal(map[string]any{"description": description})
	Expect(err).ToNot(HaveOccurred())
	return answerResponse{Body: body}
}

func newAPIV4(name string, annotations map[string]string) *v1alpha1.ApiV4Definition {
	api := &v1alpha1.ApiV4Definition{
		TypeMeta:   metav1.TypeMeta{Kind: "ApiV4Definition", APIVersion: "gravitee.io/v1alpha1"},
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: testNs, Annotations: annotations},
	}
	api.Spec.V4BaseApi = &v4.V4BaseApi{ApiBase: &base.ApiBase{Name: name}}
	return api
}

func newAPIV4Cluster(objects ...client.Object) client.Client {
	scheme := runtime.NewScheme()
	Expect(clientgoscheme.AddToScheme(scheme)).To(Succeed())
	Expect(v1alpha1.AddToScheme(scheme)).To(Succeed())
	cli := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(objects...).
		WithStatusSubresource(&v1alpha1.ApiV4Definition{}).
		Build()
	k8s.RegisterClient(cli)
	return cli
}

func reconcileAPIV4(l apiV4Lifecycle, cli client.Client, name string) *v1alpha1.ApiV4Definition {
	GinkgoHelper()
	req := ctrl.Request{NamespacedName: types.NamespacedName{Namespace: testNs, Name: name}}
	_, err := l.Reconcile(context.Background(), cli, record.NewFakeRecorder(20), req, &v1alpha1.ApiV4Definition{})
	Expect(err).ToNot(HaveOccurred())
	api := &v1alpha1.ApiV4Definition{}
	Expect(cli.Get(context.Background(), req.NamespacedName, api)).To(Succeed())
	return api
}

// oversizedAnswer is an answer whose stored payload would be over the size limit: random bytes do not compress.
func oversizedAnswer() answerResponse {
	GinkgoHelper()
	noise := make([]byte, remotepayload.MaxEncodedSize)
	_, err := rand.Read(noise)
	Expect(err).ToNot(HaveOccurred())
	return answerWith(base64.StdEncoding.EncodeToString(noise))
}

func decodedDescription(payload string) string {
	GinkgoHelper()
	var stored map[string]any
	Expect(remotepayload.Decode(payload, &stored)).To(Succeed())
	return stored["description"].(string)
}

var _ = Describe("ResourceLifecycle.Reconcile stores APIM's answer", func() {
	DescribeTable("after a write, whatever drift detection says",
		func(annotations map[string]string) {
			answer := answerWith("Orders v1")
			cli := newAPIV4Cluster(newAPIV4("api", annotations))

			api := reconcileAPIV4(newAPIV4Lifecycle(answer), cli, "api")

			Expect(decodedDescription(api.GetRemotePayload())).To(Equal("Orders v1"))
		},
		Entry("with drift detection on", map[string]string{core.DriftDetectionAnnotation: env.TrueString}),
		Entry("with drift detection off", map[string]string{core.DriftDetectionAnnotation: env.FalseString}),
	)

	It("replaces the answer of the previous write", func() {
		previous := newAPIV4("api", nil)
		previous.SetRemotePayload("previous")
		cli := newAPIV4Cluster(previous)

		api := reconcileAPIV4(newAPIV4Lifecycle(answerWith("Orders v2")), cli, "api")

		Expect(decodedDescription(api.GetRemotePayload())).To(Equal("Orders v2"))
	})

	It("keeps nothing when the answer is over the size limit, and says drift detection is off for the resource", func() {
		cli := newAPIV4Cluster(newAPIV4("api", nil))

		api := reconcileAPIV4(newAPIV4Lifecycle(oversizedAnswer()), cli, "api")

		Expect(api.GetRemotePayload()).To(BeEmpty())
		Expect(api.GetConditions()).To(HaveKeyWithValue(k8s.ConditionDriftDetection, And(
			HaveField("Status", metav1.ConditionFalse),
			HaveField("Reason", k8s.ReasonAnswerTooLarge),
			HaveField("Message", "drift detection is off for this resource: APIM's answer to the last write is "+
				"larger than 256 KiB once compressed, too large to keep in the status"),
		)))
		Expect(api.GetConditions()[k8s.ConditionAccepted].Status).To(Equal(metav1.ConditionTrue))
	})

	It("stores the answer again and clears the condition once an answer fits under the limit", func() {
		cli := newAPIV4Cluster(newAPIV4("api", nil))
		reconcileAPIV4(newAPIV4Lifecycle(oversizedAnswer()), cli, "api")

		api := reconcileAPIV4(newAPIV4Lifecycle(answerWith("Orders v2")), cli, "api")

		Expect(decodedDescription(api.GetRemotePayload())).To(Equal("Orders v2"))
		Expect(api.GetConditions()).ToNot(HaveKey(k8s.ConditionDriftDetection))
	})

	It("stores nothing when the resource resolved a secret with drift detection off: APIM's answer would hold its value", func() {
		templating := env.Config.EnableTemplating
		env.Config.EnableTemplating = true
		DeferCleanup(func() { env.Config.EnableTemplating = templating })
		api := newAPIV4("api", map[string]string{core.DriftDetectionAnnotation: env.FalseString})
		api.Spec.Description = new("[[ secret `client/token` ]]")
		api.SetRemotePayload("previous")
		cli := newAPIV4Cluster(api, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "client", Namespace: testNs},
			Data:       map[string][]byte{"token": []byte("s3cr3t")},
		})

		stored := reconcileAPIV4(newAPIV4Lifecycle(answerWith("s3cr3t")), cli, "api")

		Expect(stored.GetRemotePayload()).To(BeEmpty())
	})

	It("stores nothing when the upsert reached no remote", func() {
		previous := newAPIV4("api", nil)
		previous.SetRemotePayload("previous")
		cli := newAPIV4Cluster(previous)

		api := reconcileAPIV4(newAPIV4Lifecycle(answerResponse{}), cli, "api")

		Expect(api.GetRemotePayload()).To(BeEmpty())
	})
})

var _ = Describe("ResourceLifecycle.Reconcile with a stored answer and drift detection on", func() {
	DescribeTable("fails on a secret template, without writing to APIM",
		func(annotations map[string]string, globalDrift bool) {
			templating := env.Config.EnableTemplating
			env.Config.EnableTemplating = true
			drift := env.Config.DriftDetection.Enabled
			env.Config.DriftDetection.Enabled = globalDrift
			DeferCleanup(func() {
				env.Config.EnableTemplating = templating
				env.Config.DriftDetection.Enabled = drift
			})
			api := newAPIV4("api", annotations)
			api.Spec.Context = &refs.NamespacedName{Name: "dev-ctx", Namespace: testNs}
			api.Spec.Description = new("[[ secret `client/token` ]]")
			cli := newAPIV4Cluster(api, &corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{Name: "client", Namespace: testNs},
				Data:       map[string][]byte{"token": []byte("s3cr3t")},
			})
			l := newAPIV4Lifecycle(answerWith("s3cr3t"))
			upserts := 0
			l.Upsert = func(context.Context, *testClient, testDTO) (answerResponse, error) {
				upserts++
				return answerWith("s3cr3t"), nil
			}

			stored := reconcileAPIV4(l, cli, "api")

			Expect(upserts).To(BeZero())
			accepted := stored.GetConditions()[k8s.ConditionAccepted]
			Expect(accepted.Status).To(Equal(metav1.ConditionFalse))
			Expect(accepted.Message).To(ContainSubstring("secret templates are not allowed when drift detection is enabled"))
			Expect(stored.GetRemotePayload()).To(BeEmpty())
		},
		Entry("by annotation", map[string]string{core.DriftDetectionAnnotation: env.TrueString}, false),
		Entry("in the global configuration", nil, true),
	)

	It("fails on a secret template of a resource that reaches APIM through another resource's context", func() {
		templating := env.Config.EnableTemplating
		env.Config.EnableTemplating = true
		DeferCleanup(func() { env.Config.EnableTemplating = templating })
		api := newAPIV4("api", map[string]string{core.DriftDetectionAnnotation: env.TrueString})
		api.Spec.Description = new("[[ secret `client/token` ]]")
		cli := newAPIV4Cluster(api, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "client", Namespace: testNs},
			Data:       map[string][]byte{"token": []byte("s3cr3t")},
		})
		l := newAPIV4Lifecycle(answerWith("s3cr3t"))
		upserts := 0
		l.Upsert = func(context.Context, *testClient, testDTO) (answerResponse, error) {
			upserts++
			return answerWith("s3cr3t"), nil
		}

		stored := reconcileAPIV4(l, cli, "api")

		Expect(upserts).To(BeZero())
		accepted := stored.GetConditions()[k8s.ConditionAccepted]
		Expect(accepted.Status).To(Equal(metav1.ConditionFalse))
		Expect(accepted.Message).To(ContainSubstring("secret templates are not allowed when drift detection is enabled"))
	})

	It("syncs a resource that reaches no APIM: nothing is stored", func() {
		templating := env.Config.EnableTemplating
		env.Config.EnableTemplating = true
		DeferCleanup(func() { env.Config.EnableTemplating = templating })
		api := newAPIV4("api", map[string]string{core.DriftDetectionAnnotation: env.TrueString})
		api.Spec.Description = new("[[ secret `client/token` ]]")
		cli := newAPIV4Cluster(api, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "client", Namespace: testNs},
			Data:       map[string][]byte{"token": []byte("s3cr3t")},
		})

		l := newAPIV4Lifecycle(answerResponse{})
		l.ClientFactory = func(context.Context, *v1alpha1.ApiV4Definition) (*testClient, error) { return nil, nil }

		stored := reconcileAPIV4(l, cli, "api")

		Expect(stored.GetConditions()[k8s.ConditionAccepted].Status).To(Equal(metav1.ConditionTrue))
	})
})
