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

package authzentity

import (
	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/authz"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
)

// DriftKeys pairs parents by identity: APIM answers them sorted, the resource lists them in its own order.
var DriftKeys = []plain.ListKey{{Path: "parents", Key: plain.Fields("entityType", "entityId")}}

// DriftSpecs returns the specs drift compares when the status keeps APIM's answer at the last write: stored, the
// resource's and APIM's current one. Targets are compared sorted: APIM answers them sorted, the resource sends them in
// declaration order.
func DriftSpecs(stored, newer, remote sdk.AuthzEntity, _ string) (sdk.AuthzEntity, sdk.AuthzEntity, sdk.AuthzEntity) {
	stored.Targets = authz.SortedTargets(stored.Targets)
	newer.Targets = authz.SortedTargets(newer.Targets)
	remote.Targets = authz.SortedTargets(remote.Targets)
	return stored, newer, remote
}
