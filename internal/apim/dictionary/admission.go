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

package dictionary

import (
	"context"
	"net/http"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
)

// DryRun validates the dictionary against APIM without persisting it. A refused call is reported as a severe
// finding with APIM's message, without the lifecycle's "dry run failed:" prefix, as before the SDK.
func DryRun(ctx context.Context, client *apim.SDKClient, dto DTO) (*errors.AdmissionErrors, error) {
	errs := errors.NewAdmissionErrors()
	state, _, err := upsert(ctx, client, dto, true)
	if err != nil {
		errs.AddSevere(err.Error())
		return errs, nil
	}
	if state.Errors == nil {
		return errs, nil
	}
	for _, severe := range state.Errors.Severe {
		errs.AddSevere(severe)
	}
	for _, warning := range state.Errors.Warning {
		errs.AddWarning(warning)
	}
	return errs, nil
}

// GetRemote fetches the dictionary from APIM as the payload a PUT would send, for drift detection.
func GetRemote(ctx context.Context, client *apim.SDKClient, dto DTO) (DTO, error) {
	state, err := GetState(ctx, client, dto)
	if err != nil {
		return DTO{}, err
	}
	return DTO{Dictionary: state.Spec()}, nil
}

// StoredRemote returns the remote as of the operator's last write, from the answer the status of old keeps, mapped
// as GetRemote maps a fetched one. False when the status keeps no answer of the current version.
func StoredRemote(old *v1alpha1.Dictionary, _ DTO) (DTO, bool, error) {
	payload := old.GetRemotePayload()
	if !remote.IsCurrentVersion(payload) {
		return DTO{}, false, nil
	}
	var state sdk.DictionaryState
	if err := remote.Decode(payload, &state); err != nil {
		return DTO{}, false, err
	}
	return DTO{Dictionary: state.Spec()}, true, nil
}

// GetState fetches the dictionary state from APIM, server-managed fields (id, org, env) included. A missing
// dictionary is reported as a not found error.
func GetState(ctx context.Context, client *apim.SDKClient, dto DTO) (sdk.DictionaryState, error) {
	resp, err := client.GetDictionaryWithResponse(ctx, dto.Identity())
	if err = errors.FromSDKResponse(err, func() (*http.Response, []byte) {
		return resp.HTTPResponse, resp.Body
	}); err != nil {
		return sdk.DictionaryState{}, err
	}
	if resp.JSON200 == nil {
		return sdk.DictionaryState{}, errors.UnexpectedSDKResponse(resp.HTTPResponse)
	}
	return *resp.JSON200, nil
}
