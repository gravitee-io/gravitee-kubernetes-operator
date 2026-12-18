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
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/log"
	appV1 "k8s.io/api/apps/v1"
	autoscalingV2 "k8s.io/api/autoscaling/v2"
	coreV1 "k8s.io/api/core/v1"
	policyV1 "k8s.io/api/policy/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

func WatchGatewayClasses() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(requestsFromGatewayClass)
}

func WatchHTTPRoutes() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(requestsFromHTTPRoute)
}

func WatchKafkaRoutes() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(requestsFromKafkaRoute)
}

func WatchServices() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(requestsFromService)
}

func WatchSecrets() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(requestsFromSecret)
}

func WatchConfigMaps() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(requestsFromConfigMap)
}

func WatchReferenceGrants() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(requestFromReferenceGrant)
}

func WatchHPAs() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(requestsFromHPA)
}

func WatchPDBs() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(requestsFromPDB)
}

func WatchDeployments() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(requestsFromDeployment)
}

func requestsFromGatewayClass(ctx context.Context, obj client.Object) []reconcile.Request {
	gwc, ok := obj.(*gwAPIv1.GatewayClass)
	if !ok {
		return nil
	}
	if !gwc.DeletionTimestamp.IsZero() {
		return nil
	}
	listOpts := &client.ListOptions{
		Namespace: gwc.Namespace,
	}
	list := &gwAPIv1.GatewayList{}
	if err := k8s.GetClient().List(ctx, list, listOpts); err != nil {
		log.Error(ctx, err, "failed to list gateways when watching gateway class")
		return []reconcile.Request{}
	}
	reqs := make([]reconcile.Request, len(list.Items))
	for i := range list.Items {
		gw := list.Items[i]
		if gw.Spec.GatewayClassName == gwAPIv1.ObjectName(gwc.Name) {
			reqs[i] = buildRequest(gw)
		}
	}
	return reqs
}

func requestsFromService(ctx context.Context, obj client.Object) []reconcile.Request {
	svc, ok := obj.(*coreV1.Service)
	if !ok {
		return nil
	}
	if !svc.DeletionTimestamp.IsZero() {
		return nil
	}
	if !k8s.IsGatewayComponent(svc) {
		return nil
	}
	listOpts := &client.ListOptions{
		Namespace: svc.Namespace,
	}
	list := &gwAPIv1.GatewayList{}
	if err := k8s.GetClient().List(ctx, list, listOpts); err != nil {
		log.Error(ctx, err, "failed to list gateways when watching service")
		return []reconcile.Request{}
	}
	reqs := make([]reconcile.Request, len(list.Items))
	for i := range list.Items {
		gw := list.Items[i]
		if k8s.IsGatewayDependent(gateway.WrapGateway(&gw), svc) {
			reqs[i] = buildRequest(gw)
		}
	}
	return reqs
}

func requestsFromHPA(ctx context.Context, obj client.Object) []reconcile.Request {
	hpa, ok := obj.(*autoscalingV2.HorizontalPodAutoscaler)
	if !ok {
		return nil
	}
	if !k8s.IsGatewayComponent(hpa) {
		return nil
	}
	listOpts := &client.ListOptions{
		Namespace: hpa.Namespace,
	}
	list := &gwAPIv1.GatewayList{}
	if err := k8s.GetClient().List(ctx, list, listOpts); err != nil {
		log.Error(ctx, err, "failed to list gateways when watching HPA")
		return []reconcile.Request{}
	}
	var reqs []reconcile.Request
	for i := range list.Items {
		gw := list.Items[i]
		if k8s.IsGatewayDependent(gateway.WrapGateway(&gw), hpa) {
			reqs = append(reqs, buildRequest(gw))
		}
	}
	return reqs
}

