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

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/log"
	coreV1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

// WatchReferenceGrants reconciles every KafkaRoute when a ReferenceGrant changes, as a grant may allow
// or revoke one of its backends.
func WatchReferenceGrants() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(requestsFromReferenceGrant)
}

// WatchGateways reconciles the KafkaRoutes attached to a Gateway when it changes, as its listeners
// decide which namespaces may attach.
func WatchGateways() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(requestsFromGateway)
}

// WatchNamespaces reconciles the KafkaRoutes of a Namespace when it changes, as a listener may admit
// namespaces by their labels.
func WatchNamespaces() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(requestsFromNamespace)
}

func requestsFromNamespace(ctx context.Context, obj client.Object) []reconcile.Request {
	ns, ok := obj.(*coreV1.Namespace)
	if !ok {
		return nil
	}
	list := &v1alpha1.KafkaRouteList{}
	if err := k8s.GetClient().List(ctx, list, client.InNamespace(ns.Name)); err != nil {
		log.Error(ctx, err, "Failed to list KafkaRoutes when watching Namespaces")
		return nil
	}
	reqs := make([]reconcile.Request, len(list.Items))
	for i := range list.Items {
		reqs[i] = buildRequest(&list.Items[i])
	}
	return reqs
}

func requestsFromReferenceGrant(ctx context.Context, obj client.Object) []reconcile.Request {
	if _, ok := obj.(*gwAPIv1.ReferenceGrant); !ok {
		return nil
	}
	list := &v1alpha1.KafkaRouteList{}
	if err := k8s.GetClient().List(ctx, list); err != nil {
		log.Error(ctx, err, "Failed to list KafkaRoutes when watching ReferenceGrants")
		return nil
	}
	reqs := make([]reconcile.Request, len(list.Items))
	for i := range list.Items {
		reqs[i] = buildRequest(&list.Items[i])
	}
	return reqs
}

func requestsFromGateway(ctx context.Context, obj client.Object) []reconcile.Request {
	gw, ok := obj.(*gwAPIv1.Gateway)
	if !ok {
		return nil
	}
	list := &v1alpha1.KafkaRouteList{}
	if err := k8s.GetClient().List(ctx, list); err != nil {
		log.Error(ctx, err, "Failed to list KafkaRoutes when watching Gateways")
		return nil
	}
	var reqs []reconcile.Request
	for i := range list.Items {
		if k8s.ReferencesGateway(&list.Items[i], list.Items[i].Spec.ParentRefs, gw) {
			reqs = append(reqs, buildRequest(&list.Items[i]))
		}
	}
	return reqs
}

func buildRequest(route *v1alpha1.KafkaRoute) reconcile.Request {
	return reconcile.Request{
		NamespacedName: types.NamespacedName{Namespace: route.Namespace, Name: route.Name},
	}
}
