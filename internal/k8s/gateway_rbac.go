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
	"strings"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/gateway"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	rbacV1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	kErrors "k8s.io/apimachinery/pkg/api/errors"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	util "sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

const (
	GatewayClusterRBACPrefix = "gko-gateway-"
	GatewayNamespaceLabelKey = "gravitee.io/gateway-namespace"
	GatewayNameLabelKey      = "gravitee.io/gateway-name"
)

// ErrGatewayRBACConflict is returned when an RBAC object the operator would write for a Gateway
// already exists and was not created for that Gateway.
var ErrGatewayRBACConflict = errors.New("already exists and is not managed by this Gateway")

// legacyGatewayRule is the rule of the ClusterRole older versions created for each Gateway.
var legacyGatewayRule = rbacV1.PolicyRule{
	APIGroups: []string{""},
	Verbs:     readVerbs(),
	Resources: []string{"configmaps", "secrets"},
}

// GatewaySecretsRole grants the Gateway's service account read access to the certificate
// Secrets of its accepted TLS listeners, in the Gateway namespace. Without any such Secret the role
// has no rule: an empty resourceNames list would grant every Secret of the namespace.
func GatewaySecretsRole(gw *gateway.Gateway) *rbacV1.Role {
	role := &rbacV1.Role{
		ObjectMeta: metaV1.ObjectMeta{
			Name:      GatewayResourceName(gw.Object.Name),
			Namespace: gw.Object.Namespace,
		},
	}
	if names := listenerCertificateNames(gw); len(names) > 0 {
		role.Rules = []rbacV1.PolicyRule{
			{
				APIGroups:     []string{""},
				Resources:     []string{"secrets"},
				ResourceNames: names,
				Verbs:         readVerbs(),
			},
		}
	}
	setOwnerReference(gw.Object, role)
	return role
}

func GatewaySecretsRoleBinding(gw *gateway.Gateway) *rbacV1.RoleBinding {
	binding := &rbacV1.RoleBinding{
		ObjectMeta: metaV1.ObjectMeta{
			Name:      GatewayResourceName(gw.Object.Name),
			Namespace: gw.Object.Namespace,
		},
		Subjects: gatewaySubjects(gw),
		RoleRef: rbacV1.RoleRef{
			APIGroup: rbacV1.GroupName,
			Kind:     "Role",
			Name:     GatewayResourceName(gw.Object.Name),
		},
	}
	setOwnerReference(gw.Object, binding)
	return binding
}

// GatewayConfigMapsClusterRole grants read access to ConfigMaps in every namespace, which the
// gateway's Kubernetes sync lists by label to load API definitions. It is named after the
// Gateway UID and carries no owner reference: garbage collection ignores a namespaced owner
// on a cluster-scoped object, so DeleteGatewayClusterRBAC removes it.
func GatewayConfigMapsClusterRole(gw *gateway.Gateway) *rbacV1.ClusterRole {
	return &rbacV1.ClusterRole{
		ObjectMeta: gatewayClusterRBACMeta(gw),
		Rules: []rbacV1.PolicyRule{
			{
				APIGroups: []string{""},
				Resources: []string{"configmaps"},
				Verbs:     readVerbs(),
			},
		},
	}
}

func GatewayConfigMapsClusterRoleBinding(gw *gateway.Gateway) *rbacV1.ClusterRoleBinding {
	return &rbacV1.ClusterRoleBinding{
		ObjectMeta: gatewayClusterRBACMeta(gw),
		Subjects:   gatewaySubjects(gw),
		RoleRef: rbacV1.RoleRef{
			APIGroup: rbacV1.GroupName,
			Kind:     "ClusterRole",
			Name:     GatewayClusterRBACName(gw),
		},
	}
}

func GatewayClusterRBACName(gw *gateway.Gateway) string {
	return GatewayClusterRBACPrefix + string(gw.Object.UID)
}

// DeployGatewayRBAC writes the role and binding objects of a Gateway as two pairs: the Secrets
// Role and its RoleBinding, the ConfigMap ClusterRole and its ClusterRoleBinding. A pair is
// written even when the other one is refused as not managed by this Gateway; the refusals are
// returned together. Any other error is returned at once.
//
// The cluster-wide objects that older versions named after the Gateway are removed once the
// ConfigMap pair is written, so the gateway keeps reading API definitions in between. A refused
// Secrets Role does not keep them: they read every Secret of the cluster, and the gateway
// reports Programmed=False until the Role is cleared.
func DeployGatewayRBAC(ctx context.Context, gw *gateway.Gateway) error {
	var conflicts []error

	_, err := writeGatewayRBACPair(ctx, gw, GatewaySecretsRole(gw), GatewaySecretsRoleBinding(gw))
	if err = collectConflict(&conflicts, err); err != nil {
		return err
	}

	written, err := writeGatewayRBACPair(
		ctx, gw, GatewayConfigMapsClusterRole(gw), GatewayConfigMapsClusterRoleBinding(gw),
	)
	if err = collectConflict(&conflicts, err); err != nil {
		return err
	}

	if written {
		if err := deleteLegacyGatewayClusterRBAC(ctx, gw); err != nil {
			return err
		}
	}
	return errors.Join(conflicts...)
}

