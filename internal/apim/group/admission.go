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

package group

import (
	"context"
	"net/http"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/remote"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
)

// PayloadChanged reports an update the controller will send to APIM: a spec change, or a change of the
// ignore-members annotation, which decides whether the members are sent. It is the condition the reconcile
// predicate uses, so admission dry-runs every change the controller applies.
func PayloadChanged(oldObj, newObj *v1alpha1.Group) bool {
	return oldObj.GetSpec().Hash() != newObj.GetSpec().Hash() ||
		oldObj.GetAnnotations()[core.IgnoreMembersAnnotation] != newObj.GetAnnotations()[core.IgnoreMembersAnnotation]
}

// DryRun validates the group against APIM without persisting it. It returns APIM's validation errors as
// findings, and APIM's error when the call fails.
func DryRun(ctx context.Context, client *apim.SDKClient, dto DTO) (*errors.AdmissionErrors, error) {
	state, _, err := upsert(ctx, client, dto, true)
	if err != nil {
		return nil, err
	}
	errs := errors.NewAdmissionErrors()
	if state.Errors != nil {
		for _, severe := range state.Errors.Severe {
			errs.AddSevere(severe)
		}
		for _, warning := range state.Errors.Warning {
			errs.AddWarning(warning)
		}
	}
	return errs, nil
}

// GetRemote fetches the group from APIM as the payload a PUT would send, for drift detection.
// With ignore-members, it carries the CR members in place of the remote ones, so members never drift.
func GetRemote(ctx context.Context, client *apim.SDKClient, dto DTO) (DTO, error) {
	state, err := GetState(ctx, client, dto)
	if err != nil {
		return DTO{}, err
	}
	return RemoteDTO(dto, state), nil
}

// StoredRemote returns the remote as of the operator's last write, from the answer the status of old keeps, mapped
// as GetRemote maps a fetched one. False when the status keeps no answer of the current version.
func StoredRemote(old *v1alpha1.Group, dto DTO) (DTO, bool, error) {
	payload, hash := old.GetRemotePayload()
	if payload == "" || !remote.IsCurrentVersion(hash) {
		return DTO{}, false, nil
	}
	var state sdk.GroupState
	if err := remote.Decode(payload, &state); err != nil {
		return DTO{}, false, err
	}
	return RemoteDTO(dto, state), true, nil
}

// RemoteUnchanged tells whether remote is what APIM answered at the operator's last write, from the hash the status of
// old keeps.
func RemoteUnchanged(old *v1alpha1.Group, remoteDTO DTO) bool {
	_, stored := old.GetRemotePayload()
	return remote.Unchanged(stored, remoteDTO.Group)
}

// RemoteDTO is the DTO of the fetched state, carrying the flags of the CR's dto.
func RemoteDTO(dto DTO, state sdk.GroupState) DTO {
	// Spec is a shallow copy of the state: only reassign its fields, never mutate shared slices or maps.
	remote := DTO{Group: state.Spec(), HridContainsUUID: dto.HridContainsUUID, IgnoreMembers: dto.IgnoreMembers}
	if dto.IgnoreMembers {
		// APIM owns the members under ignore-members: report the CR's own, so they are never compared.
		remote.Members = dto.Members
	}
	return remote
}

// GetState fetches the group state from APIM, including the server-managed fields (id, member count).
func GetState(ctx context.Context, client *apim.SDKClient, dto DTO) (sdk.GroupState, error) {
	resp, err := client.GetGroupWithResponse(ctx, dto.Identity(),
		&sdk.GetGroupParams{HridContainsUUID: &dto.HridContainsUUID})
	if err = errors.FromSDKResponse(err, func() (*http.Response, []byte) {
		return resp.HTTPResponse, resp.Body
	}); err != nil {
		return sdk.GroupState{}, err
	}
	if resp.JSON200 == nil {
		return sdk.GroupState{}, errors.UnexpectedSDKResponse(resp.HTTPResponse)
	}
	return *resp.JSON200, nil
}
