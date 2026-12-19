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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	goerrors "errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/gateway"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/gateway-api/httproute/internal/mapper"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/uuid"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/util/retry"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

const (
	configMapPrefix     = "httproute-"
	gatewayConfigMapPfx = "gw-route-"
	gatewayAPIPfx       = k8s.MergedAPIPrefix
	maxK8sNameLength    = 253
	hashSuffixLength    = 8
	definitionKey       = "definition"
	apiDefVersionKey    = "apiDefinitionVersion"
	apiDefVersionValue  = "4.0.0"
	orgKey              = "organizationId"
	envKey              = "environmentId"
	defaultOrgID        = "DEFAULT"
	defaultEnvID        = "DEFAULT"
	managedByKey        = "managed-by"
	gioTypeKey          = "gio-type"
	gatewayOwnerKey     = k8s.GatewayOwnerLabel
	routeLabelPrefix    = "httproute.gravitee.io/"
)

// ---------------------------------------------------------------------------
// Program creates one ApiV4Definition CR per HTTPRoute (default path).
// ---------------------------------------------------------------------------

func Program(ctx context.Context, route *gwAPIv1.HTTPRoute) error {
	api, err := mapper.Map(ctx, route)
	if err != nil {
		return err
	}
	return retry.RetryOnConflict(retry.DefaultBackoff, func() error {
		if err := k8s.GetClient().Get(ctx, client.ObjectKeyFromObject(api), api); client.IgnoreNotFound(err) != nil {
			return err
		}

		return k8s.CreateOrUpdate(ctx, api, func() error {
			api.SetOwnerReferences(getOwnerReferences(route))
			if api.Labels == nil {
				api.Labels = make(map[string]string)
			}
			for k, v := range routeLabels(route) {
				api.Labels[k] = v
			}
			spec, err := mapper.MapSpec(ctx, route)
			if err != nil {
				return err
			}
			api.Spec = spec
			return nil
		})
	})
}

// ---------------------------------------------------------------------------
// ProgramConfigMap creates one ConfigMap per HTTPRoute (skipAPIDefinition
// without matchAcrossRoutes). This is the original per-route behaviour that
// preserves backward-compatible naming and API IDs.
// ---------------------------------------------------------------------------

func ProgramConfigMap(ctx context.Context, route *gwAPIv1.HTTPRoute) error {
	api, err := mapper.Map(ctx, route)
	if err != nil {
		return err
	}

	api.Spec.ID = uuid.FromStrings(string(route.UID))
	api.Spec.CrossID = uuid.FromStrings(route.Namespace, route.Name)

	if api.Spec.Plans != nil {
		for key, plan := range *api.Spec.Plans {
			plan.ID = uuid.FromStrings(api.Spec.ID, key)
		}
	}

	gwDef := api.Spec.Api.ToGatewayDefinition()
	jsonSpec, err := json.Marshal(gwDef)
	if err != nil {
		return err
	}

	cmLabels := map[string]string{
		managedByKey: core.CRDGroup,
		gioTypeKey:   core.CRDApiDefinitionResource + "." + core.CRDGroup,
	}
	for k, v := range routeLabels(route) {
		cmLabels[k] = v
	}

	cm := &v1.ConfigMap{
		ObjectMeta: metaV1.ObjectMeta{
			Name:            buildConfigMapName(route),
			Namespace:       route.Namespace,
			OwnerReferences: getOwnerReferences(route),
			Labels:          cmLabels,
		},
		Data: map[string]string{
			definitionKey:    string(jsonSpec),
			apiDefVersionKey: apiDefVersionValue,
			orgKey:           defaultOrgID,
			envKey:           defaultEnvID,
		},
	}

	return retry.RetryOnConflict(retry.DefaultBackoff, func() error {
		existing := &v1.ConfigMap{}
		err := k8s.GetClient().Get(ctx, client.ObjectKeyFromObject(cm), existing)
		if errors.IsNotFound(err) {
			return k8s.GetClient().Create(ctx, cm)
		}
		if err != nil {
			return err
		}
		if !k8s.OwnsConfigMap(existing, isRouteOwner(route)) {
			return fmt.Errorf("%w: [%s/%s]", ErrConfigMapNotManaged, existing.Namespace, existing.Name)
		}
		existing.Labels = cm.Labels
		existing.Data = cm.Data
		existing.SetOwnerReferences(cm.GetOwnerReferences())
		return k8s.GetClient().Update(ctx, existing)
	})
}

