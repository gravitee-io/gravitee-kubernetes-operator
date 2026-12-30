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
	"strings"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/gateway"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	coreV1 "k8s.io/api/core/v1"
	kErrors "k8s.io/apimachinery/pkg/api/errors"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/util/sets"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

const (
	GwAPIv1HTTPRouteKind = "HTTPRoute"
	GwAPIv1GatewayKind   = "Gateway"
	CoreV1ServiceKind    = "Service"
	CoreV1SecretKind     = "Secret"
	GwAPIv1APIVersion    = "gateway.networking.k8s.io/v1"

	GraviteeAPIVersion     = "gravitee.io/v1alpha1"
	GraviteeKafkaRouteKind = "KafkaRoute"

	ServiceURIPattern = "http://%s.%s.svc.cluster.local:%d"
)

var (
	GwAPIv1Group  = gwAPIv1.Group(gwAPIv1.GroupVersion.Group)
	GraviteeGroup = gwAPIv1.Group(v1alpha1.GroupVersion.Group)
)

var SupportedGwAPIProtocols = sets.New(
	gwAPIv1.HTTPProtocolType,
	gwAPIv1.HTTPSProtocolType,
	gwAPIv1.TLSProtocolType,
)

var ProtocolToRouteKinds = map[gwAPIv1.ProtocolType][]gwAPIv1.RouteGroupKind{
	gwAPIv1.HTTPProtocolType: {
		{
			Group: &GwAPIv1Group,
			Kind:  GwAPIv1HTTPRouteKind,
		},
	},
	gwAPIv1.HTTPSProtocolType: {
		{
			Group: &GwAPIv1Group,
			Kind:  GwAPIv1HTTPRouteKind,
		},
	},
	gwAPIv1.TLSProtocolType: {
		{
			Group: &GraviteeGroup,
			Kind:  GraviteeKafkaRouteKind,
		},
	},
}

var ProtocolToServerType = map[gwAPIv1.ProtocolType]string{
	gwAPIv1.HTTPProtocolType:  "http",
	gwAPIv1.HTTPSProtocolType: "http",
}

func GetSupportedRouteKinds(listener gwAPIv1.Listener) []gwAPIv1.RouteGroupKind {
	if kinds, ok := ProtocolToRouteKinds[listener.Protocol]; ok {
		return kinds
	}
	return []gwAPIv1.RouteGroupKind{}
}

func IsListenerRef(
	gw *gwAPIv1.Gateway,
	listener gwAPIv1.Listener,
	ref gwAPIv1.ParentReference,
) bool {
	if !IsGatewayRef(gw, ref) {
		return false
	}
	if ref.SectionName != nil && *ref.SectionName != listener.Name {
		return false
	}
	if ref.Port != nil && *ref.Port != listener.Port {
		return false
	}
	return true
}

const (
	// GatewayOwnerLabel holds, on the API or ConfigMap merged from HTTPRoutes, the hash of its Gateway.
	GatewayOwnerLabel = "gateway-owner"
	// MergedAPIPrefix starts the name of the API merged from HTTPRoutes, before the hash of its Gateway.
	MergedAPIPrefix = "gw-route-"

	managedByLabel = "managed-by"
)

// AreMergedForSameGateway reports whether a and b are both merged from the HTTPRoutes of one Gateway.
func AreMergedForSameGateway(a, b metaV1.Object) bool {
	return isMergedAPI(a) && isMergedAPI(b) && a.GetLabels()[GatewayOwnerLabel] == b.GetLabels()[GatewayOwnerLabel]
}

// isMergedAPI reports whether obj has the labels and the name the operator gives to a merged API. The
// label alone does not tell: an API copied from a merged one under another name still carries it.
func isMergedAPI(obj metaV1.Object) bool {
	owner := obj.GetLabels()[GatewayOwnerLabel]
	return owner != "" &&
		obj.GetLabels()[managedByLabel] == core.CRDGroup &&
		strings.HasPrefix(obj.GetName(), MergedAPIPrefix+owner+"-")
}

