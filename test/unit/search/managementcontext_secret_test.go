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

package search_test

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/management"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/search"
)

// typedRecordingCache keeps every index InitCache registers with the kind it indexes. Only
// IndexField is used.
type typedRecordingCache struct {
	cache.Cache
	indexes []typedIndex
}

type typedIndex struct {
	obj     client.Object
	field   string
	extract client.IndexerFunc
}

func (c *typedRecordingCache) IndexField(_ context.Context, obj client.Object, field string, f client.IndexerFunc) error {
	c.indexes = append(c.indexes, typedIndex{obj: obj, field: field, extract: f})
	return nil
}

var _ = Describe("InitCache ManagementContext secretRef", func() {
	var index client.IndexerFunc

	// ManagementContext and AMContext share the secretRef field: keep the ManagementContext one.
	BeforeEach(func() {
		c := &typedRecordingCache{}
		Expect(search.InitCache(context.Background(), c)).To(Succeed())
		index = nil
		for _, i := range c.indexes {
			if _, ok := i.obj.(*v1alpha1.ManagementContext); ok && i.field == search.SecretRefField.String() {
				index = i.extract
			}
		}
		Expect(index).ToNot(BeNil())
	})

	mctx := func(spec *management.Context) *v1alpha1.ManagementContext {
		return &v1alpha1.ManagementContext{
			ObjectMeta: metav1.ObjectMeta{Name: "ctx", Namespace: "ns"},
			Spec:       v1alpha1.ManagementContextSpec{Context: spec},
		}
	}

	ref := func(name, namespace string) *refs.NamespacedName {
		return &refs.NamespacedName{Name: name, Namespace: namespace}
	}

	DescribeTable("indexes the context by the Secret it reads its credentials from",
		func(spec *management.Context, expected []string) {
			Expect(index(mctx(spec))).To(Equal(expected))
		},
		Entry("auth.secretRef, in the context's namespace",
			&management.Context{Auth: &management.Auth{SecretRef: ref("apim-token", "")}},
			[]string{"ns/apim-token"}),
		Entry("a Gravitee Cloud context the webhook did not complete: its token Secret",
			&management.Context{Cloud: &management.Cloud{SecretRef: ref("cloud-token", "")}},
			[]string{"ns/cloud-token"}),
		Entry("a Gravitee Cloud token Secret in another namespace",
			&management.Context{Cloud: &management.Cloud{SecretRef: ref("cloud-token", "other")}},
			[]string{"other/cloud-token"}),
		Entry("a Gravitee Cloud context the webhook completed: its token Secret once",
			&management.Context{
				BaseUrl: "https://eu.cloudgate.gravitee.io", OrgID: "org", EnvID: "env",
				Auth:  &management.Auth{SecretRef: ref("cloud-token", "")},
				Cloud: &management.Cloud{SecretRef: ref("cloud-token", "")},
			},
			[]string{"ns/cloud-token"}),
		Entry("a Gravitee Cloud inline token, which replaces auth.secretRef: no Secret",
			&management.Context{
				Auth:  &management.Auth{SecretRef: ref("apim-token", "")},
				Cloud: &management.Cloud{Token: "token"},
			},
			[]string{}),
		Entry("an empty cloud section: auth.secretRef",
			&management.Context{
				Auth:  &management.Auth{SecretRef: ref("apim-token", "")},
				Cloud: &management.Cloud{},
			},
			[]string{"ns/apim-token"}),
		Entry("an inline bearer token: no Secret",
			&management.Context{Auth: &management.Auth{BearerToken: "token"}},
			[]string{}),
		Entry("no spec: no Secret", nil, []string{}),
	)
})