// collectConflict appends err to conflicts when it is an ErrGatewayRBACConflict, and returns
// any other error.
func collectConflict(conflicts *[]error, err error) error {
	if errors.Is(err, ErrGatewayRBACConflict) {
		*conflicts = append(*conflicts, err)
		return nil
	}
	return err
}

// writeGatewayRBACPair writes a role, then the binding that points to it, and reports whether
// both were written. When the role is refused, the binding is not written, and a binding
// created earlier for this Gateway is deleted: the service account is never bound to a role
// the operator does not manage.
func writeGatewayRBACPair(ctx context.Context, gw *gateway.Gateway, role, binding client.Object) (bool, error) {
	if err := CreateOrUpdateGatewayRBAC(ctx, gw, role); err != nil {
		if errors.Is(err, ErrGatewayRBACConflict) {
			if delErr := deleteGatewayRBAC(ctx, gw, binding); delErr != nil {
				return false, delErr
			}
		}
		return false, err
	}
	if err := CreateOrUpdateGatewayRBAC(ctx, gw, binding); err != nil {
		return false, err
	}
	return true, nil
}

// CreateOrUpdateGatewayRBAC creates obj, or updates it when it was created for this Gateway.
// An existing object created for anything else is left unchanged and ErrGatewayRBACConflict
// is returned.
func CreateOrUpdateGatewayRBAC(ctx context.Context, gw *gateway.Gateway, obj client.Object) error {
	existing, ok := obj.DeepCopyObject().(client.Object)
	if !ok {
		return fmt.Errorf("unexpected RBAC object type %T", obj)
	}
	err := GetClient().Get(ctx, client.ObjectKeyFromObject(obj), existing)
	if kErrors.IsNotFound(err) {
		return GetClient().Create(ctx, obj)
	}
	if err != nil {
		return err
	}
	if !isGatewayRBAC(gw, existing) {
		return fmt.Errorf("%s %s %w", rbacKind(obj), rbacRef(obj), ErrGatewayRBACConflict)
	}
	if roleRefChanged(existing, obj) {
		if err := GetClient().Delete(ctx, existing); client.IgnoreNotFound(err) != nil {
			return err
		}
		return GetClient().Create(ctx, obj)
	}
	obj.SetResourceVersion(existing.GetResourceVersion())
	return GetClient().Update(ctx, obj)
}

// deleteGatewayRBAC deletes the object named like obj when it was created for this Gateway.
func deleteGatewayRBAC(ctx context.Context, gw *gateway.Gateway, obj client.Object) error {
	existing, ok := obj.DeepCopyObject().(client.Object)
	if !ok {
		return fmt.Errorf("unexpected RBAC object type %T", obj)
	}
	err := GetClient().Get(ctx, client.ObjectKeyFromObject(obj), existing)
	if kErrors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !isGatewayRBAC(gw, existing) {
		return nil
	}
	return client.IgnoreNotFound(GetClient().Delete(ctx, existing))
}

// DeleteGatewayClusterRBAC deletes the cluster-wide role and binding of a Gateway, and the
// ones that older versions named after the Gateway. The first two are deleted by name, whatever
// their labels: the name holds the UID of the Gateway, so nothing else uses it. Reading them first
// could miss objects the cache does not hold yet, and leave them behind.
func DeleteGatewayClusterRBAC(ctx context.Context, gw *gateway.Gateway) error {
	name := GatewayClusterRBACName(gw)
	for _, obj := range []client.Object{
		&rbacV1.ClusterRoleBinding{ObjectMeta: metaV1.ObjectMeta{Name: name}},
		&rbacV1.ClusterRole{ObjectMeta: metaV1.ObjectMeta{Name: name}},
	} {
		if err := GetClient().Delete(ctx, obj); client.IgnoreNotFound(err) != nil {
			return err
		}
	}
	return deleteLegacyGatewayClusterRBAC(ctx, gw)
}

// EnsureGatewayFinalizer saves the finalizer of a Gateway. It runs before any cluster-scoped
// object is created for it: garbage collection does not remove those, so a Gateway deleted
// without the finalizer would leave them behind.
func EnsureGatewayFinalizer(ctx context.Context, gw *gateway.Gateway) error {
	if !util.AddFinalizer(gw.Object, core.GatewayFinalizer) {
		return nil
	}
	return GetClient().Update(ctx, gw.Object)
}

