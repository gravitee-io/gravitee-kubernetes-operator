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
	"errors"
	"slices"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/gateway"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	kErrors "k8s.io/apimachinery/pkg/api/errors"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

// ErrGatewayNotReady is returned while the parent Gateway has not reported the status of a listener
// the route may attach to: the route is reconciled again once it has.
var ErrGatewayNotReady = errors.New("gateway status not ready, requeue required")

func Accept(ctx context.Context, route *v1alpha1.KafkaRoute) error {
	return acceptParents(ctx, route)
}

func acceptParents(ctx context.Context, route *v1alpha1.KafkaRoute) error {
	for i, ref := range route.Spec.ParentRefs {
		status := gateway.WrapRouteParentStatus(&route.Status.Parents[i])
		accepted, err := acceptParent(ctx, route, ref, status)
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
	route *v1alpha1.KafkaRoute,
	ref gwAPIv1.ParentReference,
	status *gateway.RouteParentStatus,
) (*metaV1.Condition, error) {
	accepted := k8s.NewAcceptedConditionBuilder(route.Generation).Accept("route is accepted")

	if isRefused(status) {
		accepted.RejectNoMatchingParent("parent ref could not be resolved")
		return accepted.Build(), nil
	}

	gw, err := k8s.ResolveGateway(ctx, route.ObjectMeta, status.Object.ParentRef)
	if client.IgnoreNotFound(err) != nil {
		return nil, err
	}

	if kErrors.IsNotFound(err) {
		accepted.RejectNoMatchingParent("unable to resolve parent reference")
		return accepted.Build(), nil
	}

	if len(k8s.ReferencedListeners(gw, ref, k8s.IsKafkaListener)) == 0 {
		accepted.RejectNoMatchingParent("no Kafka listener matches the section name and port of the parent ref")
		return accepted.Build(), nil
	}

	listeners, err := k8s.AdmittingListeners(ctx, gw, ref, route, k8s.IsKafkaListener)
	if err != nil {
		return nil, err
	}
	if len(listeners) == 0 {
		accepted.RejectNotAllowedByListener("attaching this route is not allowed by the parent policy")
		return accepted.Build(), nil
	}

	if !slices.ContainsFunc(listeners, func(listener gwAPIv1.Listener) bool {
		return k8s.FindListenerIndexBySectionName(gw, listener.Name) >= 0
	}) {
		return nil, ErrGatewayNotReady
	}

	return accepted.Accept("route has been accepted").Build(), nil
}

// isRefused reports whether the references of route rule the parent out: the parent does not exist, or a
// backend is not one the route may use. A missing backend Service is not a refusal, the route is served
// again when the Service is back.
func isRefused(status *gateway.RouteParentStatus) bool {
	resolved := k8s.GetCondition(status, k8s.ConditionResolvedRefs)
	return !k8s.IsResolved(status) &&
		(resolved == nil || resolved.Reason != string(gwAPIv1.RouteReasonBackendNotFound))
}

// IsAccepted reports whether at least one parent accepts route.
func IsAccepted(route *v1alpha1.KafkaRoute) bool {
	return slices.ContainsFunc(route.Status.Parents, func(parent gwAPIv1.RouteParentStatus) bool {
		return k8s.IsAccepted(gateway.WrapRouteParentStatus(&parent))
	})
}