func HasHTTPRouteOwner(ownerRefs []metaV1.OwnerReference) bool {
	for _, ref := range ownerRefs {
		if ref.APIVersion == GwAPIv1APIVersion && ref.Kind == GwAPIv1HTTPRouteKind {
			return true
		}
	}
	return false
}

func IsAttachedHTTPRoute(
	ctx context.Context,
	gw *gwAPIv1.Gateway,
	listener gwAPIv1.Listener,
	route gwAPIv1.HTTPRoute,
) (bool, error) {
	for i := range route.Status.Parents {
		ref := route.Spec.ParentRefs[i]
		if IsListenerRef(gw, listener, ref) {
			parentStatus := gateway.WrapRouteParentStatus(&route.Status.Parents[i])
			if !IsAccepted(parentStatus) {
				continue
			}
			if !HasIntersectingHostNameForListener(&route, listener) {
				continue
			}
			if admits, err := admitsRouteNamespace(ctx, gw, listener, ref, &route); err != nil {
				return false, err
			} else if admits {
				return true, nil
			}
		}
	}
	return false, nil
}

func HasIntersectingHostNameForListener(route *gwAPIv1.HTTPRoute, listener gwAPIv1.Listener) bool {
	if listener.Hostname == nil {
		return true
	}
	if len(route.Spec.Hostnames) == 0 {
		return true
	}
	for _, routeHostname := range route.Spec.Hostnames {
		if intersect(string(*listener.Hostname), string(routeHostname)) {
			return true
		}
	}
	return false
}

// IsAttachedKafkaRoute reports whether route is accepted by a parent ref that designates listener, and
// listener itself admits the route's namespace: another listener of the Gateway may be the one that does.
func IsAttachedKafkaRoute(
	ctx context.Context,
	gw *gwAPIv1.Gateway,
	listener gwAPIv1.Listener,
	route v1alpha1.KafkaRoute,
) (bool, error) {
	for i := range route.Status.Parents {
		if i >= len(route.Spec.ParentRefs) || !IsListenerRef(gw, listener, route.Spec.ParentRefs[i]) {
			continue
		}
		if !IsAccepted(gateway.WrapRouteParentStatus(&route.Status.Parents[i])) {
			continue
		}
		if admits, err := admitsRouteNamespace(ctx, gw, listener, route.Spec.ParentRefs[i], &route); err != nil {
			return false, err
		} else if admits {
			return true, nil
		}
	}
	return false, nil
}

func IsGatewayKind(ref gwAPIv1.ParentReference) bool {
	switch {
	case ref.Group == nil:
		return false
	case *ref.Group != gwAPIv1.GroupName:
		return false
	case ref.Kind == nil:
		return false
	case *ref.Kind != gwAPIv1.Kind(GwAPIv1GatewayKind):
		return false
	default:
		return true
	}
}

func IsServiceKind(ref gwAPIv1.BackendObjectReference) bool {
	switch {
	case ref.Group == nil:
		return false
	case *ref.Group != coreV1.GroupName:
		return false
	case ref.Kind == nil:
		return false
	case *ref.Kind != CoreV1ServiceKind:
		return false
	default:
		return true
	}
}

// IsHeadlessService returns true if the service has no ClusterIP (headless service).
func IsHeadlessService(svc *coreV1.Service) bool {
	return svc.Spec.ClusterIP == "" || svc.Spec.ClusterIP == coreV1.ClusterIPNone
}

func IsGatewayRef(gw *gwAPIv1.Gateway, ref gwAPIv1.ParentReference) bool {
	if ref.Group != nil && *ref.Group != GwAPIv1Group {
		return false
	}
	if ref.Kind != nil && string(*ref.Kind) != gw.Kind {
		return false
	}
	if string(ref.Name) != gw.Name {
		return false
	}
	return true
}

func IsSecretRef(secret *coreV1.Secret, ref gwAPIv1.SecretObjectReference) bool {
	if ref.Group != nil && *ref.Group != "" {
		return false
	}
	if ref.Kind != nil && string(*ref.Kind) != CoreV1SecretKind {
		return false
	}
	if string(ref.Name) != secret.Name {
		return false
	}
	return true
}

