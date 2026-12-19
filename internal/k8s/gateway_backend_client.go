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
	"errors"
	"fmt"
	"slices"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/gateway"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/hash"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/log"
	appV1 "k8s.io/api/apps/v1"
	coreV1 "k8s.io/api/core/v1"
	kErrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

// ErrGatewayNotReady asks for a requeue: what the reconcile needs from a Gateway is not there yet.
var ErrGatewayNotReady = errors.New("gateway status not ready, requeue required")

// InvalidClientCertificateError says why a Gateway's backend client certificate cannot be used.
// Its message is reported on the Gateway's ResolvedRefs condition.
type InvalidClientCertificateError struct {
	message string
}

func (e *InvalidClientCertificateError) Error() string {
	return e.message
}

func invalidClientCertificate(format string, args ...any) error {
	return &InvalidClientCertificateError{message: "ClientCertificateRef " + fmt.Sprintf(format, args...)}
}

func backendClientCertificateRef(gw *gwAPIv1.Gateway) *gwAPIv1.SecretObjectReference {
	if gw.Spec.TLS == nil || gw.Spec.TLS.Backend == nil {
		return nil
	}
	return gw.Spec.TLS.Backend.ClientCertificateRef
}

// ResolveBackendClientCertificate returns the Secret named by the Gateway's
// spec.tls.backend.clientCertificateRef, or nil when the Gateway sets none. It returns an
// InvalidClientCertificateError when the ref cannot be used. The Gateway's status, its pod and
// the endpoints of its routes all rely on it, so that an endpoint never names files that the
// gateway pod does not mount.
func ResolveBackendClientCertificate(ctx context.Context, gw *gwAPIv1.Gateway) (*coreV1.Secret, error) {
	ref := backendClientCertificateRef(gw)
	if ref == nil {
		return nil, nil
	}
	if HasInvalidSecretGroup(*ref) {
		return nil, invalidClientCertificate("group [%s] is invalid", *ref.Group)
	}
	if HasInvalidSecretKind(*ref) {
		return nil, invalidClientCertificate("kind [%s] is invalid", *ref.Kind)
	}
	// The gateway pod mounts the Secret, so it must be in the Gateway namespace.
	if ref.Namespace != nil && string(*ref.Namespace) != gw.Namespace {
		return nil, invalidClientCertificate("must be in the Gateway namespace")
	}

	key := client.ObjectKey{Namespace: gw.Namespace, Name: string(ref.Name)}
	secret := &coreV1.Secret{}
	if err := GetClient().Get(ctx, key, secret); kErrors.IsNotFound(err) {
		return nil, invalidClientCertificate("secret [%s] not found", key)
	} else if err != nil {
		return nil, err
	}
	if IsMalformedTLSSecret(secret) {
		return nil, invalidClientCertificate("secret [%s] is malformed", key)
	}
	return secret, nil
}

// IsBackendClientCertificate reports whether the Gateway's clientCertificateRef names the Secret.
func IsBackendClientCertificate(gw *gwAPIv1.Gateway, secret *coreV1.Secret) bool {
	ref := backendClientCertificateRef(gw)
	return ref != nil && gw.Namespace == secret.Namespace && IsSecretRef(secret, *ref)
}

