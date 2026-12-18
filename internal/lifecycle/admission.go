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

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission"
	admissiondrift "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/drift"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/template"
)

func (a AdmissionLifecycle[T, D, C]) ValidateCreate(ctx context.Context, obj T) *errors.AdmissionErrors {
	errs := errors.NewAdmissionErrors()
	warnIgnoredAnnotation(obj, errs)

	ctx, resolvedSecrets := template.WithSecretRecorder(ctx)
	a.templateAndRefs(ctx, obj, errs)
	if errs.IsSevere() {
		return errs
	}

	api, ok := a.resolveContext(ctx, obj, errs)
	if !ok {
		return errs
	}
	if a.refuseSecretWithDrift(obj, resolvedSecrets(), api, errs) {
		return errs
	}

	a.preCheck(ctx, obj, errs)
	if errs.IsSevere() {
		return errs
	}

	a.dryRun(ctx, api, obj, errs)
	if errs.IsSevere() {
		return errs
	}

	a.postCheck(ctx, obj, errs)
	return errs
}

func (a AdmissionLifecycle[T, D, C]) ValidateUpdate(
	ctx context.Context, oldObj, newObj T,
) *errors.AdmissionErrors {
	errs := errors.NewAdmissionErrors()
	if newObj.IsBeingDeleted() {
		return errs
	}
	// The controller's own writes around a sync send nothing to the remote. They are admitted even when a check added
	// in a newer GKO refuses the spec, so that the resource keeps its finalizer and its sync status.
	if k8s.MetadataOnlyUpdate(oldObj, newObj, oldObj.GetSpec(), newObj.GetSpec()) {
		return errs
	}
	warnIgnoredAnnotation(newObj, errs)
	// Decided before the templates are compiled into newObj.
	payloadChanged := a.payloadChanged(oldObj, newObj)

	ctx, resolvedSecrets := template.WithSecretRecorder(ctx)
	errs.Add(admission.CompileAndValidateTemplate(ctx, newObj))
	if errs.IsSevere() {
		return errs
	}

	// Before the references are resolved: a change to a frozen reference reads as such, even when the new
	// target does not exist.
	if a.ImmutableFields != nil {
		errs.MergeWith(a.ImmutableFields(oldObj, newObj))
		if errs.IsSevere() {
			return errs
		}
	}

	a.checkRefs(ctx, newObj, errs)
	if errs.IsSevere() {
		return errs
	}

	apiClient, ok := a.resolveContext(ctx, newObj, errs)
	if !ok {
		return errs
	}
	if a.refuseSecretWithDrift(newObj, resolvedSecrets(), apiClient, errs) {
		return errs
	}

	a.preCheck(ctx, newObj, errs)
	if errs.IsSevere() {
		return errs
	}

	// An update that leaves the payload as it is, the lifecycle's own finalizer and annotation writes
	// included, sends nothing to the remote: only a payload change is dry-run.
	if payloadChanged {
		a.dryRun(ctx, apiClient, newObj, errs)
		if errs.IsSevere() {
			return errs
		}
	}

	a.postCheck(ctx, newObj, errs)
	if errs.IsSevere() {
		return errs
	}

	// A resource the remote never accepted has nothing to drift from: comparing would apply the
	// remote-missing policy (deny by default) and refuse the finalizer save before the first upsert,
	// or the edit that fixes a refused spec.
	if oldObj.GetID() == "" {
		return errs
	}

	a.detectDrift(ctx, apiClient, oldObj, newObj, errs)
	return errs
}

func (a AdmissionLifecycle[T, D, C]) ValidateDelete(ctx context.Context, obj T) *errors.AdmissionErrors {
	errs := errors.NewAdmissionErrors()
	if a.DeleteGuard != nil {
		if err := a.DeleteGuard(ctx, obj); err != nil {
			errs.AddSevere(err.Error())
		}
	}
	if !errs.IsSevere() && a.DeleteCheck != nil {
		errs.MergeWith(a.DeleteCheck(ctx, obj))
	}
	return errs
}

func (a AdmissionLifecycle[T, D, C]) templateAndRefs(
	ctx context.Context, obj T, errs *errors.AdmissionErrors,
) {
	errs.Add(admission.CompileAndValidateTemplate(ctx, obj))
	if errs.IsSevere() {
		return
	}
	a.checkRefs(ctx, obj, errs)
}

