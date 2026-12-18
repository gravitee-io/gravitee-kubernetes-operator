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

package search

import (
	"context"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s/dynamic"
	v1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/util/errors"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type IndexField string

const (
	ApiContextField               IndexField = "context"
	ApiV4ContextField             IndexField = "api-v4-context"
	SecretRefField                IndexField = "secretRef"
	ApiResourceField              IndexField = "resource"
	ApiNotificationRefsField      IndexField = "api-notificationRefs"
	ApiGroupField                 IndexField = "api-group"
	ApiV4NotificationRefsField    IndexField = "api-v4-notificationRefs"
	ApiV4GroupField               IndexField = "api-v4-group"
	ApiV4ResourceField            IndexField = "api-v4-resource"
	ApiV4SharedPolicyGroupsField  IndexField = "api-v4-spg"
	ApiTemplateField              IndexField = "api-template"
	TLSSecretField                IndexField = "tls-secret"
	AppContextField               IndexField = "app-context"
	ApiV2SubsField                IndexField = "api-v2-subscription"
	ApiV4SubsField                IndexField = "api-v4-subscription"
	AppSubsField                  IndexField = "app-subscription"
	SPGContextField               IndexField = "spg-context"
	GroupContextField             IndexField = "group-context"
	DictionaryContextField        IndexField = "dictionary-context"
	PortalContextField            IndexField = "portal-context"
	PortalListingPortalField      IndexField = "portallisting-portal"
	PortalListingApiField         IndexField = "portallisting-api"
	PortalLinkPortalField         IndexField = "portallink-portal"
	PortalLinkApiField            IndexField = "portallink-api"
	DocumentationPortalField      IndexField = "documentation-portal"
	DocumentationApiField         IndexField = "documentation-api"
	PortalThemeContextField       IndexField = "portaltheme-context"
	PortalThemeField              IndexField = "portal-theme"
	CatalogMcpServerContextField  IndexField = "catalogmcpserver-context"
	McpProxyContextField          IndexField = "mcpproxy-context"
	McpProxyCatalogMcpServerField IndexField = "mcpproxy-catalogmcpserver"
	AuthzPdpContextField          IndexField = "authzpdp-context"
	AuthzSchemaContextField       IndexField = "authzschema-context"
	AuthzSchemaAuthzPdpField      IndexField = "authzschema-authzpdp"
	AuthzEntityContextField       IndexField = "authzentity-context"
	AuthzEntityAuthzPdpField      IndexField = "authzentity-authzpdp"
	AuthzEntityParentField        IndexField = "authzentity-parent"
	AuthzPolicyContextField       IndexField = "authzpolicy-context"
	AuthzPolicyAuthzPdpField      IndexField = "authzpolicy-authzpdp"
	AMSecurityContextField        IndexField = "am-sec-domain-context"
	AMIdentityProviderDomainField IndexField = "am-idp-domain"
	AMCertificateDomainField      IndexField = "am-cert-domain"
	AMReporterDomainField         IndexField = "am-reporter-domain"
	AMApplicationDomainField      IndexField = "am-application-domain"

	AMApplicationCertificateRefField      IndexField = "am-application-cert-ref"
	AMApplicationIdentityProviderRefField IndexField = "am-application-idp-ref"
	AMApplicationCertificateKeyField      IndexField = "am-application-cert-key"
	AMApplicationIdentityProviderKeyField IndexField = "am-application-idp-key"

	AMClientSecretApplicationField IndexField = "am-client-secret-application"
	AMClientSecretSecretField      IndexField = "am-client-secret-secret"

	AMSecurityDomainFallbackCertificateField IndexField = "am-domain-fallback-cert"
)

func (f IndexField) String() string {
	return string(f)
}

type Indexer struct {
	Field string
	Func  client.IndexerFunc
}

func InitCache(ctx context.Context, cache cache.Cache) error {
	errs := make([]error, 0)

	collect := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}

	collect(initContextPathIndexes(ctx, cache))
	collect(newIndexer(ctx, cache, &v1alpha1.ApiDefinition{}, ApiContextField, indexManagementContexts))
	collect(newIndexer(ctx, cache, &v1alpha1.ApiV4Definition{}, ApiV4ContextField, indexApiV4ManagementContexts))
	collect(newIndexer(ctx, cache, &v1alpha1.ApiDefinition{}, ApiResourceField, indexApiResourceRefs))
	collect(newIndexer(ctx, cache, &v1alpha1.ApiV4Definition{}, ApiV4ResourceField, indexApiV4ResourceRefs))
	collect(newIndexer(ctx, cache, &v1alpha1.ApiDefinition{}, ApiNotificationRefsField, indexNotificationRefs))
	collect(newIndexer(ctx, cache, &v1alpha1.ApiV4Definition{}, ApiV4NotificationRefsField, indexApiV4NotificationRefs))
	collect(newIndexer(ctx, cache, &v1alpha1.ApiDefinition{}, ApiGroupField, indexApiGroupsRefs))
	collect(newIndexer(ctx, cache, &v1alpha1.ApiV4Definition{}, ApiV4GroupField, indexApiV4GroupsRefs))
	collect(newIndexer(ctx, cache, &v1alpha1.ApiV4Definition{}, ApiV4SharedPolicyGroupsField,
		indexApiV4FlowsSharedPolicyGroupsRefs))
	collect(newIndexer(ctx, cache, &v1alpha1.ManagementContext{}, SecretRefField, indexManagementContextSecrets))
	collect(newIndexer(ctx, cache, &v1alpha1.AMContext{}, SecretRefField, indexAMContextSecrets))
	collect(newIndexer(ctx, cache, &v1.Ingress{}, ApiTemplateField, indexApiTemplate))
	collect(newIndexer(ctx, cache, &v1.Ingress{}, TLSSecretField, indexTLSSecret))
	collect(newIndexer(ctx, cache, &v1alpha1.Application{}, AppContextField, indexApplicationManagementContexts))
	collect(newIndexer(ctx, cache, &v1alpha1.Subscription{}, ApiV2SubsField, indexAPIv2Subscriptions))
	collect(newIndexer(ctx, cache, &v1alpha1.Subscription{}, ApiV4SubsField, indexAPIv4Subscriptions))
	collect(newIndexer(ctx, cache, &v1alpha1.Subscription{}, AppSubsField, indexAppSubscriptions))
	collect(newIndexer(ctx, cache, &v1alpha1.SharedPolicyGroup{}, SPGContextField,
		indexSharedPolicyGroupManagementContexts))
	collect(newIndexer(ctx, cache, &v1alpha1.Group{}, GroupContextField, indexGroupManagementContexts))
	collect(newIndexer(ctx, cache, &v1alpha1.Dictionary{}, DictionaryContextField,
		indexDictionaryManagementContexts))
	collect(newIndexer(ctx, cache, &v1alpha1.Portal{}, PortalContextField,
		indexPortalManagementContexts))
	collect(newIndexer(ctx, cache, &v1alpha1.PortalListing{}, PortalListingPortalField,
		indexPortalListingPortal))
	collect(newIndexer(ctx, cache, &v1alpha1.PortalListing{}, PortalListingApiField,
		indexPortalListingApis))
	collect(newIndexer(ctx, cache, &v1alpha1.PortalLink{}, PortalLinkPortalField,
		indexPortalLinkPortal))
	collect(newIndexer(ctx, cache, &v1alpha1.PortalLink{}, PortalLinkApiField,
		indexPortalLinkApi))
	collect(newIndexer(ctx, cache, &v1alpha1.Documentation{}, DocumentationPortalField,
		indexDocumentationPortal))
	collect(newIndexer(ctx, cache, &v1alpha1.Documentation{}, DocumentationApiField,
		indexDocumentationApi))
	collect(newIndexer(ctx, cache, &v1alpha1.PortalTheme{}, PortalThemeContextField,
		indexPortalThemeManagementContexts))
	collect(newIndexer(ctx, cache, &v1alpha1.Portal{}, PortalThemeField,
		indexPortalThemeRef))
	collect(newIndexer(ctx, cache, &v1alpha1.CatalogMcpServer{}, CatalogMcpServerContextField,
		indexCatalogMcpServerManagementContexts))
	collect(newIndexer(ctx, cache, &v1alpha1.McpProxy{}, McpProxyContextField,
		indexMcpProxyManagementContexts))
	collect(newIndexer(ctx, cache, &v1alpha1.McpProxy{}, McpProxyCatalogMcpServerField,
		indexMcpProxyCatalogMcpServers))
	collect(newIndexer(ctx, cache, &v1alpha1.AuthzPdp{}, AuthzPdpContextField,
		indexAuthzPdpManagementContexts))
	collect(newIndexer(ctx, cache, &v1alpha1.AuthzSchema{}, AuthzSchemaContextField,
		indexAuthzSchemaManagementContexts))
	collect(newIndexer(ctx, cache, &v1alpha1.AuthzSchema{}, AuthzSchemaAuthzPdpField,
		indexAuthzSchemaAuthzPdps))
	collect(newIndexer(ctx, cache, &v1alpha1.AuthzEntity{}, AuthzEntityContextField,
		indexAuthzEntityManagementContexts))
	collect(newIndexer(ctx, cache, &v1alpha1.AuthzEntity{}, AuthzEntityAuthzPdpField,
		indexAuthzEntityAuthzPdps))
	collect(newIndexer(ctx, cache, &v1alpha1.AuthzEntity{}, AuthzEntityParentField,
		indexAuthzEntityParents))
	collect(newIndexer(ctx, cache, &v1alpha1.AuthzPolicy{}, AuthzPolicyContextField,
		indexAuthzPolicyManagementContexts))
	collect(newIndexer(ctx, cache, &v1alpha1.AuthzPolicy{}, AuthzPolicyAuthzPdpField,
		indexAuthzPolicyAuthzPdps))
	collect(newIndexer(ctx, cache, &v1alpha1.AMSecurityDomain{}, AMSecurityContextField,
		indexAMSecurityDomainContext))
	collect(newIndexer(ctx, cache, &v1alpha1.AMSecurityDomain{}, AMSecurityDomainFallbackCertificateField,
		indexAMSecurityDomainFallbackCertificate))
	collect(newIndexer(ctx, cache, &v1alpha1.AMIdentityProvider{}, AMIdentityProviderDomainField,
		indexAMIdentityProviderDomain))
	collect(newIndexer(ctx, cache, &v1alpha1.AMCertificate{}, AMCertificateDomainField,
		indexAMCertificateDomain))
	collect(newIndexer(ctx, cache, &v1alpha1.AMReporter{}, AMReporterDomainField,
		indexAMReporterDomain))
	collect(newIndexer(ctx, cache, &v1alpha1.AMApplication{}, AMApplicationDomainField,
		indexAMApplicationDomain))
	collect(newIndexer(ctx, cache, &v1alpha1.AMApplication{}, AMApplicationCertificateRefField,
		indexAMApplicationCertificateRef))
	collect(newIndexer(ctx, cache, &v1alpha1.AMApplication{}, AMApplicationIdentityProviderRefField,
		indexAMApplicationIdentityProviderRefs))
	collect(newIndexer(ctx, cache, &v1alpha1.AMApplication{}, AMApplicationCertificateKeyField,
		indexAMApplicationCertificateKey))
	collect(newIndexer(ctx, cache, &v1alpha1.AMApplication{}, AMApplicationIdentityProviderKeyField,
		indexAMApplicationIdentityProviderKeys))
	collect(newIndexer(ctx, cache, &v1alpha1.AMClientSecret{}, AMClientSecretApplicationField,
		indexAMClientSecretApplication))
	collect(newIndexer(ctx, cache, &v1alpha1.AMClientSecret{}, AMClientSecretSecretField,
		indexAMClientSecretSecret))

	return errors.NewAggregate(errs)
}

