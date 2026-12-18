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

// Package portallisting syncs PortalListing resources with APIM through the APIM SDK.
package portallisting

import (
	"context"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/utils"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/navigation"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s/dynamic"
)

// DTO is the listing payload with the HRID of the portal it belongs to, which goes in the request path.
// The portal HRID is not sent and drift detection ignores it.
type DTO struct {
	sdk.PortalListing
	PortalHrid string `json:"-" drift:"ignore"`
}

// ToDTO maps a PortalListing CRD to the Automation API payload, entry by entry. An API ref without
// namespace points to the listing's namespace, as resolving it would. The APIs are not resolved here: an
// API created before the Automation API is sent by the id ResolveRefs recorded.
func ToDTO(obj *v1alpha1.PortalListing) (DTO, error) {
	apis := make([]sdk.PortalListingApiEntry, 0, len(obj.Spec.APIs))
	for i := range obj.Spec.APIs {
		entry := &obj.Spec.APIs[i]
		apiHrid, legacy := navigation.LegacyAPIID(obj.Resolved, hridOf(entry.Ref, obj.GetNamespace()))
		apis = append(apis, sdk.PortalListingApiEntry{
			ApiHrid:             apiHrid,
			ApiHridContainsUUID: trueOrNil(legacy),
			Location:            entry.Location,
			Order:               toIntPtr(entry.Order),
			Visibility:          toVisibility(entry.Visibility),
		})
	}
	return DTO{
		PortalListing: sdk.PortalListing{
			Hrid: refs.NewNamespacedNameFromObject(obj).HRID(),
			Apis: apis,
		},
		PortalHrid: hridOf(obj.Spec.Portal, obj.GetNamespace()),
	}, nil
}

func hridOf(ref refs.NamespacedName, ns string) string {
	if ref.IsMissingNamespace() {
		ref.SetNamespace(ns)
	}
	return ref.HRID()
}

func trueOrNil(v bool) *bool {
	if !v {
		return nil
	}
	return new(true)
}

func toIntPtr(v *int32) *int {
	if v == nil {
		return nil
	}
	i := int(*v)
	return &i
}

func toVisibility[V ~string](v *V) *sdk.PortalVisibility {
	if v == nil || *v == "" {
		return nil
	}
	visibility := sdk.PortalVisibility(*v)
	return &visibility
}

// CreateAPIMClient builds the SDK client of the management context of the portal the listing belongs to.
// Without a context, or while the portal is not synced, nothing was synced: the client is nil, Delete and
// DryRun then do nothing, and ResolveRefs refuses an upsert first.
func CreateAPIMClient(ctx context.Context, obj *v1alpha1.PortalListing) (*apim.SDKClient, error) {
	prtl, err := dynamic.ResolvePortal(ctx, obj.GetPortalRef(), obj.GetNamespace())
	if err != nil {
		return nil, err
	}
	if !prtl.HasContext() || dynamic.CheckPortalSynced(prtl) != nil {
		return nil, nil
	}
	return apim.SDKFromContextRef(ctx, prtl.ContextRef(), prtl.GetNamespace())
}

// Response is what Upsert returns: the listing state APIM answers, and the org and env it reports.
type Response struct {
	State sdk.PortalListingState
	// Answer is APIM's answer as received, kept in the status for drift detection.
	Answer []byte
	OrgID  string
	EnvID  string
}

func newResponse(state sdk.PortalListingState) Response {
	return Response{
		State: state,
		OrgID: utils.SafeDereference(state.OrganizationId),
		EnvID: utils.SafeDereference(state.EnvironmentId),
	}
}

func (r Response) GetOrgID() string {
	return r.OrgID
}

func (r Response) GetEnvID() string {
	return r.EnvID
}
