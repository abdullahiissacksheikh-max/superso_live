# Release engineering

Status: process specification, reviewed 2026-12-06. Owner: project owner. No release, tag, publication or deployment is created by this document.

- Version backend, JS SDK and Flutter SDK independently. Backend has no established version scheme (owner decision).
- Build once, verify, promote the same artifact where possible; frontend is per-environment (see [CI/CD](cicd.md)).
- Every release has a manifest from [RELEASE_TEMPLATE](../../releases/RELEASE_TEMPLATE.md) and an entry in the [registry](../../releases/RELEASE_REGISTRY.md).
- Breaking change = path, required field, envelope, status code, auth requirement, or SDK public signature. It needs migration notes for existing consumers, announced before rollout.
- Released compatibility requirement: AUTH VNEXT requires `users:admin` keys for `/v1/users/*` ([migration impact](../../AUTH_VNEXT_RELEASE_HANDOVER.md)).

## Compatibility matrix (evidence-based)
| Backend | JS SDK | Flutter SDK | Evidence | Limit |
|---|---|---|---|---|
| 0.5.1-era routes | 0.5.1 | 0.5.1 | [inventory](../internal/SDK_ROUTE_COMPATIBILITY.md): 244 of 249 method/path pairs match; 5 mismatches | static match, not live behaviour |
| AUTH VNEXT working tree | 0.5.1 / 0.5.2 candidate | 0.5.1 / 0.5.2 candidate | [compatibility audit](../../AUTH_SDK_COMPATIBILITY.md), mock tests | historical local/mocked results only; current readiness stays in canonical AUTH status |

Historical6December static review did not check publication status; later AUTO-01 registry metadata is in [release evidence](../../work/initiatives/OPS-READINESS/release-automation-evidence.md). Earlier reports: [JS](../internal/WEB_SDK_0.5.1_RELEASE_REPORT.md) and [Flutter](../internal/FLUTTER_SDK_0.5.1_RELEASE_REPORT.md) reports.

## Strategies (future options, none claimed)
| Strategy | Note |
|---|---|
| Recreate (repository/reported procedure; live unverified) | brief outage; drops WebSockets and live media |
| Rolling / blue-green | need two instances; in-process hub and SFU do not share state; schema must serve both versions |
| Canary | same constraints plus traffic splitting |
| Feature flags | would need to be built |

No zero-downtime claim is made. Drain plan to design: announce, stop new sessions, wait or end media, then restart.

## Candidate and documentation gates

[AUTH status](../../AUTH_VNEXT_STATUS.md) supersedes earlier compile-failure/stub descriptions. Later local results are historical evidence, not tests rerun by the documentation mission. Backend, JS and Flutter versions are independent; a matching version number is not compatibility proof. Record old-client, new-client and denial cases against the exact backend candidate. Any uncommitted candidate uses a nonsecret file-digest manifest and named scope; it is not a release tag.

Before approval, update impacted service/API, schema/migration, threat model, SDK examples/contracts, environment, operator runbook, task evidence and changelog. Assign independent reviewer and release operator; missing approval, backup, artifact or acceptance evidence keeps the production gate closed. Runtime controls and CI adoption remain separate implementation tasks.

## OPS operational evidence boundary

[Operational stage qualification](../../work/initiatives/OPS-READINESS/stage-evidence.md) records actual disposable local restore/migration, tenant/session negative fixtures and both SDK mock suites. These do not verify a deployed Development/Staging candidate or Production backups. The same verified candidate must pass Staging and independent review before explicit owner release approval; deployment and post-deploy smoke/monitoring remain separately authorized. OPS-10 supplies a static owner checklist, not live Production readiness.

## Mandatory SDK impact assessment

Every product feature, bug fix and backend/security change must record both official SDK decisions independently: **No change required**, **Patch release required**, **Minor release required**, or **Major release required**. Assess endpoints, request/response fields, auth/authz, error/retry contracts, realtime events, public capabilities and existing client behavior. Use supported official methods; any public capability without an SDK method needs a documented reason and owner/contract review, not an ad hoc client HTTP workaround. Internal-only changes may explicitly need no SDK release.

Record API/DTO/source evidence, old/new client compatibility tests and migration impact. Breaking contracts require an explicit migration/rollout plan; choose each package version from its actual impact, never manufacture versions to test publication. Keep long-lived contract knowledge in service/API docs and typed SDK source; versions alone are not parity evidence.

## Existing publishing and approved release execution