func createIndexerFunc[T client.Object](doIndex func(T, *[]string)) client.IndexerFunc {
	return func(obj client.Object) []string {
		fields := []string{}
		o, ok := obj.(T)

		if !ok {
			return fields
		}

		doIndex(o, &fields)

		return fields
	}
}

func newIndexer[T client.Object](ctx context.Context, cache cache.Cache, obj client.Object,
	indexField IndexField, doIndex func(T, *[]string)) error {
	indexer := Indexer{
		Field: string(indexField),
		Func:  createIndexerFunc(doIndex),
	}

	if err := cache.IndexField(ctx,
		obj,
		indexer.Field,
		indexer.Func); err != nil {
		return err
	}

	return nil
}

func indexManagementContexts(api *v1alpha1.ApiDefinition, fields *[]string) {
	if api.Spec.Context == nil {
		return
	}

	ctxRef := api.Spec.Context.DeepCopy()
	if ctxRef.Namespace == "" {
		ctxRef.Namespace = api.Namespace
	}

	*fields = append(*fields, ensureNamespacedRef(api, api.Spec.Context))
}

func indexApiV4ManagementContexts(api *v1alpha1.ApiV4Definition, fields *[]string) {
	if api.Spec.Context == nil {
		return
	}

	*fields = append(*fields, ensureNamespacedRef(api, api.Spec.Context))
}

