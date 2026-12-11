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

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/template"
)

func ExpectResolvedContext(ctx context.Context, ref core.ObjectRef, parentNs string) error {
	if _, err := ResolveContext(ctx, ref, parentNs); err != nil {
		return err
	}
	return nil
}

func ResolveContext(ctx context.Context, ref core.ObjectRef, parentNs string) (core.ContextObject, error) {
	// A context's credentials are never part of the payload: a secret they resolve is not the resource's.
	context, err := resolveRef(template.WithoutSecretRecorder(ctx), ref, parentNs, ManagementContextGVR, new(v1alpha1.ManagementContext))
	if err != nil {
		return nil, err
	}

	return context, err
}

func InjectSecretIfAny(ctx context.Context, mCtx core.ContextObject) (*core.ContextObject, error) {
	cloud, cloudAware := mCtx.(core.CloudAwareContext)
	hasCloud := cloudAware && cloud.HasCloud()

	if mCtx.HasSecretRef() || (hasCloud && cloud.GetCloud().HasSecretRef()) {
		var name string
		var namespace string
		if mCtx.HasSecretRef() {
			name = mCtx.GetSecretRef().GetName()
			namespace = mCtx.GetSecretRef().GetNamespace()
		} else {
			name = cloud.GetCloud().GetSecretRef().GetName()
			namespace = cloud.GetCloud().GetSecretRef().GetNamespace()
		}

		secret, err := ResolveSecret(ctx, &refs.NamespacedName{Name: name, Namespace: namespace}, mCtx.GetNamespace())
		if err != nil {
			return nil, err
		}
		var bearerToken string
		if hasCloud {
			bearerToken = string(secret.Data[core.CloudTokenSecretKey])
		} else {
			bearerToken = string(secret.Data[core.BearerTokenSecretKey])
		}
		username := string(secret.Data[core.UsernameSecretKey])
		password := string(secret.Data[core.PasswordSecretKey])

		if mCtx.HasAuthentication() {
			mCtx.GetAuth().SetToken(bearerToken)
			if cred, ok := mCtx.GetAuth().(core.CredentialAuth); ok {
				cred.SetCredentials(username, password)
			}
		}
	}

	return &mCtx, nil
}
