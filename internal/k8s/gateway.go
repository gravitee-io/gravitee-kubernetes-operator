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
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/gateway"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/gateway/logback"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/gateway/yaml"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/hash"
	appV1 "k8s.io/api/apps/v1"
	autoscalingV2 "k8s.io/api/autoscaling/v2"
	coreV1 "k8s.io/api/core/v1"
	policyV1 "k8s.io/api/policy/v1"
	rbacV1 "k8s.io/api/rbac/v1"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/apimachinery/pkg/util/sets"
	patchUtil "k8s.io/apimachinery/pkg/util/strategicpatch"
	"sigs.k8s.io/controller-runtime/pkg/client"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

const portMin = int32(1024)

func DeployGateway(
	ctx context.Context,
	gw *gateway.Gateway,
	params *v1alpha1.GatewayClassParameters,
) error {
	infraLabels, infraAnnotations := getInfrastructureMetadata(gw)

	sa := getServiceAccount(gw)
	applyInfrastructureMetadata(sa, infraLabels, infraAnnotations)
	if err := CreateOrUpdate(ctx, sa); err != nil {
		return err
	}
	if err := CreateOrUpdate(ctx, getRole(gw)); err != nil {
		return err
	}
	if err := CreateOrUpdate(ctx, getRoleBinding(gw)); err != nil {
		return err
	}

	if pemRegistry, err := getPEMRegistryConfigMap(gw); err != nil {
		return err
	} else if err := CreateOrUpdate(ctx, pemRegistry, func() error {
		return buildPEMRegistryData(gw, pemRegistry)
	}); err != nil {
		return err
	}

	portMapping := mapPorts(gw.Object)

	gatewayConfig, err := getOverridingGatewayConfigMap(ctx, gw, params, portMapping)
	if err != nil {
		return err
	} else if err := CreateOrUpdate(ctx, gatewayConfig, func() error {
		return buildOverridingGatewayConfigData(ctx, gw, params, gatewayConfig, portMapping)
	}); err != nil {
		return err
	}

	configData := map[string]string{}

	if HasGraviteeYAML(params) {
		userConfig, err := getUserConfigMap(gw, params)
		if err != nil {
			return err
		}
		if err := CreateOrUpdate(ctx, userConfig, func() error {
			return buildUserGatewayConfigData(params, userConfig)
		}); err != nil {
			return err
		}
		maps.Copy(configData, userConfig.Data)
	}

	maps.Copy(configData, gatewayConfig.Data)

	if err := syncGatewayHPA(ctx, gw, params); err != nil {
		return err
	}

	if err := syncGatewayPDB(ctx, gw, params); err != nil {
		return err
	}

	password, err := EnsureTechnicalAPISecret(ctx, gw)
	if err != nil {
		return err
	}

	if deployment, err := getDeployment(ctx, gw, params, portMapping, configData, password); err != nil {
		return err
	} else if err := CreateOrUpdate(ctx, deployment, func() error {
		if err := buildDeployment(ctx, gw, params, deployment, portMapping, configData, password); err != nil {
			return err
		}
		applyInfrastructureMetadata(deployment, infraLabels, infraAnnotations)
		applyInfrastructureMetadataToPodTemplate(&deployment.Spec.Template, infraLabels, infraAnnotations)
		return nil
	}); err != nil {
		return err
	}

	svc := getService(gw, params, portMapping)
	if err := CreateOrUpdate(ctx, svc, func() error {
		buildServiceSpec(gw, params, svc, portMapping)
		applyInfrastructureMetadata(svc, infraLabels, infraAnnotations)
		return nil
	}); err != nil {
		return err
	}

	return nil
}

func getPEMRegistryConfigMap(gw *gateway.Gateway) (*coreV1.ConfigMap, error) {
	configMap := DefaultPEMRegistryConfigMap.DeepCopy()
	configMap.Name = getPEMRegistryConfigMapName(gw.Object.Name)
	configMap.Namespace = gw.Object.Namespace
	configMap.Labels = GIOPemRegistryLabels(gw.Object.Name)
	if err := buildPEMRegistryData(gw, configMap); err != nil {
		return nil, err
	}
	return configMap, nil
}

func buildPEMRegistryData(gw *gateway.Gateway, configMap *coreV1.ConfigMap) error {
	data := make(map[string]string)
	for i := range gw.Object.Spec.Listeners {
		l := gw.Object.Spec.Listeners[i]
		if l.TLS != nil {
			ns := gw.Object.Namespace
			secretName := string(l.TLS.CertificateRefs[0].Name)
			v, err := buildPEMRegistryValue(ns, secretName)
			if err != nil {
				return err
			}
			k := string(l.Name)
			data[k] = v
		}
	}
	configMap.Data = data
	return nil
}

