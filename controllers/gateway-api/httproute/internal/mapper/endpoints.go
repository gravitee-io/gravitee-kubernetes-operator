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

package mapper

import (
	"context"
	"fmt"
	"strings"
	"time"

	v4 "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/v4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/utils"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/el"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	coreV1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

var (
	serviceURIPattern           = "http://%s.%s.svc.cluster.local:%d%s"
	discardURI                  = "http://not.a.service.cluster.local"
	defaultEndpointWeight int32 = 1

	appProtocolH2C = "kubernetes.io/h2c"
	appProtocolWS  = "kubernetes.io/ws"
)

func buildEndpointGroupsWithPrefix(ctx context.Context, route *gwAPIv1.HTTPRoute, prefix string) ([]*v4.EndpointGroup, error) {
	groups := []*v4.EndpointGroup{}
	for ruleIndex, rule := range route.Spec.Rules {
		for matchIndex, match := range rule.Matches {
			epg, err := buildEndpointGroup(
				ctx,
				route,
				rule,
				ruleIndex,
				match,
				matchIndex,
				prefix,
			)
			if err != nil {
				return nil, err
			}
			groups = append(groups, epg)
		}
	}
	return groups, nil
}

func buildEndpointGroup(
	ctx context.Context,
	route *gwAPIv1.HTTPRoute,
	rule gwAPIv1.HTTPRouteRule,
	ruleIndex int,
	match gwAPIv1.HTTPRouteMatch,
	matchIndex int,
	prefix string,
) (*v4.EndpointGroup, error) {
	endpointGroup := v4.NewHttpEndpointGroup(
		buildEndpointGroupName(ruleIndex, matchIndex, prefix),
	)

	backendRefs := getActiveBackendRefs(rule.BackendRefs)
	rewrite := extractURLRewriteFilter(rule.Filters)

	if len(backendRefs) > 1 {
		endpointGroup.LoadBalancer = v4.NewLoadBalancer(v4.WeightedRoundRobin)
	}

	applyBackendTimeout(endpointGroup, rule)

	eps, err := buildEndpoints(ctx, route, match, matchIndex, backendRefs, rewrite)
	if err != nil {
		return nil, err
	}
	endpointGroup.Endpoints = eps
	return endpointGroup, nil
}

func buildEndpointGroupName(ruleIndex, matchIndex int, prefix string) string {
	return fmt.Sprintf("%sendpoints-%d-%d", prefix, ruleIndex, matchIndex)
}

func buildEndpoints(
	ctx context.Context,
	route *gwAPIv1.HTTPRoute,
	match gwAPIv1.HTTPRouteMatch,
	matchIndex int,
	backendRefs []gwAPIv1.HTTPBackendRef,
	rewrite *gwAPIv1.HTTPURLRewriteFilter,
) ([]*v4.Endpoint, error) {
	endpoints := []*v4.Endpoint{}
	if len(backendRefs) == 0 {
		// in case of HTTP redirect, there is no backend ref
		return append(endpoints, buildDummyEndpoint()), nil
	}
	for backendIndex, backendRef := range backendRefs {
		objectRef := gwAPIv1.ObjectReference{
			Name:      backendRef.Name,
			Group:     *backendRef.Group,
			Kind:      *backendRef.Kind,
			Namespace: backendRef.Namespace,
		}
		if granted, err := k8s.IsGrantedReference(ctx, route, objectRef); err != nil {
			return nil, err
		} else if !granted {
			endpoints = append(endpoints, buildDummyEndpoint())
		} else {
			ns := k8s.GetRefNs(route, k8s.NsPtrToStr(backendRef.Namespace))
			ep, err := buildEndpoint(ctx, backendRef, backendIndex, match, matchIndex, ns, rewrite, route)
			if err != nil {
				return nil, err
			}
			if len(backendRefs) > 1 {
				applyBackendRefHeaders(ep, backendRef)
			}
			endpoints = append(endpoints, ep)
		}
	}
	return endpoints, nil
}

func buildDummyEndpoint() *v4.Endpoint {
	ep := newEndpoint(gwAPIv1.HTTPBackendRef{}, 0, 0, discardURI)
	secondary := true
	ep.Secondary = &secondary
	return ep
}

func buildEndpoint(
	ctx context.Context,
	backendRef gwAPIv1.HTTPBackendRef,
	backendIndex int,
	match gwAPIv1.HTTPRouteMatch,
	matchIndex int,
	namespace string,
	rewrite *gwAPIv1.HTTPURLRewriteFilter,
	route *gwAPIv1.HTTPRoute,
) (*v4.Endpoint, error) {
	target := buildEndpointTarget(ctx, match, backendRef, namespace, rewrite)
	ep := newEndpoint(backendRef, backendIndex, matchIndex, target)

	if rewrite != nil && rewrite.Hostname != nil {
		ep.ConfigOverride.Put("headers", []map[string]string{
			{"name": "Host", "value": string(*rewrite.Hostname)},
		})
		httpConfig := utils.NewGenericStringMap()
		httpConfig.Put("propagateClientHost", false)
		ep.ConfigOverride.Put("http", httpConfig)
	}

	if err := applyBackendProtocol(ctx, ep, backendRef, namespace, route); err != nil {
		return nil, err
	}

	return ep, nil
}

func applyBackendRefHeaders(ep *v4.Endpoint, backendRef gwAPIv1.HTTPBackendRef) {
	for _, f := range backendRef.Filters {
		if f.RequestHeaderModifier == nil {
			continue
		}
		mod := f.RequestHeaderModifier
		var headers []map[string]string

		if existing, ok := ep.ConfigOverride.Get("headers").([]map[string]string); ok {
			headers = existing
		}

		for _, h := range mod.Set {
			headers = append(headers, map[string]string{"name": string(h.Name), "value": el.TemplateLiteral(h.Value)})
		}
		for _, h := range mod.Add {
			headers = append(headers, map[string]string{"name": string(h.Name), "value": el.TemplateLiteral(h.Value)})
		}

		if len(headers) > 0 {
			ep.ConfigOverride.Put("headers", headers)
		}
	}
}

func applyBackendProtocol(
	ctx context.Context,
	ep *v4.Endpoint,
	backendRef gwAPIv1.HTTPBackendRef,
	namespace string,
	route *gwAPIv1.HTTPRoute,
) error {
	if !k8s.IsServiceKind(backendRef.BackendObjectReference) || backendRef.Port == nil {
		return nil
	}

	svc := &coreV1.Service{}
	key := client.ObjectKey{Namespace: namespace, Name: string(backendRef.Name)}
	if err := k8s.GetClient().Get(ctx, key, svc); err != nil {
		return nil
	}

	servicePort := int32(*backendRef.Port)
	for _, p := range svc.Spec.Ports {
		if p.Port != servicePort {
			continue
		}

		tlsCfg := lookupBackendTLSPolicy(ctx, string(backendRef.Name), namespace, p.Name)
		if err := applyBackendTLS(ctx, ep, tlsCfg, route); err != nil {
			return err
		}

		if p.AppProtocol == nil {
			return nil
		}
		switch *p.AppProtocol {
		case appProtocolH2C:
			httpConfig := getOrCreateHTTPConfig(ep)
			httpConfig.Put("version", "HTTP_2")
			httpConfig.Put("clearTextUpgrade", false)
		case appProtocolWS:
			httpConfig := getOrCreateHTTPConfig(ep)
			httpConfig.Put("version", "HTTP_1_1")
			ep.ConfigOverride.Put("websocket", true)
		}
		return nil
	}
	return nil
}

func getOrCreateHTTPConfig(ep *v4.Endpoint) *utils.GenericStringMap {
	if existing, ok := ep.ConfigOverride.Get("http").(*utils.GenericStringMap); ok {
		return existing
	}
	httpConfig := utils.NewGenericStringMap()
	httpConfig.Put("propagateClientHost", true)
	ep.ConfigOverride.Put("http", httpConfig)
	return httpConfig
}

func newEndpoint(backendRef gwAPIv1.HTTPBackendRef, backendIndex, matchIndex int, target string) *v4.Endpoint {
	endpoint := v4.NewHttpEndpoint(
		fmt.Sprintf("backend-%d-match-%d", backendIndex, matchIndex),
	)

	endpoint.Weight = backendRef.Weight
	endpoint.Config.Object["target"] = target
	endpoint.Inherit = false

	httpConfig := utils.NewGenericStringMap()
	httpConfig.Put("propagateClientHost", true)
	endpoint.ConfigOverride.Put("http", httpConfig)

	return endpoint
}

func buildEndpointTarget(
	ctx context.Context,
	match gwAPIv1.HTTPRouteMatch,
	backendRef gwAPIv1.HTTPBackendRef,
	namespace string,
	rewrite *gwAPIv1.HTTPURLRewriteFilter,
) string {
	if !k8s.IsServiceKind(backendRef.BackendObjectReference) {
		return discardURI
	}

	port := resolveBackendPort(ctx, backendRef, namespace)

	// When path rewrite is configured, don't include match path in endpoint.
	// The rewritten path comes from dynamic routing.
	path := ""
	if rewrite == nil || rewrite.Path == nil {
		path = getEndpointPath(match)
	}

	return fmt.Sprintf(
		serviceURIPattern,
		backendRef.Name,
		namespace,
		port,
		path,
	)
}

// resolveBackendPort returns the port to use for the backend connection.
// For headless services, it returns the targetPort since there's no kube-proxy translation.
// For regular ClusterIP services, it returns the service port.
func resolveBackendPort(ctx context.Context, backendRef gwAPIv1.HTTPBackendRef, namespace string) int32 {
	servicePort := *backendRef.Port

	svc := &coreV1.Service{}
	key := client.ObjectKey{Namespace: namespace, Name: string(backendRef.Name)}
	if err := k8s.GetClient().Get(ctx, key, svc); err != nil {
		return servicePort
	}

	if !k8s.IsHeadlessService(svc) {
		return servicePort
	}

	// For headless services, find the targetPort
	for _, p := range svc.Spec.Ports {
		if p.Port == servicePort {
			targetPort := p.TargetPort.IntValue()
			if targetPort > 0 && targetPort <= 65535 {
				return int32(targetPort)
			}
			return p.Port
		}
	}

	return servicePort
}

func getEndpointPath(match gwAPIv1.HTTPRouteMatch) string {
	if match.Path == nil {
		return ""
	}
	return strings.TrimSuffix(*match.Path.Value, "/")
}

func applyBackendTimeout(group *v4.EndpointGroup, rule gwAPIv1.HTTPRouteRule) {
	if rule.Timeouts == nil || rule.Timeouts.BackendRequest == nil {
		return
	}

	duration, err := time.ParseDuration(string(*rule.Timeouts.BackendRequest))
	if err != nil {
		return
	}

	if group.SharedConfig == nil {
		group.SharedConfig = utils.NewGenericStringMap()
	}
	httpConfig := utils.NewGenericStringMap()
	if duration == 0 {
		httpConfig.Put("readTimeout", 0)
	} else {
		httpConfig.Put("readTimeout", duration.Milliseconds())
	}
	group.SharedConfig.Put("http", httpConfig)
}

// If several backends are provided, skip backends with a weight defined to 0.
// See https://gateway-api.sigs.k8s.io/guides/traffic-splitting
func getActiveBackendRefs(refs []gwAPIv1.HTTPBackendRef) []gwAPIv1.HTTPBackendRef {
	if len(refs) == 1 {
		return refs
	}
	activeRefs := []gwAPIv1.HTTPBackendRef{}
	for _, ref := range refs {
		if ref.Weight == nil {
			ref.Weight = &defaultEndpointWeight
		}
		if *ref.Weight > 0 {
			activeRefs = append(activeRefs, ref)
		}
	}
	return activeRefs
}
