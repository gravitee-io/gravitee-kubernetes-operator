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

package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	util "sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	gerrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/event"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/hash"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/log"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/template"
)

func (l ResourceLifecycle[T, D, C, R]) Reconcile(
	ctx context.Context,
	cli client.Client,
	recorder record.EventRecorder,
	req ctrl.Request,
	obj T,
) (ctrl.Result, error) {
	if err := cli.Get(ctx, req.NamespacedName, obj); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	obj.SetNamespace(req.Namespace)

	// The finalizer and the owner reference are saved before mutate: mutate writes template references to
	// Secrets and ConfigMaps, and only a deletion reconcile releases them. Without a saved finalizer, there is no
	// deletion reconcile; without a saved owner reference, a resource whose upsert fails outlives its parent.
	if err := l.saveMetadata(ctx, cli, obj); err != nil {
		// Retried: another webhook, a policy engine or RBAC may refuse it, and the refusal may not last.
		// Written so that the status does not keep the outcome of an older reconcile.
		if stErr := l.updateStatusFailure(ctx, cli, obj, err); stErr != nil {
			return ctrl.Result{}, stErr
		}
		return ctrl.Result{}, err
	}

	k8s.ResetConditionsExceptAutomationAPI(asConditionAware(obj))
	dc, ok := obj.DeepCopyObject().(T)
	if !ok {
		return ctrl.Result{}, fmt.Errorf("lifecycle: DeepCopyObject is not %T", obj)
	}

	// Not util.CreateOrUpdate: it reads obj again from the cache, which may not hold the finalizer saved above yet.
	// obj is saved only when mutate succeeds: on error, its metadata changes are dropped and only the status is written.
	before := obj.DeepCopyObject()
	err := l.mutate(ctx, cli, event.NewRecorder(recorder), obj, dc)
	if err == nil && !equality.Semantic.DeepEqual(before, obj) {
		err = cli.Update(ctx, obj)
	}

	if copyErr := dc.GetStatus().DeepCopyTo(obj); copyErr != nil {
		return ctrl.Result{}, copyErr
	}

	if err == nil {
		log.InfoEndReconcile(ctx, obj)
		return ctrl.Result{}, l.updateStatusSuccess(ctx, cli, obj)
	}

	if stErr := l.updateStatusFailure(ctx, cli, obj, err); stErr != nil {
		return ctrl.Result{}, stErr
	}

	if gerrors.ShouldRetry(err, obj.IsBeingDeleted()) {
		log.WarnRequeuingReconcile(ctx, err, obj)
		return ctrl.Result{}, err
	}

	log.ErrorAbortingReconcile(ctx, err, obj)
	return ctrl.Result{}, nil
}

func (l ResourceLifecycle[T, D, C, R]) mutate(
	ctx context.Context,
	cli client.Client,
	events *event.Recorder,
	obj, dc T,
) error {
	k8s.AddAnnotation(obj, core.LastSpecHashAnnotation, hash.Calculate(obj.GetSpec()))

	if obj.IsBeingDeleted() {
		// The only place template references are released: the finalizer keeps obj until this branch has run.
		if err := template.ReleaseReferences(ctx, obj); err != nil {
			return err
		}
		return events.Record(event.Delete, obj, func() error {
			return l.delete(ctx, obj, dc)
		})
	}
	ctx, resolvedSecrets := template.WithSecretRecorder(ctx)
	// Compile saves a reference to obj on each Secret and ConfigMap it reads, at once and whatever the upsert returns.
	if err := template.Compile(ctx, dc, true); err != nil {
		// not wrapped: a template source created later must be retried, as in the other controllers
		return err
	}
	return events.Record(event.Update, obj, func() error {
		return l.upsert(ctx, dc, resolvedSecrets)
	})
}

// saveMetadata saves the finalizer and the owner reference with their own Update, before the reconcile touches
// any other object. Set in mutate, both would be lost whenever the upsert fails: a resource the remote never
// accepted would be deleted at once, leaving its Secrets stuck on finalizers.gravitee.io/templating (GKO-3387),
// and it would outlive its parent, since the garbage collector only sees saved owner references.
func (l ResourceLifecycle[T, D, C, R]) saveMetadata(ctx context.Context, cli client.Client, obj T) error {
	if obj.IsBeingDeleted() {
		return nil
	}
	before := obj.DeepCopyObject()
	if l.Finalizer != "" {
		util.AddFinalizer(obj, l.Finalizer)
	}
	if err := l.setOwnerReference(ctx, cli, obj); err != nil {
		return err
	}
	if equality.Semantic.DeepEqual(before, obj) {
		return nil
	}
	gvk := obj.GetObjectKind().GroupVersionKind()
	if err := cli.Update(ctx, obj); err != nil {
		return err
	}
	// Update clears the kind, which keys the references template.Compile records on Secrets and ConfigMaps.
	obj.GetObjectKind().SetGroupVersionKind(gvk)
	return nil
}

