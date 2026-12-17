# Official SDK skills: source, verification and living releases

Status: current owner-authorized maintenance policy, 7 December 2026. Owner: SDK maintainers; reviewer: a different implementation/security/integration reviewer. This is local workflow policy, not newly activated CI or automatic model-client discovery.

## Canonical source and distribution

Editable skills live once in `skills/superso-sdk/` and `skills/superso-flutter-sdk/`. The [skill index](../../skills/README.md), machine release manifest and `skills/dist/` identify exact SDK version, skill revision, provenance, coverage and archive hashes. ZIPs are generated from these sources; never edit extracted copies independently or overwrite an older released ZIP. Parent tools are repository release tooling; each delivered skill is self-contained for external apps and cannot require private backend/runbook access.

Published npm/pub.dev artifacts are authoritative for available external methods. Local unreleased changes cannot establish published support. Record registry URL/archive SHA, release commit where verifiable, inspection date and discrepancies (including stale packaged README/changelog text). Inspect exports/declarations/implementation, HTTP/socket contracts, configuration, errors and supported platforms. Backend-only, dashboard/internal/admin, deep-only and unsupported surfaces must be classified, never advertised as client methods. Ordinary client keys must never be treated as confidential server credentials; `users:admin` keys belong only in trusted server contexts.

## Every-task impact assessment

Record **backend**, **JavaScript SDK**, **Flutter SDK**, **JavaScript skill**, and **Flutter skill** impact independently. For each SDK assess endpoints, signatures, requests/responses, auth/permissions, error/retry behavior, socket events, configuration, platform/support/deprecation and version changes. Each skill decision is no change, targeted contract/docs/example correction, or new supported-version synchronization, with evidence. Do not rebuild unrelated content or bump an SDK just to fix skill documentation.

**Whenever a published SDK contract changes, synchronize its corresponding official AI skill to that exact published contract.** A release with required skill work unfinished is not fully complete. Backend availability must precede publication of a dependent SDK; skill pre-release drafts remain labelled until the exact published artifact is verified. Independent SDK versions need not match.

## Release scenarios

| Change | Required result |
|---|---|
| Backend/dashboard without SDK contract impact | Preserve both SDK and skill versions unless an independently justified documentation correction exists; record five impact decisions |
| JavaScript SDK only | Test/version/changelog JS SDK, prepare targeted JS skill, follow existing approved npm OIDC path, verify published package, synchronize exact skill evidence, validate/package/archive; preserve Flutter unless affected |
| Flutter SDK only | Equivalent Flutter package/skill work using existing authorized pub.dev publication method; preserve JS unless affected |
| Both SDKs | Independently qualify, publish where approved, synchronize and package both; do not force equal versions |
| Skill-only correction | Increment affected skill revision, preserve SDK version, validate/examples/review and produce new immutable revision archive; no npm/pub.dev publication |

Every skill records `sdkVersion`, `skillRevision`, `releaseStatus`, inspection/verification date, package checksum and coverage inventory version. Initial revision archive names are `superso-sdk-v<SDK>.zip` and `superso-flutter-sdk-v<SDK>.zip`; later corrections use `-r<revision>.zip` (revision2 onward). Preserve prior archives and hashes; archive publication/distribution is separate from SDK registry publication.

## Verification and drift gate

Use [canonical skill tooling](../../skills/README.md) to validate and package. Reuse the existing repository documentation checker for engineering navigation. Skill checks must cover metadata/version alignment, source/package fingerprints, full public callable and endpoint inventory classification, references/examples/evidence, links, supported imports/signatures, security/portability, archive content equality and extraction. A source fingerprint mismatch requires impact assessment, not automatic SDK or skill changes. Regenerate inventories against the exact published artifact; do not silently remove methods to obtain a pass.

Classify each example as type/analyzer verified, mock executed, unverified platform integration or explicitly unsupported. Socket/media/real device/capture/CORS/provider verification cannot be inferred from mocks. Preserve numeric denominators and independently review coverage; public methods, constructors/functions/accessors, transport calls and unique endpoints are distinct counts. External-app acceptance should use only the distributed skill and exact public package in disposable fixtures; label simulated agents versus actual clients. Do not call Production or paid providers to qualify documentation.

Prefer existing tools and exact version packages, no global installation or credential changes. ZIPs exclude dependencies/caches/.git/temp/secret/private-infrastructure material. Run meaningful negative drift/security/packaging tests before release and record the command, candidate, date, environment, result and independent reviewer in existing task/release records. This mission does not publish SDKs, dispatch workflows, deploy, commit or push.
