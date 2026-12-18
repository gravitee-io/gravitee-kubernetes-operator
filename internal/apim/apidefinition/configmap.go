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

package apidefinition

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/log"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	definitionKey = "definition"
	managedByKey  = "managed-by"
	gioTypeKey    = "gio-type"
	orgKey        = "organizationId"
	envKey        = "environmentId"
	defaultEnvID  = "DEFAULT"
	defaultOrgID  = "DEFAULT"
)

// UpdateConfigMap writes the gateway ConfigMap of an API that syncs from Kubernetes, or deletes it while the API
// is stopped.
func UpdateConfigMap(
	ctx context.Context,
	api core.ApiDefinitionObject,
) error {
	if api.IsStopped() {
		if err := DeleteConfigMap(ctx, api); err != nil {
			log.Error(ctx, err, "Unable to delete config map for API definition", log.KeyValues(api)...)
			return err
		}
	} else {
		if err := saveConfigMap(ctx, api); err != nil {
			log.Error(ctx, err, "Unable to create or update config map for API definition", log.KeyValues(api)...)
			return err
		}
	}

	return nil
}

func saveConfigMap(
	ctx context.Context,
	apiDefinition core.ApiDefinitionObject,
) error {
	// Create config map with some specific metadata that will be used to check changes across 'Update' events.
	cm := &v1.ConfigMap{}

	// Set OwnerReference on config map to be able to delete it when API is deleted.
	// 📝 ConfigMap should be in same namespace as ApiDefinition.
	newOwnerReferences := []metav1.OwnerReference{
		{
			Kind:       apiDefinition.GetObjectKind().GroupVersionKind().Kind,
			Name:       apiDefinition.GetName(),
			APIVersion: apiDefinition.GetObjectKind().GroupVersionKind().GroupVersion().String(),
			UID:        apiDefinition.GetUID(),
		},
	}
	cm.SetOwnerReferences(newOwnerReferences)

	cm.Namespace = apiDefinition.GetNamespace()
	cm.Name = apiDefinition.GetName()

	cm.CreationTimestamp = metav1.Now()
	cm.Labels = map[string]string{
		managedByKey: core.CRDGroup,
		gioTypeKey:   core.CRDApiDefinitionResource + "." + core.CRDGroup,
	}

	cm.Data = map[string]string{}

	if apiDefinition.GetOrgID() != "" {
		cm.Data[orgKey] = apiDefinition.GetOrgID()
		cm.Data[envKey] = apiDefinition.GetEnvID()
	} else {
		cm.Data[orgKey] = defaultOrgID
		cm.Data[envKey] = defaultEnvID
	}

	var payload any
	switch t := apiDefinition.(type) {
	case *v1alpha1.ApiDefinition:
		spec := &(t.Spec)
		payload = spec
	case *v1alpha1.ApiV4Definition:
		if !t.HasContext() {
			id, err := gatewayID(ctx, t)
			if err != nil {
				return err
			}
			t.KeepGatewayID(id)
		}
		cm.Data["apiDefinitionVersion"] = "4.0.0"
		payload = t.ToGatewayDefinition()
	}

	jsonSpec, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	cm.Data[definitionKey] = string(jsonSpec)

	// The update carries the version the ownership check read. On a conflict the ConfigMap is read and
	// checked again: it may be another one, or the cache may trail the operator's own last write.
	return retry.RetryOnConflict(retry.DefaultBackoff, func() error {
		current := &v1.ConfigMap{}
		err := k8s.GetClient().Get(ctx, client.ObjectKeyFromObject(cm), current)
		cm.ResourceVersion = current.ResourceVersion
		if errors.IsNotFound(err) {
			log.Debug(ctx, "Creating config map for API", log.KeyValues(apiDefinition)...)
			return k8s.GetClient().Create(ctx, cm)
		}
		if err != nil {
			return err
		}

		if !ownsConfigMap(current, apiDefinition) {
			return fmt.Errorf("ConfigMap [%s/%s] already exists and is not managed by the operator", cm.Namespace, cm.Name)
		}

		log.Debug(ctx, "Updating config map", log.KeyValues(apiDefinition)...)
		return k8s.GetClient().Update(ctx, cm)
	})
}

// gatewayID returns the API id in the ConfigMap the operator last wrote for api, which is the id the gateway
// deployed it under. It is empty when there is no such ConfigMap, or no id to read in it.
func gatewayID(ctx context.Context, api client.Object) (string, error) {
	cm := &v1.ConfigMap{}
	err := k8s.GetClient().Get(ctx, client.ObjectKeyFromObject(api), cm)
	if errors.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if !ownsConfigMap(cm, api) {
		return "", nil
	}

	definition := struct {
		ID string `json:"id"`
	}{}
	if err := json.Unmarshal([]byte(cm.Data[definitionKey]), &definition); err != nil {
		log.Info(ctx, "No API id could be read in the config map of the API", log.KeyValues(api)...)
		return "", nil
	}
	return definition.ID, nil
}

// DeleteConfigMap deletes the gateway ConfigMap of an API. A ConfigMap of the same name the operator
// did not write for this API is kept.
func DeleteConfigMap(ctx context.Context, api client.Object) error {
	cm := &v1.ConfigMap{}
	err := k8s.GetClient().Get(ctx, types.NamespacedName{Name: api.GetName(), Namespace: api.GetNamespace()}, cm)
	if errors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	if !ownsConfigMap(cm, api) {
		log.Info(ctx, "Kept ConfigMap not managed by the operator", log.KeyValues(api)...)
		return nil
	}

	log.Debug(ctx, "Deleting the config map of the API", log.KeyValues(api)...)
	return client.IgnoreNotFound(k8s.GetClient().Delete(ctx, cm, client.Preconditions{UID: &cm.UID}))
}

// ownsConfigMap reports whether cm is the gateway ConfigMap the operator writes for api: it has at
// least one owner reference, and they all name this API. Labels do not count, since a ConfigMap
// written by hand for a gateway carries the same ones. The UID is not compared: an API deleted and
// created again finds its predecessor's ConfigMap before the garbage collector removes it.
func ownsConfigMap(cm *v1.ConfigMap, api client.Object) bool {
	kind := api.GetObjectKind().GroupVersionKind().Kind
	for _, ref := range cm.OwnerReferences {
		if ref.Name != api.GetName() || (kind != "" && ref.Kind != kind) {
			return false
		}
	}
	return len(cm.OwnerReferences) > 0
}
