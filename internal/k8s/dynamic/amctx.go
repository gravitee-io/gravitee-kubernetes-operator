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

package dynamic

import (
	"context"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/template"
)

func ResolveAMContext(ctx context.Context, ref core.ObjectRef, parentNs string) (core.ContextObject, error) {
	// A context's credentials are never part of the payload: a secret they resolve is not the resource's.
	amCtx, err := resolveRef(template.WithoutSecretRecorder(ctx), ref, parentNs, AMContextGVR, new(v1alpha1.AMContext))
	if err != nil {
		return nil, err
	}
	return amCtx, nil
}
