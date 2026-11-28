// Copyright (C) 2015 The Gravitee team (http://gravitee.io)
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
package catalogmcpserver

import (
	"context"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/drift"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	apimcatalog "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/catalogmcpserver"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
)

func validateUpdate(
	ctx context.Context,
	oldObj *v1alpha1.CatalogMcpServer,
	newObj *v1alpha1.CatalogMcpServer,
) *errors.AdmissionErrors {
	errs := validateContext(ctx, newObj)
	if errs.IsSevere() {
		return errs
	}
	// The dry run discovers the upstream: a metadata-only update, the controller's own finalizer
	// and annotation writes included, must not depend on the upstream being reachable.
	if oldObj.Spec.Hash() != newObj.Spec.Hash() {
		errs.MergeWith(validateDryRun(ctx, newObj))
		if errs.IsSevere() {
			return errs
		}
	}
	errs.MergeWith(validateDrift(ctx, oldObj, newObj))
	return errs
}

// validateDrift compares through the SDK client, not the APIM facade: the resolver builds that client,
// only once drift is known to be enabled, and hands no facade to the getter.
func validateDrift(
	ctx context.Context,
	oldObj *v1alpha1.CatalogMcpServer,
	newObj *v1alpha1.CatalogMcpServer,
) *errors.AdmissionErrors {
	var client *apim.SDKClient
	resolveContext := func(ctx context.Context) (*apim.APIM, error) {
		var err error
		client, err = apimcatalog.CreateAPIMClient(ctx, newObj)
		return nil, err
	}
	getRemote := func(_ *apim.APIM, srv *v1alpha1.CatalogMcpServer) (any, error) {
		dto, err := apimcatalog.ToDTO(srv)
		if err != nil {
			return nil, err
		}
		return apimcatalog.GetRemote(ctx, client, dto)
	}
	return drift.ValidateDriftWithContext(ctx, oldObj, newObj, resolveContext, resolveRefs, getRemote,
		drift.MapDTO(toDTO))
}

// resolveRefs has no reference to resolve: the shared drift path compiles templates on both sides.
// Credential values are ignored by the payload's drift tags, whatever form the spec supplied them in.
// It maps the server instead, on both copies before the comparison, so that a copy that does not map,
// such as a stored server whose auth type has no block, is refused with the mapping error and not
// reported as drift.
func resolveRefs(_ context.Context, srv *v1alpha1.CatalogMcpServer) error {
	_, err := apimcatalog.ToDTO(srv)
	return err
}

// toDTO maps the CRD to the payload compared with the remote. resolveRefs has already mapped both
// copies, so the error cannot occur here.
func toDTO(srv *v1alpha1.CatalogMcpServer) sdk.AimCatalogMcpServer {
	dto, _ := apimcatalog.ToDTO(srv)
	return dto
}
