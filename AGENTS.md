# AI Agent Context

@.agent/rules/go-standards.md
@.agent/rules/operator-standards.md
@.agent/rules/gateway-standards.md

## Project Overview

Gravitee Kubernetes Operator (GKO) is a Kubernetes operator built with **Kubebuilder/controller-runtime** that manages Gravitee API Management (APIM) and Access Management (AM) resources through Custom Resource Definitions (CRDs). APIM resources deploy and publish APIs to the Gravitee API Portal and Gateway. AM resources start at `AMContext` (bearer-only connection to an AM instance).

**Language:** Go 1.26 | **API Group:** `gravitee.io/v1alpha1` | **Module:** `github.com/gravitee-io/gravitee-kubernetes-operator`

## Build & Development Commands

```bash
# Build
make build                     # Build manager binary (runs code generation first)
make generate                  # Generate DeepCopy methods via controller-gen
make manifests                 # Generate CRD manifests into crds/gravitee.io

# Lint
make lint-fix                  # Auto-fix lint issues + add license headers
make add-license               # Add Apache 2.0 license headers to all Go files
make lint-commits              # Lint HEAD commit message (commitlint)
# Lint every commit on the branch (same rules as CI `job-lint-commits`)
npx --yes -p @commitlint/cli -p @commitlint/config-conventional \
  commitlint --from origin/master

# Test
make unit                      # Run unit tests (Ginkgo) — test/unit/...
make it                        # Run integration tests (Ginkgo, requires cluster) — test/integration/...
make envtest                   # Run envtest suites (Ginkgo, no cluster: kube-apiserver + etcd, AM only) — test/envtest/...

# Run a single unit test suite
go tool ginkgo test/unit/apim/...
go tool ginkgo test/unit/am/...
go tool ginkgo test/unit/predicate/...
# Run a single integration test file (use --focus to filter by description)
go tool ginkgo --focus "should ..." test/integration/apidefinition/v2/...

# Local development
make start-cluster             # Create the integration kind cluster with gck (APIM, AM as DCR provider; versions: hack/apim.yaml, hack/am.yaml, gck: hack/make/versions.mk)
make delete-cluster            # Delete the integration cluster (gck delete gravitee, also deletes a plain kind cluster of that name)
make install                   # Install CRDs into current cluster
make run                       # Run operator locally (APPLY_CRDS=true ENABLE_GATEWAY_API=false)
```

## Architecture

### CRDs (api/v1alpha1/)

All CRDs belong to the `gravitee.io` API group, version `v1alpha1`:

- **APIM resources:** `ApiDefinition` (v2), `ApiV4Definition` (v4), `ManagementContext` (cluster-scoped), `ApiResource`, `Application`, `Subscription`, `Group`, `Notification`, `SharedPolicyGroup`
- **AM resources:** `AMContext` (namespaced, bearer-only, no cloud), `AMSecurityDomain`. Later stories add IdentityProvider, Certificate, Reporter
- **Gateway API resources:** `GatewayClassParameters`, plus standard `HTTPRoute`/`KafkaRoute`

Type definitions live in `api/v1alpha1/`, data models in `api/model/`. Core interfaces that all CRD types implement are in `internal/core/interface.go` (`Object`, `Spec`, `Status`, `ContextAwareObject`, etc.).

### Controllers (controllers/)

Three controller families, each under `controllers/`:
- **`apim/`** — controllers for apidefinition v2/v4, apiresource, application, dictionary, group, ingress, managementcontext, notification, sharedpolicygroups, subscription, and the portal navigation kinds (portaltheme, portal, portallink, portallisting, docs). `dictionary`, `group`, `sharedpolicygroups`, apidefinition v4, `catalogmcpserver`, `mcpproxy`, `authzpdp`, `authzschema`, `authzentity`, `authzpolicy` and the five portal navigation controllers run on `internal/lifecycle`, like the AM controllers; the others (apidefinition v2 included) still have a hand-written loop
- **`am/`** — `amcontext`, `securitydomain` (more AM kinds follow)
- **`gateway-api/`** — 5 controllers (gateway, gatewayclass, gatewayclassparameters, httproute, kafkaroute)

Each controller follows the standard Kubebuilder reconciler pattern:
- `*_controller.go` — `Reconciler` struct with `Reconcile()` and `SetupWithManager()`
- `internal/` subpackage — `update.go`, `delete.go`, `status.go` for reconciliation logic

Controllers use a **watch system** (`internal/watch/`) to react to changes in related resources (contexts, resources, groups, notifications). The `predicate.LastSpecHashPredicate` prevents reconciliation when the spec hasn't changed. **Add a Create and Update case for every new CRD type** next to `ManagementContext` / `AMContext`; unknown types default to `false` and never reconcile.