func requestsFromPDB(ctx context.Context, obj client.Object) []reconcile.Request {
	pdb, ok := obj.(*policyV1.PodDisruptionBudget)
	if !ok {
		return nil
	}
	if !k8s.IsGatewayComponent(pdb) {
		return nil
	}
	listOpts := &client.ListOptions{
		Namespace: pdb.Namespace,
	}
	list := &gwAPIv1.GatewayList{}
	if err := k8s.GetClient().List(ctx, list, listOpts); err != nil {
		log.Error(ctx, err, "failed to list gateways when watching PDB")
		return []reconcile.Request{}
	}
	var reqs []reconcile.Request
	for i := range list.Items {
		gw := list.Items[i]
		if k8s.IsGatewayDependent(gateway.WrapGateway(&gw), pdb) {
			reqs = append(reqs, buildRequest(gw))
		}
	}
	return reqs
}

func requestsFromDeployment(ctx context.Context, obj client.Object) []reconcile.Request {
	dep, ok := obj.(*appV1.Deployment)
	if !ok {
		return nil
	}
	if !k8s.IsGatewayComponent(dep) {
		return nil
	}
	list := &gwAPIv1.GatewayList{}
	if err := k8s.GetClient().List(ctx, list, &client.ListOptions{Namespace: dep.Namespace}); err != nil {
		log.Error(ctx, err, "failed to list gateways when watching deployment")
		return []reconcile.Request{}
	}
	var reqs []reconcile.Request
	for i := range list.Items {
		gw := list.Items[i]
		if k8s.IsGatewayDependent(gateway.WrapGateway(&gw), dep) {
			reqs = append(reqs, buildRequest(gw))
		}
	}
	return reqs
}

func requestsFromHTTPRoute(ctx context.Context, obj client.Object) []reconcile.Request {
	httpRoute, ok := obj.(*gwAPIv1.HTTPRoute)
	if !ok {
		return nil
	}

	// Optimize: Filter gateways by namespace(s) referenced in parentRefs
	namespaces := getReferencedNamespaces(httpRoute.Namespace, httpRoute.Spec.ParentRefs)

	var reqs []reconcile.Request
	for _, ns := range namespaces {
		listOpts := &client.ListOptions{
			Namespace: ns,
		}
		list := &gwAPIv1.GatewayList{}
		if err := k8s.GetClient().List(ctx, list, listOpts); err != nil {
			log.Error(ctx, err, "failed to list gateways when watching HTTP route")
			continue
		}
		for _, gw := range list.Items {
			for _, ref := range httpRoute.Spec.ParentRefs {
				if isParent(gw, ref) {
					reqs = append(reqs, buildRequest(gw))
				}
			}
		}
	}
	return reqs
}

func requestsFromKafkaRoute(ctx context.Context, obj client.Object) []reconcile.Request {
	kafkaRoute, ok := obj.(*v1alpha1.KafkaRoute)
	if !ok {
		return nil
	}

	// Optimize: Filter gateways by namespace(s) referenced in parentRefs
	namespaces := getReferencedNamespaces(kafkaRoute.Namespace, kafkaRoute.Spec.ParentRefs)

	var reqs []reconcile.Request
	for _, ns := range namespaces {
		listOpts := &client.ListOptions{
			Namespace: ns,
		}
		list := &gwAPIv1.GatewayList{}
		if err := k8s.GetClient().List(ctx, list, listOpts); err != nil {
			log.Error(ctx, err, "failed to list gateways when watching Kafka route")
			continue
		}
		for _, gw := range list.Items {
			for _, ref := range kafkaRoute.Spec.ParentRefs {
				if isParent(gw, ref) {
					reqs = append(reqs, buildRequest(gw))
				}
			}
		}
	}
	return reqs
}

func requestsFromSecret(ctx context.Context, obj client.Object) []reconcile.Request {
	secret, ok := obj.(*coreV1.Secret)
	if !ok {
		return nil
	}
	listOpts := &client.ListOptions{
		Namespace: secret.Namespace,
	}
	list := &gwAPIv1.GatewayList{}
	if err := k8s.GetClient().List(ctx, list, listOpts); err != nil {
		log.Error(ctx, err, "failed to list gateways when watching secret")
		return []reconcile.Request{}
	}
	var reqs []reconcile.Request
	for _, gw := range list.Items {
		// An edited or deleted technical API Secret redeploys its Gateway: the probes carry the
		// password, and a deleted Secret is created again.
		if k8s.IsTechnicalAPISecret(secret, &gw) {
			reqs = append(reqs, buildRequest(gw))
			continue
		}
		if !secret.DeletionTimestamp.IsZero() {
			continue
		}
		if k8s.IsBackendClientCertificate(&gw, secret) {
			reqs = append(reqs, buildRequest(gw))
		}
		for _, l := range gw.Spec.Listeners {
			if hasSecretRef(l, secret) {
				reqs = append(reqs, buildRequest(gw))
			}
		}
	}
	return reqs
}

