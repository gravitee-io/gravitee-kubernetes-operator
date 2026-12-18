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

package k8s

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	gerrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

const (
	AutomationAPIManaged     = "AutomationAPIManaged"
	ConditionAccepted        = "Accepted"
	ConditionProgrammed      = "Programmed"
	ConditionConflicted      = "Conflicted"
	ConditionPending         = "Pending"
	ConditionResolvedRefs    = "ResolvedRefs"
	ConditionAutoscalingSync = "AutoscalingSync"
	ConditionPDBSync         = "PodDisruptionBudgetSync"
	// ConditionDriftDetection is False when drift detection cannot run for a resource that compares with APIM's
	// answer at the last write.
	ConditionDriftDetection = "DriftDetection"

	ListenerReasonTooManyCertRefs = "TooManyCertificateRefs"
	ListenerReasonKafkaConflict   = "TooManyKafkaListeners"

	ParamsReasonLicenseNotFound = "LicenseNotFound"
	ReasonNoConflict            = "NoConflicts"
	ReasonHPAConflict           = "HPAConflict"
	ReasonPDBConflict           = "PDBConflict"
	ReasonSynced                = "Synced"
	ReasonDisabled              = "Disabled"
	// ReasonAnswerTooLarge says APIM's answer at the last write was too large to keep in the status.
	ReasonAnswerTooLarge = "AnswerTooLarge"

	ReasonGroupNotFound = "GroupNotFound"

	ConditionStatusTrue  = "True"
	ConditionStatusFalse = "False"
)

type ConditionBuilder struct {
	condition *metav1.Condition
}

func SetConditions(obj client.Object, conditions []metav1.Condition) {
	ca, ok := obj.(core.ConditionAware)
	if ok {
		ca.SetConditions(conditions)
	}
}

func AddSuccessfulConditions(obj core.ConditionAwareObject) {
	SetCondition(
		obj,
		NewAcceptedConditionBuilder(obj.GetGeneration()).
			Accept("Successfully reconciled").Build(),
	)

	if !HasUnresolvedRefs(obj) {
		SetCondition(
			obj,
			NewResolvedRefsConditionBuilder(obj.GetGeneration()).
				ResolveRefs("All References successfully resolved").Build(),
		)
	}
}

// AddAutomationAPIManagedCondition adds a predefined "AutomationAPIManaged" condition to a ConditionAwareObject.
func AddAutomationAPIManagedCondition(obj core.ConditionAwareObject) {
	SetCondition(
		obj,
		NewAutomationAPIManagedBuilder(obj.GetGeneration()).Build(),
	)
}

// ResetConditionsExceptAutomationAPI resets all conditions except the "AutomationAPIManaged" condition.
func ResetConditionsExceptAutomationAPI(obj core.ConditionAwareObject) {
	empty := make([]metav1.Condition, 0)
	if toKeep := GetCondition(obj, AutomationAPIManaged); toKeep != nil {
		SetConditions(obj, empty)
		SetCondition(obj, toKeep)
		return
	}
	obj.SetConditions(empty)
}

func ErrorToCondition(obj client.Object, err error) {
	ac := NewAcceptedConditionBuilder(obj.GetGeneration()).Reason("ReconcileFailed").Message(err.Error()).Build()
	refs := NewResolvedRefsConditionBuilder(obj.GetGeneration()).
		ResolveRefs("All References successfully resolved").Build()

	e := new(gerrors.ReconcileError)
	if errors.As(err, e) {
		switch e.Type {
		case gerrors.CompileTemplateError:
			ac = NewAcceptedConditionBuilder(obj.GetGeneration()).
				Reason(string(gerrors.CompileTemplateError)).Message(e.Error()).Build()
		case gerrors.ControlPlaneError:
			ac = NewAcceptedConditionBuilder(obj.GetGeneration()).
				Reason(string(gerrors.ControlPlaneError)).Message(e.Error()).Build()
		case gerrors.ResolveRefError:
			ac.Message = "ReconcileFailed"
			refs = NewResolvedRefsConditionBuilder(obj.GetGeneration()).
				Message(e.Error()).Status(ConditionStatusFalse).Build()
		case gerrors.IllegalStateError:
			ac = NewAcceptedConditionBuilder(obj.GetGeneration()).
				Reason(string(gerrors.IllegalStateError)).Message(e.Error()).Build()
		}
	}
	conditions := []metav1.Condition{*ac, *refs}
	if ca, ok := obj.(core.ConditionAware); ok {
		if toKeep := GetCondition(ca, AutomationAPIManaged); toKeep != nil {
			conditions = append(conditions, *toKeep)
		}
	}
	SetConditions(obj, conditions)
}