func buildPEMRegistryValue(ns, refName string) (string, error) {
	registry := []string{ns + "/" + refName}
	b, err := json.Marshal(registry)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func getUserConfigMap(gw *gateway.Gateway, params *v1alpha1.GatewayClassParameters) (*coreV1.ConfigMap, error) {
	labels := GwAPIv1GatewayMetadataLabels(gw.Object.Name)
	configMap := DefaultGatewayConfigMap.DeepCopy()
	configMap.Name = getUserGatewayConfigMapName(gw.Object.Name)
	configMap.Namespace = gw.Object.Namespace
	configMap.Labels = labels

	setOwnerReference(gw.Object, configMap)

	if err := buildUserGatewayConfigData(params, configMap); err != nil {
		return nil, err
	}

	return configMap, nil
}

func getOverridingGatewayConfigMap(
	ctx context.Context,
	gw *gateway.Gateway,
	params *v1alpha1.GatewayClassParameters,
	portMapping map[gwAPIv1.PortNumber]int32,
) (*coreV1.ConfigMap, error) {
	labels := GwAPIv1GatewayMetadataLabels(gw.Object.Name)
	configMap := DefaultGatewayConfigMap.DeepCopy()

	configMap.Name = getGatewayConfigMapName(gw.Object.Name)
	configMap.Namespace = gw.Object.Namespace
	configMap.Labels = labels

	setOwnerReference(gw.Object, configMap)

	if err := buildOverridingGatewayConfigData(ctx, gw, params, configMap, portMapping); err != nil {
		return nil, err
	}

	return configMap, nil
}

func buildUserGatewayConfigData(
	params *v1alpha1.GatewayClassParameters,
	configMap *coreV1.ConfigMap,
) error {
	yamlObj := params.Spec.Gravitee.YAML
	yamlData, err := yamlObj.MarshalYAML()
	if err != nil {
		return err
	}
	configMap.Data[UserConfigFileEntry] = string(yamlData)
	return nil
}

func buildOverridingGatewayConfigData(
	ctx context.Context,
	gw *gateway.Gateway,
	params *v1alpha1.GatewayClassParameters,
	configMap *coreV1.ConfigMap,
	portMapping map[gwAPIv1.PortNumber]int32,
) error {
	servers, err := getServers(ctx, gw, portMapping)
	if err != nil {
		return err
	}

	yaml := yaml.DBLess.DeepCopy()
	yaml.Put("servers", servers)
	yaml.Put("kafka", getKafkaServer(gw, params, portMapping))
	yaml.Put("tags", BuildGatewayTag(gw))

	if httpPort := getHTTPPort(gw.Object.Spec.Listeners, portMapping); httpPort != nil {
		httpCfg := map[string]any{"port": *httpPort}
		if params == nil || params.Spec.Gravitee == nil ||
			params.Spec.Gravitee.WebSocket == nil || params.Spec.Gravitee.WebSocket.Enabled {
			httpCfg["websocket"] = map[string]any{"enabled": true}
		}
		yaml.Put("http", httpCfg)
	}

	yamlData, err := yaml.MarshalYAML()
	if err != nil {
		return err
	}
	configMap.Data[DefaultConfigFileEntry] = string(yamlData)

	configMap.Data[DefaultLogConfigFileEntry] = logback.Config

	return nil
}

func BuildGatewayTag(gw *gateway.Gateway) string {
	return BuildTag(gw.Object.Namespace, gw.Object.Name)
}

func BuildTag(namespace, name string) string {
	return fmt.Sprintf("%s/%s", namespace, name)
}

func getDeployment(
	ctx context.Context,
	gw *gateway.Gateway,
	params *v1alpha1.GatewayClassParameters,
	portMapping map[gwAPIv1.PortNumber]int32,
	config map[string]string,
	technicalAPIPassword string,
) (*appV1.Deployment, error) {
	labels := GwAPIv1GatewayMetadataLabels(gw.Object.Name)
	deployment := DefaultGatewayDeployment.DeepCopy()

	deployment.Name = gw.Object.Name
	deployment.Namespace = gw.Object.Namespace
	deployment.Labels = labels

	setOwnerReference(gw.Object, deployment)

	if err := buildDeployment(ctx, gw, params, deployment, portMapping, config, technicalAPIPassword); err != nil {
		return nil, err
	}

	return deployment, nil
}

func buildDeployment(
	ctx context.Context,
	gw *gateway.Gateway,
	params *v1alpha1.GatewayClassParameters,
	deployment *appV1.Deployment,
	portMapping map[gwAPIv1.PortNumber]int32,
	config map[string]string,
	technicalAPIPassword string,
) error {
	selectorLabels := GwAPIv1GatewayLabels(gw.Object.Name)
	metadataLabels := GwAPIv1GatewayMetadataLabels(gw.Object.Name)

	deployment.Spec.Selector.MatchLabels = maps.Clone(selectorLabels)
	deployment.Spec.Template.Labels = metadataLabels

	template, err := getPodTemplateSpec(gw, params)
	if err != nil {
		return err
	}

	prepareContainer(template, gw, params, portMapping)
	SetTechnicalAPICredentials(template, TechnicalAPISecretName(gw.Object.Name), technicalAPIPassword)

	template.Spec.Volumes = getVolumes(gw, params)

	if err := mountBackendClientCertificate(ctx, gw, template); err != nil {
		return err
	}

	template.Labels = metadataLabels

	deployment.Spec.Template = *template

	autoscalingEnabled := hasAutoscalingEnabled(params)
	if autoscalingEnabled {
		// When autoscaling is enabled, we must not force replicas in the Deployment spec to avoid
		// briefly fighting with the HorizontalPodAutoscaler (especially on first reconcile, before
		// the HPA exists).
		deployment.Spec.Replicas = nil
	}

	if params.Spec.Kubernetes == nil {
		return nil
	}
	if params.Spec.Kubernetes.Deployment == nil {
		return nil
	}

	if !autoscalingEnabled && params.Spec.Kubernetes.Deployment.Replicas != nil {
		targeted, err := hpaTargetsGatewayDeployment(ctx, gw)
		if err != nil {
			return err
		}
		if !targeted {
			deployment.Spec.Replicas = params.Spec.Kubernetes.Deployment.Replicas
		}
	}

	if params.Spec.Kubernetes.Deployment.Strategy != nil {
		deployment.Spec.Strategy = *params.Spec.Kubernetes.Deployment.Strategy
	}

	if deployment.Annotations == nil {
		deployment.Annotations = make(map[string]string)
	}

	if deployment.Spec.Template.Annotations == nil {
		deployment.Spec.Template.Annotations = make(map[string]string)
	}

	if deployment.Labels == nil {
		deployment.Labels = make(map[string]string)
	}

	if deployment.Spec.Template.Labels == nil {
		deployment.Spec.Template.Labels = make(map[string]string)
	}

	for k, v := range params.Spec.Kubernetes.Deployment.Annotations {
		deployment.Annotations[k] = v
		deployment.Spec.Template.Annotations[k] = v
	}

	for k, v := range params.Spec.Kubernetes.Deployment.Labels {
		deployment.Labels[k] = v
		deployment.Spec.Template.Labels[k] = v
	}

	// Prevents user defined labels from breaking pod selectors
	for k, v := range selectorLabels {
		deployment.Spec.Template.Labels[k] = v
	}

	deployment.Spec.Template.Annotations["gravitee.io/config"] = hash.Calculate(config)

	return nil
}

func hpaTargetsGatewayDeployment(ctx context.Context, gw *gateway.Gateway) (bool, error) {
	hpa := &autoscalingV2.HorizontalPodAutoscaler{}
	key := client.ObjectKey{
		Namespace: gw.Object.Namespace,
		Name:      gw.Object.Name,
	}

	if err := GetClient().Get(ctx, key, hpa); err != nil {
		if client.IgnoreNotFound(err) == nil {
			return false, nil
		}
		return false, err
	}

	ref := hpa.Spec.ScaleTargetRef
	if ref.Kind != "Deployment" {
		return false, nil
	}
	if ref.Name != gw.Object.Name {
		return false, nil
	}

	return true, nil
}

func syncGatewayHPA(
	ctx context.Context,
	gw *gateway.Gateway,
	params *v1alpha1.GatewayClassParameters,
) error {
	key := client.ObjectKey{
		Namespace: gw.Object.Namespace,
		Name:      gw.Object.Name,
	}

	existing := &autoscalingV2.HorizontalPodAutoscaler{}
	getErr := GetClient().Get(ctx, key, existing)

	if !hasAutoscalingEnabled(params) {
		return handleDisabledHPA(ctx, gw, existing, getErr)
	}

	autoscaling := params.Spec.Kubernetes.Autoscaling

	if getErr != nil {
		return createHPAIfNotFound(ctx, gw, autoscaling, getErr)
	}

	if !IsGatewayDependent(gw, existing) {
		setHPAConflictCondition(gw, existing)
		return nil
	}

	buildGatewayHPA(gw, autoscaling, existing)
	if err := Update(ctx, existing); err != nil {
		return err
	}
	SetCondition(
		gw,
		NewAutoscalingSyncConditionBuilder(gw.Object.Generation).
			Message("HorizontalPodAutoscaler synced successfully").
			Build(),
	)
	return nil
}

func handleDisabledHPA(
	ctx context.Context,
	gw *gateway.Gateway,
	existing *autoscalingV2.HorizontalPodAutoscaler,
	getErr error,
) error {
	SetCondition(
		gw,
		NewAutoscalingSyncConditionBuilder(gw.Object.Generation).
			Reason(ReasonDisabled).
			Message("Autoscaling is disabled").
			Build(),
	)
	if getErr != nil {
		return client.IgnoreNotFound(getErr)
	}
	if !IsGatewayDependent(gw, existing) {
		setHPAConflictCondition(gw, existing)
		return nil
	}
	return client.IgnoreNotFound(GetClient().Delete(ctx, existing))
}

func createHPAIfNotFound(
	ctx context.Context,
	gw *gateway.Gateway,
	autoscaling *gateway.Autoscaling,
	getErr error,
) error {
	if client.IgnoreNotFound(getErr) != nil {
		return getErr
	}
	hpa := &autoscalingV2.HorizontalPodAutoscaler{
		ObjectMeta: metaV1.ObjectMeta{
			Name:      gw.Object.Name,
			Namespace: gw.Object.Namespace,
		},
	}
	buildGatewayHPA(gw, autoscaling, hpa)
	if err := GetClient().Create(ctx, hpa); err != nil {
		return err
	}
	SetCondition(
		gw,
		NewAutoscalingSyncConditionBuilder(gw.Object.Generation).
			Message("HorizontalPodAutoscaler created successfully").
			Build(),
	)
	return nil
}

func setHPAConflictCondition(gw *gateway.Gateway, existing *autoscalingV2.HorizontalPodAutoscaler) {
	SetCondition(
		gw,
		NewAutoscalingSyncConditionBuilder(gw.Object.Generation).
			Status(ConditionStatusFalse).
			Reason(ReasonHPAConflict).
			Message(fmt.Sprintf(
				"HorizontalPodAutoscaler %s/%s exists but is not managed by this Gateway; "+
					"operator-managed autoscaling is skipped",
				existing.GetNamespace(),
				existing.GetName(),
			)).
			Build(),
	)
}

func buildGatewayHPA(
	gw *gateway.Gateway,
	autoscaling *gateway.Autoscaling,
	hpa *autoscalingV2.HorizontalPodAutoscaler,
) {
	labels := GwAPIv1GatewayMetadataLabels(gw.Object.Name)

	hpa.Labels = labels
	setOwnerReference(gw.Object, hpa)

	minReplicas := int32(1)
	if autoscaling != nil && autoscaling.MinReplicas != nil {
		minReplicas = *autoscaling.MinReplicas
	}
	maxReplicas := int32(10)
	if autoscaling != nil && autoscaling.MaxReplicas != nil {
		maxReplicas = *autoscaling.MaxReplicas
	}

	metrics := getHPAMetrics(autoscaling)

	var behavior *autoscalingV2.HorizontalPodAutoscalerBehavior
	if autoscaling != nil {
		behavior = autoscaling.Behavior
	}

	hpa.Spec = autoscalingV2.HorizontalPodAutoscalerSpec{
		ScaleTargetRef: autoscalingV2.CrossVersionObjectReference{
			APIVersion: "apps/v1",
			Kind:       "Deployment",
			Name:       gw.Object.Name,
		},
		MinReplicas: &minReplicas,
		MaxReplicas: maxReplicas,
		Metrics:     metrics,
		Behavior:    behavior,
	}
}

func getHPAMetrics(autoscaling *gateway.Autoscaling) []autoscalingV2.MetricSpec {
	if autoscaling != nil && len(autoscaling.Metrics) > 0 {
		return autoscaling.Metrics
	}
	avgUtil := int32(80)
	return []autoscalingV2.MetricSpec{
		{
			Type: autoscalingV2.ResourceMetricSourceType,
			Resource: &autoscalingV2.ResourceMetricSource{
				Name: coreV1.ResourceCPU,
				Target: autoscalingV2.MetricTarget{
					Type:               autoscalingV2.UtilizationMetricType,
					AverageUtilization: &avgUtil,
				},
			},
		},
	}
}

func syncGatewayPDB(
	ctx context.Context,
	gw *gateway.Gateway,
	params *v1alpha1.GatewayClassParameters,
) error {
	key := client.ObjectKey{
		Namespace: gw.Object.Namespace,
		Name:      gw.Object.Name,
	}

	existing := &policyV1.PodDisruptionBudget{}
	getErr := GetClient().Get(ctx, key, existing)

	if !hasPDBEnabled(params) {
		return handleDisabledPDB(ctx, gw, existing, getErr)
	}

	pdbCfg := params.Spec.Kubernetes.PodDisruptionBudget

	if getErr != nil {
		return createPDBIfNotFound(ctx, gw, pdbCfg, getErr)
	}

	if !IsGatewayDependent(gw, existing) {
		setPDBConflictCondition(gw, existing)
		return nil
	}

	buildGatewayPDB(gw, pdbCfg, existing)
	if err := Update(ctx, existing); err != nil {
		return err
	}
	SetCondition(
		gw,
		NewPDBSyncConditionBuilder(gw.Object.Generation).
			Message("PodDisruptionBudget synced successfully").
			Build(),
	)
	return nil
}

func handleDisabledPDB(
	ctx context.Context,
	gw *gateway.Gateway,
	existing *policyV1.PodDisruptionBudget,
	getErr error,
) error {
	SetCondition(
		gw,
		NewPDBSyncConditionBuilder(gw.Object.Generation).
			Reason(ReasonDisabled).
			Message("PodDisruptionBudget is disabled").
			Build(),
	)
	if getErr != nil {
		return client.IgnoreNotFound(getErr)
	}
	if !IsGatewayDependent(gw, existing) {
		setPDBConflictCondition(gw, existing)
		return nil
	}
	return client.IgnoreNotFound(GetClient().Delete(ctx, existing))
}

func createPDBIfNotFound(
	ctx context.Context,
	gw *gateway.Gateway,
	pdbCfg *gateway.PodDisruptionBudget,
	getErr error,
) error {
	if client.IgnoreNotFound(getErr) != nil {
		return getErr
	}
	pdb := &policyV1.PodDisruptionBudget{
		ObjectMeta: metaV1.ObjectMeta{
			Name:      gw.Object.Name,
			Namespace: gw.Object.Namespace,
		},
	}
	buildGatewayPDB(gw, pdbCfg, pdb)
	if err := GetClient().Create(ctx, pdb); err != nil {
		return err
	}
	SetCondition(
		gw,
		NewPDBSyncConditionBuilder(gw.Object.Generation).
			Message("PodDisruptionBudget created successfully").
			Build(),
	)
	return nil
}

func setPDBConflictCondition(gw *gateway.Gateway, existing *policyV1.PodDisruptionBudget) {
	SetCondition(
		gw,
		NewPDBSyncConditionBuilder(gw.Object.Generation).
			Status(ConditionStatusFalse).
			Reason(ReasonPDBConflict).
			Message(fmt.Sprintf(
				"PodDisruptionBudget %s/%s exists but is not managed by this Gateway; "+
					"operator-managed PDB is skipped",
				existing.GetNamespace(),
				existing.GetName(),
			)).
			Build(),
	)
}

func buildGatewayPDB(gw *gateway.Gateway, cfg *gateway.PodDisruptionBudget, pdb *policyV1.PodDisruptionBudget) {
	labels := GwAPIv1GatewayMetadataLabels(gw.Object.Name)
	pdb.Labels = labels
	setOwnerReference(gw.Object, pdb)

	var minAvailable *intstr.IntOrString
	var maxUnavailable *intstr.IntOrString
	if cfg != nil {
		minAvailable = cfg.MinAvailable
		maxUnavailable = cfg.MaxUnavailable
	}
	if minAvailable == nil && maxUnavailable == nil {
		defaultMaxUnavailable := intstr.FromInt32(1)
		maxUnavailable = &defaultMaxUnavailable
	}

	pdb.Spec = policyV1.PodDisruptionBudgetSpec{
		MinAvailable:   minAvailable,
		MaxUnavailable: maxUnavailable,
		Selector: &metaV1.LabelSelector{
			MatchLabels: maps.Clone(labels),
		},
	}
}

func hasAutoscalingEnabled(params *v1alpha1.GatewayClassParameters) bool {
	if params == nil || params.Spec.Kubernetes == nil || params.Spec.Kubernetes.Autoscaling == nil {
		return false
	}
	return params.Spec.Kubernetes.Autoscaling.Enabled
}

func hasPDBEnabled(params *v1alpha1.GatewayClassParameters) bool {
	if params == nil || params.Spec.Kubernetes == nil || params.Spec.Kubernetes.PodDisruptionBudget == nil {
		return false
	}
	return params.Spec.Kubernetes.PodDisruptionBudget.Enabled
}

func getService(
	gw *gateway.Gateway,
	params *v1alpha1.GatewayClassParameters,
	portMapping map[gwAPIv1.PortNumber]int32,
) *coreV1.Service {
	selectorLabels := GwAPIv1GatewayLabels(gw.Object.Name)
	metadataLabels := GwAPIv1GatewayMetadataLabels(gw.Object.Name)
	svc := DefaultService.DeepCopy()

	svc.Name = gw.Object.Name
	svc.Namespace = gw.Object.Namespace
	svc.Labels = metadataLabels
	svc.Spec.Selector = maps.Clone(selectorLabels)

	buildServiceSpec(gw, params, svc, portMapping)

	return svc
}

func buildServiceSpec(
	gw *gateway.Gateway,
	params *v1alpha1.GatewayClassParameters,
	svc *coreV1.Service,
	portMapping map[gwAPIv1.PortNumber]int32,
) {
	setServicePorts(svc, gw.Object.Spec.Listeners, portMapping)

	setOwnerReference(gw.Object, svc)

	if params.Spec.Kubernetes == nil {
		return
	}

	if params.Spec.Kubernetes.Service == nil {
		return
	}

	SetServiceType(svc, params.Spec.Kubernetes.Service)

	if svc.Annotations == nil {
		svc.Annotations = make(map[string]string)
	}

	for k, v := range params.Spec.Kubernetes.Service.Annotations {
		svc.Annotations[k] = v
	}

	if svc.Labels == nil {
		svc.Labels = make(map[string]string)
	}

	for k, v := range params.Spec.Kubernetes.Service.Labels {
		svc.Labels[k] = v
	}
}

func getServiceAccount(gw *gateway.Gateway) *coreV1.ServiceAccount {
	sa := &coreV1.ServiceAccount{
		ObjectMeta: metaV1.ObjectMeta{
			Name:      gw.Object.Name,
			Namespace: gw.Object.Namespace,
		},
	}
	setOwnerReference(gw.Object, sa)
	return sa
}

func getRoleBinding(gw *gateway.Gateway) *rbacV1.ClusterRoleBinding {
	binding := &rbacV1.ClusterRoleBinding{
		ObjectMeta: metaV1.ObjectMeta{
			Name: gw.Object.Name,
		},
		Subjects: []rbacV1.Subject{
			{
				Kind:      "ServiceAccount",
				Name:      gw.Object.Name,
				Namespace: gw.Object.Namespace,
			},
		},
		RoleRef: rbacV1.RoleRef{
			APIGroup: "rbac.authorization.k8s.io",
			Kind:     "ClusterRole",
			Name:     gw.Object.Name,
		},
	}
	setOwnerReference(gw.Object, binding)
	return binding
}

func getRole(gw *gateway.Gateway) *rbacV1.ClusterRole {
	role := &rbacV1.ClusterRole{
		ObjectMeta: metaV1.ObjectMeta{
			Name: gw.Object.Name,
		},
		Rules: []rbacV1.PolicyRule{
			{
				APIGroups: []string{""},
				Verbs:     []string{"get", "list", "watch"},
				Resources: []string{"configmaps", "secrets"},
			},
		},
	}
	setOwnerReference(gw.Object, role)
	return role
}

func getPodTemplateSpec(
	gw *gateway.Gateway,
	parameters *v1alpha1.GatewayClassParameters,
) (*coreV1.PodTemplateSpec, error) {
	base := DefaultGatewayPodTemplate.DeepCopy()
	base.Spec.ServiceAccountName = gw.Object.Name

	if HasGraviteeYAML(parameters) {
		setGraviteeConf(base)
	}

	if parameters.Spec.Kubernetes == nil {
		return base, nil
	}
	if parameters.Spec.Kubernetes.Deployment == nil {
		return base, nil
	}
	if parameters.Spec.Kubernetes.Deployment.Template == nil {
		return base, nil
	}
	patch := parameters.Spec.Kubernetes.Deployment.Template
	return mergePodTemplates(base, patch)
}

func setGraviteeConf(podTemplate *coreV1.PodTemplateSpec) {
	containers := podTemplate.Spec.Containers
	for i, container := range containers {
		if container.Name == GatewayContainerName {
			containers[i].Env = append(containers[i].Env, coreV1.EnvVar{
				Name: "JAVA_OPTS",
				Value: fmt.Sprintf(
					"-Dgravitee.conf=%s,%s",
					UserGatewayConfigFile,
					DefaultGatewayConfigFile,
				),
			})
		}
	}
}

func getVolumes(
	gw *gateway.Gateway,
	params *v1alpha1.GatewayClassParameters,
) []coreV1.Volume {
	configVolume := DefaultGatewayConfigVolume.DeepCopy()
	configVolume.ConfigMap.LocalObjectReference.Name = getGatewayConfigMapName(gw.Object.Name)
	volumes := []coreV1.Volume{*configVolume}

	if HasGraviteeLicense(params) {
		licenseRef := params.Spec.Gravitee.LicenseRef
		licenseVolume := DefaultLicenseConfigVolume.DeepCopy()
		licenseVolume.Secret.SecretName = string(licenseRef.Name)
		volumes = append(volumes, *licenseVolume)
	}

	if HasGraviteeYAML(params) {
		userVolume := UserGatewayConfigVolume.DeepCopy()
		userVolume.ConfigMap.LocalObjectReference.Name = getUserGatewayConfigMapName(gw.Object.Name)
		volumes = append(volumes, *userVolume)
	}

	volumes = append(volumes, getTLSVolumes(gw)...)
	volumes = append(volumes, getCAVolumes(gw)...)

	return volumes
}

func getTLSVolumes(gw *gateway.Gateway) []coreV1.Volume {
	portMapping := mapPorts(gw.Object)
	multiTLSPorts := getMultiTLSPorts(gw, portMapping)
	if len(multiTLSPorts) == 0 {
		return nil
	}

	var volumes []coreV1.Volume
	seen := make(map[string]bool)
	for _, l := range gw.Object.Spec.Listeners {
		if l.TLS == nil || len(l.TLS.CertificateRefs) == 0 {
			continue
		}
		if !multiTLSPorts.Has(portMapping[l.Port]) {
			continue
		}
		volName := tlsVolumeName(l.Name)
		if seen[volName] {
			continue
		}
		seen[volName] = true
		secretName := string(l.TLS.CertificateRefs[0].Name)
		volumes = append(volumes, coreV1.Volume{
			Name: volName,
			VolumeSource: coreV1.VolumeSource{
				Secret: &coreV1.SecretVolumeSource{
					SecretName:  secretName,
					DefaultMode: &DefaultVolumeSourceMode,
				},
			},
		})
	}
	return volumes
}

func getTLSVolumeMounts(gw *gateway.Gateway) []coreV1.VolumeMount {
	portMapping := mapPorts(gw.Object)
	multiTLSPorts := getMultiTLSPorts(gw, portMapping)
	if len(multiTLSPorts) == 0 {
		return nil
	}

	var mounts []coreV1.VolumeMount
	seen := make(map[string]bool)
	for _, l := range gw.Object.Spec.Listeners {
		if l.TLS == nil || len(l.TLS.CertificateRefs) == 0 {
			continue
		}
		if !multiTLSPorts.Has(portMapping[l.Port]) {
			continue
		}
		volName := tlsVolumeName(l.Name)
		if seen[volName] {
			continue
		}
		seen[volName] = true
		mounts = append(mounts, coreV1.VolumeMount{
			Name:      volName,
			MountPath: DefaultGatewayCertsPath + string(l.Name),
			ReadOnly:  true,
		})
	}
	return mounts
}

func getMultiTLSPorts(gw *gateway.Gateway, portMapping map[gwAPIv1.PortNumber]int32) sets.Set[int32] {
	tlsCountByPort := make(map[int32]int)
	for i, l := range gw.Object.Spec.Listeners {
		if IsKafkaListener(l) || l.TLS == nil {
			continue
		}
		if i >= len(gw.Object.Status.Listeners) {
			continue
		}
		status := gateway.WrapListenerStatus(&gw.Object.Status.Listeners[i])
		if !IsAccepted(status) {
			continue
		}
		tlsCountByPort[portMapping[l.Port]]++
	}
	result := sets.New[int32]()
	for port, count := range tlsCountByPort {
		if count > 1 {
			result.Insert(port)
		}
	}
	return result
}

func tlsVolumeName(listenerName gwAPIv1.SectionName) string {
	return "tls-" + string(listenerName)
}

func caVolumeName(listenerName gwAPIv1.SectionName) string {
	return "ca-" + string(listenerName)
}

func getCAVolumes(gw *gateway.Gateway) []coreV1.Volume {
	var volumes []coreV1.Volume
	seen := make(map[string]bool)

	for i, l := range gw.Object.Spec.Listeners {
		if l.Protocol != gwAPIv1.HTTPSProtocolType {
			continue
		}
		if i >= len(gw.Object.Status.Listeners) {
			continue
		}
		status := gateway.WrapListenerStatus(&gw.Object.Status.Listeners[i])
		if !IsAccepted(status) {
			continue
		}
		validation := getFrontendValidationForPort(gw.Object, l.Port)
		if validation == nil || len(validation.CACertificateRefs) == 0 {
			continue
		}
		volName := caVolumeName(l.Name)
		if seen[volName] {
			continue
		}
		seen[volName] = true

		ref := validation.CACertificateRefs[0]
		cmName := string(ref.Name)
		volumes = append(volumes, coreV1.Volume{
			Name: volName,
			VolumeSource: coreV1.VolumeSource{
				ConfigMap: &coreV1.ConfigMapVolumeSource{
					LocalObjectReference: coreV1.LocalObjectReference{Name: cmName},
					DefaultMode:          &DefaultVolumeSourceMode,
				},
			},
		})
	}
	return volumes
}

func getCAVolumeMounts(gw *gateway.Gateway) []coreV1.VolumeMount {
	var mounts []coreV1.VolumeMount
	seen := make(map[string]bool)

	for i, l := range gw.Object.Spec.Listeners {
		if l.Protocol != gwAPIv1.HTTPSProtocolType {
			continue
		}
		if i >= len(gw.Object.Status.Listeners) {
			continue
		}
		status := gateway.WrapListenerStatus(&gw.Object.Status.Listeners[i])
		if !IsAccepted(status) {
			continue
		}
		validation := getFrontendValidationForPort(gw.Object, l.Port)
		if validation == nil || len(validation.CACertificateRefs) == 0 {
			continue
		}
		volName := caVolumeName(l.Name)
		if seen[volName] {
			continue
		}
		seen[volName] = true
		mounts = append(mounts, coreV1.VolumeMount{
			Name:      volName,
			MountPath: DefaultGatewayCAPath + string(l.Name),
			ReadOnly:  true,
		})
	}
	return mounts
}

func getVolumeMounts(
	gw *gateway.Gateway,
	params *v1alpha1.GatewayClassParameters,
) []coreV1.VolumeMount {
	vm := []coreV1.VolumeMount{ConfigVolumeMount, LogConfigVolumeMount}

	if HasGraviteeLicense(params) {
		vm = append(vm, LicenseVolumeMount)
	}

	if HasGraviteeYAML(params) {
		vm = append(vm, UserConfigVolumeMount)
	}

	vm = append(vm, getTLSVolumeMounts(gw)...)
	vm = append(vm, getCAVolumeMounts(gw)...)

	return vm
}

func prepareContainer(
	template *coreV1.PodTemplateSpec,
	gw *gateway.Gateway,
	params *v1alpha1.GatewayClassParameters,
	portMapping map[gwAPIv1.PortNumber]int32,
) {
	container := getGatewayContainer(template.Spec.Containers)
	container.VolumeMounts = getVolumeMounts(gw, params)
	setContainerPorts(container, gw.Object.Spec.Listeners, portMapping)
	for i := range template.Spec.Containers {
		if template.Spec.Containers[i].Name == GatewayContainerName {
			template.Spec.Containers[i] = *container
		}
	}
}

func getGatewayContainer(containers []coreV1.Container) *coreV1.Container {
	for _, container := range containers {
		if container.Name == GatewayContainerName {
			return &container
		}
	}
	return nil
}

func setContainerPorts(
	container *coreV1.Container,
	listeners []gwAPIv1.Listener,
	portMapping map[gwAPIv1.PortNumber]int32,
) {
	ports := make([]coreV1.ContainerPort, 0)
	knownPorts := sets.New[int32]()
	for _, listener := range listeners {
		mappedPort := portMapping[listener.Port]
		if !knownPorts.Has(mappedPort) {
			port := coreV1.ContainerPort{
				ContainerPort: mappedPort,
				Protocol:      coreV1.ProtocolTCP,
			}
			ports = append(ports, port)
		}
		knownPorts.Insert(mappedPort)
	}

	probePorts := make(map[int32]coreV1.ContainerPort)
	if rp := getProbePort(container.ReadinessProbe); rp != nil {
		probePorts[*rp] = coreV1.ContainerPort{
			ContainerPort: *rp,
			Protocol:      coreV1.ProtocolTCP,
		}
	}
	if lp := getProbePort(container.LivenessProbe); lp != nil {
		probePorts[*lp] = coreV1.ContainerPort{
			ContainerPort: *lp,
			Protocol:      coreV1.ProtocolTCP,
		}
	}
	if sp := getProbePort(container.LivenessProbe); sp != nil {
		probePorts[*sp] = coreV1.ContainerPort{
			ContainerPort: *sp,
			Protocol:      coreV1.ProtocolTCP,
		}
	}
	ports = append(ports, slices.Collect(maps.Values(probePorts))...)
	container.Ports = ports
}

func getProbePort(probe *coreV1.Probe) *int32 {
	if probe == nil {
		return nil
	}
	if probe.TCPSocket != nil {
		port := probe.TCPSocket.Port
		return &port.IntVal
	}
	if probe.HTTPGet != nil {
		port := probe.HTTPGet.Port
		return &port.IntVal
	}
	return nil
}

// SetServiceType applies the service type from the GatewayClassParameters, with the fields
// Kubernetes accepts for that type only. The API server rejects externalTrafficPolicy outside
// NodePort and LoadBalancer services, and loadBalancerClass outside LoadBalancer services; both
// are cleared otherwise, so that a service moving to ClusterIP drops the values it held before.
func SetServiceType(svc *coreV1.Service, params *gateway.Service) {
	svc.Spec.Type = *params.Type

	switch svc.Spec.Type {
	case coreV1.ServiceTypeLoadBalancer:
		svc.Spec.ExternalTrafficPolicy = params.ExternalTrafficPolicy
		svc.Spec.LoadBalancerClass = params.LoadBalancerClass
	case coreV1.ServiceTypeNodePort:
		svc.Spec.ExternalTrafficPolicy = params.ExternalTrafficPolicy
		svc.Spec.LoadBalancerClass = nil
	default:
		svc.Spec.ExternalTrafficPolicy = ""
		svc.Spec.LoadBalancerClass = nil
	}
}

func setServicePorts(
	svc *coreV1.Service,
	listeners []gwAPIv1.Listener,
	portMapping map[gwAPIv1.PortNumber]int32,
) {
	servicePorts := make([]coreV1.ServicePort, 0)
	knownPortNumbers := sets.New[int32]()
	for _, listener := range listeners {
		portNumber := listener.Port
		if knownPortNumbers.Has(portNumber) {
			continue
		}
		knownPortNumbers.Insert(portNumber)
		servicePort := coreV1.ServicePort{
			Name:       string(listener.Name),
			Port:       portNumber,
			TargetPort: intstr.FromInt32(portMapping[listener.Port]),
			Protocol:   coreV1.ProtocolTCP,
		}
		if svc.Spec.Type == "NodePort" && portNumber >= 30000 {
			servicePort.NodePort = portNumber
		}
		servicePorts = append(servicePorts, servicePort)
	}
	svc.Spec.Ports = servicePorts
}

func setOwnerReference(gw *gwAPIv1.Gateway, obj client.Object) {
	kind := gw.GetObjectKind().GroupVersionKind().Kind
	version := gw.GetObjectKind().GroupVersionKind().GroupVersion().String()
	blockOwnerDeletion := true
	obj.SetOwnerReferences(
		[]metaV1.OwnerReference{
			{
				Kind:               kind,
				APIVersion:         version,
				Name:               gw.GetName(),
				UID:                gw.GetUID(),
				BlockOwnerDeletion: &blockOwnerDeletion,
			},
		},
	)
}

func getHTTPPort(listeners []gwAPIv1.Listener, portMapping map[gwAPIv1.PortNumber]int32) *int32 {
	port := int32(0)
	for _, listener := range listeners {
		if listener.Protocol == gwAPIv1.HTTPProtocolType {
			port = portMapping[listener.Port]
		}
		if port == 0 && listener.Protocol == gwAPIv1.HTTPSProtocolType {
			port = portMapping[listener.Port]
		}
	}
	if port > 0 {
		return &port
	}
	return nil
}

func getServers(
	_ context.Context,
	gw *gateway.Gateway,
	portMapping map[gwAPIv1.PortNumber]int32,
) ([]map[string]any, error) {
	listeners := gw.Object.Spec.Listeners
	statuses := gw.Object.Status.Listeners
	servers := make([]map[string]any, 0)
	knownPorts := sets.New[int32]()
	for i, listener := range listeners {
		if IsKafkaListener(listener) {
			continue
		}

		status := gateway.WrapListenerStatus(&statuses[i])
		if !IsAccepted(status) {
			continue
		}

		serverPort := portMapping[listener.Port]

		if knownPorts.Has(serverPort) {
			continue
		}

		server := make(map[string]any)
		serverType, ok := ProtocolToServerType[listener.Protocol]
		if !ok {
			return nil, fmt.Errorf("unknown server protocol")
		}
		server["type"] = serverType
		server["port"] = serverPort
		server["host"] = "0.0.0.0"

		if listener.TLS != nil {
			server["secured"] = true
			server["ssl"] = buildTLSForPort(gw, listener.Port, portMapping)
		}
		servers = append(servers, server)
		knownPorts.Insert(serverPort)
	}
	return servers, nil
}

func buildTLSForPort(
	gw *gateway.Gateway,
	port gwAPIv1.PortNumber,
	portMapping map[gwAPIv1.PortNumber]int32,
) map[string]any {
	tlsListeners := collectTLSListenersForPort(gw, port, portMapping)

	ssl := make(map[string]any)
	keystore := make(map[string]any)
	keystore["type"] = "pem"

	if len(tlsListeners) == 1 {
		keystore["secret"] = buildKeystoreSecret(tlsListeners[0].TLS.CertificateRefs)
	} else {
		ssl["sni"] = true
		certs := make([]map[string]string, 0, len(tlsListeners))
		for _, l := range tlsListeners {
			certPath := DefaultGatewayCertsPath + string(l.Name) + "/tls.crt"
			keyPath := DefaultGatewayCertsPath + string(l.Name) + "/tls.key"
			certs = append(certs, map[string]string{
				"cert": certPath,
				"key":  keyPath,
			})
		}
		keystore["certificates"] = certs
	}

	ssl["keystore"] = keystore

	if validation := getFrontendValidationForPort(gw.Object, port); validation != nil {
		ssl["clientAuth"] = "required"
		truststore := make(map[string]any)
		truststore["type"] = "pem"
		truststore["path"] = buildCAPath(gw.Object, port)
		ssl["truststore"] = truststore
	}

	return ssl
}

func getFrontendValidationForPort(gw *gwAPIv1.Gateway, port gwAPIv1.PortNumber) *gwAPIv1.FrontendTLSValidation {
	if gw.Spec.TLS == nil || gw.Spec.TLS.Frontend == nil {
		return nil
	}

	frontend := gw.Spec.TLS.Frontend

	for _, pp := range frontend.PerPort {
		if pp.Port == port {
			return pp.TLS.Validation
		}
	}

	return frontend.Default.Validation
}

func buildCAPath(gw *gwAPIv1.Gateway, port gwAPIv1.PortNumber) string {
	for _, l := range gw.Spec.Listeners {
		if l.Port == port && l.Protocol == gwAPIv1.HTTPSProtocolType {
			return DefaultGatewayCAPath + string(l.Name) + "/ca.crt"
		}
	}
	return DefaultGatewayCAPath + "default/ca.crt"
}

func collectTLSListenersForPort(
	gw *gateway.Gateway,
	port gwAPIv1.PortNumber,
	portMapping map[gwAPIv1.PortNumber]int32,
) []gwAPIv1.Listener {
	targetPort := portMapping[port]
	var result []gwAPIv1.Listener
	for i, l := range gw.Object.Spec.Listeners {
		if IsKafkaListener(l) {
			continue
		}
		if portMapping[l.Port] != targetPort {
			continue
		}
		if l.TLS == nil {
			continue
		}
		status := gateway.WrapListenerStatus(&gw.Object.Status.Listeners[i])
		if !IsAccepted(status) {
			continue
		}
		result = append(result, l)
	}
	return result
}

func getKafkaServer(
	gw *gateway.Gateway,
	params *v1alpha1.GatewayClassParameters,
	portMapping map[gwAPIv1.PortNumber]int32,
) map[string]any {
	if !HasKafkaEnabled(params) {
		return yaml.Kafka.Object
	}

	kafkaListener := GetKafkaListener(gw.Object)
	if kafkaListener == nil {
		return yaml.Kafka.Object
	}

	kafkaStatus := gateway.WrapListenerStatus(GetKafkaListenerStatus(gw))
	if !IsAccepted(kafkaStatus) {
		return yaml.Kafka.Object
	}

	kafka := yaml.Kafka.DeepCopy()

	kafka.Put("enabled", true)

	kafkaParams := params.Spec.Gravitee.Kafka

	routingHostModeParams := kafkaParams.RoutingHostMode
	kafka.Put(
		"routingHostMode",
		map[string]any{
			"defaultPort":            portMapping[kafkaListener.Port],
			"brokerDomainPattern":    routingHostModeParams.BokerDomainPattern,
			"bootstrapDomainPattern": routingHostModeParams.BootstrapDomainPattern,
		},
	)

	kafka.Put("port", kafkaListener.Port)

	kafka.Put(
		"ssl",
		buildTLS(*kafkaListener),
	)

	return kafka.Object
}

func buildTLS(listener gwAPIv1.Listener) map[string]any {
	tls := listener.TLS
	ssl := make(map[string]any)
	keystore := make(map[string]any)
	keystore["type"] = "pem"
	keystore["secret"] = buildKeystoreSecret(tls.CertificateRefs)
	ssl["keystore"] = keystore
	return ssl
}

func buildKeystoreSecret(certificateRefs []gwAPIv1.SecretObjectReference) string {
	ref := certificateRefs[0]
	return "secret://kubernetes/" + string(ref.Name)
}

func mergePodTemplates(base, patch *coreV1.PodTemplateSpec) (*coreV1.PodTemplateSpec, error) {
	if patch == nil {
		return base, nil
	}

	acceptUserConflictingChanges(base, patch)

	baseBytes, err := json.Marshal(base)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JSON for base %s: %w", base.Name, err)
	}

	patchBytes, err := json.Marshal(patch)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JSON for patch %s: %w", patch.Name, err)
	}

	jsonResultBytes, err := patchUtil.StrategicMergePatch(baseBytes, patchBytes, &coreV1.PodTemplateSpec{})
	if err != nil {
		return nil, fmt.Errorf("failed to generate merge patch for %s: %w", base.Name, err)
	}

	patchResult := base.DeepCopy()
	if err := json.Unmarshal(jsonResultBytes, patchResult); err != nil {
		return nil, fmt.Errorf("failed to unmarshal merged %s: %w", base.Name, err)
	}

	return patchResult, nil
}

