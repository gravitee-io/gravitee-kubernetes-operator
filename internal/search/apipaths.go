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

package search

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"sort"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"k8s.io/apimachinery/pkg/util/errors"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
)

const (
	ApiContextPathField   IndexField = "api-context-path"
	ApiV4ContextPathField IndexField = "api-v4-context-path"
)

// ContextPathKey is the form a context path is indexed and looked up in. Two paths conflict when
// their keys are equal.
func ContextPathKey(path string) string {
	return filepath.Clean(path)
}

func initContextPathIndexes(ctx context.Context, c cache.Cache) error {
	return errors.NewAggregate([]error{
		newIndexer(ctx, c, &v1alpha1.ApiDefinition{}, ApiContextPathField,
			indexContextPaths[*v1alpha1.ApiDefinition]),
		newIndexer(ctx, c, &v1alpha1.ApiV4Definition{}, ApiV4ContextPathField,
			indexContextPaths[*v1alpha1.ApiV4Definition]),
	})
}

// indexContextPaths indexes an API by the key of each of its context paths, once per key.
func indexContextPaths[T core.ApiDefinitionObject](api T, fields *[]string) {
	seen := make(map[string]bool)
	for _, path := range api.GetContextPaths() {
		key := ContextPathKey(path)
		if seen[key] {
			continue
		}
		seen[key] = true
		*fields = append(*fields, key)
	}
}

// ContextPathsReady is a readiness check that fails until c holds every ApiDefinition and ApiV4Definition.
// Until then FindAPIsByContextPath fails or blocks, and admission refuses the API; the manager serves the
// webhooks before it starts the cache. The check covers these two kinds only: an unrelated informer that
// cannot sync must not take the webhooks down.
func ContextPathsReady(c cache.Cache) healthz.Checker {
	return func(req *http.Request) error {
		for _, api := range []client.Object{&v1alpha1.ApiDefinition{}, &v1alpha1.ApiV4Definition{}} {
			informer, err := c.GetInformer(req.Context(), api, cache.BlockUntilSynced(false))
			if err != nil {
				return fmt.Errorf("cannot get the informer of %T: %w", api, err)
			}
			if !informer.HasSynced() {
				return fmt.Errorf("the cache of %T is not synced", api)
			}
		}
		return nil
	}
}

// FindAPIsByContextPath returns the ApiDefinitions, then the ApiV4Definitions, holding a context path
// whose key is ContextPathKey(path). Each kind is sorted by "namespace/name" as a string, the order an
// API server LIST returns. An empty namespace searches every namespace the cache holds.
func FindAPIsByContextPath(ctx context.Context, namespace, path string) ([]core.ApiDefinitionObject, error) {
	key := ContextPathKey(path)

	v2 := &v1alpha1.ApiDefinitionList{}
	if err := listByContextPath(ctx, v2, ApiContextPathField, key, namespace); err != nil {
		return nil, err
	}

	v4 := &v1alpha1.ApiV4DefinitionList{}
	if err := listByContextPath(ctx, v4, ApiV4ContextPathField, key, namespace); err != nil {
		return nil, err
	}

	v2APIs := make([]core.ApiDefinitionObject, 0, len(v2.Items))
	for i := range v2.Items {
		v2APIs = append(v2APIs, &v2.Items[i])
	}
	v4APIs := make([]core.ApiDefinitionObject, 0, len(v4.Items))
	for i := range v4.Items {
		v4APIs = append(v4APIs, &v4.Items[i])
	}
	sortByNamespacedName(v2APIs)
	sortByNamespacedName(v4APIs)

	return append(v2APIs, v4APIs...), nil
}

func listByContextPath(
	ctx context.Context,
	list client.ObjectList,
	field IndexField,
	key, namespace string,
) error {
	opts := []client.ListOption{client.MatchingFields{field.String(): key}}
	if namespace != "" {
		opts = append(opts, client.InNamespace(namespace))
	}
	return k8s.GetClient().List(ctx, list, opts...)
}

func sortByNamespacedName(apis []core.ApiDefinitionObject) {
	sort.SliceStable(apis, func(i, j int) bool {
		return namespacedName(apis[i]) < namespacedName(apis[j])
	})
}

func namespacedName(api core.ApiDefinitionObject) string {
	return api.GetNamespace() + "/" + api.GetName()
}
