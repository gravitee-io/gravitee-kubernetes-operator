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

package service

import (
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/client"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	gohttp "github.com/gravitee-io/gravitee-kubernetes-operator/internal/http"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
)

// navigationAPIHrid is how a listing entry, an API page or an API link names its API: by hrid, or, for an API created
// before the Automation API, by its id, which APIM reads with the flag (GKO-3517).
func navigationAPIHrid(api core.ApiDefinitionObject) (string, bool) {
	if api.GetID() != "" && !k8s.IsAutomationAPIManaged(api) {
		return api.GetID(), true
	}
	return hridOfAPI(api), false
}

func hridOfAPI(api core.ApiDefinitionObject) string {
	ref := refs.NewNamespacedNameFromObject(api)
	return ref.HRID()
}

// apiNavigationTarget is the collection of the pages or links of api.
func apiNavigationTarget(c *client.Client, api core.ApiDefinitionObject, collection string) *gohttp.URL {
	apiHrid, containsUUID := navigationAPIHrid(api)
	url := c.AutomationTarget("apis").WithPath(apiHrid).WithPath(collection)
	if containsUUID {
		url = url.WithQueryParam("hridContainsApiUUID", "true")
	}
	return url
}

// legacyAPIIDs maps the hrid of each API created before the Automation API to its id.
func legacyAPIIDs(apis []core.ApiDefinitionObject) map[string]string {
	ids := map[string]string{}
	for _, api := range apis {
		if id, containsUUID := navigationAPIHrid(api); containsUUID {
			ids[hridOfAPI(api)] = id
		}
	}
	return ids
}