// setOwnerReference sets the owner Owner resolves. An Owner error (parent missing or not ready) leaves the
// reference unset: ResolveRefs reports the cause in the status, and a later reconcile saves the reference.
func (l ResourceLifecycle[T, D, C, R]) setOwnerReference(ctx context.Context, cli client.Client, obj T) error {
	if l.Owner == nil {
		return nil
	}
	owner, block, err := l.Owner(ctx, obj)
	if err != nil || owner == nil {
		return nil
	}
	return util.SetOwnerReference(owner, obj, cli.Scheme(), util.WithBlockOwnerDeletion(block))
}

func (l ResourceLifecycle[T, D, C, R]) upsert(ctx context.Context, dc T, resolvedSecrets func() []string) error {
	if err := l.resolveRefs(ctx, dc); err != nil {
		return err
	}

	// ResolveRefs may report a reference it does not fail on (ResolvedRefs=False) and carry on: keep it.
	if l.ResolveRefs != nil && !k8s.HasUnresolvedRefs(asConditionAware(dc)) {
		k8s.SetCondition(asConditionAware(dc), k8s.NewResolvedRefsConditionBuilder(dc.GetGeneration()).
			ResolveRefs("All References successfully resolved").Build())
	}

	api, dto, err := l.clientAndDTO(ctx, dc)
	if err != nil {
		return err
	}
	if l.StoredAnswer != nil && secretWithDrift(dc, resolvedSecrets(), reachesRemote(api)) {
		return gerrors.NewIllegalStateError(gerrors.NewUnrecoverableError(secretWithDriftMessage))
	}
	resp, err := l.Upsert(ctx, api, dto)
	if err != nil {
		if l.OnUpsertError != nil {
			if classified := l.OnUpsertError(ctx, dc, err); classified != nil {
				return classified
			}
		}
		return wrapUnexpectedAsControlPlane(err)
	}
	if l.PostUpsert != nil {
		if err := l.PostUpsert(ctx, dc, resp); err != nil {
			return err
		}
	}
	return l.storeAnswer(ctx, dc, resp, len(resolvedSecrets()) > 0)
}

func (l ResourceLifecycle[T, D, C, R]) delete(ctx context.Context, obj, dc T) error {
	if l.Finalizer != "" && !util.ContainsFinalizer(obj, l.Finalizer) {
		return nil
	}
	if err := l.resolveRefs(ctx, dc); err != nil {
		if apierrors.IsNotFound(err) {
			// A reference deleted first (a Secret, a parent CR) leaves nothing to clean up here.
			return l.releaseWithoutDelete(ctx, obj, dc, err)
		}
		return err
	}
	api, dto, err := l.clientAndDTO(ctx, dc)
	if err != nil {
		if clientNotFound(err) {
			// The same holds for what the client factory reads: the Secret of a context, deleted first in
			// a namespace teardown, leaves no credentials to clean up with.
			return l.releaseWithoutDelete(ctx, obj, dc, err)
		}
		return err
	}
	if l.DeleteGuard != nil {
		if err := l.DeleteGuard(ctx, dc); err != nil {
			return err
		}
	}
	if err := wrapUnexpectedAsControlPlane(l.Delete(ctx, api, dto)); err != nil {
		return err
	}
	return l.releaseFinalizer(ctx, obj, dc)
}

func (l ResourceLifecycle[T, D, C, R]) releaseFinalizer(ctx context.Context, obj, dc T) error {
	if l.PostDelete != nil {
		if err := l.PostDelete(ctx, dc); err != nil {
			return err
		}
	}
	l.removeFinalizer(obj)
	return nil
}

