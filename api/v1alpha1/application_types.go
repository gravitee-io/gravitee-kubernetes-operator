/*
Copyright 2022 DAVID BRASSELY.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	"fmt"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/application"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/utils"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/hash"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

var _ core.ApplicationObject = &Application{}
var _ core.Spec = &ApplicationSpec{}
var _ core.SubscribableStatus = &ApplicationStatus{}
var _ core.ConditionAware = &Application{}
var _ core.RemotePayloadAware = &Application{}

// Application is the main resource handled by the Kubernetes Operator
// +kubebuilder:object:generate=true
type ApplicationSpec struct {
	application.Application `json:",inline"`
	// +kubebuilder:validation:Required
	Context *refs.NamespacedName `json:"contextRef"`
}

// ApplicationStatus defines the observed state of Application.
type ApplicationStatus struct {
	application.Status `json:",inline"`
	// The application APIM answered at the operator's last write, as its version, then gzip then base64 of its JSON.
	// Drift detection compares the resource only on the paths APIM changed since.
	// Left empty when the payload is too large.
	// +kubebuilder:validation:Optional
	LastRemotePayload string `json:"lastRemotePayload,omitempty"`
	// When the operator last applied the resource successfully.
	// +kubebuilder:validation:Optional
	LastAppliedAt *metav1.Time `json:"lastAppliedAt,omitempty"`
}

// GetSubscriptionCount implements core.SubscribableStatus.
func (s *ApplicationStatus) GetSubscriptionCount() uint {
	return s.SubscriptionCount
}

// SetSubscriptionCount implements core.SubscribableStatus.
func (s *ApplicationStatus) SetSubscriptionCount(count uint) {
	s.SubscriptionCount = count
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Name",type=string,JSONPath=`.spec.name`
// +kubebuilder:printcolumn:name="Type",type=string,JSONPath=`.spec.applicationType`
// +kubebuilder:resource:shortName=graviteeapplications
type Application struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ApplicationSpec   `json:"spec,omitempty"`
	Status ApplicationStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type ApplicationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Application `json:"items"`
}

func (app *Application) IsBeingDeleted() bool {
	return !app.ObjectMeta.DeletionTimestamp.IsZero()
}

// GetSpec implements custom.Resource.
func (app *Application) GetSpec() core.Spec {
	return &app.Spec
}

// GetStatus implements custom.Resource.
func (app *Application) GetStatus() core.Status {
	return &app.Status
}

func (app *Application) ContextRef() core.ObjectRef {
	return app.Spec.Context
}

func (app *Application) HasContext() bool {
	return app.Spec.Context != nil
}

func (app *Application) PopulateIDs(_ core.ContextModel, automationAPIManaged bool) {
	if app.GetID() == "" || automationAPIManaged {
		app.Spec.HRID = refs.NewNamespacedNameFromObject(app).HRID()
		return
	}

	// Legacy mode => managed by UUIDs
	// Generated GKO side
	if app.Status.ID != "" {
		app.Spec.ID = app.Status.ID
	}

	if app.Spec.ID == "" {
		app.Spec.ID = string(app.UID)
	}
}

func (app *Application) GetID() string {
	return app.Status.ID
}

func (app *Application) GetOrgID() string {
	return app.Status.OrgID
}

func (app *Application) GetModel() core.ApplicationModel {
	return &app.Spec.Application
}

func (app *Application) GetEnvID() string {
	return app.Status.EnvID
}

func (app *Application) DeepCopyResource() core.Object {
	return app.DeepCopy()
}

func (app *Application) GetRemotePayload() string {
	return app.Status.LastRemotePayload
}

func (app *Application) SetRemotePayload(payload string) {
	app.Status.LastRemotePayload = payload
}

func (app *Application) GetLastAppliedAt() *metav1.Time {
	return app.Status.LastAppliedAt
}

func (app *Application) SetLastAppliedAt(at metav1.Time) {
	app.Status.LastAppliedAt = &at
}

func (app *Application) GetRef() core.ObjectRef {
	return &refs.NamespacedName{
		Name:      app.Name,
		Namespace: app.Namespace,
	}
}

func (app *Application) GetConditions() map[string]metav1.Condition {
	return utils.MapConditions(app.Status.Conditions)
}

func (app *Application) SetConditions(conditions []metav1.Condition) {
	app.Status.Conditions = conditions
}

func (spec *ApplicationSpec) Hash() string {
	return hash.Calculate(spec)
}

func (s *ApplicationStatus) DeepCopyFrom(obj client.Object) error {
	switch t := obj.(type) {
	case *Application:
		subscriptionCount := s.Status.SubscriptionCount
		t.Status.DeepCopyInto(s)
		s.Status.SubscriptionCount = subscriptionCount
	default:
		return fmt.Errorf("unknown type %T", t)
	}

	return nil
}

func (s *ApplicationStatus) DeepCopyTo(obj client.Object) error {
	switch t := obj.(type) {
	case *Application:
		subscriptionCount := t.Status.SubscriptionCount
		s.DeepCopyInto(&t.Status)
		t.Status.SubscriptionCount = subscriptionCount
	default:
		return fmt.Errorf("unknown type %T", t)
	}

	return nil
}

func (s *ApplicationStatus) SetProcessingStatus(status core.ProcessingStatus) {
	s.Status.ProcessingStatus = status
}

func (s *ApplicationStatus) IsFailed() bool {
	return s.ProcessingStatus == core.ProcessingStatusFailed
}