// ---------------------------------------------------------------------------
// ProgramMergedConfigMaps merges HTTPRoutes with overlapping context paths
// into a single ConfigMap per group (skipAPIDefinition + matchAcrossRoutes).
// ---------------------------------------------------------------------------

func ProgramMergedConfigMaps(ctx context.Context, route *gwAPIv1.HTTPRoute) error {
	var notReady error
	for _, gw := range resolveParentGateways(ctx, route) {
		err := programGatewayMergedConfigMaps(ctx, gw, route)
		if goerrors.Is(err, k8s.ErrGatewayNotReady) {
			// The other Gateways of the route do not wait for this one.
			notReady = err
			continue
		}
		if err != nil {
			return err
		}
	}

	return notReady
}

func programGatewayMergedConfigMaps(ctx context.Context, gw *gwAPIv1.Gateway, current *gwAPIv1.HTTPRoute) error {
	ctx = mapper.WithTargetGateway(ctx, gw)

	allRoutes, err := listRoutesForGateway(ctx, gw, current)
	if err != nil {
		return err
	}

	if len(allRoutes) == 0 {
		return deleteAllMergedConfigMaps(ctx, gw)
	}

	mapped, err := mapAllRoutes(ctx, allRoutes)
	if err != nil {
		return err
	}
	ready, held, err := holdGroups(ctx, gw, groupByOverlappingPaths(mapped), current, buildGroupConfigMapName, &v1.ConfigMap{})
	if err != nil {
		return err
	}

	ctx = mapper.IgnoringRollouts(ctx)
	activeNames := held.names
	for _, group := range ready {
		cmName, err := programGroupConfigMap(ctx, gw, group)
		if err != nil {
			return err
		}
		activeNames[cmName] = true
	}

	if !held.incomplete {
		if err := cleanupStaleMergedConfigMaps(ctx, gw, activeNames); err != nil {
			return err
		}
	}
	return held.notReady
}

func programGroupConfigMap(ctx context.Context, gw *gwAPIv1.Gateway, group []mappedRoute) (string, error) {
	merged, err := mergeGroupSpecs(ctx, gw, group)
	if err != nil {
		return "", err
	}

	groupKey := buildGroupKey(group)
	merged.ID = uuid.FromStrings(string(gw.UID), groupKey)
	merged.CrossID = uuid.FromStrings(gw.Namespace, gw.Name, groupKey)
	populatePlanIDs(&merged)
	ownerRefs := buildGroupOwnerRefs(group, gw.Namespace)

	gwDef := merged.Api.ToGatewayDefinition()
	jsonSpec, err := json.Marshal(gwDef)
	if err != nil {
		return "", err
	}

	cmName := buildGroupConfigMapName(gw, groupKey)
	cmLabels := map[string]string{
		managedByKey:    core.CRDGroup,
		gioTypeKey:      core.CRDApiDefinitionResource + "." + core.CRDGroup,
		gatewayOwnerKey: gatewayHash(gw),
	}
	for k, v := range groupRouteLabels(group) {
		cmLabels[k] = v
	}

	cm := &v1.ConfigMap{
		ObjectMeta: metaV1.ObjectMeta{
			Name:            cmName,
			Namespace:       gw.Namespace,
			OwnerReferences: ownerRefs,
			Labels:          cmLabels,
		},
		Data: map[string]string{
			definitionKey:    string(jsonSpec),
			apiDefVersionKey: apiDefVersionValue,
			orgKey:           defaultOrgID,
			envKey:           defaultEnvID,
		},
	}

	// Routes sharing a group share this config map, so concurrent reconciles can race to
	// create it. The client reads from a cache, so the loser of that race sees a stale not
	// found and its create fails with already exists. Retrying re-reads and updates instead.
	err = retry.OnError(
		retry.DefaultBackoff,
		func(err error) bool { return errors.IsConflict(err) || errors.IsAlreadyExists(err) },
		func() error {
			existing := &v1.ConfigMap{}
			getErr := k8s.GetClient().Get(ctx, client.ObjectKeyFromObject(cm), existing)
			if errors.IsNotFound(getErr) {
				return k8s.GetClient().Create(ctx, cm)
			}
			if getErr != nil {
				return getErr
			}
			if !ownsMergedConfigMap(existing, gw) {
				return fmt.Errorf("%w: [%s/%s]", ErrConfigMapNotManaged, existing.Namespace, existing.Name)
			}
			existing.Labels = cm.Labels
			existing.Data = cm.Data
			existing.SetOwnerReferences(cm.GetOwnerReferences())
			return k8s.GetClient().Update(ctx, existing)
		},
	)
	if err != nil {
		return "", err
	}

	return cmName, nil
}