func (a AdmissionLifecycle[T, D, C]) refuseSecretWithDrift(
	obj T, resolvedSecrets []string, client C, errs *errors.AdmissionErrors,
) bool {
	if a.StoredRemote != nil && secretWithDrift(obj, resolvedSecrets, reachesRemote(client)) {
		errs.AddSevere(secretWithDriftMessage)
		return true
	}
	return false
}

func (a AdmissionLifecycle[T, D, C]) checkRefs(ctx context.Context, obj T, errs *errors.AdmissionErrors) {
	if err := a.resolveRefs(ctx, obj); err != nil {
		errs.AddSevere(a.resolveErrorMessage("could not resolve references: ", err))
	}
}

// resolveContext validates the context ref by building the API client.
// Returns the client and true on success. On failure adds a severe error and returns zero C, false.
// When ClientFactory is nil (no context-dependent operations), returns zero C, true.
func (a AdmissionLifecycle[T, D, C]) resolveContext(
	ctx context.Context, obj T, errs *errors.AdmissionErrors,
) (C, bool) {
	var zero C
	if a.ClientFactory == nil {
		return zero, true
	}
	api, err := a.ClientFactory(ctx, obj)
	if err != nil {
		errs.AddSevere(a.resolveErrorMessage("could not resolve context: ", err))
		return zero, false
	}
	return api, true
}

func (a AdmissionLifecycle[T, D, C]) resolveErrorMessage(prefix string, err error) string {
	if a.UnprefixedResolveErrors {
		return err.Error()
	}
	return prefix + err.Error()
}

func (a AdmissionLifecycle[T, D, C]) payloadChanged(oldObj, newObj T) bool {
	if a.PayloadChanged != nil {
		return a.PayloadChanged(oldObj, newObj)
	}
	return oldObj.GetSpec().Hash() != newObj.GetSpec().Hash()
}

func (a AdmissionLifecycle[T, D, C]) preCheck(
	ctx context.Context, obj T, errs *errors.AdmissionErrors,
) {
	if a.PreCheck == nil {
		return
	}
	errs.MergeWith(a.PreCheck(ctx, obj))
}

func (a AdmissionLifecycle[T, D, C]) postCheck(
	ctx context.Context, obj T, errs *errors.AdmissionErrors,
) {
	if a.PostCheck == nil {
		return
	}
	errs.MergeWith(a.PostCheck(ctx, obj))
}

func (a AdmissionLifecycle[T, D, C]) dryRun(
	ctx context.Context, apiClient C, obj T, errs *errors.AdmissionErrors,
) {
	if a.DryRun == nil {
		return
	}
	if a.DeferDryRun != nil {
		if reason := a.DeferDryRun(ctx, obj); reason != "" {
			errs.AddWarning(reason)
			return
		}
	}
	dto, err := a.ToDTO(obj)
	if err != nil {
		errs.AddSeveref("could not map the resource: %s", err.Error())
		return
	}
	findings, err := a.DryRun(ctx, apiClient, dto)
	if err != nil {
		errs.AddSeveref("dry run failed: %s", err.Error())
		return
	}
	errs.MergeWith(findings)
}

