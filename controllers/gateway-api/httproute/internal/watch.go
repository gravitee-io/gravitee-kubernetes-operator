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

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/log"
	coreV1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
	gwAPIv1beta1 "sigs.k8s.io/gateway-api/apis/v1beta1"
)

func WatchReferenceGrants() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(requestFromReferenceGrant)
}

func requestFromReferenceGrant(ctx context.Context, obj client.Object) []reconcile.Request {
	_, ok := obj.(*gwAPIv1beta1.ReferenceGrant)
	if !ok {
		return nil
	}

	listOpts := &client.ListOptions{}
	list := &gwAPIv1.HTTPRouteList{}
	if err := k8s.GetClient().List(ctx, list, listOpts); err != nil {
		return nil
	}
	reqs := make([]reconcile.Request, len(list.Items))
	for i, route := range list.Items {
		reqs[i] = buildRequest(route)
	}
	return reqs
}

func buildRequest(route gwAPIv1.HTTPRoute) reconcile.Request {
	return reconcile.Request{
		NamespacedName: types.NamespacedName{
			Namespace: route.Namespace,
			Name:      route.Name,
		},
	}
}

func WatchGateways() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(requestsFromGateway)
}

<<<<<<< HEAD
=======
// WatchNamespaces reconciles the HTTPRoutes of a Namespace when it changes, as a listener may admit
// namespaces by their labels.
func WatchNamespaces() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(requestsFromNamespace)
}

func requestsFromNamespace(ctx context.Context, obj client.Object) []reconcile.Request {
	ns, ok := obj.(*coreV1.Namespace)
	if !ok {
		return nil
	}
	list := &gwAPIv1.HTTPRouteList{}
	if err := k8s.GetClient().List(ctx, list, client.InNamespace(ns.Name)); err != nil {
		log.Error(ctx, err, "Failed to list HTTPRoutes when watching Namespaces")
		return nil
	}
	reqs := make([]reconcile.Request, len(list.Items))
	for i := range list.Items {
		reqs[i] = buildRequest(list.Items[i])
	}
	return reqs
}

func WatchBackendTLSPolicies() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(requestsFromBackendTLSPolicy)
}

func requestsFromBackendTLSPolicy(ctx context.Context, obj client.Object) []reconcile.Request {
	policy, ok := obj.(*gwAPIv1.BackendTLSPolicy)
	if !ok {
		return nil
	}

	targetServices := make(map[string]bool)
	for _, ref := range policy.Spec.TargetRefs {
		if ref.Kind == "" || ref.Kind == "Service" {
			targetServices[string(ref.Name)] = true
		}
	}

	list := &gwAPIv1.HTTPRouteList{}
	if err := k8s.GetClient().List(ctx, list, client.InNamespace(policy.Namespace)); err != nil {
		return nil
	}

	var reqs []reconcile.Request
	for i := range list.Items {
		route := &list.Items[i]
		if routeUsesServices(route, targetServices) {
			reqs = append(reqs, buildRequest(*route))
		}
	}
	return reqs
}

func routeUsesServices(route *gwAPIv1.HTTPRoute, services map[string]bool) bool {
	for _, rule := range route.Spec.Rules {
		for _, ref := range rule.BackendRefs {
			if ref.Kind != nil && *ref.Kind != "Service" {
				continue
			}
			if services[string(ref.Name)] {
				return true
			}
		}
	}
	return false
}

>>>>>>> 8050a84 (fix(gateway-api): apply listener namespace policies and grants to KafkaRoutes (GKO-3531))
func requestsFromGateway(ctx context.Context, obj client.Object) []reconcile.Request {
	gw, ok := obj.(*gwAPIv1.Gateway)
	if !ok {
		return nil
	}

	listOpts := &client.ListOptions{}
	list := &gwAPIv1.HTTPRouteList{}
	if err := k8s.GetClient().List(ctx, list, listOpts); err != nil {
		log.Error(ctx, err, "failed to list HTTPRoutes when watching gateway")
		return []reconcile.Request{}
	}

	var reqs []reconcile.Request
	for i := range list.Items {
		route := list.Items[i]
		if k8s.ReferencesGateway(&route, route.Spec.ParentRefs, gw) {
			reqs = append(reqs, buildRequest(route))
		}
	}

	return reqs
}