// ---------------------------------------------------------------------------
// ProgramMergedAPIs merges HTTPRoutes with overlapping context paths into a
// single ApiV4Definition CR per group (matchAcrossRoutes without
// skipAPIDefinition).
// ---------------------------------------------------------------------------

func ProgramMergedAPIs(ctx context.Context, route *gwAPIv1.HTTPRoute) error {
	var notReady error
	for _, gw := range resolveParentGateways(ctx, route) {
		err := programGatewayMergedAPIs(ctx, gw, route)
		if goerrors.Is(err, k8s.ErrGatewayNotReady) {
			// The other Gateways of the route do not wait for this one.
			notReady = err
			continue
		}
		if err != nil {
			return err
		}
	}

	return notReady
}

func programGatewayMergedAPIs(ctx context.Context, gw *gwAPIv1.Gateway, current *gwAPIv1.HTTPRoute) error {
	ctx = mapper.WithTargetGateway(ctx, gw)

	allRoutes, err := listRoutesForGateway(ctx, gw, current)
	if err != nil {
		return err
	}

	if len(allRoutes) == 0 {
		return deleteAllMergedAPIs(ctx, gw)
	}

	mapped, err := mapAllRoutes(ctx, allRoutes)
	if err != nil {
		return err
	}
	ready, held, err := holdGroups(ctx, gw, groupByOverlappingPaths(mapped), current, buildGroupAPIName, &v1alpha1.ApiV4Definition{})
	if err != nil {
		return err
	}

	ctx = mapper.IgnoringRollouts(ctx)
	activeNames := held.names
	for _, group := range ready {
		apiName, err := programGroupAPI(ctx, gw, group)
		if err != nil {
			return err
		}
		activeNames[apiName] = true
	}

	if !held.incomplete {
		if err := cleanupStaleMergedAPIs(ctx, gw, activeNames); err != nil {
			return err
		}
	}
	return held.notReady
}

func programGroupAPI(ctx context.Context, gw *gwAPIv1.Gateway, group []mappedRoute) (string, error) {
	merged, err := mergeGroupSpecs(ctx, gw, group)
	if err != nil {
		return "", err
	}

	groupKey := buildGroupKey(group)
	merged.ID = uuid.FromStrings(string(gw.UID), groupKey)
	merged.CrossID = uuid.FromStrings(gw.Namespace, gw.Name, groupKey)
	populatePlanIDs(&merged)

	apiName := buildGroupAPIName(gw, groupKey)
	ownerRefs := buildGroupOwnerRefs(group, gw.Namespace)
	newHash := merged.Hash()

	api := &v1alpha1.ApiV4Definition{}
	api.Name = apiName
	api.Namespace = gw.Namespace

	err = retry.RetryOnConflict(retry.DefaultBackoff, func() error {
		if err := k8s.GetClient().Get(ctx, client.ObjectKeyFromObject(api), api); client.IgnoreNotFound(err) != nil {
			return err
		}

		return k8s.CreateOrUpdate(ctx, api, func() error {
			api.SetOwnerReferences(ownerRefs)
			if api.Labels == nil {
				api.Labels = make(map[string]string)
			}
			api.Labels[managedByKey] = core.CRDGroup
			api.Labels[gatewayOwnerKey] = gatewayHash(gw)
			for k, v := range groupRouteLabels(group) {
				api.Labels[k] = v
			}

			if api.Annotations != nil && api.Annotations[core.LastSpecHashAnnotation] == newHash {
				return nil
			}
			api.Spec = merged
			return nil
		})
	})
	if err != nil {
		return "", err
	}

	return apiName, nil
}

