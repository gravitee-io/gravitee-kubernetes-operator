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

package portal

import (
	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/navigation"
)

// DriftSpecs returns the portals drift compares when the status keeps APIM's answer at the last write: stored, the
// resource's and APIM's current one. One rule: a visibility the resource leaves unset is resolved as APIM resolves
// it, so a console change to it is still drift, as it was before the stored answer.
func DriftSpecs(stored, newer, remote sdk.Portal, _ string) (sdk.Portal, sdk.Portal, sdk.Portal) {
	newer.Navigation = navigation.WithResolvedTopNavbar(newer.Navigation)
	if newer.Structure != nil {
		newer.Structure = &sdk.PortalNavigationStructure{TopNavbar: navigation.WithResolvedTopNavbar(newer.Structure.TopNavbar)}
	}
	return stored, newer, remote
}
