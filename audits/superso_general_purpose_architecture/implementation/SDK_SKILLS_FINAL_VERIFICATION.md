# SDK skills — final verification (0.5.3 → 0.5.4 → 0.6.0)

**Final state:** both official skills (`superso-sdk`, `superso-flutter-sdk`) are synced to the published **0.6.0** SDKs, independently reviewed (AI, PASS-WITH-CORRECTIONS, corrections applied) and packed (`skills/dist/superso-sdk-v0.6.0.zip` `93bd4996…`, `superso-flutter-sdk-v0.6.0.zip` `c7e89953…`); all gates pass. The sections below are the chronological record (0.5.3 first; its "review open" note was resolved by the 0.5.3 review recorded further down).

## SDK 0.5.3 (ARCH-05)

Both official skills were synchronized to the **published** 0.5.3 packages on 2026-12-08 by a skills-engineer agent (AI). Nothing was committed, pushed or published by that work. Independent review of the skills: **open**.

## Packages pinned

| Package | Archive SHA-256 | Source match |
|---|---|---|
| npm `supersosdk` 0.5.3 | `5539caa1…25fe0e2` (integrity matches the registry `sha512-tbdCEdhM…`) | 176/176 `.d.ts` byte-identical to local source |
| pub.dev `superso_flutter_sdk` 0.5.3 | `92f835f2…acba43d` | 52/52 `.dart` byte-identical |

Pinned in `skills/release-manifest.json`; fetched to `.run/sdk-skills/packages-053`.

## Changes

| Skill | Modified | Added | Removed |
|---|---:|---:|---:|
| `skills/superso-sdk` | 73 | 0 | 0 |
| `skills/superso-flutter-sdk` | 74 | 2 (`references/migration-0.5.3.md`, `evaluations/verification-0.5.3.md`) | 0 |

Also `skills/README.md`, `skills/release-manifest.json`, `skills/dist/SHA256SUMS` and two new ZIPs; the 0.5.2 ZIPs are unchanged (hashes re-checked).

Content: one client with `SUPERSO_BASE_URL=https://api.superso.live/v1` + `SUPERSO_API_KEY`; all `/v1/v1`, two-client and origin-base guidance removed; `ConfigurationError` and the unversioned-base warning; id encoding/rejection; `referenceId`/`invoiceId` requirements; the error envelope and `requiredPermission`; six queue/logs methods marked deprecated (dashboard-only); Flutter `inbox.click` is POST. `users:admin` text unchanged.

Inventories: JS 858 callables, 249 HTTP dispatch rows, 244 unique shapes, 253 manifest endpoints (249 HTTP + 4 WebSocket). Flutter 1042 callables, 247 fixed + 1 dynamic CDN rows, 244 unique shapes, 248 manifest endpoints.

## Verification (run by the skills agent)

| Check | Result |
|---|---|
| JS `scripts/verify.sh` (0.5.3 package) | pass — inventories match regeneration, 2256 links, strict `tsc`, 21/21 mocks |
| Flutter `scripts/verify.sh` | pass — regeneration identical, analyzer clean, fixtures 40/40, acceptance 8/8, package tests 248/248, 1436 links |
| `manage_skills.py validate` / `pack` / `verify-dist` | 0 errors each |
| unittest | 22/22 |
| repository documentation checker | 0 errors, 0 warnings |

## Distribution

| ZIP | SHA-256 | Files |
|---|---|---:|
| `skills/dist/superso-sdk-v0.5.3.zip` | `de83fb91476d8b387259549ded07b0819647999eff4a79186b6b8b2d1bde3808` | 263 |
| `skills/dist/superso-flutter-sdk-v0.5.3.zip` | `a30aa685fadc72d2791420b60d7ce415a658e8aca95eee0d0a0870b8bf4e5585` | 195 |

## Open items

- Independent skills review (manifest `independentReview` still describes 0.5.2).
- JS 0.5.3 encodes a nested collection path `users/alice/tasks` as one segment (`users%2Falice%2Ftasks`), as Flutter already did; backend acceptance of that form is **unverified** — the skill says so. To be verified in workstream E.
- Flutter invalid notification ids surface as `NotificationError` code `VALIDATION_ERROR` (documented).
- npm registry signatures were not re-fetched; release commits recorded abbreviated (`7bcd397`, `97b0174`).

## Update to SDK 0.5.4 (2026-12-08)

