# Drift detection: limitations

Drift detection refuses an update of a resource when someone changed, in APIM or AM, a value that the update would
overwrite. GKO keeps, in the status of each resource, the answer the server gave to its last write
(`status.lastRemotePayload`), and compares the server's current state with it. A value is reported only when it
changed on the server since that write and the resource says something else.

This page lists what drift detection does not cover, and the requirements it relies on. For the upgrade itself, see
[Upgrading with drift detection enabled](README.md).

## Requirements

- **APIM of the same version as GKO.** Drift detection relies on APIM answering a write with what it stored. An older
  APIM answers with the request instead: every value APIM rewrites on save (a listener path given without slashes, a
  CORS header in mixed case) then reads as a change, and the next update is refused.
- **Read permission for GKO.** The Automation API refuses a write, with 403, to a caller that cannot read what it
  writes. The service account of the management context needs read permission on the resources GKO manages.

## Limitations

### The first update after the upgrade is not checked

A resource synced by an earlier version of GKO has no stored answer. Its first update after the upgrade is admitted
without a drift check, with this warning:

```
drift detection skipped: no answer from APIM is stored for this resource yet, the next sync stores it
```

A change made in the console before that update is overwritten. To avoid it, store the answers right after the
upgrade: see [Resources synced before the upgrade](README.md#resources-synced-before-the-upgrade).

### Very large resources are not checked

GKO keeps the answer only when it fits in 256 KiB once compressed. Text compresses well: an API needs well over 1 MB
of JSON, such as several large inline pages, to reach it. Images do not: a portal theme with an inline logo of about
200 KB can be enough.

Above that, nothing is stored and drift detection is off for that resource. Its status shows a `DriftDetection`
condition set to `False` with the reason `AnswerTooLarge`, and every update is admitted without a drift check, with
this warning:

```
drift detection is off for this resource: the answer to its last write is larger than 256 KiB once compressed, too large to keep in the status
```

Drift detection comes back, and the condition goes away, at the first sync whose answer fits again, for example once
the inline images are made smaller.

### Resources skipped by `bypassAfter` are not checked

With the annotation `gravitee.io/drift-detection: "bypassAfter: 72h"`, an update of a resource last applied more than
72 hours ago is admitted without a drift check, with a warning. A change made in the console before that update is
overwritten. See [Skip drift detection on resources not applied for a while](README.md#skip-drift-detection-on-resources-not-applied-for-a-while).

Only a sync by GKO counts as applying the resource. Applying an unchanged resource again syncs nothing, so the resource
can become older than the limit even when a pipeline applies it every day.

### Fields the resource leaves out belong to the server

Drift detection compares only what the resource sets. A field the resource leaves out is managed by APIM or AM: a
change to it in the console is not reported. Depending on the field, the next sync may reset it. For example:

- an API whose resource sets no `tags`: a sharding tag added in the console is not reported;
- a dictionary whose resource leaves out `encryptOnFetch`: turning it on in the console is not reported, and the next
  sync turns it off again.

Lists and maps the resource sets are compared whole: an item or a key added in the console is reported. Free-form
plugin configurations are the exception: a configuration key the resource leaves out belongs to the server.

Some lists are compared even when the resource leaves them out or sets them empty, because the next sync clears them:
the `members`, `groups` and `categories` of an `ApiV4Definition`, the `members` and `groups` of an `Application`, and
the `members` of a `Group`. A member, group or category added in the console is reported. The sharding `tags` of an
`AMSecurityDomain` are compared the same way.

### Secret templates are refused

With drift detection on, a resource that holds a `[[ secret ]]` template is refused: the stored answer could hold the
secret's value. This applies whether the resource has its own management context or reaches the server through
another resource (a subscription through its API). Only templates in the resource itself count: one in its
management context or in a resource it refers to (the API of a subscription) does not. A resource that reaches no
server (an API without a management context, synced to the gateway only) still accepts secret templates.

It affects, among others, fields documented for secret templates:

- Dictionary: encrypted property values;
- Application: client certificate contents;
- Subscription: API keys;
- McpProxy: upstream API keys, tokens, passwords and OAuth2 client secrets, and identity provider client secrets;
- CatalogMcpServer: authentication header values and OAuth2 client secrets;
- AM security domains, certificates, identity providers and reporters: plugin secrets.

Use an APIM secret reference, `{#secrets.get(...)}`, instead, or turn drift detection off on that resource with the
annotation `gravitee.io/drift-detection: "false"`. The `bypassAfter` value does not allow secret templates.

### Shared policy group steps are compared by position

Steps have no identity, so they are paired by position. If, in the same update, someone edited a step in the console
and the resource inserts a step before it, the comparison looks at the wrong step: the console change may be
overwritten without being reported, or be reported on the wrong step. Apply a step insertion and a console change in
separate updates.
