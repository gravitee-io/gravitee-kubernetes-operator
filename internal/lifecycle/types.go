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

// Package lifecycle is the generic reconcile and admission skeleton for new Gravitee resources.
// The framework owns fetch, finalizer, spec hash, templates, conditions, and requeue.
// ResourceLifecycle and AdmissionLifecycle are the holes a resource fills.
package lifecycle

import (
	"context"

	"github.com/gravitee-io/gravitee-automation-sdk/common/pkg/store"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
	gerrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
)

// ClientFactoryFunc builds the API client from the CR (own contextRef or inherited parent).
// Error means the context cannot be used.
// If both API client and error are nil, dry run and admission check must warn the user those action cannot be performed.
type ClientFactoryFunc[T core.ContextAwareObject, C core.APIClient] func(ctx context.Context, obj T) (C, error)

// ToDTOFunc maps a CR to the wire payload. Do not fetch refs or call the API: what the payload needs from referenced
// objects is filled on the CR by ResolveRefs, which runs first on the same object (AMClientSecret.Resolved,
// Subscription.Resolved). Identity() must be set so Delete and GetRemote can address the remote object.
// An error means the CR cannot be mapped: nothing is sent, rather than a partial payload.
type ToDTOFunc[T core.ContextAwareObject, D store.Identifiable] func(obj T) (D, error)

// UpsertFunc PUT/creates the remote resource from dto. Never sees the CR.
type UpsertFunc[C any, D store.Identifiable, R any] func(ctx context.Context, client C, dto D) (R, error)

// DeleteFunc removes the remote resource. Use dto.Identity() as the key. Never sees the CR.
type DeleteFunc[C any, D store.Identifiable] func(ctx context.Context, client C, dto D) error

// DeleteGuardFunc returns an error when the CR must not be deleted (still referenced).
type DeleteGuardFunc[T core.ContextAwareObject] func(ctx context.Context, obj T) error

// PostUpsertFunc mutates the CR after a successful Upsert (status, annotations).
type PostUpsertFunc[T core.ContextAwareObject, R any] func(ctx context.Context, obj T, response R) error

// StoredAnswerFunc returns APIM's answer to an upsert as received, and the spec it holds. False when the upsert
// reached no remote.
type StoredAnswerFunc[R any] func(response R) (answer []byte, spec any, ok bool)

// PostDeleteFunc runs once the remote resource is gone, before the finalizer is released.
type PostDeleteFunc[T core.ContextAwareObject] func(ctx context.Context, obj T) error

// UpsertErrorFunc records a failed Upsert on the CR (for example the remote's refusal findings in its status).
// It mutates obj only. A non-nil error is returned by the reconcile as-is and decides the requeue, without
// the lifecycle's classification; nil keeps the lifecycle's.
// What it writes stays on the status until PostUpsert clears it.
type UpsertErrorFunc[T core.ContextAwareObject] func(ctx context.Context, obj T, err error) error

// StatusFunc sets the status fields the lifecycle does not manage, before it saves the status of a reconcile.
// err is nil when the reconcile succeeded. It mutates obj only.
type StatusFunc[T core.ContextAwareObject] func(obj T, err error)

// RefResolverFunc writes resolved in-cluster refs onto obj (secrets, parent CRs). Mutates obj.
type RefResolverFunc[T any] func(ctx context.Context, obj T, namespace string) error

// AdmissionCheckFunc is extra spec/cluster validation.
// Severe errors reject; warnings admit.
type AdmissionCheckFunc[T core.ContextAwareObject] func(ctx context.Context, obj T) *gerrors.AdmissionErrors

// PayloadChangedFunc reports whether an update changes the payload the controller sends.
type PayloadChangedFunc[T core.ContextAwareObject] func(oldValue, newValue T) bool

// ImmutableFieldsFunc returns severe errors when frozen spec fields changed between old and new.
type ImmutableFieldsFunc[T core.ContextAwareObject] func(oldValue, newValue T) *gerrors.AdmissionErrors

// DriftDTOFunc normalises a DTO for drift comparison only (never for the payload sent to the remote).
type DriftDTOFunc[D store.Identifiable] func(dto D) D

// DryRunFunc validates dto against the remote API without persisting. Never maps the CR.
// The findings are the remote's validation result (severe rejects, warnings admit); err is a call that
// failed (transport, HTTP 4xx/5xx, undecodable body), which the lifecycle reports as a severe error.
// Nil findings and nil error: nothing to report (for example no client yet).
type DryRunFunc[C any, D store.Identifiable] func(ctx context.Context, client C, dto D) (*gerrors.AdmissionErrors, error)

// DeferDryRunFunc returns why obj cannot be dry-run yet, reported as a warning, or "" to dry-run it.
type DeferDryRunFunc[T core.ContextAwareObject] func(ctx context.Context, obj T) string

// DeferDriftFunc returns why the remote cannot be compared with oldObj, reported as a warning, or "" to compare it.
// newObj has its templates compiled and its refs resolved; oldObj is as stored.
type DeferDriftFunc[T core.ContextAwareObject] func(ctx context.Context, oldObj, newObj T) string