func acceptUserConflictingChanges(tmpl *coreV1.PodTemplateSpec, userTmpl *coreV1.PodTemplateSpec) {
	if userTmpl == nil {
		return
	}

	for i := range userTmpl.Spec.Containers {
		uC := &userTmpl.Spec.Containers[i]
		for j := range tmpl.Spec.Containers {
			c := &tmpl.Spec.Containers[j]
			if c.Name == uC.Name {
				givePrecedenceToUserProbes(c, uC)
			}
		}
	}
}

func givePrecedenceToUserProbes(container *coreV1.Container, userContainer *coreV1.Container) {
	givePrecedenceToUserProbe(container.StartupProbe, userContainer.StartupProbe)
	givePrecedenceToUserProbe(container.ReadinessProbe, userContainer.ReadinessProbe)
	givePrecedenceToUserProbe(container.LivenessProbe, userContainer.LivenessProbe)
}

func givePrecedenceToUserProbe(probe *coreV1.Probe, userProbe *coreV1.Probe) {
	switch {
	case userProbe == nil || probe == nil:
		return
	case userProbe.Exec != nil:
		probe.Exec = userProbe.Exec
		probe.GRPC = nil
		probe.HTTPGet = nil
		probe.TCPSocket = nil
	case userProbe.GRPC != nil:
		probe.GRPC = userProbe.GRPC
		probe.Exec = nil
		probe.HTTPGet = nil
		probe.TCPSocket = nil
	case userProbe.HTTPGet != nil:
		probe.HTTPGet = userProbe.HTTPGet
		probe.Exec = nil
		probe.GRPC = nil
		probe.TCPSocket = nil
	case userProbe.TCPSocket != nil:
		probe.TCPSocket = userProbe.TCPSocket
		probe.Exec = nil
		probe.GRPC = nil
		probe.HTTPGet = nil
	}
}

