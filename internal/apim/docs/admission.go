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

package docs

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

// DryRun validates the page against APIM without persisting it. It returns APIM's validation errors as
// findings, and APIM's error when the call fails.
func DryRun(ctx context.Context, client *apim.SDKClient, dto DTO) (*errors.AdmissionErrors, error) {
	if client == nil {
		return nil, nil
	}
	state, _, err := put(ctx, client, dto, true)
	if err != nil {
		return nil, err
	}
	return navigation.Findings(state.Errors), nil
}

// StoredRemote returns the page as of the operator's last write, from the answer the status of old keeps, as
// GetRemote returns a fetched one. False when the status keeps no answer of the current version.
func StoredRemote(old *v1alpha1.Documentation, dto DTO) (DTO, bool, error) {
	payload := old.GetRemotePayload()
	if !remote.IsCurrentVersion(payload) {
		return DTO{}, false, nil
	}
	var state sdk.DocumentationState
	if err := remote.Decode(payload, &state); err != nil {
		return DTO{}, false, err
	}
	return DTO{Documentation: state.Spec(), Parent: dto.Parent}, true, nil
}

// GetRemote fetches the page from APIM as the payload a PUT would send, for drift detection.
func GetRemote(ctx context.Context, client *apim.SDKClient, dto DTO) (DTO, error) {
	state, err := GetState(ctx, client, dto)
	if err != nil {
		return DTO{}, err
	}
	return DTO{Documentation: state.Spec(), Parent: dto.Parent}, nil
}

// GetState fetches the page state from APIM, including the server-managed fields.
func GetState(ctx context.Context, client *apim.SDKClient, dto DTO) (sdk.DocumentationState, error) {
	if client == nil {
		return sdk.DocumentationState{}, navigation.ErrNoClient
	}
	var (
		state    *sdk.DocumentationState
		httpResp func() (*http.Response, []byte)
		err      error
	)
	if dto.Parent.IsAPI() {
		var resp *sdk.GetApiDocumentationResponse
		resp, err = client.GetApiDocumentationWithResponse(ctx, dto.Parent.ApiHrid, dto.Identity(),
			&sdk.GetApiDocumentationParams{HridContainsApiUUID: dto.Parent.HridContainsApiUUID()})
		httpResp = func() (*http.Response, []byte) { return resp.HTTPResponse, resp.Body }
		if err == nil {
			state = resp.JSON200
		}
	} else {
		var resp *sdk.GetPortalDocumentationResponse
		resp, err = client.GetPortalDocumentationWithResponse(ctx, dto.Parent.PortalHrid, dto.Identity())
		httpResp = func() (*http.Response, []byte) { return resp.HTTPResponse, resp.Body }
		if err == nil {
			state = resp.JSON200
		}
	}
	if err = errors.FromSDKResponse(err, httpResp); err != nil {
		return sdk.DocumentationState{}, err
	}
	if state == nil {
		resp, _ := httpResp()
		return sdk.DocumentationState{}, errors.UnexpectedSDKResponse(resp)
	}
	return *state, nil
}