Skills engineer (AI) synced both skills to the published 0.5.4 packages (npm tarball SHA-256 `789d6fd3…`, integrity `sha512-c5eJM+xY…`, gitHead `01c3c63`; pub.dev archive `150513e0…`, release `d807fc4`), and applied both 0.5.3 review corrections (`media.sessions.byJoinToken`; invalid ids fail the returned Future). Content: trusted order amounts, idempotency keys, server-only payment operations (`payments:server`), `PaymentErrorCodes`, read ownership/deprecation, Stripe webhook as merchant configuration; examples split purchase (app) / refund (server).

| Check | Result |
|---|---|
| JS `verify.sh` (0.5.4) | pass — 2,261 links, strict tsc, mocks 21/21 |
| Flutter `verify.sh` | pass — fixtures 41/41, package tests 253/253, acceptance 8/8 |
| validate / pack / verify-dist / unittest / docs checker | 0 errors / 0 / 0 / 22/22 / 0 errors 0 warnings |

Independent review (AI): **PASS-WITH-CORRECTIONS** — three wording fixes (Flutter installation links → 0.5.4; unversioned base "until 0.6.0"; invoiceId-only purchases de-duplicate by `Idempotency-Key`), applied; the unreleased v0.5.4 ZIPs were repacked under the same names (superseded candidates kept in `.run/sdk-skills/superseded-054-candidate/`), all gates re-run and passing.

Final ZIPs: `superso-sdk-v0.5.4.zip` `a250d50eba520ea2973bb7fa10e5906742c23acbdebc55b38bd53be9a5125b65` (263 files); `superso-flutter-sdk-v0.5.4.zip` `f645c7b3a3a2d217a32bbecc2c8663fce94b193f921debb0c95766ed992b63fa` (197 files). Earlier ZIPs unchanged. Open: record this review in the manifest's `independentReview` fields. Live backend behaviour is documented from the deployed contract (1e8d068), not exercised by the skill mocks.

## Update to SDK 0.6.0 (2026-12-08) — final

