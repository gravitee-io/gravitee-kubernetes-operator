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

package portallisting

import (
	"context"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/drift"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/model"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/service"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s/dynamic"
)

func mergeDriftValidation(
	ctx context.Context,
	oldListing *v1alpha1.PortalListing,
	newListing *v1alpha1.PortalListing,
	errs *errors.AdmissionErrors,
) {
	prtl, err := dynamic.ResolvePortal(ctx, newListing.GetPortalRef(), newListing.GetNamespace())
	if err != nil {
		errs.AddSeveref(
			"portal listing [%s] references portal [%v] that can't be resolved",
			newListing.GetName(), newListing.GetPortalRef(),
		)
		return
	}
	if !prtl.HasContext() {
		errs.AddSeveref(
			"referenced portal [%v] has no management context (spec.contextRef)",
			newListing.GetPortalRef(),
		)
		return
	}

	// Both versions map the APIs created before the Automation API to their ids, as the remote holds them
	apis := append(dynamic.ResolveListedAPIs(ctx, oldListing), dynamic.ResolveListedAPIs(ctx, newListing)...)
	errs.MergeWith(drift.ValidateDriftWithContext(ctx, oldListing, newListing,
		func(ctx context.Context) (*apim.APIM, error) {
			return apim.FromContextRef(ctx, prtl.ContextRef(), prtl.GetNamespace())
		},
		resolveRefs,
		getRemotePortalListing(prtl),
		drift.MapDTO(func(listing *v1alpha1.PortalListing) model.PortalListingDTO {
			return *service.ToPortalListingDTO(listing, apis...)
		}),
	))
}

func resolveRefs(context.Context, *v1alpha1.PortalListing) error {
	return nil
}

func getRemotePortalListing(prtl *v1alpha1.Portal) drift.RemoteObjectGetter[*v1alpha1.PortalListing] {
	return func(apimClient *apim.APIM, listing *v1alpha1.PortalListing) (any, error) {
		dto := service.ToPortalListingDTO(listing)
		portalHrid := refs.NewNamespacedNameFromObject(prtl).HRID()
		remote, err := apimClient.Listings.GetByHRID(portalHrid, dto.HRID)
		if err != nil {
			return nil, err
		}
		return model.PortalListingDTO{
			HRID: remote.HRID,
			APIs: remote.APIs,
		}, nil
	}
}
