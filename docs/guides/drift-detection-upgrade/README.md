# Upgrading with drift detection enabled

## What changes

From this version, GKO keeps APIM's answer to its last write in the status of each `ApiV4Definition` and
`SharedPolicyGroup`. Drift detection compares with that answer, so values APIM rewrites on save (path slashes, CORS
header case, plugin defaults) no longer read as changes made in the console.

## Resources synced before the upgrade

They have no stored answer yet. Their first update after the upgrade is admitted without a drift check, with this
warning:

```
drift detection skipped: no answer from APIM is stored for this resource yet, the next sync stores it
```

GKO writes that update to APIM and stores the answer. From then on, drift detection applies as usual.

A change made in the APIM console before that first update is overwritten by it. If your team edits these APIs in the
console, check APIM before their first update after the upgrade.

## APIM version

GKO stores an answer only when APIM says it holds what APIM stored, with the response header
`X-Gravitee-Stored-State: true`. An older APIM answers a write with the request and sends no such header: GKO then
stores nothing, and every update is admitted without a drift check, with the warning above, until APIM is upgraded.
Upgrade APIM to a version whose Automation API sends that header before relying on drift detection.

## Secret templates

With drift detection on, `[[ secret ]]` templates are refused on resources synced with a management context: the
stored answer would hold the secret's value. Use an APIM secret reference `{#secrets.get(...)}` instead, or keep drift
detection off on that resource with the annotation `gravitee.io/drift-detection: "false"`.
