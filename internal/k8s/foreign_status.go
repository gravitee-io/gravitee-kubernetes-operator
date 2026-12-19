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
	"slices"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

// gatewayConditionTypes are the conditions the operator writes on a Gateway or on its listeners.
var gatewayConditionTypes = []string{
	ConditionAccepted,
	ConditionProgrammed,
	ConditionConflicted,
	ConditionResolvedRefs,
	ConditionAutoscalingSync,
	ConditionPDBSync,
}

// KeepForeignGatewayConditions puts in next the conditions that other controllers wrote in last, on the Gateway
// and on each listener that next still has.
func KeepForeignGatewayConditions(last, next *gwAPIv1.Gateway) {
	next.Status.Conditions = keepForeign(last.Status.Conditions, next.Status.Conditions, isGatewayCondition)
	for i := range next.Status.Listeners {
		listener := &next.Status.Listeners[i]
		j := slices.IndexFunc(last.Status.Listeners, func(l gwAPIv1.ListenerStatus) bool {
			return l.Name == listener.Name
		})
		if j != -1 {
			listener.Conditions = keepForeign(
				last.Status.Listeners[j].Conditions, listener.Conditions, isGatewayCondition,
			)
		}
	}
}

// KeepForeignRouteParents puts in next the parent statuses that other controllers wrote in last.
func KeepForeignRouteParents(last, next *gwAPIv1.HTTPRoute) {
	next.Status.Parents = keepForeign(last.Status.Parents, next.Status.Parents, isOwnRouteParent)
}

// FindRouteParentStatus returns the status the operator wrote on route for ref, or nil. The index of ref in the
// spec does not tell where it is: other controllers write in the same list, and the spec may have changed since.
func FindRouteParentStatus(route *gwAPIv1.HTTPRoute, ref gwAPIv1.ParentReference) *gwAPIv1.RouteParentStatus {
	routeNS := gwAPIv1.Namespace(route.Namespace)
	for i := range route.Status.Parents {
		status := &route.Status.Parents[i]
		found := status.ParentRef
		if isOwnRouteParent(*status) &&
			found.Name == ref.Name &&
			ptr.Deref(found.Namespace, routeNS) == ptr.Deref(ref.Namespace, routeNS) &&
			ptr.Equal(found.Group, ref.Group) && ptr.Equal(found.Kind, ref.Kind) &&
			ptr.Equal(found.SectionName, ref.SectionName) && ptr.Equal(found.Port, ref.Port) {
			return status
		}
	}
	return nil
}

func isGatewayCondition(condition metaV1.Condition) bool {
	return slices.Contains(gatewayConditionTypes, condition.Type)
}

func isOwnRouteParent(status gwAPIv1.RouteParentStatus) bool {
	return status.ControllerName == core.GraviteeGatewayClassController
}

// keepForeign returns last with its own entries replaced by those of next, in place: an order that changed with
// the writer would trigger the other controllers again, and then this one. The foreign entries of next are
// ignored, so that it can be called again on its own result.
func keepForeign[T any](last, next []T, isOwn func(T) bool) []T {
	own := slices.DeleteFunc(slices.Clone(next), func(entry T) bool { return !isOwn(entry) })
	merged := make([]T, 0, len(last)+len(own))
	for _, entry := range last {
		switch {
		case !isOwn(entry):
			merged = append(merged, entry)
		case len(own) > 0:
			merged = append(merged, own[0])
			own = own[1:]
		}
	}
	return append(merged, own...)
}