### Admission Webhooks (internal/admission/)

Validation and mutation webhooks organized by resource type (`api/v2/`, `api/v4/`, `application/`, `mctx/`, `amctx/`, `subscription/`, `group/`, `policygroups/`). Each has a `ctrl.go` (webhook handler) and `validate.go`. Controllers implement generic `admission.Validator[T]` / `admission.Defaulter[T]`; private `validateCreate` / `validateUpdate` / `validateDelete` take the concrete CRD type (e.g. `*v1alpha1.Application`) so they do not type-assert from `runtime.Object`.

AMContext: AM unreachable (network error) → **warning, admit**. Bad token or unknown org/env → reject. Probe is `GET /organizations/{org}/environments/{env}/domains?size=1`; HTTP 200 is the whole contract.

### APIM client (internal/apim/)

Everything that talks to APIM goes through `internal/apim`. This is the layer that makes a CRD real, and it is where a new resource needs the most work.

| Package | Role |
|---------|------|
| `internal/apim/apim.go` | The `APIM` facade: one field per service, built per reconcile from a `ManagementContext` |
| `internal/apim/client/` | `Client` (HTTP + `URLs`) and the target builders `OrgTarget`, `EnvV1Target`, `EnvV2Target`, `AutomationTarget` |
| `internal/apim/sdk.go` | The APIM SDK client `apim.SDKClient` (`*sdk.APIMClient` + its context, `Probe`), built by `NewSDKClient` / `SDKFromContextRef` with the same URL, auth, org/env and cloud rules as `FromContext` |
| `internal/apim/<resource>/` | One package per resource migrated to the SDK, with the `internal/lifecycle` signatures. Today: `group/`, `sharedpolicygroup/`, `dictionary/`, `apiv4/`, `portaltheme/`, `portal/`, `portallink/`, `portallisting/`, `docs/`, `catalogmcpserver/`, `mcpproxy/`, `authzpdp/`, `authzschema/`, `authzentity/`, `authzpolicy/` |
| `internal/apim/navigation/` | Shared by the portal navigation packages: APIM's navigation visibility rule (v4 pages use it too), the portal-or-API `Parent` of a PortalLink or Documentation (`ParentRefs.Resolve` checks and reads it with the webhook's messages), the dry-run findings |
| `internal/apim/service/` | One file per resource not yet on the SDK: the HTTP calls (`CreateOrUpdate`, `DryRunCreateOrUpdate`, `Delete`, `GetByHRID`, `GetByID`) |
| `internal/apim/model/` | The **wire payloads** (`*DTO`, or generated `sdk.*` types for migrated resources) sent to and received from APIM, plus their mappers |

Controllers and webhooks never build a URL or a payload themselves. For a resource still on the HTTP client they obtain a client with `apim.FromContextRef(ctx, obj.ContextRef(), obj.GetNamespace())` and call a service method; for a resource on the SDK they call its `internal/apim/<resource>/` package.

#### APIM SDK (`gravitee-automation-sdk/apim-sdk`)

Resources are migrating one by one from the hand-written HTTP client to the generated SDK (`apim-sdk/pkg/sdk`). Migrated so far: **Group**, **SharedPolicyGroup**, **Dictionary**, **ApiV4Definition**, **Application**, **Subscription**, all on `internal/lifecycle`, and **PortalTheme**, **Portal**, **PortalLink**, **PortalListing**, **Documentation**, **CatalogMcpServer**, **McpProxy**, **AuthzPdp**, **AuthzSchema**, **AuthzEntity**, **AuthzPolicy**. Subscription keeps its pre-4.12 UUID addressing in one file, `internal/apim/subscription/legacy.go`. The portal kinds' hand-written services (`internal/apim/service/{portals,portalthemes,portallinks,portallistings,documentations}.go`) and DTOs (`internal/apim/model/`) stay for master's tests only: production code does not use them.

- Each migrated resource gets an `internal/apim/<resource>/` package laid out like `internal/am/<resource>/`, with the `internal/lifecycle` signatures (see `internal/apim/group/`):
  - `ToDTO(obj) (DTO, error)`: the payload, plus what the calls need to know about the CR (legacy UUID, annotations) as fields tagged `json:"-" drift:"ignore"`. The drift engine panics on unexported fields. `ToDTO` takes only the CR and never fetches anything: what the payload needs from other CRs is written on the CR by `ResolveRefs`, which runs first on the same object, in a field tagged `json:"-"` (`Subscription.Resolved`, filled by `RecordRefs` with how the API, plan and application are addressed; `AMClientSecret.Resolved`);
  - `Upsert`, `DryRun`, `GetRemote`, `Delete` taking `(ctx, client *apim.SDKClient, dto)`, and `UpdateStatus(ctx, obj, response)`;
  - `CreateAPIMClient(ctx, obj)`, which calls `apim.SDKFromContextRef`. The SDK rejects a context without usable auth when the client is built, so build it only for resources on the SDK.
