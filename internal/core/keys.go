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

package core

const (
	CRDGroup   = "gravitee.io"
	CRDVersion = "v1alpha1"

	CRDManagementContextResource          = "managementcontexts"
	CRDAMContextResource                  = "amcontexts"
	CRDApplicationResource                = "applications"
	CRDApiDefinitionResource              = "apidefinitions"
	CRDApiV4DefinitionResource            = "apiv4definitions"
	CRDResourceResource                   = "apiresources"
	CRDResourceSharedPolicyGroupsResource = "sharedpolicygroups"
	CRDResourceNotification               = "notifications"
	CRDResourceGroup                      = "groups"
	CRDPortalResource                     = "portals"
	CRDPortalThemeResource                = "portalthemes"
	CRDCatalogMcpServerResource           = "catalogmcpservers"
	CRDAuthzPdpResource                   = "authzpdps"
	CRDAuthzSchemaResource                = "authzschemas"
	CRDAuthzEntityResource                = "authzentities"
	CRDAuthzPolicyResource                = "authzpolicies"
	CRDAMSecurityDomainResource           = "amsecuritydomains"
	CRDAMIdentityProviderResource         = "amidentityproviders"
	CRDAMCertificateResource              = "amcertificates"
	CRDAMReporterResource                 = "amreporters"
	CRDAMApplicationResource              = "amapplications"

	GraviteeComponentLabel      = "gravitee.io/component"
	IngressLabel                = "gravitee.io/ingress"
	IngressLabelValue           = "graviteeio"
	IngressClassAnnotation      = "kubernetes.io/ingress.class"
	IngressClassAnnotationValue = "graviteeio"
	IngressTemplateAnnotation   = "gravitee.io/template"
	GraviteePemRegistryLabel    = "kubernetes-pem-registry"
	LastSpecHashAnnotation      = "gravitee.io/last-spec-hash"
	DriftDetectionAnnotation    = "gravitee.io/drift-detection"
	// ManagementContextLastSecretRefAnnotation records, as namespace/name, the Secret a ManagementContext holds
	// ManagementContextSecretFinalizer on; empty when it holds none.
	ManagementContextLastSecretRefAnnotation = "gravitee.io/last-secret-ref"
	// IgnoreGroupsAnnotation, set to "true" on an ApiV4Definition or an Application, leaves the resource's
	// groups to the platform: spec.groups is not applied (Automation API ignoreGroups query parameter).
	IgnoreGroupsAnnotation = "gravitee.io/ignore-groups"
	// IgnoreMembersAnnotation, set to "true" on a Group, leaves the group's members to the platform,
	// typically to an identity provider's group mapping (Automation API ignoreMembers query parameter).
	IgnoreMembersAnnotation = "gravitee.io/ignore-members"

	Extends = "gravitee.io/extends"

	NotificationFinalizer            = "finalizers.gravitee.io/notification"
	ManagementContextSecretFinalizer = "finalizers.gravitee.io/managementcontextSecret"
	AMContextSecretFinalizer         = "finalizers.gravitee.io/amcontextSecret"
	ApiDefinitionFinalizer           = "finalizers.gravitee.io/apidefinitiondeletion"
	ApiDefinitionTemplateFinalizer   = "finalizers.gravitee.io/apidefinitiontemplate"
	ManagementContextFinalizer       = "finalizers.gravitee.io/managementcontextdeletion"
	AMContextFinalizer               = "finalizers.gravitee.io/amcontextdeletion"
	ApiResourceFinalizer             = "finalizers.gravitee.io/apiresource"
	IngressFinalizer                 = "finalizers.gravitee.io/ingress"
	KeyPairFinalizer                 = "finalizers.gravitee.io/keypair"
	ApplicationFinalizer             = "finalizers.gravitee.io/applicationdeletion"
	SubscriptionFinalizer            = "finalizers.gravitee.io/subscriptions"
	GroupFinalizer                   = "finalizers.gravitee.io/groups"
	DictionaryFinalizer              = "finalizers.gravitee.io/dictionaries"
	PortalFinalizer                  = "finalizers.gravitee.io/portals"
	PortalListingFinalizer           = "finalizers.gravitee.io/portallistings"
	PortalLinkFinalizer              = "finalizers.gravitee.io/portallinks"
	DocumentationFinalizer           = "finalizers.gravitee.io/documentations"
	PortalThemeFinalizer             = "finalizers.gravitee.io/portalthemes"
	CatalogMcpServerFinalizer        = "finalizers.gravitee.io/catalogmcpservers"
	McpProxyFinalizer                = "finalizers.gravitee.io/mcpproxies"
	AuthzPdpFinalizer                = "finalizers.gravitee.io/authzpdps"
	AuthzSchemaFinalizer             = "finalizers.gravitee.io/authzschemas"
	AuthzEntityFinalizer             = "finalizers.gravitee.io/authzentities"
	AuthzPolicyFinalizer             = "finalizers.gravitee.io/authzpolicies"
	TemplatingFinalizer              = "finalizers.gravitee.io/templating"
	SharedPolicyGroupFinalizer       = "finalizers.gravitee.io/sharedpolicygroups"
	GraviteeClassParametersFinalizer = "finalizers.gravitee.io/gatewayclassparameters"
	GatewayClassFinalizer            = "finalizers.gravitee.io/gatewayclass"
	GatewayFinalizer                 = "finalizers.gravitee.io/gateway"
	HTTPRouteFinalizer               = "finalizers.gravitee.io/httproute"
	KafkaRouteFinalizer              = "finalizers.gravitee.io/kafkaroute"
	AMSecurityDomainFinalizer        = "finalizers.gravitee.io/amsecuritydomains"
	AMIdentityProviderFinalizer      = "finalizers.gravitee.io/amidentityproviders"
	AMCertificateFinalizer           = "finalizers.gravitee.io/amcertificates"
	AMReporterFinalizer              = "finalizers.gravitee.io/amreporters"
	AMApplicationFinalizer           = "finalizers.gravitee.io/amapplications"
	AMClientSecretFinalizer          = "finalizers.gravitee.io/amclientsecrets"

	GraviteeGatewayClassController = "apim.gravitee.io/gateway"

	CloudTokenSecretKey  = "cloudToken"
	BearerTokenSecretKey = "bearerToken"
	UsernameSecretKey    = "username"
	PasswordSecretKey    = "password"
)