func HasHTTPSupport(listener gwAPIv1.Listener) bool {
	kinds, ok := ProtocolToRouteKinds[listener.Protocol]
	if !ok {
		return false
	}
	for _, k := range kinds {
		if k.Kind == GwAPIv1HTTPRouteKind {
			return true
		}
	}
	return false
}

func IsGatewayComponent(obj client.Object) bool {
	return obj.GetLabels()[ComponentLabelKey] == GatewayComponentLabelValue
}

func GetMatchingGatewayLabels(obj client.Object) map[string]string {
	gwName, ok := obj.GetLabels()[InstanceLabelKey]
	if !ok {
		return map[string]string{}
	}
	return GwAPIv1GatewayLabels(gwName)
}

func IsGatewayDependent(gw *gateway.Gateway, obj client.Object) bool {
	for _, ref := range obj.GetOwnerReferences() {
		if ref.UID == gw.Object.UID {
			return true
		}
	}
	return false
}

func GetKafkaListener(gw *gwAPIv1.Gateway) *gwAPIv1.Listener {
	for i, l := range gw.Spec.Listeners {
		if IsKafkaListener(l) {
			return &gw.Spec.Listeners[i]
		}
	}
	return nil
}

func GetKafkaListenerStatus(gw *gateway.Gateway) *gwAPIv1.ListenerStatus {
	for i, l := range gw.Object.Spec.Listeners {
		if IsKafkaListener(l) {
			return &gw.Object.Status.Listeners[i]
		}
	}
	return nil
}

func HasHafkaListener(gw *gateway.Gateway) bool {
	for _, l := range gw.Object.Spec.Listeners {
		if IsKafkaListener(l) {
			return true
		}
	}
	return false
}

// IsHTTPListener reports whether listener serves HTTPRoutes (HTTP or HTTPS).
func IsHTTPListener(listener gwAPIv1.Listener) bool {
	return listener.Protocol == gwAPIv1.HTTPProtocolType || listener.Protocol == gwAPIv1.HTTPSProtocolType
}

// ReferencesGateway reports whether one of refs, declared by referer, designates gw.
func ReferencesGateway(referer client.Object, refs []gwAPIv1.ParentReference, gw *gwAPIv1.Gateway) bool {
	for _, ref := range refs {
		if !IsGatewayKind(ref) || string(ref.Name) != gw.Name {
			continue
		}
		if GetRefNs(referer, NsPtrToStr(ref.Namespace)) == gw.Namespace {
			return true
		}
	}
	return false
}

func IsKafkaListener(listener gwAPIv1.Listener) bool {
	switch {
	case listener.Protocol != gwAPIv1.TLSProtocolType:
		return false
	case listener.AllowedRoutes == nil:
		return false
	case len(listener.AllowedRoutes.Kinds) != 1:
		return false
	default:
		return IsKafkaRouteKind(listener.AllowedRoutes.Kinds[0])
	}
}

func IsKafkaListenerStatus(listener gwAPIv1.ListenerStatus) bool {
	switch {
	case listener.SupportedKinds == nil:
		return false
	case len(listener.SupportedKinds) != 1:
		return false
	default:
		return IsKafkaRouteKind(listener.SupportedKinds[0])
	}
}

func IsKafkaRouteKind(routeKind gwAPIv1.RouteGroupKind) bool {
	switch {
	case routeKind.Group == nil:
		return false
	case *routeKind.Group != GraviteeGroup:
		return false
	case routeKind.Kind != GraviteeKafkaRouteKind:
		return false
	default:
		return true
	}
}

func HasGatewayClassParameters(gw *gwAPIv1.GatewayClass, params *v1alpha1.GatewayClassParameters) bool {
	paramsRef := gw.Spec.ParametersRef
	if paramsRef == nil {
		return false
	}

	switch {
	case paramsRef.Group != "gravitee.io":
		return false
	case paramsRef.Kind != "GatewayClassParameters":
		return false
	case paramsRef.Name != params.Name:
		return false
	case paramsRef.Namespace == nil:
		return gw.Namespace == params.Namespace
	default:
		return string(*paramsRef.Namespace) == params.Namespace
	}
}

