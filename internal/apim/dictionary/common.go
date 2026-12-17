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

// Package dictionary maps the Dictionary CRD to the APIM Automation API through the SDK. Its functions have the
// internal/lifecycle signatures.
package dictionary

import (
	"context"

	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/mapper"
)

// DTO is the dictionary payload. It has no flags: Dictionary was always addressed by its hrid.
type DTO struct {
	sdk.Dictionary
}

// ToDTO maps a Dictionary CRD to the Automation API payload. SDK defaults are not applied: the payload carries only
// what the CRD sets, and APIM fills the rest. A dynamic dictionary without encryption is sent with an empty encryption
// policy, as before the SDK.
func ToDTO(obj *v1alpha1.Dictionary) (DTO, error) {
	payload, err := mapper.MapViaJSON[sdk.Dictionary](obj.Spec.Type)
	if err != nil {
		return DTO{}, err
	}
	payload.Hrid = refs.NewNamespacedNameFromObject(obj).HRID()
	if payload.Dynamic != nil && payload.Dynamic.Encryption == nil {
		payload.Dynamic.Encryption = &sdk.DictionaryEncryptionPolicy{}
	}
	return DTO{Dictionary: payload}, nil
}

// CreateAPIMClient builds the SDK client of the management context the dictionary references.
func CreateAPIMClient(ctx context.Context, obj *v1alpha1.Dictionary) (*apim.SDKClient, error) {
	return apim.SDKFromContextRef(ctx, obj.ContextRef(), obj.GetNamespace())
}

// Response is what Upsert returns: the state APIM answers, and the org and env it reports the dictionary in.
type Response struct {
	State sdk.DictionaryState
	// Answer is APIM's answer to the upsert as received, kept in the status for drift detection.
	Answer []byte
	OrgID  string
	EnvID  string
}

func (r Response) GetOrgID() string {
	return r.OrgID
}

func (r Response) GetEnvID() string {
	return r.EnvID
}

func valueOr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