Skills engineer (AI) synced both skills to the published 0.6.0 packages (npm tarball SHA-256 `0c5163646480f2b7…`, gitHead `03c3b2d`; pub.dev archive `36af7da0bf78cdf4…`, release `a2f236e`); published files byte-identical to local sources. Content: strict versioned base (`allowUnversionedBaseUrl` only for proxies), removed queue/logs, typed policy errors, `AuthorizationErrorCodes`, `auth.users.create`, `auth.devices`, token-scoped inbox, payments.merchant; new `references/authorization.md` (identical in both skills: roles in the app's own write-protected collection, grammar and limits, role-only ≠ admin-only, trusted keys with public Allowed IPs, report-only transition, dashboard locations, known limitation on acting on other app admins); all `users:admin` guidance rewritten per plan 14 incl. both generators.

| Check | Result |
|---|---|
| JS `verify.sh` (0.6.0) | pass — 2292 links, strict tsc, mocks 21/21 |
| Flutter `verify.sh` | pass — fixtures 43/43, package tests 275/275, acceptance 8/8, 1498 links |
| validate / pack / verify-dist / unittest / docs checker | 0 / 0 / 0 errors; 22/22; 0 errors 0 warnings |
| `shasum -c SHA256SUMS` | all 8 archives OK (0.5.2–0.5.4 unchanged) |

Independent review (AI): **PASS-WITH-CORRECTIONS** — dashboard locations (medium), stale Flutter base-URL sentence, ambiguous "owner" role example, incomplete limits/trusted-key conditions; all applied, unreleased ZIPs repacked (superseded candidates kept in `.run/sdk-skills/superseded-060-candidate/`), gates re-run. Reviews for 0.5.4 and 0.6.0 recorded in the manifest's `independentReviews`.

Final ZIPs: `superso-sdk-v0.6.0.zip` `93bd499604fe6f2b2eac331f0ae5f038a05c394dd447418c170eb71f5c6eaac3` (265 files); `superso-flutter-sdk-v0.6.0.zip` `c7e899539b164bba0ea4e801f82603aa8980b8830f945aa80feee76fd6b7f0e5` (201 files).

Open: plan-14 fresh-project agent acceptance not run (SDK fresh-project tests were run instead, see [report](FRESH_EXTERNAL_PROJECT_TEST_REPORT.md)); Flutter generated coverage text says 40 fixture tests (actual 43); skill distribution channel (how skills reach users) unchanged and outside this mission.

## 0.7.0 (revision 2), 2026-12-09

Both skills now target the published SDK 0.7.0 (`supersosdk` sha256 `e3b6ab33…`, gitHead `395ee80`; `superso_flutter_sdk` archive sha256 `0bacc4c4…`). Published JS `dist` (178 files) and Flutter `lib` (53 files) are byte-identical to the local sources. Counts (before → after): JS callables 861 → 873, methods 557 → 567, dispatch rows 253 → 261; Flutter callables 1055 → 1081, methods 561 → 576, dispatch rows 252 → 260; unique HTTP shapes 248 → 256 in both (the 8 new notification routes, identical in both).

| Step | Result |
|---|---|
| fetch (pinned digests, new directory) | verified |
| JS `verify.sh` | 717 package hashes match, 2325 links, strict `tsc`, 22/22 mock tests |
| Flutter `verify.sh` | regenerated output diffs clean, 1540 links, analyzer/format clean, main fixture 44/44, published package tests 290/290, acceptance fixture 8/8 |
| `manage_skills.py validate` / `unittest` / `pack` / `verify-dist` | 0 errors / 22 tests pass / 0 errors / 0 errors |
| Revision 1 independent review (AI) | PASS-WITH-CORRECTIONS ([review](../../../work/initiatives/SDK-SKILLS/review-0.7.0.md)): `preferences.list()` overclaim, one stale payments line, missing line references |
| Revision 2 | corrections applied; ZIPs `superso-sdk-v0.7.0-r2.zip` (`b6e95dd6…`) and `superso-flutter-sdk-v0.7.0-r2.zip` (`5926ba7f…`); r1 ZIPs superseded and unreleased; 0.6.0 and older unchanged |

Not verified by these checks: live backend enforcement (user scoping, `FORBIDDEN_USER`, device 404, 415, `PROTECTED_TARGET`, payment-read 404, owner-ruled realtime) and real `testEvent`/`queue.retry` delivery. These are covered by the backend tests, Staging and the Production key-based checks, not by the skill examples (mock-based). Actual AI-client skill discovery was not tested. Independent re-review of revision 2 (AI): PASS-WITH-CORRECTIONS; round-1 findings fixed, bookkeeping and hashes consistent, ZIPs clean. Low items deferred to the next revision: troubleshooting.md:7 sentence fragment; stale `preferences.js` line numbers in 8 notifications.md rows; `reviewedCandidateHashes` still lists 0.5.2-era hashes; `skillReleaseStatus` says re-review pending. Note: `validate` with the default package directory reports the 0.7.0 package missing (fetch not run there); with `--package-dir .run/sdk-skills/packages-070` it reports 0 errors.

## 0.7.0 revision 3: mandatory integration policy (2026-12-09)

Owner requirement: a dedicated `MANDATORY_INTEGRATION_POLICY.md` in both skills (11 mandatory rules: Superso as the mandatory backend, official SDK only, no parallel backend or alternative provider, no SDK bypass, no invented APIs, authorization boundaries, gap reporting with owner approval, no privileged keys in clients), and a mandatory first-read instruction at the top of both `SKILL.md` files (also in the frontmatter description and both reference indexes). The two policies are equivalent (differences: package names and SDK-specific non-violation wording). Conflict check: the only conflicting guidance was the JS skill's private-notes fallback ("trusted server with explicit ownership checks") in `database.md`, `realtime.md`, `security.md`, now "stop, file a gap report, obtain owner approval"; no alternative-provider, raw-HTTP or own-backend guidance exists in either skill's examples. Named non-violations: SDK-documented helpers and CDN download, the skills' own mock/test code, server components using trusted keys through the SDK where the security guidance allows, owner dashboard configuration, the documented proxy option, non-backend code.

| Check | Result |
|---|---|
| `validate` (package dir `.run/sdk-skills/packages-070`) / `unittest` / `pack` / `verify-dist` | 0 errors / 22 pass / ok / 0 errors |
| JS `verify.sh` | 22/22 mocks, 2336 links, strict `tsc` |
| Flutter `verify.sh` | 44/44 main, 290/290 published tests, 8/8 acceptance, 1548 links, analyzer clean |
| ZIPs | `skills/dist/superso-sdk-v0.7.0-r3.zip` sha256 `ed2e4a802000ff7f…` (268 files); `skills/dist/superso-flutter-sdk-v0.7.0-r3.zip` sha256 `171ac43fd8bbd469…` (204 files); policy file present in both; `SHA256SUMS` appended; r1, r2 and 0.6.0-and-older ZIPs byte-identical |

No backend, SDK source or published package version was changed.
