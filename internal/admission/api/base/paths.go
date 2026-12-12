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

package base

import (
	"context"
	"net/url"
	"path/filepath"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s/dynamic"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/search"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type Conflict struct {
	ID                string
	Path              string
	CreationTimestamp metaV1.Time
	Tags              []string
}

func (p Conflict) IsZero() bool {
	return p.ID == "" && p.Path == ""
}

func ValidateNoConflictingPath(ctx context.Context, api core.ApiDefinitionObject) *errors.AdmissionError {
	if k8s.HasHTTPRouteOwner(api.GetOwnerReferences()) {
		return nil
	}
	if conflicting, err := findCachedConflict(ctx, api); err != nil {
		return errors.NewSevere(err.Error())
	} else if !conflicting.IsZero() {
		return errors.NewSeveref(
			"invalid API context path [%s]. API [%s] is already defined with the same path",
			conflicting.Path, conflicting.ID,
		)
	}
	return nil
}

// findCachedConflict looks each context path of api up in the manager's cache index, in place of the
// LIST of every API FindConflictingPath runs.
func findCachedConflict(ctx context.Context, api core.ApiDefinitionObject) (Conflict, error) {
	lookupNs := api.GetNamespace()
	if env.Config.CheckApiContextPathConflictInCluster {
		lookupNs = ""
	}
	for _, apiPath := range api.GetContextPaths() {
		if _, err := url.Parse(apiPath); err != nil {
			return Conflict{}, errors.NewSeveref(
				"path [%s] is invalid",
				apiPath,
			)
		}

		existing, err := search.FindAPIsByContextPath(ctx, lookupNs, apiPath)
		if err != nil {
			return Conflict{}, errors.NewSevere(err.Error())
		}
		for _, other := range existing {
			if other.GetName() == api.GetName() && other.GetNamespace() == api.GetNamespace() {
				continue
			}
			return Conflict{
				ID:                other.GetNamespace() + "/" + other.GetName(),
				Path:              matchingPath(other, apiPath),
				CreationTimestamp: other.GetCreationTimestamp(),
				Tags:              other.GetTags(),
			}, nil
		}
	}
	return Conflict{}, nil
}

// matchingPath returns the first context path of api, as written, whose key is the key of path.
func matchingPath(api core.ApiDefinitionObject, path string) string {
	key := search.ContextPathKey(path)
	for _, p := range api.GetContextPaths() {
		if search.ContextPathKey(p) == key {
			return p
		}
	}
	return path
}

// FindConflictingPath lists every API in scope and compares their context paths with those of api. The
// HTTPRoute controller calls it; admission uses findCachedConflict.
func FindConflictingPath(ctx context.Context, api core.ApiDefinitionObject) (Conflict, error) {
	apiPaths := api.GetContextPaths()
	existingPaths, err := getExistingPaths(ctx, api)
	if err != nil {
		return Conflict{}, errors.NewSevere(err.Error())
	}
	for _, apiPath := range apiPaths {
		if _, err := url.Parse(apiPath); err != nil {
			return Conflict{}, errors.NewSeveref(
				"path [%s] is invalid",
				apiPath,
			)
		}

		if conflictingPath := findConflictingPathAPI(existingPaths, apiPath); !conflictingPath.IsZero() {
			return conflictingPath, nil
		}
	}
	return Conflict{}, nil
}

func getExistingPaths(ctx context.Context, api core.ApiDefinitionObject) ([]Conflict, error) {
	existingPaths := make([]Conflict, 0)
	lookupNs := api.GetNamespace()
	if env.Config.CheckApiContextPathConflictInCluster {
		lookupNs = ""
	}
	apis, err := dynamic.GetAPIs(ctx, dynamic.ListOptions{
		Namespace: lookupNs,
		Excluded: []core.ObjectRef{
			api.GetRef(),
		},
	})
	if err != nil {
		return existingPaths, err
	}

	for _, api := range apis {
		paths := make([]Conflict, 0)
		apiPaths := api.GetContextPaths()
		for _, path := range apiPaths {
			paths = append(paths, Conflict{
				api.GetNamespace() + "/" + api.GetName(),
				path,
				api.GetCreationTimestamp(),
				api.GetTags(),
			})
		}
		existingPaths = append(existingPaths, paths...)
	}
	return existingPaths, nil
}

func findConflictingPathAPI(existingPaths []Conflict, path string) Conflict {
	for _, existingPath := range existingPaths {
		if filepath.Clean(existingPath.Path) == filepath.Clean(path) {
			return existingPath
		}
	}
	return Conflict{}
}
