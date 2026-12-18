# Upgrading with drift detection enabled

## What changes

From this version, GKO keeps APIM's answer to its last write in the status of each `ApiV4Definition` and
`SharedPolicyGroup`. Drift detection compares with that answer, so values APIM rewrites on save (path slashes, CORS
header case, plugin defaults) no longer read as changes made in the console.

## The annotation no longer turns drift detection on

Drift detection is now turned on for the whole operator only, with `manager.driftDetection.enabled`. The annotation
`gravitee.io/drift-detection` on a resource can only relax it:

| Value | Effect on the resource |
|-------|------------------------|
| `"false"` | Drift detection is off, as before. |
| `"bypassAfter: 72h"` | Drift detection is skipped when the resource was last applied more than 72 hours ago. |
| Anything else, `"true"` included | Ignored: the operator's setting applies. Creating or updating the resource shows a warning. |

If you turned drift detection on for some resources only, with `"true"`, it is off for them after the upgrade until you
turn it on for the operator. The warning reads:

```
gravitee.io/drift-detection "true" is ignored, the global setting applies: set "false" to turn drift detection off, or "bypassAfter: 72h" (1m to 99y)
```

To keep drift detection on those resources only, turn it on for the operator and set the annotation to `"false"` on
the others.

### Skip drift detection on resources not applied for a while

With `bypassAfter`, a resource nobody applied for a long time can be updated even when someone changed it in the
console since. Put the whole value in quotes: without them, the YAML is invalid.

```yaml
metadata:
  annotations:
    gravitee.io/drift-detection: "bypassAfter: 72h"
```

The duration goes from one minute (`1m`) to 99 years (`99y`). The units are `y`, `w`, `d`, `h`, `m`, `s` and `ms`, from the
largest to the smallest when you combine them: `3d`, `1d12h`.

Such an update can overwrite changes made in the console, so it comes with a warning:

```
drift detection bypassed: last applied 3d8h ago, over the 72h set by gravitee.io/drift-detection
```

The time of the last successful sync is in the status of the resource:

```sh
kubectl get apiv4definition orders -n shop -o jsonpath='{.status.lastAppliedAt}'
```

- Applying a resource again without any change does not move that time: nothing is synced.
- Any sync the operator runs moves it, even when nobody changed the resource: a restart with
  `manager.reconcile.strategy=always`, a change in something the resource refers to, or a change of this annotation.
- A failed sync leaves it as it was.
- A resource with no time yet, because it was last synced by an older GKO, is never skipped this way.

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

4. Put the annotation back as it was: remove it, or set the value noted in step 1 (`true` has no effect any more).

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
stored answer would hold the secret's value. Only templates in the resource itself count: one in its management
context or in a resource it refers to (the API of a subscription) does not. Use an APIM
secret reference `{#secrets.get(...)}` instead, or keep drift detection off on that resource with the annotation
`gravitee.io/drift-detection: "false"`. `bypassAfter` does not allow them.

## Limitations

What drift detection does not cover, and what it requires: [Drift detection: limitations](limitations.md).
