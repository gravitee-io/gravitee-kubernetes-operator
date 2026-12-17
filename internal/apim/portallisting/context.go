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

package portallisting

import "github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"

// SameContext reports whether two management context refs point to the same object.
// Each ref's empty namespace defaults to its own owning resource's namespace
// (portalNs / apiNs), since a contextRef without a namespace is resolved relative to
// the resource that declares it — not to the listing.
func SameContext(portalCtx core.ObjectRef, portalNs string, apiCtx core.ObjectRef, apiNs string) bool {
	pNs := portalCtx.GetNamespace()
	if pNs == "" {
		pNs = portalNs
	}
	aNs := apiCtx.GetNamespace()
	if aNs == "" {
		aNs = apiNs
	}
	return portalCtx.GetName() == apiCtx.GetName() && pNs == aNs
}
