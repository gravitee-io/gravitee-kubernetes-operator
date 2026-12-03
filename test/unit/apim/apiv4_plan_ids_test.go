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

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/apiv4"
)

// GKO-3503. By hrid, GKO sends the plan ids of status.plans (GKO-3437). They belong to the organization and
// environment of the last sync: APIM refuses them anywhere else, and generates its own when none is sent.
var _ = Describe("ApiV4Definition plan ids sent by hrid", func() {
	var (
		ctx  context.Context
		fake *fakeAutomationAPI
	)

	BeforeEach(func() {
		ctx = context.Background()
		fake = newFakeAutomationAPI()
		fake.response = apiV4State
		DeferCleanup(fake.Close)
		registerFakeK8s()
	})

	clientAt := func(orgID, envID string) *apiv4.Client {
		mctx := managementContext(fake.URL, bearer("token"))
		mctx.Spec.OrgID, mctx.Spec.EnvID = orgID, envID
		sdkClient, err := apim.NewSDKClient(ctx, mctx)
		Expect(err).ToNot(HaveOccurred())
		facade, err := apim.FromContext(ctx, mctx, "default")
		Expect(err).ToNot(HaveOccurred())
		return &apiv4.Client{SDKClient: sdkClient, APIM: facade}
	}

	syncedTo := func(orgID, envID string) *v1alpha1.ApiV4Definition {
		api := apiV4ForSDK()
		api.Status.OrgID, api.Status.EnvID = orgID, envID
		api.Status.Plans = map[string]string{"KeyLess": "P1"}
		return api
	}

	sentPlan := func() map[string]any {
		plans, ok := fake.lastRequest().Body["plans"].([]any)
		Expect(ok).To(BeTrue())
		Expect(plans).To(HaveLen(1))
		return plans[0].(map[string]any)
	}

	DescribeTable("sends the stored plan id to the environment of the last sync only",
		func(contextOrg, contextEnv, statusOrg, statusEnv string, sent bool) {
			_, err := apiv4.Upsert(ctx, clientAt(contextOrg, contextEnv), toAPIV4DTO(syncedTo(statusOrg, statusEnv)))
			Expect(err).ToNot(HaveOccurred())

			if sent {
				Expect(sentPlan()).To(HaveKeyWithValue("id", "P1"))
			} else {
				Expect(sentPlan()).ToNot(HaveKey("id"))
			}
		},
		Entry("same organization and environment", "org1", "env1", "org1", "env1", true),
		Entry("another environment", "org1", "env2", "org1", "env1", false),
		Entry("another organization", "org2", "env1", "org1", "env1", false),
		Entry("empty context org and env read as DEFAULT", "", "", "DEFAULT", "DEFAULT", true),
		Entry("empty context env against another environment", "DEFAULT", "", "DEFAULT", "env1", false),
		Entry("a status without environment, never synced", "org1", "env1", "", "", true),
	)

	It("dry-runs a move to another environment without the stored plan id", func() {
		_, err := apiv4.DryRun(ctx, clientAt("org1", "env2"), toAPIV4DTO(syncedTo("org1", "env1")))
		Expect(err).ToNot(HaveOccurred())

		Expect(fake.lastRequest().Query.Get("dryRun")).To(Equal("true"))
		Expect(sentPlan()).ToNot(HaveKey("id"))
	})
})