// indexManagementContextSecrets indexes a context by the Secret it reads its credentials from, the token Secret
// of a Gravitee Cloud context included.
func indexManagementContextSecrets(context *v1alpha1.ManagementContext, fields *[]string) {
	if ref := context.CredentialsSecret(); ref != nil {
		*fields = append(*fields, ref.String())
	}
}

func indexAMContextSecrets(context *v1alpha1.AMContext, fields *[]string) {
	if context.Spec.HasSecretRef() {
		*fields = append(*fields, ensureNamespacedRef(context, context.Spec.SecretRef()))
	}
}

func indexApiResourceRefs(api *v1alpha1.ApiDefinition, fields *[]string) {
	if api.Spec.Resources == nil {
		return
	}

	for _, resource := range api.Spec.Resources {
		if resource.IsRef() {
			*fields = append(*fields, ensureNamespacedRef(api, resource.Ref))
		}
	}
}

func indexApiV4ResourceRefs(api *v1alpha1.ApiV4Definition, fields *[]string) {
	if api.Spec.Resources == nil {
		return
	}

	for _, resource := range api.Spec.Resources {
		if resource.IsRef() {
			*fields = append(*fields, ensureNamespacedRef(api, resource.Ref))
		}
	}
}

func indexNotificationRefs(api *v1alpha1.ApiDefinition, fields *[]string) {
	if api.Spec.NotificationsRefs == nil {
		return
	}

	for _, ref := range api.Spec.NotificationsRefs {
		r := ref
		*fields = append(*fields, ensureNamespacedRef(api, &r))
	}
}

