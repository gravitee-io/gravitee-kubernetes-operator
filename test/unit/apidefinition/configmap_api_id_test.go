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

package apidefinition_test

import (
	"context"
	"encoding/json"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/base"
	v4 "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/v4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/apidefinition"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

var _ = Describe("API id in the gateway ConfigMap", func() {
	const (
		ns       = "default"
		apiName  = "orders"
		legacyID = "5f0a1c1e-8d0b-4c53-9f0e-1f3f5a0c7a11"
	)

	name := refs.NewNamespacedName(ns, apiName)
	derivedID := uuid.FromStrings(name.HRID())

	type definition struct {
		ID    string `json:"id"`
		Plans []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"plans"`
	}

	var (
		ctx context.Context
		cli client.Client
	)

	register := func(objects ...client.Object) {
		scheme := runtime.NewScheme()
		Expect(clientgoscheme.AddToScheme(scheme)).To(Succeed())
		Expect(v1alpha1.AddToScheme(scheme)).To(Succeed())
		cli = fake.NewClientBuilder().WithScheme(scheme).WithObjects(objects...).Build()
		k8s.RegisterClient(cli)
	}

	newAPI := func() *v1alpha1.ApiV4Definition {
		api := &v1alpha1.ApiV4Definition{
			TypeMeta:   metav1.TypeMeta{APIVersion: v1alpha1.GroupVersion.String(), Kind: "ApiV4Definition"},
			ObjectMeta: metav1.ObjectMeta{Name: apiName, Namespace: ns, UID: legacyID},
		}
		api.Spec.V4BaseApi = &v4.V4BaseApi{ApiBase: &base.ApiBase{Name: apiName, State: base.StateStarted}}
		api.Spec.Plans = &map[string]*v4.Plan{
			"keyless": {Plan: &base.Plan{}, Name: "keyless"},
			"own-id":  {Plan: &base.Plan{ID: "plan-id-of-the-spec"}, Name: "own-id"},
		}
		return api
	}

	written := func(content string) *corev1.ConfigMap {
		return &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: apiName, Namespace: ns,
				OwnerReferences: []metav1.OwnerReference{{
					APIVersion: v1alpha1.GroupVersion.String(), Kind: "ApiV4Definition", Name: apiName, UID: legacyID,
				}},
			},
			Data: map[string]string{"definition": content},
		}
	}

	// sync does what a reconcile does to an API without a management context.
	sync := func(api *v1alpha1.ApiV4Definition) definition {
		api.PopulateIDs(nil, k8s.IsAutomationAPIManaged(api))
		Expect(apidefinition.UpdateConfigMap(ctx, api)).To(Succeed())

		cm := &corev1.ConfigMap{}
		Expect(cli.Get(ctx, types.NamespacedName{Name: apiName, Namespace: ns}, cm)).To(Succeed())
		def := definition{}
		Expect(json.Unmarshal([]byte(cm.Data["definition"]), &def)).To(Succeed())
		return def
	}

	planIDs := func(def definition) map[string]string {
		ids := map[string]string{}
		for _, plan := range def.Plans {
			ids[plan.Name] = plan.ID
		}
		return ids
	}

	BeforeEach(func() {
		ctx = context.Background()
	})

	It("keeps the id GKO 4.10 and 4.11 gave the API, on every sync", func() {
		register(written(`{"id":"` + legacyID + `"}`))

		for range 2 {
			def := sync(newAPI())
			Expect(def.ID).To(Equal(legacyID))
			Expect(planIDs(def)).To(Equal(map[string]string{
				"keyless": uuid.FromStrings(legacyID, "keyless"),
				"own-id":  "plan-id-of-the-spec",
			}))
		}
	})

	It("derives the id of a new API from its name, and keeps it", func() {
		register()

		for range 2 {
			def := sync(newAPI())
			Expect(def.ID).To(Equal(derivedID))
			Expect(planIDs(def)).To(HaveKeyWithValue("keyless", uuid.FromStrings(derivedID, "keyless")))
		}
	})

	It("uses spec.id over the id in the ConfigMap", func() {
		register(written(`{"id":"` + legacyID + `"}`))
		api := newAPI()
		api.Spec.ID = "id-of-the-spec"

		Expect(sync(api).ID).To(Equal("id-of-the-spec"))
	})

	DescribeTable("derives the id when the ConfigMap holds none",
		func(content string) {
			register(written(content))

			Expect(sync(newAPI()).ID).To(Equal(derivedID))
		},
		Entry("null id", `{"id":null}`),
		Entry("no id", `{}`),
		Entry("not a definition", `kept`),
	)

	It("does not read the id of an API with a management context from its ConfigMap", func() {
		register(written(`{"id":"` + legacyID + `"}`))
		api := newAPI()
		api.Spec.Context = &refs.NamespacedName{Name: "dev-ctx", Namespace: ns}
		api.Spec.ID = derivedID

		Expect(apidefinition.UpdateConfigMap(ctx, api)).To(Succeed())
		Expect(api.Spec.ID).To(Equal(derivedID))
	})
})