// BackendClientKeyStore returns the PEM key store an HTTPRoute endpoint uses to present the
// backend client certificate of its Gateway, or nil. Only parents that accepted the route count,
// and only the target Gateway when it is set. The key store names the files the gateway pod mounts
// and never carries their content. It comes with ErrGatewayNotReady while a pod of one of these
// Gateways still runs without the files: that pod would fail every request to the backend.
func BackendClientKeyStore(
	ctx context.Context, route *gwAPIv1.HTTPRoute, target *gwAPIv1.Gateway,
) (map[string]any, error) {
	var notReady error
	found := false
	for _, ref := range route.Spec.ParentRefs {
		if !IsGatewayKind(ref) {
			continue
		}
		if status := FindRouteParentStatus(route, ref); status == nil ||
			!IsAccepted(gateway.WrapRouteParentStatus(status)) {
			continue
		}
		gw, err := ResolveGateway(ctx, route.ObjectMeta, ref)
		if err != nil {
			continue
		}
		if target != nil && client.ObjectKeyFromObject(gw) != client.ObjectKeyFromObject(target) {
			continue
		}
		secret, err := ResolveBackendClientCertificate(ctx, gw)
		if invalid := (*InvalidClientCertificateError)(nil); errors.As(err, &invalid) {
			log.Debug(ctx, "Skipping Gateway backend client certificate", "gateway", gw.Name, "reason", err.Error())
			continue
		}
		if err != nil {
			return nil, err
		}
		if secret == nil {
			continue
		}
		if mounted, err := isBackendClientCertificateMounted(ctx, gw, secret); err != nil {
			return nil, err
		} else if !mounted {
			notReady = fmt.Errorf(
				"pods of gateway [%s/%s] do not mount the backend client certificate yet: %w",
				gw.Namespace, gw.Name, ErrGatewayNotReady,
			)
		}
		found = true
	}
	if !found {
		return nil, nil
	}
	return map[string]any{
		"type":     "PEM",
		"certPath": DefaultGatewayBackendClientCertPath + coreV1.TLSCertKey,
		"keyPath":  DefaultGatewayBackendClientCertPath + coreV1.TLSPrivateKeyKey,
	}, notReady
}

// isBackendClientCertificateMounted reports whether no gateway pod runs without the certificate:
// the Deployment mounts it, and no replica of an earlier pod template remains.
func isBackendClientCertificateMounted(
	ctx context.Context, gw *gwAPIv1.Gateway, secret *coreV1.Secret,
) (bool, error) {
	deployment := &appV1.Deployment{}
	key := client.ObjectKey{Namespace: gw.Namespace, Name: GatewayResourceName(gw.Name)}
	if err := GetClient().Get(ctx, key, deployment); kErrors.IsNotFound(err) {
		return true, nil
	} else if err != nil {
		return false, err
	}
	if !slices.ContainsFunc(deployment.Spec.Template.Spec.Volumes, func(v coreV1.Volume) bool {
		return v.Name == backendClientCertVolumeName && v.Secret != nil && v.Secret.SecretName == secret.Name
	}) {
		return false, nil
	}
	status := deployment.Status
	return status.ObservedGeneration >= deployment.Generation && status.UpdatedReplicas == status.Replicas, nil
}

// mountBackendClientCertificate mounts the Gateway's backend client certificate, if it has a valid
// one. The gateway reads the files when it loads an API, so the pod template also carries a hash of
// the certificate: pods are replaced when the Secret appears or is rotated.
func mountBackendClientCertificate(
	ctx context.Context, gw *gateway.Gateway, template *coreV1.PodTemplateSpec,
) error {
	secret, err := ResolveBackendClientCertificate(ctx, gw.Object)
	if invalid := (*InvalidClientCertificateError)(nil); errors.As(err, &invalid) {
		return nil
	}
	if err != nil || secret == nil {
		return err
	}

	template.Spec.Volumes = append(template.Spec.Volumes, coreV1.Volume{
		Name: backendClientCertVolumeName,
		VolumeSource: coreV1.VolumeSource{
			Secret: &coreV1.SecretVolumeSource{
				SecretName:  secret.Name,
				DefaultMode: &DefaultVolumeSourceMode,
			},
		},
	})
	for i := range template.Spec.Containers {
		container := &template.Spec.Containers[i]
		if container.Name == GatewayContainerName {
			container.VolumeMounts = append(container.VolumeMounts, coreV1.VolumeMount{
				Name:      backendClientCertVolumeName,
				MountPath: DefaultGatewayBackendClientCertPath,
				ReadOnly:  true,
			})
		}
	}
	if template.Annotations == nil {
		template.Annotations = make(map[string]string)
	}
	template.Annotations[BackendClientCertAnnotation] = hash.Calculate(string(secret.Data[coreV1.TLSCertKey]))
	return nil
}