func indexApiV4NotificationRefs(api *v1alpha1.ApiV4Definition, fields *[]string) {
	if api.Spec.NotificationsRefs == nil {
		return
	}

	for _, ref := range api.Spec.NotificationsRefs {
		r := ref
		*fields = append(*fields, ensureNamespacedRef(api, &r))
	}
}

func indexApiV4FlowsSharedPolicyGroupsRefs(api *v1alpha1.ApiV4Definition, fields *[]string) {
	for _, sharedPolicyGroup := range api.Spec.GetAllSharedPolicyGroups() {
		*fields = append(*fields, ensureNamespacedRef(api, sharedPolicyGroup))
	}
}

func indexApiGroupsRefs(api *v1alpha1.ApiDefinition, fields *[]string) {
	for i := 0; i < len(api.Spec.GroupRefs); i++ {
		*fields = append(*fields, ensureNamespacedRef(api, &api.Spec.GroupRefs[i]))
	}
}

func indexApiV4GroupsRefs(api *v1alpha1.ApiV4Definition, fields *[]string) {
	for i := 0; i < len(api.Spec.GroupRefs); i++ {
		*fields = append(*fields, ensureNamespacedRef(api, &api.Spec.GroupRefs[i]))
	}
}

func indexApiTemplate(ing *v1.Ingress, fields *[]string) {
	if ing.Annotations[core.IngressTemplateAnnotation] == "" {
		return
	}

	*fields = append(*fields, ing.Namespace+"/"+ing.Annotations[core.IngressTemplateAnnotation])
}

