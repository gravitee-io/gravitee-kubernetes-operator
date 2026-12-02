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

package apim

import (
	"context"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	apimdictionary "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/dictionary"
)

// Dictionaries reads and writes dictionaries in APIM outside the operator.
type Dictionaries struct {
	sdk *apim.SDKClient
}

// DictionaryState is what the specs check of the state APIM answers, its id as the CR status holds it.
type DictionaryState struct {
	ID     string
	Name   string
	Manual *sdk.ManualDictionary
}

// GetByHRID gets a dictionary state by HRID.
func (d *Dictionaries) GetByHRID(hrid string) (*DictionaryState, error) {
	state, err := apimdictionary.GetState(context.Background(), d.sdk,
		apimdictionary.DTO{Dictionary: sdk.Dictionary{Hrid: hrid}})
	if err != nil {
		return nil, err
	}
	id := ""
	if state.Id != nil {
		id = *state.Id
	}
	return &DictionaryState{ID: id, Name: state.Name, Manual: state.Manual}, nil
}

// CreateOrUpdate creates or updates a dictionary in APIM as the operator would send it.
func (d *Dictionaries) CreateOrUpdate(obj *v1alpha1.Dictionary) (apimdictionary.Response, error) {
	dto, err := apimdictionary.ToDTO(obj)
	if err != nil {
		return apimdictionary.Response{}, err
	}
	return apimdictionary.Upsert(context.Background(), d.sdk, dto)
}
