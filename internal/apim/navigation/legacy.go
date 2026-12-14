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

package navigation

import (
	"context"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/model"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s/dynamic"
)

// An API created before the Automation API keeps the id APIM gave it and has no hrid: APIM addresses it by that
// id, with a flag, in a listing entry and in the path of its pages and links.

// ResolveLegacyAPIs reads the APIs the references name and records the id of each one created before the
// Automation API. A reference that cannot be read is left out: its hrid is sent, as for any other API, and the
// checks that read the reference, or APIM, report it.
func ResolveLegacyAPIs(ctx context.Context, ns string, apiRefs ...*refs.NamespacedName) v1alpha1.PortalNavigationResolved {
	var resolved v1alpha1.PortalNavigationResolved
	for _, ref := range apiRefs {
		if ref == nil {
			continue
		}
		// Resolving writes the namespace into the reference: resolve a copy, the resource's own stays as written
		refCopy := *ref
		if api, err := dynamic.ResolveAPI(ctx, &refCopy, ns); err == nil {
			record(&resolved, *ref, ns, api)
		}
	}
	return resolved
}

// LegacyAPI records the id of parent when it is the API apiRef names and was created before the Automation API.
func LegacyAPI(parent core.ContextAwareObject, apiRef *refs.NamespacedName, ns string) v1alpha1.PortalNavigationResolved {
	var resolved v1alpha1.PortalNavigationResolved
	if api, ok := parent.(core.ApiDefinitionObject); ok && apiRef != nil {
		record(&resolved, *apiRef, ns, api)
	}
	return resolved
}

func record(resolved *v1alpha1.PortalNavigationResolved, ref refs.NamespacedName, ns string, api core.ApiDefinitionObject) {
	if !model.APIUsesUUID(api) {
		return
	}
	if resolved.LegacyAPIIDs == nil {
		resolved.LegacyAPIIDs = map[string]string{}
	}
	resolved.LegacyAPIIDs[hridOf(ref, ns)] = api.GetID()
}

// LegacyAPIID returns the id to send for the API an hrid names, and whether it is the id of an API created before
// the Automation API.
func LegacyAPIID(resolved v1alpha1.PortalNavigationResolved, apiHrid string) (string, bool) {
	id, ok := resolved.LegacyAPIIDs[apiHrid]
	if !ok {
		return apiHrid, false
	}
	return id, true
}
