# Upgrading with drift detection enabled

## What changes

From this version, GKO keeps the answer APIM or AM gave to its last write in the status of every resource that checks
drift. Drift detection compares with that answer, so values APIM rewrites on save (path slashes, CORS header case,
defaults) no longer read as changes made in the console.

## Resources synced before the upgrade

A resource synced by an older GKO has no stored answer yet (`status.lastRemotePayload` is empty). Left as it is, its
first update after the upgrade is admitted without a drift check, with this warning:

```
drift detection skipped: no answer from APIM is stored for this resource yet, the next sync stores it
```

That update is written to APIM and stores the answer; drift detection applies from then on. A change made in the
APIM console before it is overwritten.

To store the answer of every resource before anyone updates it, migrate them, one at a time or all at once. Either
way GKO writes each resource to APIM once, as on any sync, so check APIM first: a change made in the console since
the resource was last applied is overwritten.

### One resource at a time

1. Note the current value of the annotation, if any:

   ```sh
   kubectl get apiv4definition orders -n shop -o jsonpath='{.metadata.annotations.gravitee\.io/drift-detection}'
   ```

2. Turn drift detection off on the resource. A change of only this annotation reconciles the resource: GKO writes it
   to APIM and stores the answer.

   ```sh
   kubectl annotate apiv4definition orders -n shop gravitee.io/drift-detection=false --overwrite
   ```

3. Check that the answer is stored: the status holds a payload starting with `v1:`.

   ```sh
   kubectl get apiv4definition orders -n shop -o jsonpath='{.status.lastRemotePayload}' | cut -c1-3
   ```

4. Put the annotation back as it was: remove it, or set the value noted in step 1.

   ```sh
   kubectl annotate apiv4definition orders -n shop gravitee.io/drift-detection-
   ```

### All resources at once

1. Turn drift detection off and make the operator reconcile every resource on start, then let the operator restart:

   ```sh
   helm upgrade gko graviteeio/gko -n gko --reuse-values \
     --set manager.driftDetection.enabled=false \
     --set manager.reconcile.strategy=always
   ```

   With `strategy: always`, the operator reconciles every resource it watches when it starts, not only those whose
   spec changed: each one is written to APIM and its answer stored.

2. Wait until every resource has an answer. This lists the ones still without one (repeat for each kind you use):

   ```sh
   kubectl get apiv4definitions -A -o json \
     | jq -r '.items[] | select(.status.lastRemotePayload == null) | "\(.metadata.namespace)/\(.metadata.name)"'
   ```

   A resource that resolves a `[[ secret ]]` template, or has no management context, never gets one: see below.

3. Put the configuration back as it was, and let the operator restart again:

   ```sh
   helm upgrade gko graviteeio/gko -n gko --reuse-values \
     --set manager.driftDetection.enabled=true \
     --set manager.reconcile.strategy=onSpecChange
   ```

The kinds that store an answer: ApiV4Definition, Application, Subscription, SharedPolicyGroup, Dictionary, Group,
Portal, PortalLink, PortalListing, PortalTheme, Documentation, AuthzEntity, AuthzPdp, AuthzPolicy, AuthzSchema,
McpProxy, CatalogMcpServer, AMApplication, AMCertificate, AMClientSecret, AMIdentityProvider, AMReporter and
AMSecurityDomain.

## APIM version

Use the APIM of the same version as GKO. Its Automation API answers a write with what APIM stored, read back the way
a GET reads it. An older APIM answers with the request: GKO would store that, and every value APIM rewrites on save
would then read as drift and refuse the next update.

## Secret templates

With drift detection on, a `[[ secret ]]` template in a resource that syncs with APIM or AM is refused, whether the
resource holds its management context or reaches it through another resource (a subscription through its API): the
stored answer would hold the secret's value. A management context's own secret template does not count. Use an APIM secret reference `{#secrets.get(...)}` instead, or keep drift
detection off on that resource with the annotation `gravitee.io/drift-detection: "false"`.

An `AMSecurityDomain` follows the same rule: keep drift detection off on a domain that needs a secret template. The
other AM resources get their context from their domain: a secret template is accepted, but GKO then stores no answer
for them, and each update is admitted without a drift check, with the warning above.

## AM resources

A field an AM resource leaves out is no longer compared: a console change to it is overwritten by the next update
without a drift. The sharding `tags` of an `AMSecurityDomain` are the exception, and still refuse the update.
