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

package mctx

import (
	"context"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/management"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/mctx"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var _ = Describe("Defaulting a Cloud context whose Secret is in a denied namespace", func() {
	cloudContext := func() *v1alpha1.ManagementContext {
		return &v1alpha1.ManagementContext{
			ObjectMeta: metav1.ObjectMeta{Namespace: "team-a", Name: "cloud"},
			Spec: v1alpha1.ManagementContextSpec{Context: &management.Context{Cloud: &management.Cloud{
				SecretRef: &refs.NamespacedName{Namespace: "platform", Name: "cloud-token"},
			}}},
		}
	}

	BeforeEach(func() {
		previous := env.Config.DenyCrossNamespaceSecretRefs
		env.Config.DenyCrossNamespaceSecretRefs = true
		DeferCleanup(func() { env.Config.DenyCrossNamespaceSecretRefs = previous })
	})

	It("refuses it", func() {
		Expect(mctx.AdmissionCtrl{}.Default(context.Background(), cloudContext())).
			To(MatchError(ContainSubstring("is not in namespace [team-a]: cross-namespace Secret refs are denied")))
	})

	It("lets it go when it is being deleted, so that its finalizer can be removed", func() {
		deleted := cloudContext()
		now := metav1.Now()
		deleted.DeletionTimestamp = &now

		Expect(mctx.AdmissionCtrl{}.Default(context.Background(), deleted)).To(Succeed())
	})
})