func getGatewayConfigMapName(gwName string) string {
	return GatewayConfigMapPrefix + gwName
}

func getUserGatewayConfigMapName(gwName string) string {
	return "user-" + GatewayConfigMapPrefix + gwName
}

func getPEMRegistryConfigMapName(gwName string) string {
	return PEMRegistryConfigMapPrefix + gwName
}

func mapPorts(gw *gwAPIv1.Gateway) map[gwAPIv1.PortNumber]int32 {
	listenerToInternal := make(map[gwAPIv1.PortNumber]int32)
	for _, l := range gw.Spec.Listeners {
		listenerToInternal[l.Port] = ensureBindablePort(gw, l.Port)
	}
	return listenerToInternal
}

func getListenerPorts(gw *gwAPIv1.Gateway) sets.Set[int32] {
	ports := sets.New[int32]()
	for _, l := range gw.Spec.Listeners {
		ports.Insert(l.Port)
	}
	return ports
}

func ensureBindablePort(
	gw *gwAPIv1.Gateway, port gwAPIv1.PortNumber,
) int32 {
	if port > portMin {
		return port
	}
	return ensureBindableWithNoConflict(port, getListenerPorts(gw))
}

func ensureBindableWithNoConflict(
	port int32,
	listenerPorts sets.Set[int32],
) int32 {
	bindable := port + portMin
	if listenerPorts.Has(bindable) {
		return ensureBindableWithNoConflict(bindable+1, listenerPorts)
	}
	return bindable
}