func HasKafkaEnabled(params *v1alpha1.GatewayClassParameters) bool {
	return params.Spec.Gravitee != nil &&
		params.Spec.Gravitee.Kafka != nil &&
		params.Spec.Gravitee.Kafka.Enabled
}

func HasGraviteeYAML(params *v1alpha1.GatewayClassParameters) bool {
	return params.Spec.Gravitee != nil && params.Spec.Gravitee.YAML != nil
}

func HasGraviteeLicense(params *v1alpha1.GatewayClassParameters) bool {
	return params.Spec.Gravitee != nil && params.Spec.Gravitee.LicenseRef != nil
}

// FindListenerIndexBySectionName returns the index of a listener in the Gateway status. Until the Gateway
// controller updates the status, the spec can have another listener at that index, or none: read the spec
// at the index given by FindListenerIndexBySectionNameInSpec.
func FindListenerIndexBySectionName(gw *gwAPIv1.Gateway, sectionName gwAPIv1.SectionName) int {
	for i := range gw.Status.Listeners {
		lst := gw.Status.Listeners[i]
		if lst.Name == sectionName {
			return i
		}
	}
	return -1
}

func FindListenerIndexBySectionNameInSpec(gw *gwAPIv1.Gateway, sectionName gwAPIv1.SectionName) int {
	for i := range gw.Spec.Listeners {
		if gw.Spec.Listeners[i].Name == sectionName {
			return i
		}
	}
	return -1
}

func IsGatewayStatusReady(gw *gwAPIv1.Gateway) bool {
	return len(gw.Status.Listeners) == len(gw.Spec.Listeners)
}

func HasHTTPListenerAtIndex(gw *gwAPIv1.Gateway, index int) bool {
	if index < 0 || index >= len(gw.Status.Listeners) {
		return false
	}
	lst := gw.Status.Listeners[index]
	for j := range lst.SupportedKinds {
		if lst.SupportedKinds[j].Kind == gwAPIv1.Kind(GwAPIv1HTTPRouteKind) {
			return true
		}
	}
	return false
}

func statusSupportsHTTPRoutes(gw *gwAPIv1.Gateway, sectionName gwAPIv1.SectionName) bool {
	return HasHTTPListenerAtIndex(gw, FindListenerIndexBySectionName(gw, sectionName))
}

func GetHTTPHosts(route *gwAPIv1.HTTPRoute, gw *gwAPIv1.Gateway, ref gwAPIv1.ParentReference) []string {
	if ref.SectionName != nil {
		listenerIndex := FindListenerIndexBySectionNameInSpec(gw, *ref.SectionName)
		if listenerIndex == -1 || !statusSupportsHTTPRoutes(gw, *ref.SectionName) {
			return nil
		}
		listener := gw.Spec.Listeners[listenerIndex]
		return GetHTTPHostsForListenerAndRoute(route, listener)
	}
	hostnames := []string{}
	for _, listener := range gw.Spec.Listeners {
		if !statusSupportsHTTPRoutes(gw, listener.Name) {
			continue
		}
		if ref.Port != nil && listener.Port != *ref.Port {
			continue
		}
		hostnames = append(hostnames, GetHTTPHostsForListenerAndRoute(route, listener)...)
	}
	return hostnames
}

func GetHTTPHostsForListenerAndRoute(httpRoute *gwAPIv1.HTTPRoute, listener gwAPIv1.Listener) []string {
	hostnames := sets.New[string]()
	if listener.Hostname == nil {
		for i := range httpRoute.Spec.Hostnames {
			routeHostname := string(httpRoute.Spec.Hostnames[i])
			hostnames.Insert(routeHostname)
		}
		return hostnames.UnsortedList()
	}

	listenerHostname := string(*listener.Hostname)
	for i := range httpRoute.Spec.Hostnames {
		routeHostname := string(httpRoute.Spec.Hostnames[i])
		if intersect(listenerHostname, routeHostname) {
			if instersecFromRouteWildcard(listenerHostname, routeHostname) {
				hostnames.Insert(listenerHostname)
			} else {
				hostnames.Insert(routeHostname)
			}
		}
	}

	return hostnames.UnsortedList()
}