// GetRemoteFunc returns the live remote object for dto.Identity().
// Return the client error as-is, including 404.
type GetRemoteFunc[C any, D store.Identifiable] func(ctx context.Context, client C, dto D) (D, error)

// StoredRemoteFunc returns the remote as of the operator's last write, from the answer the status of old keeps,
// mapped as GetRemote maps a fetched one for dto. False when the status keeps none to compare with.
type StoredRemoteFunc[T core.ContextAwareObject, D store.Identifiable] func(old T, dto D) (D, bool, error)

// OwnerFunc returns the object that owns obj (a parent CR), or nil when it has none.
// An error leaves the owner reference unset for this reconcile; it does not fail it.
type OwnerFunc[T core.ContextAwareObject] func(ctx context.Context, obj T) (client.Object, bool, error)

// ResourceLifecycle is the reconcile holes for one CR kind.
type ResourceLifecycle[T core.ContextAwareObject, D store.Identifiable, C core.APIClient, R core.OrgEnvIDGetter] struct {
	// Finalizer is added on every reconcile and removed only after a successful Delete.
	Finalizer string

	// ResolveRefs runs after template compile/release, before ClientFactory.
	// Nil skips resolution and the ResolvedRefs condition. Use the same func as AdmissionLifecycle.ResolveRefs,
	// or a stricter one that waits on refs the webhook defers with DeferDryRun.
	// An error is a ResolveRefError, requeued, unless it is an IllegalStateError: a ref that only a spec change
	// can fix is reported on Accepted and, outside a delete, not requeued. ResolvedRefs then keeps its default
	// status, True, as k8s.ErrorToCondition sets it for every class but ResolveRefError.
	// On delete, a NotFound reference means nothing is left to clean: the finalizer is released
	// without calling Delete.
	ResolveRefs RefResolverFunc[T]

	// ClientFactory runs after refs, before ToDTO. Required.
	// An error is a ResolveRefError. On delete, a NotFound, a context Secret deleted first for instance,
	// releases the finalizer without calling Delete, as from ResolveRefs.
	ClientFactory ClientFactoryFunc[T, C]

	// Owner runs on create/update before mutate, saved with the finalizer. Nil skips.
	// A nil owner or an error skips. Requires ResolveRefs.
	Owner OwnerFunc[T]

	// ToDTO runs after ClientFactory, before Upsert or Delete. Required.
	// Use the same func as AdmissionLifecycle.ToDTO.
	ToDTO ToDTOFunc[T, D]

	// DeleteGuard runs on delete, after ToDTO, before Delete. Nil skips.
	DeleteGuard DeleteGuardFunc[T]

	// Delete runs on delete, after DeleteGuard. Required.
	Delete DeleteFunc[C, D]

	// PostDelete runs on delete after a successful Delete, and when ResolveRefs or ClientFactory reported a missing
	// reference. Nil skips. An error keeps the finalizer: the delete is retried, so it must be idempotent.
	PostDelete PostDeleteFunc[T]

	// Upsert runs on create/update, after ToDTO. Required.
	Upsert UpsertFunc[C, D, R]

	// PostUpsert runs on create/update, after a successful Upsert. Nil skips.
	PostUpsert PostUpsertFunc[T, R]

	// StoredAnswer runs on create/update after PostUpsert, for a core.RemotePayloadAware resource: its status keeps
	// APIM's answer, which drift detection compares with APIM instead of the previous version of the resource.
	// Nil skips.
	StoredAnswer StoredAnswerFunc[R]

	// OnUpsertError runs on create/update after a failed Upsert, before the error is returned. Nil skips.
	OnUpsertError UpsertErrorFunc[T]

	// Status runs before the lifecycle saves the status, after the conditions are set: on success (not while
	// deleting) and on failure. Nil skips.
	Status StatusFunc[T]
}

