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

package drift

import (
	"context"
	goerrors "errors"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s/dynamic"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/template"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// RefResolver is a function that resolves all references in the CRD and can add errors. Caller is due to check them.
type RefResolver[T client.Object] func(ctx context.Context, obj T) error

// RemoteObjectGetter fetches the remote object that will be compared with the local ones.
// It must use either the Automation API or the Management API. Fetch failures (including HTTP 404)
// are returned so the caller can apply drift policies.
type RemoteObjectGetter[T client.Object] func(*apim.APIM, T) (any, error)

// DTOMapper is a function that converts the CRD into a DTO that can be compared with the remote object.
type DTOMapper[T client.Object] func(T) any

// MapDTO wraps a typed mapper as a DTOMapper.
func MapDTO[T client.Object, D any](mapper func(T) D) DTOMapper[T] {
	return func(o T) any {
		return mapper(o)
	}
}

type ContextResolver func(ctx context.Context) (*apim.APIM, error)

func ValidateDrift[T core.ContextAwareObject](
	ctx context.Context,
	oldCRD T,
	newCRD T,
	resolveRefs RefResolver[T],
	getRemoteObject RemoteObjectGetter[T],
	dtoMapper DTOMapper[T]) *errors.AdmissionErrors {
	return ValidateDriftWithContext(ctx, oldCRD, newCRD, func(ctx context.Context) (*apim.APIM, error) {
		return apim.FromContextRef(ctx, newCRD.ContextRef(), newCRD.GetNamespace())
	}, resolveRefs, getRemoteObject, dtoMapper)
}

func ValidateDriftWithContext[T client.Object](
	ctx context.Context,
	oldCRD T,
	newCRD T,
	resolveContext ContextResolver,
	resolveRefs RefResolver[T],
	getRemoteObject RemoteObjectGetter[T],
	mapDTO DTOMapper[T]) *errors.AdmissionErrors {
	errs := errors.NewAdmissionErrors()

	if !drift.IsDriftEnabled(newCRD) {
		return errs
	}

	oldCopy := oldCRD.DeepCopyObject().(T)
	newCopy := newCRD.DeepCopyObject().(T)

	// We need to resolve all references to compare the content that sent to the remote API
	err := resolveRefs(ctx, oldCopy)
	if SkipUnresolvedOldVersion(err, errs) {
		return errs
	}
	if err != nil {
		errs.AddSeveref("could not resolve references for 'old' CRD: %s", err.Error())
		return errs
	}
	err = resolveRefs(ctx, newCopy)
	if err != nil {
		errs.AddSeveref("could not resolve references for 'new' CRD: %s", err.Error())
		return errs
	}

	apimClient, err := resolveContext(ctx)
	if err != nil {
		errs.AddSeveref("could not resolve context for CRD: %s", err.Error())
		return errs
	}

	remoteObject, err := getRemoteObject(apimClient, newCopy)
	if err != nil {
		ApplyRemoteFetchPolicy(newCopy, err, errs)
		// An error occurred: whether it is added to the admission errors or not,
		// we need to return so that "allow" policy is respected: we allow applying in spite of errors or not found
		return errs
	}

	CompareWithRemote(newCopy, mapDTO(oldCopy), mapDTO(newCopy), remoteObject, errs)
	return errs
}

// SkipUnresolvedOldVersion reports whether drift detection must be skipped because the old version holds
// what the operator accepted before and refuses now: a reference to another namespace denied by the
// settings since, or a template form it no longer supports. It adds a warning rather than refusing the
// very update that repairs it.
func SkipUnresolvedOldVersion(err error, errs *errors.AdmissionErrors) bool {
	if !goerrors.Is(err, dynamic.ErrRefInOtherNamespace) && !goerrors.Is(err, template.ErrUnsupportedForm) {
		return false
	}
	errs.AddWarningf("drift detection skipped, the previous version no longer resolves: %s", err.Error())
	return true
}
