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

package v1alpha1

import (
	"fmt"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/subscription"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/utils"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/hash"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

var _ core.SubscriptionObject = &Subscription{}
var _ core.ContextAwareObject = &Subscription{}
var _ core.Spec = &SubscriptionSpec{}
var _ core.Status = &SubscriptionStatus{}
var _ core.ConditionAware = &Subscription{}
var _ core.RemotePayloadAware = &Subscription{}

// +kubebuilder:object:generate=true
type SubscriptionSpec struct {
	subscription.Type `json:",inline"`
}

func (spec *SubscriptionSpec) Hash() string {
	return hash.Calculate(spec)
}

type SubscriptionStatus struct {
	// Subscription ID
	ID string `json:"id,omitempty"`
	// When the subscription was started and made available
	StartedAt string `json:"startedAt,omitempty"`
	// The expiry date for the subscription (no date means no expiry)
	EndingAt string `json:"endingAt,omitempty"`
	// The subscription APIM answered at the operator's last write, as its version, then gzip then base64 of its JSON.
	// Drift detection compares the resource only on the paths APIM changed since.
	// Left empty when the payload is too large.
	// +kubebuilder:validation:Optional
	LastRemotePayload string `json:"lastRemotePayload,omitempty"`
	// When the operator last applied the resource successfully.
	// +kubebuilder:validation:Optional
	LastAppliedAt *metav1.Time `json:"lastAppliedAt,omitempty"`
	// Conditions describe the current conditions of the Subscription.
	//
	// Known condition types are:
	// * "Accepted"
	// * "ResolvedRefs"
	//
	// +optional
	// +listType=map
	// +listMapKey=type
	// +kubebuilder:validation:MaxItems=8
	// +kubebuilder:default={}
	Conditions []metav1.Condition `json:"conditions,omitempty"`
	// This value is `Completed` if the sync with APIM succeeded, Failed otherwise. *** DEPRECATED ***
	ProcessingStatus core.ProcessingStatus `json:"processingStatus,omitempty"`
}

func (s *SubscriptionStatus) DeepCopyFrom(obj client.Object) error {
	switch t := obj.(type) {
	case *Subscription:
		t.Status.DeepCopyInto(s)
	default:
		return fmt.Errorf("unknown type %T", t)
	}

	return nil
}

func (s *SubscriptionStatus) DeepCopyTo(obj client.Object) error {
	switch t := obj.(type) {
	case *Subscription:
		s.DeepCopyInto(&t.Status)
	default:
		return fmt.Errorf("unknown type %T", t)
	}

	return nil
}

func (s *SubscriptionStatus) IsFailed() bool {
	return s.ProcessingStatus == core.ProcessingStatusFailed
}

func (s *SubscriptionStatus) SetProcessingStatus(status core.ProcessingStatus) {
	s.ProcessingStatus = status
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Started at",type=string,JSONPath=`.status.startedAt`,description="The date from when the subscription starts"
// +kubebuilder:printcolumn:name="Ending at",type=string,JSONPath=`.status.endingAt`,description="The date when the subscription expires"
// +kubebuilder:storageversion
type Subscription struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SubscriptionSpec   `json:"spec,omitempty"`
	Status SubscriptionStatus `json:"status,omitempty"`

	Resolved SubscriptionResolved `json:"-"`
}

// SubscriptionResolved holds how the APIM payload addresses the API, its plan and the application, read by the
// reference resolver: by hrid, or by UUID for one created before the Automation API. It is never serialized.
type SubscriptionResolved struct {
	ApiHrid             string
	PlanHrid            string
	ApplicationHrid     string
	ApiUsesUUID         bool
	ApplicationUsesUUID bool
	// LegacyPlanHrid is the hrid of a v4 plan that PlanHrid addresses by its UUID: the Automation API GET answers it.
	LegacyPlanHrid string
}

func (s *Subscription) GetApiRef() core.ObjectRef {
	return s.Spec.GetApiRef()
}

func (s *Subscription) GetAppRef() core.ObjectRef {
	return s.Spec.GetAppRef()
}

func (s *Subscription) GetPlan() string {
	return s.Spec.GetPlan()
}

func (s *Subscription) GetRef() core.ObjectRef {
	return &refs.NamespacedName{
		Name:      s.Name,
		Namespace: s.Namespace,
	}
}

// ContextRef is nil: the management context comes from the API.
func (s *Subscription) ContextRef() core.ObjectRef {
	return nil
}

func (s *Subscription) HasContext() bool {
	return false
}

func (s *Subscription) GetID() string {
	return s.Status.ID
}

func (s *Subscription) GetRemotePayload() string {
	return s.Status.LastRemotePayload
}

func (s *Subscription) SetRemotePayload(payload string) {
	s.Status.LastRemotePayload = payload
}

func (s *Subscription) GetLastAppliedAt() *metav1.Time {
	return s.Status.LastAppliedAt
}

func (s *Subscription) SetLastAppliedAt(at metav1.Time) {
	s.Status.LastAppliedAt = &at
}

// GetOrgID is empty: the status holds no organization.
func (s *Subscription) GetOrgID() string {
	return ""
}

// GetEnvID is empty: the status holds no environment.
func (s *Subscription) GetEnvID() string {
	return ""
}

// PopulateIDs does nothing: the subscription payload takes its identities from ToDTO.
func (s *Subscription) PopulateIDs(_ core.ContextModel, _ bool) {
}

func (s *Subscription) GetSpec() core.Spec {
	return &s.Spec
}

func (s *Subscription) GetStatus() core.Status {
	return &s.Status
}

func (s *Subscription) SetApiKind(kind string) {
	s.Spec.SetApiKind(kind)
}

func (s *Subscription) GetEndingAt() *string {
	return s.Spec.EndingAt
}

func (s *Subscription) GetMetadata() map[string]string {
	if s.Spec.Metadata == nil {
		return nil
	}
	clone := make(map[string]string, len(s.Spec.Metadata))
	for k, v := range s.Spec.Metadata {
		clone[k] = v
	}
	return clone
}

func (s *Subscription) GetApiKeys() []core.ApiKeyModel {
	return s.Spec.GetApiKeys()
}

// +kubebuilder:object:root=true
type SubscriptionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Subscription `json:"items"`
}

func (s *Subscription) IsBeingDeleted() bool {
	return !s.ObjectMeta.DeletionTimestamp.IsZero()
}

func (s *Subscription) GetConditions() map[string]metav1.Condition {
	return utils.MapConditions(s.Status.Conditions)
}

func (s *Subscription) SetConditions(conditions []metav1.Condition) {
	s.Status.Conditions = conditions
}

func (s *Subscription) StatusIsZero() bool {
	return s.Status.ID == "" &&
		s.Status.StartedAt == "" &&
		s.Status.EndingAt == "" &&
		len(s.Status.Conditions) == 0 &&
		s.Status.ProcessingStatus == ""
}