func getInfrastructureMetadata(gw *gateway.Gateway) (map[string]string, map[string]string) {
	labels := make(map[string]string)
	annotations := make(map[string]string)
	if gw.Object.Spec.Infrastructure == nil {
		return labels, annotations
	}
	for k, v := range gw.Object.Spec.Infrastructure.Labels {
		labels[string(k)] = string(v)
	}
	for k, v := range gw.Object.Spec.Infrastructure.Annotations {
		annotations[string(k)] = string(v)
	}
	return labels, annotations
}

func applyInfrastructureMetadata(obj client.Object, labels, annotations map[string]string) {
	if len(labels) > 0 {
		existing := obj.GetLabels()
		if existing == nil {
			existing = make(map[string]string)
		}
		maps.Copy(existing, labels)
		obj.SetLabels(existing)
	}
	if len(annotations) > 0 {
		existing := obj.GetAnnotations()
		if existing == nil {
			existing = make(map[string]string)
		}
		maps.Copy(existing, annotations)
		obj.SetAnnotations(existing)
	}
}

func applyInfrastructureMetadataToPodTemplate(
	template *coreV1.PodTemplateSpec,
	labels, annotations map[string]string,
) {
	if len(labels) > 0 {
		if template.Labels == nil {
			template.Labels = make(map[string]string)
		}
		maps.Copy(template.Labels, labels)
	}
	if len(annotations) > 0 {
		if template.Annotations == nil {
			template.Annotations = make(map[string]string)
		}
		maps.Copy(template.Annotations, annotations)
	}
}
