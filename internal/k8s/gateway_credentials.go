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
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"slices"
	"strings"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/gateway"
	coreV1 "k8s.io/api/core/v1"
	kErrors "k8s.io/apimachinery/pkg/api/errors"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

const (
	// TechnicalAPIUser is the user of the gateway technical API (services.core.http) the probes call.
	TechnicalAPIUser = "admin"
	// TechnicalAPIPasswordKey is the key of the password in the Secret of each Gateway.
	TechnicalAPIPasswordKey = "password"
	// TechnicalAPIPasswordEnv overrides services.core.http.authentication.users.admin of the gateway.
	TechnicalAPIPasswordEnv = "gravitee_services_core_http_authentication_users_admin"

	authorizationHeader      = "Authorization"
	technicalAPISecretSuffix = "-technical-api"
	technicalAPIPasswordSize = 32
)

// TechnicalAPISecretName is the name of the Secret holding the technical API password of a Gateway.
func TechnicalAPISecretName(gatewayName string) string {
	return GatewayResourceName(gatewayName) + technicalAPISecretSuffix
}

// IsTechnicalAPISecret reports whether secret is the technical API Secret of gw.
func IsTechnicalAPISecret(secret *coreV1.Secret, gw *gwAPIv1.Gateway) bool {
	return secret.Namespace == gw.Namespace && secret.Name == TechnicalAPISecretName(gw.Name)
}

// EnsureTechnicalAPISecret returns the technical API password of gw, creating its Secret with a random
// password the first time. An existing password is never changed.
func EnsureTechnicalAPISecret(ctx context.Context, gw *gateway.Gateway) (string, error) {
	key := types.NamespacedName{Namespace: gw.Object.Namespace, Name: TechnicalAPISecretName(gw.Object.Name)}
	secret := &coreV1.Secret{}
	err := GetClient().Get(ctx, key, secret)
	if err == nil {
		if password := string(secret.Data[TechnicalAPIPasswordKey]); password != "" {
			return password, nil
		}
		return "", fmt.Errorf("secret [%s] has no %s key", key, TechnicalAPIPasswordKey)
	}
	if !kErrors.IsNotFound(err) {
		return "", err
	}

	password, err := randomPassword()
	if err != nil {
		return "", err
	}
	secret = &coreV1.Secret{
		ObjectMeta: metaV1.ObjectMeta{
			Name:      key.Name,
			Namespace: key.Namespace,
			Labels:    GwAPIv1GatewayMetadataLabels(gw.Object.Name),
		},
		Type: coreV1.SecretTypeOpaque,
		Data: map[string][]byte{TechnicalAPIPasswordKey: []byte(password)},
	}
	setOwnerReference(gw.Object, secret)
	if err := GetClient().Create(ctx, secret); err != nil {
		return "", err
	}
	return password, nil
}

func randomPassword() (string, error) {
	raw := make([]byte, technicalAPIPasswordSize)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// SetTechnicalAPICredentials points the gateway container at the password of its Secret and makes the
// probes calling the technical API send it. A template whose gateway container already sets the
// password variable is left unchanged: its credentials belong to the user.
func SetTechnicalAPICredentials(template *coreV1.PodTemplateSpec, secretName, password string) {
	for i := range template.Spec.Containers {
		container := &template.Spec.Containers[i]
		if container.Name != GatewayContainerName || setsTechnicalAPIPassword(container) {
			continue
		}
		container.Env = append(container.Env, coreV1.EnvVar{
			Name: TechnicalAPIPasswordEnv,
			ValueFrom: &coreV1.EnvVarSource{
				SecretKeyRef: &coreV1.SecretKeySelector{
					LocalObjectReference: coreV1.LocalObjectReference{Name: secretName},
					Key:                  TechnicalAPIPasswordKey,
				},
			},
		})
		header := "Basic " + base64.StdEncoding.EncodeToString([]byte(TechnicalAPIUser+":"+password))
		for _, probe := range []*coreV1.Probe{container.LivenessProbe, container.ReadinessProbe, container.StartupProbe} {
			if probe != nil && probe.HTTPGet != nil && isTechnicalAPIPort(container, probe.HTTPGet.Port) {
				setTechnicalAPIAuthorization(probe.HTTPGet, header)
			}
		}
	}
}

func setsTechnicalAPIPassword(container *coreV1.Container) bool {
	for _, env := range container.Env {
		if strings.EqualFold(env.Name, TechnicalAPIPasswordEnv) {
			return true
		}
	}
	return false
}

// isTechnicalAPIPort reports whether port, a number or the name of a port of container, is the
// technical API port.
func isTechnicalAPIPort(container *coreV1.Container, port intstr.IntOrString) bool {
	if port.Type == intstr.Int {
		return port.IntValue() == DefaultProbePort
	}
	for _, p := range container.Ports {
		if p.Name == port.StrVal {
			return p.ContainerPort == DefaultProbePort
		}
	}
	return false
}

// setTechnicalAPIAuthorization sets the Authorization header of action, whose name HTTP compares without
// case: it takes the place of the first one, and any other is dropped.
func setTechnicalAPIAuthorization(action *coreV1.HTTPGetAction, value string) {
	header := coreV1.HTTPHeader{Name: authorizationHeader, Value: value}
	isAuthorization := func(h coreV1.HTTPHeader) bool { return strings.EqualFold(h.Name, authorizationHeader) }

	first := slices.IndexFunc(action.HTTPHeaders, isAuthorization)
	if first < 0 {
		action.HTTPHeaders = append(action.HTTPHeaders, header)
		return
	}
	others := slices.DeleteFunc(slices.Clone(action.HTTPHeaders[first+1:]), isAuthorization)
	action.HTTPHeaders = append(append(action.HTTPHeaders[:first:first], header), others...)
}
