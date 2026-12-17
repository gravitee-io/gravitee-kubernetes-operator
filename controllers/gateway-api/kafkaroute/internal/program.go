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

package internal

import (
	"context"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/gateway"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/gateway-api/kafkaroute/internal/mapper"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	kErrors "k8s.io/apimachinery/pkg/api/errors"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

// Program writes the ApiV4Definition of route for the parents that accept it.
func Program(ctx context.Context, route *v1alpha1.KafkaRoute) error {
	for i, ref := range route.Spec.ParentRefs {
		if !k8s.IsAccepted(gateway.WrapRouteParentStatus(&route.Status.Parents[i])) {
			continue
		}
		if err := programParent(ctx, route, ref); err != nil {
			return err
		}
	}
	return nil
}

func programParent(
	ctx context.Context,
	route *v1alpha1.KafkaRoute,
	parentRef gwAPIv1.ParentReference,
) error {
	gw, err := k8s.ResolveGateway(ctx, route.ObjectMeta, parentRef)
	if err != nil {
		return err
	}
	api := mapper.Map(route, gw)
	api.SetOwnerReferences(getOwnerReferences(route))
	return k8s.CreateOrUpdate(ctx, api, func() error {
		api.Spec = mapper.MapSpec(route, gw)
		return nil
	})
}

// Unprogram deletes the ApiV4Definition Program wrote for route, so that a route no parent accepts
// any more stops being served. An ApiV4Definition of the same name that route does not own is kept.
func Unprogram(ctx context.Context, route *v1alpha1.KafkaRoute) error {
	api := &v1alpha1.ApiV4Definition{}
	err := k8s.GetClient().Get(ctx, client.ObjectKeyFromObject(route), api)
	if kErrors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !isOwnedBy(api, route) {
		return nil
	}
	return client.IgnoreNotFound(k8s.GetClient().Delete(ctx, api, client.Preconditions{UID: &api.UID}))
}

func isOwnedBy(api *v1alpha1.ApiV4Definition, route *v1alpha1.KafkaRoute) bool {
	for _, ref := range api.OwnerReferences {
		if ref.UID == route.UID {
			return true
		}
	}
	return false
}

func getOwnerReferences(route *v1alpha1.KafkaRoute) []metaV1.OwnerReference {
	kind := route.GetObjectKind().GroupVersionKind().Kind
	version := route.GetObjectKind().GroupVersionKind().GroupVersion().String()
	return []metaV1.OwnerReference{
		{
			Kind:       kind,
			APIVersion: version,
			Name:       route.GetName(),
			UID:        route.GetUID(),
		},
	}
}
