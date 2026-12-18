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

package template

import (
	"context"
	"errors"
	"fmt"

	gerrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// valMapper maps a scalar value. path is the field holding it, as spec.a.b[2].c.
type valMapper func(path string, val interface{}) (interface{}, error)

func traverse(ctx context.Context, obj client.Object, updateObjectMetadata bool) (interface{}, error) {
	inner, err := runtime.DefaultUnstructuredConverter.ToUnstructured(obj)
	if err != nil {
		return obj, gerrors.NewCompileTemplateError(fmt.Errorf("failed to convert object to unstructured: %w", err))
	}

	cp, err := runtime.DefaultUnstructuredConverter.ToUnstructured(obj.DeepCopyObject())
	if err != nil {
		return obj, gerrors.NewCompileTemplateError(fmt.Errorf("failed to convert object to unstructured: %w", err))
	}

	wrapper := unstructured.Unstructured{Object: inner}
	ns := wrapper.GetNamespace()

	// remove everything we don't want to compile from the object
	cp["status"] = nil
	cp["metadata"] = nil

	result, err := doTraverse(cp, "", func(path string, val interface{}) (interface{}, error) {
		if v, ok := val.(string); ok {
			return exec(ctx, path, v, ns, updateObjectMetadata)
		}

		return val, nil
	})

	if err != nil {
		if errors.As(err, new(gerrors.ReconcileError)) {
			return nil, err
		}
		return nil, gerrors.NewCompileTemplateError(err)
	}

	resultMap, _ := result.(map[string]interface{})

	inner["spec"] = resultMap["spec"]

	return inner, nil
}

func doTraverse(obj interface{}, path string, mapper valMapper) (interface{}, error) {
	switch val := obj.(type) {
	case map[string]interface{}:
		for k, v := range val {
			mapped, err := doTraverse(v, childPath(path, k), mapper)
			if err != nil {
				return nil, err
			}
			val[k] = mapped
		}
	case []interface{}:
		for i, v := range val {
			mapped, err := doTraverse(v, fmt.Sprintf("%s[%d]", path, i), mapper)
			if err != nil {
				return nil, err
			}
			val[i] = mapped
		}
	default:
		mapped, err := mapper(path, val)
		if err != nil {
			return nil, err
		}
		return mapped, nil
	}
	return obj, nil
}

func childPath(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}
