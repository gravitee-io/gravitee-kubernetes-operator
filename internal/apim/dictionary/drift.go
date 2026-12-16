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

package dictionary

import (
	sdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift/plain"
)

// EncryptedValueMask is the value APIM answers for every encrypted property: it never returns the value itself.
const EncryptedValueMask = "••••••••••••"

// DriftKeys pairs the headers of a dynamic dictionary's provider by name, so that a change in APIM is compared with
// the same header of the resource whatever their positions.
var DriftKeys = []plain.ListKey{{Path: "dynamic.provider.headers", Key: plain.Fields("name")}}

// DriftSpecs returns the specs drift compares when the status keeps APIM's answer at the last write: stored, the
// resource's and APIM's current one. Encrypted property values are all the mask: APIM answers nothing else, so a
// value changed in the console cannot be seen, and a report naming an encrypted property never prints the value the
// resource holds. A dynamic dictionary needs no rule: the resource leaves out the properties its provider fetches, so
// they are never compared.
func DriftSpecs(stored, newer, remote DTO) (sdk.Dictionary, sdk.Dictionary, sdk.Dictionary) {
	return maskEncrypted(stored.Dictionary), maskEncrypted(newer.Dictionary), maskEncrypted(remote.Dictionary)
}

// maskEncrypted returns a copy of spec whose encrypted property values are the mask. The manual dictionary and its
// map are new: spec's are shared with the DTO.
func maskEncrypted(spec sdk.Dictionary) sdk.Dictionary {
	if spec.Manual == nil || spec.Manual.EncryptedProperties == nil {
		return spec
	}
	manual := *spec.Manual
	manual.EncryptedProperties = make(map[string]sdk.EncryptableValue, len(spec.Manual.EncryptedProperties))
	for key := range spec.Manual.EncryptedProperties {
		manual.EncryptedProperties[key] = sdk.EncryptableValue{Value: EncryptedValueMask}
	}
	spec.Manual = &manual
	return spec
}