func indexTLSSecret(ing *v1.Ingress, fields *[]string) {
	if !k8s.IsGraviteeIngress(ing) {
		return
	}

	if len(ing.Spec.TLS) == 0 {
		return
	}

	for i := range ing.Spec.TLS {
		*fields = append(*fields, ing.Namespace+"/"+ing.Spec.TLS[i].SecretName)
	}
}

func indexApplicationManagementContexts(application *v1alpha1.Application, fields *[]string) {
	if application.Spec.Context == nil {
		return
	}

	*fields = append(*fields, ensureNamespacedRef(application, application.Spec.Context))
}

func indexAPIv4Subscriptions(sub *v1alpha1.Subscription, fields *[]string) {
	kind := sub.Spec.API.Kind
	ns := sub.Spec.API.Namespace
	if kind == "" {
		kind = core.CRDApiV4DefinitionResource
	}
	kind = dynamic.ResourceFromKind(kind)
	if ns == "" {
		ns = sub.GetNamespace()
	}
	nsn := refs.NamespacedName{
		Name:      sub.Spec.API.Name,
		Namespace: ns,
	}
	if kind == core.CRDApiV4DefinitionResource {
		*fields = append(*fields, nsn.String())
	}
}

func indexAPIv2Subscriptions(sub *v1alpha1.Subscription, fields *[]string) {
	kind := sub.Spec.API.Kind
	ns := sub.Spec.API.Namespace
	if kind == "" {
		kind = core.CRDApiV4DefinitionResource
	}
	kind = dynamic.ResourceFromKind(kind)
	if ns == "" {
		ns = sub.GetNamespace()
	}
	nsn := refs.NamespacedName{
		Name:      sub.Spec.API.Name,
		Namespace: ns,
	}
	if kind == core.CRDApiDefinitionResource {
		*fields = append(*fields, nsn.String())
	}
}

func indexAppSubscriptions(sub *v1alpha1.Subscription, fields *[]string) {
	ns := sub.Spec.App.Namespace
	if ns == "" {
		ns = sub.GetNamespace()
	}
	nsn := refs.NamespacedName{
		Name:      sub.Spec.App.Name,
		Namespace: ns,
	}
	*fields = append(*fields, nsn.String())
}

func indexSharedPolicyGroupManagementContexts(spg *v1alpha1.SharedPolicyGroup, fields *[]string) {
	if spg.Spec.Context == nil {
		return
	}

	*fields = append(*fields, ensureNamespacedRef(spg, spg.Spec.Context))
}

func indexGroupManagementContexts(group *v1alpha1.Group, fields *[]string) {
	if group.Spec.Context == nil {
		return
	}

	*fields = append(*fields, ensureNamespacedRef(group, group.Spec.Context))
}

func indexDictionaryManagementContexts(dict *v1alpha1.Dictionary, fields *[]string) {
	if dict.Spec.Context == nil {
		return
	}

	*fields = append(*fields, ensureNamespacedRef(dict, dict.Spec.Context))
}