func intersect(listenerHostname, routeHostname string) bool {
	if strings.EqualFold(listenerHostname, routeHostname) {
		return true
	}

	if instersecFromListenerWildcard(listenerHostname, routeHostname) {
		return true
	}

	if instersecFromRouteWildcard(listenerHostname, routeHostname) {
		return true
	}

	return false
}

func instersecFromListenerWildcard(listenerHostname, routeHostname string) bool {
	if strings.HasPrefix(listenerHostname, "*") {
		return intersectWithWildcard(routeHostname, listenerHostname)
	}
	return false
}

func instersecFromRouteWildcard(listenerHostname, routeHostname string) bool {
	if strings.HasPrefix(routeHostname, "*") {
		return intersectWithWildcard(listenerHostname, routeHostname)
	}
	return false
}

func intersectWithWildcard(hostname, wildcardHostname string) bool {
	if !strings.HasSuffix(hostname, strings.TrimPrefix(wildcardHostname, "*")) {
		return false
	}

	wildcardMatch := strings.TrimSuffix(hostname, strings.TrimPrefix(wildcardHostname, "*"))
	return len(wildcardMatch) > 0
}

func IsGrantedReference(ctx context.Context, from client.Object, to gwAPIv1.ObjectReference) (bool, error) {
	grantNs := GetRefNs(from, NsPtrToStr(to.Namespace))

	if from.GetNamespace() == grantNs {
		return true, nil
	}

	grantList := &gwAPIv1.ReferenceGrantList{}
	opts := &client.ListOptions{Namespace: grantNs}
	if err := GetClient().List(ctx, grantList, opts); err != nil {
		return false, err
	}
	for _, grant := range grantList.Items {
		if hasGrantedFrom(from, grant) && hasGrantedTo(to, grant) {
			return true, nil
		}
	}
	return false, nil
}

func hasGrantedTo(to gwAPIv1.ObjectReference, grant gwAPIv1.ReferenceGrant) bool {
	for _, grantTo := range grant.Spec.To {
		if isGrantedTo(to, grantTo) {
			return true
		}
	}
	return false
}

func isGrantedTo(to gwAPIv1.ObjectReference, grantTo gwAPIv1.ReferenceGrantTo) bool {
	switch {
	case grantTo.Name != nil && to.Name != *grantTo.Name:
		return false
	case to.Kind != grantTo.Kind:
		return false
	case to.Group != grantTo.Group:
		return false
	default:
		return true
	}
}

func hasGrantedFrom(from client.Object, grant gwAPIv1.ReferenceGrant) bool {
	for _, grantFrom := range grant.Spec.From {
		if isGrantedFrom(from, grantFrom) {
			return true
		}
	}
	return false
}

func isGrantedFrom(from client.Object, grantFrom gwAPIv1.ReferenceGrantFrom) bool {
	switch {
	case from.GetNamespace() != string(grantFrom.Namespace):
		return false
	case from.GetObjectKind().GroupVersionKind().Group != string(grantFrom.Group):
		return false
	case from.GetObjectKind().GroupVersionKind().Kind != string(grantFrom.Kind):
		return false
	default:
		return true
	}
}

func NsPtrToStr(ns *gwAPIv1.Namespace) string {
	if ns == nil {
		return ""
	}
	return string(*ns)
}

func GetRefNs(referer client.Object, ns string) string {
	if len(ns) > 0 {
		return ns
	}
	return referer.GetNamespace()
}

// ReferencedListeners returns the listeners of gw's spec that ref designates, by section name and by
// port when it sets them, and that pass filter.
func ReferencedListeners(
	gw *gwAPIv1.Gateway,
	ref gwAPIv1.ParentReference,
	filter func(gwAPIv1.Listener) bool,
) []gwAPIv1.Listener {
	var listeners []gwAPIv1.Listener
	for _, listener := range gw.Spec.Listeners {
		if ref.SectionName != nil && *ref.SectionName != listener.Name {
			continue
		}
		if ref.Port != nil && *ref.Port != listener.Port {
			continue
		}
		if filter(listener) {
			listeners = append(listeners, listener)
		}
	}
	return listeners
}

