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


package reporter

import (
	amsdk "github.com/gravitee-io/gravitee-automation-sdk/am-sdk/v2/pkg/sdk"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
)

// DriftKeys pairs attribute mappings by exported name, whatever their positions.
var DriftKeys = []plain.ListKey{{Path: "attributeMappings", Key: plain.Fields("exportedName")}}

// StoredRemote returns the reporter AM answered at the operator's last write, which the status of old keeps.
func StoredRemote(old *v1alpha1.AMReporter, dto Reporter) (Reporter, bool, error) {
	state, ok, err := am.StoredState[amsdk.Reporter](old)
	if !ok || err != nil {
		return Reporter{}, ok, err
	}
	return Reporter{Reporter: state, DomainKey: dto.DomainKey}, true, nil
}

// DriftSpecs returns the specs drift compares: AM's answer at the last write, the resource's and AM's current one.
// The configuration is compared field by field, its masked values left out.
func DriftSpecs(stored, newer, remote Reporter, _ string) (any, any, any) {
	return am.DriftSpecs(stored.Reporter, newer.Reporter, remote.Reporter,
		am.Configuration,
		am.Set("attributeMappingEventTypes"),
	)
}
