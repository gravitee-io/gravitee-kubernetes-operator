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
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
)

// Upsert creates or updates the dictionary in APIM. The org and env come from APIM's answer, as before the SDK.
func Upsert(ctx context.Context, client *apim.SDKClient, dto DTO) (Response, error) {
	state, answer, err := upsert(ctx, client, dto, false)
	if err != nil {
		return Response{}, err
	}
	return Response{
		State:  state,
		Answer: answer,
		OrgID:  valueOr(state.OrganizationId),
		EnvID:  valueOr(state.EnvironmentId),
	}, nil
}

// upsert sends the dictionary and returns the state APIM answered, decoded and as received.
func upsert(ctx context.Context, client *apim.SDKClient, dto DTO, dryRun bool) (sdk.DictionaryState, []byte, error) {
	resp, err := client.UpsertDictionaryWithResponse(ctx, &sdk.UpsertDictionaryParams{DryRun: &dryRun}, dto.Dictionary)
	if err = errors.FromSDKResponse(err, func() (*http.Response, []byte) {
		return resp.HTTPResponse, resp.Body
	}); err != nil {
		return sdk.DictionaryState{}, nil, err
	}
	if resp.JSON200 == nil {
		return sdk.DictionaryState{}, nil, errors.UnexpectedSDKResponse(resp.HTTPResponse)
	}
	return *resp.JSON200, remote.StoredState(resp.HTTPResponse.Header, resp.Body), nil
}

// StoredAnswer returns APIM's answer to an upsert, for ResourceLifecycle.StoredAnswer.
func StoredAnswer(resp Response) ([]byte, bool) {
	if resp.Answer == nil {
		return nil, false
	}
	return resp.Answer, true
}

// Delete removes the dictionary from APIM. A dictionary already gone counts as deleted.
func Delete(ctx context.Context, client *apim.SDKClient, dto DTO) error {
	resp, err := client.DeleteDictionaryWithResponse(ctx, dto.Identity())
	return errors.IgnoreNotFound(errors.FromSDKResponse(err, func() (*http.Response, []byte) {
		return resp.HTTPResponse, resp.Body
	}))
}

// UpdateStatus copies the upsert response into the CR status. A dictionary is always addressed by its hrid, so
// every successful write marks it Automation API managed.
func UpdateStatus(_ context.Context, obj *v1alpha1.Dictionary, resp Response) error {
	obj.Status.ID = valueOr(resp.State.Id)
	obj.Status.OrgID = resp.GetOrgID()
	obj.Status.EnvID = resp.GetEnvID()
	k8s.AddAutomationAPIManagedCondition(obj)
	return nil
}
