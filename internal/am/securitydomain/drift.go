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


package securitydomain

import (
	amsdk "github.com/gravitee-io/gravitee-automation-sdk/am-sdk/v2/pkg/sdk"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
)

const defaultAllowedAlgorithms = "oidc.workloadIdentitySettings.defaultAllowedAlgorithms"

// DriftKeys pairs virtual hosts by host and path, whatever their positions.
var DriftKeys = []plain.ListKey{{Path: "vhosts", Key: plain.Fields("host", "path")}}

// StoredRemote returns the domain AM answered at the operator's last write, which the status of old keeps.
func StoredRemote(old *v1alpha1.AMSecurityDomain, _ amsdk.Domain) (amsdk.Domain, bool, error) {
	return am.StoredState[amsdk.Domain](old)
}

// DriftSpecs returns the specs drift compares: AM's answer at the last write, the resource's and AM's current one.
// Sharding tags a resource leaves out still count: the next write removes the domain from those gateways. AM adds
// its default allowed algorithms to the ones a resource declares.
func DriftSpecs(stored, newer, remote amsdk.Domain, _ string) (any, any, any) {
	return am.DriftSpecs(stored, newer, remote,
		am.Set("tags"),
		am.OmittedIsEmpty("tags"),
		am.Set("corsSettings.allowedOrigins"),
		am.Set("corsSettings.allowedHeaders"),
		am.Set("corsSettings.allowedMethods"),
		am.OnlyDeclared(defaultAllowedAlgorithms),
		am.Set(defaultAllowedAlgorithms),
	)
}
