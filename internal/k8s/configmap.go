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
	coreV1 "k8s.io/api/core/v1"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// OwnsConfigMap reports whether the operator wrote cm for an owner: it has at least one owner reference,
// and they all pass isOwner. Labels do not count, since a ConfigMap written by hand for a gateway carries
// the same ones. Owner UIDs are left to isOwner, so that an owner deleted and created again can find the
// ConfigMap of its predecessor before the garbage collector does.
func OwnsConfigMap(cm *coreV1.ConfigMap, isOwner func(metaV1.OwnerReference) bool) bool {
	for _, ref := range cm.OwnerReferences {
		if !isOwner(ref) {
			return false
		}
	}
	return len(cm.OwnerReferences) > 0
}