func NewResolvedRefsConditionBuilder(generation int64) *ConditionBuilder {
	return NewConditionBuilder(ConditionResolvedRefs).
		ObservedGeneration(generation).
		Status(ConditionStatusTrue).
		Reason(ConditionResolvedRefs)
}

func NewAcceptedConditionBuilder(generation int64) *ConditionBuilder {
	return NewConditionBuilder(ConditionAccepted).
		ObservedGeneration(generation).
		Status(ConditionStatusFalse)
}

func NewGatewayProgrammedConditionBuilder(generation int64) *ConditionBuilder {
	return NewConditionBuilder(ConditionProgrammed).
		ObservedGeneration(generation).
		Status(ConditionStatusFalse).
		Reason(string(gwAPIv1.GatewayReasonPending))
}

func NewListenerProgrammedConditionBuilder(generation int64) *ConditionBuilder {
	return NewConditionBuilder(ConditionProgrammed).
		ObservedGeneration(generation).
		Status(ConditionStatusFalse).
		Reason(string(gwAPIv1.ListenerReasonPending))
}

func NewListenerConflictedConditionBuilder(generation int64) *ConditionBuilder {
	return NewConditionBuilder(ConditionConflicted).
		ObservedGeneration(generation).
		Status(ConditionStatusFalse).
		Reason(ReasonNoConflict)
}

func NewHTTPRoutePathConflictedConditionBuilder(generation int64) *ConditionBuilder {
	return NewConditionBuilder(ConditionConflicted).
		ObservedGeneration(generation).
		Status(ConditionStatusFalse).
		Reason(ReasonNoConflict)
}

func NewAutoscalingSyncConditionBuilder(generation int64) *ConditionBuilder {
	return NewConditionBuilder(ConditionAutoscalingSync).
		ObservedGeneration(generation).
		Status(ConditionStatusTrue).
		Reason(ReasonSynced)
}

func NewPDBSyncConditionBuilder(generation int64) *ConditionBuilder {
	return NewConditionBuilder(ConditionPDBSync).
		ObservedGeneration(generation).
		Status(ConditionStatusTrue).
		Reason(ReasonSynced)
}

func NewAutomationAPIManagedBuilder(generation int64) *ConditionBuilder {
	return NewConditionBuilder(AutomationAPIManaged).
		ObservedGeneration(generation).
		Status(ConditionStatusTrue).
		Reason(AutomationAPIManaged)
}

func NewConditionBuilder(cType string) *ConditionBuilder {
	return &ConditionBuilder{
		condition: &metav1.Condition{
			Type: cType,
		},
	}
}

func (b *ConditionBuilder) Accept(msg string) *ConditionBuilder {
	return b.
		Reason(ConditionAccepted).
		Status(metav1.ConditionTrue).
		Message(msg)
}

func (b *ConditionBuilder) Program(msg string) *ConditionBuilder {
	return b.
		Reason(ConditionProgrammed).
		Status(metav1.ConditionTrue).
		Message(msg)
}

func (b *ConditionBuilder) Pending(msg string) *ConditionBuilder {
	return b.
		Reason(string(gwAPIv1.GatewayReasonPending)).
		Status(metav1.ConditionFalse).
		Message(msg)
}

func (b *ConditionBuilder) ResolveRefs(msg string) *ConditionBuilder {
	return b.
		Reason(ConditionResolvedRefs).
		Status(metav1.ConditionTrue).
		Message(msg)
}

