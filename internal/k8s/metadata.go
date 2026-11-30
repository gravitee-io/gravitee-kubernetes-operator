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
	"k8s.io/apimachinery/pkg/api/equality"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
)

// MetadataOnlyUpdate reports an update that changes finalizers, owner references or gravitee.io/last-spec-hash, and
// nothing else: the writes a controller makes around a sync. Nothing sent to APIM or AM changes, so no admission
// check applies. A resource that a check added in a newer GKO refuses still gets the finalizer its deletion needs,
// and its sync result in the status. An update that changes nothing at all is not one: it is checked in full, as
// drift detection expects.
func MetadataOnlyUpdate(oldObj, newObj metav1.Object, oldSpec, newSpec any) bool {
	return equality.Semantic.DeepEqual(oldSpec, newSpec) &&
		equality.Semantic.DeepEqual(oldObj.GetLabels(), newObj.GetLabels()) &&
		equality.Semantic.DeepEqual(withoutSpecHash(oldObj.GetAnnotations()), withoutSpecHash(newObj.GetAnnotations())) &&
		controllerWritesChanged(oldObj, newObj)
}

func controllerWritesChanged(oldObj, newObj metav1.Object) bool {
	return !equality.Semantic.DeepEqual(oldObj.GetFinalizers(), newObj.GetFinalizers()) ||
		!equality.Semantic.DeepEqual(oldObj.GetOwnerReferences(), newObj.GetOwnerReferences()) ||
		oldObj.GetAnnotations()[core.LastSpecHashAnnotation] != newObj.GetAnnotations()[core.LastSpecHashAnnotation]
}

func withoutSpecHash(annotations map[string]string) map[string]string {
	out := make(map[string]string, len(annotations))
	for k, v := range annotations {
		if k != core.LastSpecHashAnnotation {
			out[k] = v
		}
	}
	return out
}
