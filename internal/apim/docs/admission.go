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
	"strings"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/navigation"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
)

// DryRun validates the page against APIM without persisting it. It returns APIM's validation errors as
// findings, with the tryItURL hidden, and APIM's error when the call fails.
func DryRun(ctx context.Context, client *apim.SDKClient, dto DTO) (*errors.AdmissionErrors, error) {
	if client == nil {
		return nil, nil
	}
	state, err := put(ctx, client, dto, true)
	if err != nil {
		return nil, err
	}
	hideTryItURL(state.Errors, dto)
	return navigation.Findings(state.Errors), nil
}

// tryItURLNotShown replaces the tryItURL in APIM's findings, worded like the values drift redacts.
const tryItURLNotShown = "(was: not shown)"

// hideTryItURL removes the tryItURL the page declares from APIM's findings. APIM names the refused value
// ("(was: <tryItURL>)"), and a templated tryItURL can come from a Secret: the value would reach the
// admission error, kubectl and the operator log. DryRun cannot tell where the value came from, so it is
// hidden whatever its source. Only that exact text is replaced, so a short value never alters another
// part of a message.
func hideTryItURL(findings *sdk.Errors, dto DTO) {
	configuration := dto.Configuration
	if findings == nil || configuration == nil || configuration.Openapi == nil ||
		configuration.Openapi.TryItURL == nil || *configuration.Openapi.TryItURL == "" {
		return
	}
	shown := "(was: " + *configuration.Openapi.TryItURL + ")"
	for i, message := range findings.Severe {
		findings.Severe[i] = strings.ReplaceAll(message, shown, tryItURLNotShown)
	}
	for i, message := range findings.Warning {
		findings.Warning[i] = strings.ReplaceAll(message, shown, tryItURLNotShown)
	}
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
