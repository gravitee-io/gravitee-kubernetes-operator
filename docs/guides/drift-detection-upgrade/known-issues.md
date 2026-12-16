# Drift detection on the stored answer: risks and known issues

State of the GKO-3504 proof of concept on 2026-12-16. Every kind with a drift check compares with the answer APIM or
AM gave to GKO's last write; the drift engine is deleted (gravitee-io/gravitee-kubernetes-operator#2043).

| Pull request | Kinds |
|---|---|
| GKO #2016, APIM #24485 | base: ApiV4Definition, shared lifecycle, `plain`, `remote` |
| GKO #2017, #2018 | Group, Portal |
| GKO #2035, APIM #24765 | Dictionary |
| GKO #2036, APIM #24767 | SharedPolicyGroup |
| GKO #2037, APIM #24768 | Application |
| GKO #2038 | AMApplication, AMCertificate, AMClientSecret, AMIdentityProvider, AMReporter, AMSecurityDomain |
| GKO #2040, APIM #24789 | Subscription |
| GKO #2041, APIM #24790 | PortalLink, PortalListing, PortalTheme, Documentation |
| GKO #2042, APIM #24791 | AuthzEntity, AuthzPdp, AuthzPolicy, AuthzSchema, McpProxy, CatalogMcpServer |
| GKO #2043 (draft) | removes the drift engine; merges all of the above |
| platform-e2e #239, #247 | e2e fixtures and journeys |

## Risks

### 1. GKO needs the APIM of the same version

GKO stores the write's answer as APIM's stored state. An APIM without the Automation API change (every released
APIM today) answers with the request instead: GKO stores that, and every value APIM rewrites on save then reads as
drift and refuses the next update.

- Case: an API sent with listener path `qa-x` → APIM stores `/qa-x/` but answers `qa-x` → the next update is refused
  on `paths.path`, though nobody changed anything.
- Decided: GKO ships with the APIM of the same version; nothing tells an older APIM apart. The upgrade guide says
  so ("APIM version").
- AM kinds are not affected: AM's write answers its stored state (checked on a cluster, see below).

### 2. CI fails the drift specs until the APIM PRs merge

GKO's CI runs APIM `master-latest`, which has none of the APIM PRs, so it hits risk 1: drift integration specs that
update a resource whose value APIM rewrites fail there (e.g. "should dry-run the groups when the ignore-groups
annotation is removed"). They pass once the APIM changes reach APIM master.

### 3. The first update after the upgrade is not checked

A resource synced by an older GKO has no stored answer. Its first update is admitted with the warning above and stores
one. A console change made before that update is overwritten. Accepted in the ADR; the upgrade guide says so.

### 4. Answers over 256 KiB are not stored

Over the size limit, nothing is kept, so drift is skipped with the same warning on every update of that resource,
and the warning's "the next sync stores it" does not hold. Gzip makes this rare (an API needs well over 1 MB of JSON,
e.g. several inline OpenAPI pages). Accepted in the ADR.

## Behaviour changes users can see

### Secret templates are refused with drift detection on

Decided: a `[[ secret ]]` template is refused on a resource synced with a management context of its own while drift
detection is on, even where the server never answers the secret. Fields this hits, all documented for secret
templates:

- Dictionary: `manual.encryptedProperties[].value` (APIM answers its mask). The shipped example
  `dictionary-manual-encrypted.yml` is refused with drift on.
- Application: `settings.tls.clientCertificates[].content` (a certificate is public). The `ref` form is not refused.
- AMSecurityDomain plugin secrets.
- McpProxy: upstream `apiKey.apiKey`, `bearer.token`, `basic.password`, `oauth2.clientSecret` (proxy and studio),
  `identityProviders[].oauth2Generic.clientSecret`.
- CatalogMcpServer: `connection.auth.header.value`, `connection.auth.oauth2.clientSecret`.

Workaround: an APIM secret reference `{#secrets.get(...)}`, or `gravitee.io/drift-detection: "false"` on the resource.

### Kinds whose context comes from a parent are refused too

Decided: the rule is about the resource's own template, whatever its context. Subscription, PortalLink, PortalListing,
Documentation, AMCertificate, AMIdentityProvider and AMReporter reach the server through another resource's context;
a `[[ secret ]]` in them is refused with drift detection on, as on a resource with its own context. A management
context's own secret template never counts. A resource that reaches no server (an API synced to its gateway ConfigMap
only) still accepts secret templates. The repo's AM certificate and reporter examples and the subscription example
that read a Secret through a template are refused with drift on: they need `gravitee.io/drift-detection: "false"`.

