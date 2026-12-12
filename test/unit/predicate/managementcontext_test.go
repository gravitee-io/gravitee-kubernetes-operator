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

package predicate_test

import (
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/management"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/hash"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/predicate"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/event"
)

// reconciledContext is a ManagementContext whose controller already recorded its spec hash and, when
// lastSecretRef is set, the Secret it holds a finalizer on.
func reconciledContext(spec *management.Context, lastSecretRef string) *v1alpha1.ManagementContext {
	obj := &v1alpha1.ManagementContext{
		ObjectMeta: metav1.ObjectMeta{Name: "ctx", Namespace: "default"},
		Spec:       v1alpha1.ManagementContextSpec{Context: spec},
	}
	obj.Annotations = map[string]string{core.LastSpecHashAnnotation: hash.Calculate(&obj.Spec)}
	if lastSecretRef != "" {
		obj.Annotations[core.ManagementContextLastSecretRefAnnotation] = lastSecretRef
	}
	return obj
}

var _ = Describe("LastSpecHashPredicate ManagementContext", func() {
	p := predicate.LastSpecHashPredicate{}

	cloudOnly := func() *management.Context {
		return &management.Context{Cloud: &management.Cloud{SecretRef: &refs.NamespacedName{Name: "cloud-token"}}}
	}

	It("reconciles a create with no last-spec-hash", func() {
		obj := reconciledContext(cloudOnly(), "")
		obj.Annotations = nil
		Expect(p.Create(event.CreateEvent{Object: obj})).To(BeTrue())
	})

	It("reconciles a Gravitee Cloud context whose token Secret it does not hold yet", func() {
		obj := reconciledContext(cloudOnly(), "")
		Expect(p.Create(event.CreateEvent{Object: obj})).To(BeTrue())
	})

	It("skips a Gravitee Cloud context that holds its token Secret", func() {
		obj := reconciledContext(cloudOnly(), "default/cloud-token")
		Expect(p.Create(event.CreateEvent{Object: obj})).To(BeFalse())
	})

	It("skips a context that holds its auth.secretRef Secret", func() {
		spec := &management.Context{
			BaseUrl: "http://apim", OrgID: "DEFAULT", EnvID: "DEFAULT",
			Auth: &management.Auth{SecretRef: &refs.NamespacedName{Name: "apim-token", Namespace: "apim"}},
		}
		Expect(p.Create(event.CreateEvent{Object: reconciledContext(spec, "apim/apim-token")})).To(BeFalse())
	})

	It("skips a context that reads no Secret", func() {
		spec := &management.Context{
			BaseUrl: "http://apim", OrgID: "DEFAULT", EnvID: "DEFAULT",
			Auth: &management.Auth{BearerToken: "token"},
		}
		Expect(p.Create(event.CreateEvent{Object: reconciledContext(spec, "")})).To(BeFalse())
	})
})