// mergeGroupSpecs merges the specs of group for gw. The merged spec has the tag of gw only: each other
// Gateway of a route has a merged output of its own, with the routes it accepts.
func mergeGroupSpecs(
	ctx context.Context, gw *gwAPIv1.Gateway, group []mappedRoute,
) (v1alpha1.ApiV4DefinitionSpec, error) {
	specs := make([]v1alpha1.ApiV4DefinitionSpec, len(group))
	for i, mr := range group {
		if len(group) == 1 {
			spec, err := mapper.MapSpec(ctx, mr.route)
			if err != nil {
				return v1alpha1.ApiV4DefinitionSpec{}, err
			}
			specs[i] = spec
		} else {
			specs[i] = mr.spec
		}
	}
	merged := mapper.MergeSpecs(specs)
	merged.Tags = []string{k8s.BuildTag(gw.Namespace, gw.Name)}
	return merged, nil
}

func populatePlanIDs(spec *v1alpha1.ApiV4DefinitionSpec) {
	if spec.Plans != nil {
		for key, plan := range *spec.Plans {
			plan.ID = uuid.FromStrings(spec.ID, key)
		}
	}
}

func buildGroupOwnerRefs(group []mappedRoute, gwNamespace string) []metaV1.OwnerReference {
	var refs []metaV1.OwnerReference
	for _, mr := range group {
		if mr.route.Namespace == gwNamespace {
			refs = append(refs, metaV1.OwnerReference{
				Kind:       "HTTPRoute",
				APIVersion: gwAPIv1.GroupVersion.String(),
				Name:       mr.route.GetName(),
				UID:        mr.route.GetUID(),
			})
		}
	}
	return refs
}

func buildGroupAPIName(gw *gwAPIv1.Gateway, groupKey string) string {
	gwH := gatewayHash(gw)
	grpH := sha256.Sum256([]byte(groupKey))
	grpSuffix := hex.EncodeToString(grpH[:])[:hashSuffixLength]
	return fmt.Sprintf("%s%s-%s", gatewayAPIPfx, gwH, grpSuffix)
}

func deleteAllMergedAPIs(ctx context.Context, gw *gwAPIv1.Gateway) error {
	return cleanupStaleMergedAPIs(ctx, gw, nil)
}