### A field the resource leaves out belongs to the server

Decided in the ADR. Changes from master the user can hit:

- Application: a group added in the console to an application whose resource sets no `groups` is admitted.
- Dictionary: `encryptOnFetch` turned on in the console while the resource leaves it out is admitted, and GKO's next
  write resets it to false.
- Map keys, decided: a key added in the console to a map the resource sets (e.g. subscription metadata `{team: orders}`
  plus `{owner: ops}` from the console) is refused, as an item missing from a list, and as on master. A key the server
  adds at the write is in its stored answer, so it is never drift. A free-form object (`map[string]any`, an
  unstructured plugin configuration) keeps its keys as fields: a key the resource leaves out belongs to the server, as
  on master. Dictionary manual properties: a key added in the console is now refused (master tolerated it).

### Writes require read in APIM

Decided: an Automation API write needs the read permission its GET needs, since it answers what the GET answers. A
caller without it gets 403, on the write and the dry run. A new API needs no read before creation (its creator owns it). GKO's
service account reads anyway.

## Known limits

- SharedPolicyGroup steps have no identity and pair by position: a console edit to a step and a resource inserting a
  step before it, in one update, compare the wrong step (the console change is admitted and overwritten, or reported
  on the wrong step).
- SharedPolicyGroup: APIM hides steps from a caller without UPDATE, so such a token stores an answer with no steps.
  Such a token cannot update the group anyway.
- AM: a privileged GET can unmask a plugin secret while the write masks it; a console change to that secret prints
  both values in the drift report. The old engine did the same.
- Application, legacy (UUID) applications: the write now answers the stored hrid, which can be empty, instead of the
  request's. Never compared, never read by the status update.

## Tests

- Unit: every kind tests `StoredAnswer`, `StoredRemote` (no answer, other version, unreadable), each drift
  rule, list pairing and model alignment. Except for AM, the server answers in GKO's unit tests are written from the
  APIM mappers, not recorded from a server.
- AM: the write-vs-GET check ran on a cluster for all six kinds (create and update): the write answers what a GET
  answers. AM's rewrites (CORS headers reordered, duplicates collapsed, secrets masked, defaults filled, the client
  secret answered as `{"key"}`) are covered by the AM rules; the recorded bodies back the model-alignment tests.
- Integration: compile everywhere; drift specs fail against APIM `master-latest` until the APIM PRs merge (risk 2).
- e2e: no failure from this change (see the run below).

## Follow-ups

- Share the groups namespace-prefix helper (Application copies API v4's).
- Name the APIM version in the upgrade guide once the APIM PRs ship.
- APIM automation REST module: one full run had 14 transient HTTP 404 failures in the applications tests, not
  reproduced on rerun.
- Remove the SDK's `drift:` tags (no longer read): an SDK change, out of this scope.

## Found and fixed in review

- Dictionary: e2e fixtures with secret templates (dynamic dictionary, mTLS application, subscription key from a
  Secret) would be refused with drift on → opted out in platform-e2e #239.
- Application: first commit did not build alone → history reworked.
- Every PR edited the same kind lists in AGENTS.md and this guide → left to the coordinating branch.
- Portal content: the theme write skipped the read check → read required on every write.
- API v4 plan order no longer compared once plans paired by hrid → compared again when every plan declares an order.
- CI: false drift against APIM `master-latest`, which answers the request back → a stored-state header was tried,
  then dropped: GKO ships with the APIM of the same version (risk 2 until the APIM PRs merge).
- CI: two API v4 specs counted warnings exactly and broke on the "no stored answer" warning → they check the expected
  warning is present.

## e2e run

Run on 2026-12-16, drift detection on with the `deny` policy, on a local cluster:

- GKO built from #2043 (every GKO branch merged, drift engine removed); APIM Management API built from the APIM base
  merged with the six APIM branches (the base is 114 commits behind APIM master, so it ran on the APIM image of
  2026-12-11); e2e from platform-e2e #239 merged with #247. The stored-state header was still in these builds; it
  changes nothing when APIM answers its stored state.
- APIM suite, GKO arm: 327 passed, 9 failed, 14 skipped. The 9 failures are the Kafka journeys: the cluster has no
  Kafka ("Kafka Gateway listener is not configured"). No failure reports drift. The re-enabled portal navigation
  journeys pass.
- AM suite, GKO arm: 12 of 12 passed (AM applications as code run in the APIM suite, and pass there).
- Not covered: the Kafka journeys; an APIM built on top of current APIM master.
