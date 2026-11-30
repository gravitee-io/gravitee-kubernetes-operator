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
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/apiv4"
	xErrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
)

const (
	storedAPIID    = "6b1d5f0a-0000-0000-0000-0000000000aa"
	storedCrossID  = "7c2e6a1b-0000-0000-0000-0000000000bb"
	managementV2   = "/management/v2/organizations/org1/environments/env1/apis/" + storedAPIID
	allPlanStatus  = "STAGING,PUBLISHED,DEPRECATED,CLOSED"
	plansPerPage   = 100
	maxPlanPages   = 50
	blankHRIDState = `{
		"id": "` + storedAPIID + `", "hrid": "orders", "name": "orders", "version": "1", "type": "PROXY",
		"flows": [{"name": "spg", "enabled": true, "request": [{"name": "spg", "enabled": true,
			"policy": "shared-policy-group-policy", "configuration": {"hrid": ""}}]}]
	}`
	storedFlows = `{"id": "` + storedAPIID + `", "flows": [{"request": [
		{"policy": "shared-policy-group-policy", "configuration": {"sharedPolicyGroupId": "` + storedCrossID + `"}}
	]}]}`
)

// storedFlowsAPIM answers the Automation API GET of an API with a blank shared policy group hrid, the Management
// API v2 read of its flows, and its plan list, whose pages planPage builds. It records the plan list queries.
type storedFlowsAPIM struct {
	*httptest.Server
	mu          sync.Mutex
	flowsStatus int
	planPage    func(page int) string
	planQueries []url.Values
}

func newStoredFlowsAPIM() *storedFlowsAPIM {
	f := &storedFlowsAPIM{flowsStatus: http.StatusOK, planPage: func(int) string { return plansPage(1) }}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == managementV2+"/plans":
			f.planQueries = append(f.planQueries, r.URL.Query())
			page, _ := strconv.Atoi(r.URL.Query().Get("page"))
			_, _ = w.Write([]byte(f.planPage(page)))
		case r.URL.Path == managementV2:
			w.WriteHeader(f.flowsStatus)
			if f.flowsStatus == http.StatusOK {
				_, _ = w.Write([]byte(storedFlows))
			}
		case strings.HasPrefix(r.URL.Path, apisPath+"/"):
			_, _ = w.Write([]byte(blankHRIDState))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	DeferCleanup(f.Close)
	return f
}

func (f *storedFlowsAPIM) queries() []url.Values {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.planQueries
}

// plansPage is a Management API v2 plan list page holding n plans without flows.
func plansPage(n int) string {
	plans := make([]string, n)
	for i := range plans {
		plans[i] = fmt.Sprintf(`{"id": "plan-%d", "flows": []}`, i)
	}
	return `{"data": [` + strings.Join(plans, ",") + `]}`
}

// storedFlowsClient builds the v4 API client of a management context on f, with a fake Kubernetes client holding
// a SharedPolicyGroup managed by the Automation API whose crossId is storedCrossID.
func storedFlowsClient(ctx context.Context, f *storedFlowsAPIM) *apiv4.Client {
	GinkgoHelper()
	scheme := runtime.NewScheme()
	Expect(v1alpha1.AddToScheme(scheme)).To(Succeed())
	spg := &v1alpha1.SharedPolicyGroup{
		ObjectMeta: metav1.ObjectMeta{Name: "rate-limit", Namespace: "default"},
	}
	spg.Status.CrossID = storedCrossID
	k8s.AddAutomationAPIManagedCondition(spg)
	k8s.RegisterClient(fake.NewClientBuilder().WithScheme(scheme).WithRuntimeObjects(spg).Build())

	mctx := managementContext(f.URL, bearer("token"))
	sdkClient, err := apim.NewSDKClient(ctx, mctx)
	Expect(err).ToNot(HaveOccurred())
	facade, err := apim.FromContext(ctx, mctx, "default")
	Expect(err).ToNot(HaveOccurred())
	return &apiv4.Client{SDKClient: sdkClient, APIM: facade}
}

// syncedDTO is the DTO of an API APIM gave storedAPIID.
func syncedDTO() apiv4.DTO {
	GinkgoHelper()
	api := apiV4WithContext()
	api.Status.ID = storedAPIID
	return toAPIV4DTO(api)
}

var _ = Describe("GKO-3493: reading the stored flows of a v4 API", func() {
	var (
		ctx    context.Context
		f      *storedFlowsAPIM
		client *apiv4.Client
	)

	BeforeEach(func() {
		ctx = context.Background()
		f = newStoredFlowsAPIM()
		client = storedFlowsClient(ctx, f)
	})

	Describe("GetV4StoredPlanFlows", func() {
		It("lists every plan status in one comma-separated value, 100 plans per page", func() {
			plans, err := client.APIM.APIs.GetV4StoredPlanFlows(storedAPIID)
			Expect(err).ToNot(HaveOccurred())
			Expect(plans).To(HaveLen(1))

			Expect(f.queries()).To(HaveLen(1))
			query := f.queries()[0]
			Expect(query["statuses"]).To(Equal([]string{allPlanStatus}))
			Expect(query.Get("page")).To(Equal("1"))
			Expect(query.Get("perPage")).To(Equal(strconv.Itoa(plansPerPage)))
		})

		It("reads the next page while a page comes back full", func() {
			f.planPage = func(page int) string {
				if page == 1 {
					return plansPage(plansPerPage)
				}
				return plansPage(1)
			}

			plans, err := client.APIM.APIs.GetV4StoredPlanFlows(storedAPIID)
			Expect(err).ToNot(HaveOccurred())
			Expect(plans).To(HaveLen(plansPerPage + 1))
			Expect(f.queries()).To(HaveLen(2))
			Expect(f.queries()[1].Get("page")).To(Equal("2"))
		})

		It("stops with an error when every page comes back full", func() {
			f.planPage = func(int) string { return plansPage(plansPerPage) }

			_, err := client.APIM.APIs.GetV4StoredPlanFlows(storedAPIID)
			Expect(err).To(MatchError(ContainSubstring(
				fmt.Sprintf("API %s has more than %d plans", storedAPIID, maxPlanPages*plansPerPage))))
			Expect(f.queries()).To(HaveLen(maxPlanPages))
		})
	})

	Describe("GetRemote", func() {
		It("resolves a blank shared policy group hrid from the crossId stored under status.id", func() {
			remote, err := apiv4.GetRemote(ctx, client, syncedDTO())
			Expect(err).ToNot(HaveOccurred())

			Expect(remote.ID).To(Equal(storedAPIID))
			Expect(remote.Flows).To(HaveLen(1))
			Expect(remote.Flows[0].Request).To(HaveLen(1))
			Expect(remote.Flows[0].Request[0].Configuration.Object).
				To(Equal(map[string]any{"hrid": "default-rate-limit"}))
		})

		It("reports a 404 from the stored read as a fetch failure, not a missing remote", func() {
			f.flowsStatus = http.StatusNotFound

			_, err := apiv4.GetRemote(ctx, client, syncedDTO())
			Expect(err).To(MatchError(ContainSubstring("could not read the stored flows of API " + storedAPIID)))
			Expect(xErrors.IsNotFound(err)).To(BeFalse())
		})
	})
})