func (b *ConditionBuilder) RejectInvalidRouteKinds(msg string) *ConditionBuilder {
	return b.
		Reason(string(gwAPIv1.ListenerReasonInvalidRouteKinds)).
		Status(metav1.ConditionFalse).
		Message(msg)
}

func (b *ConditionBuilder) RejectInvalidGatewayKind(msg string) *ConditionBuilder {
	return b.
		Reason(string(gwAPIv1.RouteReasonInvalidKind)).
		Status(metav1.ConditionFalse).
		Message(msg)
}

func (b *ConditionBuilder) RejectNoMatchingParent(msg string) *ConditionBuilder {
	return b.
		Reason(string(gwAPIv1.RouteReasonNoMatchingParent)).
		Status(metav1.ConditionFalse).
		Message(msg)
}

func (b *ConditionBuilder) RejectNotAllowedByListener(msg string) *ConditionBuilder {
	return b.
		Reason(string(gwAPIv1.RouteReasonNotAllowedByListeners)).
		Status(metav1.ConditionFalse).
		Message(msg)
}

func (b *ConditionBuilder) RejectNoMatchingListenerHostname(msg string) *ConditionBuilder {
	return b.
		Reason(string(gwAPIv1.RouteReasonNoMatchingListenerHostname)).
		Status(metav1.ConditionFalse).
		Message(msg)
}

func (b *ConditionBuilder) RejectInvalidBackendKind(msg string) *ConditionBuilder {
	return b.
		Reason(string(gwAPIv1.RouteReasonInvalidKind)).
		Status(metav1.ConditionFalse).
		Message(msg)
}

func (b *ConditionBuilder) RejectGroupNotFound(msg string) *ConditionBuilder {
	return b.
		Reason(ReasonGroupNotFound).
		Status(metav1.ConditionFalse).
		Message(msg)
}

func (b *ConditionBuilder) RejectBackendNotFound(msg string) *ConditionBuilder {
	return b.
		Reason(string(gwAPIv1.RouteReasonBackendNotFound)).
		Status(metav1.ConditionFalse).
		Message(msg)
}

func (b *ConditionBuilder) RejectLicenseNotFound(msg string) *ConditionBuilder {
	return b.
		Reason(ParamsReasonLicenseNotFound).
		Status(metav1.ConditionFalse).
		Message(msg)
}

func (b *ConditionBuilder) RejectConflictingPath(routeID string) *ConditionBuilder {
	return b.
		Reason(ConditionConflicted).
		Status(metav1.ConditionTrue).
		Message(
			fmt.Sprintf("Route cannot be programmed because path conflicts with route [%s]",
				routeID,
			),
		)
}

func (b *ConditionBuilder) RejectTooManyCertificateRefs(msg string) *ConditionBuilder {
	return b.
		Reason(ListenerReasonTooManyCertRefs).
		Status(metav1.ConditionFalse).
		Message(msg)
}

func (b *ConditionBuilder) RejectInvalidCertificateRef(msg string) *ConditionBuilder {
	return b.
		Reason(string(gwAPIv1.ListenerReasonInvalidCertificateRef)).
		Status(metav1.ConditionFalse).
		Message(msg)
}

func (b *ConditionBuilder) RejectBackendRefNotPermitted(msg string) *ConditionBuilder {
	return b.
		Reason(string(gwAPIv1.RouteReasonRefNotPermitted)).
		Status(metav1.ConditionFalse).
		Message(msg)
}

func (b *ConditionBuilder) RejectListenerRefNotPermitted(msg string) *ConditionBuilder {
	return b.
		Reason(string(gwAPIv1.ListenerReasonRefNotPermitted)).
		Status(metav1.ConditionFalse).
		Message(msg)
}

func (b *ConditionBuilder) RejectInvalidParameters(msg string) *ConditionBuilder {
	return b.
		Reason(string(gwAPIv1.GatewayClassReasonInvalidParameters)).
		Status(metav1.ConditionFalse).
		Message(msg)
}