- Steps per resource, one resource per PR:
  1. the `internal/apim/<resource>/` package on the SDK, called by the controller and webhook;
  2. the controller and webhook moved onto `internal/lifecycle`: `NewLifecycle()` and `NewAdmissionCtrl()` wire the package functions (see `controllers/apim/group/`, `internal/admission/group/`). Without `ResolveRefs`, the lifecycle reports `Accepted` only, with no `ResolvedRefs` condition: say so in the release note when a resource loses it, as Group did. A resource that requires its context sets `ResolveRefs: apim.ResolveContextRef[...]`: an unset or deleted context is NotFound, so a delete releases the finalizer (see `controllers/apim/catalogmcpserver/`);
  3. tests: unit in `test/unit/`, APIM behaviour in `test/integration/`. APIM stays off envtest until every resource is migrated;
  4. the hand-written DTO, mapper and service methods deleted.
- Wrap every SDK call in `errors.FromSDKResponse(err, func() (*http.Response, []byte) { return resp.HTTPResponse, resp.Body })` (keep the closure: the SDK returns no response on a transport error) and treat a nil `JSON200` as `errors.UnexpectedSDKResponse`.
- Payloads are the SDK's PUT types (`sdk.Group`), mapped from the CRD with `mapper.MapViaJSON` (error-returning). A CRD that nests each union variant under its own key (`header: {name, value}`) cannot round-trip into the SDK's flat `OneOf*` types: map it field by field and set the variant's `Type` (see `internal/apim/catalogmcpserver/`). Drift compares a union in the flat shape the wire carries, its type taken from the `oneof` tag of the variant set and each variant property once, so reports and admission read like the old flat DTOs. **Never call `WithDefaults()` on the CRD side.**
- Drift compares the PUT type on both sides: turn the GET state into it first with its `Spec()` (`GroupState.Spec()` returns the `sdk.Group` a PUT sends; every `XxxState` has one). Comparing `GroupState` with `Group` panics. `Spec()` is a shallow copy: reassign its fields, never mutate shared slices or maps. The SDK types carry their own `drift:` tags; resource types and list items with an identity implement `store.Identifiable`, which `ignore-only` pairs on.
- Keep GKO's HTTP client only for calls the SDK spec does not declare yet (e.g. a `hridContainsUUID` it lacks): `APIs.UpsertV4Legacy` is the example, the PUT of a v4 API created before the Automation API.
- Application adds a query parameter the SDK does not declare yet with a request editor (`sdk.RequestEditorFn`) instead: `hridContainsUUID` (`internal/apim/application/legacy.go`). Its `ToDTO` also sets an empty metadata `format` to `STRING`, which the SDK would send as `""`. Both go once the SDK declares the flag and omits an empty format.
- A resource whose context is optional (ApiV4Definition without `contextRef`) returns a nil client and a nil error from its client factory: `Upsert`, `DryRun`, `GetRemote` and `Delete` then do nothing remote (`internal/apim/apiv4/`).
- Drift-only normalisation (rules for the comparison, never for the payload) goes in `AdmissionLifecycle.DriftDTO`, applied to the old, new and remote DTOs, for a resource compared with its previous version: see `portal.DriftDTO`, which resolves the navigation visibility as APIM does. A resource that stores APIM's answer uses `DriftSpecs` instead (see [Comparing with APIM's answer at the last write](#comparing-with-apims-answer-at-the-last-write)).
- A migration keeps every existing test as on master: only the edits the compiler forces (a removed function replaced by its successor, `NewAdmissionCtrl()`, the test manager wiring), plus what the epic's migration rules allow (APIM-14551, "GKO migration: what may change"): the wording of an expected admission message, listed in the release note, as Application and Subscription did when they took the lifecycle's `could not resolve …:` prefix. A test that fails after the move is fixed in production code. To keep what users see:
  - `AdmissionLifecycle.UnprefixedResolveErrors` reports reference and context errors without the lifecycle's `could not resolve …:` prefix (ApiV4Definition);
  - `ResourceLifecycle.Status` sets the status fields the lifecycle does not manage, such as the deprecated `processingStatus` (`apiv4.SetProcessingStatus`, `group.SetProcessingStatus`);
  - checks a resource ran before its references on master run in its own webhook before the lifecycle (the v4 API type and subscribed plans in `internal/admission/api/v4/ctrl.go`; the portal navigation kinds' parent changes and Portal's deprecated navigation);
  - a webhook whose drift did not resolve the previous version on master checks its references in the admission client factory (`internal/admission/portallink/ctrl.go`); its `AdmissionLifecycle.ResolveRefs` only records what the payload needs and never fails (the portal navigation kinds record the id of an API created before the Automation API, `navigation.ResolveLegacyAPIs`), and it wraps its dry run in `navigation.FindingsOnError` to keep a failing dry run's own message.
- The portal navigation kinds change no existing test, only add new ones; `test/internal/` gains helpers (APIM deletes, an unresolved-condition assertion) and changes none: each controller and webhook keeps its lifecycle in a package variable, so `AdmissionCtrl{}` and the `Reconciler` wiring of `main.go` and the test manager stay as on master, and their hand-written APIM client stays for the existing tests (see [APIM SDK](#apim-sdk-gravitee-automation-sdkapim-sdk)).

### AM client (internal/am/)

Sibling of `internal/apim`, not a fork. Bearer-only, no cloud. Talks to AM's Automation API.

| Package | Role |
|---------|------|
| `internal/am/am.go` | `am.Client`: the am-sdk client (`gravitee-automation-sdk/am-sdk`) built from an `AMContext` by `NewSDKClient`, plus `Probe` |
| `internal/am/<resource>/` | One package per resource: DTO mapping, SDK calls (`Upsert`, `DryRun`, `GetRemote`, `Delete`), client factory, checks. Today: `securitydomain/` |

The SDK builds `{baseUrl}{path, default /automation}/organizations/{org}/environments/{env}` and sends requests through `internal/http.NewStdClient`, so the operator's proxy, TLS and trust store settings apply. Auth is `bearerToken` / `secretRef` only — no `credentials` field. A resource's client factory resolves its AMContext with `dynamic.ResolveAMContext` (templates compiled) and calls `am.NewSDKClient`; see `securitydomain.CreateAMClient`. Wrap every SDK call in `errors.FromSDKResponse`, which keeps AM's error message. New AM resources stay Automation API only and are wired through `internal/lifecycle`.

#### Management API vs Automation API

`client.NewURLs` builds four roots from the `ManagementContext`:

| Target | Shape | Used by |
|--------|-------|---------|
| `AutomationTarget(path)` | `{base}/automation/organizations/{org}/environments/{env}{path}` | All HRID-managed resources (v4 APIs, applications, subscriptions, groups, shared policy groups, dictionaries, portals, documentations) |
| `EnvV1Target(path)` | `{base}/management/organizations/{org}/environments/{env}{path}` | Legacy v2 API import, some read-only lookups |
| `EnvV2Target(path)` | `{base}/management/v2/organizations/{org}/environments/{env}{path}` | Management API v2 reads |
| `OrgTarget(path)` | `{base}/management/organizations/{org}{path}` | Org-level calls |

Cloud contexts swap the base paths (`/apim/automation`, `/apim/rest`); a `spec.path` override on the context wins over both. **New resources are Automation API only** — do not add Management API endpoints for them.

The Automation API is HRID-addressed: `PUT` on the collection with the payload carrying `hrid`, `DELETE`/`GET` on `{collection}/{hrid}`, and `?dryRun=true|false` on writes. HRIDs come from `refs.NewNamespacedNameFromObject(obj).HRID()` (namespace + name).

Resources created before APIM 4.12 are still UUID-addressed. The service branches on the `AutomationAPIManaged` condition, sends the UUID in the HRID slot and sets `?hridContainsUUID=true`; on the first successful HRID-based write it calls `k8s.AddAutomationAPIManagedCondition(obj)` so subsequent reconciles use the HRID. Every HTTP service that supports the migration carries the same `get<Resource>ID` helper returning `(identifier, hridContainsUUID)`. An SDK package decides it once, in `ToDTO`, and carries it on the DTO (`group.DTO.HridContainsUUID`); `UpdateStatus` reads it back from the upsert `Response` before adding the condition.

#### DTOs are the API payload

`internal/apim/model/` types are the **Automation API request and response bodies**, not comparison helpers. `AuthzSchemas.CreateOrUpdate` `PUT`s the `model.ToAuthzSchemaDTO(...)` payload and `GetByHRID` reads the state back. Drift detection is a *second consumer* of these types — that is the only reason `drift:` struct tags live on them.

Mappers are plain functions in `internal/apim/model/` (`ToAPIV4DTO`, `ToAuthzSchemaDTO`, `ToPortalDTO`, …), not methods on `api/model/` types. Most delegate to the shared `mapViaJSON[T]` JSON round-trip; write explicit mapping only where the wire shape genuinely differs from the CRD (`ToAPIV4DTO` turns the spec's plan and page maps into sorted slices).

### Drift detection

Drift detection rejects admission **updates** when APIM was changed outside the operator while the CRD still reflects the old desired state. It is disabled globally by default, and only the global setting turns it on (`DRIFT_DETECTION_ENABLED`, Helm `manager.driftDetection.enabled`). The `gravitee.io/drift-detection` annotation can only relax it for one resource: `"false"` turns it off, `"bypassAfter 72h"` (1m to 99y) skips the comparison, with a warning, once `status.lastAppliedAt` is older than that, and still refuses secret templates. `"true"` has no effect, with a warning when drift detection is globally off; any other value is ignored, with a warning when it is globally on (`internal/drift/annotation.go`). Policy env vars: `DRIFT_DETECTION_POLICY`, `DRIFT_DETECTION_ON_REMOTE_MISSING`, `DRIFT_DETECTION_ON_FETCH_FAILURE` (`deny` | `warn` | `allow`).

Two packages are involved:

| Package | Role |
|---------|------|
| `internal/drift/` | Comparison engine: struct walk, equivalence registry, `Detect`, `Merge`, `Result.String` |
| `internal/admission/drift/` | Admission glue: template compile, ref resolution, remote fetch, DTO mapping |

`drift.Init()` must run at startup (`main.go`) and in any unit suite that exercises drift (`BeforeSuite`).

#### Comparing with APIM's answer at the last write

A resource on `internal/lifecycle` can keep APIM's answer to its last write in its status and compare with it instead
of its previous version, so values APIM rewrites on save (`qa-x` stored as `/qa-x/`) need no drift tag. Today:
ApiV4Definition, Portal (navigation entries by position). Packages: `internal/drift/remote` (encoding of the answer), `internal/drift/plain` (comparison).

- Storing: `ResourceLifecycle.StoredAnswer` returns the PUT's answer as received; after each write the lifecycle sets
  `status.lastRemotePayload` (`v1:` then gzip + base64, empty over 256 KiB), whether drift detection is on or off. A write whose compile resolved a `[[ secret ]]` template stores nothing: the answer would hold its value.
- The same step sets `status.lastAppliedAt`, also when the answer is not stored. A kind that stores its answer
  implements every method of `core.RemotePayloadAware`: the lifecycle reaches them through an optional interface.
- Admission (`AdmissionLifecycle.StoredRemote`): a sync still pending skips drift with a warning; no stored answer (or
  one of another version, or one that cannot be read) admits with a warning, and the next write stores it. Otherwise `plain.Compare` looks only at the paths where APIM differs from the stored answer, and
  refuses where the resource differs from APIM there. A field the resource leaves out belongs to APIM and is never
  compared.
- Rules: `AdmissionLifecycle.DriftSpecs` says what not to compare (`apiv4.DriftSpecs`: dynamic properties, metadata
  APIM adds, members, categories and groups APIM dropped at the write, sets sorted); `AdmissionLifecycle.DriftKeys`
  pairs lists of objects by identity (`apiv4.DriftKeys`: plans and pages by hrid, metadata by name, members by identity,
  properties by key). The SDK's `drift:` tags are not read on this path.
- With drift detection on, a `[[ secret ]]` template is refused on a resource synced with a management context, by
  the webhook and by the reconcile (a secret template in its management context or in a resource it refers to does
  not count).

The rest of this section describes the comparison with the previous version, for the kinds that do not store an
answer.

#### Adding drift detection to a resource

Hook into `validateUpdate` in `internal/admission/<resource>/validate.go`, after existing validations and before returning errors:

```go
errs.MergeWith(drift.ValidateDrift(ctx, oldObj, newObj, resolveRefs, getRemote, drift.MapDTO(toDTO)))
// or, when the APIM client comes from a related resource:
errs.MergeWith(drift.ValidateDriftWithContext(ctx, oldObj, newObj, resolveContext, resolveRefs, getRemote, dtoMapper))
```

Provide four callbacks:

1. **`RefResolver`** (`func(ctx context.Context, obj *v1alpha1.MyResource) error`) — resolve inlined references (Secrets, ConfigMaps) on **both** old and new deep copies before comparison. Templates are not its job: validation compiles the new object in place before drift runs, and `ValidateDriftWithContext` (and the AM lifecycle) compiles the old copy read-only, skips drift with a warning when something the old copy references (a Secret, a ConfigMap, or an object this resolver inlines) no longer exists, refuses the update on any other failure to resolve it, and redacts from the report every value a `secret` template resolved to, templates of the objects this resolver inlines included. Return a non-nil error to abort with a severe admission error (e.g. application client-certificate resolution in `resolveAppRefs`).
2. **`RemoteObjectGetter`** (`func(*apim.APIM, *v1alpha1.MyResource) (any, error)`) — fetch the live APIM object. Branch on `k8s.IsAutomationAPIManaged` (HRID + Automation API) vs legacy (UUID + Management API). Return the APIM client error as-is (including HTTP 404). `ValidateDriftWithContext` uses `errors.IsNotFound` to apply `OnRemoteMissing` vs `OnFetchFailure`.
3. **`DTOMapper`** — map each CRD copy to the **same struct type** returned by the remote getter. Use `drift.MapDTO(func(cr *v1alpha1.MyResource) model.MyDTO { ... })` for type safety. The DTO must represent what is (or would be) sent to APIM, not the raw CRD spec.
4. **`ContextResolver`** (only for `ValidateDriftWithContext`) — when the CRD has no `ManagementContext` ref of its own but depends on a related resource's context. On `internal/lifecycle`, the resource's client factory does this instead: Subscription builds the client of its API's context (`subscription.CreateAPIMClient`).

Reuse dependencies already resolved in `validateUpdate` (API, application, plan, etc.) inside closures passed to `getRemote` / `dtoMapper` — do not resolve them again (nil-deref risk).

#### Drift tags on the DTO

Do **not** define a DTO for drift. Reuse the resource's existing `internal/apim/model/` payload — the one the service already sends and receives (see [APIM client](#apim-client-internalapim)) — and add `drift:"<equivalence>"` struct tags to it. Drift tags are inert for JSON serialization, so tagging a live payload type is safe.

| Tag | Use for |
|-----|---------|
| `ignore` | Server-managed or identity fields not in the CRD payload (`id`, `hrid`, `crossId`, `status`) |
| `empty-is-nil` | Optional slices, maps, pointers, zero-value structs |
| `empty-is-true` | Booleans APIM defaults to `true` when absent |
| `trimmed` | Strings with insignificant whitespace |
| `rfc3339` | Date-time strings (timezone-tolerant) |
| `time` | `time.Time` fields, compared as instants (timezone-tolerant). Required on every `time.Time`: an untagged one panics |
| `case-insensitive` | Enums APIM may echo back in a different case |
| `unstructured` (optionally `:masked`, `:ignore-remote-default`, or both) | `GenericStringMap` / `unstructured.Unstructured` JSON blobs. With `:masked`, a remote value of exactly `********` is equivalent at any depth to a CRD string or absent value (AM-masked plugin secrets); a CRD object or list against it drifts. With `:ignore-remote-default`, a key the CRD leaves out is equivalent at any depth to whatever the remote holds (the plugin schema defaults APIM saves); a key the CRD sets, and a list item only the remote has, are compared. Set on every APIM plugin configuration |
| `ignore-remote-default` (optionally `:A,B`) | Strings the CRD may leave unset, which APIM then resolves on its own. Bare, any remote value is accepted (cross-resource portal `visibility`); with `:A,B`, only the listed server defaults are (`flowMode`, documentation `area`); add `case-insensitive` among the arguments to compare a set CRD value and the listed defaults ignoring case (`flowExecution.mode`: `:case-insensitive,DEFAULT`). Also on structs, booleans, integers and lists the server fills when the CRD leaves them unset (no arguments): AM domain `oidc` settings |
| `ignore-namespace-prefix` | Strings APIM prefixes with the namespace |

Fields without a tag use `reflect.DeepEqual`. Only tag fields that are part of the **spec payload**; if APIM returns a field the mapper never sets and both sides end up empty, comparison is a no-op — explicit `ignore` is optional belt-and-suspenders.

Prefer resolving the expected value on the operator side over tagging, when the CRD carries
enough information to predict it: navigation `visibility` is resolved in the admission drift mappers,
by `portal.DriftDTO` for `sdk.Portal` (through `internal/apim/navigation`; `portal.DriftSpecs` on the
resource's side when the status keeps APIM's answer) and by
`APIV4DTO.WithResolvedVisibility()` (`internal/apim/model/navigation_visibility.go`), and compared exactly. Apply such normalisation **in the drift mapper only** — the payload the
service sends must keep the field omitted, or APIM loses its own resolution step.

Add drift tags on nested `api/model/` types when the same struct is embedded in the DTO (e.g. TLS certificate fields on `application.ClientCertificate`).

The equivalence registry lives in `internal/drift/equivalences.go` and is wired by `drift.Init()`.

#### Merge semantics (why both old and new are compared)

For the kinds compared with their previous version (not those that store APIM's answer):

`ValidateDriftWithContext` compares **old CRD → remote** and **new CRD → remote**, then `drift.Merge`:

- Remote-only change → **drift** (reject)
- CRD update that realigns with remote → **ok** (allow)
- Unchanged CRD, remote changed → **drift** (reject)

See `internal/drift/types.go` (`Merge` comment) and `internal/drift/doc.go`.

#### Where GKO wins without a drift

A field tagged `ignore-remote-default` (in GKO or in the am-sdk overlay `am-sdk/overlays/drift.yaml`) is
not protected while the CRD leaves it unset: a console change to it is not reported, and when the CRD
then sets it, the CRD value is applied over the console change without a drift. Use the tag only where
the server fills values the CRD did not declare and a console change cannot be told apart from them.
The same goes for a list tagged `set` that both CRD versions leave out (GKO-3447): values the console
added to it do not refuse an unrelated update. Tag a list `set:omitted-is-empty` to keep refusing.
Every other field still refuses the update once the console changed it.

**Adding or widening such a tag is a user-visible change: list the fields in the release note of the
version that ships it** (PR body `## Release note` section and the Jira ticket). Today:

- `AMSecurityDomain` (GKO-3443): `oidc`, `oidc.clientRegistrationSettings` and its flags,
  `oidc.redirectUriStrictMatching`, the `oidc.securityProfileSettings` (FAPI) flags,
  `oidc.cibaSettings`, and `oidc.workloadIdentitySettings` `enabled`, `maxJwtLifetimeSeconds`,
  `clockSkewSeconds`.
- `AMApplication`: `clientId`, the `settings` block and its `oauth`, `login`, `account`,
  `cookieSettings`, `advanced` blocks, and the oauth `grantTypes`, `responseTypes`,
  `tokenEndpointAuthMethod`, `forcePKCE`, `forceS256CodeChallengeMethod`,
  `tokenExchangeOAuthSettings`.
- `AMSecurityDomain`: `dataPlaneId`.
- Lists tagged `set`, when the CRD leaves them out (GKO-3447): `AMSecurityDomain` `corsSettings`
  `allowedOrigins`, `allowedHeaders`, `allowedMethods`; `AMApplication` lightweight JWT
  `allowedAccessTokenClaims`, `allowedIdTokenClaims`; `AMReporter` `attributeMappingEventTypes`.
  `AMSecurityDomain` `tags` (sharding, am-sdk overlay) and the APIM authorization lists are
  `set:omitted-is-empty` and still refuse.

#### Testing

Unit only, in `test/unit/drift/apim/` (`test/unit/drift/am/` for AM): table-driven `drift.Detect` tests over your DTO, covering each tag you added and `To*DTO` parity. Do not re-test the framework. Call `drift.Init()` in the suite `BeforeSuite`. Behaviour against a live APIM belongs in the e2e repo (see [Testing](#testing)). A resource that stores APIM's answer tests its `DriftSpecs` and `DriftKeys` through `plain.Compare` instead (`test/unit/apim/apiv4_drift_specs_test.go`).

Reference implementations: `internal/admission/dictionary/drift.go`, `internal/apim/portal/` (on `internal/lifecycle`), `test/unit/drift/apim/`, `test/unit/drift/am/`; for a stored answer, `internal/apim/apiv4/drift.go` and `admission.go`, `test/unit/drift/plain/`.

### Internal Packages (internal/)

Key packages: `apim/` (APIM client — see [APIM client](#apim-client-internalapim)), `am/` (AM client — see [AM client](#am-client-internalam)), `core/` (shared interfaces), `env/` (config via env vars), `k8s/dynamic/` (unstructured resolution of referenced CRs, Secrets and ConfigMaps), `search/` (cache field indexers), `template/` (Go templating for CRD values — delimiters are ``[[`` / ``]]``, not the Go default, with `secret` and `configmap` functions: ``[[ secret `my-secret/token` ]]``), `watch/` (dynamic resource watching), `webhook/` (webhook server setup).

### Entry Point (main.go)

Initializes controller-runtime manager, registers all controllers and webhooks based on feature flags (`ENABLE_GATEWAY_API`, `ENABLE_INGRESS`, `ENABLE_WEBHOOK`, `ENABLE_TEMPLATING`), optionally applies CRDs from embedded Helm chart (`APPLY_CRDS`).

## Testing

**A story ships unit tests, plus envtest suites for AM or integration tests for APIM. It does not write e2e tests.**

| Layer | Where | What belongs there |
|-------|-------|--------------------|
| Unit | `test/unit/<area>/` in this repo | Pure logic: DTO mapping, drift tags, validation predicates, templating, helpers. Ginkgo v2; dot-imports for `ginkgo/v2` and `gomega` are allowed |
| Envtest (AM only) | `test/envtest/<area>/` in this repo | AM controllers and admission against a real kube-apiserver + etcd with the in-process AM mock. No cluster needed; run with `make envtest`. There is no APIM mock: APIM suites do not go here |
| Integration (APIM) | `test/integration/<area>/` in this repo | APIM controllers and admission against the integration kind cluster created with gck by `make start-cluster` (APIM, AM as DCR provider; versions: hack/apim.yaml, hack/am.yaml, gck: hack/make/versions.mk), run with `make it`. Reconciliation, admission checks that need the manager cache or APIM, finalizer-driven deletion |
| Critical user journey | [`gravitee-io/gravitee-platform-e2e`](https://github.com/gravitee-io/gravitee-platform-e2e) | Platform behaviour end to end (reconciliation, `.status`, admission rejection, drift, deletion). One journey per **epic**, one body run through every provisioner (UI, GKO, TF), written from the PRD by a separate agent with no knowledge of this code |
| Helm | `helm/gko/tests/` | helm-unittest YAML tests |

The e2e strategy is agreed in Confluence (DE space, "202609 - AGREED - E2E strategy: Quality Platform, user journeys and RAG dashboard", page 501415937): an epic yields a critical user journey, the journey becomes an Xray Test tagged with components and features, and escaped bugs link back to it. Implementing a story therefore never adds, plans or syncs work in the e2e repo, and a story plan never lists that repo. What a story owes the journey author is current example manifests under `examples/`, an up-to-date `docs/api/reference.md`, and a note on anything the platform cannot exercise yet.

`test/integration/` runs in CI against kind and APIM; extend it for APIM behaviour. Locally, when GKO already runs in the cluster, its operator and webhooks would act on the test resources: back up and delete the `gko-*-webhook-configurations`, scale `gko-controller-manager` to 0, run one `ginkgo` at a time, then restore both. Fixtures are applied while the suite tree is built, skipped specs included, so even a focused run leaves resources in the cluster and in APIM.

## Code Generation

After modifying CRD types in `api/`:
```bash
make generate manifests reference
```
- `generate` — DeepCopy methods (`zz_generated.deepcopy.go`)
- `manifests` — CRD YAML in `crds/gravitee.io/`
- `reference` — API docs in `docs/api/reference.md`

After modifying Helm values (`helm/gko/values.yaml`):
```bash
make helm-reference
```
Regenerates `helm/gko/README.md`.

All four targets are checked in CI.

## Workflow
I work plan-first. Follow the [`safe-plan`](.agent/skills/safe-plan.md) skill.
I write structured prompts in `prompts/` and expect a reviewed plan in
`docs/plans/` before any implementation.

- Never implement directly from a prompt file. Always produce a plan first.
- Plans are markdown files that I review and edit before implementation.
- Challenge a Case or Issue: answer and stop. Do not edit the plan.
- Agreed change: copy `docs/plans/<slug>.md` to `docs/plans/<slug>.revN.md`, then edit the live file.
- When implementing, follow the plan strictly. Stop and ask if something
  doesn't match reality.

## Conventions

- **Commit style:** Conventional Commits (enforced by commitlint via `commitlint.config.js`). Body lines must be ≤ 120 characters (`body-max-line-length`). After rewriting history, lint the whole branch before finishing: `npx --yes -p @commitlint/cli -p @commitlint/config-conventional commitlint --from origin/master`
- **License headers:** Apache 2.0 on all `.go` files (enforced by `addlicense`, template in `LICENSE_TEMPLATE.txt`)
- **Linting:** `go vet` + `revive` + `staticcheck` (run in parallel via `make -j4 lint-sources`). Config in `.revive.toml`. Max cyclomatic complexity 30. Coding standards in `.agent/rules/`
- **Naming:** Lint excludes `Api/Url/Http` vs `API/URL/HTTP` casing warnings
- **Makefile:** Modular structure in `hack/make/*.mk`; Go tools managed via `go.mod` `tool` directive (invoked as `go tool <name>`)