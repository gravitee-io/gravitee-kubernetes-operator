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
	"context"
	"fmt"

	appV1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

var cli client.Client

func RegisterClient(c client.Client) {
	cli = c
}

func GetClient() client.Client {
	return cli
}

func GetLatest[T client.Object](ctx context.Context, obj T) error {
	key := types.NamespacedName{
		Namespace: obj.GetNamespace(),
		Name:      obj.GetName(),
	}

	if err := GetClient().Get(ctx, key, obj); err != nil {
		return err
	}

	return nil
}

func DeploymentIsReady(ctx context.Context, namespace, name string) (bool, error) {
	dep := &appV1.Deployment{}
	key := types.NamespacedName{Namespace: namespace, Name: name}
	if err := GetClient().Get(ctx, key, dep); err != nil {
		return false, client.IgnoreNotFound(err)
	}
	if dep.Status.ObservedGeneration < dep.Generation {
		return false, nil
	}
	return dep.Status.ReadyReplicas >= 1, nil
}

func Delete[T client.Object](ctx context.Context, obj T) error {
	err := GetLatest(ctx, obj)
	if err != nil {
		return err
	}
	return GetClient().Delete(ctx, obj)
}

// UpdateStatus saves the status of objNew. Each merge changes it first to keep what others wrote in the status of
// last, the version that the update replaces. It is called again on a conflict.
func UpdateStatus[T client.Object](ctx context.Context, objNew T, merge ...func(last, next T)) error {
	key := types.NamespacedName{
		Namespace: objNew.GetNamespace(),
		Name:      objNew.GetName(),
	}

	objLast, ok := objNew.DeepCopyObject().(T)
	if !ok {
		return fmt.Errorf("failed to copy object %v", objNew)
	}

	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		objLast.SetAnnotations(map[string]string{})
		objLast.SetResourceVersion("")

		if err := GetClient().Get(ctx, key, objLast); err != nil {
			return err
		}

		for _, keep := range merge {
			keep(objLast, objNew)
		}

		objNew.SetResourceVersion(objLast.GetResourceVersion())

		return GetClient().Status().Update(ctx, objNew)
	})
}

func Update[T client.Object](ctx context.Context, objNew T) error {
	key := types.NamespacedName{
		Namespace: objNew.GetNamespace(),
		Name:      objNew.GetName(),
	}

	objLast, ok := objNew.DeepCopyObject().(T)
	if !ok {
		return fmt.Errorf("failed to copy object %v", objNew)
	}

	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		if err := GetClient().Get(ctx, key, objLast); err != nil {
			return err
		}

		objNew.SetResourceVersion(objLast.GetResourceVersion())
		objNew.SetGeneration(objLast.GetGeneration())

		return GetClient().Update(ctx, objNew)
	})
}
