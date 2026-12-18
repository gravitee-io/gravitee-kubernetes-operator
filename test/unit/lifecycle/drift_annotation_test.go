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
	"encoding/json"
	"errors"
	"reflect"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	gerrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/lifecycle"
)

const bypassAfter72h = "bypassAfter 72h"

var _ = Describe("AdmissionLifecycle with the drift detection annotation", func() {
	ctx := context.Background()

	BeforeEach(func() {
		withGlobalDrift(true)
	})

	// admission returns a webhook that finds a console change on every update it compares.
	admission := func() lifecycle.AdmissionLifecycle[*v1alpha1.ApiV4Definition, testDTO, *testClient] {
		return lifecycle.AdmissionLifecycle[*v1alpha1.ApiV4Definition, testDTO, *testClient]{
			ClientFactory: func(context.Context, *v1alpha1.ApiV4Definition) (*testClient, error) {
				return &testClient{}, nil
			},
			ToDTO: func(api *v1alpha1.ApiV4Definition) (testDTO, error) {
				return testDTO{Key: api.Name, Name: api.Name}, nil
			},
			GetRemote: func(context.Context, *testClient, testDTO) (testDTO, error) {
				return testDTO{Key: "api", Name: "changed in the console"}, nil
			},
			StoredRemote: func(*v1alpha1.ApiV4Definition, testDTO) (testDTO, bool, error) {
				return testDTO{Key: "api", Name: "api"}, true, nil
			},
		}
	}
	// lastApplied returns an API GKO last wrote to APIM ago, or never recorded writing when ago is zero.
	lastApplied := func(ago time.Duration, annotation string) *v1alpha1.ApiV4Definition {
		api := newAPIV4("api", map[string]string{core.DriftDetectionAnnotation: annotation})
		api.Status.ID = "api-id"
		if ago != 0 {
			api.SetLastAppliedAt(metav1.NewTime(time.Now().Add(-ago)))
		}
		return api
	}
	drifted := HaveField("Message", ContainSubstring("changed in the console"))

	It("admits an update with a warning when the last write is older than bypassAfter", func() {
		old := lastApplied(80*time.Hour, bypassAfter72h)

		errs := admission().ValidateUpdate(ctx, old, old.DeepCopy())

		Expect(errs.Severe).To(BeEmpty())
		Expect(errs.Warning).To(ConsistOf(HaveField("Message",
			"drift detection bypassed: last applied 3d8h ago, over the 72h set by gravitee.io/drift-detection")))
	})

	It("reads the time from the previous version: an update cannot set it", func() {
		old := lastApplied(time.Hour, bypassAfter72h)

		errs := admission().ValidateUpdate(ctx, old, lastApplied(80*time.Hour, bypassAfter72h))

		Expect(errs.Severe).To(ConsistOf(drifted))
	})

	DescribeTable("compares an update as usual",
		func(ago time.Duration) {
			old := lastApplied(ago, bypassAfter72h)

			errs := admission().ValidateUpdate(ctx, old, old.DeepCopy())

			Expect(errs.Severe).To(ConsistOf(drifted))
			Expect(errs.Warning).To(BeEmpty())
		},
		Entry("when the last write is more recent than bypassAfter", 71*time.Hour),
		Entry("when no write is recorded", time.Duration(0)),
	)

	It("says nothing of the bypass when drift detection is globally off", func() {
		withGlobalDrift(false)
		old := lastApplied(80*time.Hour, bypassAfter72h)

		errs := admission().ValidateUpdate(ctx, old, old.DeepCopy())

		Expect(errs.Severe).To(BeEmpty())
		Expect(errs.Warning).To(BeEmpty())
	})

	DescribeTable("applies the global setting whatever else the annotation says",
		func(value string, global bool, warning string) {
			withGlobalDrift(global)
			old := lastApplied(80*time.Hour, value)

			created := admission().ValidateCreate(ctx, old.DeepCopy())
			updated := admission().ValidateUpdate(ctx, old, old.DeepCopy())

			Expect(created.Severe).To(BeEmpty())
			if global {
				Expect(updated.Severe).To(ConsistOf(drifted))
			} else {
				Expect(updated.Severe).To(BeEmpty())
			}
			for _, errs := range []*gerrors.AdmissionErrors{created, updated} {
				if warning == "" {
					Expect(errs.Warning).To(BeEmpty())
				} else {
					Expect(errs.Warning).To(ConsistOf(HaveField("Message", ContainSubstring(warning))))
				}
			}
		},
		Entry("true, globally on", env.TrueString, true, ""),
		Entry("true, globally off: it warns that it does not turn drift detection on", env.TrueString, false,
			`"true" has no effect`),
		Entry("empty, globally on", "", true, "is ignored"),
		Entry("empty, globally off", "", false, ""),
		Entry("out of bounds, globally on", "bypassAfter 30s", true, "is ignored"),
		Entry("out of bounds, globally off", "bypassAfter 30s", false, ""),
	)

	It("does not warn on the operator's own metadata writes", func() {
		old := lastApplied(time.Hour, "invalid")
		updated := old.DeepCopy()
		updated.Finalizers = []string{core.ApiDefinitionFinalizer}

		errs := admission().ValidateUpdate(ctx, old, updated)

		Expect(errs.Warning).To(BeEmpty())
	})
})

