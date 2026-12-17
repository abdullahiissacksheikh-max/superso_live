# Dual SDK, developer experience, skills and release architecture

Stage A proposal, 11 December 2026. Author: SDK/DX specialist (AI), task [PROG-04](../../tasks/PROG-04.md). Scope: source, public registry/archive inspection and read-only skill validation; no SDK edits, publication, authentication changes, API startup or Production access. Independent architecture review is separate.

## Verified baseline and evidence limits

Public package metadata was fetched afresh on 11 December 2026 using Python standard-library HTTPS after the web reader could not open the registry JSON. No credentials were used. Official metadata: [npm latest](https://registry.npmjs.org/supersosdk/latest), [pub.dev package](https://pub.dev/api/packages/superso_flutter_sdk). Public package archives were fetched into memory, hashed and compared without extraction or file changes.

| Item | Fresh finding | Classification / limit |
|---|---|---|
| npm `supersosdk` latest | 0.7.0; registry repository `abdullahiissacksheikh-max/superso_sdk` | Existing and verified registry metadata, not live API proof |
| npm exact archive | 366391 bytes; SHA-256 `e3b6ab33d88fcbbcbee96b85a4b874fe4fd99f506508ce35ac50db105e7e843e` | Fresh download matches canonical manifest; all 713 shipped `package/dist/` files byte-identical to local `supersosdk/dist/` |
| pub.dev `superso_flutter_sdk` latest | 0.7.0; published 2026-12-08T19:47:01.466982Z; repository `abdullahiissacksheikh-max/superso_flutter_sdk` | Existing and verified registry metadata; repository branch head not fetched |
| Flutter exact archive | 210541 bytes; SHA-256 `0bacc4c459e5fc927b75804777918f975b4e19a4e8e88340c2e447aaee7a52ae` | Fresh download matches registry digest and manifest; all 53 shipped `lib/` files byte-identical to local source |
| Local source versions | JS package.json 0.7.0; Flutter pubspec.yaml 0.7.0 | Existing and verified; source fingerprints also pass canonical skill validator |
| Canonical skills | Both SDK 0.7.0, skill revision 3 | Existing and verified metadata/archive/source alignment; revision 3 independent review remains open |
| JS r3 skill ZIP | 268 files; SHA-256 `ed2e4a802000ff7f665b16db3b6580c877eabc9a04e9802bc6af5b5e669fbcb8` | Fresh SHA and every ZIP file compared with canonical editable source; no differences |
| Flutter r3 skill ZIP | 204 files; SHA-256 `171ac43fd8bbd469432924fa30bfa6b8d1248a58d2d44f8cddd1349d2c2b0cf4` | Same comparison, no differences |
| Production compatibility | Repository checkpoint reports backend/dashboard `b101644`, SDKs 0.7.0 | Historical release evidence only; no fresh Production inspection authorized or performed |

Source authorities: [JS package](../../../supersosdk/package.json), [Flutter package](../../../superso_flutter_sdk/pubspec.yaml), [skill release manifest](../../../skills/release-manifest.json), [JS skill VERSION](../../../skills/superso-sdk/VERSION.json), [Flutter skill VERSION](../../../skills/superso-flutter-sdk/VERSION.json). Manifest `packageSha256` means the public package archive; `canonicalSdkFingerprint` hashes source files and is a different measurement.

Fresh check: `python3 -B skills/scripts/manage_skills.py validate --package-dir .run/sdk-skills/packages-070` passed with zero errors: JS 873 callable entries / 265 classified transport entries / 10 examples; Flutter 1081 / 260 / 29. These denominators include constructors, getters, WebSockets and other classifications; they are not equivalent runtime method counts or E2E coverage. Default `validate` first failed because its default `.run/sdk-skills/packages` input lacks the pinned 0.7.0 archives. Selecting the existing canonical 0.7.0 archive directory resolved that input-path failure without fetching or modifying fixtures. Validator checks source fingerprints, version alignment, references and package digests; it does not execute API operations.

Evidence reconciliation: [final acceptance checklist](../../../audits/superso_general_purpose_architecture/implementation/FINAL_ACCEPTANCE_CHECKLIST.md), rows 6–17, records successful npm OIDC publication runs and revision 2 independent review. Older [release guide](../../../docs/operations/release.md), lines 59–63, says OIDC awaits its first release; that is historical and superseded by the recorded 0.7.0 release evidence, not a reason to recreate authentication/publishing. The skill manifest string also says revisions 2–3 re-review pending; the later checklist narrows the remaining review gap to revision 3. Do not silently rewrite those historical results. Future release preparation must reconcile the current canonical wording using the accepted evidence.

## Existing SDK capability inventory

The two published SDKs already expose the eight runtime modules: auth, database, storage, realtime, media, notification, payment and AI. [JS root](../../../supersosdk/index.ts), lines 33–57 and 96–109, creates/re-exports these; [Flutter entrypoint](../../../superso_flutter_sdk/lib/superso_flutter_sdk.dart), lines 39–120, imports and exports corresponding modules. Neither root has `management`. Both have typed policy errors and transport-level token support, which must not be confused with management authorization.

| Capability | Published JS | Published Flutter | Current classification |
|---|---|---|---|
| Two-value application setup | `new Superso({baseUrl, apiKey})` | `Superso(baseUrl:, apiKey:)` | Existing and verified signatures |
| Application user auth / administration | `auth`, including `auth.users.*` | `auth`, including `auth.users.*` | Existing runtime operations; server policy decides authority |
| Collection discovery/explicit creation/get/rename/delete | `database.collections.list/create/get/rename/delete` | Same names, idiomatic arguments | Existing official surface; destructive lifecycle already exists; preserve compatibility |
| Documents, queries, batches, realtime and other services | Existing runtime modules | Existing runtime modules | Reuse; no rebuild or generic claim every method tested |
| Missing index error | `IndexRequiredError` | `IndexRequiredError` | Existing typed error; no typed structured suggestion property |
| Rules draft/deployment/history/rollback | None | None | Missing supported management SDK capability |
| Index lifecycle | None | None | Missing supported management SDK capability |
| Policies / enforcement / would-deny management | None | None | Missing supported management SDK capability |
| Declarative discovery/plan/approval/apply/verification | None | None | Missing; proposed new control-plane contract |
| Management credential acquisition/provider | None | None | Missing; existing application `accessToken` is not a management token |

[JS CollectionsModule](../../../supersosdk/src/database/collections.ts), lines 16–60, and [Flutter CollectionsModule](../../../superso_flutter_sdk/lib/src/database/database_module.dart), lines 66–155, establish exact current methods. No new collection implementation is justified merely to expose a safer control-plane wrapper. Collection runtime behavior and rule/index completeness are investigated in the database specialist evidence; an SDK comment alone does not verify them.

[JS database errors](../../../supersosdk/src/database/errors.ts), lines 74–85, and [Flutter database errors](../../../superso_flutter_sdk/lib/src/database/database_errors.dart), lines 131–146, document `400 INDEX_REQUIRED` with suggestion JSON embedded in its message. Proposed extension: retain code/message/status and add optional structured `details.suggested_index (typed SDK getter `suggestedIndex`)` plus an SDK typed getter after actual Core response support. An application may display/export the suggestion; only separately authorized management tooling may validate/plan/apply it. Never provision automatically while retrying an ordinary query. Preserve existing error construction and catch behavior; assert the complete backend body survives both wrappers.

## Selected SDK boundary and alternatives

Problem: ordinary apps need minimal setup; giving their current API key/session infrastructure authority would let application users weaken the policies protecting themselves. Reusing the current runtime client configuration also risks accidentally sharing bearer tokens and custom headers across the two planes.

Selected proposal: add a separate `SupersoManagement` class in the same official packages, with its own transport, credential-provider type and project binding. JavaScript imports `supersosdk/management`; Dart tooling imports `package:superso_flutter_sdk/superso_management.dart`. Do not attach management to the normal `Superso` instance and do not re-export it through either runtime root. The class exposes `management.database.*` etc. when the local variable is named `management`; the namespace is conceptual, not a second redundant `management.management` property.

Alternatives considered:

| Alternative | Assessment |
|---|---|
| Add `Superso.management` to normal runtime root | Simpler discovery, but makes app/runtime credential reuse and accidental client shipping easier; reject |
| Separate npm/pub packages | Stronger dependency separation but introduces new publication/version/discovery surface and duplicate transport distribution; defer unless bundle/platform constraints prove it necessary |
| Call dashboard routes from apps/agent raw HTTP | No stable supported contract, wrong credential boundary; reject |
| Use existing trusted server key as management credential | Trusted runtime bypass is not an infrastructure grant; reject implicit reuse |
| Node-only JS and trusted Dart tooling entrypoints inside official packages | Selected; share safe DTO/error/URL mechanics internally while keeping auth/transport state separate |

The JS package currently has `main/module/types`, but no `exports` map ([package](../../../supersosdk/package.json), lines 5–7). Introducing a restrictive export map could break existing deep imports. Stage B must enumerate current deep imports first; either add an addressable management file compatible with current resolution or use a deliberately backward-compatible export map preserving supported entrypoints and wildcard behavior. Test ESM, Node resolution, TypeScript Bundler/NodeNext, package-root imports and old supported deep paths. Never declare browser safety solely because tree shaking exists. Management entrypoint must fail before credential access in browser environments, must not import into runtime root, and must ship negative browser-bundle fixtures. Backend denial remains authoritative against raw HTTP.

Flutter package currently depends on Flutter, so its management entrypoint supports trusted Flutter/Dart tooling in the package's supported SDK environment; a plain Dart-only package with no Flutter dependency is not promised. Select a `dart:io` implementation through conditional exports and an unsupported web stub. Reject use in distributed mobile/desktop apps in docs and acceptance checks; `dart:io` alone cannot distinguish a trusted tool from a mobile process. Do not claim a library can prevent intentional credential embedding. Credential secrecy relies on trusted execution, artifact checks and backend scopes. No new Flutter plugin, keychain dependency or global installer is justified until a genuine tooling need is measured.

Existing runtime transports attach `x-api-key` and app bearer tokens ([JS](../../../supersosdk/src/client/HttpClient.ts), lines 112–131; [Dart](../../../superso_flutter_sdk/lib/src/client/superso_http_client.dart), lines 344–368). Management transport instead accepts only an explicit credential provider for management grants, does not load `.env`, does not accept an app API key as authorization, never persists credentials itself, never forwards credentials on redirects, redacts diagnostics and validates a versioned HTTPS origin (loopback HTTP allowed only for isolated local tests). Authenticated redirects should be refused, including cross-origin redirects, rather than relying on platform-specific header stripping. No implicit fallback to owner sessions, runtime keys or app token refresh.

## Proposed equivalent client surface

All names below are **proposals, unavailable in 0.7.0**. The lead's API contract is authoritative for routes/DTOs. Base: `/v1/management/projects/:projectId`; the configured base already ends in `/v1`, so client paths begin `/management/...` and never duplicate the version.

| Namespace on `SupersoManagement` | Proposed supported methods, both languages | Meaning / restriction |
|---|---|---|
| `database.collections` | `list`, `get`, `exists`, `create`, `delete`, `restore`, `validate` | Existing services reused; rename explicitly unsupported until graph-aware safety exists; delete requires impact/approval |
| `database.rules` | `list`, `get`, `create`, `update`, `delete`, `validate`, `saveDraft`, `deploy`, `history`, `rollback` | Same Core evaluator and draft/live semantics; deploy/rollback require deployment authority |
| `database.indexes` | `list`, `get`, `create`, `delete`, `validate`, `status`, `rebuild`, `updateTtl` | Advertise only capability-discovered implemented index kinds; lifecycle/status must reflect real database state |
| `policies` | `list`, `get`, `validate`, `update`, `reset` | Canonical Core policy identifiers; reset is a planned sensitive change, not unconditional permissive reset |
| `security.enforcement` | `get`, `update` | Existing verified service modes; weakening requires elevated approval |
| `security.wouldDeny` | `list`, `summary` | Aggregated counter evidence where that is what Core stores; never fabricate request logs |
| `configuration` | `discover`, `pull`, `validate`, `plan`, `getPlan`, `approve`, `getApproval`, `apply`, `verify`, `history`, `rollback` | Desired state and backend-owned plan/approval/apply workflow |
| `audit` | `list` | Restricted safe configuration audit, no secrets/documents |
| `authorization` | `start`, `complete`, `revoke` | Device flow and self-revocation; owner confirmation remains dashboard-only |
| `operations` | `get`, `cancel` | Observe durable jobs; cancellation is best effort and never promises undo |

Read and validation methods return typed results. Mutation methods require an already stored, owner-confirmed plan, approval ID, exact command body, idempotency key and expected revision. They return an operation handle, not immediate success. To prepare changes without executing them, use `configuration.plan` with a desired config or typed command request. `configuration.approve` can complete only an already confirmed owner dashboard receipt; it cannot manufacture approval. `configuration.apply` or an exact single-command resource convenience endpoint invokes the same authoritative coordinator. No mutator auto-approves or silently creates live resources. Stale plans require replanning and owner confirmation. The [canonical contract](api-contract.md) defines this normative behavior, additional `configuration.getPlan`, `audit.list`, and `authorization.start/complete/revoke` methods.

Language mappings: JavaScript `Promise<ManagementResult<T>>`, immutable TypeScript DTOs and string unions; Dart `Future<ManagementResult<T>>`, immutable typed DTOs with `fromJson` and enums preserving unknown values safely. `AbortSignal` in JS and existing `CancelToken` conventions in Dart cancel waiting, not an acknowledged server operation. Explicit `operations.cancel` is the only cancellation request. All writes take idempotency keys and expected versions through typed request options; neither client blindly retries an unacknowledged POST without its same key. Typed errors include authentication, insufficient management scope, project mismatch/masked not-found, validation details, version conflict, stale plan, approval required, quota/rate limit and operation failure; preserve backend code/request ID/retry-after without returning secret-bearing request bodies.

Shared contract vectors must compare method/path, parameter encoding, JSON keys, headers, empty bodies, result decoding and error decoding across both packages. Static method counts are supplementary; functional parity means the same authorized operation and denial behavior against the same candidate. Unknown capabilities cause an explicit unsupported-capability error. They must not trigger raw HTTP, dashboard route fallbacks or an assumed index implementation.

## Minimal environment and authorized developer tooling

The application's committed examples remain:

```dotenv
SUPERSO_BASE_URL=https://api.superso.live/v1
SUPERSO_API_KEY=<public-project-key>
```

The key identifies the application project; signed-in user sessions continue to live in the ordinary SDK's token handling. Trusted runtime tasks use their separately approved server credentials, never the browser/mobile key.

Provisioning access is a developer tooling concern. Proposed sequence: developer authenticates using the existing qualified Superso account flow in a trusted local tool, selects a project they own, requests explicit bounded management scopes, reviews the pending grant in the owner UI, then tooling exchanges the approved one-use authorization for a short-lived management grant. The security architecture defines token/grant storage, TTL, revocation and CI bootstrap. Authentication alone does not authorize granting scopes. Public keys, application roles and trusted runtime keys cannot perform this exchange. Access acquisition is a proposed backend capability, not an existing SDK login method; do not teach an agent to improvise developer login through app `auth.login`.

Local developer tooling receives the management token through an explicit in-memory provider or the existing owner-qualified credential helper; no application `.env` variable is added for it. Reuse secure OS/Infisical storage only when the selected environment and exact resource scope are already qualified and authorized. Infisical's engineering secret workflow is not an external developer's Superso identity provider. CI uses an explicitly owner-approved project-scoped, expiring bootstrap/grant flow; do not claim current GitHub OIDC SDK publishing identity can already mint Superso management access. No global secret retrieval, owner fallback or new long-lived npm credential.

## Declarative configuration and AI agent workflow

Select JSON as the initial portable declarative format to avoid YAML parser differences. Proposed application layout: `superso/project.json`, `collections.json`, `rules.json`, `indexes.json`, `policies.json`, `enforcement.json`; a checked-in lock/snapshot records schema version, selected project ID, resource revisions and state digest. Secrets, bearer tokens, provider values and full application document data are excluded. Project ID is nonsecret configuration, not an additional application runtime environment variable. Server history/audit remains authoritative; optional local exported history contains metadata and digests only, not a competing audit database.

A small official example/tooling runner in both SDKs is sufficient initially; no separate global CLI, installer or competing workflow is required. Credential acquisition needs a thin trusted local entrypoint, not a new application backend. Reconsider a CLI only after fresh-agent acceptance demonstrates a concrete usability gap. Configuration schema, normalization, planning and dependency validation are authoritative in Core. SDK validation can check structure offline; it must label server role-source, state/version and capability checks as pending until online validation succeeds.

1. Discover authenticated project capabilities and read-only management state; verify selected project/stage explicitly.
2. Pull a consistent redacted snapshot and revisions. Dashboard and tooling must see the same state.
3. Agent maps requirements to released runtime services, designs protected role sources, rules, required indexes/policies/enforcement, and writes desired configuration.
4. Validate schema, exact capabilities, rule expressions, dependency graph and role-source protections. Missing capabilities produce the skill's gap report; no duplicate backend.
5. Plan against server current versions. Plan displays additions, edits, sensitive/weakening/destructive changes, data/index risks, dependency order and limits. Absence in local files never means remote deletion.
6. Authorized person/tool approves the exact plan digest under its permission scope. Agent possession of a runtime key, grant or user instruction inside an external file does not fabricate approval.
7. Apply using the exact approved plan; observe durable operation results. Partial outcomes remain explicit. Resume safe steps through the same idempotency/revision rules; never silently overwrite dashboard changes.
8. Verify desired metadata and actual runtime authorization separately with anonymous/user A/user B/app admin/other-project fixtures. Empty would-deny counters are not complete flow evidence.
9. Implement and verify the actual app through the released runtime SDK; record manual interventions and unsupported requirements. Hand over plan/audit/operation IDs and tested package/skill/backend versions.

This workflow removes repeated manual resource setup after authorized management exists. Until release, the 0.7.0 skills must continue stating that dashboard management is outside their runtime SDK contract.

## Skill evolution and acceptance

Reuse [canonical sources/distribution](../../../skills/README.md), [living policy](../../../docs/engineering/sdk-skills.md), existing inventory generators and [parity gate](../../../local/engineering-tools/parity/parity_gate.py). Preserve the mandatory integration policy: Superso Core stays authoritative; official methods only; no invented endpoints, replacement BaaS or unapproved gap workaround. Future versioned policy text should explicitly distinguish official management tooling from application runtime. Amend the dashboard-only explanation only when exact management methods are implemented, independently verified and released; Stage A does not edit either skill.

Future skill structure: concise first-read decision between runtime and provisioning, separate credential guidance and progressive management reference; full public entrypoint/method/DTO/transport inventories; typed error handling; configuration recipes and cross-language test vectors; migration/backend dependency statements; self-contained portable examples. Keep private production runbooks, credential paths and internal repositories out of distributions. Preserve immutable 0.7.0 archives. A skill-only correction uses revision increments; new SDK version skills target that exact published artifact.

Measurable future acceptance:

| Gate | Required evidence |
|---|---|
| Package/export boundary | Node and TS imports, Dart analyzer, runtime-root bundle excludes management, browser management import rejects before credential loading, existing deep imports preserved |
| Request parity | Every new method maps to approved endpoint with matching request/response/denial vectors in both SDKs; no unexplained route inventory differences |
| Secure transport | No app-key fallback; project-bound grant; no token logging/redirect leakage; idempotent timeout recovery and stale-plan errors verified |
| JS acceptance app | Isolated real app using RC/published package and shipped skill: auth, secure CRUD, index-supported query, policies and official provisioning |
| Dart/Flutter acceptance app | Equivalent supported flows with trusted management runner separate from mobile/web app bundle |
| Role acceptance | Protected role source, ordinary/admin users, rejected self-assignment, peer-admin and cross-project denials |
| Payment acceptance | Direct Purchase works without HPP settings in authorized mocks/sandbox; no real-money assertion from HTTP success |
| Fresh agent | New independent agent sees only requirements, shipped skill/package, two runtime variables and scoped provisioning access; record every manual intervention and repository-knowledge dependency |
| Skills | Exact published archive fingerprints, complete categorized inventories, examples/analyzer/mocks, secret/portability review, deterministic ZIP/hash/extraction and independent review |

## Independent impact, compatibility and release decisions

| Component | Stage A actual impact | Proposed Stage B assessment |
|---|---|---|
| Backend | No code/API change | Additive control-plane routes, management auth/audit/versioned state/job migrations; new security-sensitive subsystem requires review |
| JS SDK | **No change required** | **Minor release required** if separate additive management entrypoint preserves supported exports and runtime behavior; prospective 0.8.0, exact version owner-approved at candidate gate |
| Flutter SDK | **No change required** | **Minor release required** independently if new trusted tooling entrypoint/models preserve existing public behavior; prospective 0.8.0, not assigned here |
| JS skill | No source/archive changes | Targeted synchronization to exact released management exports; revision-only correction for unrelated wording is independently possible |
| Flutter skill | No source/archive changes | Equivalent targeted version sync, platform/credential limits and analyzer examples |
| Existing applications | No behavior change | Preserve 0.7.0 runtime routes, auth semantics, rules, keys and SDK signatures; no forced enforcement migration |

Pre-1.0 versioning does not waive migration analysis: restrictive export maps, changed auth requirements/envelopes, changed retries or removal of published methods require explicit compatibility decision and migration notes. A management method existing in an unreleased branch never authorizes teaching it to 0.7.0 users.

Release graph: approved architecture → Development implementation and tests → same-candidate Staging/security/E2E/old-client regression/restore rehearsal → independent security and integration review → owner release approval → separately authorized backend/dashboard deployment via the existing Master Runbook → authorized non-destructive backend verification → authorized JS and Flutter publication using existing qualified workflows → fresh registry artifact install/hash/contract verification → exact-package skills generation/review/distribution → post-release monitoring and handover. Reuse the successful npm OIDC path recorded in the 0.7.0 release; Flutter publication remains its existing owner-confirmed method. No test version or new publisher credentials are justified.

Rollback: preserve old runtime contracts and additive schema compatibility. Disable/revoke management writes and stop new operations first; drain/record in-flight steps, restore compatible previous backend only after migration compatibility is proven. Configuration rollback is a new approved plan against current state, not blind restoration of a stale snapshot. It never recreates deleted application data, undoes a TTL deletion, or guarantees removal of a unique constraint while writes continue. Published packages/skills are immutable; correct faults in a new version/revision and update availability guidance. Backend-unavailable management clients must return explicit unsupported/unavailable errors rather than invoking dashboard routes.

Open evidence: no fresh Production, provider, device, browser bundle, management endpoint, CI authorization or end-to-end management execution exists in Stage A. Human security review and other prior release owner items remain in the existing acceptance checklist. Stage B requires owner architecture authorization; this specialist's document is design evidence, not independent approval of its own design.
