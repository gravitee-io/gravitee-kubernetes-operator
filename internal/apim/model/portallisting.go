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

package model

import (
	nav "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/navigation"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/portallisting"
)

type PortalListingDTO struct {
	HRID string                     `json:"hrid,omitempty"`
	APIs []PortalListingApiEntryDTO `json:"apis,omitempty"`
}

type PortalListingApiEntryDTO struct {
	ApiHrid string `json:"apiHrid,omitempty"`
	// ApiHridContainsUUID marks an ApiHrid that holds the id of an API created before the Automation API
	ApiHridContainsUUID bool   `json:"apiHridContainsUUID,omitempty"`
	Location            string `json:"location,omitempty"`
	Order               *int32 `json:"order,omitempty"`
	// Unset is omitted so that APIM resolves the visibility from the parent folder,
	// which lives in the referenced Portal or API — out of reach of this mapper — so
	// every value APIM may resolve to is accepted while the CRD declares none.
	Visibility nav.Visibility `json:"visibility,omitempty" drift:"ignore-remote-default"`
}

type PortalListingState struct {
	PortalListingDTO     `json:",omitempty"`
	portallisting.Status `json:",omitempty"`
}
