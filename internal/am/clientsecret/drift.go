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


package clientsecret

import (
	amsdk "github.com/gravitee-io/gravitee-automation-sdk/am-sdk/v2/pkg/sdk"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am"
)

// StoredRemote returns the client secret AM answered at the operator's last write, which the status of old keeps.
func StoredRemote(old *v1alpha1.AMClientSecret, dto ClientSecret) (ClientSecret, bool, error) {
	state, ok, err := am.StoredState[amsdk.ClientSecret](old)
	if !ok || err != nil {
		return ClientSecret{}, ok, err
	}
	return ClientSecret{ClientSecret: state, DomainKey: dto.DomainKey, ApplicationKey: dto.ApplicationKey}, true, nil
}

// DriftSpecs returns the specs drift compares: AM's answer at the last write, the resource's and AM's current one.
// AM never answers the secret's value: it is left out, so no report ever shows it.
func DriftSpecs(stored, newer, remote ClientSecret, _ string) (any, any, any) {
	return am.DriftSpecs(stored.ClientSecret, newer.ClientSecret, remote.ClientSecret, am.LeftOut("value"))
}
