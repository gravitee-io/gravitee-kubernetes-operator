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
	"context"
	"net/http"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/navigation"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
)

// DryRun validates the portal against APIM without persisting it. It returns APIM's validation errors as
// findings, and APIM's error when the call fails.
func DryRun(ctx context.Context, client *apim.SDKClient, dto sdk.Portal) (*errors.AdmissionErrors, error) {
	if client == nil {
		return nil, nil
	}
	state, _, err := put(ctx, client, dto, true)
	if err != nil {
		return nil, err
	}
	return navigation.Findings(state.Errors), nil
}

// StoredRemote returns the portal as of the operator's last write, from the answer the status of old keeps, as
// GetRemote returns a fetched one. False when the status keeps no answer of the current version.
func StoredRemote(old *v1alpha1.Portal, _ sdk.Portal) (sdk.Portal, bool, error) {
	payload, hash := old.GetRemotePayload()
	if payload == "" || !remote.IsCurrentVersion(hash) {
		return sdk.Portal{}, false, nil
	}
	var state sdk.PortalState
	if err := remote.Decode(payload, &state); err != nil {
		return sdk.Portal{}, false, err
	}
	return state.Spec(), true, nil
}

// RemoteUnchanged tells whether remote is what APIM answered at the operator's last write, from the hash the status of
// old keeps.
func RemoteUnchanged(old *v1alpha1.Portal, remoteSpec sdk.Portal) bool {
	_, stored := old.GetRemotePayload()
	return remote.Unchanged(stored, remoteSpec)
}

// GetRemote fetches the portal from APIM as the payload a PUT would send, for drift detection.
func GetRemote(ctx context.Context, client *apim.SDKClient, dto sdk.Portal) (sdk.Portal, error) {
	state, err := GetState(ctx, client, dto)
	if err != nil {
		return sdk.Portal{}, err
	}
	return state.Spec(), nil
}

// GetState fetches the portal state from APIM, including the server-managed fields.
func GetState(ctx context.Context, client *apim.SDKClient, dto sdk.Portal) (sdk.PortalState, error) {
	if client == nil {
		return sdk.PortalState{}, navigation.ErrNoClient
	}
	resp, err := client.GetPortalWithResponse(ctx, dto.Identity())
	if err = errors.FromSDKResponse(err, func() (*http.Response, []byte) {
		return resp.HTTPResponse, resp.Body
	}); err != nil {
		return sdk.PortalState{}, err
	}
	if resp.JSON200 == nil {
		return sdk.PortalState{}, errors.UnexpectedSDKResponse(resp.HTTPResponse)
	}
	return *resp.JSON200, nil
}
