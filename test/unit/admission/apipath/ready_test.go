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

package apipath_test

import (
	"context"
	"net/http"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	toolscache "k8s.io/client-go/tools/cache"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/search"
)

// syncingCache has a synced informer for the kinds set to true.
type syncingCache struct {
	cache.Cache
	v2, v4 bool
}

type informer struct {
	toolscache.SharedIndexInformer
	synced bool
}

func (i informer) HasSynced() bool { return i.synced }

func (c syncingCache) GetInformer(
	_ context.Context, obj client.Object, _ ...cache.InformerGetOption,
) (cache.Informer, error) {
	if _, ok := obj.(*v1alpha1.ApiV4Definition); ok {
		return informer{synced: c.v4}, nil
	}
	return informer{synced: c.v2}, nil
}

var _ = Describe("ContextPathsReady", func() {
	DescribeTable("is ready once both API kinds are synced",
		func(c syncingCache, ready bool) {
			req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "/readyz", nil)
			Expect(err).ToNot(HaveOccurred())

			err = search.ContextPathsReady(c)(req)

			if ready {
				Expect(err).ToNot(HaveOccurred())
			} else {
				Expect(err).To(MatchError(ContainSubstring("is not synced")))
			}
		},
		Entry("neither", syncingCache{}, false),
		Entry("ApiDefinition only", syncingCache{v2: true}, false),
		Entry("ApiV4Definition only", syncingCache{v4: true}, false),
		Entry("both", syncingCache{v2: true, v4: true}, true),
	)
})