func indexPortalManagementContexts(prtl *v1alpha1.Portal, fields *[]string) {
	if prtl.Spec.Context == nil {
		return
	}

	*fields = append(*fields, ensureNamespacedRef(prtl, prtl.Spec.Context))
}

func indexPortalThemeRef(prtl *v1alpha1.Portal, fields *[]string) {
	if !prtl.HasThemeRef() {
		return
	}

	*fields = append(*fields, ensureNamespacedRef(prtl, prtl.GetThemeRef()))
}

func indexPortalThemeManagementContexts(thm *v1alpha1.PortalTheme, fields *[]string) {
	if thm.Spec.Context == nil {
		return
	}

	*fields = append(*fields, ensureNamespacedRef(thm, thm.Spec.Context))
}

func indexCatalogMcpServerManagementContexts(srv *v1alpha1.CatalogMcpServer, fields *[]string) {
	if srv.Spec.Context == nil {
		return
	}

	*fields = append(*fields, ensureNamespacedRef(srv, srv.Spec.Context))
}

func indexMcpProxyManagementContexts(proxy *v1alpha1.McpProxy, fields *[]string) {
	if proxy.Spec.Context == nil {
		return
	}

	*fields = append(*fields, ensureNamespacedRef(proxy, proxy.Spec.Context))
}

func indexAuthzPdpManagementContexts(pdp *v1alpha1.AuthzPdp, fields *[]string) {
	if pdp.Spec.Context == nil {
		return
	}

	*fields = append(*fields, ensureNamespacedRef(pdp, pdp.Spec.Context))
}

func indexAuthzSchemaManagementContexts(schema *v1alpha1.AuthzSchema, fields *[]string) {
	if schema.Spec.Context == nil {
		return
	}

	*fields = append(*fields, ensureNamespacedRef(schema, schema.Spec.Context))
}

// indexAuthzSchemaAuthzPdps indexes a schema by the AuthzPdp its target names. A scope target is
// not indexed: no AuthzPdp represents it.
func indexAuthzSchemaAuthzPdps(schema *v1alpha1.AuthzSchema, fields *[]string) {
	if schema.Spec.Target == nil || schema.Spec.Target.PdpRef == nil {
		return
	}

	*fields = append(*fields, ensureNamespacedRef(schema, schema.Spec.Target.PdpRef))
}

func indexAuthzEntityManagementContexts(entity *v1alpha1.AuthzEntity, fields *[]string) {
	if entity.Spec.Context == nil {
		return
	}

	*fields = append(*fields, ensureNamespacedRef(entity, entity.Spec.Context))
}

// indexAuthzEntityAuthzPdps indexes an entity by every AuthzPdp its targets name, once each. A
// scope target is not indexed: no AuthzPdp represents it.
func indexAuthzEntityAuthzPdps(entity *v1alpha1.AuthzEntity, fields *[]string) {
	seen := make(map[string]struct{}, len(entity.Spec.Targets))
	for _, target := range entity.Spec.Targets {
		if target.PdpRef == nil {
			continue
		}
		ref := ensureNamespacedRef(entity, target.PdpRef)
		if _, ok := seen[ref]; !ok {
			seen[ref] = struct{}{}
			*fields = append(*fields, ref)
		}
	}
}

func indexAuthzPolicyManagementContexts(policy *v1alpha1.AuthzPolicy, fields *[]string) {
	if policy.Spec.Context == nil {
		return
	}

	*fields = append(*fields, ensureNamespacedRef(policy, policy.Spec.Context))
}

// indexAuthzPolicyAuthzPdps indexes a policy by every AuthzPdp its targets name, once each. A
// scope target is not indexed: no AuthzPdp represents it.
func indexAuthzPolicyAuthzPdps(policy *v1alpha1.AuthzPolicy, fields *[]string) {
	seen := make(map[string]struct{}, len(policy.Spec.Targets))
	for _, target := range policy.Spec.Targets {
		if target.PdpRef == nil {
			continue
		}
		ref := ensureNamespacedRef(policy, target.PdpRef)
		if _, ok := seen[ref]; !ok {
			seen[ref] = struct{}{}
			*fields = append(*fields, ref)
		}
	}
}

