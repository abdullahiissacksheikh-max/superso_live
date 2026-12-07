# Release engineering

Status: process specification, reviewed 2026-12-06. Owner: project owner. No release, tag, publication or deployment is created by this document.

- Version backend, JS SDK and Flutter SDK independently. Backend has no established version scheme (owner decision).
- Build once, verify, promote the same artifact where possible; frontend is per-environment (see [CI/CD](cicd.md)).
- Every release has a manifest from [RELEASE_TEMPLATE](../../releases/RELEASE_TEMPLATE.md) and an entry in the [registry](../../releases/RELEASE_REGISTRY.md).
- Breaking change = path, required field, envelope, status code, auth requirement, or SDK public signature. It needs migration notes for existing consumers, announced before rollout.
- Known pending break: AUTH VNEXT requires `users:admin` keys for `/v1/users/*` ([migration impact](../../AUTH_VNEXT_RELEASE_HANDOVER.md)).

## Compatibility matrix (evidence-based)
| Backend | JS SDK | Flutter SDK | Evidence | Limit |
|---|---|---|---|---|
| 0.5.1-era routes | 0.5.1 | 0.5.1 | [inventory](../internal/SDK_ROUTE_COMPATIBILITY.md): 244 of 249 method/path pairs match; 5 mismatches | static match, not live behaviour |
| AUTH VNEXT working tree | 0.5.1 / 0.5.2 candidate | 0.5.1 / 0.5.2 candidate | [compatibility audit](../../AUTH_SDK_COMPATIBILITY.md), mock tests | historical local/mocked results only; current readiness stays in canonical AUTH status |

Publication status of any version on npm or pub.dev was not checked by this mission; see [JS](../internal/WEB_SDK_0.5.1_RELEASE_REPORT.md) and [Flutter](../internal/FLUTTER_SDK_0.5.1_RELEASE_REPORT.md) reports.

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
