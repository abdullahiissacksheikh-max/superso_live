# 19 — GitHub and release plan

Repositories: `superso_live` (backend, dashboard, Flutter SDK source, skills), `superso_sdk` (JS SDK, GitHub `abdullahiissacksheikh-max/superso_sdk`, local `supersosdk/`), `superso_flutter_sdk` (GitHub release repository). Rules: [release](../../docs/operations/release.md), [Git policy](../../docs/engineering/git-policy.md). Pushes, publications and deployments each need explicit owner approval.

## Order

| Step | Release | Contents | Gate |
|---|---|---|---|
| 1 | Backend hotfix A0 | rules enforcement | Staging + review + owner approval → Production per Runbook |
| 2 | Backend A-compat (owner decision 4) | `/v1/v1` alias | same; may ride with step 1 |
| 3 | SDKs 0.5.3 | Workstream A | both suites + contract tests + independent review; GitHub push → tags `v0.5.3` → npm (OIDC workflow) / pub.dev (owner-confirmed method) → verify registry → clean installs → skills revision for 0.5.3 |
| 4 | Backend B | payment security, idempotency, webhooks, enforcement modes, rate limits, callback allowlist | migrations pre-checked; report-only first |
| 4b | SDKs 0.5.4 (both) | B-dependent client features: `Idempotency-Key`/`idempotencyKey` pass-through, `USER_TOKEN_REQUIRED` and `IN_PROGRESS` typed handling, `order` reference (T1) | only after step 4 is in Production; skills revision after publication |
| 5 | Backend C + dashboard D | policies, trusted key, users admin, notifications/storage policies | security acceptance criteria (18) |
| 6 | SDKs 0.6.0 | J9-J13 / F-equivalents | only after step 5 is in Production |
| 7 | Skills for 0.6.0 | E | after published 0.6.0 verified |

## Versioning rationale

0.5.3 is a patch **only with** J1b (origin-base payment compatibility) and the `referenceId ?? invoiceId` rule (review K): then no working call starts failing; only inputs that already produced broken requests are rejected (scheme-less, query-in-base, whitespace in Flutter). 0.6.0 is required because 0.x semver treats minor bumps as breaking: strict base URL errors and removal of phantom methods.

## Per-SDK checklist

Version, CHANGELOG, README/API docs → package content check (`npm pack --dry-run`, `dart pub publish --dry-run`) → dependency compatibility → full suites → commit (owner-approved) → push → verify remote commit → tag → publish → verify registry version/digest → install in clean external projects → URL harness against the published artifact → update skill to the verified artifact.

JS prerequisite: local history must contain the published `d2ef19d` (fetch from GitHub; AUD-021) before building 0.5.3.
