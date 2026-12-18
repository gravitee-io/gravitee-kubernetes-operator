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
	"errors"
	"fmt"

	coreV1 "k8s.io/api/core/v1"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	gerrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// ErrRefInOtherNamespace a ref names another namespace than the resource declaring it, and refs of its kind are denied.
var ErrRefInOtherNamespace = errors.New("is not in namespace")

// Kinds CheckRefNamespace accepts.
const (
	KindSecret    = "Secret"
	KindConfigMap = "ConfigMap"
)

// CheckRefNamespace returns a ResolveRefError wrapping ErrRefInOtherNamespace when cross-namespace refs to kind are
// denied and refNs is neither empty nor parentNs.
func CheckRefNamespace(kind, refNs, refName, parentNs string) error {
	denied := env.Config.DenyCrossNamespaceSecretRefs
	if kind == KindConfigMap {
		denied = env.Config.DenyCrossNamespaceConfigMapRefs
	}
	if !denied || refNs == "" || refNs == parentNs {
		return nil
	}
	return gerrors.NewResolveRefError(fmt.Errorf("%s [%s/%s] %w [%s]: cross-namespace %s refs are denied",
		kind, refNs, refName, ErrRefInOtherNamespace, parentNs, kind))
}

func ExpectResolvedSecret(ctx context.Context, ref core.ObjectRef, parentNs string) error {
	if _, err := ResolveSecret(ctx, ref, parentNs); err != nil {
		return err
	}
	return nil
}

func ResolveSecret(ctx context.Context, ref core.ObjectRef, parentNs string) (*coreV1.Secret, error) {
	if !isNilRef(ref) {
		if err := CheckRefNamespace(KindSecret, ref.GetNamespace(), ref.GetName(), parentNs); err != nil {
			return nil, err
		}
	}
	secret, err := resolveRef(ctx, ref, parentNs, schema.GroupVersionResource{
		Group:    "",
		Version:  "v1",
		Resource: "secrets",
	}, new(coreV1.Secret))
	if err != nil {
		return secret, err
	}
	k8s.RecordSecret(ctx, secret)
	return secret, nil
}
