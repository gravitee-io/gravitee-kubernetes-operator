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
	"encoding/pem"

	coreV1 "k8s.io/api/core/v1"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

func HasInvalidSecretGroup(ref gwAPIv1.SecretObjectReference) bool {
	return ref.Group != nil && *ref.Group != "" && string(*ref.Group) != coreV1.SchemeGroupVersion.Group
}

func HasInvalidSecretKind(ref gwAPIv1.SecretObjectReference) bool {
	return ref.Kind != nil && *ref.Kind != "" && string(*ref.Kind) != CoreV1SecretKind
}

// IsMalformedTLSSecret reports whether the Secret lacks a PEM certificate or a PEM private key.
func IsMalformedTLSSecret(secret *coreV1.Secret) bool {
	for _, key := range []string{coreV1.TLSCertKey, coreV1.TLSPrivateKeyKey} {
		if block, _ := pem.Decode(secret.Data[key]); block == nil {
			return true
		}
	}
	return false
}
