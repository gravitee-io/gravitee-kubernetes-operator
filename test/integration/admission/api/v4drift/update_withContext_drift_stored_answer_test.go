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

package v4

import (
	"context"
	"encoding/json"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/base"
	v4 "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/v4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	admissionv4 "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/api/v4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/apiv4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/constants"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/fixture"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/labels"
	"github.com/gravitee-io/gravitee-kubernetes-operator/test/internal/integration/manager"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// GKO-3504: the status keeps APIM's answer at the last write, and drift compares APIM with it instead of the
// previous version of the resource. A listener path sent without slashes and a CORS header in mixed case are
// stored rewritten (/path/, content-type): the stored answer holds those rewrites too, so they are not drift.
var _ = Describe("Validate drift against APIM's answer at the last write", labels.WithContext, func() {
	ctx := context.Background()
	admissionCtrl := admissionv4.NewAdmissionCtrl()

	It("should keep APIM's answer, rewrites included, in the status after the first sync", func() {
		fixtures := apiWithRewrittenValues()

		stored := storedAnswer(fixtures.APIv4)

		listener := stored.Spec().Listeners[0].Http
		Expect(listener.Paths[0].Path).To(Equal("/" + rewrittenPath(fixtures) + "/"))
		Expect(listener.Cors.AllowHeaders).To(ConsistOf("content-type"))

		By("reading back from a GET the API the stored answer holds: APIM did not change it since the write")
		client, err := apiv4.CreateAPIMClient(ctx, fixtures.APIv4)
		Expect(err).ToNot(HaveOccurred())
		dto, err := apiv4.ToDTO(fixtures.APIv4)
		Expect(err).ToNot(HaveOccurred())
		state, err := apiv4.GetState(ctx, client, dto)
		Expect(err).ToNot(HaveOccurred())
		fetched, err := json.Marshal(state.Spec())
		Expect(err).ToNot(HaveOccurred())
		kept, err := json.Marshal(stored.Spec())
		Expect(err).ToNot(HaveOccurred())
		Expect(fetched).To(MatchJSON(kept))
	})

	It("should admit an update when APIM only holds the values it rewrote at the last write", func() {
		fixtures := apiWithRewrittenValues()

		By("changing the API description only")
		newAPI := fixtures.APIv4.DeepCopy()
		setDescription(newAPI, updatedDescription)

		_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.APIv4, newAPI)
		Expect(err).ToNot(HaveOccurred())
	})

	It("should refuse an update after a change in APIM, naming that change only", func() {
		fixtures := apiWithRewrittenValues()

		By("changing the API description in APIM, then in the resource to another value")
		validateDescriptionDrift(ctx, admissionCtrl, fixtures.APIv4, fixtures.APIv4.DeepCopy(), fixtures.Context)
	})

	It("should admit an update whose resource already holds the change made in APIM", func() {
		fixtures := apiWithRewrittenValues()

		By("changing the API description in APIM")
		changeInAPIM(ctx, fixtures, func(api *v1alpha1.ApiV4Definition) { setDescription(api, remoteDescription) })

		By("applying the same description from the resource")
		newAPI := fixtures.APIv4.DeepCopy()
		setDescription(newAPI, remoteDescription)

		_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.APIv4, newAPI)
		Expect(err).ToNot(HaveOccurred())
	})

	// APIM's dynamic properties service writes the properties it fetches into the API, marked dynamic, on its own
	// schedule. Here APIM is given such a property directly, as the service would store it.
	It("should admit an update after APIM's dynamic properties service wrote a property", func() {
		// A static property, so that the resource sets the properties and the dynamic one is compared, then left out.
		fixtures := apiWithRewrittenValues(func(api *v1alpha1.ApiV4Definition) {
			api.Spec.Properties = []*base.Property{{Key: new("team"), Value: new("orders")}}
		})

		By("writing a dynamic property in APIM, as its service would")
		changeInAPIM(ctx, fixtures, func(api *v1alpha1.ApiV4Definition) {
			api.Spec.Properties = append(api.Spec.Properties, &base.Property{
				Key:     new("fetched-by-the-service"),
				Value:   new("42"),
				Dynamic: new(true),
			})
		})

		By("changing the API description only")
		newAPI := fixtures.APIv4.DeepCopy()
		setDescription(newAPI, updatedDescription)

		_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.APIv4, newAPI)
		Expect(err).ToNot(HaveOccurred())
	})
})