func requestFromReferenceGrant(ctx context.Context, obj client.Object) []reconcile.Request {
	_, ok := obj.(*gwAPIv1.ReferenceGrant)
	if !ok {
		return nil
	}

	listOpts := &client.ListOptions{}
	list := &gwAPIv1.GatewayList{}
	if err := k8s.GetClient().List(ctx, list, listOpts); err != nil {
		log.Error(ctx, err, "failed to list gateways when watching reference grant")
		return []reconcile.Request{}
	}
	reqs := make([]reconcile.Request, len(list.Items))
	for i, gw := range list.Items {
		reqs[i] = buildRequest(gw)
	}
	return reqs
}

func hasSecretRef(
	listener gwAPIv1.Listener,
	secret *coreV1.Secret,
) bool {
	if listener.TLS == nil {
		return false
	}
	for _, ref := range listener.TLS.CertificateRefs {
		if k8s.IsSecretRef(secret, ref) {
			return true
		}
	}
	return false
}

func buildRequest(gateway gwAPIv1.Gateway) reconcile.Request {
	return reconcile.Request{
		NamespacedName: types.NamespacedName{
			Namespace: gateway.Namespace,
			Name:      gateway.Name,
		},
	}
}

func isParent(gw gwAPIv1.Gateway, ref gwAPIv1.ParentReference) bool {
	return k8s.IsGatewayKind(ref) && gw.Name == string(ref.Name)
}

func getReferencedNamespaces(routeNamespace string, parentRefs []gwAPIv1.ParentReference) []string {
	namespaces := make(map[string]bool)

	namespaces[routeNamespace] = true

	for _, ref := range parentRefs {
		if ref.Namespace != nil && string(*ref.Namespace) != routeNamespace {
			namespaces[string(*ref.Namespace)] = true
		}
	}

	result := make([]string, 0, len(namespaces))
	for ns := range namespaces {
		result = append(result, ns)
	}
	return result
}

func requestsFromConfigMap(ctx context.Context, obj client.Object) []reconcile.Request {
	cm, ok := obj.(*coreV1.ConfigMap)
	if !ok {
		return nil
	}
	if !cm.DeletionTimestamp.IsZero() {
		return nil
	}

	listOpts := &client.ListOptions{}
	list := &gwAPIv1.GatewayList{}
	if err := k8s.GetClient().List(ctx, list, listOpts); err != nil {
		log.Error(ctx, err, "failed to list gateways when watching configmap")
		return []reconcile.Request{}
	}
	var reqs []reconcile.Request
	for _, gw := range list.Items {
		if hasCACertRef(gw, cm) {
			reqs = append(reqs, buildRequest(gw))
		}
	}
	return reqs
}

func hasCACertRef(gw gwAPIv1.Gateway, cm *coreV1.ConfigMap) bool {
	if gw.Spec.TLS == nil || gw.Spec.TLS.Frontend == nil {
		return false
	}
	frontend := gw.Spec.TLS.Frontend

	for _, ref := range getCARefs(frontend) {
		ns := ref.Namespace
		if ns == nil {
			gwNs := gwAPIv1.Namespace(gw.Namespace)
			ns = &gwNs
		}
		if string(*ns) == cm.Namespace && string(ref.Name) == cm.Name {
			return true
		}
	}
	return false
}

func getCARefs(frontend *gwAPIv1.FrontendTLSConfig) []gwAPIv1.ObjectReference {
	var refs []gwAPIv1.ObjectReference
	if frontend.Default.Validation != nil {
		refs = append(refs, frontend.Default.Validation.CACertificateRefs...)
	}
	for _, pp := range frontend.PerPort {
		if pp.TLS.Validation != nil {
			refs = append(refs, pp.TLS.Validation.CACertificateRefs...)
		}
	}
	return refs
}