// AdmittingListeners returns the ReferencedListeners whose allowedRoutes admit the route's namespace.
func AdmittingListeners(
	ctx context.Context,
	gw *gwAPIv1.Gateway,
	ref gwAPIv1.ParentReference,
	route client.Object,
	filter func(gwAPIv1.Listener) bool,
) ([]gwAPIv1.Listener, error) {
	var listeners []gwAPIv1.Listener
	for _, listener := range ReferencedListeners(gw, ref, filter) {
		if admits, err := admitsRouteNamespace(ctx, gw, listener, ref, route); err != nil {
			return nil, err
		} else if admits {
			listeners = append(listeners, listener)
		}
	}
	return listeners, nil
}

func admitsRouteNamespace(
	ctx context.Context,
	gw *gwAPIv1.Gateway,
	listener gwAPIv1.Listener,
	ref gwAPIv1.ParentReference,
	route client.Object,
) (bool, error) {
	from := gwAPIv1.NamespacesFromSame
	var selector *metaV1.LabelSelector
	if allowed := listener.AllowedRoutes; allowed != nil && allowed.Namespaces != nil {
		if allowed.Namespaces.From != nil {
			from = *allowed.Namespaces.From
		}
		selector = allowed.Namespaces.Selector
	}
	switch from {
	case gwAPIv1.NamespacesFromAll:
		return true, nil
	case gwAPIv1.NamespacesFromSame:
		return ref.Namespace == nil || string(*ref.Namespace) == route.GetNamespace(), nil
	case gwAPIv1.NamespacesFromSelector:
		if selector == nil {
			return false, nil
		}
		sel, err := metaV1.LabelSelectorAsSelector(selector)
		if err != nil {
			log.FromContext(ctx).Error(
				err, "Invalid allowedRoutes namespace selector, the listener admits no namespace",
				"gateway", client.ObjectKeyFromObject(gw), "listener", listener.Name,
			)
			return false, nil
		}
		ns, err := resolveNS(ctx, route.GetNamespace())
		if err != nil {
			return false, err
		}
		return sel.Matches(labels.Set(ns.Labels)), nil
	default:
		return false, nil
	}
}

func resolveNS(ctx context.Context, name string) (*coreV1.Namespace, error) {
	ns := &coreV1.Namespace{}
	err := GetClient().Get(ctx, client.ObjectKey{Name: name}, ns)
	if err != nil {
		return nil, err
	}
	return ns, nil
}

// IsResolvedBackend checks if a backend reference can be resolved to an existing Service.
func IsResolvedBackend(
	ctx context.Context,
	route *gwAPIv1.HTTPRoute,
	ref gwAPIv1.HTTPBackendRef,
) (bool, error) {
	ns := ref.Namespace
	if ns == nil {
		gwNs := gwAPIv1.Namespace(route.Namespace)
		ns = &gwNs
	}

	key := client.ObjectKey{Namespace: string(*ns), Name: string(ref.Name)}
	service := &coreV1.Service{}

	if err := GetClient().Get(ctx, key, service); client.IgnoreNotFound(err) != nil {
		return false, err
	} else if kErrors.IsNotFound(err) {
		return false, nil
	}

	return true, nil
}

// HasUnresolvedBackend checks if a route has any unresolved backend references.
func HasUnresolvedBackend(ctx context.Context, route *gwAPIv1.HTTPRoute) (bool, error) {
	for _, rule := range route.Spec.Rules {
		for _, ref := range rule.BackendRefs {
			if resolved, err := IsResolvedBackend(ctx, route, ref); err != nil {
				return false, err
			} else if !resolved {
				return true, nil
			}
		}
	}
	return false, nil
}

// HasInvalidBackendKinds checks if a route has any backend references with invalid kinds.
func HasInvalidBackendKinds(route *gwAPIv1.HTTPRoute) bool {
	for _, rule := range route.Spec.Rules {
		for _, ref := range rule.BackendRefs {
			if !IsServiceKind(ref.BackendRef.BackendObjectReference) {
				return true
			}
		}
	}
	return false
}