var _ = Describe("ResourceLifecycle.Reconcile records when it last applied a resource", func() {
	justNow := HaveField("Time", BeTemporally("~", time.Now(), time.Minute))
	longAgo := metav1.NewTime(time.Now().Add(-80 * time.Hour).Truncate(time.Second))
	appliedLongAgo := func() *v1alpha1.ApiV4Definition {
		api := newAPIV4("api", nil)
		api.SetLastAppliedAt(longAgo)
		return api
	}

	It("on a successful write", func() {
		api := reconcileAPIV4(newAPIV4Lifecycle(answerWith("Orders v1")), newAPIV4Cluster(appliedLongAgo()), "api")

		Expect(api.GetLastAppliedAt()).To(justNow)
	})

	It("when the answer is too large to store", func() {
		api := reconcileAPIV4(newAPIV4Lifecycle(oversizedAnswer()), newAPIV4Cluster(newAPIV4("api", nil)), "api")

		Expect(api.GetRemotePayload()).To(BeEmpty())
		Expect(api.GetLastAppliedAt()).To(justNow)
	})

	It("when the answer is not stored because it holds a secret", func() {
		withSecretTemplates(testNs)
		withGlobalDrift(false)
		api := newAPIV4("api", nil)
		api.Spec.Description = new("[[ secret `client/token` ]]")

		stored := reconcileAPIV4(newAPIV4Lifecycle(answerWith("s3cr3t")), newAPIV4Cluster(api, clientSecret(testNs)), "api")

		Expect(stored.GetRemotePayload()).To(BeEmpty())
		Expect(stored.GetLastAppliedAt()).To(justNow)
	})

	It("never when the upsert reached no remote", func() {
		api := reconcileAPIV4(newAPIV4Lifecycle(answerResponse{}), newAPIV4Cluster(newAPIV4("api", nil)), "api")

		Expect(api.GetLastAppliedAt()).To(BeNil())
	})

	It("keeping the previous time when the write fails", func() {
		l := newAPIV4Lifecycle(answerResponse{})
		l.Upsert = func(context.Context, *testClient, testDTO) (answerResponse, error) {
			return answerResponse{}, gerrors.NewIllegalStateError(errors.New("refused"))
		}

		api := reconcileAPIV4(l, newAPIV4Cluster(appliedLongAgo()), "api")

		Expect(api.GetConditions()[k8s.ConditionAccepted].Status).To(Equal(metav1.ConditionFalse))
		Expect(api.GetLastAppliedAt().Time).To(BeTemporally("==", longAgo.Time))
	})
})

// storesAnswer tells whether obj has the status field that keeps APIM's or AM's answer.
func storesAnswer(obj runtime.Object) bool {
	status := reflect.ValueOf(obj).Elem().FieldByName("Status")
	return status.IsValid() && status.Kind() == reflect.Struct && status.FieldByName("LastRemotePayload").IsValid()
}

// The lifecycle reaches these fields through an optional interface: a kind that misses one of its methods would stop
// storing its answer without a word.
var _ = Describe("Every kind that stores an answer", func() {
	scheme := runtime.NewScheme()
	if err := v1alpha1.AddToScheme(scheme); err != nil {
		panic(err)
	}

	for kind := range scheme.KnownTypes(v1alpha1.GroupVersion) {
		obj, err := scheme.New(v1alpha1.GroupVersion.WithKind(kind))
		if err != nil || !storesAnswer(obj) {
			continue
		}

		It("keeps the answer and the time of the last write in its status: "+kind, func() {
			aware, ok := obj.(core.RemotePayloadAware)
			Expect(ok).To(BeTrue(), "%s must implement core.RemotePayloadAware", kind)
			appliedAt := metav1.NewTime(time.Now().Truncate(time.Second))
			aware.SetRemotePayload("v1:payload")
			aware.SetLastAppliedAt(appliedAt)

			saved, err := scheme.New(v1alpha1.GroupVersion.WithKind(kind))
			Expect(err).ToNot(HaveOccurred())
			Expect(obj.(core.Object).GetStatus().DeepCopyTo(saved.(client.Object))).To(Succeed())

			Expect(saved.(core.RemotePayloadAware).GetRemotePayload()).To(Equal("v1:payload"))
			Expect(saved.(core.RemotePayloadAware).GetLastAppliedAt()).To(HaveValue(Equal(appliedAt)))
			raw, err := json.Marshal(saved)
			Expect(err).ToNot(HaveOccurred())
			Expect(string(raw)).To(ContainSubstring(`"lastAppliedAt":"` + appliedAt.UTC().Format(time.RFC3339) + `"`))
		})
	}
})