var _ = Describe("Validate secret templates against a context that reads its credentials from a secret", labels.WithContext, func() {
	ctx := context.Background()
	admissionCtrl := admissionv4.NewAdmissionCtrl()

	It("should sync and admit an API whose management context reads its password from a secret template", func() {
		fixtures := fixture.Builder().
			WithAPIv4(constants.ApiV4WithContextFile).
			WithContext(constants.ContextWithCredentialsFile).
			Build()
		secret := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "ctx-password" + fixtures.GetGeneratedSuffix(), Namespace: fixtures.Context.Namespace},
			StringData: map[string]string{"password": fixtures.Context.Spec.Auth.Credentials.Password},
		}
		Expect(manager.Client().Create(ctx, secret)).To(Succeed())
		fixtures.Context.Spec.Auth.Credentials.Password = "[[ secret `" + secret.Name + "/password` ]]"
		fixtures.Apply()

		By("changing the API description only")
		newAPI := fixtures.APIv4.DeepCopy()
		setDescription(newAPI, updatedDescription)

		_, err := admissionCtrl.ValidateUpdate(ctx, fixtures.APIv4, newAPI)
		Expect(err).ToNot(HaveOccurred())
		Expect(fixtures.APIv4.GetRemotePayload()).ToNot(BeEmpty(), "the context's secret is not the API's: its answer is stored")
	})
})

// apiWithRewrittenValues applies an API whose listener path has no slashes and whose CORS header is in mixed case,
// edited by each of edits first.
func apiWithRewrittenValues(edits ...func(*v1alpha1.ApiV4Definition)) *fixture.Objects {
	GinkgoHelper()
	fixtures := fixture.Builder().
		WithAPIv4(constants.ApiV4WithContextFile).
		WithContext(constants.ContextWithCredentialsFile).
		Build()
	listener := new(v4.GenericListener)
	Expect(json.Unmarshal([]byte(`{
		"type": "HTTP",
		"paths": [{"path": "`+rewrittenPath(fixtures)+`"}],
		"entrypoints": [{"type": "http-proxy"}],
		"cors": {"enabled": true, "allowOrigin": ["https://app.example.com"], "allowHeaders": ["Content-Type"]}
	}`), listener)).To(Succeed())
	fixtures.APIv4.Spec.Listeners = []*v4.GenericListener{listener}
	for _, edit := range edits {
		edit(fixtures.APIv4)
	}
	return fixtures.Apply()
}

func rewrittenPath(fixtures *fixture.Objects) string {
	return "gko-3504" + fixtures.GetGeneratedSuffix()
}

// changeInAPIM writes the API to APIM with change applied, bypassing the operator, as a console user would.
func changeInAPIM(ctx context.Context, fixtures *fixture.Objects, change func(*v1alpha1.ApiV4Definition)) {
	GinkgoHelper()
	api := fixtures.APIv4.DeepCopy()
	api.PopulateIDs(fixtures.Context, true)
	change(api)
	Expect(apim.NewClient(ctx).UpsertAPIV4(ctx, api)).To(Succeed())
}

func storedAnswer(api *v1alpha1.ApiV4Definition) sdk.ApiV4State {
	GinkgoHelper()
	payload := api.GetRemotePayload()
	Expect(payload).ToNot(BeEmpty())
	var state sdk.ApiV4State
	Expect(remote.Decode(payload, &state)).To(Succeed())
	return state
}
