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

package subscription

import (
	"context"
	"net/http"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
)

// GetRemote fetches the subscription from APIM as the payload a PUT would send, for drift detection.
func GetRemote(ctx context.Context, client *apim.SDKClient, dto DTO) (DTO, error) {
	state, err := GetState(ctx, client, dto)
	if err != nil {
		return DTO{}, err
	}
	return FromState(state, dto), nil
}

// StoredRemote returns the remote as of the operator's last write, from the answer the status of old keeps, mapped
// as GetRemote maps a fetched one. False when the status keeps no answer of the current version.
func StoredRemote(old *v1alpha1.Subscription, dto DTO) (DTO, bool, error) {
	payload := old.GetRemotePayload()
	if !remote.IsCurrentVersion(payload) {
		return DTO{}, false, nil
	}
	var state sdk.SubscriptionState
	if err := remote.Decode(payload, &state); err != nil {
		return DTO{}, false, err
	}
	return FromState(state, dto), true, nil
}

// FromState turns the state APIM answers into the payload a PUT would send, addressed as dto is. APIM sets no hrid
// on a subscription read by its UUID: its id, the UUID the CR maps as its hrid, stands in for it.
func FromState(state sdk.SubscriptionState, dto DTO) DTO {
	remote := DTO{Subscription: state.Spec(), ApiHrid: dto.ApiHrid, Legacy: dto.Legacy}
	if dto.Legacy.HridContainsUUID && state.Id != nil {
		remote.Hrid = *state.Id
	}
	applyLegacyPlan(&remote, dto)
	return remote
}

// GetState fetches the subscription state from APIM, including the server-managed fields (id, start date).
func GetState(ctx context.Context, client *apim.SDKClient, dto DTO) (sdk.SubscriptionState, error) {
	resp, err := client.GetApiSubscriptionWithResponse(ctx, dto.ApiHrid, dto.Hrid, dto.Legacy.getParams())
	if err = errors.FromSDKResponse(err, func() (*http.Response, []byte) {
		return resp.HTTPResponse, resp.Body
	}); err != nil {
		return sdk.SubscriptionState{}, err
	}
	if resp.JSON200 == nil {
		return sdk.SubscriptionState{}, errors.UnexpectedSDKResponse(resp.HTTPResponse)
	}
	return *resp.JSON200, nil
}

// DryRun checks nothing: the SDK declares no subscription dry run.
func DryRun(context.Context, *apim.SDKClient, DTO) (*errors.AdmissionErrors, error) {
	return nil, nil
}
