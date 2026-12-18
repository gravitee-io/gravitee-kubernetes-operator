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
	"slices"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/gateway"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	kErrors "k8s.io/apimachinery/pkg/api/errors"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

func Accept(ctx context.Context, route *gwAPIv1.HTTPRoute) error {
	return AcceptWithCache(ctx, route, make(GatewayCache))
}

func AcceptWithCache(ctx context.Context, route *gwAPIv1.HTTPRoute, cache GatewayCache) error {
	return acceptParents(ctx, route, cache)
}

func acceptParents(ctx context.Context, route *gwAPIv1.HTTPRoute, cache GatewayCache) error {
	for i, ref := range route.Spec.ParentRefs {
		status := gateway.WrapRouteParentStatus(&route.Status.Parents[i])
		accepted, err := acceptParent(ctx, route, ref, status, cache)
		if err != nil {
			return err
		}
		k8s.SetCondition(status, accepted)
		route.Status.Parents[i] = *status.Object
	}
	return nil
}

func acceptParent(
	ctx context.Context,
	route *gwAPIv1.HTTPRoute,
	ref gwAPIv1.ParentReference,
	status *gateway.RouteParentStatus,
	cache GatewayCache,
) (*metaV1.Condition, error) {
	accepted := k8s.NewAcceptedConditionBuilder(route.Generation).Accept("route is accepted")

	if !k8s.IsResolved(status) {
		unresolved := k8s.GetCondition(status, k8s.ConditionResolvedRefs)
		if unresolved.Reason == string(gwAPIv1.RouteReasonNoMatchingParent) {
			accepted.RejectNoMatchingParent("parent ref could not be resolved")
			return accepted.Build(), nil
		}
	}

	key := gatewayKey(route.ObjectMeta, status.Object.ParentRef)
	gw, cached := cache[key]
	if !cached {
		var err error
		gw, err = k8s.ResolveGateway(ctx, route.ObjectMeta, status.Object.ParentRef)
		if client.IgnoreNotFound(err) != nil {
			return nil, err
		}

		if kErrors.IsNotFound(err) {
			accepted.RejectNoMatchingParent("unable to resolve parent reference")
			return accepted.Build(), nil
		}

		cache[key] = gw
	}

	if ref.SectionName != nil {
		lIdx := k8s.FindListenerIndexBySectionName(gw, *ref.SectionName)
		if lIdx == -1 {
			specIdx := k8s.FindListenerIndexBySectionNameInSpec(gw, *ref.SectionName)
			if specIdx != -1 && !k8s.IsGatewayStatusReady(gw) {
				return nil, ErrGatewayNotReady
			}
			accepted.RejectNoMatchingParent("section name does not exist")
			return accepted.Build(), nil
		}
	}

	supports, err := supportsHTTP(gw, ref)
	if err != nil {
		return nil, err
	}
	if !supports {
		accepted.RejectNoMatchingParent("parent ref does not support HTTP routes")
		return accepted.Build(), nil
	}

	if len(k8s.ReferencedListeners(gw, ref, k8s.IsHTTPListener)) == 0 {
		accepted.RejectNoMatchingParent("no HTTP listener matches the section name and port of the parent ref")
		return accepted.Build(), nil
	}

	listeners, err := k8s.AdmittingListeners(ctx, gw, ref, route, k8s.IsHTTPListener)
	if err != nil {
		return nil, err
	}
	if len(listeners) == 0 {
		accepted.RejectNotAllowedByListener("attaching this route is not allowed by the parent policy")
		return accepted.Build(), nil
	}

	if !slices.ContainsFunc(listeners, func(listener gwAPIv1.Listener) bool {
		return k8s.HasIntersectingHostNameForListener(route, listener)
	}) {
		accepted.RejectNoMatchingListenerHostname("parent hostname and route hostnames do not intersect")
		return accepted.Build(), nil
	}

	return accepted.Build(), nil
}

func supportsHTTP(gw *gwAPIv1.Gateway, ref gwAPIv1.ParentReference) (bool, error) {
	statusReady := k8s.IsGatewayStatusReady(gw)

	if ref.SectionName != nil {
		lIdx := k8s.FindListenerIndexBySectionName(gw, *ref.SectionName)
		if lIdx == -1 && !statusReady {
			specIdx := k8s.FindListenerIndexBySectionNameInSpec(gw, *ref.SectionName)
			if specIdx != -1 {
				return false, ErrGatewayNotReady
			}
			return false, nil
		}
		return k8s.HasHTTPListenerAtIndex(gw, lIdx), nil
	}

	if !statusReady {
		for i := range gw.Spec.Listeners {
			protocol := gw.Spec.Listeners[i].Protocol
			if protocol == gwAPIv1.HTTPProtocolType || protocol == gwAPIv1.HTTPSProtocolType {
				return false, ErrGatewayNotReady
			}
		}
		return false, nil
	}

	for i := range gw.Status.Listeners {
		if k8s.HasHTTPListenerAtIndex(gw, i) {
			return true, nil
		}
	}
	return false, nil
}