// AdmissionLifecycle is the admission holes for one CR kind.
type AdmissionLifecycle[T core.ContextAwareObject, D store.Identifiable, C core.APIClient] struct {
	// ResolveRefs runs on create/update after template compile, before ClientFactory.
	// Nil skips resolution. Use the same func as ResourceLifecycle.ResolveRefs, or one that resolves less when
	// the webhook defers what the controller waits for (McpProxy, internal/apim/mcpproxy).
	ResolveRefs RefResolverFunc[T]

	// ClientFactory runs on create/update after refs, before PreCheck.
	// Builds C for DryRun and GetRemote. Required.
	ClientFactory ClientFactoryFunc[T, C]

	// PreCheck runs on create/update after ClientFactory, before DryRun. Nil skips.
	PreCheck AdmissionCheckFunc[T]

	// ImmutableFields runs on update after the templates are compiled, before ResolveRefs. Nil skips.
	ImmutableFields ImmutableFieldsFunc[T]

	// ToDTO runs on create/update after PreCheck, before DryRun.
	// Required. Use the same func as ResourceLifecycle.ToDTO.
	ToDTO ToDTOFunc[T, D]

	// DryRun runs on create, and on an update PayloadChanged reports, after ToDTO, before PostCheck. Required.
	DryRun DryRunFunc[C, D]

	// DeferDryRun skips the dry run while the remote cannot validate obj yet, so that an McpProxy applied
	// together with its CatalogMcpServers is not refused. Runs before DryRun. Nil always dry-runs.
	DeferDryRun DeferDryRunFunc[T]

	// PayloadChanged reports whether an update changes what the controller sends, so admission dry-runs it.
	// It sees the objects before template compile. Nil means a spec hash change; set it when the
	// reconcile predicate also reacts to something outside the spec, such as an annotation.
	PayloadChanged PayloadChangedFunc[T]

	// PostCheck runs on create/update after DryRun, before drift. Nil skips.
	PostCheck AdmissionCheckFunc[T]

	// GetRemote runs on update after PostCheck, for drift, once the resource has an ID. Required.
	GetRemote GetRemoteFunc[C, D]

	// StoredRemote is set for a resource whose status keeps APIM's answer (ResourceLifecycle.StoredAnswer). Drift
	// compares that answer with the remote instead of the previous version of the resource, so values APIM rewrote
	// at the last write are not taken for changes made in APIM. With no answer stored, drift is skipped with a
	// warning: the next write stores one. With drift detection on, a secret template is refused: that answer would
	// hold the secret's value. Nil skips both and compares with the previous version of the resource.
	StoredRemote StoredRemoteFunc[T, D]

	// RemoteUnchanged tells whether remote is what APIM answered at the operator's last write, from the hash the
	// status of old keeps. The update is then admitted without comparing fields. Nil always compares.
	RemoteUnchanged func(old T, remote D) bool

	// DriftSpecs runs in place of DriftDTO when drift compares a stored answer: it returns the values to compare
	// (the stored answer, the resource's, APIM's current one) once the rules saying what not to compare are applied.
	// Nil compares the DTOs as they are.
	DriftSpecs func(stored, newer, remote D, namespace string) (any, any, any)

	// DriftKeys names the lists of objects drift pairs by identity when it compares a stored answer (plain.ListKey).
	// The other lists pair by position.
	DriftKeys []plain.ListKey

	// DriftDTO normalises the old, new and remote DTOs before drift compares them with the previous version of the
	// resource (no StoredRemote), for rules that apply to the comparison only. Nil compares the DTOs as ToDTO and
	// GetRemote return them.
	DriftDTO DriftDTOFunc[D]

	// DeferDrift skips drift while the stored object is not what the remote holds (its last apply was refused) or
	// cannot be mapped (a reference gone since). Runs before GetRemote, after DryRun, which it never skips: the
	// dry run validates the edit that fixes the object. Not called for an object without an ID or with drift
	// detection disabled. Nil always compares.
	DeferDrift DeferDriftFunc[T]

	// DeleteGuard runs on delete review only. Nil skips.
	DeleteGuard DeleteGuardFunc[T]

	// DeleteCheck runs on delete review after DeleteGuard. Severe rejects, warnings admit. Nil skips.
	DeleteCheck AdmissionCheckFunc[T]

	// UnprefixedResolveErrors reports a ResolveRefs or ClientFactory error as it is, without the
	// "could not resolve references: " or "could not resolve context: " prefix, for a resource whose admission
	// messages predate the lifecycle and must not change.
	UnprefixedResolveErrors bool
}

// NewResourceLifecycle returns l, and panics on the first missing required hole.
func NewResourceLifecycle[T core.ContextAwareObject, D store.Identifiable, C core.APIClient, R core.OrgEnvIDGetter](
	l ResourceLifecycle[T, D, C, R],
) ResourceLifecycle[T, D, C, R] {
	switch {
	case l.ClientFactory == nil:
		panic("lifecycle: ResourceLifecycle.ClientFactory is required")
	case l.ToDTO == nil:
		panic("lifecycle: ResourceLifecycle.ToDTO is required")
	case l.Upsert == nil:
		panic("lifecycle: ResourceLifecycle.Upsert is required")
	case l.Delete == nil:
		panic("lifecycle: ResourceLifecycle.Delete is required")
	case l.Owner != nil && l.ResolveRefs == nil:
		panic("lifecycle: ResourceLifecycle.Owner requires ResolveRefs, which reports a missing owner")
	}
	return l
}

// NewAdmissionLifecycle returns a, and panics on the first missing required hole.
// Dry-run and drift are mandatory, so are the client and DTO they need.
func NewAdmissionLifecycle[T core.ContextAwareObject, D store.Identifiable, C core.APIClient](
	a AdmissionLifecycle[T, D, C],
) AdmissionLifecycle[T, D, C] {
	switch {
	case a.ClientFactory == nil:
		panic("lifecycle: AdmissionLifecycle.ClientFactory is required")
	case a.ToDTO == nil:
		panic("lifecycle: AdmissionLifecycle.ToDTO is required")
	case a.DryRun == nil:
		panic("lifecycle: AdmissionLifecycle.DryRun is required")
	case a.GetRemote == nil:
		panic("lifecycle: AdmissionLifecycle.GetRemote is required")
	}
	return a
}
