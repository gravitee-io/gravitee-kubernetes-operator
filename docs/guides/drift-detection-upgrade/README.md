# Upgrading with drift detection enabled

## What changes

From this version, GKO keeps APIM's answer to its last write in the status of each `ApiV4Definition`, `Group` and
`Portal`. Drift detection compares with that answer, so values APIM rewrites on save (path slashes, CORS header case,
defaults) no longer read as changes made in the console.

## Who needs to act

You use drift detection with the `deny` policy. Resources created before the upgrade have no stored answer yet: GKO
stores it at its next write to APIM. Until then, drift detection compares them as before, and an API whose values APIM
rewrote can have every update refused. For example:

```
drift detected: listeners[0]: object: paths: path: "qa-x/" != "/qa-x/"; cors: allowHeaders[0]: "Content-Type" != "content-type"
```

## How to migrate

Do it once per resource. Pick one option.

### A. Annotation (per resource)

1. Apply the resource with drift detection turned off:

   ```yaml
   metadata:
     annotations:
       gravitee.io/drift-detection: "false"
   ```

2. Wait for the resource to be `Accepted`. GKO writes to APIM and stores the answer.
3. Remove the annotation (or set it to `"true"`) and apply again.

### B. One full sync (all resources at once)

1. Set `manager.reconcile.strategy: always` in the GKO Helm values, and upgrade the release. GKO syncs every resource
   at startup, which stores each answer. This re-sends every resource GKO manages to APIM, not only those with drift
   detection.
2. Once all resources are `Accepted`, set the strategy back to `onSpecChange` (the default) and upgrade again.

## Before you migrate

Changes made in the APIM console since the resource's last sync are overwritten by the migration's write. Check APIM
first if your team edits these APIs in the console.

## Secret templates

With drift detection on, `[[ secret ]]` templates are refused on resources synced with a management context: the
stored answer would hold the secret's value. Use an APIM secret reference `{#secrets.get(...)}` instead, or keep drift
detection off on that resource.

## You do not need to migrate if

- drift detection is off, or uses the `warn` or `allow` policy: the next update stores the answer;
- the resource is a `Group` or a `Portal`: drift detection behaves as before until its next write.
