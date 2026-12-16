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
	"context"
	"net/http"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/authz"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/model"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
)

// DryRun validates the entity with its resolved targets without persisting it. The platform refuses an entityId
// another source holds (AUTHZ-5), reserved attribute keys, duplicate or cyclic parents, an Action with targets and
// an entity off a strict schema. A dry run answers 200 with its findings; a refusal body is read the same way
// should the platform answer one. Any other failure returns the error.
func DryRun(ctx context.Context, client *apim.SDKClient, dto sdk.AuthzEntity) (*errors.AdmissionErrors, error) {
	state, _, err := upsert(ctx, client, dto, true)
	if err != nil {
		if findings, refused := model.AutomationRefusal(err); refused {
			return errors.NewAdmissionErrorsFromStatus(findings), nil
		}
		return nil, err
	}
	return errors.NewAdmissionErrorsFromStatus(authz.ToStatusErrors(state.Errors)), nil
}

// GetRemote reads the entity as the payload a PUT would send, for drift detection.
func GetRemote(ctx context.Context, client *apim.SDKClient, dto sdk.AuthzEntity) (sdk.AuthzEntity, error) {
	resp, err := client.GetAuthzEntityWithResponse(ctx, dto.Hrid)
	if err = errors.FromSDKResponse(err, func() (*http.Response, []byte) {
		return resp.HTTPResponse, resp.Body
	}); err != nil {
		return sdk.AuthzEntity{}, err
	}
	if resp.JSON200 == nil {
		return sdk.AuthzEntity{}, errors.UnexpectedSDKResponse(resp.HTTPResponse)
	}
	return resp.JSON200.Spec(), nil
}

// StoredRemote returns the remote as of the operator's last write, from the answer the status of old keeps, mapped
// as GetRemote maps a fetched one. False when the status keeps no answer of the current version.
func StoredRemote(old *v1alpha1.AuthzEntity, _ sdk.AuthzEntity) (sdk.AuthzEntity, bool, error) {
	payload := old.GetRemotePayload()
	if !remote.IsCurrentVersion(payload) {
		return sdk.AuthzEntity{}, false, nil
	}
	var state sdk.AuthzEntityState
	if err := remote.Decode(payload, &state); err != nil {
		return sdk.AuthzEntity{}, false, err
	}
	return state.Spec(), true, nil
}
