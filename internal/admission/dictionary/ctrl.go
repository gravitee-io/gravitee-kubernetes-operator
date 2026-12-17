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

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/ctxref"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	apimdictionary "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/dictionary"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/lifecycle"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

var _ admission.Validator[*v1alpha1.Dictionary] = AdmissionCtrl{}
var _ admission.Defaulter[*v1alpha1.Dictionary] = AdmissionCtrl{}

type Lifecycle = lifecycle.AdmissionLifecycle[*v1alpha1.Dictionary, apimdictionary.DTO, *apim.SDKClient]

type AdmissionCtrl struct {
	Lifecycle Lifecycle
}

func NewAdmissionCtrl() AdmissionCtrl {
	return AdmissionCtrl{
		Lifecycle: lifecycle.NewAdmissionLifecycle(Lifecycle{
			ClientFactory: admissionClient,
			PreCheck:      checkTypeConsistency,
			ToDTO:         apimdictionary.ToDTO,
			DryRun:        apimdictionary.DryRun,
			// The webhook dry-ran every update before the lifecycle: an update APIM would refuse is refused,
			// whatever changed.
			PayloadChanged: everyUpdate,
			GetRemote:      apimdictionary.GetRemote,
			StoredRemote:   apimdictionary.StoredRemote,
			DriftSpecs: func(stored, newer, remote apimdictionary.DTO, _ string) (any, any, any) {
				return apimdictionary.DriftSpecs(stored, newer, remote)
			},
			DriftKeys: apimdictionary.DriftKeys,
			// The dictionary admission messages are the ones the webhook reported before the lifecycle.
			UnprefixedResolveErrors: true,
		}),
	}
}

// SetupWithManager keeps the no-op defaulter: Helm registers a mutating webhook for dictionaries.
func (a AdmissionCtrl) SetupWithManager(mgr ctrl.Manager) error {
	a = NewAdmissionCtrl()
	return ctrl.NewWebhookManagedBy(mgr, &v1alpha1.Dictionary{}).
		WithValidator(a).
		WithDefaulter(a).
		Complete()
}

func (a AdmissionCtrl) Default(_ context.Context, _ *v1alpha1.Dictionary) error {
	return nil
}

func (a AdmissionCtrl) ValidateCreate(
	ctx context.Context, obj *v1alpha1.Dictionary,
) (admission.Warnings, error) {
	return a.Lifecycle.ValidateCreate(ctx, obj).Map()
}

func (a AdmissionCtrl) ValidateUpdate(
	ctx context.Context, oldObj *v1alpha1.Dictionary, newObj *v1alpha1.Dictionary,
) (admission.Warnings, error) {
	if newObj.IsBeingDeleted() {
		return admission.Warnings{}, nil
	}
	return a.Lifecycle.ValidateUpdate(ctx, oldObj, newObj).Map()
}

func (a AdmissionCtrl) ValidateDelete(
	ctx context.Context, obj *v1alpha1.Dictionary,
) (admission.Warnings, error) {
	return a.Lifecycle.ValidateDelete(ctx, obj).Map()
}

// admissionClient refuses a context reference that does not exist with the message the webhook reported before
// the lifecycle, then builds the SDK client.
func admissionClient(ctx context.Context, obj *v1alpha1.Dictionary) (*apim.SDKClient, error) {
	if err := ctxref.Validate(ctx, obj); err != nil {
		return nil, err
	}
	return apimdictionary.CreateAPIMClient(ctx, obj)
}

// checkTypeConsistency runs after the context check and before the dry run, as before the lifecycle.
func checkTypeConsistency(_ context.Context, obj *v1alpha1.Dictionary) *errors.AdmissionErrors {
	return validateTypeConsistency(obj)
}

func everyUpdate(_, _ *v1alpha1.Dictionary) bool {
	return true
}
