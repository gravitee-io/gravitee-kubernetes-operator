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
// resource holds. So is the plain value of a key the stored answer holds as encrypted: a key the console made plain
// is reported without its value. A key only the resource makes encrypted keeps its plain values: masked, a console
// change to the plain value it replaces would not be seen. A dynamic dictionary needs no rule: the resource leaves out
// the properties its provider fetches, so they are never compared.
func DriftSpecs(stored, newer, remote DTO) (sdk.Dictionary, sdk.Dictionary, sdk.Dictionary) {
	secret := encryptedKeys(stored.Dictionary)
	return mask(stored.Dictionary, secret), mask(newer.Dictionary, secret), mask(remote.Dictionary, secret)
}

func encryptedKeys(spec sdk.Dictionary) map[string]bool {
	keys := map[string]bool{}
	if spec.Manual != nil {
		for key := range spec.Manual.EncryptedProperties {
			keys[key] = true
		}
	}
	return keys
}

// mask returns a copy of spec whose encrypted property values, and plain values of the secret keys, are the mask. The
// manual dictionary and its maps are new: spec's are shared with the DTO.
func mask(spec sdk.Dictionary, secret map[string]bool) sdk.Dictionary {
	if spec.Manual == nil {
		return spec
	}
	manual := *spec.Manual
	if spec.Manual.EncryptedProperties != nil {
		manual.EncryptedProperties = make(map[string]sdk.EncryptableValue, len(spec.Manual.EncryptedProperties))
		for key := range spec.Manual.EncryptedProperties {
			manual.EncryptedProperties[key] = sdk.EncryptableValue{Value: EncryptedValueMask}
		}
	}
	if spec.Manual.Properties != nil {
		manual.Properties = make(map[string]string, len(spec.Manual.Properties))
		for key, value := range spec.Manual.Properties {
			if secret[key] {
				value = EncryptedValueMask
			}
			manual.Properties[key] = value
		}
	}
	spec.Manual = &manual
	return spec
}