// indexAuthzEntityParents indexes an entity by every parent it declares, once each, keyed by
// AuthzEntityParentKey: a parent is an entity of the same environment, which a ManagementContext
// stands for.
func indexAuthzEntityParents(entity *v1alpha1.AuthzEntity, fields *[]string) {
	contextOf := dynamic.ContextOf(entity)
	if contextOf == "" {
		return
	}
	seen := make(map[string]struct{}, len(entity.Spec.Parents))
	for _, parent := range entity.Spec.Parents {
		key := AuthzEntityParentKey(contextOf, parent.EntityType, parent.EntityID)
		if _, ok := seen[key]; !ok {
			seen[key] = struct{}{}
			*fields = append(*fields, key)
		}
	}
}

// indexMcpProxyCatalogMcpServers indexes a Studio by every catalog server it references, through
// a selected tool or an upstreamAuth entry.
func indexMcpProxyCatalogMcpServers(proxy *v1alpha1.McpProxy, fields *[]string) {
	for _, server := range proxy.Spec.ServerRefs(proxy.GetNamespace()) {
		*fields = append(*fields, server.String())
	}
}

func indexPortalListingPortal(listing *v1alpha1.PortalListing, fields *[]string) {
	*fields = append(*fields, ensureNamespacedRef(listing, listing.GetPortalRef()))
}

func indexPortalListingApis(listing *v1alpha1.PortalListing, fields *[]string) {
	for _, apiRef := range listing.GetApiRefs() {
		*fields = append(*fields, ensureNamespacedRef(listing, apiRef))
	}
}

func indexPortalLinkPortal(link *v1alpha1.PortalLink, fields *[]string) {
	if !link.IsPortalLink() {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(link, link.GetPortalRef()))
}

func indexPortalLinkApi(link *v1alpha1.PortalLink, fields *[]string) {
	if !link.IsApiLink() {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(link, link.GetApiRef()))
}

func indexDocumentationPortal(doc *v1alpha1.Documentation, fields *[]string) {
	if !doc.IsPortalDoc() {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(doc, doc.GetPortalRef()))
}

func indexDocumentationApi(doc *v1alpha1.Documentation, fields *[]string) {
	if !doc.IsApiDoc() {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(doc, doc.GetApiRef()))
}

func ensureNamespacedRef(obj client.Object, ref core.ObjectRef) string {
	cp := refs.NewNamespacedNameFromObjectRef(ref)
	if cp.Namespace == "" {
		cp.Namespace = obj.GetNamespace()
	}
	return cp.String()
}

// indexAMIdentityProviderDomain indexes an identity provider under its domain, always looked up in the
// identity provider's own namespace (a cross-namespace domainRef is rejected).
func indexAMIdentityProviderDomain(idp *v1alpha1.AMIdentityProvider, fields *[]string) {
	domain := refs.NewNamespacedName(idp.GetNamespace(), idp.Spec.DomainRef.Name)
	*fields = append(*fields, domain.String())
}

// indexAMCertificateDomain indexes a certificate under its domain, always looked up in the
// certificate's own namespace (a cross-namespace domainRef is rejected).
func indexAMCertificateDomain(cert *v1alpha1.AMCertificate, fields *[]string) {
	domain := refs.NewNamespacedName(cert.GetNamespace(), cert.Spec.DomainRef.Name)
	*fields = append(*fields, domain.String())
}

// indexAMReporterDomain indexes a reporter under its domain, always looked up in the
// reporter's own namespace (a cross-namespace domainRef is rejected).
func indexAMReporterDomain(reporter *v1alpha1.AMReporter, fields *[]string) {
	domain := refs.NewNamespacedName(reporter.GetNamespace(), reporter.Spec.DomainRef.Name)
	*fields = append(*fields, domain.String())
}

