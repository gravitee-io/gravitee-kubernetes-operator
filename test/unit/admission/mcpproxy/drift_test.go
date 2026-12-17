// Copyright (C) 2015 The Gravitee team (http://gravitee.io)
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
package mcpproxy_test

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/mcpproxy"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	admission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/mcpproxy"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
)

var _ = Describe("Detecting drift on an McpProxy since the last write", func() {
	ctx := context.Background()
	ctrl := admission.NewAdmissionCtrl()

	BeforeEach(func() {
		scheme := runtime.NewScheme()
		Expect(v1alpha1.AddToScheme(scheme)).To(Succeed())
		k8s.RegisterClient(fake.NewClientBuilder().WithScheme(scheme).Build())
		saved := env.Config.DriftDetection
		env.Config.DriftDetection.Enabled = true
		env.Config.DriftDetection.Policy = env.DriftPolicyDeny
		DeferCleanup(func() { env.Config.DriftDetection = saved })
	})

	keyLess := func(name string) mcpproxy.Plan {
		return mcpproxy.Plan{Name: name, Security: mcpproxy.PlanSecurity{Type: mcpproxy.PlanSecurityKeyLess}}
	}
	proxy := func(plans ...mcpproxy.Plan) *v1alpha1.McpProxy {
		return &v1alpha1.McpProxy{
			ObjectMeta: metav1.ObjectMeta{Name: "support", Namespace: "travel"},
			Spec: v1alpha1.McpProxySpec{
				Context: &refs.NamespacedName{Name: "dev-ctx"},
				Type: mcpproxy.Type{
					EntityID: "mcp-proxy.support", Name: "Support", ContextPath: "/mcp/support",
					Mode: mcpproxy.ModeProxy, State: mcpproxy.StateStarted,
					Proxy: &mcpproxy.Proxy{ServerURL: "https://mcp.example.com/mcp"},
					Plans: plans,
				},
			},
			Status: v1alpha1.McpProxyStatus{Status: mcpproxy.Status{ID: "1f3c"}},
		}
	}
	answer := func(plans string) string {
		return `{"hrid":"travel-support","entityId":"mcp-proxy.support","name":"Support","contextPath":"/mcp/support",` +
			`"mode":"PROXY","state":"STARTED","proxy":{"serverUrl":"https://mcp.example.com/mcp"},"plans":` + plans + `}`
	}

	// The console added the plan Bronze, which APIM answers first; the edit removes Keys and copies Bronze. Paired by
	// position, Tokens would be compared with Keys.
	It("admits an edit removing a plan and copying the one the console added", func() {
		applied := proxy(keyLess("Tokens"), keyLess("Keys"))
		payload, err := remote.Encode([]byte(answer(`[{"name":"Keys","security":{"type":"KEY_LESS"}},` +
			`{"name":"Tokens","security":{"type":"KEY_LESS"}}]`)))
		Expect(err).ToNot(HaveOccurred())
		applied.SetRemotePayload(payload)
		platform.answer(`{"hrid":"travel-support"}`, answer(`[{"name":"Bronze","security":{"type":"KEY_LESS"}},`+
			`{"name":"Keys","security":{"type":"KEY_LESS"}},{"name":"Tokens","security":{"type":"KEY_LESS"}}]`))
		edited := applied.DeepCopy()
		edited.Spec.Plans = []mcpproxy.Plan{keyLess("Tokens"), keyLess("Bronze")}

		warnings, err := ctrl.ValidateUpdate(ctx, applied, edited)

		Expect(err).ToNot(HaveOccurred())
		Expect(warnings).To(BeEmpty(), "the stored answer is compared, not skipped")
	})
})