func (a AdmissionLifecycle[T, D, C]) detectDrift(
	ctx context.Context, apiClient C, oldObj, newObj T, errs *errors.AdmissionErrors,
) {
	if a.GetRemote == nil {
		return
	}
	if !drift.IsDriftEnabled(newObj) {
		return
	}
	if warning, bypassed := drift.Bypass(newObj, lastAppliedAt(oldObj)); bypassed {
		errs.AddWarning(warning)
		return
	}
	if a.DeferDrift != nil {
		if reason := a.DeferDrift(ctx, oldObj, newObj); reason != "" {
			errs.AddWarning(reason)
			return
		}
	}

	newCopy, ok := newObj.DeepCopyObject().(T)
	if !ok {
		errs.AddSeveref("lifecycle: DeepCopyObject is not %T", newObj)
		return
	}

	ctx, secrets := template.WithSecretRecorder(ctx)
	if err := a.resolveRefs(ctx, newCopy); err != nil {
		errs.AddSeveref("could not resolve references for new CRD: %s", err.Error())
		return
	}
	newDTO, err := a.ToDTO(newCopy)
	if err != nil {
		errs.AddSeveref("could not map the resource: %s", err.Error())
		return
	}
	remote, err := a.GetRemote(ctx, apiClient, newDTO)
	if err != nil {
		admissiondrift.ApplyRemoteFetchPolicy(newCopy, err, errs)
		return
	}

	if a.StoredRemote != nil {
		a.compareSinceLastWrite(oldObj, newCopy, newDTO, remote, secrets(), errs)
		return
	}

	oldCopy, ok := oldObj.DeepCopyObject().(T)
	if !ok {
		errs.AddSeveref("lifecycle: DeepCopyObject is not %T", oldObj)
		return
	}
	if !admissiondrift.CompileTemplates(ctx, oldCopy, errs) {
		return
	}
	if err := a.resolveRefs(ctx, oldCopy); err != nil {
		admissiondrift.ReportUnresolvedOldVersion(err, errs)
		return
	}
	oldDTO, err := a.ToDTO(oldCopy)
	if err != nil {
		errs.AddSeveref("could not map the previous resource: %s", err.Error())
		return
	}
	if a.DriftDTO != nil {
		oldDTO, newDTO, remote = a.DriftDTO(oldDTO), a.DriftDTO(newDTO), a.DriftDTO(remote)
	}
	admissiondrift.CompareWithRemote(newCopy, oldDTO, newDTO, remote, secrets(), errs)
}

// warnIgnoredAnnotation warns about a gravitee.io/drift-detection value that has no effect, even when drift detection
// is globally off: someone relying on "true" to turn it on would not know otherwise.
func warnIgnoredAnnotation[T core.ContextAwareObject](obj T, errs *errors.AdmissionErrors) {
	if err := drift.CheckAnnotation(obj); err != nil {
		errs.AddWarning(err.Error())
	}
}

// lastAppliedAt returns when the operator last wrote obj to its remote, nil when its status does not say.
func lastAppliedAt[T core.ContextAwareObject](obj T) *metav1.Time {
	if aware, ok := any(obj).(core.RemotePayloadAware); ok {
		return aware.GetLastAppliedAt()
	}
	return nil
}

// syncPending tells whether the last reconcile outcome is older than obj's spec: a reconcile of that version may have
// written to APIM without storing the answer yet, and a comparison would refuse what the operator itself wrote.
func syncPending[T core.ContextAwareObject](obj T) bool {
	accepted := k8s.GetCondition(asConditionAware(obj), k8s.ConditionAccepted)
	return accepted != nil && accepted.ObservedGeneration < obj.GetGeneration()
}

// compareSinceLastWrite compares the remote with APIM's answer at the operator's last write, which the status of
// oldObj keeps, and newDTO with the remote on the paths that changed since. Without such an answer it warns and
// admits: the next write stores one, unless the last answer was too large to store.
func (a AdmissionLifecycle[T, D, C]) compareSinceLastWrite(
	oldObj, newCopy T, newDTO, remote D, secrets []string, errs *errors.AdmissionErrors,
) {
	if syncPending(oldObj) {
		errs.AddWarning("drift detection skipped: the previous version of this resource is not synced yet")
		return
	}
	stored, ok, err := a.StoredRemote(oldObj, newDTO)
	if err != nil {
		errs.AddWarningf("drift detection skipped: the answer APIM gave at the last write cannot be read: %s", err)
		return
	}
	if !ok && answerTooLarge(oldObj) {
		errs.AddWarning(answerTooLargeMessage)
		return
	}
	if !ok {
		errs.AddWarning("drift detection skipped: no answer from APIM is stored for this resource yet, the next sync " +
			"stores it")
		return
	}
	s, n, r := any(stored), any(newDTO), any(remote)
	if a.DriftSpecs != nil {
		s, n, r = a.DriftSpecs(stored, newDTO, remote, newCopy.GetNamespace())
	}
	admissiondrift.CompareSinceLastWrite(newCopy, s, n, r, a.DriftKeys, secrets, errs)
}

func (a AdmissionLifecycle[T, D, C]) resolveRefs(ctx context.Context, obj T) error {
	ns := obj.GetNamespace()
	if a.ResolveRefs == nil {
		return nil
	}
	return a.ResolveRefs(ctx, obj, ns)
}
