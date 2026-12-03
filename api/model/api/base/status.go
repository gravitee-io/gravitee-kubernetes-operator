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

package base

import (
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/status"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ApiStatus struct {
	// The organization ID, if a management context has been defined to sync with an APIM instance
	// +kubebuilder:validation:Optional
	OrgID string `json:"organizationId,omitempty"`
	// The environment ID, if a management context has been defined to sync with an APIM instance
	// +kubebuilder:validation:Optional
	EnvID string `json:"environmentId,omitempty"`
	// The ID of the API definition in the Gravitee API Management instance (if an API context has been configured).
	// +kubebuilder:validation:Optional
	ID string `json:"id,omitempty"`
	// The Cross ID is used to identify an API that has been promoted from one environment to another.
	CrossID string `json:"crossId,omitempty"`
	// The processing status of the API definition. *** DEPRECATED ***
	ProcessingStatus core.ProcessingStatus `json:"processingStatus,omitempty"`

	// Conditions describe the current conditions of the API.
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

	// The state of the API. Can be either STARTED or STOPPED.
	State ApiState `json:"state,omitempty"`

	// The number of subscriptions that reference the API
	SubscriptionCount uint `json:"subscriptions,omitempty"`
	// When API has been created regardless of errors, this field is
	// used to persist the error message encountered during admission
	Errors status.Errors `json:"errors,omitempty"`
}

type Status struct {
	ApiStatus `json:",inline"`
	// This field is used to store the list of plans that have been created
	// for the API definition if a management context has been defined
	// to sync the API with an APIM instance
	// +kubebuilder:validation:Optional
	Plans map[string]string `json:"plans,omitempty"`
}

// defaultID is the organization or environment APIM uses when none is given.
const defaultID = "DEFAULT"

// SyncedElsewhere is true when the status holds another organization or environment than orgID and envID: the API
// was last synced there, so its plan ids belong there. An empty orgID or envID reads as DEFAULT, as APIM reads it.
// A status without an environment was never synced: nothing says the API moved.
func (s ApiStatus) SyncedElsewhere(orgID, envID string) bool {
	if s.EnvID == "" {
		return false
	}
	return orDefault(s.OrgID) != orDefault(orgID) || s.EnvID != orDefault(envID)
}

func orDefault(id string) string {
	if id == "" {
		return defaultID
	}
	return id
}

func (s *Status) DeepCopyTo(out *Status) {
	conditions := out.Conditions
	s.DeepCopyInto(out)
	out.Conditions = conditions
}
