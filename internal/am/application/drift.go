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


package application

import (
	amsdk "github.com/gravitee-io/gravitee-automation-sdk/am-sdk/v2/pkg/sdk"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
)

// DriftKeys pairs the application's lists of objects by identity, whatever their positions: AM keeps identity
// providers ordered by priority.
var DriftKeys = []plain.ListKey{
	{Path: "identityProviders", Key: plain.Fields("identity")},
	{Path: "settings.oauth.scopeSettings", Key: plain.Fields("scope")},
	{Path: "settings.oauth.tokenCustomClaims", Key: plain.Fields("tokenType", "claimName")},
	{Path: "settings.oauth.userinfoCustomClaims", Key: plain.Fields("claimName")},
	{Path: "settings.saml.assertionAttributes", Key: plain.Fields("name")},
}

// StoredRemote returns the application AM answered at the operator's last write, which the status of old keeps.
func StoredRemote(old *v1alpha1.AMApplication, dto Application) (Application, bool, error) {
	state, ok, err := am.StoredState[amsdk.Application](old)
	if !ok || err != nil {
		return Application{}, ok, err
	}
	return Application{Application: state, DomainKey: dto.DomainKey}, true, nil
}

// DriftSpecs returns the specs drift compares: AM's answer at the last write, the resource's and AM's current one.
func DriftSpecs(stored, newer, remote Application, _ string) (any, any, any) {
	return am.DriftSpecs(stored.Application, newer.Application, remote.Application,
		am.Set("settings.oauth.lightweightJwtSettings.allowedAccessTokenClaims"),
		am.Set("settings.oauth.lightweightJwtSettings.allowedIdTokenClaims"),
	)
}