func (b *ConditionBuilder) RejectUnsupportedProtocol(msg string) *ConditionBuilder {
	return b.
		Reason(string(gwAPIv1.ListenerReasonUnsupportedProtocol)).
		Status(metav1.ConditionFalse).
		Message(msg)
}

func (b *ConditionBuilder) RejectListenersNotValid(msg string) *ConditionBuilder {
	return b.
		Reason(string(gwAPIv1.GatewayReasonListenersNotValid)).
		Status(metav1.ConditionFalse).
		Message(msg)
}

func (b *ConditionBuilder) AcceptListenersNotValid(msg string) *ConditionBuilder {
	return b.
		Reason(string(gwAPIv1.GatewayReasonListenersNotValid)).
		Status(metav1.ConditionTrue).
		Message(msg)
}

func (b *ConditionBuilder) Reason(reason string) *ConditionBuilder {
	b.condition.Reason = reason
	return b
}

func (b *ConditionBuilder) Status(status metav1.ConditionStatus) *ConditionBuilder {
	b.condition.Status = status
	return b
}

func (b *ConditionBuilder) Message(msg string) *ConditionBuilder {
	b.condition.Message = msg
	return b
}

func (b *ConditionBuilder) ObservedGeneration(gen int64) *ConditionBuilder {
	b.condition.ObservedGeneration = gen
	return b
}

func (b *ConditionBuilder) Build() *metav1.Condition {
	b.condition.LastTransitionTime = metav1.Now()
	return b.condition
}

func SetCondition(obj core.ConditionAware, condition *metav1.Condition) {
	if condition != nil {
		conditions := obj.GetConditions()
		conditions[condition.Type] = *condition
		obj.SetConditions(slices.Collect(maps.Values(conditions)))
	}
}

func GetCondition(obj core.ConditionAware, conditionType string) *metav1.Condition {
	conditions := obj.GetConditions()
	condition, ok := conditions[conditionType]
	if !ok {
		return nil
	}
	return &condition
}

// CarryForwardConditionGenerations re-stamps ObservedGeneration on existing
// conditions so they stay current when the object's generation advances.
func CarryForwardConditionGenerations(obj core.ConditionAware, generation int64, types ...string) {
	for _, condType := range types {
		existing := GetCondition(obj, condType)
		if existing != nil {
			existing.ObservedGeneration = generation
			SetCondition(obj, existing)
		}
	}
}

func IsConflicted(obj core.ConditionAware) bool {
	conflicted := GetCondition(obj, ConditionConflicted)
	return conflicted != nil && conflicted.Status == ConditionStatusTrue
}

func IsResolved(obj core.ConditionAware) bool {
	resolved := GetCondition(obj, ConditionResolvedRefs)
	return resolved != nil && resolved.Status == ConditionStatusTrue
}

func IsAccepted(obj core.ConditionAware) bool {
	accepted := GetCondition(obj, ConditionAccepted)
	return accepted != nil && accepted.Status == ConditionStatusTrue
}

func IsProgrammed(obj core.ConditionAware) bool {
	programmed := GetCondition(obj, ConditionProgrammed)
	return programmed != nil && programmed.Status == ConditionStatusTrue
}

func IsAutomationAPIManaged(obj core.ConditionAware) bool {
	automationAPIManaged := GetCondition(obj, AutomationAPIManaged)
	return automationAPIManaged != nil && automationAPIManaged.Status == ConditionStatusTrue
}

func HasUnresolvedRefs(obj core.ConditionAware) bool {
	resolvedRefs := GetCondition(obj, ConditionResolvedRefs)
	return resolvedRefs != nil && resolvedRefs.Status == ConditionStatusFalse
}

func MapConditions(conditionsSlice []metav1.Condition) map[string]metav1.Condition {
	conditions := make(map[string]metav1.Condition)
	for _, condition := range conditionsSlice {
		conditions[condition.Type] = condition
	}
	return conditions
}