// indexAMApplicationDomain indexes an application under its domain, always looked up in the
// application's own namespace (a cross-namespace domainRef is rejected).
func indexAMApplicationDomain(app *v1alpha1.AMApplication, fields *[]string) {
	domain := refs.NewNamespacedName(app.GetNamespace(), app.Spec.DomainRef.Name)
	*fields = append(*fields, domain.String())
}

// indexAMApplicationCertificateRef indexes an application under the AMCertificate of its certificateRef, in the
// application's namespace (a cross-namespace ref is rejected).
func indexAMApplicationCertificateRef(app *v1alpha1.AMApplication, fields *[]string) {
	if ref := app.Spec.CertificateRef; ref != nil {
		cert := refs.NewNamespacedName(app.GetNamespace(), ref.Name)
		*fields = append(*fields, cert.String())
	}
}

// indexAMApplicationIdentityProviderRefs indexes an application under the AMIdentityProvider of each identityRef,
// in the application's namespace (a cross-namespace ref is rejected).
func indexAMApplicationIdentityProviderRefs(app *v1alpha1.AMApplication, fields *[]string) {
	for _, idp := range app.Spec.IdentityProviders {
		if ref := idp.IdentityRef; ref != nil {
			provider := refs.NewNamespacedName(app.GetNamespace(), ref.Name)
			*fields = append(*fields, provider.String())
		}
	}
}

// indexAMApplicationCertificateKey indexes an application under the AM key of its certificate, given as a key or
// as a ref, in the application's namespace, where a certificate's key is its namespace-name HRID.
func indexAMApplicationCertificateKey(app *v1alpha1.AMApplication, fields *[]string) {
	if key := app.CertificateKey(); key != "" {
		cert := refs.NewNamespacedName(app.GetNamespace(), key)
		*fields = append(*fields, cert.String())
	}
}

// indexAMApplicationIdentityProviderKeys indexes an application under the AM key of each of its identity
// providers, given as a key or as a ref, in the application's namespace.
func indexAMApplicationIdentityProviderKeys(app *v1alpha1.AMApplication, fields *[]string) {
	for _, key := range app.IdentityKeys() {
		provider := refs.NewNamespacedName(app.GetNamespace(), key)
		*fields = append(*fields, provider.String())
	}
}

func indexAMSecurityDomainContext(asd *v1alpha1.AMSecurityDomain, fields *[]string) {
	if !asd.HasContext() {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(asd, asd.ContextRef()))
}

// indexAMSecurityDomainFallbackCertificate indexes a domain under the AM key of its fallback certificate, in the
// domain's namespace, where a certificate's key is its namespace-name HRID.
func indexAMSecurityDomainFallbackCertificate(asd *v1alpha1.AMSecurityDomain, fields *[]string) {
	settings := asd.Spec.CertificateSettings
	if settings == nil || settings.FallbackCertificate == nil || *settings.FallbackCertificate == "" {
		return
	}
	cert := refs.NewNamespacedName(asd.GetNamespace(), *settings.FallbackCertificate)
	*fields = append(*fields, cert.String())
}

// indexAMClientSecretApplication indexes a client secret under its application, always looked up in the
// client secret's own namespace (a cross-namespace applicationRef is rejected).
func indexAMClientSecretApplication(secret *v1alpha1.AMClientSecret, fields *[]string) {
	app := refs.NewNamespacedName(secret.GetNamespace(), secret.Spec.ApplicationRef.Name)
	*fields = append(*fields, app.String())
}

// indexAMClientSecretSecret indexes a client secret under the Secret holding its value, in its own namespace.
func indexAMClientSecretSecret(secret *v1alpha1.AMClientSecret, fields *[]string) {
	ref := refs.NewNamespacedName(secret.GetNamespace(), secret.Spec.SecretRef.Name)
	*fields = append(*fields, ref.String())
}