// releaseWithoutDelete releases the finalizer of a delete that cannot reach the platform. The resource may stay
// there, so the release is logged as a warning naming what was missing.
func (l ResourceLifecycle[T, D, C, R]) releaseWithoutDelete(ctx context.Context, obj, dc T, err error) error {
	log.Info(ctx, "Releasing the finalizer without deleting the resource from the platform: a reference is gone",
		log.KeyValues(obj,
			"kind", obj.GetObjectKind().GroupVersionKind().GroupKind().String(),
			"severity", "warning",
			"error", err.Error(),
		)...,
	)
	return l.releaseFinalizer(ctx, obj, dc)
}

func (l ResourceLifecycle[T, D, C, R]) removeFinalizer(obj T) {
	if l.Finalizer != "" {
		util.RemoveFinalizer(obj, l.Finalizer)
	}
}

// clientNotFound tells whether clientAndDTO failed because the client factory read a reference that does not
// exist. A mapping error is an IllegalStateError, never this.
func clientNotFound(err error) bool {
	var re gerrors.ReconcileError
	return errors.As(err, &re) && re.Type == gerrors.ResolveRefError && apierrors.IsNotFound(err)
}

func (l ResourceLifecycle[T, D, C, R]) clientAndDTO(ctx context.Context, dc T) (C, D, error) {
	var zeroC C
	var zeroD D
	api, err := l.ClientFactory(ctx, dc)
	if err != nil {
		return zeroC, zeroD, gerrors.NewResolveRefError(err)
	}
	dto, err := l.ToDTO(dc)
	if err != nil {
		// retrying cannot fix a mapping error
		return zeroC, zeroD, gerrors.NewIllegalStateError(err)
	}
	return api, dto, nil
}

func (l ResourceLifecycle[T, D, C, R]) resolveRefs(ctx context.Context, obj T) error {
	ns := obj.GetNamespace()
	var err error
	if l.ResolveRefs != nil {
		err = l.ResolveRefs(ctx, obj, ns)
	}
	if err == nil {
		return nil
	}
	if gerrors.IsIllegalState(err) {
		return err
	}
	return gerrors.NewResolveRefError(err)
}

func (l ResourceLifecycle[T, D, C, R]) updateStatusSuccess(ctx context.Context, cli client.Client, obj T) error {
	if obj.IsBeingDeleted() {
		return nil
	}
	k8s.AddSuccessfulConditions(asConditionAware(obj))
	l.dropResolvedRefsWhenUnused(obj)
	if l.Status != nil {
		l.Status(obj, nil)
	}
	return cli.Status().Update(ctx, obj)
}

func (l ResourceLifecycle[T, D, C, R]) updateStatusFailure(ctx context.Context, cli client.Client, obj T, err error) error {
	k8s.ErrorToCondition(obj, err)
	if l.ResolveRefs == nil {
		// ErrorToCondition may leave the reason on ResolvedRefs only, which is dropped below.
		l.setAcceptedMessage(obj, err.Error())
	}
	l.dropResolvedRefsWhenUnused(obj)
	if l.Status != nil {
		l.Status(obj, err)
	}
	return cli.Status().Update(ctx, obj)
}

func (l ResourceLifecycle[T, D, C, R]) setAcceptedMessage(obj T, message string) {
	ca := asConditionAware(obj)
	if accepted := k8s.GetCondition(ca, k8s.ConditionAccepted); accepted != nil {
		accepted.Message = message
		k8s.SetCondition(ca, accepted)
	}
}

// dropResolvedRefsWhenUnused removes the ResolvedRefs condition the shared status helpers
// always add: a resource without ResolveRefs has no references to report on.
func (l ResourceLifecycle[T, D, C, R]) dropResolvedRefsWhenUnused(obj T) {
	if l.ResolveRefs != nil {
		return
	}
	ca := asConditionAware(obj)
	conditions := ca.GetConditions()
	delete(conditions, k8s.ConditionResolvedRefs)
	ca.SetConditions(slices.SortedFunc(maps.Values(conditions), func(a, b metav1.Condition) int {
		return strings.Compare(a.Type, b.Type)
	}))
}

func asConditionAware[T core.ContextAwareObject](obj T) core.ConditionAwareObject {
	ca, ok := any(obj).(core.ConditionAwareObject)
	if !ok {
		panic(fmt.Sprintf("lifecycle: %T must implement ConditionAwareObject", obj))
	}
	return ca
}

func wrapUnexpectedAsControlPlane(err error) error {
	if err == nil {
		return nil
	}
	var re gerrors.ReconcileError
	if errors.As(err, &re) {
		return err
	}
	return gerrors.NewControlPlaneError(err)
}
