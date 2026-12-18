# API Reference

## Packages
- [gravitee.io/v1alpha1](#graviteeiov1alpha1)
- [gravitee.io/v1alpha1/am](#graviteeiov1alpha1am)
- [gravitee.io/v1alpha1/application](#graviteeiov1alpha1application)
- [gravitee.io/v1alpha1/authzentity](#graviteeiov1alpha1authzentity)
- [gravitee.io/v1alpha1/authzpdp](#graviteeiov1alpha1authzpdp)
- [gravitee.io/v1alpha1/authzpolicy](#graviteeiov1alpha1authzpolicy)
- [gravitee.io/v1alpha1/authzschema](#graviteeiov1alpha1authzschema)
- [gravitee.io/v1alpha1/base](#graviteeiov1alpha1base)
- [gravitee.io/v1alpha1/catalogmcpserver](#graviteeiov1alpha1catalogmcpserver)
- [gravitee.io/v1alpha1/certificate](#graviteeiov1alpha1certificate)
- [gravitee.io/v1alpha1/context](#graviteeiov1alpha1context)
- [gravitee.io/v1alpha1/dictionary](#graviteeiov1alpha1dictionary)
- [gravitee.io/v1alpha1/docs](#graviteeiov1alpha1docs)
- [gravitee.io/v1alpha1/domain](#graviteeiov1alpha1domain)
- [gravitee.io/v1alpha1/gateway](#graviteeiov1alpha1gateway)
- [gravitee.io/v1alpha1/group](#graviteeiov1alpha1group)
- [gravitee.io/v1alpha1/identityprovider](#graviteeiov1alpha1identityprovider)
- [gravitee.io/v1alpha1/kafka](#graviteeiov1alpha1kafka)
- [gravitee.io/v1alpha1/management](#graviteeiov1alpha1management)
- [gravitee.io/v1alpha1/mcpproxy](#graviteeiov1alpha1mcpproxy)
- [gravitee.io/v1alpha1/navigation](#graviteeiov1alpha1navigation)
- [gravitee.io/v1alpha1/notification](#graviteeiov1alpha1notification)
- [gravitee.io/v1alpha1/portal](#graviteeiov1alpha1portal)
- [gravitee.io/v1alpha1/portallink](#graviteeiov1alpha1portallink)
- [gravitee.io/v1alpha1/portallisting](#graviteeiov1alpha1portallisting)
- [gravitee.io/v1alpha1/portaltheme](#graviteeiov1alpha1portaltheme)
- [gravitee.io/v1alpha1/refs](#graviteeiov1alpha1refs)
- [gravitee.io/v1alpha1/reporter](#graviteeiov1alpha1reporter)
- [gravitee.io/v1alpha1/sharedpolicygroups](#graviteeiov1alpha1sharedpolicygroups)
- [gravitee.io/v1alpha1/status](#graviteeiov1alpha1status)
- [gravitee.io/v1alpha1/subscription](#graviteeiov1alpha1subscription)
- [gravitee.io/v1alpha1/utils](#graviteeiov1alpha1utils)
- [gravitee.io/v1alpha1/v2](#graviteeiov1alpha1v2)
- [gravitee.io/v1alpha1/v4](#graviteeiov1alpha1v4)


## gravitee.io/v1alpha1

Package v1alpha1 contains API Schema definitions for the  v1alpha1 API group

### Resource Types
- [AMApplication](#amapplication)
- [AMCertificate](#amcertificate)
- [AMClientSecret](#amclientsecret)
- [AMContext](#amcontext)
- [AMIdentityProvider](#amidentityprovider)
- [AMReporter](#amreporter)
- [AMSecurityDomain](#amsecuritydomain)
- [ApiDefinition](#apidefinition)
- [ApiResource](#apiresource)
- [ApiV4Definition](#apiv4definition)
- [Application](#application)
- [AuthzEntity](#authzentity)
- [AuthzPdp](#authzpdp)
- [AuthzPolicy](#authzpolicy)
- [AuthzSchema](#authzschema)
- [CatalogMcpServer](#catalogmcpserver)
- [Dictionary](#dictionary)
- [Documentation](#documentation)
- [GatewayClassParameters](#gatewayclassparameters)
- [Group](#group)
- [KafkaRoute](#kafkaroute)
- [ManagementContext](#managementcontext)
- [McpProxy](#mcpproxy)
- [Notification](#notification)
- [Portal](#portal)
- [PortalLink](#portallink)
- [PortalListing](#portallisting)
- [PortalTheme](#portaltheme)
- [SharedPolicyGroup](#sharedpolicygroup)
- [Subscription](#subscription)



#### AMApplication



AMApplication is an AM application (OAuth 2.0 / OIDC client) of a security domain.
It has no client secret until an AMClientSecret references it; its effective clientId is in status.clientId.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `AMApplication` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[AMApplicationSpec](#amapplicationspec)_ |  |  |  |
| `status` _[AMApplicationStatus](#amapplicationstatus)_ |  |  |  |


#### AMApplicationSpec



AMApplicationSpec defines the desired state of an AM application.



_Appears in:_
- [AMApplication](#amapplication)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `certificate` _string_ | Certificate AM key of a certificate of the domain, or id:<uuid>. Not checked by AM: it resolves whenever that certificate exists. Exactly one of certificate or certificateRef. |  | Optional: \{\} <br /> |
| `certificateRef` _[NamespacedName](#namespacedname)_ | CertificateRef AMCertificate of the application's namespace and domain, sent to AM as its key. The application waits (ResolvedRefs=False) until the AMCertificate exists. Exactly one of certificate or certificateRef. |  | Optional: \{\} <br /> |
| `clientId` _string_ | ClientId OAuth 2.0 client identifier. Generated when omitted on creation. Immutable once set: a different value on update is rejected with 400, an omitted one keeps the current value. Must be unique within the domain. The effective value, generated by AM when not set, is in status.clientId. |  | Optional: \{\} <br /> |
| `description` _string_ | Description Description of the application. |  | Optional: \{\} <br /> |
| `domainRef` _[NamespacedName](#namespacedname)_ | DomainRef Domain CRD reference |  | Required: \{\} <br /> |
| `enabled` _boolean_ | Enabled Whether the application is enabled. Disabling it revokes its tokens.<br />Defaults to true. | true | Optional: \{\} <br /> |
| `identityProviders` _[ApplicationIdentityProvider](#applicationidentityprovider) array_ | IdentityProviders Identity providers users can authenticate with on this application. |  | Optional: \{\} <br /> |
| `kind` _string_ | Kind Agent persona. Required when type is agent, rejected otherwise. |  | Enum: [USER_EMBEDDED HOSTED_DELEGATED AUTONOMOUS] <br />Optional: \{\} <br /> |
| `metadata` _[GenericStringMap](#genericstringmap)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `name` _string_ | Name Human-readable name of the application. Also used as the OAuth 2.0 client name. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `settings` _[ApplicationSettings](#applicationsettings)_ | Settings Settings of the application. The login, account and cookieSettings blocks, when omitted, are inherited from the domain; any other omitted block is unset. |  |  |
| `template` _boolean_ | Template Whether the application is a registration template for dynamic client registration rather than an active application.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `type` _string_ | Type Application type. It drives the computed OAuth 2.0 settings. Can be changed, except to or from agent: such a change is rejected with 400 (delete and recreate the application). Changing the type resets grantTypes, responseTypes and tokenEndpointAuthMethod to the new type's defaults before the payload applies. |  | Enum: [web native browser service resource_server agent] <br />Required: \{\} <br /> |


#### AMApplicationStatus



AMApplicationStatus defines the observed state of an AM application.



_Appears in:_
- [AMApplication](#amapplication)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | The Key of the security domain in the AM instance. |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization Key defined in the AM context. |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment Key defined in the AM context. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the security domain.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `domainKey` _string_ |  |  | Optional: \{\} <br /> |
| `clientId` _string_ | The OAuth 2.0 client identifier of the application in AM: spec.clientId, or the one AM generated. |  | Optional: \{\} <br /> |
| `lastRemotePayload` _string_ | The application AM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths AM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### AMCertificate









| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `AMCertificate` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[AMCertificateSpec](#amcertificatespec)_ |  |  |  |
| `status` _[AMCertificateStatus](#amcertificatestatus)_ |  |  |  |


#### AMCertificateSpec



AMCertificateSpec defines the desired state of an AM certificate.



_Appears in:_
- [AMCertificate](#amcertificate)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `configuration` _[GenericStringMap](#genericstringmap)_ | Configuration Plugin-specific configuration, a free-form object sent to AM as a JSON string. The keystore file field (`jks` or `content`) is a JSON string `\{"name":"...","content":"<base64>"\}`. |  | Optional: \{\} <br /> |
| `domainRef` _[NamespacedName](#namespacedname)_ | DomainRef Domain CRD reference |  | Required: \{\} <br /> |
| `name` _string_ | Name Human-readable name of the certificate. |  | MaxLength: 255 <br />MinLength: 1 <br />Optional: \{\} <br /> |
| `system` _boolean_ | System Whether this is the domain's system certificate. Immutable after creation. When true, only domainRef is required; the certificate is built from the domains.certificates.default.* system settings and the name, type, and configuration fields are ignored.<br />Defaults to false. | false | Optional: \{\} <br /> |
| `type` _string_ | Type Certificate plugin type identifier. Immutable after creation. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### AMCertificateStatus



AMCertificateStatus defines the observed state of an AM certificate.



_Appears in:_
- [AMCertificate](#amcertificate)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | The Key of the security domain in the AM instance. |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization Key defined in the AM context. |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment Key defined in the AM context. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the security domain.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `domainKey` _string_ |  |  | Optional: \{\} <br /> |
| `name` _string_ | The name of the certificate in AM. For the system certificate, the one AM builds. |  | Optional: \{\} <br /> |
| `type` _string_ | The plugin type of the certificate in AM. For the system certificate, the one AM builds. |  | Optional: \{\} <br /> |
| `expiresAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the certificate expires, as reported by AM. |  | Optional: \{\} <br /> |
| `lastRemotePayload` _string_ | The certificate AM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths AM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### AMClientSecret



AMClientSecret is a client secret of an AMApplication. The value is read from a Secret entry and never returned.
A secret is immutable: to rotate it, create a new Secret and AMClientSecret, move the clients,
then delete the old AMClientSecret.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `AMClientSecret` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[AMClientSecretSpec](#amclientsecretspec)_ |  |  |  |
| `status` _[AMClientSecretStatus](#amclientsecretstatus)_ |  |  |  |


#### AMClientSecretSpec



AMClientSecretSpec defines the desired state of an AM client secret.



_Appears in:_
- [AMClientSecret](#amclientsecret)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `applicationRef` _[NamespacedName](#namespacedname)_ | The AMApplication the secret belongs to. |  | Required: \{\} <br /> |
| `secretRef` _[SecretKeyRef](#secretkeyref)_ | The Secret entry holding the value of the client secret. |  | Required: \{\} <br /> |


#### AMClientSecretStatus



AMClientSecretStatus defines the observed state of an AM client secret.



_Appears in:_
- [AMClientSecret](#amclientsecret)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | The Key of the security domain in the AM instance. |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization Key defined in the AM context. |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment Key defined in the AM context. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the security domain.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `domainKey` _string_ |  |  | Optional: \{\} <br /> |
| `applicationKey` _string_ | The key of the application in AM that the secret belongs to. |  | Optional: \{\} <br /> |
| `expiresAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the secret expires, as reported by AM. Absent when the secret does not expire. |  | Optional: \{\} <br /> |
| `lastRemotePayload` _string_ | The client secret AM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths AM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### AMContext









| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `AMContext` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[AMContextSpec](#amcontextspec)_ |  |  |  |
| `status` _[AMContextStatus](#amcontextstatus)_ |  |  |  |


#### AMContextSpec



AMContextSpec is a cloud-free, bearer-only copy of ManagementContext.



_Appears in:_
- [AMContext](#amcontext)



#### AMContextStatus



AMContextStatus defines the observed state of an AM Context.



_Appears in:_
- [AMContext](#amcontext)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the context.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |


#### AMIdentityProvider









| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `AMIdentityProvider` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[AMIdentityProviderSpec](#amidentityproviderspec)_ |  |  |  |
| `status` _[AMIdentityProviderStatus](#amidentityproviderstatus)_ |  |  |  |


#### AMIdentityProviderSpec



AMIdentityProviderSpec defines the desired state of an AM identity provider.



_Appears in:_
- [AMIdentityProvider](#amidentityprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `configuration` _[GenericStringMap](#genericstringmap)_ | Configuration Plugin-specific configuration as a JSON-encoded string. Its shape is defined by the selected identity provider type. Sensitive values, as flagged by the plugin, are returned as ******** in every response; an unset sensitive value is omitted. Sending ******** back on update keeps the stored value; sending it on create is rejected. |  | Optional: \{\} <br /> |
| `domainRef` _[NamespacedName](#namespacedname)_ | DomainRef Domain CRD reference |  | Required: \{\} <br /> |
| `domainWhitelist` _string array_ | DomainWhitelist Email domains allowed to authenticate through this identity provider. When set, users whose email domain is not listed are rejected.<br />Defaults to []. |  | Optional: \{\} <br /> |
| `groupMapper` _object (keys:string, values:string array)_ | GroupMapper Group mapper: assigns AM groups based on provider attribute values. Each entry maps a group to the user attribute expressions that grant it.<br />Defaults to \{\}. |  | Optional: \{\} <br /> |
| `mappers` _object (keys:string, values:string)_ | Mappers Attribute mappers: maps provider claims to AM user profile attributes.<br />Defaults to \{\}. |  | Optional: \{\} <br /> |
| `name` _string_ | Name Human-readable name of the identity provider. |  | MaxLength: 255 <br />MinLength: 1 <br />Optional: \{\} <br /> |
| `roleMapper` _object (keys:string, values:string array)_ | RoleMapper Role mapper: assigns AM roles based on provider attribute values. Each entry maps a role to the user attribute expressions that grant it.<br />Defaults to \{\}. |  | Optional: \{\} <br /> |
| `system` _boolean_ | System Whether this is the domain's system identity provider. Immutable after creation. When true, only key is required; the identity provider is built from the domains.identities.default.* system settings and the name, type, and configuration fields are ignored.<br />Defaults to false. | false | Optional: \{\} <br /> |
| `type` _string_ | Type Identity provider plugin type identifier. Immutable after creation. |  | Optional: \{\} <br /> |


#### AMIdentityProviderStatus



AMIdentityProviderStatus defines the observed state of an AM identity provider.



_Appears in:_
- [AMIdentityProvider](#amidentityprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | The Key of the security domain in the AM instance. |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization Key defined in the AM context. |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment Key defined in the AM context. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the security domain.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `domainKey` _string_ |  |  | Optional: \{\} <br /> |
| `name` _string_ | The name of the identity provider in AM. For the system identity provider, the one AM builds. |  | Optional: \{\} <br /> |
| `type` _string_ | The plugin type of the identity provider in AM. For the system identity provider, the one AM builds. |  | Optional: \{\} <br /> |
| `lastRemotePayload` _string_ | The identity provider AM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths AM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### AMReporter









| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `AMReporter` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[AMReporterSpec](#amreporterspec)_ |  |  |  |
| `status` _[AMReporterStatus](#amreporterstatus)_ |  |  |  |


#### AMReporterSpec



AMReporterSpec defines the desired state of an AM reporter.



_Appears in:_
- [AMReporter](#amreporter)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `attributeMappingEventTypes` _string array_ | AttributeMappingEventTypes Audit event types the attribute mappings apply to. Empty means every event type. Ignored when system is true. |  | Optional: \{\} <br /> |
| `attributeMappings` _[ReporterAttributeMapping](#reporterattributemapping) array_ | AttributeMappings Additional attributes exported alongside the regular audit payload. Each entry pairs an expression read from the audit context with the field name its value is exported under. Ignored when system is true; a system reporter exports no additional attributes. |  | Optional: \{\} <br /> |
| `configuration` _[GenericStringMap](#genericstringmap)_ | Configuration Plugin-specific configuration, a free-form object sent to AM as a JSON string. Its shape is defined by the reporter type. |  | Optional: \{\} <br /> |
| `domainRef` _[NamespacedName](#namespacedname)_ | DomainRef Domain CRD reference |  | Required: \{\} <br /> |
| `enabled` _boolean_ | Enabled Whether the reporter is enabled.<br />Defaults to true. | true | Optional: \{\} <br /> |
| `name` _string_ | Name Human-readable name of the reporter. |  | MaxLength: 255 <br />MinLength: 1 <br />Optional: \{\} <br /> |
| `system` _boolean_ | System Whether this is the domain's system reporter. Immutable after creation. When true, only domainRef is required; the reporter is built from the domains.reporters.default.* system settings and the name, type, configuration, attributeMappings and attributeMappingEventTypes fields are ignored.<br />Defaults to false. | false | Optional: \{\} <br /> |
| `type` _string_ | Type Reporter plugin type identifier. Immutable after creation. |  | Optional: \{\} <br /> |


#### AMReporterStatus



AMReporterStatus defines the observed state of an AM reporter.



_Appears in:_
- [AMReporter](#amreporter)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | The Key of the security domain in the AM instance. |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization Key defined in the AM context. |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment Key defined in the AM context. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the security domain.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `domainKey` _string_ |  |  | Optional: \{\} <br /> |
| `name` _string_ | The name of the reporter in AM. For the system reporter, the one AM builds. |  | Optional: \{\} <br /> |
| `type` _string_ | The plugin type of the reporter in AM. For the system reporter, the one AM builds. |  | Optional: \{\} <br /> |
| `lastRemotePayload` _string_ | The reporter AM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths AM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### AMSecurityDomain









| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `AMSecurityDomain` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[AMSecurityDomainSpec](#amsecuritydomainspec)_ |  |  |  |
| `status` _[AMSecurityDomainStatus](#amsecuritydomainstatus)_ |  |  |  |


#### AMSecurityDomainSpec



AMSecurityDomainSpec defines the desired state of an AM security domain.



_Appears in:_
- [AMSecurityDomain](#amsecuritydomain)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `accountSettings` _[AccountSettings](#accountsettings)_ | AccountSettings User account settings for the domain: brute-force protection, registration, password reset, remember-me, and MFA challenge behavior. |  |  |
| `alertEnabled` _boolean_ | AlertEnabled Whether alerting is enabled for the domain.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `certificateSettings` _[CertificateSettings](#certificatesettings)_ | CertificateSettings Domain-level certificate settings. |  |  |
| `corsSettings` _[CorsSettings](#corssettings)_ | CorsSettings Cross-Origin Resource Sharing configuration controlling which web origins may call the domain's endpoints from a browser. |  |  |
| `dataPlaneId` _string_ | DataPlaneId Identifier of the data plane this domain is connected to. Optional at creation and resolved from the environment's data planes when omitted. Immutable afterwards: an apply that names a different one is rejected. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `description` _string_ | Description Human-readable description of the domain. |  | Optional: \{\} <br /> |
| `enabled` _boolean_ | Enabled Whether the domain handles incoming authentication and authorization requests.<br />Defaults to true. | true | Optional: \{\} <br /> |
| `keyRetrievalSettings` _[KeyRetrievalSettings](#keyretrievalsettings)_ | KeyRetrievalSettings Fetch, SSRF and cache limits applied to every trusted domain in the security domain. |  |  |
| `loginSettings` _[LoginSettings](#loginsettings)_ | LoginSettings Configuration of the domain's login flow and the features offered on the sign-in page. |  |  |
| `master` _boolean_ | Master Whether this is the master domain of its environment. A master domain may perform cross-domain token introspection.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `name` _string_ | Name Human-readable name of the domain. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `oidc` _[OidcSettings](#oidcsettings)_ | Oidc OpenID Connect settings for the domain. CIMD (client identity metadata document) settings are not exposed by the Automation API and are reset on update. |  |  |
| `passwordSettings` _[PasswordSettings](#passwordsettings)_ | PasswordSettings Password policy applied to users of the domain: complexity requirements, expiry, and history. |  |  |
| `path` _string_ | Path Context path the domain is served under, relative to the gateway. Must start with a slash. |  | MaxLength: 255 <br />MinLength: 1 <br />Pattern: `^/.*` <br />Required: \{\} <br /> |
| `saml` _[SamlSettings](#samlsettings)_ | Saml Settings for the domain acting as a SAML 2.0 identity provider (IdP). |  |  |
| `scim` _[SCIMSettings](#scimsettings)_ | Scim Configuration of the domain's SCIM 2.0 provisioning endpoints. |  |  |
| `secretExpirationSettings` _[SecretExpirationSettings](#secretexpirationsettings)_ | SecretExpirationSettings Controls whether client secrets in the domain expire and after how long. |  |  |
| `selfServiceAccountManagementSettings` _[SelfServiceAccountManagementSettings](#selfserviceaccountmanagementsettings)_ | SelfServiceAccountManagementSettings Controls whether end users can manage their own account (for example, reset their password) and the rules that apply. |  |  |
| `tags` _string array_ | Tags Sharding tags that control which gateways deploy this domain. |  | Optional: \{\} <br /> |
| `tokenExchangeSettings` _[TokenExchangeSettings](#tokenexchangesettings)_ | TokenExchangeSettings OAuth 2.0 Token Exchange (RFC 8693) configuration for the domain, covering impersonation and delegation. |  |  |
| `uma` _[UMASettings](#umasettings)_ | Uma Configuration of the domain's User-Managed Access (UMA 2.0) authorization features. |  |  |
| `vhostMode` _boolean_ | VhostMode Whether the domain is exposed through its virtual hosts rather than the default context path. When true, vhosts must be supplied.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `vhosts` _[VirtualHost](#virtualhost) array_ | Vhosts Virtual hosts the domain is exposed on, overriding the default context path. |  | Optional: \{\} <br /> |
| `webAuthnSettings` _[WebAuthnSettings](#webauthnsettings)_ | WebAuthnSettings WebAuthn (FIDO2) relying-party configuration governing passwordless and multi-factor authentication for the domain. |  |  |
| `webProtectionSettings` _[WebProtectionSettings](#webprotectionsettings)_ | WebProtectionSettings HTTP security headers applied to the domain's login and consent pages. |  |  |
| `contextRef` _[NamespacedName](#namespacedname)_ |  |  | Required: \{\} <br /> |


#### AMSecurityDomainStatus



AMSecurityDomainStatus defines the observed state of an AM security domain.



_Appears in:_
- [AMSecurityDomain](#amsecuritydomain)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | The Key of the security domain in the AM instance. |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization Key defined in the AM context. |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment Key defined in the AM context. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the security domain.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `lastRemotePayload` _string_ | The domain AM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths AM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### ApiDefinition



ApiDefinition is the Schema for the apidefinitions API.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `ApiDefinition` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ApiDefinitionV2Spec](#apidefinitionv2spec)_ |  |  |  |
| `status` _[ApiDefinitionStatus](#apidefinitionstatus)_ |  |  |  |


#### ApiDefinitionStatus



ApiDefinitionStatus defines the observed state of API Definition.



_Appears in:_
- [ApiDefinition](#apidefinition)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `organizationId` _string_ | The organization ID, if a management context has been defined to sync with an APIM instance |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID, if a management context has been defined to sync with an APIM instance |  | Optional: \{\} <br /> |
| `id` _string_ | The ID of the API definition in the Gravitee API Management instance (if an API context has been configured). |  | Optional: \{\} <br /> |
| `crossId` _string_ | The Cross ID is used to identify an API that has been promoted from one environment to another. |  |  |
| `processingStatus` _[ProcessingStatus](#processingstatus)_ | The processing status of the API definition. *** DEPRECATED *** |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the API.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `state` _[ApiState](#apistate)_ | The state of the API. Can be either STARTED or STOPPED. |  | Enum: [STARTED STOPPED] <br /> |
| `subscriptions` _integer_ | The number of subscriptions that reference the API |  |  |
| `errors` _[Errors](#errors)_ | When API has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |
| `plans` _object (keys:string, values:string)_ | This field is used to store the list of plans that have been created<br />for the API definition if a management context has been defined<br />to sync the API with an APIM instance |  | Optional: \{\} <br /> |


#### ApiDefinitionV2Spec



The API definition is the main resource handled by the Kubernetes Operator
Most of the configuration properties defined here are already documented
in the APIM Console API Reference.
See https://docs.gravitee.io/apim/3.x/apim_installguide_rest_apis_documentation.html



_Appears in:_
- [ApiDefinition](#apidefinition)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `description` _string_ | API description |  |  |
| `definition_context` _[DefinitionContext](#definitioncontext)_ | The definition context is used to inform a management API instance that this API definition<br />is managed using a kubernetes operator |  | Optional: \{\} <br /> |
| `lifecycle_state` _[LifecycleState](#lifecyclestate)_ | API life cycle state can be one of the values CREATED, PUBLISHED, UNPUBLISHED, DEPRECATED, ARCHIVED | CREATED | Enum: [CREATED PUBLISHED UNPUBLISHED DEPRECATED ARCHIVED] <br /> |
| `deployedAt` _integer_ | Shows the time that the API is deployed |  | Optional: \{\} <br /> |
| `gravitee` _[DefinitionVersion](#definitionversion)_ | The definition version of the API. For v1alpha1 resources, this field should always set to `2.0.0`. | 2.0.0 |  |
| `flow_mode` _[FlowMode](#flowmode)_ | The flow mode of the API. The value is either `DEFAULT` or `BEST_MATCH`. | DEFAULT | Enum: [DEFAULT BEST_MATCH] <br /> |
| `proxy` _[Proxy](#proxy)_ | The proxy of the API that specifies its VirtualHosts and Groups. |  |  |
| `services` _[Services](#services)_ | Contains different services for the API (EndpointDiscovery, HealthCheck ...) |  |  |
| `flows` _[Flow](#flow) array_ | The flow of the API | \{  \} | Optional: \{\} <br /> |
| `path_mappings` _string array_ | API Path mapping |  | Optional: \{\} <br /> |
| `plans` _[Plan](#plan) array_ | API plans | \{  \} | Optional: \{\} <br /> |
| `response_templates` _[ResponseTemplate](#responsetemplate)_ | A list of Response Templates for the API |  | Optional: \{\} <br /> |
| `members` _Member array_ | List of members associated with the API |  | Optional: \{\} <br /> |
| `pages` _[map[string]*Page](#map[string]*page)_ | A map of pages objects.<br />Keys uniquely identify pages and are used to keep them in sync<br />with APIM when using a management context.<br />Renaming a key is the equivalent of deleting the page and recreating<br />it holding a new ID in APIM. |  | Optional: \{\} <br /> |
| `execution_mode` _string_ | Execution mode that eventually runs the API in the gateway | v4-emulation-engine | Enum: [v3 v4-emulation-engine] <br /> |
| `consoleNotificationConfiguration` _[ConsoleNotificationConfiguration](#consolenotificationconfiguration)_ | ConsoleNotification struct sent to the mAPI, not part of the CRD spec. |  |  |
| `contextRef` _[NamespacedName](#namespacedname)_ |  |  |  |
| `local` _boolean_ | local defines if the api is local or not.<br />If true, the Operator will create the ConfigMaps for the Gateway and pushes the API to the Management API<br />but without setting the update flag in the datastore.<br />If false, the Operator will not create the ConfigMaps for the Gateway.<br />Instead, it pushes the API to the Management API and forces it to update the event in the datastore.<br />This will cause Gateways to fetch the APIs from the datastore | false | Optional: \{\} <br /> |


#### ApiResource









| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `ApiResource` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ApiResourceSpec](#apiresourcespec)_ |  |  |  |
| `status` _[ApiResourceStatus](#apiresourcestatus)_ |  |  |  |


#### ApiResourceSpec



ApiResourceSpec defines the desired state of ApiResource.



_Appears in:_
- [ApiResource](#apiresource)



#### ApiResourceStatus







_Appears in:_
- [ApiResource](#apiresource)



#### ApiV4Definition



ApiV4Definition is the Schema for the v4 apidefinitions API.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `ApiV4Definition` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ApiV4DefinitionSpec](#apiv4definitionspec)_ |  |  |  |
| `status` _[ApiV4DefinitionStatus](#apiv4definitionstatus)_ |  |  |  |


#### ApiV4DefinitionSpec



ApiV4DefinitionSpec defines the desired state of ApiDefinition.



_Appears in:_
- [ApiV4Definition](#apiv4definition)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `pages` _[map[string]*Page](#map[string]*page)_ | A map of pages objects.<br />Keys uniquely identify pages and are used to keep them in sync<br />with APIM when using a management context.<br />Renaming a key is the equivalent of deleting the page and recreating<br />it holding a new ID in APIM. |  | Optional: \{\} <br /> |
| `plans` _[map[string]*Plan](#map[string]*plan)_ | A map of plan identifiers to plan<br />Keys uniquely identify plans and are used to keep them in sync<br />when using a management context. |  | Optional: \{\} <br /> |
| `contextRef` _[NamespacedName](#namespacedname)_ |  |  |  |


#### ApiV4DefinitionStatus



ApiV4DefinitionStatus defines the observed state of API Definition.



_Appears in:_
- [ApiV4Definition](#apiv4definition)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `organizationId` _string_ | The organization ID, if a management context has been defined to sync with an APIM instance |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID, if a management context has been defined to sync with an APIM instance |  | Optional: \{\} <br /> |
| `id` _string_ | The ID of the API definition in the Gravitee API Management instance (if an API context has been configured). |  | Optional: \{\} <br /> |
| `crossId` _string_ | The Cross ID is used to identify an API that has been promoted from one environment to another. |  |  |
| `processingStatus` _[ProcessingStatus](#processingstatus)_ | The processing status of the API definition. *** DEPRECATED *** |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the API.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `state` _[ApiState](#apistate)_ | The state of the API. Can be either STARTED or STOPPED. |  | Enum: [STARTED STOPPED] <br /> |
| `subscriptions` _integer_ | The number of subscriptions that reference the API |  |  |
| `errors` _[Errors](#errors)_ | When API has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |
| `plans` _object (keys:string, values:string)_ | This field is used to store the list of plans that have been created<br />for the API definition if a management context has been defined<br />to sync the API with an APIM instance |  | Optional: \{\} <br /> |
| `lastRemotePayload` _string_ | The spec APIM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths APIM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### Application









| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `Application` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ApplicationSpec](#applicationspec)_ |  |  |  |
| `status` _[ApplicationStatus](#applicationstatus)_ |  |  |  |


#### ApplicationSpec



Application is the main resource handled by the Kubernetes Operator



_Appears in:_
- [Application](#application)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Application name |  | Required: \{\} <br /> |
| `description` _string_ | Application Description |  | Required: \{\} <br /> |
| `id` _string_ | io.gravitee.definition.model.Application<br />Application ID |  |  |
| `hrid` _string_ |  |  |  |
| `background` _string_ | The base64 encoded background to use for this application when displaying it on the portal |  | Optional: \{\} <br /> |
| `domain` _string_ | Application domain |  | Optional: \{\} <br /> |
| `groups` _string array_ | Application groups |  | Optional: \{\} <br /> |
| `picture` _string_ | Deprecated: ignored by APIM, will be removed in 2027-12. Use pictureUrl.<br />The base64 encoded picture to use for this application when displaying it on the portal (if not relying on an URL) |  | Optional: \{\} <br /> |
| `pictureUrl` _string_ | A URL pointing to the picture to use when displaying the application on the portal |  | Optional: \{\} <br /> |
| `settings` _[Setting](#setting)_ | Application settings |  | Required: \{\} <br /> |
| `notifyMembers` _boolean_ | Notify members when they are added to the application |  | Optional: \{\} <br /> |
| `metadata` _[Metadata](#metadata)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `members` _[Member](#member)_ | Application members |  | Optional: \{\} <br /> |
| `contextRef` _[NamespacedName](#namespacedname)_ |  |  | Required: \{\} <br /> |


#### ApplicationStatus



ApplicationStatus defines the observed state of Application.



_Appears in:_
- [Application](#application)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `organizationId` _string_ | The organization ID, if a management context has been defined to sync with an APIM instance |  |  |
| `environmentId` _string_ | The environment ID, if a management context has been defined to sync with an APIM instance |  |  |
| `id` _string_ | The ID of the Application, if a management context has been defined to sync with an APIM instance |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the Application.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `processingStatus` _[ProcessingStatus](#processingstatus)_ | *** DEPRECATED *** The processing status of the Application.<br />The value is `Completed` if the sync with APIM succeeded, Failed otherwise. |  |  |
| `subscriptions` _integer_ | The number of subscriptions that reference the application |  |  |
| `errors` _[Errors](#errors)_ | When application has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |
| `lastRemotePayload` _string_ | The application APIM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths APIM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### AuthzEntity



AuthzEntity is a principal or a resource of Gravitee Authorization Management as a Kubernetes
resource, published to the PDP gateways its targets name. One entity of the environment holds
an entityId: an id another entity holds is refused, naming the source that declared it.

A target names an AuthzPdp through pdpRef, or a routing scope no AuthzPdp declares through
scope. A pdpRef waits on ResolvedRefs=False until the AuthzPdp has a routing scope.

Deleting an AuthzEntity deletes its RESOURCE children on the platform, theirs in turn, and detaches
the PRINCIPAL children of each entity deleted. Each AuthzEntity the cascade reaches is applied
again: a PRINCIPAL as declared, a RESOURCE refused, its Accepted condition naming the parent that
no longer exists. A delete that would remove more entities than the platform's cascade limit is
refused (413): the resource stays Terminating, its Accepted condition naming the reason.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `AuthzEntity` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[AuthzEntitySpec](#authzentityspec)_ |  |  |  |
| `status` _[AuthzEntityStatus](#authzentitystatus)_ |  |  |  |


#### AuthzEntitySpec



AuthzEntitySpec defines the desired state of an AuthzEntity.



_Appears in:_
- [AuthzEntity](#authzentity)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `entityId` _string_ | Id of the entity in policies, without its type: agents, not Group::"agents". One entity of<br />the environment holds it: an id another entity holds is refused, naming that entity's source.<br />Immutable. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `kind` _string_ | Whether the entity acts (PRINCIPAL) or is acted upon (RESOURCE). Immutable. |  | Enum: [PRINCIPAL RESOURCE] <br />Required: \{\} <br /> |
| `entityType` _string_ | Type of the entity, spelled the way the engine spells it: Group, not group. A built-in type<br />sets the kind. Immutable. |  | MaxLength: 255 <br />Pattern: `^[_a-zA-Z][_a-zA-Z0-9]*(?:::[_a-zA-Z][_a-zA-Z0-9]*)*$` <br />Required: \{\} <br /> |
| `attributes` _[GenericStringMap](#genericstringmap)_ | Attributes of the entity, replaced whole on every apply. A key starting with _ is reserved<br />to the platform and refused. |  | Optional: \{\} <br /> |
| `parents` _[Parent](#parent) array_ | The entities this one is a member of, replaced whole on every apply. Each is declared once,<br />and never in a cycle. |  | Optional: \{\} <br /> |
| `active` _boolean_ | Whether the entity is published to the PDP gateways it targets. | true | Optional: \{\} <br /> |
| `targets` _[Target](#target) array_ | The PDP gateways the entity is published to. Empty, it is published to the default engine on<br />every gateway. An Action entity takes none. Deleting the AuthzPdp a pdpRef names removes its<br />scope here; the platform refuses that delete when the entity would be left with no target. |  | Optional: \{\} <br /> |
| `contextRef` _[NamespacedName](#namespacedname)_ | Reference to a ManagementContext that determines which APIM instance this entity is created<br />in. Immutable: the operator deletes an entity through its current context only, so an entity<br />moved to another one would stay on the first platform, published to its targets.<br />The message is static: refs.NamespacedName strings carry no maxLength, so a message naming<br />both values exceeds the API server's CEL cost budget and the CRD is refused. Required, so the<br />rule also holds without the admission webhook: CEL compares the field only when both sides have it. |  | Required: \{\} <br /> |


#### AuthzEntityStatus



AuthzEntityStatus defines the observed state of an AuthzEntity.



_Appears in:_
- [AuthzEntity](#authzentity)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the entity in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `hrid` _string_ | The human-readable ID the platform addresses this entity by, derived from the resource<br />namespace and name. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the AuthzEntity.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs"<br />* "AutomationAPIManaged" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When the entity has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |
| `lastRemotePayload` _string_ | The entity APIM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths APIM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### AuthzPdp



AuthzPdp is a PDP gateway of Gravitee Authorization Management as a Kubernetes resource: the
engine it runs (targetPdpId), the gateways it runs on (tag) and its AuthZEN endpoint. Its
status.routingScope is what the pdpRef of a schema, an entity or a policy resolves to.

Deleting an AuthzPdp removes its routing scope from the targets of every schema, entity and
policy that named it, and a resource whose pdpRef still names it waits on ResolvedRefs=False.
The platform refuses a delete that would leave a policy or an entity with no target: the
AuthzPdp then stays in Terminating, its Accepted condition naming the reason, until those are
retargeted.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `AuthzPdp` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[AuthzPdpSpec](#authzpdpspec)_ |  |  |  |
| `status` _[AuthzPdpStatus](#authzpdpstatus)_ |  |  |  |


#### AuthzPdpSpec



AuthzPdpSpec defines the desired state of an AuthzPdp.



_Appears in:_
- [AuthzPdp](#authzpdp)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Display name of the PDP gateway. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `targetPdpId` _string_ | The PDP engine the gateway runs. Every AuthzPdp of one targetPdpId shares the engine and its<br />strict value. Immutable. |  | MaxLength: 255 <br />Pattern: `^[A-Za-z0-9_.-]+$` <br />Required: \{\} <br /> |
| `tag` _string_ | Sharding tag of the gateways that run the PDP; omit it for an untagged gateway. Immutable. |  | MaxLength: 64 <br />Optional: \{\} <br />Pattern: `^-?[a-z0-9]+(-[a-z0-9]+)*$` <br /> |
| `strict` _boolean_ | Whether the engine checks policies and entities against its schema. Defaults to false.<br />Shared by every PDP of the targetPdpId: on create it must agree with the registered ones, and<br />a change aligns them all with a warning naming each. Two AuthzPdp resources of one<br />targetPdpId that disagree overwrite each other on every reconcile. |  | Optional: \{\} <br /> |
| `endpoint` _[Endpoint](#endpoint)_ | The AuthZEN endpoint of the PDP. Omitted, the PDP has none, and an existing one is deleted. |  | Optional: \{\} <br /> |
| `contextRef` _[NamespacedName](#namespacedname)_ | Reference to a ManagementContext that determines which APIM instance this PDP gateway is<br />created in. Immutable: the operator deletes a PDP through its current context only, so a PDP<br />moved to another one would stay on the first platform with its routing scope and endpoint.<br />The message is static: refs.NamespacedName strings carry no maxLength, so a message naming<br />both values exceeds the API server's CEL cost budget and the CRD is refused. Required, so the<br />rule also holds without the admission webhook: CEL compares the field only when both sides have it. |  | Required: \{\} <br /> |


#### AuthzPdpStatus



AuthzPdpStatus defines the observed state of an AuthzPdp.



_Appears in:_
- [AuthzPdp](#authzpdp)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the PDP gateway in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `hrid` _string_ | The human-readable ID the platform addresses this PDP gateway by, derived from the<br />resource namespace and name. |  | Optional: \{\} <br /> |
| `routingScope` _string_ | targetPdpId@tag, or targetPdpId when untagged: what the pdpRef of a schema, an entity or a<br />policy resolves to. Empty until the platform has the PDP gateway. |  | Optional: \{\} <br /> |
| `wellKnownPath` _string_ | The AuthZEN discovery path of the endpoint. Absent without an endpoint, or when another API<br />already held that path when the endpoint was created. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the AuthzPdp.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs"<br />* "AutomationAPIManaged" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When the PDP gateway has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |
| `lastRemotePayload` _string_ | The PDP APIM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths APIM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### AuthzPolicy



AuthzPolicy is a GAPL policy of Gravitee Authorization Management as a Kubernetes resource,
deployed to the PDP gateways its targets name. One policy of the environment holds an entityId:
an id another policy holds is refused, naming that policy.

A target names an AuthzPdp through pdpRef, or a routing scope no AuthzPdp declares through
scope. A pdpRef waits on ResolvedRefs=False until the AuthzPdp has a routing scope.

Every apply deploys the policy: a policy disabled in the Console is deployed again by the next
spec change, with a warning that says so. The ManagementContext's token needs the
ENVIRONMENT_AUTHZ_PDP UPDATE permission to apply a policy and to delete a deployed one: a delete
refused for it leaves the resource Terminating, its Accepted condition naming the reason.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `AuthzPolicy` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[AuthzPolicySpec](#authzpolicyspec)_ |  |  |  |
| `status` _[AuthzPolicyStatus](#authzpolicystatus)_ |  |  |  |


#### AuthzPolicySpec



AuthzPolicySpec defines the desired state of an AuthzPolicy.



_Appears in:_
- [AuthzPolicy](#authzpolicy)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `entityId` _string_ | Id of the policy in the engine and in the Console: policy. then one or more segments<br />separated by a dot. One policy of the environment holds it: an id another policy holds is<br />refused, naming that policy. Immutable. |  | MaxLength: 255 <br />Pattern: `^policy(\.[A-Za-z0-9_:-]+)+$` <br />Required: \{\} <br /> |
| `name` _string_ | Display name of the policy in the Console. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `policyType` _string_ | What the policy governs, as the Console groups policies. Immutable. |  | Enum: [MCP AGENT MODEL API CUSTOM] <br />Required: \{\} <br /> |
| `policyText` _string_ | The GAPL text, one or more permit and forbid statements, replaced whole on every apply. A<br />text that does not parse, or a template (?principal, ?resource), is refused. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `targets` _[Target](#target) array_ | The PDP gateways the policy is deployed to. Empty, it is deployed to the default engine on<br />every gateway, the only engine an MCP proxy asks. Deleting the AuthzPdp a pdpRef names removes<br />its scope here; the platform refuses that delete when the policy would be left with no target. |  | Optional: \{\} <br /> |
| `contextRef` _[NamespacedName](#namespacedname)_ | Reference to a ManagementContext that determines which APIM instance this policy is created<br />in. Immutable: the operator deletes a policy through its current context only, so a policy<br />moved to another one would stay on the first platform, deployed to its targets.<br />The message is static: refs.NamespacedName strings carry no maxLength, so a message naming<br />both values exceeds the API server's CEL cost budget and the CRD is refused. Required, so the<br />rule also holds without the admission webhook: CEL compares the field only when both sides have it. |  | Required: \{\} <br /> |


#### AuthzPolicyStatus



AuthzPolicyStatus defines the observed state of an AuthzPolicy.



_Appears in:_
- [AuthzPolicy](#authzpolicy)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the policy in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `hrid` _string_ | The human-readable ID the platform addresses this policy by, derived from the resource<br />namespace and name. |  | Optional: \{\} <br /> |
| `policyStatus` _string_ | Whether the PDP gateways enforce the policy, as the last apply answered: DEPLOYED after every<br />accepted apply. A disable in the Console is not reflected until the next apply, which deploys<br />the policy again. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the AuthzPolicy.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs"<br />* "AutomationAPIManaged" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When the policy has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |
| `lastRemotePayload` _string_ | The policy APIM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths APIM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### AuthzSchema



AuthzSchema is a GAPL schema document of Gravitee Authorization Management as a Kubernetes
resource, published to the PDP gateway its target names. A PDP gateway holds one schema
document: a target another schema holds is refused.

A target names an AuthzPdp through pdpRef, or a routing scope no AuthzPdp declares through
scope. A pdpRef waits on ResolvedRefs=False until the AuthzPdp has a routing scope. Deleting
that AuthzPdp removes the target on the platform: the document stays stored and published
nowhere, and the AuthzSchema waits on ResolvedRefs=False until its pdpRef names another AuthzPdp.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `AuthzSchema` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[AuthzSchemaSpec](#authzschemaspec)_ |  |  |  |
| `status` _[AuthzSchemaStatus](#authzschemastatus)_ |  |  |  |


#### AuthzSchemaSpec



AuthzSchemaSpec defines the desired state of an AuthzSchema.



_Appears in:_
- [AuthzSchema](#authzschema)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Display name of the schema document. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `target` _[Target](#target)_ | The PDP gateway that enforces the document. One document per gateway: a target another<br />schema holds is refused. Omitted, the document is stored and published nowhere. Deleting<br />the AuthzPdp a pdpRef names removes the target on the platform. |  | Optional: \{\} <br /> |
| `schema` _string_ | The GAPL schema text, replaced whole on every apply. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `contextRef` _[NamespacedName](#namespacedname)_ | Reference to a ManagementContext that determines which APIM instance this schema document<br />is created in. Immutable: the operator deletes a schema through its current context only, so<br />a schema moved to another one would stay on the first platform, published to its target.<br />The message is static: refs.NamespacedName strings carry no maxLength, so a message naming<br />both values exceeds the API server's CEL cost budget and the CRD is refused. Required, so the<br />rule also holds without the admission webhook: CEL compares the field only when both sides have it. |  | Required: \{\} <br /> |


#### AuthzSchemaStatus



AuthzSchemaStatus defines the observed state of an AuthzSchema.



_Appears in:_
- [AuthzSchema](#authzschema)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the schema document in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `hrid` _string_ | The human-readable ID the platform addresses this schema document by, derived from the<br />resource namespace and name. |  | Optional: \{\} <br /> |
| `target` _string_ | The routing scope the platform publishes the document to, as it answered the last apply.<br />Empty for a document with no target. A failed apply leaves it as it was. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the AuthzSchema.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs"<br />* "AutomationAPIManaged" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When the schema document has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |
| `lastRemotePayload` _string_ | The schema APIM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths APIM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### CatalogMcpServer



CatalogMcpServer is an upstream MCP server registered in the Gravitee AI Catalog as a
Kubernetes resource. The platform discovers the tools, prompts and resources the server
exposes and reports them in the status.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `CatalogMcpServer` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[CatalogMcpServerSpec](#catalogmcpserverspec)_ |  |  |  |
| `status` _[CatalogMcpServerStatus](#catalogmcpserverstatus)_ |  |  |  |


#### CatalogMcpServerSpec



CatalogMcpServerSpec defines the desired state of a CatalogMcpServer.



_Appears in:_
- [CatalogMcpServer](#catalogmcpserver)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `entityId` _string_ | Stable catalog identity of the server: lowercase, dot-separated segments, first segment<br />`mcp-server`. Validated, never repaired, and immutable once the server exists. A policy names<br />the server by status.authPolicyRef, not by this id. |  | MaxLength: 255 <br />Pattern: `^mcp-server\.[a-z0-9_-]+(\.[a-z0-9_-]+)*$` <br />Required: \{\} <br /> |
| `description` _string_ |  |  | Optional: \{\} <br /> |
| `connection` _[Connection](#connection)_ |  |  | Required: \{\} <br /> |
| `contextRef` _[NamespacedName](#namespacedname)_ | Reference to a ManagementContext that determines which APIM instance this server is registered in. |  |  |


#### CatalogMcpServerStatus



CatalogMcpServerStatus defines the observed state of a CatalogMcpServer.



_Appears in:_
- [CatalogMcpServer](#catalogmcpserver)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the catalog server in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `hrid` _string_ | The human-readable ID the platform addresses this server by, derived from the<br />resource namespace and name. |  | Optional: \{\} <br /> |
| `authPolicyRef` _string_ | What an AuthzPolicy names the server by, derived from entityId, e.g. MCPServer::"github". |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the CatalogMcpServer.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs"<br />* "AutomationAPIManaged" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When the server has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |
| `lastSyncedAt` _string_ | When the platform last discovered the server, as an RFC 3339 date-time. |  | Optional: \{\} <br /> |
| `protocolVersion` _string_ | MCP protocol version negotiated with the server. |  | Optional: \{\} <br /> |
| `serverInfo` _[ServerInfo](#serverinfo)_ |  |  | Optional: \{\} <br /> |
| `tools` _[Tool](#tool) array_ |  |  | Optional: \{\} <br /> |
| `prompts` _[Prompt](#prompt) array_ |  |  | Optional: \{\} <br /> |
| `resources` _[Resource](#resource) array_ |  |  | Optional: \{\} <br /> |
| `lastRemotePayload` _string_ | The server APIM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths APIM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |




#### Dictionary



Dictionary is a Gravitee APIM dictionary managed as a Kubernetes resource.
Dictionaries provide key/value data that can be referenced in API policies
using Gravitee EL expressions: `{#dictionaries['hrid']['key']}`.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `Dictionary` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[DictionarySpec](#dictionaryspec)_ |  |  |  |
| `status` _[DictionaryStatus](#dictionarystatus)_ |  |  |  |


#### DictionarySpec



DictionarySpec defines the desired state of a Dictionary.



_Appears in:_
- [Dictionary](#dictionary)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Display name of the dictionary. |  | Required: \{\} <br /> |
| `description` _string_ | Detailed description of the dictionary. |  | Optional: \{\} <br /> |
| `deployed` _boolean_ | If true, a MANUAL dictionary is deployed in the gateway and a DYNAMIC dictionary is started.<br />Setting this back to false will stop or undeploy the dictionary. |  | Required: \{\} <br /> |
| `type` _[DictionaryType](#dictionarytype)_ |  |  | Enum: [MANUAL DYNAMIC] <br />Required: \{\} <br /> |
| `manual` _[ManualSpec](#manualspec)_ | Manual dictionary specification. Required when type is MANUAL, forbidden when type is DYNAMIC. |  | Optional: \{\} <br /> |
| `dynamic` _[DynamicSpec](#dynamicspec)_ | Dynamic dictionary specification. Required when type is DYNAMIC, forbidden when type is MANUAL. |  | Optional: \{\} <br /> |
| `contextRef` _[NamespacedName](#namespacedname)_ | Reference to a ManagementContext that determines which APIM instance this dictionary is synced to. |  |  |


#### DictionaryStatus



DictionaryStatus defines the observed state of a Dictionary.



_Appears in:_
- [Dictionary](#dictionary)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the Dictionary in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the Dictionary.<br />Known condition types are:<br />* "Accepted" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When dictionary has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |
| `lastRemotePayload` _string_ | The dictionary APIM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths APIM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### Documentation



Documentation is a single page of documentation (Gravitee Markdown, OpenAPI
or AsyncAPI) for the next-gen developer portal. A Documentation page is
attached to exactly one of a Portal or an API; the APIM management context is
derived from the referenced resource.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `Documentation` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[DocumentationSpec](#documentationspec)_ |  |  |  |
| `status` _[DocumentationStatus](#documentationstatus)_ |  |  |  |


#### DocumentationSpec



DocumentationSpec defines the desired state of a Documentation.



_Appears in:_
- [Documentation](#documentation)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Display name of the documentation page. |  | Required: \{\} <br /> |
| `type` _[PageType](#pagetype)_ | The type of the documentation page. |  | Enum: [GRAVITEE_MARKDOWN OPENAPI ASYNCAPI] <br />Required: \{\} <br /> |
| `content` _string_ | The content of the documentation page. |  | Required: \{\} <br /> |
| `location` _string_ | The path in the owning resource's navigation hierarchy where this page<br />should appear. The page is only visible if this matches a path defined<br />in the Portal's or API's navigation. |  | Optional: \{\} <br />Pattern: `^/` <br /> |
| `order` _integer_ | Optional display order of this page relative to its siblings at the same<br />location. |  | Optional: \{\} <br /> |
| `area` _[PageArea](#pagearea)_ | The area of the portal where this page is displayed. Defaults to<br />TOP_NAVBAR when left empty. Setting HOMEPAGE makes this page the portal<br />homepage, replacing any homepage previously defined for that portal. |  | Enum: [TOP_NAVBAR HOMEPAGE] <br />Optional: \{\} <br /> |
| `visibility` _[Visibility](#visibility)_ | Whether this entry is shown to anonymous visitors of the portal.<br />Left unset, APIM resolves it: the entry inherits the visibility of its<br />parent folder, and a root entry defaults to PUBLIC. A PUBLIC entry under<br />a PRIVATE parent is rejected. |  | Enum: [PUBLIC PRIVATE] <br />Optional: \{\} <br /> |
| `portalRef` _[NamespacedName](#namespacedname)_ | Reference to the Portal this documentation page is attached to.<br />Mutually exclusive with apiRef; exactly one of the two must be set. |  | Optional: \{\} <br /> |
| `apiRef` _[NamespacedName](#namespacedname)_ | Reference to the API this documentation page is attached to. Only v4 APIs<br />(ApiV4Definition) are supported by the next-gen portal; the referenced<br />kind defaults to ApiV4Definition when left empty.<br />Mutually exclusive with portalRef; exactly one of the two must be set. |  | Optional: \{\} <br /> |


#### DocumentationStatus



DocumentationStatus defines the observed state of a Documentation.



_Appears in:_
- [Documentation](#documentation)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the Documentation page in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the Documentation.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When the documentation page has been created regardless of errors, this<br />field is used to persist the error message encountered during admission |  |  |
| `lastRemotePayload` _string_ | The documentation page APIM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths APIM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### GatewayClassParameters









| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `GatewayClassParameters` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[GatewayClassParametersSpec](#gatewayclassparametersspec)_ |  |  |  |
| `status` _[GatewayClassParametersStatus](#gatewayclassparametersstatus)_ |  |  |  |


#### GatewayClassParametersSpec



GatewayClassParametersSpec defines the desired state of GatewayClassParameters



_Appears in:_
- [GatewayClassParameters](#gatewayclassparameters)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `gravitee` _[GraviteeConfig](#graviteeconfig)_ | The gravitee section controls Gravitee specific features<br />and allows you to configure and customize our implementation<br />of the Kubernetes Gateway API. |  | Optional: \{\} <br /> |
| `kubernetes` _[KubernetesConfig](#kubernetesconfig)_ | The kubernetes section of the GatewayClassParameters<br />spec lets you customize core Kubernetes resources<br />that are part of your Gateway deployments. |  | Optional: \{\} <br /> |


#### GatewayClassParametersStatus







_Appears in:_
- [GatewayClassParameters](#gatewayclassparameters)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ |  |  |  |


#### Group









| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `Group` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[GroupSpec](#groupspec)_ |  |  |  |
| `status` _[GroupStatus](#groupstatus)_ |  |  |  |


#### GroupSpec







_Appears in:_
- [Group](#group)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `contextRef` _[NamespacedName](#namespacedname)_ |  |  |  |


#### GroupStatus







_Appears in:_
- [Group](#group)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the Group in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the Group.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `processingStatus` _[ProcessingStatus](#processingstatus)_ | The processing status of the Group. *** DEPRECATED *** |  |  |
| `members` _integer_ | The number of members added to this group |  |  |
| `errors` _[Errors](#errors)_ | When group has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |
| `lastRemotePayload` _string_ | The group APIM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths APIM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### KafkaRoute









| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `KafkaRoute` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[KafkaRouteSpec](#kafkaroutespec)_ |  |  |  |
| `status` _[KafkaRouteStatus](#kafkaroutestatus)_ |  |  |  |


#### KafkaRouteSpec







_Appears in:_
- [KafkaRoute](#kafkaroute)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `parentRefs` _[ParentReference](#parentreference) array_ | ParentRefs references the resources (usually Gateways) that a Route wants<br />to be attached to. Note that the referenced parent resource needs to<br />allow this for the attachment to be complete. For Gateways, that means<br />the Gateway needs to allow attachment from Routes of this kind and<br />namespace. For Services, that means the Service must either be in the same<br />namespace for a "producer" route, or the mesh implementation must support<br />and allow "consumer" routes for the referenced Service. ReferenceGrant is<br />not applicable for governing ParentRefs to Services - it is not possible to<br />create a "producer" route for a Service in a different namespace from the<br />Route.<br />There are two kinds of parent resources with "Core" support:<br />* Gateway (Gateway conformance profile)<br />* Service (Mesh conformance profile, ClusterIP Services only)<br />This API may be extended in the future to support additional kinds of parent<br />resources.<br />ParentRefs must be _distinct_. This means either that:<br />* They select different objects.  If this is the case, then parentRef<br />  entries are distinct. In terms of fields, this means that the<br />  multi-part key defined by `group`, `kind`, `namespace`, and `name` must<br />  be unique across all parentRef entries in the Route.<br />* They do not select different objects, but for each optional field used,<br />  each ParentRef that selects the same object must set the same set of<br />  optional fields to different values. If one ParentRef sets a<br />  combination of optional fields, all must set the same combination.<br />Some examples:<br />* If one ParentRef sets `sectionName`, all ParentRefs referencing the<br />  same object must also set `sectionName`.<br />* If one ParentRef sets `port`, all ParentRefs referencing the same<br />  object must also set `port`.<br />* If one ParentRef sets `sectionName` and `port`, all ParentRefs<br />  referencing the same object must also set `sectionName` and `port`.<br />It is possible to separately reference multiple distinct objects that may<br />be collapsed by an implementation. For example, some implementations may<br />choose to merge compatible Gateway Listeners together. If that is the<br />case, the list of routes attached to those resources should also be<br />merged.<br />Note that for ParentRefs that cross namespace boundaries, there are specific<br />rules. Cross-namespace references are only valid if they are explicitly<br />allowed by something in the namespace they are referring to. For example,<br />Gateway has the AllowedRoutes field, and ReferenceGrant provides a<br />generic way to enable other kinds of cross-namespace reference.<br /> |
| `useDefaultGateways` _[GatewayDefaultScope](#gatewaydefaultscope)_ | UseDefaultGateways indicates the default Gateway scope to use for this<br />Route. If unset (the default) or set to None, the Route will not be<br />attached to any default Gateway; if set, it will be attached to any<br />default Gateway supporting the named scope, subject to the usual rules<br />about which Routes a Gateway is allowed to claim.<br />Think carefully before using this functionality! The set of default<br />Gateways supporting the requested scope can change over time without<br />any notice to the Route author, and in many situations it will not be<br />appropriate to request a default Gateway for a given Route -- for<br />example, a Route with specific security requirements should almost<br />certainly not use a default Gateway.<br /> |
| `hostname` _[Hostname](#hostname)_ | Hostname is used to uniquely route clients to this API.<br />Your client must trust the certificate provided by the gateway,<br />and as there is a variable host in the proxy bootstrap server URL,<br />you likely need to request a wildcard SAN for the certificate presented by the gateway.<br />If empty, the hostname defined in the Kafka listener of the parent will be used. |  | MaxLength: 253 <br />MinLength: 1 <br />Pattern: `^(\*\.)?[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$` <br />Optional: \{\} <br /> |
| `backendRefs` _[KafkaBackendRef](#kafkabackendref) array_ | BackendRefs defines the backend(s) where matching requests should be sent. |  | MaxItems: 16 <br />MinItems: 1 <br /> |
| `filters` _[KafkaRouteFilter](#kafkaroutefilter) array_ | Filters define the filters that are applied to Kafka trafic matching this route. |  | MaxItems: 16 <br />Optional: \{\} <br /> |
| `options` _object (keys:[AnnotationKey](#annotationkey), values:[AnnotationValue](#annotationvalue))_ | Options are a list of key/value pairs to enable extended configuration specific<br />to an |  | MaxProperties: 16 <br />Optional: \{\} <br /> |


#### KafkaRouteStatus







_Appears in:_
- [KafkaRoute](#kafkaroute)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `parents` _RouteParentStatus array_ | Parents is a list of parent resources (usually Gateways) that are<br />associated with the route, and the status of the route with respect to<br />each parent. When this route attaches to a parent, the controller that<br />manages the parent must add an entry to this list when the controller<br />first sees the route and should update the entry as appropriate when the<br />route or gateway is modified.<br />Note that parent references that cannot be resolved by an implementation<br />of this API will not be added to this list. Implementations of this API<br />can only populate Route status for the Gateways/parent resources they are<br />responsible for.<br />A maximum of 32 Gateways will be represented in this list. An empty list<br />means the route has not been attached to any Gateway.<br /> |


#### ManagementContext









| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `ManagementContext` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ManagementContextSpec](#managementcontextspec)_ |  |  |  |
| `status` _[ManagementContextStatus](#managementcontextstatus)_ |  |  |  |


#### ManagementContextSpec



ManagementContext represents the configuration for a specific environment



_Appears in:_
- [ManagementContext](#managementcontext)



#### ManagementContextStatus



ManagementContextStatus defines the observed state of an API Context.



_Appears in:_
- [ManagementContext](#managementcontext)



#### McpProxy



McpProxy is a Gravitee MCP proxy as a Kubernetes resource: either a single upstream MCP
server fronted whole (mode PROXY) or a Studio exposing tools selected across
CatalogMcpServer resources (mode STUDIO).





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `McpProxy` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[McpProxySpec](#mcpproxyspec)_ |  |  |  |
| `status` _[McpProxyStatus](#mcpproxystatus)_ |  |  |  |


#### McpProxySpec



McpProxySpec defines the desired state of an McpProxy.



_Appears in:_
- [McpProxy](#mcpproxy)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `entityId` _string_ | Stable identity of the proxy, the name authorization policies reference: lowercase,<br />dot-separated segments, first segment `mcp-proxy`. Immutable. |  | MaxLength: 255 <br />Pattern: `^mcp-proxy\.[a-z0-9_-]+(\.[a-z0-9_-]+)*$` <br />Required: \{\} <br /> |
| `name` _string_ | Display name. |  | Required: \{\} <br /> |
| `description` _string_ |  |  | Optional: \{\} <br /> |
| `contextPath` _string_ |  |  | Pattern: `^/` <br />Required: \{\} <br /> |
| `mode` _[Mode](#mode)_ | PROXY requires the proxy block, STUDIO the studio block. Immutable. |  | Enum: [PROXY STUDIO] <br />Required: \{\} <br /> |
| `proxy` _[Proxy](#proxy)_ | Required when mode is PROXY. |  | Optional: \{\} <br /> |
| `studio` _[Studio](#studio)_ | Required when mode is STUDIO. |  | Optional: \{\} <br /> |
| `state` _[LifecycleState](#lifecyclestate)_ | STARTED starts the proxy and redeploys it when it changed; STOPPED stops it and keeps later<br />changes stored until it is started again. | STARTED | Enum: [STARTED STOPPED] <br />Optional: \{\} <br /> |
| `flowExecution` _[FlowExecution](#flowexecution)_ |  |  | Optional: \{\} <br /> |
| `flows` _[Flow](#flow) array_ | Proxy-level flows. The manifest owns them: omitted means none. |  | Optional: \{\} <br /> |
| `identityProviders` _[IdentityProvider](#identityprovider) array_ |  |  | Optional: \{\} <br /> |
| `plans` _[Plan](#plan) array_ |  |  | MinItems: 1 <br />Required: \{\} <br /> |
| `contextRef` _[NamespacedName](#namespacedname)_ | Reference to a ManagementContext that determines which APIM instance this proxy is created in. |  |  |


#### McpProxyStatus



McpProxyStatus defines the observed state of a McpProxy.



_Appears in:_
- [McpProxy](#mcpproxy)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the MCP proxy in the Gravitee API Management instance, also the id of the API<br />behind it |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `hrid` _string_ | The human-readable ID the platform addresses this proxy by, derived from the<br />resource namespace and name. |  | Optional: \{\} <br /> |
| `state` _string_ | The lifecycle state the platform observes. |  | Optional: \{\} <br /> |
| `tools` _[StudioToolStatus](#studiotoolstatus) array_ | The tools a Studio exposes, in the order of the platform's state, with their catalog<br />identities and the references policies name them by. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the McpProxy.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs"<br />* "AutomationAPIManaged" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When the proxy has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |
| `lastRemotePayload` _string_ | The proxy APIM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths APIM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### Notification



Notification defines notification settings in Gravitee





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `Notification` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[NotificationSpec](#notificationspec)_ |  |  |  |
| `status` _[NotificationStatus](#notificationstatus)_ |  |  |  |


#### NotificationSpec



NotificationSpec defines the desired state of a Notification.
It is to be referenced in an API.



_Appears in:_
- [Notification](#notification)



#### NotificationStatus



NotificationStatus defines the observed state of the Notification.



_Appears in:_
- [Notification](#notification)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions are the condition that must be met by the Notification<br />"Accepted" condition is used to indicate if the `Notification` can be used by another resource.<br />"ResolveRef" condition is used to indicate if an error occurred while resolving console groups. | \{  \} |  |


#### Portal



Portal is a Gravitee next-gen developer portal managed as a Kubernetes resource.
A Portal is an environment-level object carrying its own navigation hierarchy.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `Portal` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[PortalSpec](#portalspec)_ |  |  |  |
| `status` _[PortalStatus](#portalstatus)_ |  |  |  |


#### PortalLink



PortalLink attaches an external navigation link to exactly one of a Portal
(portalRef) or an API (apiRef) at a chosen location in the owning
resource's navigation hierarchy. The APIM management context is derived
from the referenced Portal or API.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `PortalLink` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[PortalLinkSpec](#portallinkspec)_ |  |  |  |
| `status` _[PortalLinkStatus](#portallinkstatus)_ |  |  |  |


#### PortalLinkSpec



PortalLinkSpec defines the desired state of a PortalLink.



_Appears in:_
- [PortalLink](#portallink)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Display name of the link. |  | Required: \{\} <br /> |
| `href` _string_ | The URL this link points to. |  | Required: \{\} <br /> |
| `location` _string_ | The path in the owning resource's navigation hierarchy where this link<br />should appear. The link is only visible if this matches a path defined<br />in the Portal's or API's navigation. |  | Optional: \{\} <br />Pattern: `^/` <br /> |
| `order` _integer_ | Optional display order of this link relative to its siblings at the<br />same location. |  | Optional: \{\} <br /> |
| `visibility` _[Visibility](#visibility)_ | Whether this entry is shown to anonymous visitors of the portal.<br />Left unset, APIM resolves it: the entry inherits the visibility of its<br />parent folder, and a root entry defaults to PUBLIC. A PUBLIC entry under<br />a PRIVATE parent is rejected. |  | Enum: [PUBLIC PRIVATE] <br />Optional: \{\} <br /> |
| `portalRef` _[NamespacedName](#namespacedname)_ | Reference to the Portal this link is attached to.<br />Mutually exclusive with apiRef; exactly one of the two must be set. |  | Optional: \{\} <br /> |
| `apiRef` _[NamespacedName](#namespacedname)_ | Reference to the API this link is attached to. Only v4 APIs<br />(ApiV4Definition) are supported by the next-gen portal; the referenced<br />kind defaults to ApiV4Definition when left empty.<br />Mutually exclusive with portalRef; exactly one of the two must be set. |  | Optional: \{\} <br /> |


#### PortalLinkStatus



PortalLinkStatus defines the observed state of a PortalLink.



_Appears in:_
- [PortalLink](#portallink)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the PortalLink in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the PortalLink.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When the portal link has been created regardless of errors, this field<br />is used to persist the error message encountered during admission |  |  |
| `lastRemotePayload` _string_ | The link APIM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths APIM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### PortalListing



PortalListing publishes one or more APIs to a Portal at chosen locations in
the portal's navigation hierarchy. The APIM management context is derived
from the referenced Portal.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `PortalListing` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[PortalListingSpec](#portallistingspec)_ |  |  |  |
| `status` _[PortalListingStatus](#portallistingstatus)_ |  |  |  |


#### PortalListingSpec



PortalListingSpec defines the desired state of a PortalListing.



_Appears in:_
- [PortalListing](#portallisting)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `portalRef` _[NamespacedName](#namespacedname)_ | Reference to the Portal this listing publishes APIs to. |  | Required: \{\} <br /> |
| `apis` _[ApiEntry](#apientry) array_ | The APIs to publish to the portal, each at a chosen location in the<br />portal's navigation. The order of entries in the list is preserved and<br />also determines display order relative to siblings sharing the same<br />location when no explicit order is set. |  | MinItems: 1 <br />Required: \{\} <br /> |


#### PortalListingStatus



PortalListingStatus defines the observed state of a PortalListing.



_Appears in:_
- [PortalListing](#portallisting)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the PortalListing in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the PortalListing.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When the portal listing has been created regardless of errors, this field<br />is used to persist the error message encountered during admission |  |  |
| `lastRemotePayload` _string_ | The listing APIM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths APIM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |




#### PortalSpec



PortalSpec defines the desired state of a Portal.



_Appears in:_
- [Portal](#portal)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Display name of the portal. |  | Required: \{\} <br /> |
| `structure` _[NavigationStructure](#navigationstructure)_ | The portal's navigation, grouped by portal area. |  | Optional: \{\} <br /> |
| `navigation` _NavigationPath array_ | Deprecated: use structure.topNavbar instead, the two cannot be set at the same time.<br />Still synced for portals created before navigation was grouped by area.<br />The order field of these entries is not sent: APIM orders them by their position in the list. |  | Optional: \{\} <br /> |
| `contextRef` _[NamespacedName](#namespacedname)_ | Reference to a ManagementContext that determines which APIM instance this portal is synced to. |  |  |
| `themeRef` _[NamespacedName](#namespacedname)_ | Reference to the theme this portal uses, of kind PortalTheme when kind is omitted.<br />Setting it activates that theme for the environment, leaving it unset deactivates<br />whichever theme was active. |  | Optional: \{\} <br /> |


#### PortalStatus



PortalStatus defines the observed state of a Portal.



_Appears in:_
- [Portal](#portal)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the Portal in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the Portal.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When portal has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |
| `lastRemotePayload` _string_ | The portal APIM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths APIM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### PortalTheme



PortalTheme is the look and feel of a Gravitee next-gen developer portal managed as a
Kubernetes resource. Applying one makes it the active theme of its environment.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `PortalTheme` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[PortalThemeSpec](#portalthemespec)_ |  |  |  |
| `status` _[PortalThemeStatus](#portalthemestatus)_ |  |  |  |


#### PortalThemeSpec



PortalThemeSpec defines the desired state of a PortalTheme.



_Appears in:_
- [PortalTheme](#portaltheme)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Display name of the theme. |  | Required: \{\} <br /> |
| `definition` _[Definition](#definition)_ | The look and feel applied to the portal. |  | Required: \{\} <br /> |
| `logo` _string_ | Logo displayed in the portal header. |  | Optional: \{\} <br /> |
| `optionalLogo` _string_ | Alternate logo, used where the main logo does not fit. |  | Optional: \{\} <br /> |
| `favicon` _string_ | Icon displayed by the browser for the portal. |  | Optional: \{\} <br /> |
| `backgroundImage` _string_ | Image displayed behind the portal header. |  | Optional: \{\} <br /> |
| `contextRef` _[NamespacedName](#namespacedname)_ | Reference to a ManagementContext that determines which APIM instance this theme is synced to. |  |  |


#### PortalThemeStatus



PortalThemeStatus defines the observed state of a PortalTheme.



_Appears in:_
- [PortalTheme](#portaltheme)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the PortalTheme in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the PortalTheme.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When theme has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |
| `lastRemotePayload` _string_ | The theme APIM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths APIM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### SharedPolicyGroup



SharedPolicyGroup





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `SharedPolicyGroup` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[SharedPolicyGroupSpec](#sharedpolicygroupspec)_ |  |  |  |
| `status` _[SharedPolicyGroupSpecStatus](#sharedpolicygroupspecstatus)_ |  |  |  |


#### SharedPolicyGroupSpec



SharedPolicyGroupSpec



_Appears in:_
- [SharedPolicyGroup](#sharedpolicygroup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `contextRef` _[NamespacedName](#namespacedname)_ |  |  | Required: \{\} <br /> |


#### SharedPolicyGroupSpecStatus



SharedPolicyGroupSpecStatus defines the observed state of an API Context.



_Appears in:_
- [SharedPolicyGroup](#sharedpolicygroup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `organizationId` _string_ | The organization ID, if a management context has been defined to sync with an APIM instance |  |  |
| `environmentId` _string_ | The environment ID, if a management context has been defined to sync with an APIM instance |  |  |
| `crossId` _string_ | The Cross ID is used to identify an SharedPolicyGroup that has been promoted from one environment to another. |  |  |
| `id` _string_ | The ID is used to identify an SharedPolicyGroup which is unique in any environment. |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the SharedPolicyGroup.<br />Known condition types are:<br />* "Accepted" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `processingStatus` _[ProcessingStatus](#processingstatus)_ | The processing status of the SharedPolicyGroup. *** DEPRECATED ***<br />The value is `Completed` if the sync with APIM succeeded, Failed otherwise. |  |  |
| `errors` _[Errors](#errors)_ | When SharedPolicyGroup has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |
| `lastRemotePayload` _string_ | The shared policy group APIM answered at the operator's last write, as its version, then gzip then base64 of<br />its JSON. Drift detection compares the resource only on the paths APIM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |


#### Subscription









| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `gravitee.io/v1alpha1` | | |
| `kind` _string_ | `Subscription` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[SubscriptionSpec](#subscriptionspec)_ |  |  |  |
| `status` _[SubscriptionStatus](#subscriptionstatus)_ |  |  |  |




#### SubscriptionSpec







_Appears in:_
- [Subscription](#subscription)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `api` _[NamespacedName](#namespacedname)_ |  |  | Required: \{\} <br /> |
| `application` _[NamespacedName](#namespacedname)_ |  |  | Required: \{\} <br /> |
| `plan` _string_ |  |  | Required: \{\} <br /> |
| `endingAt` _string_ |  |  | Format: date-time <br />Optional: \{\} <br /> |
| `metadata` _object (keys:string, values:string)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `apiKeys` _[ApiKeySpec](#apikeyspec) array_ |  |  | Optional: \{\} <br /> |
| `consumerConfiguration` _[ConsumerConfiguration](#consumerconfiguration)_ |  |  | Optional: \{\} <br /> |


#### SubscriptionStatus







_Appears in:_
- [Subscription](#subscription)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | Subscription ID |  |  |
| `startedAt` _string_ | When the subscription was started and made available |  |  |
| `endingAt` _string_ | The expiry date for the subscription (no date means no expiry) |  |  |
| `lastRemotePayload` _string_ | The subscription APIM answered at the operator's last write, as its version, then gzip then base64 of its JSON.<br />Drift detection compares the resource only on the paths APIM changed since.<br />Left empty when the payload is too large. |  | Optional: \{\} <br /> |
| `lastAppliedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the operator last applied the resource successfully. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the Subscription.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `processingStatus` _[ProcessingStatus](#processingstatus)_ | This value is `Completed` if the sync with APIM succeeded, Failed otherwise. *** DEPRECATED *** |  |  |



## gravitee.io/v1alpha1/am




#### ApplicationStatus







_Appears in:_
- [AMApplicationStatus](#amapplicationstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | The Key of the security domain in the AM instance. |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization Key defined in the AM context. |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment Key defined in the AM context. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the security domain.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `domainKey` _string_ |  |  | Optional: \{\} <br /> |
| `clientId` _string_ | The OAuth 2.0 client identifier of the application in AM: spec.clientId, or the one AM generated. |  | Optional: \{\} <br /> |


#### Auth



Auth authenticates against AM's Automation API. There is no credentials field:
AM's Automation API is bearer-only.



_Appears in:_
- [Context](#context)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `bearerToken` _string_ | The bearer token used to authenticate against the AM Automation API. |  | Optional: \{\} <br /> |
| `secretRef` _[NamespacedName](#namespacedname)_ | A secret reference holding a "bearerToken" key. |  |  |


#### CertificateStatus







_Appears in:_
- [AMCertificateStatus](#amcertificatestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | The Key of the security domain in the AM instance. |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization Key defined in the AM context. |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment Key defined in the AM context. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the security domain.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `domainKey` _string_ |  |  | Optional: \{\} <br /> |
| `name` _string_ | The name of the certificate in AM. For the system certificate, the one AM builds. |  | Optional: \{\} <br /> |
| `type` _string_ | The plugin type of the certificate in AM. For the system certificate, the one AM builds. |  | Optional: \{\} <br /> |
| `expiresAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the certificate expires, as reported by AM. |  | Optional: \{\} <br /> |


#### ClientSecretStatus







_Appears in:_
- [AMClientSecretStatus](#amclientsecretstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | The Key of the security domain in the AM instance. |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization Key defined in the AM context. |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment Key defined in the AM context. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the security domain.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `domainKey` _string_ |  |  | Optional: \{\} <br /> |
| `applicationKey` _string_ | The key of the application in AM that the secret belongs to. |  | Optional: \{\} <br /> |
| `expiresAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#time-v1-meta)_ | When the secret expires, as reported by AM. Absent when the secret does not expire. |  | Optional: \{\} <br /> |


#### Context



Context is a cloud-free, bearer-only connection to an Access Management instance.



_Appears in:_
- [AMContextSpec](#amcontextspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `baseUrl` _string_ | The URL of an Access Management API instance. |  | Optional: \{\} <br /> |
| `path` _string_ | Allows to override the context path that will be appended to the baseURL.<br />This can be used when reverse proxying AM with URL rewrite. |  | Optional: \{\} <br /> |
| `organizationId` _string_ | An existing organization id targeted by the context on the AM instance. |  | Optional: \{\} <br /> |
| `environmentId` _string_ | An existing environment id targeted by the context within the organization. |  | Optional: \{\} <br /> |
| `auth` _[Auth](#auth)_ | Auth is bearer-token only: an inline bearerToken or a secretRef holding key bearerToken. |  |  |


#### DomainSubResourceStatus







_Appears in:_
- [AMApplicationStatus](#amapplicationstatus)
- [AMCertificateStatus](#amcertificatestatus)
- [AMClientSecretStatus](#amclientsecretstatus)
- [AMIdentityProviderStatus](#amidentityproviderstatus)
- [AMReporterStatus](#amreporterstatus)
- [ApplicationStatus](#applicationstatus)
- [CertificateStatus](#certificatestatus)
- [ClientSecretStatus](#clientsecretstatus)
- [IdentityProviderStatus](#identityproviderstatus)
- [ReporterStatus](#reporterstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | The Key of the security domain in the AM instance. |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization Key defined in the AM context. |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment Key defined in the AM context. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the security domain.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `domainKey` _string_ |  |  | Optional: \{\} <br /> |


#### IdentityProviderStatus







_Appears in:_
- [AMIdentityProviderStatus](#amidentityproviderstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | The Key of the security domain in the AM instance. |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization Key defined in the AM context. |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment Key defined in the AM context. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the security domain.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `domainKey` _string_ |  |  | Optional: \{\} <br /> |
| `name` _string_ | The name of the identity provider in AM. For the system identity provider, the one AM builds. |  | Optional: \{\} <br /> |
| `type` _string_ | The plugin type of the identity provider in AM. For the system identity provider, the one AM builds. |  | Optional: \{\} <br /> |


#### ReporterStatus







_Appears in:_
- [AMReporterStatus](#amreporterstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | The Key of the security domain in the AM instance. |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization Key defined in the AM context. |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment Key defined in the AM context. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the security domain.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `domainKey` _string_ |  |  | Optional: \{\} <br /> |
| `name` _string_ | The name of the reporter in AM. For the system reporter, the one AM builds. |  | Optional: \{\} <br /> |
| `type` _string_ | The plugin type of the reporter in AM. For the system reporter, the one AM builds. |  | Optional: \{\} <br /> |


#### SecretKeyRef



A key of a Secret in the namespace of the resource.



_Appears in:_
- [AMClientSecretSpec](#amclientsecretspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | The name of the Secret. |  | MinLength: 1 <br /> |
| `key` _string_ | The key of the entry in the Secret. |  | MinLength: 1 <br /> |


#### Status







_Appears in:_
- [AMApplicationStatus](#amapplicationstatus)
- [AMCertificateStatus](#amcertificatestatus)
- [AMClientSecretStatus](#amclientsecretstatus)
- [AMIdentityProviderStatus](#amidentityproviderstatus)
- [AMReporterStatus](#amreporterstatus)
- [AMSecurityDomainStatus](#amsecuritydomainstatus)
- [ApplicationStatus](#applicationstatus)
- [CertificateStatus](#certificatestatus)
- [ClientSecretStatus](#clientsecretstatus)
- [DomainSubResourceStatus](#domainsubresourcestatus)
- [IdentityProviderStatus](#identityproviderstatus)
- [ReporterStatus](#reporterstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | The Key of the security domain in the AM instance. |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization Key defined in the AM context. |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment Key defined in the AM context. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the security domain.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |



## gravitee.io/v1alpha1/application

Package application provides primitives to interact with the openapi HTTP API.

Code generated by github.com/oapi-codegen/oapi-codegen/v2 version v2.8.0 DO NOT EDIT.




#### AccountSettings



AccountSettings User account settings for the domain: brute-force protection, registration, password reset, remember-me, and MFA challenge behavior.



_Appears in:_
- [ApplicationSettings](#applicationsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `accountBlockedDuration` _integer_ | AccountBlockedDuration Duration, in seconds, for which the account remains blocked after too many failed login attempts. |  | Optional: \{\} <br /> |
| `autoLoginAfterRegistration` _boolean_ | AutoLoginAfterRegistration Whether the user is automatically logged in after completing registration.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `autoLoginAfterResetPassword` _boolean_ | AutoLoginAfterResetPassword Whether the user is automatically logged in after a password reset.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `completeRegistrationWhenResetPassword` _boolean_ | CompleteRegistrationWhenResetPassword Whether resetting a password also completes a pending registration.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `defaultIdentityProviderForRegistration` _string_ | DefaultIdentityProviderForRegistration Default identity provider for user registration: the key of an identity provider of the domain, or id:<uuid> when the reference was not set by the Automation API. The reference is not checked against existing identity providers: it can name one created after the domain or since deleted, and resolves whenever that identity provider exists. |  | Optional: \{\} <br /> |
| `deletePasswordlessDevicesAfterResetPassword` _boolean_ | DeletePasswordlessDevicesAfterResetPassword Whether passwordless (WebAuthn) devices are deleted when the password is reset.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `dynamicUserRegistration` _boolean_ | DynamicUserRegistration Whether dynamic (self-service) user registration is enabled.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `inherited` _boolean_ | Inherited Whether account settings are inherited from the parent (domain). When true, the other fields are ignored. Has no effect when applied to domains.<br />Defaults to true. |  | Optional: \{\} <br /> |
| `loginAttemptsDetectionEnabled` _boolean_ | LoginAttemptsDetectionEnabled Whether brute-force authentication attempts are detected and blocked.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `loginAttemptsResetTime` _integer_ | LoginAttemptsResetTime Time, in seconds, after which the login attempt counter is reset when the maximum has not been reached. |  | Optional: \{\} <br /> |
| `maxLoginAttempts` _integer_ | MaxLoginAttempts Maximum number of failed login attempts before the account is blocked. |  | Optional: \{\} <br /> |
| `mfaChallengeAttemptsDetectionEnabled` _boolean_ | MfaChallengeAttemptsDetectionEnabled Whether failed MFA challenge attempts are detected and blocked.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `mfaChallengeAttemptsResetTime` _integer_ | MfaChallengeAttemptsResetTime Time, in seconds, after which the MFA challenge attempt counter is reset. |  | Optional: \{\} <br /> |
| `mfaChallengeMaxAttempts` _integer_ | MfaChallengeMaxAttempts Maximum number of failed MFA challenge attempts before the user is blocked. |  | Optional: \{\} <br /> |
| `mfaChallengeSendVerifyAlertEmail` _boolean_ | MfaChallengeSendVerifyAlertEmail Whether to send an alert email after too many failed MFA challenge attempts.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `redirectUriAfterRegistration` _string_ | RedirectUriAfterRegistration URL the user is redirected to after registration. |  | Optional: \{\} <br /> |
| `redirectUriAfterResetPassword` _string_ | RedirectUriAfterResetPassword URL the user is redirected to after a password reset. |  | Optional: \{\} <br /> |
| `rememberMe` _boolean_ | RememberMe Whether users can remain logged in for a fixed duration (remember-me).<br />Defaults to false. |  | Optional: \{\} <br /> |
| `rememberMeDuration` _integer_ | RememberMeDuration Duration, in seconds, for which a remembered session stays valid. |  | Optional: \{\} <br /> |
| `resetPasswordConfirmIdentity` _boolean_ | ResetPasswordConfirmIdentity Whether the user must confirm their identity before resetting a password.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `resetPasswordCustomForm` _boolean_ | ResetPasswordCustomForm Whether a custom form is used for the password-reset step.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `resetPasswordCustomFormFields` _[FormField](#formfield) array_ | ResetPasswordCustomFormFields Custom fields rendered on the password-reset form. |  | Optional: \{\} <br /> |
| `resetPasswordInvalidateTokens` _boolean_ | ResetPasswordInvalidateTokens Whether existing tokens are invalidated when the password is reset.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `sendRecoverAccountEmail` _boolean_ | SendRecoverAccountEmail Whether to send an account-recovery email.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `sendVerifyRegistrationAccountEmail` _boolean_ | SendVerifyRegistrationAccountEmail Whether to send a registration-verification email.<br />Defaults to false. |  | Optional: \{\} <br /> |


#### AdvancedSettings



AdvancedSettings Advanced application settings.



_Appears in:_
- [ApplicationSettings](#applicationsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `flowsInherited` _boolean_ | FlowsInherited Whether the domain flows are executed for this application in addition to its own flows.<br />Defaults to true. |  | Optional: \{\} <br /> |
| `skipConsent` _boolean_ | SkipConsent Whether the user consent page is skipped: requested scopes are granted without asking the user.<br />Defaults to false. |  | Optional: \{\} <br /> |


#### Application







_Appears in:_
- [ApplicationSpec](#applicationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Application name |  | Required: \{\} <br /> |
| `description` _string_ | Application Description |  | Required: \{\} <br /> |
| `id` _string_ | io.gravitee.definition.model.Application<br />Application ID |  |  |
| `hrid` _string_ |  |  |  |
| `background` _string_ | The base64 encoded background to use for this application when displaying it on the portal |  | Optional: \{\} <br /> |
| `domain` _string_ | Application domain |  | Optional: \{\} <br /> |
| `groups` _string array_ | Application groups |  | Optional: \{\} <br /> |
| `picture` _string_ | Deprecated: ignored by APIM, will be removed in 2027-12. Use pictureUrl.<br />The base64 encoded picture to use for this application when displaying it on the portal (if not relying on an URL) |  | Optional: \{\} <br /> |
| `pictureUrl` _string_ | A URL pointing to the picture to use when displaying the application on the portal |  | Optional: \{\} <br /> |
| `settings` _[Setting](#setting)_ | Application settings |  | Required: \{\} <br /> |
| `notifyMembers` _boolean_ | Notify members when they are added to the application |  | Optional: \{\} <br /> |
| `metadata` _[Metadata](#metadata)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `members` _[Member](#member)_ | Application members |  | Optional: \{\} <br /> |


#### ApplicationFactorSettings



ApplicationFactorSettings A factor available to the application.



_Appears in:_
- [FactorSettings](#factorsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | Id The factor, as id:<uuid> (factors have no Automation API endpoint). |  | Required: \{\} <br /> |
| `selectionRule` _string_ | SelectionRule Expression Language rule selecting this factor. When empty, the factor is always available. |  | Optional: \{\} <br /> |


#### ApplicationIdentityProvider



ApplicationIdentityProvider An identity provider users can authenticate with on this application.



_Appears in:_
- [AMApplicationSpec](#amapplicationspec)
- [Application](#application)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `identity` _string_ | Identity AM key of an identity provider of the domain, or id:<uuid>. Not checked by AM: it resolves whenever that identity provider exists. Exactly one of identity or identityRef. |  | Optional: \{\} <br /> |
| `identityRef` _[NamespacedName](#namespacedname)_ | IdentityRef AMIdentityProvider of the application's namespace and domain, sent to AM as its key. The application waits (ResolvedRefs=False) until the AMIdentityProvider exists. Exactly one of identity or identityRef. |  | Optional: \{\} <br /> |
| `priority` _integer_ | Priority Evaluation order among the application's identity providers: lowest first; negative values come last.<br />Defaults to 0. |  | Optional: \{\} <br /> |
| `selectionRule` _string_ | SelectionRule Expression Language rule selecting this identity provider for the current request. When empty, the identity provider is always selectable. |  | Optional: \{\} <br /> |


#### ApplicationLightweightJwtSettings



ApplicationLightweightJwtSettings Restricts the JWT access token and the ID token returned to the client to the reserved protocol claims and the allowlisted claims.



_Appears in:_
- [ApplicationOAuthSettings](#applicationoauthsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `allowedAccessTokenClaims` _string array_ | AllowedAccessTokenClaims Claim names kept in the access and refresh tokens in addition to the reserved claims. A listed claim is kept only if AM issues it. Names must be unique, must not have leading or trailing whitespace and must not contain control characters. |  | Optional: \{\} <br /> |
| `allowedIdTokenClaims` _string array_ | AllowedIdTokenClaims Claim names kept in the ID token in addition to the reserved claims. A listed claim is kept only if AM issues it. Names must be unique, must not have leading or trailing whitespace and must not contain control characters. |  | Optional: \{\} <br /> |
| `enabled` _boolean_ | Enabled Whether Lightweight JWT is enabled.<br />Defaults to false. |  | Optional: \{\} <br /> |


#### ApplicationOAuthSettings



ApplicationOAuthSettings OAuth 2.0 and OpenID Connect settings of the application. Fields described as computed are filled in by AM when omitted. tokenExchangeOAuthSettings, when omitted, is inherited from the domain.



_Appears in:_
- [ApplicationSettings](#applicationsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `accessTokenValiditySeconds` _integer_ | AccessTokenValiditySeconds Access token validity, in seconds. Computed (7200) when omitted.<br />Defaults to 7200. |  | Optional: \{\} <br /> |
| `authorizationEncryptedResponseAlg` _string_ | AuthorizationEncryptedResponseAlg JWE alg algorithm encrypting the authorization responses (JARM). |  | Optional: \{\} <br /> |
| `authorizationEncryptedResponseEnc` _string_ | AuthorizationEncryptedResponseEnc JWE enc algorithm encrypting the authorization responses (JARM). |  | Optional: \{\} <br /> |
| `authorizationSignedResponseAlg` _string_ | AuthorizationSignedResponseAlg JWS algorithm signing the authorization responses (JARM). |  | Optional: \{\} <br /> |
| `clientUri` _string_ | ClientUri URL of the application home page. |  | Optional: \{\} <br /> |
| `contacts` _string array_ | Contacts Email addresses of the people responsible for the application. |  | Optional: \{\} <br /> |
| `crossAppAccessSettings` _[CrossAppAccessSettings](#crossappaccesssettings)_ | CrossAppAccessSettings Resource servers this application may request an ID-JAG for. |  |  |
| `defaultACRvalues` _string array_ | DefaultACRvalues Default requested Authentication Context Class Reference values. |  | Optional: \{\} <br /> |
| `defaultMaxAge` _integer_ | DefaultMaxAge Default maximum authentication age, in seconds. |  | Optional: \{\} <br /> |
| `disableRefreshTokenRotation` _boolean_ | DisableRefreshTokenRotation Whether a refresh token stays valid when used, instead of being replaced by a new one.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `dpopBoundAccessTokens` _boolean_ | DpopBoundAccessTokens Whether access tokens must be bound to a DPoP proof (RFC 9449).<br />Defaults to false. |  | Optional: \{\} <br /> |
| `enhanceScopesWithUserPermissions` _boolean_ | EnhanceScopesWithUserPermissions Whether the permissions of the user roles are added to the scopes of the issued tokens.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `forcePKCE` _boolean_ | ForcePKCE Whether the authorization code flow requires PKCE. Computed (true) for browser and native applications created without grantTypes, and for user_embedded agents.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `forceS256CodeChallengeMethod` _boolean_ | ForceS256CodeChallengeMethod Whether PKCE requires the S256 code challenge method. Computed (true) for browser applications created without grantTypes, and for user_embedded agents.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `grantTypes` _string array_ | GrantTypes OAuth 2.0 grant types the application may use. Computed when omitted, from the application type: web authorization_code and password; browser and native authorization_code; service client_credentials; resource_server adds client_credentials; agent per kind (user_embedded authorization_code; hosted_delegated authorization_code, client_credentials and token exchange; autonomous client_credentials and token exchange). |  | Optional: \{\} <br /> |
| `idJagValiditySeconds` _integer_ | IdJagValiditySeconds Validity, in seconds, of the identity assertion authorization grants (ID-JAG) issued to the application. Computed (300) when omitted.<br />Defaults to 300. |  | Optional: \{\} <br /> |
| `idTokenEncryptedResponseAlg` _string_ | IdTokenEncryptedResponseAlg JWE alg algorithm encrypting the ID tokens issued to the application. |  | Optional: \{\} <br /> |
| `idTokenEncryptedResponseEnc` _string_ | IdTokenEncryptedResponseEnc JWE enc algorithm encrypting the ID tokens issued to the application. |  | Optional: \{\} <br /> |
| `idTokenSignedResponseAlg` _string_ | IdTokenSignedResponseAlg JWS algorithm signing the ID tokens issued to the application. |  | Optional: \{\} <br /> |
| `idTokenValiditySeconds` _integer_ | IdTokenValiditySeconds ID token validity, in seconds. Computed (14400) when omitted.<br />Defaults to 14400. |  | Optional: \{\} <br /> |
| `initiateLoginUri` _string_ | InitiateLoginUri URI, using the https scheme, a third party can use to initiate a login by the application. |  | Optional: \{\} <br /> |
| `jwks` _[GenericStringMap](#genericstringmap)_ | Jwks JSON Web Key Set of the application passed by value (RFC 7517 section 5): an object with a keys array of JWKs. Same use as jwksUri, which it excludes. |  | Optional: \{\} <br /> |
| `jwksUri` _string_ | JwksUri URL of the application JSON Web Key Set, holding the keys used to verify its signatures. Mutually exclusive with jwks. |  | Optional: \{\} <br /> |
| `lightweightJwtSettings` _[ApplicationLightweightJwtSettings](#applicationlightweightjwtsettings)_ | LightweightJwtSettings Restricts the JWT access token and the ID token returned to the client to the reserved protocol claims and the allowlisted claims. |  |  |
| `logoUri` _string_ | LogoUri URL of the application logo, displayed to users. |  | Optional: \{\} <br /> |
| `optInScopeSelection` _boolean_ | OptInScopeSelection When true, users must explicitly select each scope on the consent page; when false, all requested scopes are preselected and users can deselect them. Computed (true) when omitted.<br />Defaults to true. |  | Optional: \{\} <br /> |
| `policyUri` _string_ | PolicyUri URL of the application policy on the use of profile data. |  | Optional: \{\} <br /> |
| `postLogoutRedirectUris` _string array_ | PostLogoutRedirectUris URLs the user may be redirected to after logout (post_logout_redirect_uri). |  | Optional: \{\} <br /> |
| `redirectUris` _string array_ | RedirectUris Redirection URIs. The redirect_uri of an authorization request must match one of them. At least one is required for the authorization_code and implicit grants. |  | Optional: \{\} <br /> |
| `refreshTokenValiditySeconds` _integer_ | RefreshTokenValiditySeconds Refresh token validity, in seconds. Computed (14400) when omitted.<br />Defaults to 14400. |  | Optional: \{\} <br /> |
| `requestObjectEncryptionAlg` _string_ | RequestObjectEncryptionAlg JWE alg algorithm the application may encrypt its request objects with. |  | Optional: \{\} <br /> |
| `requestObjectEncryptionEnc` _string_ | RequestObjectEncryptionEnc JWE enc algorithm the application may encrypt its request objects with. |  | Optional: \{\} <br /> |
| `requestObjectSigningAlg` _string_ | RequestObjectSigningAlg JWS algorithm the application signs its request objects with. |  | Optional: \{\} <br /> |
| `requestUris` _string array_ | RequestUris request_uri values pre-registered by the application. |  | Optional: \{\} <br /> |
| `requireAuthTime` _boolean_ | RequireAuthTime Whether the auth_time claim is required in the ID token.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `responseTypes` _string array_ | ResponseTypes OAuth 2.0 / OIDC response types the application may use. Computed from grantTypes when omitted: authorization_code adds code, implicit adds token and id_token. |  | Optional: \{\} <br /> |
| `scopeSettings` _[ScopeSettings](#scopesettings) array_ | ScopeSettings Scopes the application can request. Each scope must exist in the domain, otherwise the request is rejected with 400. Resource server applications always get the uma_protection scope. |  | Optional: \{\} <br /> |
| `sectorIdentifierUri` _string_ | SectorIdentifierUri URL, using the https scheme, used to compute pairwise subject identifiers. |  | Optional: \{\} <br /> |
| `silentReAuthentication` _boolean_ | SilentReAuthentication Whether the id_token_hint parameter can be used to re-authenticate the user silently.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `singleSignOut` _boolean_ | SingleSignOut Whether logout also calls the end_session_endpoint of the external OIDC provider the user authenticated with.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `subjectType` _string_ | SubjectType Subject identifier type of the responses: public or pairwise. |  | Optional: \{\} <br /> |
| `tlsClientAuthSanDns` _string_ | TlsClientAuthSanDns Expected dNSName subject alternative name of the client certificate, for the tls_client_auth method. |  | Optional: \{\} <br /> |
| `tlsClientAuthSanEmail` _string_ | TlsClientAuthSanEmail Expected rfc822Name subject alternative name of the client certificate, for the tls_client_auth method. |  | Optional: \{\} <br /> |
| `tlsClientAuthSanIp` _string_ | TlsClientAuthSanIp Expected iPAddress subject alternative name of the client certificate, for the tls_client_auth method. |  | Optional: \{\} <br /> |
| `tlsClientAuthSanUri` _string_ | TlsClientAuthSanUri Expected uniformResourceIdentifier subject alternative name of the client certificate, for the tls_client_auth method. |  | Optional: \{\} <br /> |
| `tlsClientAuthSubjectDn` _string_ | TlsClientAuthSubjectDn Expected subject distinguished name of the client certificate, for the tls_client_auth method. |  | Optional: \{\} <br /> |
| `tlsClientCertificateBoundAccessTokens` _boolean_ | TlsClientCertificateBoundAccessTokens Whether access tokens are bound to the client certificate (RFC 8705).<br />Defaults to false. |  | Optional: \{\} <br /> |
| `tokenCustomClaims` _[TokenClaim](#tokenclaim) array_ | TokenCustomClaims Custom claims added to the issued tokens. |  | Optional: \{\} <br /> |
| `tokenEndpointAuthMethod` _string_ | TokenEndpointAuthMethod Client authentication method at the token endpoint: client_secret_basic, client_secret_post, client_secret_jwt, private_key_jwt, tls_client_auth, self_signed_tls_client_auth or none. Computed when omitted: client_secret_basic on creation, none for browser and native applications created without grantTypes, per kind for agents (user_embedded none; hosted_delegated and autonomous private_key_jwt). |  | Optional: \{\} <br /> |
| `tokenEndpointAuthSigningAlg` _string_ | TokenEndpointAuthSigningAlg JWS algorithm the application signs its authentication JWT with, for the private_key_jwt and client_secret_jwt methods. |  | Optional: \{\} <br /> |
| `tokenExchangeOAuthSettings` _[TokenExchangeOAuthSettings](#tokenexchangeoauthsettings)_ | TokenExchangeOAuthSettings OAuth-specific token-exchange behavior, such as how scopes are handled, with optional inheritance from domain defaults. |  |  |
| `tosUri` _string_ | TosUri URL of the application terms of service. |  | Optional: \{\} <br /> |
| `userinfoCustomClaims` _[UserInfoClaim](#userinfoclaim) array_ | UserinfoCustomClaims Custom claims added to the UserInfo responses. |  | Optional: \{\} <br /> |
| `userinfoEncryptedResponseAlg` _string_ | UserinfoEncryptedResponseAlg JWE alg algorithm encrypting the UserInfo responses. |  | Optional: \{\} <br /> |
| `userinfoEncryptedResponseEnc` _string_ | UserinfoEncryptedResponseEnc JWE enc algorithm encrypting the UserInfo responses. |  | Optional: \{\} <br /> |
| `userinfoSignedResponseAlg` _string_ | UserinfoSignedResponseAlg JWS algorithm signing the UserInfo responses. |  | Optional: \{\} <br /> |


#### ApplicationSAMLSettings



ApplicationSAMLSettings Settings of the application acting as a SAML 2.0 service provider (SP).



_Appears in:_
- [ApplicationSettings](#applicationsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `assertionAttributes` _[SamlAssertionAttribute](#samlassertionattribute) array_ | AssertionAttributes Custom attributes of the SAML assertion. When not empty, they replace the default attribute set. |  | Optional: \{\} <br /> |
| `assertionValiditySeconds` _integer_ | AssertionValiditySeconds Validity, in seconds, of the issued assertion. When absent, the IdP default applies. Used when includeAssertionConditions is true. |  | Optional: \{\} <br /> |
| `attributeConsumeServiceUrl` _string_ | AttributeConsumeServiceUrl SP endpoint the IdP sends SAML responses to (Assertion Consumer Service URL). |  | Optional: \{\} <br /> |
| `audiences` _string array_ | Audiences Audience URIs added to the SP entity ID in the AudienceRestriction. Used when includeAssertionConditions is true. |  | Optional: \{\} <br /> |
| `certificate` _string_ | Certificate The SP's PEM-encoded public key certificate, used by the IdP to verify SAML requests and, when assertions are encrypted, to wrap the symmetric key. Required when wantAssertionsEncrypted is true. |  | Optional: \{\} <br /> |
| `dataEncryptionAlgorithm` _string_ | DataEncryptionAlgorithm Data encryption algorithm URI of encrypted assertions (XML Encryption EncryptedData). |  | Optional: \{\} <br /> |
| `entityId` _string_ | EntityId URL or URN that uniquely identifies the SP (the SAML entity ID). |  | Optional: \{\} <br /> |
| `includeAssertionConditions` _boolean_ | IncludeAssertionConditions Whether assertions carry Conditions (validity time bounds and audience restriction), configured by the fields below.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `keyTransportEncryptionAlgorithm` _string_ | KeyTransportEncryptionAlgorithm Key transport algorithm URI of encrypted assertions (XML Encryption EncryptedKey). |  | Optional: \{\} <br /> |
| `nameIdMapping` _string_ | NameIdMapping Expression Language expression producing the NameID of the SAML response. When empty, the internal user id is used, or the user's email when the SP requests the email format. |  | Optional: \{\} <br /> |
| `notBeforeTimeSkewSeconds` _integer_ | NotBeforeTimeSkewSeconds Clock skew, in seconds, subtracted from NotBefore. |  | Optional: \{\} <br /> |
| `notOnOrAfterTimeSkewSeconds` _integer_ | NotOnOrAfterTimeSkewSeconds Clock skew, in seconds, added to NotOnOrAfter. |  | Optional: \{\} <br /> |
| `responseBinding` _string_ | ResponseBinding Binding used to send SAML responses to the SP. The default answers with the binding of the initial request.<br />Defaults to urn:oasis:names:tc:SAML:2.0:bindings:custom:Initial-Request. |  | Optional: \{\} <br /> |
| `singleLogoutServiceUrl` _string_ | SingleLogoutServiceUrl SP endpoint the IdP redirects to after a single logout. |  | Optional: \{\} <br /> |
| `wantAssertionsEncrypted` _boolean_ | WantAssertionsEncrypted Whether the SP requires encrypted SAML assertions.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `wantAssertionsSigned` _boolean_ | WantAssertionsSigned Whether the SP requires signed SAML assertions.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `wantResponseSigned` _boolean_ | WantResponseSigned Whether the SP requires signed SAML responses.<br />Defaults to true. |  | Optional: \{\} <br /> |


#### ApplicationSettings



ApplicationSettings Settings of the application. The login, account and cookieSettings blocks, when omitted, are inherited from the domain; any other omitted block is unset.



_Appears in:_
- [AMApplicationSpec](#amapplicationspec)
- [Application](#application)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `account` _[AccountSettings](#accountsettings)_ | Account User account settings for the domain: brute-force protection, registration, password reset, remember-me, and MFA challenge behavior. |  |  |
| `advanced` _[AdvancedSettings](#advancedsettings)_ | Advanced Advanced application settings. |  |  |
| `cookieSettings` _[CookieSettings](#cookiesettings)_ | CookieSettings Session cookie settings of the application. |  |  |
| `login` _[LoginSettings](#loginsettings)_ | Login Configuration of the domain's login flow and the features offered on the sign-in page. |  |  |
| `mfa` _[MfaSettings](#mfasettings)_ | Mfa Multi-factor authentication settings of the application. |  |  |
| `oauth` _[ApplicationOAuthSettings](#applicationoauthsettings)_ | Oauth OAuth 2.0 and OpenID Connect settings of the application. Fields described as computed are filled in by AM when omitted. tokenExchangeOAuthSettings, when omitted, is inherited from the domain. |  |  |
| `riskAssessment` _[RiskAssessmentSettings](#riskassessmentsettings)_ | RiskAssessment Risk assessment of the authentication attempts, used by risk-based MFA. Effective only with the Enterprise Edition risk assessment plugin. |  |  |
| `saml` _[ApplicationSAMLSettings](#applicationsamlsettings)_ | Saml Settings of the application acting as a SAML 2.0 service provider (SP). |  |  |
| `secretExpirationSettings` _[SecretExpirationSettings](#secretexpirationsettings)_ | SecretExpirationSettings Controls whether client secrets in the domain expire and after how long. |  |  |
| `workloadIdentitySettings` _[WorkloadIdentitySettings](#workloadidentitysettings)_ | WorkloadIdentitySettings SPIFFE workload identity the application authenticates with (JWT-SVID client authentication). |  |  |


#### AssessmentSettings



AssessmentSettings Settings of one risk assessment.



_Appears in:_
- [RiskAssessmentSettings](#riskassessmentsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled Whether this assessment is enabled.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `thresholds` _[GenericStringMap](#genericstringmap)_ | Thresholds Score threshold of each risk level: an assessment scoring at or above a threshold reaches that level. |  | Optional: \{\} <br /> |


#### CertificateRef



CertificateRef is a reference to a Secret or ConfigMap containing a client certificate.



_Appears in:_
- [ClientCertificate](#clientcertificate)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `kind` _string_ | Kind of the referenced resource. Defaults to "secrets". | secrets | Enum: [secrets configmaps] <br /> |
| `name` _string_ | Name of the referenced Secret or ConfigMap. |  | Required: \{\} <br /> |
| `key` _string_ | Key in the referenced Secret or ConfigMap data. Defaults to "tls.crt". | tls.crt |  |
| `namespace` _string_ | Namespace of the referenced resource. Defaults to the Application namespace. |  | Optional: \{\} <br /> |


#### ChallengeSettings



ChallengeSettings When users are challenged for a second factor.



_Appears in:_
- [MfaSettings](#mfasettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `active` _boolean_ | Active Whether users are challenged for a second factor.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `challengeRule` _string_ | ChallengeRule Expression Language rule of a conditional challenge: when it evaluates to true, the challenge is skipped. |  | Optional: \{\} <br /> |
| `type` _string_ | Type required: always challenge. conditional: challenge unless challengeRule evaluates to true. risk_based: challenge according to the risk assessment. |  | Enum: [required conditional risk_based] <br />Optional: \{\} <br /> |


#### ClientCertificate



ClientCertificate represents a client certificate for mTLS plans.
Either content or ref must be set, but not both.



_Appears in:_
- [TLSSettings](#tlssettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is an optional label for this certificate.<br />Defaults to the application name suffixed with the certificate index. |  | Optional: \{\} <br /> |
| `content` _string_ | Content is the certificate inlined (PEM or Base64) or a template [[ ]] notation. |  | Optional: \{\} <br /> |
| `ref` _[CertificateRef](#certificateref)_ | Ref is a reference to a Secret or ConfigMap containing the certificate. |  | Optional: \{\} <br /> |
| `startsAt` _string_ | StartsAt is the optional start date of the certificate validity (RFC3339). |  | Optional: \{\} <br /> |
| `endsAt` _string_ | EndsAt is the optional end date of the certificate validity (RFC3339). |  | Optional: \{\} <br /> |
| `encoded` _boolean_ | Encoded indicates whether the content is base64 encoded.<br />If true, the content will be decoded before being sent to APIM. |  | Optional: \{\} <br /> |


#### CookieSettings



CookieSettings Session cookie settings of the application.



_Appears in:_
- [ApplicationSettings](#applicationsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `inherited` _boolean_ | Inherited Whether the cookie settings are inherited from the domain. When true, the other fields are ignored.<br />Defaults to true. |  | Optional: \{\} <br /> |
| `session` _[SessionSettings](#sessionsettings)_ | Session Session cookie settings. |  |  |


#### CrossAppAccessResourceServer



CrossAppAccessResourceServer A resource server this application may request an ID-JAG for.



_Appears in:_
- [CrossAppAccessSettings](#crossappaccesssettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `clientId` _string_ | ClientId Identifier this application is registered with at the resource authorization server. |  | MaxLength: 512 <br />Optional: \{\} <br /> |
| `resourceServerId` _string_ | ResourceServerId Resource server of the trusted domain, as id:<uuid> (a key is rejected with 400). |  | Optional: \{\} <br /> |
| `trustDomainId` _string_ | TrustDomainId Trusted domain the resource server belongs to, as id:<uuid> (a key is rejected with 400). A hint used to resolve the resource server; the resource server reference remains authoritative. |  | Optional: \{\} <br /> |


#### CrossAppAccessSettings



CrossAppAccessSettings Resource servers this application may request an ID-JAG for.



_Appears in:_
- [ApplicationOAuthSettings](#applicationoauthsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled Whether this application participates in Cross App Access.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `resourceServers` _[CrossAppAccessResourceServer](#crossappaccessresourceserver) array_ | ResourceServers Resource servers this application may reach, one entry per resource server. |  | Optional: \{\} <br /> |


#### EnrollSettings



EnrollSettings When users are asked to enroll a factor.



_Appears in:_
- [MfaSettings](#mfasettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `active` _boolean_ | Active Whether users are asked to enroll a factor.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `enrollmentRule` _string_ | EnrollmentRule Expression Language rule of a conditional enrollment: when it evaluates to true, the enrollment is skipped. |  | Optional: \{\} <br /> |
| `enrollmentSkipActive` _boolean_ | EnrollmentSkipActive Whether users can skip the enrollment.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `enrollmentSkipRule` _string_ | EnrollmentSkipRule Expression Language rule: when it evaluates to true, users can skip the enrollment. |  | Optional: \{\} <br /> |
| `forceEnrollment` _boolean_ | ForceEnrollment Whether users must enroll a factor. |  | Optional: \{\} <br /> |
| `skipTimeSeconds` _integer_ | SkipTimeSeconds Duration, in seconds, during which a skipped enrollment is not asked again. |  | Optional: \{\} <br /> |
| `type` _string_ | Type optional: users can skip the enrollment. required: users must enroll. conditional: enrollment required unless enrollmentRule evaluates to true. |  | Enum: [optional required conditional] <br />Optional: \{\} <br /> |


#### EnrollmentSettings



EnrollmentSettings Deprecated: use enroll. Legacy enrollment settings.

Deprecated: this type has been marked as deprecated upstream, but no `x-deprecated-reason` was set



_Appears in:_
- [MfaSettings](#mfasettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `forceEnrollment` _boolean_ | ForceEnrollment Whether users must enroll a factor. |  | Optional: \{\} <br /> |
| `skipTimeSeconds` _integer_ | SkipTimeSeconds Duration, in seconds, during which users can skip the enrollment. |  | Optional: \{\} <br /> |


#### FactorSettings



FactorSettings Factors offered to the users of the application.



_Appears in:_
- [MfaSettings](#mfasettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `applicationFactors` _[ApplicationFactorSettings](#applicationfactorsettings) array_ | ApplicationFactors Factors available to the application. |  | Optional: \{\} <br /> |
| `defaultFactorId` _string_ | DefaultFactorId Factor proposed first, as id:<uuid> (factors have no Automation API endpoint). |  | Optional: \{\} <br /> |


#### FormField



FormField A single field shown on a user-facing form, such as registration.



_Appears in:_
- [AccountSettings](#accountsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | Key Identifier of the field, mapped to a user attribute. |  | Optional: \{\} <br /> |
| `label` _string_ | Label Label displayed for the field. |  | Optional: \{\} <br /> |
| `type` _string_ | Type Input type of the field. |  | Optional: \{\} <br /> |


#### GrantType

_Underlying type:_ _string_



_Validation:_
- Enum: [authorization_code client_credentials refresh_token password implicit]

_Appears in:_
- [OAuthClientSettings](#oauthclientsettings)

| Field | Description |
| --- | --- |
| `client_credentials` |  |
| `authorization_code` |  |
| `refresh_token` |  |
| `password` |  |
| `implicit` |  |


#### LoginSettings



LoginSettings Configuration of the domain's login flow and the features offered on the sign-in page.



_Appears in:_
- [ApplicationSettings](#applicationsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `certificateBasedAuthEnabled` _boolean_ | CertificateBasedAuthEnabled Whether certificate-based authentication is offered.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `certificateBasedAuthUrl` _string_ | CertificateBasedAuthUrl URL used for certificate-based authentication. |  | Optional: \{\} <br /> |
| `forgotPasswordEnabled` _boolean_ | ForgotPasswordEnabled Whether users can initiate a forgot-password flow from the login page.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `hideForm` _boolean_ | HideForm Whether the login form is hidden (for example when only social or identifier-first login is offered).<br />Defaults to false. |  | Optional: \{\} <br /> |
| `identifierFirstEnabled` _boolean_ | IdentifierFirstEnabled Whether identifier-first login is enabled, prompting for the username before the password.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `inherited` _boolean_ | Inherited Whether these login settings are inherited from a parent scope rather than defined here. When true, the other fields are ignored.<br />Defaults to true. |  | Optional: \{\} <br /> |
| `magicLinkAuthEnabled` _boolean_ | MagicLinkAuthEnabled Whether magic-link authentication is offered.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `passwordlessDeviceNamingEnabled` _boolean_ | PasswordlessDeviceNamingEnabled Whether users can name their passwordless devices.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `passwordlessEnabled` _boolean_ | PasswordlessEnabled Whether passwordless (WebAuthn) authentication is offered.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `passwordlessEnforcePasswordEnabled` _boolean_ | PasswordlessEnforcePasswordEnabled Whether a password is still required alongside passwordless authentication.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `passwordlessEnforcePasswordMaxAge` _integer_ | PasswordlessEnforcePasswordMaxAge Period, in seconds, after which the user's credentials must be re-entered to keep using passwordless authentication. |  | Optional: \{\} <br /> |
| `passwordlessRememberDeviceEnabled` _boolean_ | PasswordlessRememberDeviceEnabled Whether a passwordless device can be remembered to skip future challenges.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `registerEnabled` _boolean_ | RegisterEnabled Whether users can self-register from the login page.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `rememberMeEnabled` _boolean_ | RememberMeEnabled Whether the login page offers a remember-me option.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `resetPasswordOnExpiration` _boolean_ | ResetPasswordOnExpiration Whether the user is forced to reset their password once it expires. |  | Optional: \{\} <br /> |


#### Member







_Appears in:_
- [Application](#application)
- [ApplicationSpec](#applicationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `source` _string_ | Member source |  | Required: \{\} <br /> |
| `sourceId` _string_ | Member source ID |  | Required: \{\} <br /> |
| `role` _string_ | The API role associated with this Member | USER |  |


#### MetaDataFormat

_Underlying type:_ _string_



_Validation:_
- Enum: [STRING NUMERIC BOOLEAN DATE MAIL URL]

_Appears in:_
- [Metadata](#metadata)



#### Metadata







_Appears in:_
- [Application](#application)
- [ApplicationSpec](#applicationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Metadata Name |  | Required: \{\} <br /> |
| `value` _string_ | Metadata Value |  | Optional: \{\} <br /> |
| `defaultValue` _string_ | Metadata DefaultValue |  | Optional: \{\} <br /> |
| `format` _[MetaDataFormat](#metadataformat)_ | Metadata Format |  | Enum: [STRING NUMERIC BOOLEAN DATE MAIL URL] <br /> |
| `hidden` _boolean_ | Deprecated: ignored by APIM, will be removed in 2027-12.<br />Metadata is hidden or not? |  | Optional: \{\} <br /> |


#### MfaSettings



MfaSettings Multi-factor authentication settings of the application.



_Appears in:_
- [ApplicationSettings](#applicationsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `adaptiveAuthenticationRule` _string_ | AdaptiveAuthenticationRule Deprecated: use challenge.challengeRule. Expression Language rule of the adaptive authentication.<br />Deprecated: this property has been marked as deprecated upstream, but no `x-deprecated-reason` was set |  | Optional: \{\} <br /> |
| `challenge` _[ChallengeSettings](#challengesettings)_ | Challenge When users are challenged for a second factor. |  |  |
| `enroll` _[EnrollSettings](#enrollsettings)_ | Enroll When users are asked to enroll a factor. |  |  |
| `enrollment` _[EnrollmentSettings](#enrollmentsettings)_ | Enrollment Deprecated: use enroll. Legacy enrollment settings.<br />Deprecated: this property has been marked as deprecated upstream, but no `x-deprecated-reason` was set |  |  |
| `factor` _[FactorSettings](#factorsettings)_ | Factor Factors offered to the users of the application. |  |  |
| `loginRule` _string_ | LoginRule Legacy MFA login rule, kept for round-trip fidelity. Use challenge and enroll to configure when MFA applies. |  | Optional: \{\} <br /> |
| `rememberDevice` _[RememberDeviceSettings](#rememberdevicesettings)_ | RememberDevice Remember device: skips the MFA challenge on a device already used to authenticate. |  |  |
| `stepUpAuthentication` _[StepUpAuthenticationSettings](#stepupauthenticationsettings)_ | StepUpAuthentication Step-up authentication: asks for MFA again during a session when its rule matches. |  |  |
| `stepUpAuthenticationRule` _string_ | StepUpAuthenticationRule Deprecated: use stepUpAuthentication. Expression Language rule triggering step-up authentication.<br />Deprecated: this property has been marked as deprecated upstream, but no `x-deprecated-reason` was set |  | Optional: \{\} <br /> |


#### OAuthClientSettings







_Appears in:_
- [Setting](#setting)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `applicationType` _[OauthType](#oauthtype)_ | Oauth client application type |  | Enum: [BACKEND_TO_BACKEND NATIVE BROWSER WEB] <br />Required: \{\} <br /> |
| `grantTypes` _[GrantType](#granttype) array_ | List of Oauth client grant types |  | Enum: [authorization_code client_credentials refresh_token password implicit] <br /> |
| `redirectUris` _string array_ | List of Oauth client redirect uris |  | Optional: \{\} <br /> |
| `additionalClientMetadata` _object (keys:string, values:string)_ | DCR metadata sent to the provider, e.g. `software_id` to select a client template |  | Optional: \{\} <br /> |


#### OauthType

_Underlying type:_ _string_



_Validation:_
- Enum: [BACKEND_TO_BACKEND NATIVE BROWSER WEB]

_Appears in:_
- [OAuthClientSettings](#oauthclientsettings)



#### RememberDeviceSettings



RememberDeviceSettings Remember device: skips the MFA challenge on a device already used to authenticate.



_Appears in:_
- [MfaSettings](#mfasettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `active` _boolean_ | Active Whether remember device is enabled.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `deviceIdentifierId` _string_ | DeviceIdentifierId Device identifier used to recognize devices, as id:<uuid> (device identifiers have no Automation API endpoint). |  | Optional: \{\} <br /> |
| `expirationTimeSeconds` _integer_ | ExpirationTimeSeconds Duration, in seconds, for which a device is remembered. |  | Optional: \{\} <br /> |
| `skipRememberDevice` _boolean_ | SkipRememberDevice Only used with a conditional MFA challenge: when true, remember device is not applied when the MFA condition evaluates to no risk.<br />Defaults to false. |  | Optional: \{\} <br /> |


#### RiskAssessmentSettings



RiskAssessmentSettings Risk assessment of the authentication attempts, used by risk-based MFA. Effective only with the Enterprise Edition risk assessment plugin.



_Appears in:_
- [ApplicationSettings](#applicationsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `deviceAssessment` _[AssessmentSettings](#assessmentsettings)_ | DeviceAssessment Settings of one risk assessment. |  |  |
| `enabled` _boolean_ | Enabled Whether risk assessment is enabled.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `geoVelocityAssessment` _[AssessmentSettings](#assessmentsettings)_ | GeoVelocityAssessment Settings of one risk assessment. |  |  |
| `ipReputationAssessment` _[AssessmentSettings](#assessmentsettings)_ | IpReputationAssessment Settings of one risk assessment. |  |  |


#### SamlAssertionAttribute



SamlAssertionAttribute A custom attribute of the SAML assertion.



_Appears in:_
- [ApplicationSAMLSettings](#applicationsamlsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name Name of the SAML attribute. |  | Required: \{\} <br /> |
| `value` _string_ | Value Expression Language expression resolved to the attribute value. |  | Required: \{\} <br /> |


#### ScopeSettings



ScopeSettings A scope the application can request, with its settings.



_Appears in:_
- [ApplicationOAuthSettings](#applicationoauthsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `defaultScope` _boolean_ | DefaultScope Whether the scope is granted when the authorization request carries no scope parameter.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `requiredScope` _boolean_ | RequiredScope Whether the user cannot deselect this scope on the consent page.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `scope` _string_ | Scope Key of a scope of the domain. The scope must exist, otherwise the request is rejected with 400. |  | Required: \{\} <br /> |
| `scopeApproval` _integer_ | ScopeApproval Duration, in seconds, of the user consent to this scope. When absent, the domain scope setting applies. |  | Optional: \{\} <br /> |


#### SecretExpirationSettings



SecretExpirationSettings Controls whether client secrets in the domain expire and after how long.



_Appears in:_
- [ApplicationSettings](#applicationsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled Whether client-secret expiration is enabled. |  | Optional: \{\} <br /> |
| `expiryTimeSeconds` _integer_ | ExpiryTimeSeconds Lifetime, in seconds, of a client secret before it expires. |  | Optional: \{\} <br /> |


#### SessionSettings



SessionSettings Session cookie settings.



_Appears in:_
- [CookieSettings](#cookiesettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `persistent` _boolean_ | Persistent Whether the session cookie is persistent (kept after the browser is closed) rather than a session cookie.<br />Defaults to false. |  | Optional: \{\} <br /> |


#### Setting







_Appears in:_
- [Application](#application)
- [ApplicationSpec](#applicationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `app` _[SimpleSettings](#simplesettings)_ |  |  |  |
| `oauth` _[OAuthClientSettings](#oauthclientsettings)_ |  |  |  |
| `tls` _[TLSSettings](#tlssettings)_ |  |  |  |


#### SimpleSettings







_Appears in:_
- [Setting](#setting)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _string_ | Application Type |  |  |
| `clientId` _string_ | ClientID is the client id of the application |  |  |


#### Status







_Appears in:_
- [ApplicationStatus](#applicationstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `organizationId` _string_ | The organization ID, if a management context has been defined to sync with an APIM instance |  |  |
| `environmentId` _string_ | The environment ID, if a management context has been defined to sync with an APIM instance |  |  |
| `id` _string_ | The ID of the Application, if a management context has been defined to sync with an APIM instance |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the Application.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `processingStatus` _[ProcessingStatus](#processingstatus)_ | *** DEPRECATED *** The processing status of the Application.<br />The value is `Completed` if the sync with APIM succeeded, Failed otherwise. |  |  |
| `subscriptions` _integer_ | The number of subscriptions that reference the application |  |  |
| `errors` _[Errors](#errors)_ | When application has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |


#### StepUpAuthenticationSettings



StepUpAuthenticationSettings Step-up authentication: asks for MFA again during a session when its rule matches.



_Appears in:_
- [MfaSettings](#mfasettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `active` _boolean_ | Active Whether step-up authentication is enabled.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `stepUpAuthenticationRule` _string_ | StepUpAuthenticationRule Expression Language rule: when it evaluates to true, the user is challenged again. |  | Optional: \{\} <br /> |


#### TLSSettings



TLS settings are used to configure client side TLS in order
to be able to subscribe to a MTLS plan.



_Appears in:_
- [Setting](#setting)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `clientCertificate` _string_ | Deprecated: use ClientCertificates instead.<br />This client certificate can be used to subscribe to a TLS plan.<br />Cannot be used at the same time as ClientCertificates. |  | Optional: \{\} <br /> |
| `clientCertificates` _[ClientCertificate](#clientcertificate) array_ | List of client certificates for mTLS plans.<br />Supports inline PEM/Base64, template [[ ]] notation, and references to Secrets/ConfigMaps.<br />Cannot be used at the same time as ClientCertificate. |  | Optional: \{\} <br /> |


#### TokenClaim



TokenClaim A custom claim added to the tokens issued to the application.



_Appears in:_
- [ApplicationOAuthSettings](#applicationoauthsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `claimName` _string_ | ClaimName Name of the claim. |  | Required: \{\} <br /> |
| `claimValue` _string_ | ClaimValue Value of the claim: a literal or an Expression Language expression. |  | Required: \{\} <br /> |
| `tokenType` _string_ | TokenType Token the claim is added to. |  | Enum: [access_token refresh_token id_token id_jag] <br />Required: \{\} <br /> |


#### TokenExchangeOAuthSettings



TokenExchangeOAuthSettings OAuth-specific token-exchange behavior, such as how scopes are handled, with optional inheritance from domain defaults.



_Appears in:_
- [ApplicationOAuthSettings](#applicationoauthsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `inherited` _boolean_ | Inherited Whether these settings are inherited from the domain defaults rather than defined here.<br />Defaults to true. |  | Optional: \{\} <br /> |
| `scopeHandling` _string_ | ScopeHandling How scopes are handled when issuing the exchanged token. DOWNSCOPING restricts the issued token to a subset of the original scopes.<br />Defaults to downscoping. |  | Enum: [downscoping permissive] <br />Optional: \{\} <br /> |


#### UserInfoClaim



UserInfoClaim A custom claim added to the UserInfo responses of the application.



_Appears in:_
- [ApplicationOAuthSettings](#applicationoauthsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `claimName` _string_ | ClaimName Name of the claim. |  | Required: \{\} <br /> |
| `claimValue` _string_ | ClaimValue Value of the claim: a literal or an Expression Language expression. |  | Required: \{\} <br /> |


#### WorkloadIdentitySettings



WorkloadIdentitySettings SPIFFE workload identity the application authenticates with (JWT-SVID client authentication).



_Appears in:_
- [ApplicationSettings](#applicationsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `subject` _string_ | Subject SPIFFE ID expected in the SVID sub claim, interpreted per subjectMatchMode. |  | Optional: \{\} <br /> |
| `subjectMatchMode` _string_ | SubjectMatchMode How subject is matched against the SVID sub claim. exact (default) requires equality. prefix is only allowed for hosted_delegated or autonomous agent applications: subject must end with / and the SVID sub is accepted when it starts with subject; the full SVID SPIFFE ID then becomes the per-instance act.sub in minted tokens.<br />Defaults to exact. |  | Enum: [exact prefix] <br />Optional: \{\} <br /> |
| `trustDomain` _string_ | TrustDomain Name of the trusted domain this application authenticates against. |  | Optional: \{\} <br /> |



## gravitee.io/v1alpha1/authzentity


Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.



#### Parent



Parent is an entity this one is a member of, spelled the way the engine spells it.



_Appears in:_
- [AuthzEntitySpec](#authzentityspec)
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `entityType` _string_ | Type of the parent, spelled the way the engine spells it: Group, not group. |  | MaxLength: 255 <br />Pattern: `^[_a-zA-Z][_a-zA-Z0-9]*(?:::[_a-zA-Z][_a-zA-Z0-9]*)*$` <br />Required: \{\} <br /> |
| `entityId` _string_ | Id of the parent, under the same rule as entityId. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |


#### Status







_Appears in:_
- [AuthzEntityStatus](#authzentitystatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the entity in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `hrid` _string_ | The human-readable ID the platform addresses this entity by, derived from the resource<br />namespace and name. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the AuthzEntity.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs"<br />* "AutomationAPIManaged" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When the entity has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |


#### Type



Type defines the specification of an AuthzEntity resource: a principal or a resource of
Authorization Management, its parents, its attributes and the PDP gateways it is published to.



_Appears in:_
- [AuthzEntitySpec](#authzentityspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `entityId` _string_ | Id of the entity in policies, without its type: agents, not Group::"agents". One entity of<br />the environment holds it: an id another entity holds is refused, naming that entity's source.<br />Immutable. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `kind` _string_ | Whether the entity acts (PRINCIPAL) or is acted upon (RESOURCE). Immutable. |  | Enum: [PRINCIPAL RESOURCE] <br />Required: \{\} <br /> |
| `entityType` _string_ | Type of the entity, spelled the way the engine spells it: Group, not group. A built-in type<br />sets the kind. Immutable. |  | MaxLength: 255 <br />Pattern: `^[_a-zA-Z][_a-zA-Z0-9]*(?:::[_a-zA-Z][_a-zA-Z0-9]*)*$` <br />Required: \{\} <br /> |
| `attributes` _[GenericStringMap](#genericstringmap)_ | Attributes of the entity, replaced whole on every apply. A key starting with _ is reserved<br />to the platform and refused. |  | Optional: \{\} <br /> |
| `parents` _[Parent](#parent) array_ | The entities this one is a member of, replaced whole on every apply. Each is declared once,<br />and never in a cycle. |  | Optional: \{\} <br /> |
| `active` _boolean_ | Whether the entity is published to the PDP gateways it targets. | true | Optional: \{\} <br /> |
| `targets` _[Target](#target) array_ | The PDP gateways the entity is published to. Empty, it is published to the default engine on<br />every gateway. An Action entity takes none. Deleting the AuthzPdp a pdpRef names removes its<br />scope here; the platform refuses that delete when the entity would be left with no target. |  | Optional: \{\} <br /> |



## gravitee.io/v1alpha1/authzpdp


Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.



#### Endpoint



Endpoint is the AuthZEN endpoint of the PDP: an API listening on path and on the matching
AuthZEN discovery path.



_Appears in:_
- [AuthzPdpSpec](#authzpdpspec)
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `path` _string_ | Context path of the endpoint: unique among the APIs of the environment, outside<br />/.well-known/authzen-configuration, and written the way APIM stores it, without a trailing<br />slash. A changed path replaces the endpoint. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### Status







_Appears in:_
- [AuthzPdpStatus](#authzpdpstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the PDP gateway in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `hrid` _string_ | The human-readable ID the platform addresses this PDP gateway by, derived from the<br />resource namespace and name. |  | Optional: \{\} <br /> |
| `routingScope` _string_ | targetPdpId@tag, or targetPdpId when untagged: what the pdpRef of a schema, an entity or a<br />policy resolves to. Empty until the platform has the PDP gateway. |  | Optional: \{\} <br /> |
| `wellKnownPath` _string_ | The AuthZEN discovery path of the endpoint. Absent without an endpoint, or when another API<br />already held that path when the endpoint was created. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the AuthzPdp.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs"<br />* "AutomationAPIManaged" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When the PDP gateway has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |


#### Target



Target names the PDP gateway a resource is published to: an AuthzPdp through pdpRef, or a
routing scope no AuthzPdp declares (default, a gateway created in the Console).



_Appears in:_
- [AuthzEntitySpec](#authzentityspec)
- [AuthzPolicySpec](#authzpolicyspec)
- [AuthzSchemaSpec](#authzschemaspec)
- [Type](#type)
- [Type](#type)
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `pdpRef` _[NamespacedName](#namespacedname)_ | The AuthzPdp whose status.routingScope is the target, its namespace defaulted to the<br />resource's. It must sync through the same ManagementContext. The resource waits on<br />ResolvedRefs=False until the AuthzPdp has a routing scope. |  | Optional: \{\} <br /> |
| `scope` _string_ | A routing scope written as the gateway reports it: targetPdpId@tag, targetPdpId when<br />untagged, default, or * where the kind allows it. Not resolved: a bare targetPdpId naming a<br />tagged gateway is refused by the platform. |  | MaxLength: 320 <br />Optional: \{\} <br />Pattern: `^(\*\|[A-Za-z0-9_.-]+(@-?[a-z0-9]+(-[a-z0-9]+)*)?)$` <br /> |


#### Type



Type defines the specification of an AuthzPdp resource: a PDP gateway of Authorization
Management, the engine it runs, the gateways it runs on and its AuthZEN endpoint.



_Appears in:_
- [AuthzPdpSpec](#authzpdpspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Display name of the PDP gateway. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `targetPdpId` _string_ | The PDP engine the gateway runs. Every AuthzPdp of one targetPdpId shares the engine and its<br />strict value. Immutable. |  | MaxLength: 255 <br />Pattern: `^[A-Za-z0-9_.-]+$` <br />Required: \{\} <br /> |
| `tag` _string_ | Sharding tag of the gateways that run the PDP; omit it for an untagged gateway. Immutable. |  | MaxLength: 64 <br />Optional: \{\} <br />Pattern: `^-?[a-z0-9]+(-[a-z0-9]+)*$` <br /> |
| `strict` _boolean_ | Whether the engine checks policies and entities against its schema. Defaults to false.<br />Shared by every PDP of the targetPdpId: on create it must agree with the registered ones, and<br />a change aligns them all with a warning naming each. Two AuthzPdp resources of one<br />targetPdpId that disagree overwrite each other on every reconcile. |  | Optional: \{\} <br /> |
| `endpoint` _[Endpoint](#endpoint)_ | The AuthZEN endpoint of the PDP. Omitted, the PDP has none, and an existing one is deleted. |  | Optional: \{\} <br /> |



## gravitee.io/v1alpha1/authzpolicy


Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.



#### Status







_Appears in:_
- [AuthzPolicyStatus](#authzpolicystatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the policy in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `hrid` _string_ | The human-readable ID the platform addresses this policy by, derived from the resource<br />namespace and name. |  | Optional: \{\} <br /> |
| `policyStatus` _string_ | Whether the PDP gateways enforce the policy, as the last apply answered: DEPLOYED after every<br />accepted apply. A disable in the Console is not reflected until the next apply, which deploys<br />the policy again. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the AuthzPolicy.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs"<br />* "AutomationAPIManaged" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When the policy has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |


#### Type



Type defines the specification of an AuthzPolicy resource: one GAPL policy of Authorization
Management and the PDP gateways it is deployed to.



_Appears in:_
- [AuthzPolicySpec](#authzpolicyspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `entityId` _string_ | Id of the policy in the engine and in the Console: policy. then one or more segments<br />separated by a dot. One policy of the environment holds it: an id another policy holds is<br />refused, naming that policy. Immutable. |  | MaxLength: 255 <br />Pattern: `^policy(\.[A-Za-z0-9_:-]+)+$` <br />Required: \{\} <br /> |
| `name` _string_ | Display name of the policy in the Console. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `policyType` _string_ | What the policy governs, as the Console groups policies. Immutable. |  | Enum: [MCP AGENT MODEL API CUSTOM] <br />Required: \{\} <br /> |
| `policyText` _string_ | The GAPL text, one or more permit and forbid statements, replaced whole on every apply. A<br />text that does not parse, or a template (?principal, ?resource), is refused. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `targets` _[Target](#target) array_ | The PDP gateways the policy is deployed to. Empty, it is deployed to the default engine on<br />every gateway, the only engine an MCP proxy asks. Deleting the AuthzPdp a pdpRef names removes<br />its scope here; the platform refuses that delete when the policy would be left with no target. |  | Optional: \{\} <br /> |



## gravitee.io/v1alpha1/authzschema


Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.



#### Status







_Appears in:_
- [AuthzSchemaStatus](#authzschemastatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the schema document in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `hrid` _string_ | The human-readable ID the platform addresses this schema document by, derived from the<br />resource namespace and name. |  | Optional: \{\} <br /> |
| `target` _string_ | The routing scope the platform publishes the document to, as it answered the last apply.<br />Empty for a document with no target. A failed apply leaves it as it was. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the AuthzSchema.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs"<br />* "AutomationAPIManaged" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When the schema document has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |


#### Type



Type defines the specification of an AuthzSchema resource: a GAPL schema document of
Authorization Management and the PDP gateway that enforces it.



_Appears in:_
- [AuthzSchemaSpec](#authzschemaspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Display name of the schema document. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `target` _[Target](#target)_ | The PDP gateway that enforces the document. One document per gateway: a target another<br />schema holds is refused. Omitted, the document is stored and published nowhere. Deleting<br />the AuthzPdp a pdpRef names removes the target on the platform. |  | Optional: \{\} <br /> |
| `schema` _string_ | The GAPL schema text, replaced whole on every apply. |  | MinLength: 1 <br />Required: \{\} <br /> |



## gravitee.io/v1alpha1/base




#### AccessControl







_Appears in:_
- [Page](#page)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `referenceId` _string_ | The ID denied or granted by the access control (currently only group names are supported) |  | Required: \{\} <br /> |
| `referenceType` _string_ | The type of reference denied or granted by the access control<br />Currently only GROUP is supported |  | Enum: [GROUP] <br />Required: \{\} <br /> |


#### ApiBase







_Appears in:_
- [Api](#api)
- [ApiDefinitionV2Spec](#apidefinitionv2spec)
- [V4BaseApi](#v4baseapi)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The API ID. If empty, this field will take the value of the `metadata.uid`<br />field of the resource. |  |  |
| `crossId` _string_ | When promoting an API from one environment to the other,<br />this ID identifies the API across those different environments.<br />Setting this ID also allows to take control over an existing API on an APIM instance<br />(by setting the same value as defined in APIM).<br />If empty, a UUID will be generated based on the namespace and name of the resource. |  |  |
| `name` _string_ | API name |  |  |
| `version` _string_ | API version |  | Required: \{\} <br /> |
| `state` _[ApiState](#apistate)_ | The state of API (setting the value to `STOPPED` will make the API un-reachable from the gateway) | STARTED | Enum: [STARTED STOPPED] <br /> |
| `tags` _string array_ | List of Tags of the API |  | Optional: \{\} <br /> |
| `labels` _string array_ | List of labels of the API | \{  \} | Optional: \{\} <br /> |
| `visibility` _[ApiVisibility](#apivisibility)_ | Should the API be publicly available from the portal or not ? | PRIVATE | Enum: [PUBLIC PRIVATE] <br /> |
| `properties` _[Property](#property) array_ | List of Properties for the API | \{  \} | Optional: \{\} <br /> |
| `metadata` _[MetadataEntry](#metadataentry) array_ | Refer to Kubernetes API documentation for fields of `metadata`. | \{  \} | Optional: \{\} <br /> |
| `resources` _[ResourceOrRef](#resourceorref) array_ | Resources can be either inlined or reference the namespace and name<br />of an <a href="#apiresource">existing API resource definition</a>. | \{  \} | Optional: \{\} <br /> |
| `groups` _string array_ | List of groups associated with the API.<br />This groups are id or name references to existing groups in APIM. | \{  \} | Optional: \{\} <br /> |
| `groupRefs` _[NamespacedName](#namespacedname) array_ | List of group references associated with the API<br />These groups are references to Group custom resources created on the cluster. | \{  \} | Optional: \{\} <br /> |
| `categories` _string array_ | The list of categories the API belongs to.<br />Categories are reflected in APIM portal so that consumers can easily find the APIs they need. | \{  \} | Optional: \{\} <br /> |
| `notifyMembers` _boolean_ | If true, new members added to the API spec will<br />be notified when the API is synced with APIM. | true | Optional: \{\} <br /> |
| `notificationsRefs` _[NamespacedName](#namespacedname) array_ | References to Notification custom resources to setup notifications.<br />For an API Notification CRD `eventType` field must be set to `api`<br />and only events set via `apiEvents` attributes are used.<br />Only one notification with `target` equals to `console` is admitted. | \{  \} | Optional: \{\} <br /> |


#### ApiState

_Underlying type:_ _string_



_Validation:_
- Enum: [STARTED STOPPED]

_Appears in:_
- [ApiBase](#apibase)
- [ApiDefinitionStatus](#apidefinitionstatus)
- [ApiStatus](#apistatus)
- [ApiV4DefinitionStatus](#apiv4definitionstatus)
- [AutomationStatus](#automationstatus)
- [Status](#status)

| Field | Description |
| --- | --- |
| `STARTED` |  |
| `STOPPED` |  |


#### ApiStatus







_Appears in:_
- [ApiDefinitionStatus](#apidefinitionstatus)
- [ApiV4DefinitionStatus](#apiv4definitionstatus)
- [AutomationStatus](#automationstatus)
- [Status](#status)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `organizationId` _string_ | The organization ID, if a management context has been defined to sync with an APIM instance |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID, if a management context has been defined to sync with an APIM instance |  | Optional: \{\} <br /> |
| `id` _string_ | The ID of the API definition in the Gravitee API Management instance (if an API context has been configured). |  | Optional: \{\} <br /> |
| `crossId` _string_ | The Cross ID is used to identify an API that has been promoted from one environment to another. |  |  |
| `processingStatus` _[ProcessingStatus](#processingstatus)_ | The processing status of the API definition. *** DEPRECATED *** |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the API.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `state` _[ApiState](#apistate)_ | The state of the API. Can be either STARTED or STOPPED. |  | Enum: [STARTED STOPPED] <br /> |
| `subscriptions` _integer_ | The number of subscriptions that reference the API |  |  |
| `errors` _[Errors](#errors)_ | When API has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |


#### ApiVisibility

_Underlying type:_ _string_



_Validation:_
- Enum: [PUBLIC PRIVATE]

_Appears in:_
- [ApiBase](#apibase)



#### ConsoleNotificationConfiguration



ConsoleNotificationConfiguration mAPI object to update notification settings.



_Appears in:_
- [Api](#api)
- [ApiDefinitionV2Spec](#apidefinitionv2spec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `referenceType` _string_ |  |  |  |
| `referenceId` _string_ |  |  |  |
| `hooks` _string array_ |  |  |  |
| `config_type` _string_ |  |  |  |
| `origin` _string_ |  |  |  |
| `user` _string_ |  |  |  |
| `groups` _string array_ |  |  |  |


#### Cors







_Appears in:_
- [Proxy](#proxy)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Indicate if the cors enabled or not |  |  |
| `allowOrigin` _string array_ | Access Control -  List of Allowed origins | \{  \} | Optional: \{\} <br /> |
| `exposeHeaders` _string array_ | Access Control - List of Exposed Headers | \{  \} | Optional: \{\} <br /> |
| `maxAge` _integer_ | Access Control -  Max age |  |  |
| `allowCredentials` _boolean_ | Access Control - Allow credentials or not |  |  |
| `allowMethods` _string array_ | Access Control - List of allowed methods | \{  \} | Optional: \{\} <br /> |
| `allowHeaders` _string array_ | Access Control - List of allowed headers | \{  \} | Optional: \{\} <br /> |
| `runPolicies` _boolean_ | Run policies or not | false |  |


#### DefinitionVersion

_Underlying type:_ _string_





_Appears in:_
- [Api](#api)
- [ApiDefinitionV2Spec](#apidefinitionv2spec)
- [V4BaseApi](#v4baseapi)

| Field | Description |
| --- | --- |
| `1.0.0` |  |
| `2.0.0` |  |
| `V4` |  |
| `4.0.0` |  |


#### FlowStep







_Appears in:_
- [Flow](#flow)
- [FlowStep](#flowstep)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Indicate if this FlowStep is enabled or not | true |  |
| `policy` _string_ | FlowStep policy |  | Optional: \{\} <br /> |
| `name` _string_ | FlowStep name |  | Optional: \{\} <br /> |
| `description` _string_ | FlowStep description |  | Optional: \{\} <br /> |
| `configuration` _[GenericStringMap](#genericstringmap)_ | FlowStep configuration is a map of arbitrary key-values |  | Optional: \{\} <br /> |
| `condition` _string_ | FlowStep condition |  | Optional: \{\} <br /> |


#### HttpClientOptions







_Appears in:_
- [Endpoint](#endpoint)
- [EndpointGroup](#endpointgroup)
- [EndpointGroup](#endpointgroup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `idleTimeout` _integer_ |  Idle Timeout for the http connection |  | Optional: \{\} <br /> |
| `connectTimeout` _integer_ | Connection timeout of the http connection |  | Optional: \{\} <br /> |
| `keepAlive` _boolean_ |  | true | Optional: \{\} <br /> |
| `keepAliveTimeout` _integer_ | Should keep alive be used for the HTTP connection ? | 30000 | Optional: \{\} <br /> |
| `readTimeout` _integer_ | Read timeout |  | Optional: \{\} <br /> |
| `pipelining` _boolean_ | Should HTTP/1.1 pipelining be used for the connection or not ? | false |  |
| `maxConcurrentConnections` _integer_ | HTTP max concurrent connections |  | Optional: \{\} <br /> |
| `useCompression` _boolean_ | Should compression be used or not ? | false |  |
| `propagateClientAcceptEncoding` _boolean_ | Propagate Client Accept-Encoding header | false | Optional: \{\} <br /> |
| `followRedirects` _boolean_ | Should HTTP redirects be followed or not ? | false |  |
| `clearTextUpgrade` _boolean_ | Should HTTP/2 clear text upgrade be used or not ? | true | Optional: \{\} <br /> |
| `version` _[ProtocolVersion](#protocolversion)_ | HTTP Protocol Version (Possible values Http1 or Http2) | HTTP_1_1 | Enum: [HTTP_1_1 HTTP_2] <br /> |
| `maxHeaderSize` _integer_ | Maximum size of HTTP headers |  | Optional: \{\} <br /> |
| `maxChunkSize` _integer_ | Maximum size of HTTP chunks |  | Optional: \{\} <br /> |
| `maxWaitQueueSize` _integer_ | Maximum size of the pool wait queue. -1 means unbounded. |  | Minimum: -1 <br />Optional: \{\} <br /> |
| `maxConnectionLifetime` _integer_ | Maximum lifetime of a pooled connection in milliseconds. 0 means no limit. |  | Minimum: 0 <br />Optional: \{\} <br /> |


#### HttpClientSslOptions







_Appears in:_
- [Endpoint](#endpoint)
- [EndpointGroup](#endpointgroup)
- [EndpointGroup](#endpointgroup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `trustAll` _boolean_ | Whether to trust all issuers or not | false |  |
| `hostnameVerifier` _boolean_ | Verify Hostname when establishing connection | true |  |
| `trustStore` _[TrustStore](#truststore)_ | TrustStore type (possible values PEM, PKCS12, JKS) |  |  |
| `keyStore` _[KeyStore](#keystore)_ | KeyStore type (possible values PEM, PKCS12, JKS) |  |  |
| `headers` _[HttpHeader](#httpheader) array_ | Http headers |  |  |


#### HttpHeader







_Appears in:_
- [Endpoint](#endpoint)
- [HealthCheckRequest](#healthcheckrequest)
- [HttpClientSslOptions](#httpclientssloptions)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | The HTTP header name |  | Optional: \{\} <br /> |
| `value` _string_ | The HTTP header value |  | Optional: \{\} <br /> |


#### HttpMethod

_Underlying type:_ _string_



_Validation:_
- Enum: [GET POST PUT PATCH DELETE OPTIONS HEAD CONNECT TRACE OTHER]

_Appears in:_
- [Flow](#flow)
- [HealthCheckRequest](#healthcheckrequest)
- [Rule](#rule)



#### HttpProxy







_Appears in:_
- [Endpoint](#endpoint)
- [EndpointGroup](#endpointgroup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Specifies that the HTTP connection will be established through a proxy | false |  |
| `useSystemProxy` _boolean_ | If true, the proxy defined at the system level will be used | false |  |
| `host` _string_ | Proxy host name |  | Optional: \{\} <br /> |
| `port` _integer_ | The HTTP proxy port |  | Optional: \{\} <br /> |
| `username` _string_ | The HTTP proxy username (if the proxy requires authentication) |  | Optional: \{\} <br /> |
| `password` _string_ | The HTTP proxy password (if the proxy requires authentication) |  | Optional: \{\} <br /> |
| `type` _[HttpProxyType](#httpproxytype)_ | The HTTP proxy type (possible values Http, Socks4, Socks5) |  |  |


#### HttpProxyType

_Underlying type:_ _string_





_Appears in:_
- [HttpProxy](#httpproxy)

| Field | Description |
| --- | --- |
| `HTTP` |  |


#### KeyStore







_Appears in:_
- [HttpClientSslOptions](#httpclientssloptions)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[KeyStoreType](#keystoretype)_ | The KeyStore type to use (possible values are PEM, PKCS12, JKS) |  | Enum: [PEM PKCS12 JKS] <br /> |
| `path` _string_ | KeyStore path |  | Optional: \{\} <br /> |
| `content` _string_ | The base64 encoded trustStore content, if not relying on a path to a file |  | Optional: \{\} <br /> |
| `password` _string_ |  |  | Optional: \{\} <br /> |
| `keyPath` _string_ | KeyStore key path (Only applicable for PEM KeyStore) |  | Optional: \{\} <br /> |
| `keyContent` _string_ | The base64 encoded trustStore content, if not relying on a path to a file<br />(Only applicable for PEM KeyStore) |  | Optional: \{\} <br /> |
| `certPath` _string_ | KeyStore cert path (Only applicable for PEM KeyStore) |  | Optional: \{\} <br /> |
| `certContent` _string_ | KeyStore cert content (Only applicable for PEM KeyStore) |  | Optional: \{\} <br /> |


#### KeyStoreType

_Underlying type:_ _string_



_Validation:_
- Enum: [PEM PKCS12 JKS]

_Appears in:_
- [KeyStore](#keystore)
- [TrustStore](#truststore)



#### LifecycleState

_Underlying type:_ _string_



_Validation:_
- Enum: [CREATED PUBLISHED UNPUBLISHED DEPRECATED ARCHIVED]

_Appears in:_
- [Api](#api)
- [ApiDefinitionV2Spec](#apidefinitionv2spec)



#### Member







_Appears in:_
- [Api](#api)
- [ApiDefinitionV2Spec](#apidefinitionv2spec)
- [V4BaseApi](#v4baseapi)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `source` _string_ | Member source |  | Required: \{\} <br /> |
| `sourceId` _string_ | Member source ID |  | Required: \{\} <br /> |
| `role` _string_ | The API role associated with this Member | USER |  |


#### MetadataEntry







_Appears in:_
- [ApiBase](#apibase)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | Metadata Key |  |  |
| `name` _string_ | Metadata Name |  |  |
| `format` _[MetadataFormat](#metadataformat)_ | Metadata Format |  | Enum: [STRING NUMERIC BOOLEAN DATE MAIL URL] <br /> |
| `value` _string_ | Metadata Value |  |  |
| `defaultValue` _string_ | Metadata Default value |  | Optional: \{\} <br /> |


#### MetadataFormat

_Underlying type:_ _string_



_Validation:_
- Enum: [STRING NUMERIC BOOLEAN DATE MAIL URL]

_Appears in:_
- [MetadataEntry](#metadataentry)



#### NotificationConfigurationBase



NotificationConfigurationBase base object for notifications.



_Appears in:_
- [ConsoleNotificationConfiguration](#consolenotificationconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `referenceType` _string_ |  |  |  |
| `referenceId` _string_ |  |  |  |
| `hooks` _string array_ |  |  |  |
| `config_type` _string_ |  |  |  |
| `origin` _string_ |  |  |  |


#### Operator

_Underlying type:_ _string_



_Validation:_
- Enum: [STARTS_WITH EQUALS]

_Appears in:_
- [PathOperator](#pathoperator)



#### Page







_Appears in:_
- [Page](#page)
- [Page](#page)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the page. This field is mostly required when you are applying<br />an API exported from APIM to make the operator take control over it.<br />If not set, this ID will be generated in a predictable manner based on<br />the map key associated to this entry in the API. |  | Optional: \{\} <br /> |
| `crossId` _string_ | CrossID is designed to identified a page across environments.<br />If not set, this ID will be generated in a predictable manner based on<br />the map key associated to this entry in the API. |  | Optional: \{\} <br /> |
| `name` _string_ | This is the display name of the page in APIM and on the portal.<br />This field can be edited safely if you want to rename a page. |  | Required: \{\} <br /> |
| `type` _string_ | The type of the documentation page or folder. |  | Enum: [MARKDOWN SWAGGER ASYNCAPI ASCIIDOC FOLDER SYSTEM_FOLDER ROOT] <br />Required: \{\} <br /> |
| `content` _string_ | The content of the page, if any. |  | Optional: \{\} <br /> |
| `order` _integer_ | The order used to display the page in APIM and on the portal. |  | Optional: \{\} <br /> |
| `published` _boolean_ | If true, the page will be accessible from the portal (default is false) | false | Optional: \{\} <br /> |
| `visibility` _string_ | The visibility of the page. | PUBLIC | Enum: [PUBLIC PRIVATE] <br />Optional: \{\} <br /> |
| `homepage` _boolean_ | If true, this page will be displayed as the homepage of your API documentation. | false | Optional: \{\} <br /> |
| `parent` _string_ | If your page contains a folder, setting this field to the map key associated to the<br />folder entry will be reflected into APIM by making the page a child of this folder. |  | Optional: \{\} <br /> |
| `parentId` _string_ | The parent ID of the page. This field is mostly required when you are applying<br />an API exported from APIM to make the operator take control over it. Use `Parent`<br />in any other case. |  | Optional: \{\} <br /> |
| `parentHrid` _string_ |  |  |  |
| `api` _string_ | The API of the page. If empty, will be set automatically to the generated ID of the API. |  | Optional: \{\} <br /> |
| `source` _[PageSource](#pagesource)_ | Source allow you to fetch pages from various external sources, overriding page content<br />each time the source is fetched. |  | Optional: \{\} <br /> |
| `configuration` _map[string]string_ | Custom page configuration (e.g. page rendering can be changed to use Redoc instead of Swagger ui) |  | Optional: \{\} <br /> |
| `hrid` _string_ |  |  |  |


#### PageSource







_Appears in:_
- [Page](#page)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _string_ |  |  | Required: \{\} <br /> |
| `configuration` _[GenericStringMap](#genericstringmap)_ |  |  | Required: \{\} <br /> |


#### Plan







_Appears in:_
- [Plan](#plan)
- [Plan](#plan)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The plan ID, for an ApiV4Definition with spec.id set or without a management context.<br />Ignored by ApiDefinition (v2).<br />With spec.id set, it takes over the existing plan of the same API in the same<br />environment, as in an API exported from APIM. If not set, the ID is generated.<br />After the first apply, the ID stored in status.plans is used and a change here is ignored. |  | Optional: \{\} <br /> |
| `crossId` _string_ | The plan Cross ID.<br />This field is used to identify plans defined for an API<br />that has been promoted between different environments. |  |  |
| `tags` _string array_ | List of plan tags | \{  \} | Optional: \{\} <br /> |
| `status` _[PlanStatus](#planstatus)_ | The plan status | PUBLISHED | Enum: [PUBLISHED DEPRECATED STAGING] <br />Optional: \{\} <br /> |
| `characteristics` _string array_ | List of plan characteristics |  | Optional: \{\} <br /> |
| `validation` _[PlanValidation](#planvalidation)_ | Plan validation strategy | AUTO | Enum: [AUTO MANUAL] <br /> |
| `comment_required` _boolean_ | Indicate of comment is required for this plan or not |  | Optional: \{\} <br /> |
| `order` _integer_ | Plan order. For an ApiV4Definition with a contextRef, plans are sent to APIM sorted by<br />this value (plans without one last, then by key), and APIM numbers them 1, 2, 3… in that<br />order: orders 10 and 20 are stored as 1 and 2. Drift detection compares the plan order<br />only when every plan sets one and every plan is PUBLISHED. |  | Optional: \{\} <br /> |
| `type` _[PlanType](#plantype)_ | Plan type | API | Enum: [API CATALOG] <br /> |


#### PlanStatus

_Underlying type:_ _string_

The status of the plan.

_Validation:_
- Enum: [PUBLISHED DEPRECATED STAGING]

_Appears in:_
- [Plan](#plan)



#### PlanType

_Underlying type:_ _string_



_Validation:_
- Enum: [API CATALOG]

_Appears in:_
- [Plan](#plan)



#### PlanValidation

_Underlying type:_ _string_



_Validation:_
- Enum: [AUTO MANUAL]

_Appears in:_
- [Plan](#plan)



#### Plugin







_Appears in:_
- [PluginRevision](#pluginrevision)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `policy` _string_ | Plugin Policy |  | Optional: \{\} <br /> |
| `resource` _string_ | Plugin Resource |  | Optional: \{\} <br /> |
| `configuration` _[GenericStringMap](#genericstringmap)_ | Plugin Configuration, a map of arbitrary key-values |  | Optional: \{\} <br /> |


#### PluginReference







_Appears in:_
- [PluginRevision](#pluginrevision)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `namespace` _string_ | Plugin Reference Namespace |  | Optional: \{\} <br /> |
| `resource` _string_ | Plugin Reference Resource |  | Optional: \{\} <br /> |
| `name` _string_ | Plugin Reference Name |  | Optional: \{\} <br /> |




#### Property







_Appears in:_
- [ApiBase](#apibase)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | Property Key |  | Optional: \{\} <br /> |
| `value` _string_ | Property Value |  | Optional: \{\} <br /> |
| `encrypted` _boolean_ | Property Encrypted or not? |  | Optional: \{\} <br /> |
| `dynamic` _boolean_ | Property is dynamic or not? |  | Optional: \{\} <br /> |
| `encryptable` _boolean_ | Property is encryptable or not? |  | Optional: \{\} <br /> |


#### ProtocolVersion

_Underlying type:_ _string_



_Validation:_
- Enum: [HTTP_1_1 HTTP_2]

_Appears in:_
- [HttpClientOptions](#httpclientoptions)



#### Resource







_Appears in:_
- [ApiResourceSpec](#apiresourcespec)
- [ResourceOrRef](#resourceorref)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Is resource enabled or not? | true | Optional: \{\} <br /> |
| `name` _string_ | Resource Name |  | Optional: \{\} <br /> |
| `type` _string_ | Resource Type |  | Optional: \{\} <br /> |
| `configuration` _[GenericStringMap](#genericstringmap)_ | Resource Configuration, arbitrary map of key-values |  | Optional: \{\} <br /> |


#### ResourceOrRef







_Appears in:_
- [ApiBase](#apibase)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `Resource` _[Resource](#resource)_ | Resource |  |  |
| `ref` _[NamespacedName](#namespacedname)_ | Reference to a resource |  |  |


#### ResponseTemplate







_Appears in:_
- [Api](#api)
- [ApiDefinitionV2Spec](#apidefinitionv2spec)
- [V4BaseApi](#v4baseapi)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `status` _integer_ |  |  | Optional: \{\} <br /> |
| `headers` _map[string]string_ |  |  | Optional: \{\} <br /> |
| `body` _string_ |  |  | Optional: \{\} <br /> |
| `propagateErrorKeyToLogs` _boolean_ | Propagate error key to logs |  |  |




#### Status







_Appears in:_
- [ApiDefinitionStatus](#apidefinitionstatus)
- [ApiV4DefinitionStatus](#apiv4definitionstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `organizationId` _string_ | The organization ID, if a management context has been defined to sync with an APIM instance |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID, if a management context has been defined to sync with an APIM instance |  | Optional: \{\} <br /> |
| `id` _string_ | The ID of the API definition in the Gravitee API Management instance (if an API context has been configured). |  | Optional: \{\} <br /> |
| `crossId` _string_ | The Cross ID is used to identify an API that has been promoted from one environment to another. |  |  |
| `processingStatus` _[ProcessingStatus](#processingstatus)_ | The processing status of the API definition. *** DEPRECATED *** |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the API.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `state` _[ApiState](#apistate)_ | The state of the API. Can be either STARTED or STOPPED. |  | Enum: [STARTED STOPPED] <br /> |
| `subscriptions` _integer_ | The number of subscriptions that reference the API |  |  |
| `errors` _[Errors](#errors)_ | When API has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |
| `plans` _object (keys:string, values:string)_ | This field is used to store the list of plans that have been created<br />for the API definition if a management context has been defined<br />to sync the API with an APIM instance |  | Optional: \{\} <br /> |


#### TrustStore







_Appears in:_
- [HttpClientSslOptions](#httpclientssloptions)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[KeyStoreType](#keystoretype)_ | The TrustStore type to use (possible values are PEM, PKCS12, JKS) |  | Enum: [PEM PKCS12 JKS] <br /> |
| `path` _string_ |  |  | Optional: \{\} <br /> |
| `content` _string_ | The base64 encoded trustStore content, if not relying on a path to a file |  | Optional: \{\} <br /> |
| `password` _string_ | TrustStore password (Not applicable for PEM TrustStore) |  | Optional: \{\} <br /> |



## gravitee.io/v1alpha1/catalogmcpserver


Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.


Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.


Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.



#### Auth



Auth is the authentication the platform uses against the upstream MCP server, discriminated
by type with exactly one nested block named after it. New ways of authenticating (a reference
to a vaulted credential, for instance) are added as one more type and one more block, so
existing manifests are never reshaped.



_Appears in:_
- [Connection](#connection)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[AuthType](#authtype)_ |  |  | Enum: [NONE HEADER OAUTH2] <br />Required: \{\} <br /> |
| `header` _[HeaderAuth](#headerauth)_ | Required when type is HEADER. |  | Optional: \{\} <br /> |
| `oauth2` _[OAuth2Auth](#oauth2auth)_ | Required when type is OAUTH2. |  | Optional: \{\} <br /> |


#### AuthType

_Underlying type:_ _string_

AuthType discriminates how the platform authenticates against the upstream server.

_Validation:_
- Enum: [NONE HEADER OAUTH2]

_Appears in:_
- [Auth](#auth)

| Field | Description |
| --- | --- |
| `NONE` |  |
| `HEADER` |  |
| `OAUTH2` |  |


#### Connection



Connection is where the upstream MCP server answers and how the platform authenticates to it.



_Appears in:_
- [CatalogMcpServerSpec](#catalogmcpserverspec)
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `endpoint` _string_ | URL of the upstream MCP server. |  | Format: uri <br />Required: \{\} <br /> |
| `transport` _[Transport](#transport)_ | MCP transport of the upstream server. | HTTP | Enum: [HTTP] <br />Optional: \{\} <br /> |
| `auth` _[Auth](#auth)_ | Authentication used to discover the server's capabilities. Omitted means none. |  | Optional: \{\} <br /> |


#### Discovered



Discovered is what the platform learned from the upstream server at the last sync.
It is read-only and never compared for drift.



_Appears in:_
- [CatalogMcpServerStatus](#catalogmcpserverstatus)
- [Status](#status)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `lastSyncedAt` _string_ | When the platform last discovered the server, as an RFC 3339 date-time. |  | Optional: \{\} <br /> |
| `protocolVersion` _string_ | MCP protocol version negotiated with the server. |  | Optional: \{\} <br /> |
| `serverInfo` _[ServerInfo](#serverinfo)_ |  |  | Optional: \{\} <br /> |
| `tools` _[Tool](#tool) array_ |  |  | Optional: \{\} <br /> |
| `prompts` _[Prompt](#prompt) array_ |  |  | Optional: \{\} <br /> |
| `resources` _[Resource](#resource) array_ |  |  | Optional: \{\} <br /> |


#### HeaderAuth



HeaderAuth is a static header sent on every request to the upstream server.



_Appears in:_
- [Auth](#auth)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name of the header, e.g. Authorization. |  | Required: \{\} <br /> |
| `value` _string_ | Full header value: `Bearer <token>` for a bearer token, `Basic <base64>` for basic<br />credentials, or the raw key for an API-key header. Use templating to read it from a<br />Secret: [[ secret `my-secret/token` ]], with gravitee.io/drift-detection: "false" on the<br />resource: a secret template is refused while drift detection is on. Never returned by the platform. |  | Required: \{\} <br /> |


#### OAuth2Auth



OAuth2Auth are OAuth 2.0 client credentials; the platform fetches a token from tokenUrl
before reaching the upstream server.



_Appears in:_
- [Auth](#auth)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `clientId` _string_ |  |  | Required: \{\} <br /> |
| `clientSecret` _string_ | Client secret, a literal or a templated Secret value. A secret template is refused while drift<br />detection is on: set gravitee.io/drift-detection: "false" to use one. Never returned by the platform. |  | Required: \{\} <br /> |
| `tokenUrl` _string_ | Token endpoint of the authorization server. |  | Format: uri <br />Required: \{\} <br /> |
| `scope` _string_ |  |  | Optional: \{\} <br /> |


#### Prompt



Prompt is a prompt the upstream server exposes, with its catalog identity.



_Appears in:_
- [CatalogMcpServerStatus](#catalogmcpserverstatus)
- [Discovered](#discovered)
- [Status](#status)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  | Optional: \{\} <br /> |
| `entityId` _string_ |  |  | Optional: \{\} <br /> |


#### Resource



Resource is a resource the upstream server exposes, with its catalog identity.



_Appears in:_
- [CatalogMcpServerStatus](#catalogmcpserverstatus)
- [Discovered](#discovered)
- [Status](#status)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `uri` _string_ |  |  | Optional: \{\} <br /> |
| `name` _string_ |  |  | Optional: \{\} <br /> |
| `entityId` _string_ |  |  | Optional: \{\} <br /> |


#### ServerInfo



ServerInfo is what the upstream server says about itself.



_Appears in:_
- [CatalogMcpServerStatus](#catalogmcpserverstatus)
- [Discovered](#discovered)
- [Status](#status)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  | Optional: \{\} <br /> |
| `version` _string_ |  |  | Optional: \{\} <br /> |


#### Status







_Appears in:_
- [CatalogMcpServerStatus](#catalogmcpserverstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the catalog server in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `hrid` _string_ | The human-readable ID the platform addresses this server by, derived from the<br />resource namespace and name. |  | Optional: \{\} <br /> |
| `authPolicyRef` _string_ | What an AuthzPolicy names the server by, derived from entityId, e.g. MCPServer::"github". |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the CatalogMcpServer.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs"<br />* "AutomationAPIManaged" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When the server has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |
| `lastSyncedAt` _string_ | When the platform last discovered the server, as an RFC 3339 date-time. |  | Optional: \{\} <br /> |
| `protocolVersion` _string_ | MCP protocol version negotiated with the server. |  | Optional: \{\} <br /> |
| `serverInfo` _[ServerInfo](#serverinfo)_ |  |  | Optional: \{\} <br /> |
| `tools` _[Tool](#tool) array_ |  |  | Optional: \{\} <br /> |
| `prompts` _[Prompt](#prompt) array_ |  |  | Optional: \{\} <br /> |
| `resources` _[Resource](#resource) array_ |  |  | Optional: \{\} <br /> |


#### Tool



Tool is a tool the upstream server exposes, with its catalog identity and the reference a policy
names it by.



_Appears in:_
- [CatalogMcpServerStatus](#catalogmcpserverstatus)
- [Discovered](#discovered)
- [Status](#status)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  | Optional: \{\} <br /> |
| `entityId` _string_ | Catalog identity of the tool, e.g. mcp-tool.github.create_issue. |  | Optional: \{\} <br /> |
| `authPolicyRef` _string_ | What an AuthzPolicy names the tool by, e.g. MCPTool::"github.create_issue". |  | Optional: \{\} <br /> |


#### Transport

_Underlying type:_ _string_

Transport is the MCP transport of an upstream server.

_Validation:_
- Enum: [HTTP]

_Appears in:_
- [Connection](#connection)

| Field | Description |
| --- | --- |
| `HTTP` | TransportHTTP is the streamable HTTP transport, the only one discovery supports today.<br /> |


#### Type



Type defines the specification of a CatalogMcpServer resource: an upstream MCP server
registered in the AI Catalog. Tools, prompts and resources are discovered by the platform
and reported in the status only.



_Appears in:_
- [CatalogMcpServerSpec](#catalogmcpserverspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `entityId` _string_ | Stable catalog identity of the server: lowercase, dot-separated segments, first segment<br />`mcp-server`. Validated, never repaired, and immutable once the server exists. A policy names<br />the server by status.authPolicyRef, not by this id. |  | MaxLength: 255 <br />Pattern: `^mcp-server\.[a-z0-9_-]+(\.[a-z0-9_-]+)*$` <br />Required: \{\} <br /> |
| `description` _string_ |  |  | Optional: \{\} <br /> |
| `connection` _[Connection](#connection)_ |  |  | Required: \{\} <br /> |



## gravitee.io/v1alpha1/certificate

Package certificate provides primitives to interact with the openapi HTTP API.

Code generated by github.com/oapi-codegen/oapi-codegen/v2 version v2.8.0 DO NOT EDIT.




#### Certificate



Certificate A certificate managed under a domain by the Automation API. The key field is the stable, immutable identity used for idempotent create-or-update.



_Appears in:_
- [AMCertificateSpec](#amcertificatespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `configuration` _[GenericStringMap](#genericstringmap)_ | Configuration Plugin-specific configuration, a free-form object sent to AM as a JSON string. The keystore file field (`jks` or `content`) is a JSON string `\{"name":"...","content":"<base64>"\}`. |  | Optional: \{\} <br /> |
| `domainRef` _[NamespacedName](#namespacedname)_ | DomainRef Domain CRD reference |  | Required: \{\} <br /> |
| `name` _string_ | Name Human-readable name of the certificate. |  | MaxLength: 255 <br />MinLength: 1 <br />Optional: \{\} <br /> |
| `system` _boolean_ | System Whether this is the domain's system certificate. Immutable after creation. When true, only domainRef is required; the certificate is built from the domains.certificates.default.* system settings and the name, type, and configuration fields are ignored.<br />Defaults to false. | false | Optional: \{\} <br /> |
| `type` _string_ | Type Certificate plugin type identifier. Immutable after creation. |  | MinLength: 1 <br />Optional: \{\} <br /> |



## gravitee.io/v1alpha1/context






#### BasicAuth







_Appears in:_
- [Auth](#auth)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `username` _string_ |  |  | Required: \{\} <br /> |
| `password` _string_ |  |  | Required: \{\} <br /> |


#### Status







_Appears in:_
- [AMContextStatus](#amcontextstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the context.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |



## gravitee.io/v1alpha1/dictionary




#### DictionaryType

_Underlying type:_ _string_

DictionaryType is the type of dictionary.
MANUAL is to be updated manually, DYNAMIC is updated and deployed automatically.

_Validation:_
- Enum: [MANUAL DYNAMIC]

_Appears in:_
- [DictionarySpec](#dictionaryspec)
- [Type](#type)

| Field | Description |
| --- | --- |
| `MANUAL` |  |
| `DYNAMIC` |  |


#### DynamicSpec



DynamicSpec defines a dynamic dictionary populated from an external provider on a schedule.



_Appears in:_
- [DictionarySpec](#dictionaryspec)
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `provider` _[Provider](#provider)_ | HTTP provider configuration for fetching dictionary data. |  | Required: \{\} <br /> |
| `trigger` _[Trigger](#trigger)_ | Renewal schedule controlling how often the provider is polled. |  | Required: \{\} <br /> |
| `encryption` _[EncryptionPolicy](#encryptionpolicy)_ | Encryption policy applied to the values the provider fetches. |  | Optional: \{\} <br /> |


#### EncryptableValue



EncryptableValue is the value of a secret dictionary property.



_Appears in:_
- [ManualSpec](#manualspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `value` _string_ | Plaintext value to encrypt on save. APIM never returns it: a read answers with a mask,<br />and sending that mask back keeps the stored value. Making the value plain again is a<br />two-step change: remove the key and apply, then declare it under properties. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### EncryptionPolicy



EncryptionPolicy controls how a DYNAMIC dictionary stores the values it fetches.



_Appears in:_
- [DynamicSpec](#dynamicspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `encryptOnFetch` _boolean_ | Store every fetched value encrypted, from the first fetch. APIM defaults to false,<br />which keeps each key's stored classification. An omitted block is sent as false, so removing<br />it from the manifest turns encryption off.<br />Requires APIM 4.13.2 or later. |  | Optional: \{\} <br /> |


#### ManualSpec



ManualSpec defines a manual dictionary with static key/value properties.



_Appears in:_
- [DictionarySpec](#dictionaryspec)
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `properties` _object (keys:string, values:string)_ | Key/value pairs that constitute the dictionary data. |  | Optional: \{\} <br /> |
| `encryptedProperties` _object (keys:string, values:[EncryptableValue](#encryptablevalue))_ | Secret key/value pairs. Values are sent to APIM as plaintext and stored encrypted.<br />A key APIM holds encrypted must be declared here: declaring it under properties is refused.<br />A key must not appear in both properties and encryptedProperties.<br />Requires APIM 4.13.2 or later; earlier versions ignore this field and store nothing. |  | Optional: \{\} <br /> |


#### Provider



Provider defines the HTTP provider configuration for a DYNAMIC dictionary.



_Appears in:_
- [DynamicSpec](#dynamicspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _string_ | Type of dictionary provider. |  | Enum: [HTTP] <br />Required: \{\} <br /> |
| `url` _string_ | URL of the provider to fetch data from. |  | Required: \{\} <br /> |
| `method` _string_ | HTTP method used to call the provider. |  | Enum: [GET POST PUT PATCH DELETE HEAD OPTIONS TRACE CONNECT] <br />Required: \{\} <br /> |
| `specification` _string_ | JOLT specification to transform the returned payload into dictionary entries. |  | Required: \{\} <br /> |
| `body` _string_ | Optional request payload sent to the provider. |  | Optional: \{\} <br /> |
| `useSystemProxy` _boolean_ | Use the system proxy for outbound requests to the provider. |  | Optional: \{\} <br /> |
| `headers` _[ProviderHeader](#providerheader) array_ | HTTP headers sent with the provider request. |  | Optional: \{\} <br /> |


#### ProviderHeader



ProviderHeader is an HTTP header sent with a provider request.



_Appears in:_
- [Provider](#provider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Header name. |  | Required: \{\} <br /> |
| `value` _string_ | Header value. |  | Required: \{\} <br /> |


#### Status







_Appears in:_
- [DictionaryStatus](#dictionarystatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the Dictionary in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the Dictionary.<br />Known condition types are:<br />* "Accepted" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When dictionary has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |


#### Trigger



Trigger defines the renewal configuration for a DYNAMIC dictionary.



_Appears in:_
- [DynamicSpec](#dynamicspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `rate` _integer_ | Polling interval value (used with Unit to define the schedule). |  | Required: \{\} <br /> |
| `unit` _[TriggerUnit](#triggerunit)_ | Time unit for the polling interval. |  | Enum: [MICROSECONDS MILLISECONDS SECONDS MINUTES HOURS DAYS] <br />Required: \{\} <br /> |


#### TriggerUnit

_Underlying type:_ _string_

TriggerUnit is the time unit for a dictionary trigger schedule.

_Validation:_
- Enum: [MICROSECONDS MILLISECONDS SECONDS MINUTES HOURS DAYS]

_Appears in:_
- [Trigger](#trigger)

| Field | Description |
| --- | --- |
| `MICROSECONDS` |  |
| `MILLISECONDS` |  |
| `SECONDS` |  |
| `MINUTES` |  |
| `HOURS` |  |
| `DAYS` |  |


#### Type



Type defines the specification of a dictionary resource.
Dictionaries can be used in Gravitee EL expressions:
`{#dictionaries['hrid']['property key']}`.



_Appears in:_
- [DictionarySpec](#dictionaryspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Display name of the dictionary. |  | Required: \{\} <br /> |
| `description` _string_ | Detailed description of the dictionary. |  | Optional: \{\} <br /> |
| `deployed` _boolean_ | If true, a MANUAL dictionary is deployed in the gateway and a DYNAMIC dictionary is started.<br />Setting this back to false will stop or undeploy the dictionary. |  | Required: \{\} <br /> |
| `type` _[DictionaryType](#dictionarytype)_ |  |  | Enum: [MANUAL DYNAMIC] <br />Required: \{\} <br /> |
| `manual` _[ManualSpec](#manualspec)_ | Manual dictionary specification. Required when type is MANUAL, forbidden when type is DYNAMIC. |  | Optional: \{\} <br /> |
| `dynamic` _[DynamicSpec](#dynamicspec)_ | Dynamic dictionary specification. Required when type is DYNAMIC, forbidden when type is MANUAL. |  | Optional: \{\} <br /> |



## gravitee.io/v1alpha1/docs

Package docs holds the domain model for the Documentation CRD.



#### PageArea

_Underlying type:_ _string_

PageArea is the area of the portal where a Documentation page is displayed.

_Validation:_
- Enum: [TOP_NAVBAR HOMEPAGE]

_Appears in:_
- [DocumentationSpec](#documentationspec)
- [Type](#type)

| Field | Description |
| --- | --- |
| `TOP_NAVBAR` |  |
| `HOMEPAGE` |  |


#### PageType

_Underlying type:_ _string_

PageType is the type of a Documentation page.

_Validation:_
- Enum: [GRAVITEE_MARKDOWN OPENAPI ASYNCAPI]

_Appears in:_
- [DocumentationSpec](#documentationspec)
- [Type](#type)

| Field | Description |
| --- | --- |
| `GRAVITEE_MARKDOWN` |  |
| `OPENAPI` |  |
| `ASYNCAPI` |  |


#### Status







_Appears in:_
- [DocumentationStatus](#documentationstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the Documentation page in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the Documentation.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When the documentation page has been created regardless of errors, this<br />field is used to persist the error message encountered during admission |  |  |


#### Type



Type defines the specification of a Documentation resource.
A Documentation page is attached to exactly one of a Portal (portalRef) or
an API (apiRef) and is placed at a chosen location in the owning resource's
navigation hierarchy.



_Appears in:_
- [DocumentationSpec](#documentationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Display name of the documentation page. |  | Required: \{\} <br /> |
| `type` _[PageType](#pagetype)_ | The type of the documentation page. |  | Enum: [GRAVITEE_MARKDOWN OPENAPI ASYNCAPI] <br />Required: \{\} <br /> |
| `content` _string_ | The content of the documentation page. |  | Required: \{\} <br /> |
| `location` _string_ | The path in the owning resource's navigation hierarchy where this page<br />should appear. The page is only visible if this matches a path defined<br />in the Portal's or API's navigation. |  | Optional: \{\} <br />Pattern: `^/` <br /> |
| `order` _integer_ | Optional display order of this page relative to its siblings at the same<br />location. |  | Optional: \{\} <br /> |
| `area` _[PageArea](#pagearea)_ | The area of the portal where this page is displayed. Defaults to<br />TOP_NAVBAR when left empty. Setting HOMEPAGE makes this page the portal<br />homepage, replacing any homepage previously defined for that portal. |  | Enum: [TOP_NAVBAR HOMEPAGE] <br />Optional: \{\} <br /> |
| `visibility` _[Visibility](#visibility)_ | Whether this entry is shown to anonymous visitors of the portal.<br />Left unset, APIM resolves it: the entry inherits the visibility of its<br />parent folder, and a root entry defaults to PUBLIC. A PUBLIC entry under<br />a PRIVATE parent is rejected. |  | Enum: [PUBLIC PRIVATE] <br />Optional: \{\} <br /> |
| `portalRef` _[NamespacedName](#namespacedname)_ | Reference to the Portal this documentation page is attached to.<br />Mutually exclusive with apiRef; exactly one of the two must be set. |  | Optional: \{\} <br /> |
| `apiRef` _[NamespacedName](#namespacedname)_ | Reference to the API this documentation page is attached to. Only v4 APIs<br />(ApiV4Definition) are supported by the next-gen portal; the referenced<br />kind defaults to ApiV4Definition when left empty.<br />Mutually exclusive with portalRef; exactly one of the two must be set. |  | Optional: \{\} <br /> |



## gravitee.io/v1alpha1/domain

Package domain provides primitives to interact with the openapi HTTP API.

Code generated by github.com/oapi-codegen/oapi-codegen/v2 version v2.8.0 DO NOT EDIT.




#### AccountSettings



AccountSettings User account settings for the domain: brute-force protection, registration, password reset, remember-me, and MFA challenge behavior.



_Appears in:_
- [AMSecurityDomainSpec](#amsecuritydomainspec)
- [Domain](#domain)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `accountBlockedDuration` _integer_ | AccountBlockedDuration Duration, in seconds, for which the account remains blocked after too many failed login attempts. |  | Optional: \{\} <br /> |
| `autoLoginAfterRegistration` _boolean_ | AutoLoginAfterRegistration Whether the user is automatically logged in after completing registration.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `autoLoginAfterResetPassword` _boolean_ | AutoLoginAfterResetPassword Whether the user is automatically logged in after a password reset.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `completeRegistrationWhenResetPassword` _boolean_ | CompleteRegistrationWhenResetPassword Whether resetting a password also completes a pending registration.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `defaultIdentityProviderForRegistration` _string_ | DefaultIdentityProviderForRegistration Default identity provider for user registration: the key of an identity provider of the domain, or id:<uuid> when the reference was not set by the Automation API. The reference is not checked against existing identity providers: it can name one created after the domain or since deleted, and resolves whenever that identity provider exists. |  | Optional: \{\} <br /> |
| `deletePasswordlessDevicesAfterResetPassword` _boolean_ | DeletePasswordlessDevicesAfterResetPassword Whether passwordless (WebAuthn) devices are deleted when the password is reset.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `dynamicUserRegistration` _boolean_ | DynamicUserRegistration Whether dynamic (self-service) user registration is enabled.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `inherited` _boolean_ | Inherited Whether account settings are inherited from the parent (domain). When true, the other fields are ignored. Has no effect when applied to domains.<br />Defaults to true. |  | Optional: \{\} <br /> |
| `loginAttemptsDetectionEnabled` _boolean_ | LoginAttemptsDetectionEnabled Whether brute-force authentication attempts are detected and blocked.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `loginAttemptsResetTime` _integer_ | LoginAttemptsResetTime Time, in seconds, after which the login attempt counter is reset when the maximum has not been reached. |  | Optional: \{\} <br /> |
| `maxLoginAttempts` _integer_ | MaxLoginAttempts Maximum number of failed login attempts before the account is blocked. |  | Optional: \{\} <br /> |
| `mfaChallengeAttemptsDetectionEnabled` _boolean_ | MfaChallengeAttemptsDetectionEnabled Whether failed MFA challenge attempts are detected and blocked.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `mfaChallengeAttemptsResetTime` _integer_ | MfaChallengeAttemptsResetTime Time, in seconds, after which the MFA challenge attempt counter is reset. |  | Optional: \{\} <br /> |
| `mfaChallengeMaxAttempts` _integer_ | MfaChallengeMaxAttempts Maximum number of failed MFA challenge attempts before the user is blocked. |  | Optional: \{\} <br /> |
| `mfaChallengeSendVerifyAlertEmail` _boolean_ | MfaChallengeSendVerifyAlertEmail Whether to send an alert email after too many failed MFA challenge attempts.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `redirectUriAfterRegistration` _string_ | RedirectUriAfterRegistration URL the user is redirected to after registration. |  | Optional: \{\} <br /> |
| `redirectUriAfterResetPassword` _string_ | RedirectUriAfterResetPassword URL the user is redirected to after a password reset. |  | Optional: \{\} <br /> |
| `rememberMe` _boolean_ | RememberMe Whether users can remain logged in for a fixed duration (remember-me).<br />Defaults to false. |  | Optional: \{\} <br /> |
| `rememberMeDuration` _integer_ | RememberMeDuration Duration, in seconds, for which a remembered session stays valid. |  | Optional: \{\} <br /> |
| `resetPasswordConfirmIdentity` _boolean_ | ResetPasswordConfirmIdentity Whether the user must confirm their identity before resetting a password.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `resetPasswordCustomForm` _boolean_ | ResetPasswordCustomForm Whether a custom form is used for the password-reset step.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `resetPasswordCustomFormFields` _[FormField](#formfield) array_ | ResetPasswordCustomFormFields Custom fields rendered on the password-reset form. |  | Optional: \{\} <br /> |
| `resetPasswordInvalidateTokens` _boolean_ | ResetPasswordInvalidateTokens Whether existing tokens are invalidated when the password is reset.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `sendRecoverAccountEmail` _boolean_ | SendRecoverAccountEmail Whether to send an account-recovery email.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `sendVerifyRegistrationAccountEmail` _boolean_ | SendVerifyRegistrationAccountEmail Whether to send a registration-verification email.<br />Defaults to false. |  | Optional: \{\} <br /> |


#### CIBASettings



CIBASettings Client-Initiated Backchannel Authentication (CIBA) settings for the domain. CIBA lets a relying party initiate end-user authentication from a separate consumption device, without redirecting the user through the browser. Authentication device notifiers are not managed by the Automation API and are not exposed here.



_Appears in:_
- [OidcSettings](#oidcsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `authReqExpiry` _integer_ | AuthReqExpiry Default validity period, in seconds, of the issued auth_req_id.<br />Defaults to 600. |  | Optional: \{\} <br /> |
| `bindingMessageLength` _integer_ | BindingMessageLength Maximum number of characters accepted for the binding_message parameter.<br />Defaults to 256. |  | Optional: \{\} <br /> |
| `enabled` _boolean_ | Enabled Whether Client-Initiated Backchannel Authentication is enabled for the domain.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `tokenReqInterval` _integer_ | TokenReqInterval Minimum delay, in seconds, that a client must wait between two polls of the token endpoint for the same auth_req_id (POLL or PING delivery mode).<br />Defaults to 5. |  | Optional: \{\} <br /> |


#### CertificateSettings



CertificateSettings Domain-level certificate settings.



_Appears in:_
- [AMSecurityDomainSpec](#amsecuritydomainspec)
- [Domain](#domain)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `fallbackCertificate` _string_ | FallbackCertificate Fallback certificate used when a client does not specify one: the key of a certificate of the domain, or id:<uuid> when the reference was not set by the Automation API. The reference is not checked against existing certificates: it can name one created after the domain or since deleted, and resolves whenever that certificate exists. |  | Optional: \{\} <br /> |


#### ClientRegistrationSettings



ClientRegistrationSettings OpenID Connect Dynamic Client Registration configuration for the domain.



_Appears in:_
- [OidcSettings](#oidcsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `allowHttpSchemeRedirectUri` _boolean_ | AllowHttpSchemeRedirectUri Whether the unsecured http scheme is permitted in redirect URIs.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `allowLocalhostRedirectUri` _boolean_ | AllowLocalhostRedirectUri Whether localhost is permitted as a redirect URI host.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `allowRedirectUriParamsExpressionLanguage` _boolean_ | AllowRedirectUriParamsExpressionLanguage Whether expression language is permitted in redirect URI parameters.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `allowWildCardRedirectUri` _boolean_ | AllowWildCardRedirectUri Whether wildcards are permitted in redirect URIs.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `allowedScopes` _string array_ | AllowedScopes Scopes permitted on client registration requests when the allowed list is enabled. |  | Optional: \{\} <br /> |
| `allowedScopesEnabled` _boolean_ | AllowedScopesEnabled Whether registered client scopes are restricted to an allowed list.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `clientTemplateEnabled` _boolean_ | ClientTemplateEnabled Whether a client may be used as a template for dynamic client registration.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `defaultScopes` _string array_ | DefaultScopes Default scopes added to every client registration request. |  | Optional: \{\} <br /> |
| `dynamicClientRegistrationEnabled` _boolean_ | DynamicClientRegistrationEnabled Whether Dynamic Client Registration is enabled for the domain.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `openDynamicClientRegistrationEnabled` _boolean_ | OpenDynamicClientRegistrationEnabled Whether open (unauthenticated) Dynamic Client Registration is enabled for the domain.<br />Defaults to false. |  | Optional: \{\} <br /> |


#### CorsSettings



CorsSettings Cross-Origin Resource Sharing configuration controlling which web origins may call the domain's endpoints from a browser.



_Appears in:_
- [AMSecurityDomainSpec](#amsecuritydomainspec)
- [Domain](#domain)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `allowCredentials` _boolean_ | AllowCredentials Whether the browser may send credentials (cookies, authorization headers) with cross-origin requests.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `allowedHeaders` _string array_ | AllowedHeaders Request headers permitted on cross-origin requests. |  | Optional: \{\} <br /> |
| `allowedMethods` _string array_ | AllowedMethods HTTP methods permitted on cross-origin requests. |  | Optional: \{\} <br /> |
| `allowedOrigins` _string array_ | AllowedOrigins Origins permitted to make cross-origin requests. Use "*" to allow any origin. |  | Optional: \{\} <br /> |
| `enabled` _boolean_ | Enabled Whether CORS handling is enabled for the domain when not inherited.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `inherited` _boolean_ | Inherited Whether CORS settings are inherited from the gateway defaults (gravitee.yml). When null, legacy behaviour applies: enabled=true overrides and enabled=false inherits.<br />Defaults to true. |  | Optional: \{\} <br /> |
| `maxAge` _integer_ | MaxAge How long, in seconds, a browser may cache the result of a preflight request.<br />Defaults to 86400. |  | Optional: \{\} <br /> |


#### CspSettings



CspSettings Content Security Policy configuration for the domain's login and consent pages.



_Appears in:_
- [WebProtectionSettings](#webprotectionsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `directives` _string array_ | Directives CSP directives, one per entry, in the form "directive-name value". A trailing semicolon is optional. Directive names must be valid CSP tokens and must not repeat; values are not interpreted. Directives that take no value, such as "upgrade-insecure-requests", may be supplied on their own. When reportOnly is enabled, a "report-uri" or "report-to" directive is required. |  | Optional: \{\} <br /> |
| `enabled` _boolean_ | Enabled Whether CSP is enabled for the domain when not inherited.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `inherited` _boolean_ | Inherited Whether CSP settings are inherited from the gateway defaults (gravitee.yml). When null, legacy behaviour applies: enabled=true overrides and enabled=false inherits.<br />Defaults to true. |  | Optional: \{\} <br /> |
| `reportOnly` _boolean_ | ReportOnly When true, the policy is delivered as Content-Security-Policy-Report-Only.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `scriptInlineNonce` _boolean_ | ScriptInlineNonce Whether inline scripts are allowed via a per-request nonce.<br />Defaults to true. |  | Optional: \{\} <br /> |


#### Domain



Domain A security domain managed by the Automation API. The key field is the stable, immutable identity used for idempotent create-or-update. Certificates, identity providers, and reporters are not embedded; they are managed via the domain's sub-resource endpoints and referenced here by key.



_Appears in:_
- [AMSecurityDomainSpec](#amsecuritydomainspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `accountSettings` _[AccountSettings](#accountsettings)_ | AccountSettings User account settings for the domain: brute-force protection, registration, password reset, remember-me, and MFA challenge behavior. |  |  |
| `alertEnabled` _boolean_ | AlertEnabled Whether alerting is enabled for the domain.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `certificateSettings` _[CertificateSettings](#certificatesettings)_ | CertificateSettings Domain-level certificate settings. |  |  |
| `corsSettings` _[CorsSettings](#corssettings)_ | CorsSettings Cross-Origin Resource Sharing configuration controlling which web origins may call the domain's endpoints from a browser. |  |  |
| `dataPlaneId` _string_ | DataPlaneId Identifier of the data plane this domain is connected to. Optional at creation and resolved from the environment's data planes when omitted. Immutable afterwards: an apply that names a different one is rejected. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `description` _string_ | Description Human-readable description of the domain. |  | Optional: \{\} <br /> |
| `enabled` _boolean_ | Enabled Whether the domain handles incoming authentication and authorization requests.<br />Defaults to true. | true | Optional: \{\} <br /> |
| `keyRetrievalSettings` _[KeyRetrievalSettings](#keyretrievalsettings)_ | KeyRetrievalSettings Fetch, SSRF and cache limits applied to every trusted domain in the security domain. |  |  |
| `loginSettings` _[LoginSettings](#loginsettings)_ | LoginSettings Configuration of the domain's login flow and the features offered on the sign-in page. |  |  |
| `master` _boolean_ | Master Whether this is the master domain of its environment. A master domain may perform cross-domain token introspection.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `name` _string_ | Name Human-readable name of the domain. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `oidc` _[OidcSettings](#oidcsettings)_ | Oidc OpenID Connect settings for the domain. CIMD (client identity metadata document) settings are not exposed by the Automation API and are reset on update. |  |  |
| `passwordSettings` _[PasswordSettings](#passwordsettings)_ | PasswordSettings Password policy applied to users of the domain: complexity requirements, expiry, and history. |  |  |
| `path` _string_ | Path Context path the domain is served under, relative to the gateway. Must start with a slash. |  | MaxLength: 255 <br />MinLength: 1 <br />Pattern: `^/.*` <br />Required: \{\} <br /> |
| `saml` _[SamlSettings](#samlsettings)_ | Saml Settings for the domain acting as a SAML 2.0 identity provider (IdP). |  |  |
| `scim` _[SCIMSettings](#scimsettings)_ | Scim Configuration of the domain's SCIM 2.0 provisioning endpoints. |  |  |
| `secretExpirationSettings` _[SecretExpirationSettings](#secretexpirationsettings)_ | SecretExpirationSettings Controls whether client secrets in the domain expire and after how long. |  |  |
| `selfServiceAccountManagementSettings` _[SelfServiceAccountManagementSettings](#selfserviceaccountmanagementsettings)_ | SelfServiceAccountManagementSettings Controls whether end users can manage their own account (for example, reset their password) and the rules that apply. |  |  |
| `tags` _string array_ | Tags Sharding tags that control which gateways deploy this domain. |  | Optional: \{\} <br /> |
| `tokenExchangeSettings` _[TokenExchangeSettings](#tokenexchangesettings)_ | TokenExchangeSettings OAuth 2.0 Token Exchange (RFC 8693) configuration for the domain, covering impersonation and delegation. |  |  |
| `uma` _[UMASettings](#umasettings)_ | Uma Configuration of the domain's User-Managed Access (UMA 2.0) authorization features. |  |  |
| `vhostMode` _boolean_ | VhostMode Whether the domain is exposed through its virtual hosts rather than the default context path. When true, vhosts must be supplied.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `vhosts` _[VirtualHost](#virtualhost) array_ | Vhosts Virtual hosts the domain is exposed on, overriding the default context path. |  | Optional: \{\} <br /> |
| `webAuthnSettings` _[WebAuthnSettings](#webauthnsettings)_ | WebAuthnSettings WebAuthn (FIDO2) relying-party configuration governing passwordless and multi-factor authentication for the domain. |  |  |
| `webProtectionSettings` _[WebProtectionSettings](#webprotectionsettings)_ | WebProtectionSettings HTTP security headers applied to the domain's login and consent pages. |  |  |


#### FormField



FormField A single field shown on a user-facing form, such as registration.



_Appears in:_
- [AccountSettings](#accountsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | Key Identifier of the field, mapped to a user attribute. |  | Optional: \{\} <br /> |
| `label` _string_ | Label Label displayed for the field. |  | Optional: \{\} <br /> |
| `type` _string_ | Type Input type of the field. |  | Optional: \{\} <br /> |


#### IdJagSettings



IdJagSettings ID-JAG issuance behavior of token exchange.



_Appears in:_
- [TokenExchangeSettings](#tokenexchangesettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `laxValidation` _boolean_ | LaxValidation Lax validation: also accept an access token as the subject token. By default only an ID token is accepted. The access token must be issued to the requesting client or, when an MCP server requests, have that MCP server as audience.<br />Defaults to false. |  | Optional: \{\} <br /> |


#### KeyRetrievalSettings



KeyRetrievalSettings Fetch, SSRF and cache limits applied to every trusted domain in the security domain.



_Appears in:_
- [AMSecurityDomainSpec](#amsecuritydomainspec)
- [Domain](#domain)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `allowPrivateIpAddress` _boolean_ | AllowPrivateIpAddress Whether key material can be fetched from private IP addresses.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `allowUnsecuredHttpUri` _boolean_ | AllowUnsecuredHttpUri Whether key material can be fetched over unsecured HTTP URIs.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `cacheMaxEntries` _integer_ | CacheMaxEntries Maximum number of key material entries retained in the cache.<br />Defaults to 50. |  | Optional: \{\} <br /> |
| `cacheTtlSeconds` _integer_ | CacheTtlSeconds Time-to-live, in seconds, for cached key material.<br />Defaults to 300. |  | Optional: \{\} <br /> |
| `fetchTimeoutMs` _integer_ | FetchTimeoutMs Timeout, in milliseconds, for fetching key material.<br />Defaults to 5000. |  | Optional: \{\} <br /> |
| `maxResponseSizeKb` _integer_ | MaxResponseSizeKb Maximum key material response size, in kilobytes.<br />Defaults to 32. |  | Optional: \{\} <br /> |


#### LoginSettings



LoginSettings Configuration of the domain's login flow and the features offered on the sign-in page.



_Appears in:_
- [AMSecurityDomainSpec](#amsecuritydomainspec)
- [Domain](#domain)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `certificateBasedAuthEnabled` _boolean_ | CertificateBasedAuthEnabled Whether certificate-based authentication is offered.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `certificateBasedAuthUrl` _string_ | CertificateBasedAuthUrl URL used for certificate-based authentication. |  | Optional: \{\} <br /> |
| `forgotPasswordEnabled` _boolean_ | ForgotPasswordEnabled Whether users can initiate a forgot-password flow from the login page.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `hideForm` _boolean_ | HideForm Whether the login form is hidden (for example when only social or identifier-first login is offered).<br />Defaults to false. |  | Optional: \{\} <br /> |
| `identifierFirstEnabled` _boolean_ | IdentifierFirstEnabled Whether identifier-first login is enabled, prompting for the username before the password.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `inherited` _boolean_ | Inherited Whether these login settings are inherited from a parent scope rather than defined here. When true, the other fields are ignored.<br />Defaults to true. |  | Optional: \{\} <br /> |
| `magicLinkAuthEnabled` _boolean_ | MagicLinkAuthEnabled Whether magic-link authentication is offered.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `passwordlessDeviceNamingEnabled` _boolean_ | PasswordlessDeviceNamingEnabled Whether users can name their passwordless devices.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `passwordlessEnabled` _boolean_ | PasswordlessEnabled Whether passwordless (WebAuthn) authentication is offered.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `passwordlessEnforcePasswordEnabled` _boolean_ | PasswordlessEnforcePasswordEnabled Whether a password is still required alongside passwordless authentication.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `passwordlessEnforcePasswordMaxAge` _integer_ | PasswordlessEnforcePasswordMaxAge Period, in seconds, after which the user's credentials must be re-entered to keep using passwordless authentication. |  | Optional: \{\} <br /> |
| `passwordlessRememberDeviceEnabled` _boolean_ | PasswordlessRememberDeviceEnabled Whether a passwordless device can be remembered to skip future challenges.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `registerEnabled` _boolean_ | RegisterEnabled Whether users can self-register from the login page.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `rememberMeEnabled` _boolean_ | RememberMeEnabled Whether the login page offers a remember-me option.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `resetPasswordOnExpiration` _boolean_ | ResetPasswordOnExpiration Whether the user is forced to reset their password once it expires. |  | Optional: \{\} <br /> |


#### OidcSettings



OidcSettings OpenID Connect settings for the domain. CIMD (client identity metadata document) settings are not exposed by the Automation API and are reset on update.



_Appears in:_
- [AMSecurityDomainSpec](#amsecuritydomainspec)
- [Domain](#domain)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cibaSettings` _[CIBASettings](#cibasettings)_ | CibaSettings Client-Initiated Backchannel Authentication (CIBA) settings for the domain. CIBA lets a relying party initiate end-user authentication from a separate consumption device, without redirecting the user through the browser. Authentication device notifiers are not managed by the Automation API and are not exposed here. |  |  |
| `clientRegistrationSettings` _[ClientRegistrationSettings](#clientregistrationsettings)_ | ClientRegistrationSettings OpenID Connect Dynamic Client Registration configuration for the domain. |  |  |
| `postLogoutRedirectUris` _string array_ | PostLogoutRedirectUris URLs the user may be redirected to after sign-out (post_logout_redirect_uri). |  | Optional: \{\} <br /> |
| `redirectUriStrictMatching` _boolean_ | RedirectUriStrictMatching Whether redirect_uri and post_logout_redirect_uri values are matched strictly during OpenID Connect flows.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `requestUris` _string array_ | RequestUris Allowed request_uri values for passing OpenID Connect request objects by reference. |  | Optional: \{\} <br /> |
| `securityProfileSettings` _[SecurityProfileSettings](#securityprofilesettings)_ | SecurityProfileSettings Financial-grade API (FAPI) security profile configuration for the domain. |  |  |
| `workloadIdentitySettings` _[SpiffeDomainSettings](#spiffedomainsettings)_ | WorkloadIdentitySettings Workload identity (SPIFFE) settings for the domain. |  |  |


#### PasswordSettings



PasswordSettings Password policy applied to users of the domain: complexity requirements, expiry, and history.



_Appears in:_
- [AMSecurityDomainSpec](#amsecuritydomainspec)
- [Domain](#domain)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `excludePasswordsInDictionary` _boolean_ | ExcludePasswordsInDictionary Whether passwords found in a common-password dictionary are rejected. |  | Optional: \{\} <br /> |
| `excludeUserProfileInfoInPassword` _boolean_ | ExcludeUserProfileInfoInPassword Whether passwords containing the user's profile information are rejected. |  | Optional: \{\} <br /> |
| `expiryDuration` _integer_ | ExpiryDuration Number of days after which a password expires and must be changed. |  | Optional: \{\} <br /> |
| `includeNumbers` _boolean_ | IncludeNumbers Whether a password must contain at least one number. |  | Optional: \{\} <br /> |
| `includeSpecialCharacters` _boolean_ | IncludeSpecialCharacters Whether a password must contain at least one special character. |  | Optional: \{\} <br /> |
| `inherited` _boolean_ | Inherited Whether these password settings are inherited from a parent scope rather than defined here. When true, the other fields are ignored.<br />Defaults to true. |  | Optional: \{\} <br /> |
| `lettersInMixedCase` _boolean_ | LettersInMixedCase Whether a password must contain both uppercase and lowercase letters. |  | Optional: \{\} <br /> |
| `maxConsecutiveLetters` _integer_ | MaxConsecutiveLetters Maximum number of identical consecutive characters allowed in a password. |  | Optional: \{\} <br /> |
| `maxLength` _integer_ | MaxLength Maximum number of characters a password may contain.<br />Defaults to 128. |  | Optional: \{\} <br /> |
| `minLength` _integer_ | MinLength Minimum number of characters a password must contain.<br />Defaults to 8. |  | Optional: \{\} <br /> |
| `oldPasswords` _integer_ | OldPasswords Number of previous passwords retained in history and barred from reuse. |  | Optional: \{\} <br /> |
| `passwordHistoryEnabled` _boolean_ | PasswordHistoryEnabled Whether password history is enforced to prevent reuse of recent passwords.<br />Defaults to false. |  | Optional: \{\} <br /> |


#### ResetPasswordSettings



ResetPasswordSettings Rules applied to a self-service password reset.



_Appears in:_
- [SelfServiceAccountManagementSettings](#selfserviceaccountmanagementsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `oldPasswordRequired` _boolean_ | OldPasswordRequired Whether the user must supply their current password to set a new one.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `tokenAge` _integer_ | TokenAge Lifetime, in seconds, of the password-reset token. |  | Optional: \{\} <br /> |


#### SCIMSettings



SCIMSettings Configuration of the domain's SCIM 2.0 provisioning endpoints.



_Appears in:_
- [AMSecurityDomainSpec](#amsecuritydomainspec)
- [Domain](#domain)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled Whether the SCIM provisioning API is enabled for the domain.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `idpSelectionEnabled` _boolean_ | IdpSelectionEnabled Whether an identity provider is selected for SCIM-provisioned users using a selection rule.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `idpSelectionRule` _string_ | IdpSelectionRule Expression that selects the identity provider for a SCIM-provisioned user. |  | Optional: \{\} <br /> |


#### SamlSettings



SamlSettings Settings for the domain acting as a SAML 2.0 identity provider (IdP).



_Appears in:_
- [AMSecurityDomainSpec](#amsecuritydomainspec)
- [Domain](#domain)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `certificate` _string_ | Certificate Certificate signing SAML responses: the key of a certificate of the domain, or id:<uuid> when the reference was not set by the Automation API. The reference is not checked against existing certificates: it can name one created after the domain or since deleted, and resolves whenever that certificate exists. |  | Optional: \{\} <br /> |
| `enabled` _boolean_ | Enabled Whether the domain exposes the SAML 2.0 IdP protocol.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `entityId` _string_ | EntityId URL or URN that uniquely identifies this IdP (the SAML entity ID). |  | Optional: \{\} <br /> |


#### SecretExpirationSettings



SecretExpirationSettings Controls whether client secrets in the domain expire and after how long.



_Appears in:_
- [AMSecurityDomainSpec](#amsecuritydomainspec)
- [Domain](#domain)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled Whether client-secret expiration is enabled. |  | Optional: \{\} <br /> |
| `expiryTimeSeconds` _integer_ | ExpiryTimeSeconds Lifetime, in seconds, of a client secret before it expires. |  | Optional: \{\} <br /> |


#### SecurityProfileSettings



SecurityProfileSettings Financial-grade API (FAPI) security profile configuration for the domain.



_Appears in:_
- [OidcSettings](#oidcsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enableFapiBrazil` _boolean_ | EnableFapiBrazil Whether the Open Banking Brasil Financial-grade API security profile (version 1.0) is applied.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `enablePlainFapi` _boolean_ | EnablePlainFapi Whether the standard Financial-grade API security profile (version 1.0) is applied.<br />Defaults to false. |  | Optional: \{\} <br /> |


#### SelfServiceAccountManagementSettings



SelfServiceAccountManagementSettings Controls whether end users can manage their own account (for example, reset their password) and the rules that apply.



_Appears in:_
- [AMSecurityDomainSpec](#amsecuritydomainspec)
- [Domain](#domain)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled Whether self-service account management is enabled for end users.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `resetPassword` _[ResetPasswordSettings](#resetpasswordsettings)_ | ResetPassword Rules applied to a self-service password reset. |  |  |


#### SpiffeDomainSettings



SpiffeDomainSettings Workload identity (SPIFFE) settings for the domain.



_Appears in:_
- [OidcSettings](#oidcsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `allowPrivateIpAddress` _boolean_ | AllowPrivateIpAddress Deprecated: moved to keyRetrievalSettings.allowPrivateIpAddress.<br />Deprecated: this property has been marked as deprecated upstream, but no `x-deprecated-reason` was set |  | Optional: \{\} <br /> |
| `allowUnsecuredHttpUri` _boolean_ | AllowUnsecuredHttpUri Deprecated: moved to keyRetrievalSettings.allowUnsecuredHttpUri.<br />Deprecated: this property has been marked as deprecated upstream, but no `x-deprecated-reason` was set |  | Optional: \{\} <br /> |
| `cacheMaxEntries` _integer_ | CacheMaxEntries Deprecated: moved to keyRetrievalSettings.cacheMaxEntries.<br />Deprecated: this property has been marked as deprecated upstream, but no `x-deprecated-reason` was set |  | Optional: \{\} <br /> |
| `cacheTtlSeconds` _integer_ | CacheTtlSeconds Deprecated: moved to keyRetrievalSettings.cacheTtlSeconds.<br />Deprecated: this property has been marked as deprecated upstream, but no `x-deprecated-reason` was set |  | Optional: \{\} <br /> |
| `clockSkewSeconds` _integer_ | ClockSkewSeconds Allowed clock skew, in seconds, when validating JWT temporal claims.<br />Defaults to 30. |  | Optional: \{\} <br /> |
| `defaultAllowedAlgorithms` _string array_ | DefaultAllowedAlgorithms Default allowlist of signature algorithms accepted for SPIFFE JWT validation.<br />Defaults to ["RS256","RS384","RS512","ES256","ES384","ES512","EdDSA"]. |  | Optional: \{\} <br /> |
| `enabled` _boolean_ | Enabled Whether SPIFFE workload identity support is enabled for the domain.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `fetchTimeoutMs` _integer_ | FetchTimeoutMs Deprecated: moved to keyRetrievalSettings.fetchTimeoutMs.<br />Deprecated: this property has been marked as deprecated upstream, but no `x-deprecated-reason` was set |  | Optional: \{\} <br /> |
| `maxJwtLifetimeSeconds` _integer_ | MaxJwtLifetimeSeconds Maximum accepted JWT lifetime, in seconds, computed as exp minus iat.<br />Defaults to 300. |  | Optional: \{\} <br /> |
| `maxResponseSizeKb` _integer_ | MaxResponseSizeKb Deprecated: moved to keyRetrievalSettings.maxResponseSizeKb.<br />Deprecated: this property has been marked as deprecated upstream, but no `x-deprecated-reason` was set |  | Optional: \{\} <br /> |


#### TokenExchangeOAuthSettings



TokenExchangeOAuthSettings OAuth-specific token-exchange behavior, such as how scopes are handled, with optional inheritance from domain defaults.



_Appears in:_
- [TokenExchangeSettings](#tokenexchangesettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `inherited` _boolean_ | Inherited Whether these settings are inherited from the domain defaults rather than defined here.<br />Defaults to true. |  | Optional: \{\} <br /> |
| `scopeHandling` _string_ | ScopeHandling How scopes are handled when issuing the exchanged token. DOWNSCOPING restricts the issued token to a subset of the original scopes.<br />Defaults to downscoping. |  | Enum: [downscoping permissive] <br />Optional: \{\} <br /> |


#### TokenExchangeSettings



TokenExchangeSettings OAuth 2.0 Token Exchange (RFC 8693) configuration for the domain, covering impersonation and delegation.



_Appears in:_
- [AMSecurityDomainSpec](#amsecuritydomainspec)
- [Domain](#domain)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `allowDelegation` _boolean_ | AllowDelegation Whether delegation is allowed, where an actor acts on behalf of the subject and an "act" claim is added to the issued token. At least one of allowImpersonation or allowDelegation must be enabled.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `allowImpersonation` _boolean_ | AllowImpersonation Whether impersonation is allowed, where the issued token represents the subject directly. At least one of allowImpersonation or allowDelegation must be enabled.<br />Defaults to true. |  | Optional: \{\} <br /> |
| `allowedActorTokenTypes` _string array_ | AllowedActorTokenTypes Token types accepted as the actor token when delegating. |  | Optional: \{\} <br /> |
| `allowedRequestedTokenTypes` _string array_ | AllowedRequestedTokenTypes Token types that may be requested as the result of an exchange. |  | Optional: \{\} <br /> |
| `allowedSubjectTokenTypes` _string array_ | AllowedSubjectTokenTypes Token types accepted as the subject token in an exchange. |  | Optional: \{\} <br /> |
| `enabled` _boolean_ | Enabled Whether token exchange is enabled for the domain.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `idJagSettings` _[IdJagSettings](#idjagsettings)_ | IdJagSettings ID-JAG issuance behavior of token exchange. |  |  |
| `maxDelegationDepth` _integer_ | MaxDelegationDepth Maximum depth of the delegation chain (nested "act" claims). Range 1–100.<br />Defaults to 25. |  | Maximum: 100 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `tokenExchangeOAuthSettings` _[TokenExchangeOAuthSettings](#tokenexchangeoauthsettings)_ | TokenExchangeOAuthSettings OAuth-specific token-exchange behavior, such as how scopes are handled, with optional inheritance from domain defaults. |  |  |
| `trustedIssuers` _[TrustedIssuer](#trustedissuer) array_ | TrustedIssuers Deprecated: use the trusted-domains API instead. External issuers whose JWTs may be accepted as subject or actor tokens. A projection over the security domain's token-exchange trusted domains; a write replaces the list, so an omitted issuer is no longer trusted.<br />Deprecated: this property has been marked as deprecated upstream, but no `x-deprecated-reason` was set |  | Optional: \{\} <br /> |


#### TrustedIssuer



TrustedIssuer An external token issuer whose JWTs are accepted as subject or actor tokens during token exchange, validated with the configured key material.

Deprecated: this type has been marked as deprecated upstream, but no `x-deprecated-reason` was set



_Appears in:_
- [TokenExchangeSettings](#tokenexchangesettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `certificate` _string_ | Certificate PEM-encoded X.509 certificate. Required when keyResolutionMethod is PEM. |  | Optional: \{\} <br /> |
| `issuer` _string_ | Issuer Expected value of the "iss" claim in the external JWT. |  | Optional: \{\} <br /> |
| `jwksUri` _string_ | JwksUri JWKS endpoint URL. Required when keyResolutionMethod is JWKS_URL. |  | Optional: \{\} <br /> |
| `keyResolutionMethod` _string_ | KeyResolutionMethod How the issuer's signing key is resolved. JWKS_URL fetches keys from a JWKS endpoint; PEM uses an inline X.509 certificate. |  | Enum: [jwks_url pem] <br />Optional: \{\} <br /> |
| `scopeMappings` _object (keys:string, values:string)_ | ScopeMappings One-to-one mapping from external scope to domain scope. Unmapped issuer scopes are dropped (fail-closed). |  | Optional: \{\} <br /> |
| `userBindingCriteria` _[UserBindingCriterion](#userbindingcriterion) array_ | UserBindingCriteria Criteria used to locate a domain user when user binding is enabled. All criteria are combined with AND. |  | Optional: \{\} <br /> |
| `userBindingEnabled` _boolean_ | UserBindingEnabled Whether the external JWT subject is resolved to a single domain user using the user binding criteria. When false, a virtual user is built from the token claims only.<br />Defaults to false. |  | Optional: \{\} <br /> |


#### UMASettings



UMASettings Configuration of the domain's User-Managed Access (UMA 2.0) authorization features.



_Appears in:_
- [AMSecurityDomainSpec](#amsecuritydomainspec)
- [Domain](#domain)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled Whether User-Managed Access is enabled for the domain.<br />Defaults to false. |  | Optional: \{\} <br /> |


#### UserBindingCriterion



UserBindingCriterion A single rule that matches a domain user attribute against a value derived from the external token claims.



_Appears in:_
- [TrustedIssuer](#trustedissuer)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `attribute` _string_ | Attribute Domain user attribute used for the lookup. Must match a field supported by the user repository search. |  | Optional: \{\} <br /> |
| `expression` _string_ | Expression Expression evaluated against the validated token claims (variable "token") to produce the value to match. |  | Optional: \{\} <br /> |


#### VirtualHost



VirtualHost A host and path the domain is exposed on. The host and path combination must be unique across all domains.



_Appears in:_
- [AMSecurityDomainSpec](#amsecuritydomainspec)
- [Domain](#domain)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `host` _string_ | Host Hostname the domain is served on. |  | Optional: \{\} <br /> |
| `overrideEntrypoint` _boolean_ | OverrideEntrypoint Whether this virtual host overrides the organization entry point.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `path` _string_ | Path Context path the domain is served under on this host. |  | Optional: \{\} <br /> |


#### WebAuthnSettings



WebAuthnSettings WebAuthn (FIDO2) relying-party configuration governing passwordless and multi-factor authentication for the domain.



_Appears in:_
- [AMSecurityDomainSpec](#amsecuritydomainspec)
- [Domain](#domain)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `attestationConveyancePreference` _string_ | AttestationConveyancePreference Relying-party preference for attestation conveyance during credential creation. NONE requests no attestation, INDIRECT allows anonymized attestation, and DIRECT requests the authenticator's attestation statement.<br />Defaults to none. |  | Enum: [none indirect direct] <br />Optional: \{\} <br /> |
| `authenticatorAttachment` _string_ | AuthenticatorAttachment Preferred authenticator attachment. PLATFORM selects authenticators bound to the device (such as a fingerprint reader); CROSS_PLATFORM selects roaming authenticators (such as a security key). |  | Enum: [cross_platform platform] <br />Optional: \{\} <br /> |
| `certificates` _object (keys:string, values:string)_ | Certificates Trusted device-attestation X.509 certificates, keyed by name. |  | Optional: \{\} <br /> |
| `enforceAuthenticatorIntegrity` _boolean_ | EnforceAuthenticatorIntegrity Whether to periodically re-verify that registered authenticators remain valid against the FIDO2 Metadata Service.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `enforceAuthenticatorIntegrityMaxAge` _integer_ | EnforceAuthenticatorIntegrityMaxAge Maximum elapsed time, in seconds, since an authenticator was last verified before it is re-checked on the next passwordless login. |  | Optional: \{\} <br /> |
| `forceRegistration` _boolean_ | ForceRegistration Whether to reject registration of a credential already registered to a different user.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `origin` _string_ | Origin Relying-party origin; must match the browser's window.location.origin during registration and authentication ceremonies. |  | Optional: \{\} <br /> |
| `relyingPartyId` _string_ | RelyingPartyId Relying-party identifier: a domain string that scopes credentials to this entity. A credential can only be used with the relying party it was registered against. |  | Optional: \{\} <br /> |
| `relyingPartyName` _string_ | RelyingPartyName Human-readable relying-party name shown to users during ceremonies. |  | Optional: \{\} <br /> |
| `requireResidentKey` _boolean_ | RequireResidentKey Whether the authenticator must create a client-side resident (discoverable) credential.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `userVerification` _string_ | UserVerification Relying-party requirement regarding user verification during a ceremony. REQUIRED enforces verification, PREFERRED requests it when available, and DISCOURAGED avoids it.<br />Defaults to preferred. |  | Enum: [required preferred discouraged] <br />Optional: \{\} <br /> |


#### WebProtectionSettings



WebProtectionSettings HTTP security headers applied to the domain's login and consent pages.



_Appears in:_
- [AMSecurityDomainSpec](#amsecuritydomainspec)
- [Domain](#domain)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `csp` _[CspSettings](#cspsettings)_ | Csp Content Security Policy configuration for the domain's login and consent pages. |  |  |
| `xframe` _[XFrameSettings](#xframesettings)_ | Xframe Controls whether the domain's pages may be embedded in frames on other origins. |  |  |
| `xss` _[XssProtectionSettings](#xssprotectionsettings)_ | Xss Controls the legacy X-XSS-Protection response header. |  |  |


#### XFrameSettings



XFrameSettings Controls whether the domain's pages may be embedded in frames on other origins.



_Appears in:_
- [WebProtectionSettings](#webprotectionsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `action` _string_ | Action X-Frame-Options action. Omit to leave the header out. |  | Enum: [DENY SAMEORIGIN] <br />Optional: \{\} <br /> |
| `enabled` _boolean_ | Enabled Whether X-Frame-Options is enabled for the domain when not inherited.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `inherited` _boolean_ | Inherited Whether X-Frame-Options settings are inherited from the gateway defaults (gravitee.yml). When null, legacy behaviour applies: enabled=true overrides and enabled=false inherits.<br />Defaults to true. |  | Optional: \{\} <br /> |


#### XssProtectionSettings



XssProtectionSettings Controls the legacy X-XSS-Protection response header.



_Appears in:_
- [WebProtectionSettings](#webprotectionsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `action` _string_ | Action Value of the X-XSS-Protection header. |  | Optional: \{\} <br /> |
| `enabled` _boolean_ | Enabled Whether X-XSS-Protection is enabled for the domain when not inherited.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `inherited` _boolean_ | Inherited Whether X-XSS-Protection settings are inherited from the gateway defaults (gravitee.yml). When null, legacy behaviour applies: enabled=true overrides and enabled=false inherits.<br />Defaults to true. |  | Optional: \{\} <br /> |



## gravitee.io/v1alpha1/gateway




#### Autoscaling







_Appears in:_
- [KubernetesConfig](#kubernetesconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Use this field to enable HorizontalPodAutoscaler reconciliation for the Gateway. | false | Optional: \{\} <br /> |
| `minReplicas` _integer_ | The minimum number of replicas when autoscaling is enabled. | 1 | Minimum: 1 <br />Optional: \{\} <br /> |
| `maxReplicas` _integer_ | The maximum number of replicas when autoscaling is enabled. | 10 | Minimum: 1 <br />Optional: \{\} <br /> |
| `metrics` _[MetricSpec](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#metricspec-v2-autoscaling) array_ | The metrics used by the HorizontalPodAutoscaler to determine the desired replica count.<br />If empty and autoscaling is enabled, the operator will use a default CPU utilization metric<br />targeting 80% average utilization. |  | Optional: \{\} <br /> |
| `behavior` _[HorizontalPodAutoscalerBehavior](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#horizontalpodautoscalerbehavior-v2-autoscaling)_ | Behavior configures scaling behavior for the HorizontalPodAutoscaler. |  | Optional: \{\} <br /> |


#### Deployment







_Appears in:_
- [KubernetesConfig](#kubernetesconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `labels` _object (keys:string, values:string)_ |  |  | Optional: \{\} <br /> |
| `annotations` _object (keys:string, values:string)_ |  |  | Optional: \{\} <br /> |
| `replicas` _integer_ |  | 1 | Optional: \{\} <br /> |
| `strategy` _[DeploymentStrategy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#deploymentstrategy-v1-apps)_ |  |  | Optional: \{\} <br /> |
| `template` _[PodTemplateSpec](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#podtemplatespec-v1-core)_ | The template.spec field uses the standard Kubernetes Pod template specification,<br />and its contents will be merged using a<br />[strategic merge patch](https://kubernetes.io/docs/tasks/manage-kubernetes-objects/update-api-object-kubectl-patch/)<br />with Gravitee's default deployment configuration. |  | Optional: \{\} <br /> |






#### GatewayClassParameters



The GatewayClassParameters custom resource is
the Gravitee.io extension point that allows you to configure
our implementation of the [Kubernetes Gateway API](https://gateway-api.sigs.k8s.io/).
It defines a set of configuration options to control how
Gravitee Gateways are deployed and behave when managed via the Gateway API,
including licensing, Kafka support, and Kubernetes-specific deployment settings.



_Appears in:_
- [GatewayClassParametersSpec](#gatewayclassparametersspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `gravitee` _[GraviteeConfig](#graviteeconfig)_ | The gravitee section controls Gravitee specific features<br />and allows you to configure and customize our implementation<br />of the Kubernetes Gateway API. |  | Optional: \{\} <br /> |
| `kubernetes` _[KubernetesConfig](#kubernetesconfig)_ | The kubernetes section of the GatewayClassParameters<br />spec lets you customize core Kubernetes resources<br />that are part of your Gateway deployments. |  | Optional: \{\} <br /> |


#### GraviteeConfig







_Appears in:_
- [GatewayClassParameters](#gatewayclassparameters)
- [GatewayClassParametersSpec](#gatewayclassparametersspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `licenseRef` _[SecretObjectReference](https://gateway-api.sigs.k8s.io/reference/spec/#secretobjectreference)_ | A reference to a Kubernetes Secret that contains your Gravitee license key.<br />This license is required to unlock advanced capabilities like Kafka protocol support. |  | Optional: \{\} <br /> |
| `kafka` _[GraviteeKafkaConfig](#graviteekafkaconfig)_ | Use this field to enable Kafka support in the Gateway. | \{ enabled:false \} | Optional: \{\} <br /> |
| `websocket` _[GraviteeWebSocketConfig](#graviteewebsocketconfig)_ | Use this field to control WebSocket support on the Gateway.<br />When enabled (default), the gateway accepts WebSocket upgrade requests<br />and proxies them to backends with appProtocol kubernetes.io/ws. | \{ enabled:true \} | Optional: \{\} <br /> |
| `yaml` _[GenericStringMap](#genericstringmap)_ | Use this field to provide custom gateway configuration,<br />giving you control over additional configuration blocks<br />available in the gateway<br />[settings](https://documentation.gravitee.io/apim/configure-apim/apim-components/gravitee-gateway). |  | Optional: \{\} <br /> |


#### GraviteeKafkaConfig







_Appears in:_
- [GraviteeConfig](#graviteeconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ |  | true | Optional: \{\} <br /> |
| `routingHostMode` _[GraviteeKafkaRoutingHostModeConfig](#graviteekafkaroutinghostmodeconfig)_ |  | \{  \} | Optional: \{\} <br /> |


#### GraviteeKafkaRoutingHostModeConfig







_Appears in:_
- [GraviteeKafkaConfig](#graviteekafkaconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `brokerDomainPattern` _string_ |  | broker-\{brokerId\}-\{apiHost\} | Optional: \{\} <br /> |
| `bootstrapDomainPattern` _string_ | You can find details about these configurations options in our<br />[documentation](https://documentation.gravitee.io/apim/kafka-gateway/configure-the-kafka-gateway-and-client). | \{apiHost\} | Optional: \{\} <br /> |


#### GraviteeWebSocketConfig







_Appears in:_
- [GraviteeConfig](#graviteeconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ |  | true | Optional: \{\} <br /> |


#### KubernetesConfig







_Appears in:_
- [GatewayClassParameters](#gatewayclassparameters)
- [GatewayClassParametersSpec](#gatewayclassparametersspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `deployment` _[Deployment](#deployment)_ | Use this field to modify pod labels and annotations,<br />adjust the number of replicas to control scaling,<br />specify update strategies for rolling updates,<br />and override the pod template to customize container specs,<br />security settings, or environment variables. |  | Optional: \{\} <br /> |
| `autoscaling` _[Autoscaling](#autoscaling)_ | Use this field to configure Kubernetes HorizontalPodAutoscaler for the Gateway.<br />When enabled, the operator will reconcile an HPA for the Gateway and should not<br />force `deployment.replicas`. |  | Optional: \{\} <br /> |
| `podDisruptionBudget` _[PodDisruptionBudget](#poddisruptionbudget)_ | Use this field to configure a PodDisruptionBudget for the Gateway.<br />When enabled, the operator will reconcile a PDB for the Gateway and will<br />set the selector to match Gateway pods. |  | Optional: \{\} <br /> |
| `service` _[Service](#service)_ | Use this field to customize the Kubernetes Service that exposes the Gateway<br />by adding labels and annotations, choosing the service type,<br />configuring the external traffic policy, and specifying the load balancer class.` |  | Optional: \{\} <br /> |




#### PodDisruptionBudget







_Appears in:_
- [KubernetesConfig](#kubernetesconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Use this field to enable PodDisruptionBudget reconciliation for the Gateway. | false | Optional: \{\} <br /> |
| `minAvailable` _[IntOrString](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#intorstring-intstr-util)_ | The minimum number of pods that must be available after an eviction. |  | Optional: \{\} <br /> |
| `maxUnavailable` _[IntOrString](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#intorstring-intstr-util)_ | The maximum number of pods that can be unavailable after an eviction.<br />If neither minAvailable nor maxUnavailable is provided when enabled, the operator will<br />default maxUnavailable to 1. |  | Optional: \{\} <br /> |






#### Service







_Appears in:_
- [KubernetesConfig](#kubernetesconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `labels` _object (keys:string, values:string)_ |  |  | Optional: \{\} <br /> |
| `annotations` _object (keys:string, values:string)_ |  |  | Optional: \{\} <br /> |
| `type` _[ServiceType](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#servicetype-v1-core)_ |  | LoadBalancer | Optional: \{\} <br /> |
| `externalTrafficPolicy` _[ServiceExternalTrafficPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#serviceexternaltrafficpolicy-v1-core)_ |  | Cluster | Optional: \{\} <br /> |
| `loadBalancerClass` _string_ |  |  | Optional: \{\} <br /> |



## gravitee.io/v1alpha1/group




#### DefaultMemberRoles







_Appears in:_
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `api` _string_ | Role on the APIs the group gives access to |  | Optional: \{\} <br /> |
| `application` _string_ | Role on the applications the group gives access to |  | Optional: \{\} <br /> |
| `apiProduct` _string_ | Role on the API products the group gives access to |  | Optional: \{\} <br /> |


#### Member







_Appears in:_
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `source` _string_ | Member source |  | Required: \{\} <br /> |
| `sourceId` _string_ | Member source ID |  | Required: \{\} <br /> |
| `roles` _object (keys:[RoleScope](#rolescope), values:string)_ |  | \{  \} | Optional: \{\} <br /> |


#### RoleScope

_Underlying type:_ _string_



_Validation:_
- Enum: [API APPLICATION INTEGRATION]

_Appears in:_
- [Member](#member)



#### Status







_Appears in:_
- [GroupStatus](#groupstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the Group in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the Group.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `processingStatus` _[ProcessingStatus](#processingstatus)_ | The processing status of the Group. *** DEPRECATED *** |  |  |
| `members` _integer_ | The number of members added to this group |  |  |
| `errors` _[Errors](#errors)_ | When group has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |


#### Type







_Appears in:_
- [GroupSpec](#groupspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ |  |  | Optional: \{\} <br /> |
| `hrid` _string_ |  |  |  |
| `name` _string_ |  |  | Required: \{\} <br /> |
| `notifyMembers` _boolean_ | If true, new members added to the API spec will<br />be notified when the API is synced with APIM. | true | Optional: \{\} <br /> |
| `defaultMemberRoles` _[DefaultMemberRoles](#defaultmemberroles)_ | Default role, per scope, given to a member who joins the group, including members<br />mapped from an identity provider.<br />Omitted, the group's default roles in APIM are left as they are. Declared, the object is<br />the whole set: a scope left out loses its default role, and \{\} clears all three. |  | Optional: \{\} <br /> |
| `members` _[Member](#member) array_ |  |  |  |



## gravitee.io/v1alpha1/identityprovider

Package identityprovider provides primitives to interact with the openapi HTTP API.

Code generated by github.com/oapi-codegen/oapi-codegen/v2 version v2.8.0 DO NOT EDIT.




#### IdentityProvider



IdentityProvider An identity provider managed under a domain by the Automation API. The key field is the stable, immutable identity used for idempotent create-or-update.



_Appears in:_
- [AMIdentityProviderSpec](#amidentityproviderspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `configuration` _[GenericStringMap](#genericstringmap)_ | Configuration Plugin-specific configuration as a JSON-encoded string. Its shape is defined by the selected identity provider type. Sensitive values, as flagged by the plugin, are returned as ******** in every response; an unset sensitive value is omitted. Sending ******** back on update keeps the stored value; sending it on create is rejected. |  | Optional: \{\} <br /> |
| `domainRef` _[NamespacedName](#namespacedname)_ | DomainRef Domain CRD reference |  | Required: \{\} <br /> |
| `domainWhitelist` _string array_ | DomainWhitelist Email domains allowed to authenticate through this identity provider. When set, users whose email domain is not listed are rejected.<br />Defaults to []. |  | Optional: \{\} <br /> |
| `groupMapper` _object (keys:string, values:string array)_ | GroupMapper Group mapper: assigns AM groups based on provider attribute values. Each entry maps a group to the user attribute expressions that grant it.<br />Defaults to \{\}. |  | Optional: \{\} <br /> |
| `mappers` _object (keys:string, values:string)_ | Mappers Attribute mappers: maps provider claims to AM user profile attributes.<br />Defaults to \{\}. |  | Optional: \{\} <br /> |
| `name` _string_ | Name Human-readable name of the identity provider. |  | MaxLength: 255 <br />MinLength: 1 <br />Optional: \{\} <br /> |
| `roleMapper` _object (keys:string, values:string array)_ | RoleMapper Role mapper: assigns AM roles based on provider attribute values. Each entry maps a role to the user attribute expressions that grant it.<br />Defaults to \{\}. |  | Optional: \{\} <br /> |
| `system` _boolean_ | System Whether this is the domain's system identity provider. Immutable after creation. When true, only key is required; the identity provider is built from the domains.identities.default.* system settings and the name, type, and configuration fields are ignored.<br />Defaults to false. | false | Optional: \{\} <br /> |
| `type` _string_ | Type Identity provider plugin type identifier. Immutable after creation. |  | Optional: \{\} <br /> |



## gravitee.io/v1alpha1/kafka





#### KafKaRoute







_Appears in:_
- [KafkaRouteSpec](#kafkaroutespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `parentRefs` _[ParentReference](#parentreference) array_ | ParentRefs references the resources (usually Gateways) that a Route wants<br />to be attached to. Note that the referenced parent resource needs to<br />allow this for the attachment to be complete. For Gateways, that means<br />the Gateway needs to allow attachment from Routes of this kind and<br />namespace. For Services, that means the Service must either be in the same<br />namespace for a "producer" route, or the mesh implementation must support<br />and allow "consumer" routes for the referenced Service. ReferenceGrant is<br />not applicable for governing ParentRefs to Services - it is not possible to<br />create a "producer" route for a Service in a different namespace from the<br />Route.<br />There are two kinds of parent resources with "Core" support:<br />* Gateway (Gateway conformance profile)<br />* Service (Mesh conformance profile, ClusterIP Services only)<br />This API may be extended in the future to support additional kinds of parent<br />resources.<br />ParentRefs must be _distinct_. This means either that:<br />* They select different objects.  If this is the case, then parentRef<br />  entries are distinct. In terms of fields, this means that the<br />  multi-part key defined by `group`, `kind`, `namespace`, and `name` must<br />  be unique across all parentRef entries in the Route.<br />* They do not select different objects, but for each optional field used,<br />  each ParentRef that selects the same object must set the same set of<br />  optional fields to different values. If one ParentRef sets a<br />  combination of optional fields, all must set the same combination.<br />Some examples:<br />* If one ParentRef sets `sectionName`, all ParentRefs referencing the<br />  same object must also set `sectionName`.<br />* If one ParentRef sets `port`, all ParentRefs referencing the same<br />  object must also set `port`.<br />* If one ParentRef sets `sectionName` and `port`, all ParentRefs<br />  referencing the same object must also set `sectionName` and `port`.<br />It is possible to separately reference multiple distinct objects that may<br />be collapsed by an implementation. For example, some implementations may<br />choose to merge compatible Gateway Listeners together. If that is the<br />case, the list of routes attached to those resources should also be<br />merged.<br />Note that for ParentRefs that cross namespace boundaries, there are specific<br />rules. Cross-namespace references are only valid if they are explicitly<br />allowed by something in the namespace they are referring to. For example,<br />Gateway has the AllowedRoutes field, and ReferenceGrant provides a<br />generic way to enable other kinds of cross-namespace reference.<br /> |
| `useDefaultGateways` _[GatewayDefaultScope](#gatewaydefaultscope)_ | UseDefaultGateways indicates the default Gateway scope to use for this<br />Route. If unset (the default) or set to None, the Route will not be<br />attached to any default Gateway; if set, it will be attached to any<br />default Gateway supporting the named scope, subject to the usual rules<br />about which Routes a Gateway is allowed to claim.<br />Think carefully before using this functionality! The set of default<br />Gateways supporting the requested scope can change over time without<br />any notice to the Route author, and in many situations it will not be<br />appropriate to request a default Gateway for a given Route -- for<br />example, a Route with specific security requirements should almost<br />certainly not use a default Gateway.<br /> |
| `hostname` _[Hostname](#hostname)_ | Hostname is used to uniquely route clients to this API.<br />Your client must trust the certificate provided by the gateway,<br />and as there is a variable host in the proxy bootstrap server URL,<br />you likely need to request a wildcard SAN for the certificate presented by the gateway.<br />If empty, the hostname defined in the Kafka listener of the parent will be used. |  | MaxLength: 253 <br />MinLength: 1 <br />Pattern: `^(\*\.)?[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$` <br />Optional: \{\} <br /> |
| `backendRefs` _[KafkaBackendRef](#kafkabackendref) array_ | BackendRefs defines the backend(s) where matching requests should be sent. |  | MaxItems: 16 <br />MinItems: 1 <br /> |
| `filters` _[KafkaRouteFilter](#kafkaroutefilter) array_ | Filters define the filters that are applied to Kafka trafic matching this route. |  | MaxItems: 16 <br />Optional: \{\} <br /> |
| `options` _object (keys:[AnnotationKey](#annotationkey), values:[AnnotationValue](#annotationvalue))_ | Options are a list of key/value pairs to enable extended configuration specific<br />to an |  | MaxProperties: 16 <br />Optional: \{\} <br /> |


#### KafkaACLFilter







_Appears in:_
- [KafkaRouteFilter](#kafkaroutefilter)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `rules` _[KafkaAccessControlRules](#kafkaaccesscontrolrules) array_ | Rules define a set of rules that can be use to group a set of resources together with<br />access control rules to be applied.<br />ACLs are restrictive because once they are applied,<br />proxy clients must be authorized to perform the actions they are taking.<br />If there is no ACL defined for the action taken by the user, the action is prohibited. |  | MaxItems: 16 <br />MinItems: 1 <br /> |


#### KafkaAcccessControlResourceType

_Underlying type:_ _string_



_Validation:_
- Enum: [Topic Cluster Group TransactionalIdentifier]

_Appears in:_
- [KafkaAccessControl](#kafkaaccesscontrol)



#### KafkaAccessControl







_Appears in:_
- [KafkaAccessControlRules](#kafkaaccesscontrolrules)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[KafkaAcccessControlResourceType](#kafkaacccesscontrolresourcetype)_ |  |  | Enum: [Topic Cluster Group TransactionalIdentifier] <br /> |
| `operations` _[KafkaAccessControlOperation](#kafkaaccesscontroloperation) array_ | Operations specifies the set of operations / verbs to allow for the resource<br />under access control. |  | Enum: [Create Read Write Delete Alter AlterConfigs Describe DescribeConfigs ClusterAction] <br /> |
| `match` _[KafkaAccessControlMatch](#kafkaaccesscontrolmatch)_ | Match describes how to select the resource that will be subject to the access control.<br />If not specified, any resource will be matched. |  | Optional: \{\} <br /> |


#### KafkaAccessControlMatch







_Appears in:_
- [KafkaAccessControl](#kafkaaccesscontrol)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[KafkaAccessControlResourceMatchType](#kafkaaccesscontrolresourcematchtype)_ | Valid PathMatchType values, along with their support levels, are:<br />* "Exact" Resources whose name is an exact match to the specified string receive the ACL.<br />* "Prefix" Resources whose name starts with the specified string receive the ACL.<br />* "RegularExpression" Resources that match the specified expression receive the ACL. |  | Enum: [Exact Prefix RegularExpression] <br /> |
| `value` _string_ | Value of the resource to match against. |  |  |


#### KafkaAccessControlOperation

_Underlying type:_ _string_



_Validation:_
- Enum: [Create Read Write Delete Alter AlterConfigs Describe DescribeConfigs ClusterAction]

_Appears in:_
- [KafkaAccessControl](#kafkaaccesscontrol)



#### KafkaAccessControlResourceMatchType

_Underlying type:_ _string_



_Validation:_
- Enum: [Exact Prefix RegularExpression]

_Appears in:_
- [KafkaAccessControlMatch](#kafkaaccesscontrolmatch)



#### KafkaAccessControlRules







_Appears in:_
- [KafkaACLFilter](#kafkaaclfilter)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resources` _[KafkaAccessControl](#kafkaaccesscontrol) array_ | A resource group together a type of matched resource and a set of operations<br />to be granted by the access control for that resource. |  | MinItems: 1 <br /> |
| `options` _object (keys:[AnnotationKey](#annotationkey), values:[AnnotationValue](#annotationvalue))_ | Options allow to specify implementation specific behaviours<br />for a set of rules. |  | MaxProperties: 16 <br />Optional: \{\} <br /> |


#### KafkaBackendRef



This currently wraps the code gateway API BackendObjectReference type,
leaving room for e.g. backend security configuration.



_Appears in:_
- [KafKaRoute](#kafkaroute)
- [KafkaRouteSpec](#kafkaroutespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `group` _[Group](#group)_ | Group is the group of the referent. For example, "gateway.networking.k8s.io".<br />When unspecified or empty string, core API group is inferred. |  | MaxLength: 253 <br />Pattern: `^$\|^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$` <br />Optional: \{\} <br /> |
| `kind` _[Kind](#kind)_ | Kind is the Kubernetes resource kind of the referent. For example<br />"Service".<br />Defaults to "Service" when not specified.<br />ExternalName services can refer to CNAME DNS records that may live<br />outside of the cluster and as such are difficult to reason about in<br />terms of conformance. They also may not be safe to forward to (see<br />CVE-2021-25740 for more information). Implementations SHOULD NOT<br />support ExternalName Services.<br />Support: Core (Services with a type other than ExternalName)<br />Support: Implementation-specific (Services with type ExternalName) | Service | MaxLength: 63 <br />MinLength: 1 <br />Pattern: `^[a-zA-Z]([-a-zA-Z0-9]*[a-zA-Z0-9])?$` <br />Optional: \{\} <br /> |
| `name` _[ObjectName](#objectname)_ | Name is the name of the referent. |  | MaxLength: 253 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `namespace` _[Namespace](#namespace)_ | Namespace is the namespace of the backend. When unspecified, the local<br />namespace is inferred.<br />Note that when a namespace different than the local namespace is specified,<br />a ReferenceGrant object is required in the referent namespace to allow that<br />namespace's owner to accept the reference. See the ReferenceGrant<br />documentation for details.<br />Support: Core |  | MaxLength: 63 <br />MinLength: 1 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br />Optional: \{\} <br /> |
| `port` _[PortNumber](#portnumber)_ | Port specifies the destination port number to use for this resource.<br />Port is required when the referent is a Kubernetes Service. In this<br />case, the port number is the service port number, not the target port.<br />For other resources, destination port might be derived from the referent<br />resource or this field. |  | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |


#### KafkaRouteFilter







_Appears in:_
- [KafKaRoute](#kafkaroute)
- [KafkaRouteSpec](#kafkaroutespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[KafkaRouteFilterType](#kafkaroutefiltertype)_ | Type identifies the type of filter to apply. |  | Enum: [ACL ExtensionRef] <br /> |
| `acl` _[KafkaACLFilter](#kafkaaclfilter)_ | ACL defines a schema for a filter that enforce access controls on Kafka trafic. |  | Optional: \{\} <br /> |
| `extensionRef` _[LocalObjectReference](#localobjectreference)_ |  |  | Optional: \{\} <br /> |


#### KafkaRouteFilterType

_Underlying type:_ _string_





_Appears in:_
- [KafkaRouteFilter](#kafkaroutefilter)




## gravitee.io/v1alpha1/management








#### Cloud







_Appears in:_
- [Context](#context)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `token` _string_ | Token plain text Gravitee cloud token (JWT) |  | Optional: \{\} <br /> |
| `secretRef` _[NamespacedName](#namespacedname)_ | SecretRef secret reference holding the Gravitee cloud token in the "cloudToken" key |  | Optional: \{\} <br /> |


#### Context







_Appears in:_
- [ManagementContextSpec](#managementcontextspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `baseUrl` _string_ | The URL of a management API instance.<br />This is optional when this context targets Gravitee Cloud otherwise it is required. |  | Optional: \{\} <br /> |
| `path` _string_ | Allows to override the context path that will be appended to the baseURL.<br />This can be used when reverse proxying APIM with URL rewrite |  | Optional: \{\} <br /> |
| `organizationId` _string_ | An existing organization id targeted by the context on the management API instance.<br />This is optional when this context targets Gravitee Cloud otherwise it is required. |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment id as APIM returns it (DEFAULT or a UUID), never its hrid.<br />Otherwise an ApiV4Definition may resend its plans without their stored ids.<br />This is optional when this context targets Gravitee Cloud<br />and your cloud token contains only one environment ID, otherwise it is required. |  | Optional: \{\} <br /> |
| `auth` _[Auth](#auth)_ | Auth defines the authentication method used to connect to the API Management.<br />Can be either basic authentication credentials, a bearer token<br />or a reference to a kubernetes secret holding one of these two configurations.<br />This is optional when this context targets Gravitee Cloud. |  |  |
| `cloud` _[Cloud](#cloud)_ | Cloud when set (token or secretRef) this context will target Gravitee Cloud.<br />BaseUrl will be defaulted from token data if not set,<br />Auth is defaulted to use the token (bearerToken),<br />OrgID is extracted from the token,<br />EnvID is defaulted when the token contains exactly one environment. |  |  |





## gravitee.io/v1alpha1/mcpproxy


Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.


Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.


Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.


Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.


Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.


Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.



#### APIKeyAuth



APIKeyAuth is a static API key sent in a header.



_Appears in:_
- [UpstreamAuth](#upstreamauth)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiKeyHeader` _string_ | Name of the header carrying the key. |  | Required: \{\} <br /> |
| `apiKey` _string_ | The key: a literal, a secret:// URI resolved by the gateway, or a templated Secret value<br />([[ secret `my-secret/key` ]]).<br />A secret template is refused while drift detection is on: use a secret:// URI, or set<br />gravitee.io/drift-detection: "false". Never returned by the platform. |  | Required: \{\} <br /> |


#### APIKeySource

_Underlying type:_ _string_

APIKeySource is where the gateway reads a consumer's API key.

_Validation:_
- Enum: [HEADER BEARER QUERY_PARAMETER]

_Appears in:_
- [PlanAPIKey](#planapikey)



#### Auth0Provider



Auth0Provider is an Auth0 tenant.



_Appears in:_
- [IdentityProvider](#identityprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `domain` _string_ |  |  | Required: \{\} <br /> |
| `audience` _string_ |  |  | Required: \{\} <br /> |


#### BasicAuth



BasicAuth are HTTP basic credentials.



_Appears in:_
- [UpstreamAuth](#upstreamauth)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `username` _string_ |  |  | Required: \{\} <br /> |
| `password` _string_ | A literal, a secret:// URI resolved by the gateway, or a templated Secret value.<br />A secret template is refused while drift detection is on: use a secret:// URI, or set<br />gravitee.io/drift-detection: "false". Never returned by the platform. |  | Required: \{\} <br /> |


#### BearerAuth



BearerAuth is a bearer token sent in the Authorization header.



_Appears in:_
- [UpstreamAuth](#upstreamauth)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `token` _string_ | The token: a literal, a secret:// URI resolved by the gateway, or a templated Secret value.<br />A secret template is refused while drift detection is on: use a secret:// URI, or set<br />gravitee.io/drift-detection: "false". Never returned by the platform. |  | Required: \{\} <br /> |


#### ConditionSelector



ConditionSelector scopes a flow to requests matching an EL condition.



_Appears in:_
- [FlowSelector](#flowselector)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `condition` _string_ |  |  | Required: \{\} <br /> |


#### Flow



Flow is a set of policies applied to the requests and responses its selectors match.



_Appears in:_
- [McpProxySpec](#mcpproxyspec)
- [Plan](#plan)
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  | Required: \{\} <br /> |
| `enabled` _boolean_ |  | true |  |
| `selectors` _[FlowSelector](#flowselector) array_ |  |  | Optional: \{\} <br /> |
| `request` _[FlowStep](#flowstep) array_ |  |  | Optional: \{\} <br /> |
| `response` _[FlowStep](#flowstep) array_ |  |  | Optional: \{\} <br /> |
| `tags` _string array_ |  |  | Optional: \{\} <br /> |


#### FlowSelector



FlowSelector is discriminated by type with exactly one nested block named after it.



_Appears in:_
- [Flow](#flow)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[FlowSelectorType](#flowselectortype)_ |  |  | Enum: [MCP CONDITION] <br />Required: \{\} <br /> |
| `mcp` _[McpSelector](#mcpselector)_ | Required when type is MCP. |  | Optional: \{\} <br /> |
| `condition` _[ConditionSelector](#conditionselector)_ | Required when type is CONDITION. |  | Optional: \{\} <br /> |


#### FlowSelectorType

_Underlying type:_ _string_

FlowSelectorType discriminates a flow selector.

_Validation:_
- Enum: [MCP CONDITION]

_Appears in:_
- [FlowSelector](#flowselector)

| Field | Description |
| --- | --- |
| `MCP` |  |
| `CONDITION` |  |


#### FlowStep



FlowStep is one policy execution in a flow phase.



_Appears in:_
- [Flow](#flow)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  | Required: \{\} <br /> |
| `policy` _string_ | Policy plugin id, e.g. rate-limit. |  | Required: \{\} <br /> |
| `description` _string_ |  |  | Optional: \{\} <br /> |
| `enabled` _boolean_ |  | true |  |
| `condition` _string_ |  |  | Optional: \{\} <br /> |
| `configuration` _[GenericStringMap](#genericstringmap)_ | Policy configuration, free-form per plugin. |  | Optional: \{\} <br /> |


#### IdentityProvider



IdentityProvider is an authorization server an OAUTH2 plan names, discriminated by type with
at most one nested block. GRAVITEE_AM needs none and is accepted only when the proxy is created.



_Appears in:_
- [McpProxySpec](#mcpproxyspec)
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name an OAUTH2 plan references in security.oauth2.provider. |  | Required: \{\} <br /> |
| `type` _[IdentityProviderType](#identityprovidertype)_ |  |  | Enum: [GRAVITEE_AM OAUTH2_GENERIC OAUTH2_AUTH0] <br />Required: \{\} <br /> |
| `oauth2Generic` _[OAuth2GenericProvider](#oauth2genericprovider)_ | Required when type is OAUTH2_GENERIC. |  | Optional: \{\} <br /> |
| `auth0` _[Auth0Provider](#auth0provider)_ | Required when type is OAUTH2_AUTH0. |  | Optional: \{\} <br /> |


#### IdentityProviderType

_Underlying type:_ _string_

IdentityProviderType discriminates the authorization server an OAUTH2 plan relies on.

_Validation:_
- Enum: [GRAVITEE_AM OAUTH2_GENERIC OAUTH2_AUTH0]

_Appears in:_
- [IdentityProvider](#identityprovider)

| Field | Description |
| --- | --- |
| `GRAVITEE_AM` |  |
| `OAUTH2_GENERIC` |  |
| `OAUTH2_AUTH0` |  |


#### IntrospectionMethod

_Underlying type:_ _string_

IntrospectionMethod is the HTTP method of a token introspection call.

_Validation:_
- Enum: [GET POST]

_Appears in:_
- [OAuth2GenericProvider](#oauth2genericprovider)



#### LifecycleState

_Underlying type:_ _string_

LifecycleState is the lifecycle an MCP proxy is declared or observed in.

_Validation:_
- Enum: [STARTED STOPPED]

_Appears in:_
- [McpProxySpec](#mcpproxyspec)
- [Type](#type)

| Field | Description |
| --- | --- |
| `STARTED` |  |
| `STOPPED` |  |


#### McpSelector



McpSelector scopes a flow to MCP JSON-RPC methods, e.g. tools/call.



_Appears in:_
- [FlowSelector](#flowselector)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `methods` _string array_ |  |  | MinItems: 1 <br />Required: \{\} <br /> |


#### Mode

_Underlying type:_ _string_

Mode is the shape of an MCP proxy: one upstream fronted whole, or a Studio composing tools
selected across catalog servers.

_Validation:_
- Enum: [PROXY STUDIO]

_Appears in:_
- [McpProxySpec](#mcpproxyspec)
- [Type](#type)

| Field | Description |
| --- | --- |
| `PROXY` |  |
| `STUDIO` |  |


#### OAuth2Auth



OAuth2Auth is the MCP authorization flow the gateway runs against the upstream server.



_Appears in:_
- [UpstreamAuth](#upstreamauth)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `authorizeUrl` _string_ |  |  | Format: uri <br />Required: \{\} <br /> |
| `tokenUrl` _string_ |  |  | Format: uri <br />Required: \{\} <br /> |
| `clientId` _string_ |  |  | Required: \{\} <br /> |
| `clientSecret` _string_ | A literal, a secret:// URI resolved by the gateway, or a templated Secret value.<br />A secret template is refused while drift detection is on: use a secret:// URI, or set<br />gravitee.io/drift-detection: "false". Never returned by the platform. |  | Required: \{\} <br /> |
| `scopes` _string array_ |  |  | Optional: \{\} <br /> |


#### OAuth2GenericProvider



OAuth2GenericProvider is any OAuth 2.0 server that introspects tokens.



_Appears in:_
- [IdentityProvider](#identityprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `issuerUrl` _string_ |  |  | Format: uri <br />Required: \{\} <br /> |
| `introspectionEndpoint` _string_ |  |  | Required: \{\} <br /> |
| `introspectionEndpointMethod` _[IntrospectionMethod](#introspectionmethod)_ |  |  | Enum: [GET POST] <br />Required: \{\} <br /> |
| `clientId` _string_ |  |  | Optional: \{\} <br /> |
| `userInfoEndpoint` _string_ |  |  | Optional: \{\} <br /> |
| `clientSecret` _string_ | A literal, a secret:// URI resolved by the gateway, or a templated Secret value.<br />A secret template is refused while drift detection is on: use a secret:// URI, or set<br />gravitee.io/drift-detection: "false". Never returned by the platform. |  | Optional: \{\} <br /> |


#### Plan



Plan is a consumer plan of the proxy. Plans converge by name: a declared plan the proxy does
not have is created and published, an open plan absent from the declaration is closed, which
ends its subscriptions, and changing the security of an existing plan is refused.



_Appears in:_
- [McpProxySpec](#mcpproxyspec)
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  | Required: \{\} <br /> |
| `security` _[PlanSecurity](#plansecurity)_ |  |  | Required: \{\} <br /> |
| `flows` _[Flow](#flow) array_ |  |  | Optional: \{\} <br /> |


#### PlanAPIKey



PlanAPIKey configures an API key plan.



_Appears in:_
- [PlanSecurity](#plansecurity)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `source` _[APIKeySource](#apikeysource)_ |  |  | Enum: [HEADER BEARER QUERY_PARAMETER] <br />Required: \{\} <br /> |
| `apiKeyHeader` _string_ | Custom header carrying the key. Omitted means the gateway default. |  | Optional: \{\} <br /> |
| `propagateApiKey` _boolean_ | Forward the key to the upstream server. |  | Optional: \{\} <br /> |


#### PlanOAuth2



PlanOAuth2 configures an OAuth 2.0 plan.



_Appears in:_
- [PlanSecurity](#plansecurity)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `provider` _string_ | Name of the identityProviders entry that validates tokens. |  | Required: \{\} <br /> |
| `scopes` _string array_ | Scopes required on the token. Only a GRAVITEE_AM provider accepts them. |  | Optional: \{\} <br /> |


#### PlanSecurity



PlanSecurity is the consumer authentication of a plan, discriminated by type with at most
one nested block named after it.



_Appears in:_
- [Plan](#plan)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[PlanSecurityType](#plansecuritytype)_ |  |  | Enum: [KEY_LESS API_KEY OAUTH2] <br />Required: \{\} <br /> |
| `apiKey` _[PlanAPIKey](#planapikey)_ | Required when type is API_KEY. |  | Optional: \{\} <br /> |
| `oauth2` _[PlanOAuth2](#planoauth2)_ | Required when type is OAUTH2. |  | Optional: \{\} <br /> |


#### PlanSecurityType

_Underlying type:_ _string_

PlanSecurityType discriminates how consumers authenticate against a plan.

_Validation:_
- Enum: [KEY_LESS API_KEY OAUTH2]

_Appears in:_
- [PlanSecurity](#plansecurity)

| Field | Description |
| --- | --- |
| `KEY_LESS` |  |
| `API_KEY` |  |
| `OAUTH2` |  |


#### Proxy



Proxy is the PROXY mode: a single upstream fronted whole.



_Appears in:_
- [McpProxySpec](#mcpproxyspec)
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `serverUrl` _string_ | Raw URL of the upstream MCP server. The platform does not contact it on write; the gateway<br />reaches it at runtime. |  | Format: uri <br />Required: \{\} <br /> |
| `upstreamAuth` _[UpstreamAuth](#upstreamauth)_ | Credential the gateway presents to the upstream. Omitted or NONE passes the caller's<br />credentials through. |  | Optional: \{\} <br /> |


#### Status







_Appears in:_
- [McpProxyStatus](#mcpproxystatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the MCP proxy in the Gravitee API Management instance, also the id of the API<br />behind it |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `hrid` _string_ | The human-readable ID the platform addresses this proxy by, derived from the<br />resource namespace and name. |  | Optional: \{\} <br /> |
| `state` _string_ | The lifecycle state the platform observes. |  | Optional: \{\} <br /> |
| `tools` _[StudioToolStatus](#studiotoolstatus) array_ | The tools a Studio exposes, in the order of the platform's state, with their catalog<br />identities and the references policies name them by. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the McpProxy.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs"<br />* "AutomationAPIManaged" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When the proxy has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |


#### Studio



Studio is the STUDIO mode: a curated tool surface composed from catalog servers.



_Appears in:_
- [McpProxySpec](#mcpproxyspec)
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `tools` _[StudioTool](#studiotool) array_ |  |  | MinItems: 1 <br />Required: \{\} <br /> |
| `upstreamAuth` _[StudioUpstreamAuth](#studioupstreamauth) array_ | One entry per server a selected tool comes from. |  | Optional: \{\} <br /> |
| `enableFGA` _boolean_ | Insert the tool-level authorization policy on tools/call. The platform owns that flow:<br />declared flows must not carry the authz-pep policy. |  | Optional: \{\} <br /> |


#### StudioTool



StudioTool selects one tool a catalog server exposes.



_Appears in:_
- [Studio](#studio)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `serverRef` _[NamespacedName](#namespacedname)_ | The CatalogMcpServer exposing the tool. The namespace defaults to the proxy's. |  | Required: \{\} <br /> |
| `tool` _string_ | Name of the tool as the server advertises it (see the server's status.tools). |  | Required: \{\} <br /> |
| `alias` _string_ | Name the Studio exposes the tool under. |  | Optional: \{\} <br />Pattern: `^[a-zA-Z0-9_=-]+$` <br /> |


#### StudioToolStatus



StudioToolStatus is a tool a Studio exposes, with its catalog identity and the reference a
policy names it by.



_Appears in:_
- [McpProxyStatus](#mcpproxystatus)
- [Status](#status)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `server` _string_ | HRID of the catalog server the tool comes from. |  | Optional: \{\} <br /> |
| `tool` _string_ | Runtime name of the tool on its server. |  | Optional: \{\} <br /> |
| `alias` _string_ | Name the Studio exposes the tool under, when one is declared. |  | Optional: \{\} <br /> |
| `entityId` _string_ | Catalog identity of the tool, e.g. mcp-tool.github.create_issue. |  | Optional: \{\} <br /> |
| `authPolicyRef` _string_ | What an AuthzPolicy names the tool by, e.g. MCPTool::"github.create_issue", whatever its alias. |  | Optional: \{\} <br /> |


#### StudioUpstreamAuth



StudioUpstreamAuth is the credential the gateway presents to one catalog server.



_Appears in:_
- [Studio](#studio)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `serverRef` _[NamespacedName](#namespacedname)_ |  |  | Required: \{\} <br /> |
| `auth` _[UpstreamAuth](#upstreamauth)_ | Use type NONE when the server needs no credential. |  | Required: \{\} <br /> |


#### Type



Type defines the specification of an McpProxy resource.



_Appears in:_
- [McpProxySpec](#mcpproxyspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `entityId` _string_ | Stable identity of the proxy, the name authorization policies reference: lowercase,<br />dot-separated segments, first segment `mcp-proxy`. Immutable. |  | MaxLength: 255 <br />Pattern: `^mcp-proxy\.[a-z0-9_-]+(\.[a-z0-9_-]+)*$` <br />Required: \{\} <br /> |
| `name` _string_ | Display name. |  | Required: \{\} <br /> |
| `description` _string_ |  |  | Optional: \{\} <br /> |
| `contextPath` _string_ |  |  | Pattern: `^/` <br />Required: \{\} <br /> |
| `mode` _[Mode](#mode)_ | PROXY requires the proxy block, STUDIO the studio block. Immutable. |  | Enum: [PROXY STUDIO] <br />Required: \{\} <br /> |
| `proxy` _[Proxy](#proxy)_ | Required when mode is PROXY. |  | Optional: \{\} <br /> |
| `studio` _[Studio](#studio)_ | Required when mode is STUDIO. |  | Optional: \{\} <br /> |
| `state` _[LifecycleState](#lifecyclestate)_ | STARTED starts the proxy and redeploys it when it changed; STOPPED stops it and keeps later<br />changes stored until it is started again. | STARTED | Enum: [STARTED STOPPED] <br />Optional: \{\} <br /> |
| `flowExecution` _[FlowExecution](#flowexecution)_ |  |  | Optional: \{\} <br /> |
| `flows` _[Flow](#flow) array_ | Proxy-level flows. The manifest owns them: omitted means none. |  | Optional: \{\} <br /> |
| `identityProviders` _[IdentityProvider](#identityprovider) array_ |  |  | Optional: \{\} <br /> |
| `plans` _[Plan](#plan) array_ |  |  | MinItems: 1 <br />Required: \{\} <br /> |


#### UpstreamAuth



UpstreamAuth is the credential the gateway presents to an upstream MCP server, discriminated
by type with exactly one nested block named after it. NONE passes the caller's credentials
through. A reference to a vaulted credential is added later as one more type and one more
block, so existing manifests are never reshaped.



_Appears in:_
- [Proxy](#proxy)
- [StudioUpstreamAuth](#studioupstreamauth)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[UpstreamAuthType](#upstreamauthtype)_ |  |  | Enum: [NONE API_KEY BEARER BASIC OAUTH2] <br />Required: \{\} <br /> |
| `apiKey` _[APIKeyAuth](#apikeyauth)_ | Required when type is API_KEY. |  | Optional: \{\} <br /> |
| `bearer` _[BearerAuth](#bearerauth)_ | Required when type is BEARER. |  | Optional: \{\} <br /> |
| `basic` _[BasicAuth](#basicauth)_ | Required when type is BASIC. |  | Optional: \{\} <br /> |
| `oauth2` _[OAuth2Auth](#oauth2auth)_ | Required when type is OAUTH2. |  | Optional: \{\} <br /> |


#### UpstreamAuthType

_Underlying type:_ _string_

UpstreamAuthType discriminates how the gateway authenticates against an upstream MCP server.

_Validation:_
- Enum: [NONE API_KEY BEARER BASIC OAUTH2]

_Appears in:_
- [UpstreamAuth](#upstreamauth)

| Field | Description |
| --- | --- |
| `NONE` |  |
| `API_KEY` |  |
| `BEARER` |  |
| `BASIC` |  |
| `OAUTH2` |  |



## gravitee.io/v1alpha1/navigation




#### NavigationPath



NavigationPath is a single entry in a portal or API definition navigation tree.



_Appears in:_
- [PortalSpec](#portalspec)
- [Type](#type)
- [V4BaseApi](#v4baseapi)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `path` _string_ | A slash-separated path defining the navigation hierarchy.<br />Intermediate folders are implicitly created by APIM if not listed explicitly. |  | Pattern: `^/` <br />Required: \{\} <br /> |
| `displayName` _string_ | Optional human-friendly label for this node. Listing a path explicitly<br />is the only way to attach a display name to it. |  | Optional: \{\} <br /> |
| `order` _integer_ | Optional display order of this node relative to its siblings at the same level.<br />Listing a path explicitly is the only way to attach an order. |  | Optional: \{\} <br /> |
| `visibility` _[Visibility](#visibility)_ | Whether this entry is shown to anonymous visitors of the portal.<br />Left unset, APIM resolves it: the entry inherits the visibility of its<br />parent folder, and a root entry defaults to PUBLIC. A PUBLIC entry under<br />a PRIVATE parent is rejected. |  | Enum: [PUBLIC PRIVATE] <br />Optional: \{\} <br /> |


#### Visibility

_Underlying type:_ _string_

Visibility tells whether a navigation entry of the next-gen portal is shown
to anonymous visitors. Left unset, APIM resolves it: the entry inherits the
visibility of its parent folder, and a root entry defaults to PUBLIC.

_Validation:_
- Enum: [PUBLIC PRIVATE]

_Appears in:_
- [ApiEntry](#apientry)
- [DocumentationSpec](#documentationspec)
- [NavigationEntry](#navigationentry)
- [NavigationPath](#navigationpath)
- [PortalLinkSpec](#portallinkspec)
- [Type](#type)
- [Type](#type)

| Field | Description |
| --- | --- |
| `PUBLIC` |  |
| `PRIVATE` |  |



## gravitee.io/v1alpha1/notification




#### ApiEvent

_Underlying type:_ _string_

ApiEvent defines the events that can be sent to the console.

_Validation:_
- Enum: [APIKEY_EXPIRED APIKEY_RENEWED APIKEY_REVOKED SUBSCRIPTION_NEW SUBSCRIPTION_ACCEPTED SUBSCRIPTION_CLOSED SUBSCRIPTION_PAUSED SUBSCRIPTION_RESUMED SUBSCRIPTION_REJECTED SUBSCRIPTION_TRANSFERRED SUBSCRIPTION_FAILED NEW_SUPPORT_TICKET API_STARTED API_STOPPED API_UPDATED API_DEPLOYED NEW_RATING NEW_RATING_ANSWER MESSAGE ASK_FOR_REVIEW REVIEW_OK REQUEST_FOR_CHANGES API_DEPRECATED NEW_SPEC_GENERATED]

_Appears in:_
- [Console](#console)



#### Console







_Appears in:_
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `groupRefs` _[NamespacedName](#namespacedname) array_ | List of group references associated with this console notification.<br />These groups are references to gravitee.io/Group custom resources created on the cluster.<br />All members of those groups will receive a notification for the defined events. |  | Optional: \{\} <br /> |
| `apiEvents` _[ApiEvent](#apievent) array_ | List events that will trigger a notification for an API. Recipients are the API primary owner<br />and all members of groups referenced in groupRefs<br />Notification spec attribute eventType must be set to "api". |  | Enum: [APIKEY_EXPIRED APIKEY_RENEWED APIKEY_REVOKED SUBSCRIPTION_NEW SUBSCRIPTION_ACCEPTED SUBSCRIPTION_CLOSED SUBSCRIPTION_PAUSED SUBSCRIPTION_RESUMED SUBSCRIPTION_REJECTED SUBSCRIPTION_TRANSFERRED SUBSCRIPTION_FAILED NEW_SUPPORT_TICKET API_STARTED API_STOPPED API_UPDATED API_DEPLOYED NEW_RATING NEW_RATING_ANSWER MESSAGE ASK_FOR_REVIEW REVIEW_OK REQUEST_FOR_CHANGES API_DEPRECATED NEW_SPEC_GENERATED] <br />Optional: \{\} <br /> |
| `groups` _string array_ | List of groups associated with the API.<br />These groups are id to existing groups in APIM. |  | Optional: \{\} <br /> |


#### EventType

_Underlying type:_ _string_

EventType defines the subject of those events.

_Validation:_
- Enum: [api]

_Appears in:_
- [Type](#type)

| Field | Description |
| --- | --- |
| `api` |  |


#### Target

_Underlying type:_ _string_

Target defines the target of the notification.

_Validation:_
- Enum: [console]

_Appears in:_
- [Type](#type)

| Field | Description |
| --- | --- |
| `console` |  |


#### Type







_Appears in:_
- [NotificationSpec](#notificationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `target` _[Target](#target)_ | Target of the notification: "console" is for notifications in Gravitee console UI.<br />For each target there is an attribute of the same name to configure it. | console | Enum: [console] <br />Required: \{\} <br /> |
| `eventType` _[EventType](#eventtype)_ | EventType defines the subject of those events.<br />Notification can be used in API or Applications, each of those have different events.<br />An attribute starting with eventType value exists in the target configuration<br />to configure events: < eventType >Events (e.g apiEvents) | api | Enum: [api] <br />Required: \{\} <br /> |
| `console` _[Console](#console)_ | Console is used when the target value is "console" and is meant<br />to configure Gravitee console UI notifications. | \{  \} | Optional: \{\} <br /> |



## gravitee.io/v1alpha1/portal




#### NavigationEntry



NavigationEntry is a portal navigation entry, ordered by its position in the list.



_Appears in:_
- [NavigationStructure](#navigationstructure)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `path` _string_ | A slash-separated path defining the navigation hierarchy.<br />Intermediate folders are implicitly created by APIM if not listed explicitly. |  | Pattern: `^/` <br />Required: \{\} <br /> |
| `displayName` _string_ | Optional human-friendly label for this node. Listing a path explicitly<br />is the only way to attach a display name to it. |  | Optional: \{\} <br /> |
| `visibility` _[Visibility](#visibility)_ | Whether this entry is shown to anonymous visitors of the portal.<br />Left unset, APIM resolves it: the entry inherits the visibility of its<br />parent folder, and a root entry defaults to PUBLIC. A PUBLIC entry under<br />a PRIVATE parent is rejected. |  | Enum: [PUBLIC PRIVATE] <br />Optional: \{\} <br /> |


#### NavigationStructure



NavigationStructure groups a portal's navigation by portal area. Each area
carries its own tree, and leaving an area unset leaves it untouched.



_Appears in:_
- [PortalSpec](#portalspec)
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `topNavbar` _[NavigationEntry](#navigationentry) array_ | Top navbar entries as an ordered, flat list of paths.<br />The order of entries in the list is preserved. Intermediate folders are<br />implicitly created by APIM if not listed explicitly. |  | Optional: \{\} <br /> |


#### Status







_Appears in:_
- [PortalStatus](#portalstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the Portal in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the Portal.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When portal has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |


#### Type



Type defines the specification of a Portal resource (next-gen developer portal).



_Appears in:_
- [PortalSpec](#portalspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Display name of the portal. |  | Required: \{\} <br /> |
| `structure` _[NavigationStructure](#navigationstructure)_ | The portal's navigation, grouped by portal area. |  | Optional: \{\} <br /> |
| `navigation` _NavigationPath array_ | Deprecated: use structure.topNavbar instead, the two cannot be set at the same time.<br />Still synced for portals created before navigation was grouped by area.<br />The order field of these entries is not sent: APIM orders them by their position in the list. |  | Optional: \{\} <br /> |



## gravitee.io/v1alpha1/portallink




#### Status







_Appears in:_
- [PortalLinkStatus](#portallinkstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the PortalLink in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the PortalLink.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When the portal link has been created regardless of errors, this field<br />is used to persist the error message encountered during admission |  |  |


#### Type



Type defines the specification of a PortalLink resource.
A PortalLink attaches an external navigation link to exactly one of a
Portal (portalRef) or an API (apiRef) at a chosen location in the owning
resource's navigation hierarchy.



_Appears in:_
- [PortalLinkSpec](#portallinkspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Display name of the link. |  | Required: \{\} <br /> |
| `href` _string_ | The URL this link points to. |  | Required: \{\} <br /> |
| `location` _string_ | The path in the owning resource's navigation hierarchy where this link<br />should appear. The link is only visible if this matches a path defined<br />in the Portal's or API's navigation. |  | Optional: \{\} <br />Pattern: `^/` <br /> |
| `order` _integer_ | Optional display order of this link relative to its siblings at the<br />same location. |  | Optional: \{\} <br /> |
| `visibility` _[Visibility](#visibility)_ | Whether this entry is shown to anonymous visitors of the portal.<br />Left unset, APIM resolves it: the entry inherits the visibility of its<br />parent folder, and a root entry defaults to PUBLIC. A PUBLIC entry under<br />a PRIVATE parent is rejected. |  | Enum: [PUBLIC PRIVATE] <br />Optional: \{\} <br /> |
| `portalRef` _[NamespacedName](#namespacedname)_ | Reference to the Portal this link is attached to.<br />Mutually exclusive with apiRef; exactly one of the two must be set. |  | Optional: \{\} <br /> |
| `apiRef` _[NamespacedName](#namespacedname)_ | Reference to the API this link is attached to. Only v4 APIs<br />(ApiV4Definition) are supported by the next-gen portal; the referenced<br />kind defaults to ApiV4Definition when left empty.<br />Mutually exclusive with portalRef; exactly one of the two must be set. |  | Optional: \{\} <br /> |



## gravitee.io/v1alpha1/portallisting




#### ApiEntry



ApiEntry places one API at a location in the portal's navigation.



_Appears in:_
- [PortalListingSpec](#portallistingspec)
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `ref` _[NamespacedName](#namespacedname)_ | Reference to the API to publish. Only v4 APIs (ApiV4Definition) are<br />supported by the next-gen portal; the referenced kind defaults to<br />ApiV4Definition when left empty. |  | Required: \{\} <br /> |
| `location` _string_ | The path in the portal's navigation where this API should appear.<br />The API is only visible on the portal if this matches a path defined<br />in the Portal's navigation. |  | Pattern: `^/` <br />Required: \{\} <br /> |
| `order` _integer_ | Optional display order of this API relative to its siblings at the same<br />location. The position in the list is also preserved. |  | Optional: \{\} <br /> |
| `visibility` _[Visibility](#visibility)_ | Whether this entry is shown to anonymous visitors of the portal.<br />Left unset, APIM resolves it: the entry inherits the visibility of its<br />parent folder, and a root entry defaults to PUBLIC. A PUBLIC entry under<br />a PRIVATE parent is rejected. |  | Enum: [PUBLIC PRIVATE] <br />Optional: \{\} <br /> |


#### Status







_Appears in:_
- [PortalListingStatus](#portallistingstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the PortalListing in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the PortalListing.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When the portal listing has been created regardless of errors, this field<br />is used to persist the error message encountered during admission |  |  |


#### Type



Type defines the specification of a PortalListing resource.
It publishes one or more APIs to a portal at chosen locations in the
portal's navigation hierarchy.



_Appears in:_
- [PortalListingSpec](#portallistingspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `portalRef` _[NamespacedName](#namespacedname)_ | Reference to the Portal this listing publishes APIs to. |  | Required: \{\} <br /> |
| `apis` _[ApiEntry](#apientry) array_ | The APIs to publish to the portal, each at a chosen location in the<br />portal's navigation. The order of entries in the list is preserved and<br />also determines display order relative to siblings sharing the same<br />location when no explicit order is set. |  | MinItems: 1 <br />Required: \{\} <br /> |



## gravitee.io/v1alpha1/portaltheme




#### Background



Background holds the background colors of a next-gen portal theme.



_Appears in:_
- [Color](#color)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `page` _string_ | Background color of the portal pages. |  | Optional: \{\} <br /> |
| `card` _string_ | Background color of the cards displayed on the portal pages. |  | Optional: \{\} <br /> |


#### Color



Color is the color palette applied to the next-gen portal.



_Appears in:_
- [Definition](#definition)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `primary` _string_ |  |  | Optional: \{\} <br /> |
| `secondary` _string_ |  |  | Optional: \{\} <br /> |
| `tertiary` _string_ |  |  | Optional: \{\} <br /> |
| `error` _string_ | Color used to highlight errors on the portal. |  | Optional: \{\} <br /> |
| `background` _[Background](#background)_ |  |  | Optional: \{\} <br /> |


#### Definition



Definition is the next-gen portal theme definition. Leaving a section unset
leaves the corresponding APIM defaults in place.



_Appears in:_
- [PortalThemeSpec](#portalthemespec)
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `customCss` _string_ | Custom CSS appended to the portal stylesheet. |  | Optional: \{\} <br /> |
| `font` _[Font](#font)_ |  |  | Optional: \{\} <br /> |
| `color` _[Color](#color)_ |  |  | Optional: \{\} <br /> |


#### Font



Font is the typography applied to the next-gen portal.



_Appears in:_
- [Definition](#definition)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `fontFamily` _string_ | CSS font-family stack, e.g. `"Inter", sans-serif`. The console matches its own<br />list of stacks exactly, so a bare family name leaves its font selector empty. |  | Optional: \{\} <br /> |


#### Status







_Appears in:_
- [PortalThemeStatus](#portalthemestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the PortalTheme in the Gravitee API Management instance |  | Optional: \{\} <br /> |
| `organizationId` _string_ | The organization ID defined in the management context |  | Optional: \{\} <br /> |
| `environmentId` _string_ | The environment ID defined in the management context |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the PortalTheme.<br />Known condition types are:<br />* "Accepted"<br />* "ResolvedRefs" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `errors` _[Errors](#errors)_ | When theme has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |


#### Type



Type defines the specification of a PortalTheme resource.
Images are inline data URIs, as the console produces on upload.



_Appears in:_
- [PortalThemeSpec](#portalthemespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Display name of the theme. |  | Required: \{\} <br /> |
| `definition` _[Definition](#definition)_ | The look and feel applied to the portal. |  | Required: \{\} <br /> |
| `logo` _string_ | Logo displayed in the portal header. |  | Optional: \{\} <br /> |
| `optionalLogo` _string_ | Alternate logo, used where the main logo does not fit. |  | Optional: \{\} <br /> |
| `favicon` _string_ | Icon displayed by the browser for the portal. |  | Optional: \{\} <br /> |
| `backgroundImage` _string_ | Image displayed behind the portal header. |  | Optional: \{\} <br /> |



## gravitee.io/v1alpha1/refs




#### NamespacedName







_Appears in:_
- [AMApplicationSpec](#amapplicationspec)
- [AMCertificateSpec](#amcertificatespec)
- [AMClientSecretSpec](#amclientsecretspec)
- [AMIdentityProviderSpec](#amidentityproviderspec)
- [AMReporterSpec](#amreporterspec)
- [AMSecurityDomainSpec](#amsecuritydomainspec)
- [ApiBase](#apibase)
- [ApiDefinitionV2Spec](#apidefinitionv2spec)
- [ApiEntry](#apientry)
- [ApiRef](#apiref)
- [ApiV4DefinitionSpec](#apiv4definitionspec)
- [Application](#application)
- [ApplicationIdentityProvider](#applicationidentityprovider)
- [ApplicationSpec](#applicationspec)
- [Auth](#auth)
- [Auth](#auth)
- [AuthzEntitySpec](#authzentityspec)
- [AuthzPdpSpec](#authzpdpspec)
- [AuthzPolicySpec](#authzpolicyspec)
- [AuthzSchemaSpec](#authzschemaspec)
- [CatalogMcpServerSpec](#catalogmcpserverspec)
- [Certificate](#certificate)
- [Cloud](#cloud)
- [Console](#console)
- [DictionarySpec](#dictionaryspec)
- [DocumentationSpec](#documentationspec)
- [FlowStep](#flowstep)
- [GroupSpec](#groupspec)
- [IdentityProvider](#identityprovider)
- [McpProxySpec](#mcpproxyspec)
- [PortalLinkSpec](#portallinkspec)
- [PortalListingSpec](#portallistingspec)
- [PortalSpec](#portalspec)
- [PortalThemeSpec](#portalthemespec)
- [Reporter](#reporter)
- [ResourceOrRef](#resourceorref)
- [SharedPolicyGroupSpec](#sharedpolicygroupspec)
- [StudioTool](#studiotool)
- [StudioUpstreamAuth](#studioupstreamauth)
- [SubscriptionSpec](#subscriptionspec)
- [Target](#target)
- [Type](#type)
- [Type](#type)
- [Type](#type)
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  |  |
| `namespace` _string_ |  |  | Optional: \{\} <br /> |
| `kind` _string_ |  |  | Optional: \{\} <br /> |



## gravitee.io/v1alpha1/reporter

Package reporter provides primitives to interact with the openapi HTTP API.

Code generated by github.com/oapi-codegen/oapi-codegen/v2 version v2.8.0 DO NOT EDIT.




#### Reporter



Reporter A reporter managed under a domain by the Automation API. Reporters persist audit events to a backend. The key field is the stable, immutable identity used for idempotent create-or-update.



_Appears in:_
- [AMReporterSpec](#amreporterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `attributeMappingEventTypes` _string array_ | AttributeMappingEventTypes Audit event types the attribute mappings apply to. Empty means every event type. Ignored when system is true. |  | Optional: \{\} <br /> |
| `attributeMappings` _[ReporterAttributeMapping](#reporterattributemapping) array_ | AttributeMappings Additional attributes exported alongside the regular audit payload. Each entry pairs an expression read from the audit context with the field name its value is exported under. Ignored when system is true; a system reporter exports no additional attributes. |  | Optional: \{\} <br /> |
| `configuration` _[GenericStringMap](#genericstringmap)_ | Configuration Plugin-specific configuration, a free-form object sent to AM as a JSON string. Its shape is defined by the reporter type. |  | Optional: \{\} <br /> |
| `domainRef` _[NamespacedName](#namespacedname)_ | DomainRef Domain CRD reference |  | Required: \{\} <br /> |
| `enabled` _boolean_ | Enabled Whether the reporter is enabled.<br />Defaults to true. | true | Optional: \{\} <br /> |
| `name` _string_ | Name Human-readable name of the reporter. |  | MaxLength: 255 <br />MinLength: 1 <br />Optional: \{\} <br /> |
| `system` _boolean_ | System Whether this is the domain's system reporter. Immutable after creation. When true, only domainRef is required; the reporter is built from the domains.reporters.default.* system settings and the name, type, configuration, attributeMappings and attributeMappingEventTypes fields are ignored.<br />Defaults to false. | false | Optional: \{\} <br /> |
| `type` _string_ | Type Reporter plugin type identifier. Immutable after creation. |  | Optional: \{\} <br /> |


#### ReporterAttributeMapping



ReporterAttributeMapping Exports one additional attribute, read from the audit context by expression, under a chosen field name.



_Appears in:_
- [AMReporterSpec](#amreporterspec)
- [Reporter](#reporter)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `exportedName` _string_ | ExportedName The name the evaluated value takes on the exported payload. |  | Optional: \{\} <br /> |
| `expression` _string_ | Expression Expression evaluated against the audit context. |  | Optional: \{\} <br /> |



## gravitee.io/v1alpha1/sharedpolicygroups




#### ApiType

_Underlying type:_ _string_



_Validation:_
- Enum: [MESSAGE PROXY]

_Appears in:_
- [SharedPolicyGroup](#sharedpolicygroup)



#### FlowPhase

_Underlying type:_ _string_



_Validation:_
- Enum: [REQUEST RESPONSE PUBLISH SUBSCRIBE]

_Appears in:_
- [SharedPolicyGroup](#sharedpolicygroup)



#### SharedPolicyGroup







_Appears in:_
- [SharedPolicyGroupSpec](#sharedpolicygroupspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hrid` _string_ |  |  |  |
| `crossId` _string_ | CrossID to export SharedPolicyGroup into different environments |  |  |
| `name` _string_ | SharedPolicyGroup name |  | Required: \{\} <br /> |
| `description` _string_ | SharedPolicyGroup description |  |  |
| `prerequisiteMessage` _string_ | SharedPolicyGroup prerequisite Message |  |  |
| `apiType` _[ApiType](#apitype)_ | Specify the SharedPolicyGroup ApiType |  | Enum: [MESSAGE PROXY] <br />Required: \{\} <br /> |
| `phase` _[FlowPhase](#flowphase)_ | SharedPolicyGroup phase (REQUEST;RESPONSE;INTERACT;CONNECT;PUBLISH;SUBSCRIBE) |  | Enum: [REQUEST RESPONSE PUBLISH SUBSCRIBE] <br />Required: \{\} <br /> |
| `steps` _[Step](#step) array_ | SharedPolicyGroup Steps |  |  |


#### Status







_Appears in:_
- [SharedPolicyGroupSpecStatus](#sharedpolicygroupspecstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `organizationId` _string_ | The organization ID, if a management context has been defined to sync with an APIM instance |  |  |
| `environmentId` _string_ | The environment ID, if a management context has been defined to sync with an APIM instance |  |  |
| `crossId` _string_ | The Cross ID is used to identify an SharedPolicyGroup that has been promoted from one environment to another. |  |  |
| `id` _string_ | The ID is used to identify an SharedPolicyGroup which is unique in any environment. |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#condition-v1-meta) array_ | Conditions describe the current conditions of the SharedPolicyGroup.<br />Known condition types are:<br />* "Accepted" | \{  \} | MaxItems: 8 <br />Optional: \{\} <br /> |
| `processingStatus` _[ProcessingStatus](#processingstatus)_ | The processing status of the SharedPolicyGroup. *** DEPRECATED ***<br />The value is `Completed` if the sync with APIM succeeded, Failed otherwise. |  |  |
| `errors` _[Errors](#errors)_ | When SharedPolicyGroup has been created regardless of errors, this field is<br />used to persist the error message encountered during admission |  |  |


#### Step







_Appears in:_
- [SharedPolicyGroup](#sharedpolicygroup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Indicate if this FlowStep is enabled or not | true |  |
| `policy` _string_ | FlowStep policy |  | Optional: \{\} <br /> |
| `name` _string_ | FlowStep name |  | Optional: \{\} <br /> |
| `description` _string_ | FlowStep description |  | Optional: \{\} <br /> |
| `configuration` _[GenericStringMap](#genericstringmap)_ | FlowStep configuration is a map of arbitrary key-values |  | Optional: \{\} <br /> |
| `condition` _string_ | FlowStep condition |  | Optional: \{\} <br /> |
| `messageCondition` _string_ | FlowStep message condition, evaluated on each message (MESSAGE API type) |  | Optional: \{\} <br /> |



## gravitee.io/v1alpha1/status




#### Errors







_Appears in:_
- [ApiDefinitionStatus](#apidefinitionstatus)
- [ApiStatus](#apistatus)
- [ApiV4DefinitionStatus](#apiv4definitionstatus)
- [ApplicationStatus](#applicationstatus)
- [AuthzEntityStatus](#authzentitystatus)
- [AuthzPdpStatus](#authzpdpstatus)
- [AuthzPolicyStatus](#authzpolicystatus)
- [AuthzSchemaStatus](#authzschemastatus)
- [AutomationStatus](#automationstatus)
- [CatalogMcpServerStatus](#catalogmcpserverstatus)
- [DictionaryStatus](#dictionarystatus)
- [DocumentationStatus](#documentationstatus)
- [GroupStatus](#groupstatus)
- [McpProxyStatus](#mcpproxystatus)
- [PortalLinkStatus](#portallinkstatus)
- [PortalListingStatus](#portallistingstatus)
- [PortalStatus](#portalstatus)
- [PortalThemeStatus](#portalthemestatus)
- [SharedPolicyGroupSpecStatus](#sharedpolicygroupspecstatus)
- [Status](#status)
- [Status](#status)
- [Status](#status)
- [Status](#status)
- [Status](#status)
- [Status](#status)
- [Status](#status)
- [Status](#status)
- [Status](#status)
- [Status](#status)
- [Status](#status)
- [Status](#status)
- [Status](#status)
- [Status](#status)
- [Status](#status)
- [Status](#status)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `warning` _string array_ | warning errors do not block object reconciliation,<br />most of the time because the value is ignored or defaulted<br />when the API gets synced with APIM |  |  |
| `severe` _string array_ | severe errors do not pass admission and will block reconcile<br />hence, this field should always be during the admission phase<br />and is very unlikely to be persisted in the status |  |  |



## gravitee.io/v1alpha1/subscription




#### ApiKeySpec







_Appears in:_
- [SubscriptionSpec](#subscriptionspec)
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ |  |  | MaxLength: 256 <br />MinLength: 32 <br />Required: \{\} <br /> |
| `expireAt` _string_ |  |  | Format: date-time <br />Optional: \{\} <br /> |




#### AutomationApiKeySpec







_Appears in:_
- [AutomationSubscription](#automationsubscription)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ |  |  |  |
| `expireAt` _string_ |  |  |  |




#### ConsumerConfiguration







_Appears in:_
- [AutomationSubscription](#automationsubscription)
- [SubscriptionSpec](#subscriptionspec)
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `entrypointId` _string_ |  |  | Required: \{\} <br /> |
| `channel` _string_ |  |  | Optional: \{\} <br /> |
| `entrypointConfiguration` _[GenericStringMap](#genericstringmap)_ |  |  | Optional: \{\} <br /> |




#### Type







_Appears in:_
- [SubscriptionSpec](#subscriptionspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `api` _[NamespacedName](#namespacedname)_ |  |  | Required: \{\} <br /> |
| `application` _[NamespacedName](#namespacedname)_ |  |  | Required: \{\} <br /> |
| `plan` _string_ |  |  | Required: \{\} <br /> |
| `endingAt` _string_ |  |  | Format: date-time <br />Optional: \{\} <br /> |
| `metadata` _object (keys:string, values:string)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `apiKeys` _[ApiKeySpec](#apikeyspec) array_ |  |  | Optional: \{\} <br /> |
| `consumerConfiguration` _[ConsumerConfiguration](#consumerconfiguration)_ |  |  | Optional: \{\} <br /> |



## gravitee.io/v1alpha1/utils




#### GenericStringMap







_Appears in:_
- [AMApplicationSpec](#amapplicationspec)
- [AMCertificateSpec](#amcertificatespec)
- [AMIdentityProviderSpec](#amidentityproviderspec)
- [AMReporterSpec](#amreporterspec)
- [Application](#application)
- [ApplicationOAuthSettings](#applicationoauthsettings)
- [AssessmentSettings](#assessmentsettings)
- [AuthzEntitySpec](#authzentityspec)
- [Certificate](#certificate)
- [ConsumerConfiguration](#consumerconfiguration)
- [DynamicPropertyService](#dynamicpropertyservice)
- [Endpoint](#endpoint)
- [EndpointDiscoveryService](#endpointdiscoveryservice)
- [EndpointGroup](#endpointgroup)
- [Entrypoint](#entrypoint)
- [FlowSelector](#flowselector)
- [FlowStep](#flowstep)
- [FlowStep](#flowstep)
- [FlowStep](#flowstep)
- [GenericListener](#genericlistener)
- [GraviteeConfig](#graviteeconfig)
- [IdentityProvider](#identityprovider)
- [PageSource](#pagesource)
- [PlanSecurity](#plansecurity)
- [Plugin](#plugin)
- [Policy](#policy)
- [Reporter](#reporter)
- [Resource](#resource)
- [Service](#service)
- [Step](#step)
- [Type](#type)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `Object` _object (keys:string, values:[interface{}](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.32/#interface{}-unstructured-v1))_ | Object is a JSON compatible map with string, float, int, bool, []interface\{\}, or<br />map[string]interface\{\}<br />children. |  |  |



## gravitee.io/v1alpha1/v2






#### Api







_Appears in:_
- [ApiDefinitionV2Spec](#apidefinitionv2spec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `description` _string_ | API description |  |  |
| `definition_context` _[DefinitionContext](#definitioncontext)_ | The definition context is used to inform a management API instance that this API definition<br />is managed using a kubernetes operator |  | Optional: \{\} <br /> |
| `lifecycle_state` _[LifecycleState](#lifecyclestate)_ | API life cycle state can be one of the values CREATED, PUBLISHED, UNPUBLISHED, DEPRECATED, ARCHIVED | CREATED | Enum: [CREATED PUBLISHED UNPUBLISHED DEPRECATED ARCHIVED] <br /> |
| `deployedAt` _integer_ | Shows the time that the API is deployed |  | Optional: \{\} <br /> |
| `gravitee` _[DefinitionVersion](#definitionversion)_ | The definition version of the API. For v1alpha1 resources, this field should always set to `2.0.0`. | 2.0.0 |  |
| `flow_mode` _[FlowMode](#flowmode)_ | The flow mode of the API. The value is either `DEFAULT` or `BEST_MATCH`. | DEFAULT | Enum: [DEFAULT BEST_MATCH] <br /> |
| `proxy` _[Proxy](#proxy)_ | The proxy of the API that specifies its VirtualHosts and Groups. |  |  |
| `services` _[Services](#services)_ | Contains different services for the API (EndpointDiscovery, HealthCheck ...) |  |  |
| `flows` _[Flow](#flow) array_ | The flow of the API | \{  \} | Optional: \{\} <br /> |
| `path_mappings` _string array_ | API Path mapping |  | Optional: \{\} <br /> |
| `plans` _[Plan](#plan) array_ | API plans | \{  \} | Optional: \{\} <br /> |
| `response_templates` _[ResponseTemplate](#responsetemplate)_ | A list of Response Templates for the API |  | Optional: \{\} <br /> |
| `members` _Member array_ | List of members associated with the API |  | Optional: \{\} <br /> |
| `pages` _[map[string]*Page](#map[string]*page)_ | A map of pages objects.<br />Keys uniquely identify pages and are used to keep them in sync<br />with APIM when using a management context.<br />Renaming a key is the equivalent of deleting the page and recreating<br />it holding a new ID in APIM. |  | Optional: \{\} <br /> |
| `execution_mode` _string_ | Execution mode that eventually runs the API in the gateway | v4-emulation-engine | Enum: [v3 v4-emulation-engine] <br /> |
| `consoleNotificationConfiguration` _[ConsoleNotificationConfiguration](#consolenotificationconfiguration)_ | ConsoleNotification struct sent to the mAPI, not part of the CRD spec. |  |  |


#### Consumer







_Appears in:_
- [Flow](#flow)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `consumerType` _[ConsumerType](#consumertype)_ | Consumer type (possible values TAG) |  |  |
| `consumerId` _string_ | Consumer ID |  | Optional: \{\} <br /> |


#### ConsumerType

_Underlying type:_ _integer_





_Appears in:_
- [Consumer](#consumer)



#### DefinitionContext







_Appears in:_
- [Api](#api)
- [ApiDefinitionV2Spec](#apidefinitionv2spec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `origin` _string_ |  | kubernetes |  |
| `mode` _string_ |  | fully_managed |  |
| `syncFrom` _string_ |  | kubernetes |  |


#### DynamicPropertyProvider

_Underlying type:_ _string_



_Validation:_
- Enum: [HTTP]

_Appears in:_
- [DynamicPropertyService](#dynamicpropertyservice)

| Field | Description |
| --- | --- |
| `HTTP` |  |


#### DynamicPropertyService







_Appears in:_
- [Services](#services)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `provider` _[DynamicPropertyProvider](#dynamicpropertyprovider)_ |  |  | Enum: [HTTP] <br /> |
| `configuration` _[GenericStringMap](#genericstringmap)_ | Configuration, arbitrary map of key-values |  | Optional: \{\} <br /> |


#### Endpoint







_Appears in:_
- [EndpointGroup](#endpointgroup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name of the endpoint |  | Optional: \{\} <br /> |
| `target` _string_ | The end target of this endpoint (backend) |  | Optional: \{\} <br /> |
| `weight` _integer_ | Endpoint weight used for load-balancing |  | Optional: \{\} <br /> |
| `backup` _boolean_ | Indicate that this ia a back-end endpoint |  | Optional: \{\} <br /> |
| `tenants` _string array_ | The endpoint tenants | \{  \} | Optional: \{\} <br /> |
| `type` _[EndpointType](#endpointtype)_ | The type of endpoint (HttpEndpointType or GrpcEndpointType) |  |  |
| `inherit` _boolean_ | Is endpoint inherited or not |  | Optional: \{\} <br /> |
| `proxy` _[HttpProxy](#httpproxy)_ | Configure the HTTP Proxy settings to reach target if needed |  |  |
| `http` _[HttpClientOptions](#httpclientoptions)_ | Custom HTTP client options used for this endpoint |  |  |
| `ssl` _[HttpClientSslOptions](#httpclientssloptions)_ | Custom HTTP SSL client options used for this endpoint |  |  |
| `headers` _[HttpHeader](#httpheader) array_ | List of headers for this endpoint | \{  \} | Optional: \{\} <br /> |
| `healthcheck` _[EndpointHealthCheckService](#endpointhealthcheckservice)_ | Specify EndpointHealthCheck service settings |  |  |


#### EndpointDiscoveryService







_Appears in:_
- [Services](#services)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `provider` _string_ | Provider name |  | Optional: \{\} <br /> |
| `configuration` _[GenericStringMap](#genericstringmap)_ | Configuration, arbitrary map of key-values |  | Optional: \{\} <br /> |
| `secondary` _boolean_ | Is it secondary or not? |  | Optional: \{\} <br /> |
| `tenants` _string array_ | List of tenants | \{  \} | Optional: \{\} <br /> |


#### EndpointGroup







_Appears in:_
- [Proxy](#proxy)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | EndpointGroup name |  | Optional: \{\} <br /> |
| `endpoints` _[Endpoint](#endpoint) array_ | List of Endpoints belonging to this group |  | Optional: \{\} <br /> |
| `load_balancing` _[LoadBalancer](#loadbalancer)_ | The LoadBalancer Type |  |  |
| `services` _[Services](#services)_ | Specify different Endpoint Services |  |  |
| `proxy` _[HttpProxy](#httpproxy)_ | Configure the HTTP Proxy settings for this EndpointGroup if needed |  |  |
| `http` _[HttpClientOptions](#httpclientoptions)_ | Custom HTTP SSL client options used for this EndpointGroup |  |  |
| `ssl` _[HttpClientSslOptions](#httpclientssloptions)_ | Custom HTTP SSL client options used for this EndpointGroup |  |  |
| `headers` _map[string]string_ | List of headers needed for this EndpointGroup |  | Optional: \{\} <br /> |


#### EndpointHealthCheckService







_Appears in:_
- [Endpoint](#endpoint)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `inherit` _boolean_ |  | false | Optional: \{\} <br /> |


#### EndpointType

_Underlying type:_ _string_





_Appears in:_
- [Endpoint](#endpoint)

| Field | Description |
| --- | --- |
| `http` |  |
| `grpc` |  |


#### Failover







_Appears in:_
- [Proxy](#proxy)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `maxAttempts` _integer_ | Maximum number of attempts |  | Optional: \{\} <br /> |
| `retryTimeout` _integer_ | Retry timeout |  | Optional: \{\} <br /> |
| `cases` _[FailoverCase](#failovercase) array_ | List of Failover cases |  | Optional: \{\} <br /> |


#### FailoverCase

_Underlying type:_ _string_





_Appears in:_
- [Failover](#failover)



#### Flow







_Appears in:_
- [Api](#api)
- [ApiDefinitionV2Spec](#apidefinitionv2spec)
- [Plan](#plan)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | Flow ID |  |  |
| `name` _string_ | Flow name |  | Optional: \{\} <br /> |
| `path-operator` _[PathOperator](#pathoperator)_ | List of path operators |  |  |
| `pre` _[FlowStep](#flowstep) array_ | Flow pre step | \{  \} | Optional: \{\} <br /> |
| `post` _[FlowStep](#flowstep) array_ | Flow post step | \{  \} | Optional: \{\} <br /> |
| `enabled` _boolean_ | Indicate if this flow is enabled or disabled | true |  |
| `methods` _[HttpMethod](#httpmethod) array_ | A list of methods  for this flow (GET;POST;PUT;PATCH;DELETE;OPTIONS;HEAD;CONNECT;TRACE;OTHER) | \{  \} | Optional: \{\} <br /> |
| `condition` _string_ | Flow condition |  | Optional: \{\} <br /> |
| `consumers` _[Consumer](#consumer) array_ | List of the consumers of this Flow | \{  \} | Optional: \{\} <br /> |


#### FlowMode

_Underlying type:_ _string_



_Validation:_
- Enum: [DEFAULT BEST_MATCH]

_Appears in:_
- [Api](#api)
- [ApiDefinitionV2Spec](#apidefinitionv2spec)



#### HealthCheckRequest







_Appears in:_
- [HealthCheckStep](#healthcheckstep)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `path` _string_ | The path of the endpoint handling the health check request |  | Optional: \{\} <br /> |
| `method` _[HttpMethod](#httpmethod)_ | The HTTP method to use when issuing the health check request |  | Enum: [GET POST PUT PATCH DELETE OPTIONS HEAD CONNECT TRACE OTHER] <br /> |
| `headers` _[HttpHeader](#httpheader) array_ | List of HTTP headers to include in the health check request | \{  \} | Optional: \{\} <br /> |
| `body` _string_ | Health Check Request Body |  | Optional: \{\} <br /> |
| `fromRoot` _boolean_ | If true, the health check request will be issued without prepending the context path of the API. |  |  |


#### HealthCheckResponse







_Appears in:_
- [HealthCheckStep](#healthcheckstep)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `assertions` _string array_ |  |  | Optional: \{\} <br /> |


#### HealthCheckService







_Appears in:_
- [EndpointHealthCheckService](#endpointhealthcheckservice)
- [Services](#services)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `steps` _[HealthCheckStep](#healthcheckstep) array_ | List of health check steps | \{  \} | Optional: \{\} <br /> |


#### HealthCheckStep







_Appears in:_
- [HealthCheckService](#healthcheckservice)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Health Check Step Name |  | Optional: \{\} <br /> |
| `request` _[HealthCheckRequest](#healthcheckrequest)_ | Health Check Step Request |  |  |
| `response` _[HealthCheckResponse](#healthcheckresponse)_ | Health Check Step Response |  |  |


#### LoadBalancer







_Appears in:_
- [EndpointGroup](#endpointgroup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[LoadBalancerType](#loadbalancertype)_ | Type of the LoadBalancer (RoundRobin, Random, WeightedRoundRobin, WeightedRandom) |  |  |


#### LoadBalancerType

_Underlying type:_ _string_





_Appears in:_
- [LoadBalancer](#loadbalancer)

| Field | Description |
| --- | --- |
| `ROUND_ROBIN` |  |
| `RANDOM` |  |
| `WEIGHTED_ROUND_ROBIN` |  |
| `WEIGHTED_RANDOM` |  |


#### Logging







_Appears in:_
- [Analytics](#analytics)
- [Proxy](#proxy)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `mode` _[LoggingMode](#loggingmode)_ | The logging mode.<br />CLIENT identifies the inbound request issued to the gateway,<br />while PROXY identifies the request issued to the upstream service. |  | Enum: [NONE CLIENT PROXY CLIENT_PROXY] <br /> |
| `scope` _[LoggingScope](#loggingscope)_ | The logging scope (which phase of the request roundtrip should be included in each log entry. |  | Enum: [NONE REQUEST RESPONSE REQUEST_RESPONSE] <br /> |
| `content` _[LoggingContent](#loggingcontent)_ | Which part of the request/response should be logged ? |  | Enum: [NONE HEADERS PAYLOADS HEADERS_PAYLOADS] <br /> |
| `condition` _string_ | The logging condition (supports EL expressions) |  | Optional: \{\} <br /> |


#### LoggingContent

_Underlying type:_ _string_



_Validation:_
- Enum: [NONE HEADERS PAYLOADS HEADERS_PAYLOADS]

_Appears in:_
- [Logging](#logging)



#### LoggingMode

_Underlying type:_ _string_



_Validation:_
- Enum: [NONE CLIENT PROXY CLIENT_PROXY]

_Appears in:_
- [Logging](#logging)



#### LoggingScope

_Underlying type:_ _string_



_Validation:_
- Enum: [NONE REQUEST RESPONSE REQUEST_RESPONSE]

_Appears in:_
- [Logging](#logging)



#### Page







_Appears in:_
- [Api](#api)
- [ApiDefinitionV2Spec](#apidefinitionv2spec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `accessControls` _[AccessControl](#accesscontrol) array_ | If the page is private, defines a set of user groups with access | \{  \} | Optional: \{\} <br /> |
| `excludedAccessControls` _boolean_ | if true, the references defined in the accessControls list will be<br />denied access instead of being granted |  | Optional: \{\} <br /> |




#### PathOperator







_Appears in:_
- [Flow](#flow)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `path` _string_ | Operator path |  | Optional: \{\} <br /> |
| `operator` _[Operator](#operator)_ | Operator (possible values STARTS_WITH or EQUALS) | STARTS_WITH | Enum: [STARTS_WITH EQUALS] <br /> |


#### Plan







_Appears in:_
- [Api](#api)
- [ApiDefinitionV2Spec](#apidefinitionv2spec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Plan name |  |  |
| `description` _string_ | Plan Description |  |  |
| `security` _string_ | Plan Security |  |  |
| `securityDefinition` _string_ | Plan Security definition |  | Optional: \{\} <br /> |
| `paths` _[map[string][]Rule](#map[string][]rule)_ | A map of different paths (alongside their Rules) for this Plan |  | Optional: \{\} <br /> |
| `api` _string_ | Specify the API associated with this plan |  | Optional: \{\} <br /> |
| `selection_rule` _string_ | Plan selection rule |  | Optional: \{\} <br /> |
| `flows` _[Flow](#flow) array_ | List of different flows for this Plan | \{  \} | Optional: \{\} <br /> |
| `excluded_groups` _string array_ | List of excluded groups for this plan | \{  \} | Optional: \{\} <br /> |


#### Policy







_Appears in:_
- [Rule](#rule)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Policy name |  | Optional: \{\} <br /> |
| `configuration` _[GenericStringMap](#genericstringmap)_ | Policy configuration is a map of arbitrary key-values |  | Optional: \{\} <br /> |


#### Proxy







_Appears in:_
- [Api](#api)
- [ApiDefinitionV2Spec](#apidefinitionv2spec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `virtual_hosts` _[VirtualHost](#virtualhost) array_ | list of Virtual hosts fot the proxy |  | Optional: \{\} <br /> |
| `groups` _[EndpointGroup](#endpointgroup) array_ | List of endpoint groups of the proxy | \{  \} | Optional: \{\} <br /> |
| `failover` _[Failover](#failover)_ | Proxy Failover |  |  |
| `cors` _[Cors](#cors)_ | Proxy Cors |  |  |
| `logging` _[Logging](#logging)_ | Logging |  |  |
| `strip_context_path` _boolean_ | Strip Context Path |  | Optional: \{\} <br /> |
| `preserve_host` _boolean_ | Preserve Host |  | Optional: \{\} <br /> |


#### Rule







_Appears in:_
- [Path](#path)
- [Plan](#plan)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `methods` _[HttpMethod](#httpmethod) array_ | List of http methods for this Rule (GET;POST;PUT;PATCH;DELETE;OPTIONS;HEAD;CONNECT;TRACE;OTHER) |  | Optional: \{\} <br /> |
| `policy` _[Policy](#policy)_ | Rule policy |  |  |
| `description` _string_ | Rule description |  | Optional: \{\} <br /> |
| `enabled` _boolean_ | Indicate if the Rule is enabled or not |  | Optional: \{\} <br /> |


#### Sampling







_Appears in:_
- [Analytics](#analytics)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[SamplingType](#samplingtype)_ | The sampling type to use |  |  |
| `value` _string_ | Sampling Value |  |  |


#### SamplingType

_Underlying type:_ _string_





_Appears in:_
- [Sampling](#sampling)



#### ScheduledService







_Appears in:_
- [DynamicPropertyService](#dynamicpropertyservice)
- [HealthCheckService](#healthcheckservice)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `schedule` _string_ |  |  | Optional: \{\} <br /> |


#### Service







_Appears in:_
- [EndpointDiscoveryService](#endpointdiscoveryservice)
- [ScheduledService](#scheduledservice)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Service name |  | Optional: \{\} <br /> |
| `enabled` _boolean_ | Is service enabled or not? | false | Optional: \{\} <br /> |


#### Services







_Appears in:_
- [Api](#api)
- [ApiDefinitionV2Spec](#apidefinitionv2spec)
- [EndpointGroup](#endpointgroup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `discovery` _[EndpointDiscoveryService](#endpointdiscoveryservice)_ | Endpoint Discovery Service |  |  |
| `health-check` _[HealthCheckService](#healthcheckservice)_ | Health Check Service |  |  |
| `dynamic-property` _[DynamicPropertyService](#dynamicpropertyservice)_ | Dynamic Property Service |  |  |


#### VirtualHost







_Appears in:_
- [Proxy](#proxy)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `host` _string_ | Host name |  | Optional: \{\} <br /> |
| `path` _string_ | Path |  | Optional: \{\} <br /> |
| `override_entrypoint` _boolean_ | Indicate if Entrypoint should be overridden or not |  | Optional: \{\} <br /> |



## gravitee.io/v1alpha1/v4




#### AbstractListener







_Appears in:_
- [HttpListener](#httplistener)
- [KafkaListener](#kafkalistener)
- [SubscriptionListener](#subscriptionlistener)
- [TCPListener](#tcplistener)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[ListenerType](#listenertype)_ |  | HTTP | Enum: [HTTP SUBSCRIPTION TCP KAFKA] <br />Required: \{\} <br /> |
| `entrypoints` _[Entrypoint](#entrypoint) array_ |  |  | Required: \{\} <br /> |
| `servers` _string array_ |  |  | Optional: \{\} <br /> |


#### Analytics







_Appears in:_
- [V4BaseApi](#v4baseapi)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Analytics Enabled or not? | true |  |
| `reporterMetricsEnabled` _boolean_ | Enable the connection-metrics reporter on the gateway.<br />Only applicable to Native v4 APIs. |  | Optional: \{\} <br /> |
| `connectionEvents` _[ConnectionEvent](#connectionevent)_ | Native v4 only. Unset reports CONNECTED and ERROR, an empty list reports none |  | Enum: [CONNECTED DISCONNECTED ERROR] <br />Optional: \{\} <br /> |
| `otelLogs` _[OtelLogs](#otellogs)_ | OpenTelemetry log export configuration. |  | Optional: \{\} <br /> |
| `sampling` _[Sampling](#sampling)_ | Analytics Sampling |  |  |
| `logging` _[Logging](#logging)_ | Analytics Logging |  |  |
| `tracing` _[Tracing](#tracing)_ | Analytics Tracing |  |  |


#### Api







_Appears in:_
- [ApiV4DefinitionSpec](#apiv4definitionspec)
- [GatewayDefinitionApi](#gatewaydefinitionapi)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `pages` _[map[string]*Page](#map[string]*page)_ | A map of pages objects.<br />Keys uniquely identify pages and are used to keep them in sync<br />with APIM when using a management context.<br />Renaming a key is the equivalent of deleting the page and recreating<br />it holding a new ID in APIM. |  | Optional: \{\} <br /> |
| `plans` _[map[string]*Plan](#map[string]*plan)_ | A map of plan identifiers to plan<br />Keys uniquely identify plans and are used to keep them in sync<br />when using a management context. |  | Optional: \{\} <br /> |


#### ApiServices







_Appears in:_
- [V4BaseApi](#v4baseapi)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `dynamicProperty` _[Service](#service)_ | API dynamic property service |  |  |


#### ApiType

_Underlying type:_ _string_



_Validation:_
- Enum: [PROXY MESSAGE NATIVE LLM_PROXY MCP_PROXY A2A_PROXY]

_Appears in:_
- [V4BaseApi](#v4baseapi)



#### ApiV4LifecycleState

_Underlying type:_ _string_



_Validation:_
- Enum: [PUBLISHED UNPUBLISHED DEPRECATED ARCHIVED]

_Appears in:_
- [V4BaseApi](#v4baseapi)



#### AutomationConsoleNotification



AutomationConsoleNotification is the Automation API object to update notification settings for v4 APIs.



_Appears in:_
- [V4BaseApi](#v4baseapi)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `events` _string array_ |  |  |  |
| `groups` _string array_ |  |  |  |






#### ConnectionEvent

_Underlying type:_ _string_



_Validation:_
- Enum: [CONNECTED DISCONNECTED ERROR]

_Appears in:_
- [Analytics](#analytics)



#### DLQ







_Appears in:_
- [Entrypoint](#entrypoint)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `endpoint` _string_ | The endpoint to use when a message should be sent to the dead letter queue. |  | Optional: \{\} <br /> |


#### DefinitionContext







_Appears in:_
- [V4BaseApi](#v4baseapi)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `origin` _[DefinitionContextOrigin](#definitioncontextorigin)_ | The definition context origin where the API definition is managed.<br />The value is always `KUBERNETES` for an API managed by the operator. | KUBERNETES | Enum: [KUBERNETES] <br /> |
| `syncFrom` _[DefinitionContextOrigin](#definitioncontextorigin)_ | The syncFrom field defines where the gateways should source the API definition from.<br />If the value is `MANAGEMENT`, the API definition will be sourced from an APIM instance.<br />This means that the API definition *must* hold a context reference in that case.<br />Setting the value to `MANAGEMENT` allows to make an API definition available on<br />gateways deployed across multiple clusters / regions.<br />If the value is `KUBERNETES`, the API definition will be sourced from a config map.<br />This means that only gateways deployed in the same cluster will be able to sync the API definition. | MANAGEMENT | Enum: [KUBERNETES MANAGEMENT] <br /> |




#### DefinitionContextOrigin

_Underlying type:_ _string_





_Appears in:_
- [DefinitionContext](#definitioncontext)

| Field | Description |
| --- | --- |
| `FULLY_MANAGED` |  |
| `KUBERNETES` |  |
| `MANAGEMENT` |  |


#### DefinitionVersion

_Underlying type:_ _string_





_Appears in:_
- [Plan](#plan)

| Field | Description |
| --- | --- |
| `V4` |  |


#### Endpoint







_Appears in:_
- [EndpointGroup](#endpointgroup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | The endpoint name (this value should be unique across endpoints) |  | Optional: \{\} <br /> |
| `type` _string_ | Endpoint Type |  | Required: \{\} <br /> |
| `weight` _integer_ | Endpoint Weight |  | Optional: \{\} <br /> |
| `inheritConfiguration` _boolean_ | Should endpoint group configuration be inherited or not ? |  |  |
| `configuration` _[GenericStringMap](#genericstringmap)_ | Endpoint Configuration, arbitrary map of key-values |  | Optional: \{\} <br /> |
| `sharedConfigurationOverride` _[GenericStringMap](#genericstringmap)_ | Endpoint Configuration Override, arbitrary map of key-values |  | Optional: \{\} <br /> |
| `services` _[EndpointServices](#endpointservices)_ | Endpoint Services |  |  |
| `secondary` _boolean_ | Endpoint is secondary or not? | false | Optional: \{\} <br /> |
| `tenants` _string array_ | List of endpoint tenants | \{  \} | Optional: \{\} <br /> |


#### EndpointGroup







_Appears in:_
- [V4BaseApi](#v4baseapi)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Endpoint group name |  | Required: \{\} <br /> |
| `type` _string_ | Endpoint group type |  | Optional: \{\} <br /> |
| `loadBalancer` _[LoadBalancer](#loadbalancer)_ | Endpoint group load balancer |  |  |
| `sharedConfiguration` _[GenericStringMap](#genericstringmap)_ | Endpoint group shared configuration, arbitrary map of key-values |  | Optional: \{\} <br /> |
| `endpoints` _[Endpoint](#endpoint) array_ | List of endpoint for the group | \{  \} | Optional: \{\} <br /> |
| `services` _[EndpointGroupServices](#endpointgroupservices)_ | Endpoint group services |  |  |
| `http` _[HttpClientOptions](#httpclientoptions)_ | Endpoint group http client options |  |  |
| `ssl` _[HttpClientSslOptions](#httpclientssloptions)_ | Endpoint group http client SSL options |  |  |
| `headers` _map[string]string_ | Endpoint group headers, arbitrary map of key-values |  | Optional: \{\} <br /> |


#### EndpointGroupServices







_Appears in:_
- [EndpointGroup](#endpointgroup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `discovery` _[Service](#service)_ | Endpoint group discovery service |  |  |
| `healthCheck` _[Service](#service)_ | Endpoint group health check service |  |  |


#### EndpointServices







_Appears in:_
- [Endpoint](#endpoint)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `healthCheck` _[Service](#service)_ | Health check service |  |  |






#### Entrypoint







_Appears in:_
- [AbstractListener](#abstractlistener)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _string_ |  |  | Required: \{\} <br /> |
| `qos` _[QosType](#qostype)_ |  | AUTO | Enum: [NONE AUTO AT_MOST_ONCE AT_LEAST_ONCE] <br />Optional: \{\} <br /> |
| `dlq` _[DLQ](#dlq)_ |  |  |  |
| `configuration` _[GenericStringMap](#genericstringmap)_ |  |  | Optional: \{\} <br /> |




#### Failover







_Appears in:_
- [V4BaseApi](#v4baseapi)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | API Failover is enabled? | false |  |
| `maxRetries` _integer_ | API Failover max retires | 2 |  |
| `slowCallDuration` _integer_ | API Failover slow call duration | 2000 |  |
| `openStateDuration` _integer_ | API Failover  open state duration | 10000 |  |
| `maxFailures` _integer_ | API Failover max failures | 5 |  |
| `perSubscription` _boolean_ | API Failover  per subscription | true |  |
| `failureCondition` _string_ | EL expression marking a response as failed, e.g. `\{#response.status >= 500\}` |  | Optional: \{\} <br /> |
| `forceNextEndpointOnFailure` _boolean_ | On retry, target the next endpoint of the group instead of the load balancer's pick | false |  |


#### Flow







_Appears in:_
- [Plan](#plan)
- [V4BaseApi](#v4baseapi)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | The ID of the flow this field is mainly used for compatibility with<br />APIM exports and can be safely ignored. |  | Optional: \{\} <br /> |
| `name` _string_ | Flow name |  | Optional: \{\} <br /> |
| `enabled` _boolean_ | Is flow enabled or not? | true |  |
| `selectors` _[FlowSelector](#flowselector) array_ | List of Flow selectors |  | Optional: \{\} <br /> |
| `request` _[FlowStep](#flowstep) array_ | List of Request flow steps (NOT available for Native APIs) |  | Optional: \{\} <br /> |
| `response` _[FlowStep](#flowstep) array_ | List of Response flow steps (NOT available for Native APIs) |  | Optional: \{\} <br /> |
| `subscribe` _[FlowStep](#flowstep) array_ | List of Subscribe flow steps |  | Optional: \{\} <br /> |
| `publish` _[FlowStep](#flowstep) array_ | List of Publish flow steps |  | Optional: \{\} <br /> |
| `connect` _[FlowStep](#flowstep) array_ | List of Connect flow steps (Only available for Native APIs) |  | Optional: \{\} <br /> |
| `interact` _[FlowStep](#flowstep) array_ | List of Publish flow steps (Only available for Native APIs) |  | Optional: \{\} <br /> |
| `tags` _string array_ | List of tags |  | Optional: \{\} <br /> |


#### FlowExecution







_Appears in:_
- [McpProxySpec](#mcpproxyspec)
- [Type](#type)
- [V4BaseApi](#v4baseapi)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `mode` _[FlowMode](#flowmode)_ | The flow mode to use |  |  |
| `matchRequired` _boolean_ | Is match required or not ? If set to true, a 404 status response will be returned if no matching flow was found. |  |  |


#### FlowMode

_Underlying type:_ _string_





_Appears in:_
- [FlowExecution](#flowexecution)



#### FlowSelector







_Appears in:_
- [Flow](#flow)



#### FlowStep







_Appears in:_
- [Flow](#flow)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Indicate if this FlowStep is enabled or not | true |  |
| `policy` _string_ | FlowStep policy |  | Optional: \{\} <br /> |
| `name` _string_ | FlowStep name |  | Optional: \{\} <br /> |
| `description` _string_ | FlowStep description |  | Optional: \{\} <br /> |
| `configuration` _[GenericStringMap](#genericstringmap)_ | FlowStep configuration is a map of arbitrary key-values |  | Optional: \{\} <br /> |
| `condition` _string_ | FlowStep condition |  | Optional: \{\} <br /> |
| `sharedPolicyGroupRef` _[NamespacedName](#namespacedname)_ | Reference to an existing Shared Policy Group |  | Optional: \{\} <br /> |
| `messageCondition` _string_ | The message condition (supports EL expressions) |  | Optional: \{\} <br /> |




#### GatewayDefinitionPlan







_Appears in:_
- [GatewayDefinitionApi](#gatewaydefinitionapi)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  |  |


#### GenericListener







_Appears in:_
- [V4BaseApi](#v4baseapi)









#### ListenerType

_Underlying type:_ _string_



_Validation:_
- Enum: [HTTP SUBSCRIPTION TCP KAFKA]

_Appears in:_
- [AbstractListener](#abstractlistener)

| Field | Description |
| --- | --- |
| `HTTP` |  |
| `SUBSCRIPTION` |  |
| `TCP` |  |
| `KAFKA` |  |


#### LoadBalancer







_Appears in:_
- [EndpointGroup](#endpointgroup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[LoadBalancerType](#loadbalancertype)_ |  | ROUND_ROBIN | Enum: [ROUND_ROBIN RANDOM WEIGHTED_ROUND_ROBIN WEIGHTED_RANDOM] <br /> |


#### LoadBalancerType

_Underlying type:_ _string_



_Validation:_
- Enum: [ROUND_ROBIN RANDOM WEIGHTED_ROUND_ROBIN WEIGHTED_RANDOM]

_Appears in:_
- [LoadBalancer](#loadbalancer)

| Field | Description |
| --- | --- |
| `ROUND_ROBIN` |  |
| `RANDOM` |  |
| `WEIGHTED_ROUND_ROBIN` |  |
| `WEIGHTED_RANDOM` |  |


#### Logging







_Appears in:_
- [Analytics](#analytics)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `condition` _string_ | The logging condition. This field is evaluated for HTTP requests and supports EL expressions. |  | Optional: \{\} <br /> |
| `messageCondition` _string_ | The logging message condition. This field is evaluated for messages and supports EL expressions. |  | Optional: \{\} <br /> |
| `content` _[LoggingContent](#loggingcontent)_ | Defines which component of the request should be included in the log payload. |  |  |
| `mode` _[LoggingMode](#loggingmode)_ | The logging mode defines which "hop" of the request roundtrip<br />should be included in the log payload.<br />This can be either the inbound request to the gateway,<br />the request issued by the gateway to the upstream service, or both. |  |  |
| `phase` _[LoggingPhase](#loggingphase)_ | Defines which phase of the request roundtrip<br />should be included in the log payload.<br />This can be either the request phase, the response phase, or both. |  |  |


#### LoggingContent







_Appears in:_
- [Logging](#logging)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `headers` _boolean_ | Should HTTP headers be logged or not ? |  |  |
| `messageHeaders` _boolean_ | Should message headers be logged or not ? |  |  |
| `payload` _boolean_ | Should HTTP payloads be logged or not ? |  |  |
| `messagePayload` _boolean_ | Should message payloads be logged or not ? |  |  |
| `messageMetadata` _boolean_ | Should message metadata be logged or not ? |  |  |


#### LoggingMode







_Appears in:_
- [Logging](#logging)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `entrypoint` _boolean_ | If true, the inbound request to the gateway will be included in the log payload |  |  |
| `endpoint` _boolean_ | If true, the request to the upstream service will be included in the log payload |  |  |


#### LoggingPhase







_Appears in:_
- [Logging](#logging)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `request` _boolean_ | Should the request phase of the request roundtrip be included in the log payload or not ? |  |  |
| `response` _boolean_ | Should the response phase of the request roundtrip be included in the log payload or not ? |  |  |


#### OtelLogs







_Appears in:_
- [Analytics](#analytics)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enable OpenTelemetry log export for this API. |  | Optional: \{\} <br /> |


#### Page







_Appears in:_
- [Api](#api)
- [ApiV4DefinitionSpec](#apiv4definitionspec)



#### Path







_Appears in:_
- [HttpListener](#httplistener)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `host` _string_ |  |  | Optional: \{\} <br /> |
| `path` _string_ |  |  | Required: \{\} <br /> |


#### Plan







_Appears in:_
- [Api](#api)
- [ApiV4DefinitionSpec](#apiv4definitionspec)
- [AutomationStatus](#automationstatus)
- [GatewayDefinitionPlan](#gatewaydefinitionplan)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Plan display name, this will be the name displayed in the UI<br />if a management context is used to sync the API with APIM |  |  |
| `description` _string_ | Plan Description |  | Optional: \{\} <br /> |
| `definitionVersion` _[DefinitionVersion](#definitionversion)_ | Plan definition version | V4 |  |
| `security` _[PlanSecurity](#plansecurity)_ | Plan security |  |  |
| `mode` _[PlanMode](#planmode)_ | The plan mode | STANDARD | Enum: [STANDARD PUSH] <br />Optional: \{\} <br /> |
| `selectionRule` _string_ | Plan selection rule |  | Optional: \{\} <br /> |
| `flows` _[Flow](#flow) array_ | List of plan flows | \{  \} | Optional: \{\} <br /> |
| `excludedGroups` _string array_ |  | \{  \} | Optional: \{\} <br /> |
| `generalConditions` _string_ | The general conditions defined to use this plan |  | Optional: \{\} <br /> |
| `generalConditionsHrid` _string_ |  |  |  |
| `hrid` _string_ |  |  |  |
| `bootstrapPort` _integer_ | Bootstrap port for port-based routing (native Kafka APIs only).<br />When set, BrokerRangeStart must be strictly lower than BrokerRangeEnd, and<br />BootstrapPort must NOT be within the [BrokerRangeStart, BrokerRangeEnd] range (inclusive). |  | Optional: \{\} <br /> |
| `brokerRangeStart` _integer_ | Start of the broker port range for port-based routing (native Kafka APIs only).<br />Must be strictly lower than BrokerRangeEnd.<br />See BootstrapPort for full validation rules. |  | Optional: \{\} <br /> |
| `brokerRangeEnd` _integer_ | End of broker port range for port-based routing (native Kafka APIs only).<br />Must be strictly greater	than BrokerRangeStart.<br />See BootstrapPort for full validation rules. |  | Optional: \{\} <br /> |


#### PlanMode

_Underlying type:_ _string_



_Validation:_
- Enum: [STANDARD PUSH]

_Appears in:_
- [Plan](#plan)

| Field | Description |
| --- | --- |
| `STANDARD` |  |
| `PUSH` |  |


#### PlanSecurity







_Appears in:_
- [Plan](#plan)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _string_ | Plan Security type |  | Required: \{\} <br /> |
| `configuration` _[GenericStringMap](#genericstringmap)_ | Plan security configuration, a map of arbitrary key-values |  | Optional: \{\} <br /> |


#### QosType

_Underlying type:_ _string_



_Validation:_
- Enum: [NONE AUTO AT_MOST_ONCE AT_LEAST_ONCE]

_Appears in:_
- [Entrypoint](#entrypoint)



#### Sampling







_Appears in:_
- [Analytics](#analytics)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[SamplingType](#samplingtype)_ | The sampling type to use |  | Enum: [PROBABILITY TEMPORAL COUNT WINDOWED_COUNT] <br /> |
| `value` _string_ | Sampling Value |  |  |


#### SamplingType

_Underlying type:_ _string_

SamplingType strategy to sample messages when reporting analytics

_Validation:_
- Enum: [PROBABILITY TEMPORAL COUNT WINDOWED_COUNT]

_Appears in:_
- [Sampling](#sampling)



#### Service







_Appears in:_
- [ApiServices](#apiservices)
- [EndpointGroupServices](#endpointgroupservices)
- [EndpointServices](#endpointservices)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Is the service enabled or not ? |  |  |
| `type` _string_ | Service Type |  | Optional: \{\} <br /> |
| `overrideConfiguration` _boolean_ | Service Override Configuration or not? |  |  |
| `configuration` _[GenericStringMap](#genericstringmap)_ | Service Configuration, a map of arbitrary key-values |  | Optional: \{\} <br /> |






#### Tracing







_Appears in:_
- [Analytics](#analytics)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Specify if Tracing is Enabled or not |  |  |
| `verbose` _boolean_ | Specify if Tracing is Verbose or not |  |  |
| `redaction` _[TracingRedaction](#tracingredaction)_ | Masking applied to span attributes before traces are exported |  | Optional: \{\} <br /> |


#### TracingMaskingStrategy







_Appears in:_
- [TracingRedactionRule](#tracingredactionrule)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[TracingMaskingType](#tracingmaskingtype)_ | FULL replaces the whole value, PARTIAL keeps a visible prefix and suffix |  | Enum: [FULL PARTIAL] <br />Required: \{\} <br /> |
| `replacement` _string_ | FULL: replacement text, defaults to `[REDACTED]`. PARTIAL: mask character, defaults to `*` |  | Optional: \{\} <br /> |
| `prefixLength` _integer_ | PARTIAL only: number of leading characters kept visible |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `suffixLength` _integer_ | PARTIAL only: number of trailing characters kept visible |  | Minimum: 0 <br />Optional: \{\} <br /> |


#### TracingMaskingType

_Underlying type:_ _string_



_Validation:_
- Enum: [FULL PARTIAL]

_Appears in:_
- [TracingMaskingStrategy](#tracingmaskingstrategy)



#### TracingRedaction







_Appears in:_
- [Tracing](#tracing)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `defaultReplacement` _string_ | Replacement for FULL rules that set none, defaults to `[REDACTED]` |  | Optional: \{\} <br /> |
| `rules` _[TracingRedactionRule](#tracingredactionrule) array_ | Masking rules, each matching span attributes by key and optionally by value |  | Optional: \{\} <br /> |


#### TracingRedactionRule







_Appears in:_
- [TracingRedaction](#tracingredaction)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `attributeNamePattern` _string_ | Span attribute key: glob, short name, or `regex:`-prefixed Java regex |  | MinLength: 1 <br />Required: \{\} <br /> |
| `maskingStrategy` _[TracingMaskingStrategy](#tracingmaskingstrategy)_ | How the matched value is masked |  | Optional: \{\} <br /> |
| `valuePattern` _string_ | Java regex the attribute value must partially match for the rule to apply |  | Optional: \{\} <br /> |


#### V4BaseApi







_Appears in:_
- [Api](#api)
- [ApiV4DefinitionSpec](#apiv4definitionspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hrid` _string_ |  |  |  |
| `description` _string_ | API description |  | Optional: \{\} <br /> |
| `definitionVersion` _[DefinitionVersion](#definitionversion)_ | The definition version of the API. | V4 | Enum: [V4] <br /> |
| `definitionContext` _[DefinitionContext](#definitioncontext)_ | The API Definition context is used to identify the Kubernetes origin of the API,<br />and define whether the API definition should be synchronized<br />from an API instance or from a config map created in the cluster (which is the default) |  |  |
| `lifecycleState` _[ApiV4LifecycleState](#apiv4lifecyclestate)_ | API life cycle state can be one of the values PUBLISHED, UNPUBLISHED, DEPRECATED, ARCHIVED | UNPUBLISHED | Enum: [PUBLISHED UNPUBLISHED DEPRECATED ARCHIVED] <br />Optional: \{\} <br /> |
| `type` _[ApiType](#apitype)_ | Api Type (proxy or message) |  | Enum: [PROXY MESSAGE NATIVE LLM_PROXY MCP_PROXY A2A_PROXY] <br />Required: \{\} <br /> |
| `listeners` _[GenericListener](#genericlistener) array_ | List of listeners for this API |  | MinItems: 1 <br />Required: \{\} <br /> |
| `endpointGroups` _[EndpointGroup](#endpointgroup) array_ | List of Endpoint groups |  | MinItems: 1 <br />Required: \{\} <br /> |
| `flowExecution` _[FlowExecution](#flowexecution)_ | API Flow Execution (Not applicable for Native API) |  |  |
| `flows` _[Flow](#flow) array_ | List of flows for the API | \{  \} | Optional: \{\} <br /> |
| `analytics` _[Analytics](#analytics)_ | API Analytics (Not applicable for Native API) |  |  |
| `services` _[ApiServices](#apiservices)_ | API Services (Not applicable for Native API) |  |  |
| `responseTemplates` _[ResponseTemplate](#responsetemplate)_ | A list of Response Templates for the API (Not applicable for Native API) |  | Optional: \{\} <br /> |
| `allowedInApiProducts` _boolean_ | Indicates whether this API is allowed to be used in API Products.<br />Only applicable for V4 HTTP Proxy APIs. |  | Optional: \{\} <br /> |
| `allowMultiJwtOauth2Subscriptions` _boolean_ | Allow an application to subscribe to more than one JWT/OAuth2 plan (V4 only). |  | Optional: \{\} <br /> |
| `members` _Member array_ | List of members associated with the API |  | Optional: \{\} <br /> |
| `failover` _[Failover](#failover)_ | API Failover |  |  |
| `portalNavigation` _NavigationPath array_ | The API's internal documentation navigation tree for the next-gen portal.<br />The order of entries in the list is preserved. Intermediate folders are<br />implicitly created by APIM if not listed explicitly. Has no effect on the<br />classic portal (see `pages`). Not applicable to V2 APIs. |  | Optional: \{\} <br /> |
| `consoleNotification` _[AutomationConsoleNotification](#automationconsolenotification)_ | ConsoleNotification struct sent to the Automation API, not part of the CRD spec. |  |  |