func cleanupStaleMergedAPIs(ctx context.Context, gw *gwAPIv1.Gateway, activeNames map[string]bool) error {
	apiList := &v1alpha1.ApiV4DefinitionList{}
	labelSelector := labels.SelectorFromSet(map[string]string{
		managedByKey:    core.CRDGroup,
		gatewayOwnerKey: gatewayHash(gw),
	})
	if err := k8s.GetClient().List(ctx, apiList,
		&client.ListOptions{
			Namespace:     gw.Namespace,
			LabelSelector: labelSelector,
		},
	); err != nil {
		return err
	}

	for i := range apiList.Items {
		api := &apiList.Items[i]
		if activeNames != nil && activeNames[api.Name] {
			continue
		}
		if err := k8s.GetClient().Delete(ctx, api); client.IgnoreNotFound(err) != nil {
			return err
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Shared helpers
// ---------------------------------------------------------------------------

type mappedRoute struct {
	route *gwAPIv1.HTTPRoute
	spec  v1alpha1.ApiV4DefinitionSpec
	// notReady is set while gateway pods run without the client certificate the route needs.
	notReady error
}

// heldGroups are the groups left as they are until the gateway pods are ready for them.
type heldGroups struct {
	// names of the objects the held groups have or will have.
	names map[string]bool
	// incomplete tells that a held group has no object yet: the objects its routes come from must stay.
	incomplete bool
	// notReady is set when the route being reconciled is in a held group, and must be requeued.
	notReady error
}

// holdGroups sets apart the groups whose gateway pods are not ready. A held group never prevents the
// other groups of the Gateway from being programmed. When the Gateway does not list the current route,
// deleted or refused, a group is held only if its object exists, so without that route: the others must
// be written, or the Gateway would keep serving it.
func holdGroups(
	ctx context.Context,
	gw *gwAPIv1.Gateway,
	groups [][]mappedRoute,
	current *gwAPIv1.HTTPRoute,
	nameOf func(*gwAPIv1.Gateway, string) string,
	obj client.Object,
) ([][]mappedRoute, heldGroups, error) {
	held := heldGroups{names: make(map[string]bool)}
	ready := make([][]mappedRoute, 0, len(groups))
	isCurrent := func(mr mappedRoute) bool {
		return current != nil && client.ObjectKeyFromObject(mr.route) == client.ObjectKeyFromObject(current)
	}
	listsCurrent := slices.ContainsFunc(groups, func(group []mappedRoute) bool {
		return slices.ContainsFunc(group, isCurrent)
	})
	for _, group := range groups {
		var notReady error
		for _, mr := range group {
			if mr.notReady != nil {
				notReady = mr.notReady
			}
		}
		if notReady == nil {
			ready = append(ready, group)
			continue
		}

		name := nameOf(gw, buildGroupKey(group))
		err := k8s.GetClient().Get(ctx, client.ObjectKey{Namespace: gw.Namespace, Name: name}, obj)
		if client.IgnoreNotFound(err) != nil {
			return nil, held, err
		}
		exists := err == nil
		if !exists && !listsCurrent {
			ready = append(ready, group)
			continue
		}
		held.names[name] = true
		held.incomplete = held.incomplete || !exists
		if slices.ContainsFunc(group, isCurrent) {
			held.notReady = notReady
		}
	}
	return ready, held, nil
}

// resolveParentGateways returns the parent Gateways of route, those that refuse it included: their merged
// output may still hold a route they accepted before.
func resolveParentGateways(ctx context.Context, route *gwAPIv1.HTTPRoute) []*gwAPIv1.Gateway {
	seen := make(map[string]bool)
	var gateways []*gwAPIv1.Gateway

	for _, ref := range route.Spec.ParentRefs {
		if !k8s.IsGatewayKind(ref) {
			continue
		}
		gw, err := k8s.ResolveGateway(ctx, route.ObjectMeta, ref)
		if err != nil {
			continue
		}
		key := gw.Namespace + "/" + gw.Name
		if !seen[key] {
			seen[key] = true
			gateways = append(gateways, gw)
		}
	}

	return gateways
}

func findParentStatus(route *gwAPIv1.HTTPRoute, ref gwAPIv1.ParentReference) *gwAPIv1.RouteParentStatus {
	refNS := route.Namespace
	if ref.Namespace != nil {
		refNS = string(*ref.Namespace)
	}
	for i := range route.Status.Parents {
		p := &route.Status.Parents[i]
		pNS := route.Namespace
		if p.ParentRef.Namespace != nil {
			pNS = string(*p.ParentRef.Namespace)
		}
		if p.ParentRef.Name == ref.Name && pNS == refNS &&
			ptr.Equal(p.ParentRef.SectionName, ref.SectionName) && ptr.Equal(p.ParentRef.Port, ref.Port) {
			return p
		}
	}
	return nil
}

func mapAllRoutes(ctx context.Context, allRoutes []gwAPIv1.HTTPRoute) ([]mappedRoute, error) {
	sort.Slice(allRoutes, func(i, j int) bool {
		return allRoutes[i].Name < allRoutes[j].Name
	})

	mapped := make([]mappedRoute, 0, len(allRoutes))
	for i := range allRoutes {
		r := &allRoutes[i]
		prefix := r.Name + "-"
		spec, err := mapper.MapSpecWithPrefix(ctx, r, prefix)
		var notReady error
		if goerrors.Is(err, k8s.ErrGatewayNotReady) {
			notReady = err
			spec, err = mapper.MapSpecWithPrefix(mapper.IgnoringRollouts(ctx), r, prefix)
		}
		if err != nil {
			return nil, err
		}
		mapped = append(mapped, mappedRoute{route: r, spec: spec, notReady: notReady})
	}
	return mapped, nil
}

func groupByOverlappingPaths(mapped []mappedRoute) [][]mappedRoute {
	n := len(mapped)
	if n == 0 {
		return nil
	}

	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}

	var find = func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}

	union := func(i, j int) {
		ri, rj := find(i), find(j)
		if ri != rj {
			parent[ri] = rj
		}
	}

	pathOwners := make(map[string][]int)
	for i, mr := range mapped {
		for _, p := range mr.spec.GetContextPaths() {
			pathOwners[p] = append(pathOwners[p], i)
		}
	}

	for _, indices := range pathOwners {
		for j := 1; j < len(indices); j++ {
			union(indices[0], indices[j])
		}
	}

	groupMap := make(map[int][]mappedRoute)
	for i, mr := range mapped {
		root := find(i)
		groupMap[root] = append(groupMap[root], mr)
	}

	groups := make([][]mappedRoute, 0, len(groupMap))
	for _, g := range groupMap {
		groups = append(groups, g)
	}

	return groups
}

func buildGroupKey(group []mappedRoute) string {
	names := make([]string, len(group))
	for i, mr := range group {
		names[i] = mr.route.Name
	}
	sort.Strings(names)
	return strings.Join(names, "+")
}

func gatewayHash(gw *gwAPIv1.Gateway) string {
	h := sha256.Sum256([]byte(gw.Namespace + "/" + gw.Name))
	return hex.EncodeToString(h[:])[:hashSuffixLength]
}

func buildGroupConfigMapName(gw *gwAPIv1.Gateway, groupKey string) string {
	gwH := gatewayHash(gw)
	grpH := sha256.Sum256([]byte(groupKey))
	grpSuffix := hex.EncodeToString(grpH[:])[:hashSuffixLength]
	return fmt.Sprintf("%s%s-%s", gatewayConfigMapPfx, gwH, grpSuffix)
}

// listRoutesForGateway lists the routes gw accepts. The status of the route being reconciled is written
// after it is programmed, so current replaces the copy read from the cache. A route with no status yet is
// left out, its own reconcile adds it.
func listRoutesForGateway(
	ctx context.Context, gw *gwAPIv1.Gateway, current *gwAPIv1.HTTPRoute,
) ([]gwAPIv1.HTTPRoute, error) {
	list := &gwAPIv1.HTTPRouteList{}
	if err := k8s.GetClient().List(ctx, list); err != nil {
		return nil, err
	}

	var attached []gwAPIv1.HTTPRoute
	for i := range list.Items {
		route := &list.Items[i]
		if !route.DeletionTimestamp.IsZero() {
			continue
		}
		if current != nil && client.ObjectKeyFromObject(route) == client.ObjectKeyFromObject(current) {
			route = current
		}
		if isAcceptedByGateway(route, gw) {
			attached = append(attached, *route)
		}
	}
	return attached, nil
}

// isAcceptedByGateway reports whether a parent ref of route that designates gw is accepted. The stored status
// of a route not reconciled yet can still accept a listener that gw no longer has.
func isAcceptedByGateway(route *gwAPIv1.HTTPRoute, gw *gwAPIv1.Gateway) bool {
	for _, ref := range route.Spec.ParentRefs {
		if !k8s.ReferencesGateway(route, []gwAPIv1.ParentReference{ref}, gw) {
			continue
		}
		if len(k8s.ReferencedListeners(gw, ref, k8s.IsHTTPListener)) == 0 {
			continue
		}
		if status := findParentStatus(route, ref); status != nil && k8s.IsAccepted(gateway.WrapRouteParentStatus(status)) {
			return true
		}
	}
	return false
}

func deleteAllMergedConfigMaps(ctx context.Context, gw *gwAPIv1.Gateway) error {
	return cleanupStaleMergedConfigMaps(ctx, gw, nil)
}

func cleanupStaleMergedConfigMaps(ctx context.Context, gw *gwAPIv1.Gateway, activeNames map[string]bool) error {
	cmList := &v1.ConfigMapList{}
	labelSelector := labels.SelectorFromSet(map[string]string{
		managedByKey:    core.CRDGroup,
		gioTypeKey:      core.CRDApiDefinitionResource + "." + core.CRDGroup,
		gatewayOwnerKey: gatewayHash(gw),
	})
	if err := k8s.GetClient().List(ctx, cmList,
		&client.ListOptions{
			Namespace:     gw.Namespace,
			LabelSelector: labelSelector,
		},
	); err != nil {
		return err
	}

	for i := range cmList.Items {
		cm := &cmList.Items[i]
		if activeNames != nil && activeNames[cm.Name] {
			continue
		}
		if err := k8s.GetClient().Delete(ctx, cm); client.IgnoreNotFound(err) != nil {
			return err
		}
	}
	return nil
}

// ErrConfigMapNotManaged is returned when a ConfigMap of the name the operator writes a route's gateway
// definition to already exists and the operator did not write it. It is left unchanged.
var ErrConfigMapNotManaged = goerrors.New("ConfigMap already exists and is not managed by the operator")

// ownsMergedConfigMap reports whether the operator wrote cm for routes merged on gw. Such a ConfigMap has
// no owner when its routes all live in another namespace than gw: the gateway-owner label, which only
// the operator's merged ConfigMaps carry, then stands for it.
func ownsMergedConfigMap(cm *v1.ConfigMap, gw *gwAPIv1.Gateway) bool {
	if cm.Labels[gatewayOwnerKey] != gatewayHash(gw) {
		return false
	}
	if len(cm.OwnerReferences) > 0 {
		return k8s.OwnsConfigMap(cm, isHTTPRouteOwner)
	}
	return cm.Labels[managedByKey] == core.CRDGroup && cm.Labels[gioTypeKey] != ""
}

func isHTTPRouteOwner(ref metaV1.OwnerReference) bool {
	return ref.Kind == k8s.GwAPIv1HTTPRouteKind && ref.APIVersion == gwAPIv1.GroupVersion.String()
}

func isRouteOwner(route *gwAPIv1.HTTPRoute) func(metaV1.OwnerReference) bool {
	return func(ref metaV1.OwnerReference) bool {
		return isHTTPRouteOwner(ref) && ref.Name == route.Name
	}
}

func buildConfigMapName(route *gwAPIv1.HTTPRoute) string {
	name := configMapPrefix + route.Name
	if len(name) <= maxK8sNameLength {
		return name
	}
	h := sha256.Sum256([]byte(route.Name))
	suffix := hex.EncodeToString(h[:])[:hashSuffixLength]
	truncateAt := maxK8sNameLength - len(configMapPrefix) - 1 - hashSuffixLength
	return fmt.Sprintf("%s%s-%s", configMapPrefix, route.Name[:truncateAt], suffix)
}

func routeLabels(routes ...*gwAPIv1.HTTPRoute) map[string]string {
	rl := make(map[string]string, len(routes))
	for _, r := range routes {
		rl[routeLabelPrefix+r.Name] = r.Namespace
	}
	return rl
}

func groupRouteLabels(group []mappedRoute) map[string]string {
	rl := make(map[string]string, len(group))
	for _, mr := range group {
		rl[routeLabelPrefix+mr.route.Name] = mr.route.Namespace
	}
	return rl
}

// CleanupMergedResources re-programs merged ConfigMaps or APIs for every
// gateway referenced by the given route, effectively removing the route's
// contribution from the merged output. It is intended to be called from the
// deletion handler so that stale merged resources do not linger after a
// route is removed.
func CleanupMergedResources(ctx context.Context, route *gwAPIv1.HTTPRoute) error {
	for _, ref := range route.Spec.ParentRefs {
		if !k8s.IsGatewayKind(ref) {
			continue
		}
		gw, err := k8s.ResolveGateway(ctx, route.ObjectMeta, ref)
		if err != nil {
			continue
		}
		switch {
		case env.Config.GatewayAPISkipAPIDefinition:
			if err := programGatewayMergedConfigMaps(ctx, gw, nil); err != nil {
				return err
			}
		default:
			if err := programGatewayMergedAPIs(ctx, gw, nil); err != nil {
				return err
			}
		}
	}
	return nil
}

func getOwnerReferences(httpRoute *gwAPIv1.HTTPRoute) []metaV1.OwnerReference {
	return []metaV1.OwnerReference{
		{
			Kind:       "HTTPRoute",
			APIVersion: gwAPIv1.GroupVersion.String(),
			Name:       httpRoute.GetName(),
			UID:        httpRoute.GetUID(),
		},
	}
}