// MigrateLegacyGatewayRBAC removes the cluster-wide objects that older versions named after the
// Gateway, whether or not the Gateway is going to be programmed. When they still bind its service
// account, a gateway deployed by an older version may be running: the ConfigMap pair is written
// first, so it keeps reading API definitions. When that pair is refused, they are left in place
// and DeployGatewayRBAC reports the refusal.
func MigrateLegacyGatewayRBAC(ctx context.Context, gw *gateway.Gateway) error {
	binding := &rbacV1.ClusterRoleBinding{}
	err := GetClient().Get(ctx, client.ObjectKey{Name: gw.Object.Name}, binding)
	if client.IgnoreNotFound(err) != nil {
		return err
	}
	if err == nil && isLegacyGatewayBinding(gw, binding) {
		_, err := writeGatewayRBACPair(
			ctx, gw, GatewayConfigMapsClusterRole(gw), GatewayConfigMapsClusterRoleBinding(gw),
		)
		if errors.Is(err, ErrGatewayRBACConflict) {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return deleteLegacyGatewayClusterRBAC(ctx, gw)
}

// FinalizeGateway deletes the cluster-scoped RBAC objects of a Gateway, which garbage collection
// does not remove, then releases its finalizer. On error the finalizer is kept.
func FinalizeGateway(ctx context.Context, gw *gateway.Gateway) error {
	if err := DeleteGatewayClusterRBAC(ctx, gw); err != nil {
		return err
	}
	util.RemoveFinalizer(gw.Object, core.GatewayFinalizer)
	return nil
}

// SetGatewayRBACConflict reports an ErrGatewayRBACConflict as Programmed=False with reason
// Invalid, its refusals on one line, and tells whether err was one.
func SetGatewayRBACConflict(gw *gateway.Gateway, err error) bool {
	if !errors.Is(err, ErrGatewayRBACConflict) {
		return false
	}
	SetCondition(
		gw,
		NewGatewayProgrammedConditionBuilder(gw.Object.Generation).
			Reason(string(gwAPIv1.GatewayReasonInvalid)).
			Message(strings.ReplaceAll(err.Error(), "\n", "; ")).
			Build(),
	)
	return true
}

// deleteLegacyGatewayClusterRBAC removes what older versions created for a Gateway of this name:
// a ClusterRole and a ClusterRoleBinding named after it, owned by a Gateway of that name, the
// binding pointing to the role. A Gateway deleted and recreated under the same name is covered:
// any UID of the owner matches.
//
// A binding whose only subject is this Gateway's service account is deleted. A binding that also
// binds other subjects keeps them and loses this Gateway's service account. The role is deleted
// when it holds only the rule older versions wrote and no binding of that name points to it any
// more. Anything else with that name is left alone.
func deleteLegacyGatewayClusterRBAC(ctx context.Context, gw *gateway.Gateway) error {
	key := client.ObjectKey{Name: gw.Object.Name}

	binding := &rbacV1.ClusterRoleBinding{}
	err := GetClient().Get(ctx, key, binding)
	if client.IgnoreNotFound(err) != nil {
		return err
	}
	bindingLeft := err == nil
	if bindingLeft {
		if bindingLeft, err = unbindLegacyGatewayClusterRBAC(ctx, gw, binding); err != nil {
			return err
		}
	}

	role := &rbacV1.ClusterRole{}
	err = GetClient().Get(ctx, key, role)
	if kErrors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if (bindingLeft && binding.RoleRef == legacyGatewayRoleRef(gw)) || !isLegacyGatewayRole(gw, role) {
		return nil
	}
	return client.IgnoreNotFound(GetClient().Delete(ctx, role))
}

// unbindLegacyGatewayClusterRBAC removes this Gateway's service account from a binding older
// versions created, deleting the binding when it was the only subject, and reports whether the
// binding is left.
func unbindLegacyGatewayClusterRBAC(
	ctx context.Context,
	gw *gateway.Gateway,
	binding *rbacV1.ClusterRoleBinding,
) (bool, error) {
	if !isLegacyGatewayBinding(gw, binding) {
		return true, nil
	}
	subject := gatewaySubjects(gw)[0]
	others := slices.DeleteFunc(slices.Clone(binding.Subjects), func(s rbacV1.Subject) bool {
		return s == subject
	})
	if len(others) == 0 {
		return false, client.IgnoreNotFound(GetClient().Delete(ctx, binding))
	}
	binding.Subjects = others
	return true, GetClient().Update(ctx, binding)
}

// isLegacyGatewayBinding tells whether an older version created the binding for a Gateway of this
// name, and it still binds this Gateway's service account.
func isLegacyGatewayBinding(gw *gateway.Gateway, binding *rbacV1.ClusterRoleBinding) bool {
	return hasGatewayOwnerNamed(binding, gw.Object.Name) &&
		binding.RoleRef == legacyGatewayRoleRef(gw) &&
		slices.Contains(binding.Subjects, gatewaySubjects(gw)[0])
}

func legacyGatewayRoleRef(gw *gateway.Gateway) rbacV1.RoleRef {
	return rbacV1.RoleRef{APIGroup: rbacV1.GroupName, Kind: "ClusterRole", Name: gw.Object.Name}
}

func isLegacyGatewayRole(gw *gateway.Gateway, role *rbacV1.ClusterRole) bool {
	return hasGatewayOwnerNamed(role, gw.Object.Name) &&
		equality.Semantic.DeepEqual(role.Rules, []rbacV1.PolicyRule{legacyGatewayRule})
}

func hasGatewayOwnerNamed(obj client.Object, name string) bool {
	for _, ref := range obj.GetOwnerReferences() {
		if ref.Kind == "Gateway" && ref.Name == name &&
			strings.HasPrefix(ref.APIVersion, gwAPIv1.GroupName+"/") {
			return true
		}
	}
	return false
}

func isGatewayRBAC(gw *gateway.Gateway, obj client.Object) bool {
	switch obj.(type) {
	case *rbacV1.ClusterRole, *rbacV1.ClusterRoleBinding:
		labels := obj.GetLabels()
		return obj.GetName() == GatewayClusterRBACName(gw) &&
			labels[GatewayNamespaceLabelKey] == gw.Object.Namespace &&
			labels[GatewayNameLabelKey] == GatewayResourceName(gw.Object.Name)
	default:
		return IsGatewayDependent(gw, obj)
	}
}

func roleRefChanged(existing, desired client.Object) bool {
	switch e := existing.(type) {
	case *rbacV1.RoleBinding:
		d, ok := desired.(*rbacV1.RoleBinding)
		return ok && e.RoleRef != d.RoleRef
	case *rbacV1.ClusterRoleBinding:
		d, ok := desired.(*rbacV1.ClusterRoleBinding)
		return ok && e.RoleRef != d.RoleRef
	default:
		return false
	}
}

func rbacKind(obj client.Object) string {
	switch obj.(type) {
	case *rbacV1.Role:
		return "Role"
	case *rbacV1.RoleBinding:
		return "RoleBinding"
	case *rbacV1.ClusterRole:
		return "ClusterRole"
	case *rbacV1.ClusterRoleBinding:
		return "ClusterRoleBinding"
	default:
		return fmt.Sprintf("%T", obj)
	}
}

func rbacRef(obj client.Object) string {
	if obj.GetNamespace() == "" {
		return obj.GetName()
	}
	return obj.GetNamespace() + "/" + obj.GetName()
}

func gatewayClusterRBACMeta(gw *gateway.Gateway) metaV1.ObjectMeta {
	return metaV1.ObjectMeta{
		Name: GatewayClusterRBACName(gw),
		Labels: map[string]string{
			GatewayNamespaceLabelKey: gw.Object.Namespace,
			GatewayNameLabelKey:      GatewayResourceName(gw.Object.Name),
		},
	}
}

func gatewaySubjects(gw *gateway.Gateway) []rbacV1.Subject {
	return []rbacV1.Subject{
		{
			Kind:      rbacV1.ServiceAccountKind,
			Name:      GatewayResourceName(gw.Object.Name),
			Namespace: gw.Object.Namespace,
		},
	}
}

func readVerbs() []string {
	return []string{"get", "list", "watch"}
}

// listenerCertificateNames returns the certificate Secrets the generated gateway configuration
// reads: the first certificate ref of each accepted TLS listener. A listener that is not accepted
// is not served, and may reference any Secret. The configuration looks each one up by
// name in the Gateway namespace, ignoring the ref's namespace, so a ref to another namespace is
// left out: granting that name in the Gateway namespace would grant a Secret the listener does
// not reference.
func listenerCertificateNames(gw *gateway.Gateway) []string {
	var names []string
	for i, l := range gw.Object.Spec.Listeners {
		if !servesCertificate(gw, i, l) {
			continue
		}
		ref := l.TLS.CertificateRefs[0]
		if ref.Namespace != nil && string(*ref.Namespace) != gw.Object.Namespace {
			continue
		}
		names = append(names, string(ref.Name))
	}
	slices.Sort(names)
	return slices.Compact(names)
}