Canonical SDK source is `supersosdk/` and `superso_flutter_sdk/` here; dedicated repositories and inspected source scopes are recorded in [dated publisher evidence](../../work/initiatives/OPS-READINESS/release-automation-evidence.md). Existing packages0.5.2 are published. GitHub push and package publication are separate events unless that precise automated path is established and verified. Preserve prior working authentication/publication methods; no new version or workflow solely to satisfy a checklist.

For a genuine update, assess each SDK independently: no implementation change, implementation change, documentation/skill-only update, or breaking change requiring compatibility planning. Then choose no version change/patch/minor/major from actual impact as appropriate. Update supported official source/contracts/docs/skills, relevant tests, package validation, version/changelog and approved release-repository synchronization. Do not overwrite concurrent changes. Record exact approved source/release commit, publication evidence and fresh installation/compatibility; authentication never grants push/publication authority.

### Flutter — established publication; automation optional

Owner confirms the existing authorized pub.dev publication method has worked; package **superso_flutter_sdk0.5.2**, repository **abdullahiissacksheikh-max/superso_flutter_sdk**, and prior release records support publication. The earlier read-only tree/API inspection found no GitHub publishing workflow. That limits **automatic GitHub publication** evidence; it does not mean Flutter publishing is unavailable. Reuse the existing owner-authorized pub.dev method. Do not create a replacement workflow, repeatedly log in, or bump a version merely to close an operational checkbox.

The existing operator procedure is documented in the [historical Flutter release report](../internal/FLUTTER_SDK_0.5.1_RELEASE_REPORT.md): use the authorized existing pub.dev publisher and `flutter pub publish` from the release package directory only after release approval. That earlier report is not fresh0.5.2 execution evidence; current publication success is separately owner-confirmed/recorded. No command is run here.

For a genuine Flutter change: implement/test/analyze/format/package validation and dry run as applicable → version/changelog/docs/skills → synchronize dedicated repo → authorized push → separate authorized pub.dev publication → verify registry version, installation and compatibility → release registry/handover. GitHub push is not a publish event. Automatic Flutter publishing is a deferred optional enhancement unless explicitly required by a future task; it does not block unrelated Superso work.

### JavaScript — configured npm OIDC; first genuine release pending

Package **supersosdk0.5.2**, repository **abdullahiissacksheikh-max/superso_sdk**. Preserve existing **publish-npm.yml**, **npm-release** environment and owner-configured Trusted Publisher. The dated API inspection showed manual dispatch with exact release_version input, id-token permission and0runs. Classify as **configured, awaiting first genuine release verification**, not operational OIDC proof or an unrelated-feature blocker. Do not introduce long-lived tokens, recreate the publisher or require repetitive npm login when the approved OIDC path suffices.

For a genuine JS change: implement/typecheck/build/test/compatibility/package contents → version/changelog/docs/skills → synchronize dedicated repo → authorized push of exact candidate → authorized existing workflow dispatch with exact version → verify run head_sha and successful OIDC/publication → npm version and fresh install → registry/handover. Do not dispatch or publish merely for validation. Environment protection gaps and candidate binding must be recorded accurately; manual owner approval is still required and not inferred from authentication or empty protection rules.

### Production and SDK release order

After applicable Development/Staging acceptance and explicit owner release approval, follow the [authoritative Production Master Runbook](SUPERSO_PRODUCTION_INFRASTRUCTURE_MASTER_RUNBOOK.md). Reuse established operator-driven SSH/source/build/backup-and-isolated-restore/activation/health/rollback procedures. Historical success is distinct from a fresh release preflight; unattended VPS automation is separate and optional. Do not rebuild the deployment architecture or change Miftax.

Keep exact candidate/artifact, migration/previous-binary compatibility, backup/restore, authorized functional checks and post-release records. Backend capabilities must be available before a dependent SDK is published. Required relevant flow is Development → Staging → Owner Release Approval → authorized push/deploy → SDK publication where required → Post-release Verification → documentation/handover. Documentation-only changes do not deploy; neither SDK is published when no change is required. No release operation is executed by this documentation mission.

## Official AI skill release gate

Use [living skill policy](../engineering/sdk-skills.md) and [canonical sources/distribution](../../skills/README.md). Every change separately assesses backend, both SDKs and both skills. A published SDK contract change requires its skill to match the exact published artifact; a required skill update unfinished means the release is not fully complete. Pre-publication drafts remain labelled. No SDK impact means preserve SDK and skill versions unless a targeted skill-only correction is justified. A skill-only correction increments skill revision and regenerates an immutable ZIP, without npm/pub.dev release. JS-only/Flutter-only/both cases preserve independently unaffected artifacts. Existing owner authorization, backend-before-dependent-SDK ordering and genuine publishing workflows remain unchanged.
