# Upgrading with drift detection enabled

## What changes

From this version, GKO keeps APIM's answer to its last write in the status of each `ApiV4Definition`. Drift detection
compares with that answer, so values APIM rewrites on save (path slashes, CORS header case, defaults) no longer read as
changes made in the console.

The same goes for AM's answer and the AM resources: `AMSecurityDomain`, `AMApplication`, `AMCertificate`,
`AMClientSecret`, `AMIdentityProvider` and `AMReporter`. A field the resource leaves out is no longer compared: a
console change to it is overwritten by the next update without a drift. The sharding `tags` of an `AMSecurityDomain`
are the exception, and still refuse the update.

## Resources synced before the upgrade

They have no stored answer yet. Their first update after the upgrade is admitted without a drift check, with this
warning:

```
drift detection skipped: no answer from APIM is stored for this resource yet, the next sync stores it
```

GKO writes that update to APIM and stores the answer. From then on, drift detection applies as usual.

A change made in the APIM console before that first update is overwritten by it. If your team edits these APIs in the
console, check APIM before their first update after the upgrade.

## Secret templates

With drift detection on, `[[ secret ]]` templates are refused on resources synced with a management context: the
stored answer would hold the secret's value. Use an APIM secret reference `{#secrets.get(...)}` instead, or keep drift
detection off on that resource with the annotation `gravitee.io/drift-detection: "false"`.

An `AMSecurityDomain` follows the same rule: keep drift detection off on a domain that needs a secret template. The
other AM resources get their context from their domain: a secret template is accepted, but GKO then stores no answer
for them, and each update is admitted without a drift check, with the warning above.
