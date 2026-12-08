# Independent QA final report — ARCH-01 implementation

Reviewer: independent AI QA agent (did not write the reviewed work). Date 2026-12-08. Read-only review: no commits, pushes, publications or Production credentials. The only file written is this report. Production was probed only with unauthenticated HTTPS requests.

## Verdict: **PASS-WITH-OPEN-ITEMS**

Every technical claim I re-ran matched: test counts, published artifacts, GitHub heads, the live dashboard build and the unauthenticated Production behaviour. The status documentation is less reliable. The master status, two task records and several report headers describe an earlier state. Canonical project knowledge (HANDOVER, ACTIVE_WORK, PROJECT_STATUS, RELEASE_REGISTRY) contains no ARCH entries. All ARCH records, evidence, skills and the parity tool are still uncommitted (untracked) in Git. None of this blocks the delivered software, but ARCH-01/ARCH-11 cannot be closed until it is fixed and the owner items below are settled.

## 1. Reproduced results

| Check | Command | Result | Matches claim |
|---|---|---|---|
| Full Go suite | `GATE_PORT=55800 bash .run/gate.sh` | exit 0; **37 packages ok, 0 FAIL**, 132 without tests | yes (BACKEND report: 37 packages) |
| JS SDK | `cd supersosdk && npm test` | **211 tests, 211 pass, 0 fail, 0 skip** (local tree; the 2 monorepo-only skips seen in CI do not apply here) | yes (211; CI 209 + 2 skips) |
| Flutter SDK | `cd superso_flutter_sdk && flutter test` | **+275: All tests passed** | yes (275) |
| Dashboard | `cd frontend && npm run build` (`tsc -b && vite build`) | exit 0; 357 modules; main chunk `index-BvEcXYJ_.js` (`dist/` is git-ignored) | yes |
| Parity gate | `parity_gate.py --no-write` | backend 275, JS 252, Flutter 252, common 252, explained 22, **failures 24 → FAIL (exit 1)** | yes. The 24 failures are exactly the **12 pending-owner notification routes** × 2 directions (backend∖JS, backend∖Flutter). No JS≠Flutter difference and no SDK call to a missing route |
| Parity self-test | `--self-test` | 10/10 OK | yes |
| Evidence result files | parsed JSON | Staging A0/A0b 22/22, ARCH-13 23/23, B 23/23, C 27/27, D 9/9, external JS 0.6.0 9/9, Production-script dry run on Staging 14/14 | yes |
| Evidence secret scan | regex for Stripe/whsec/JWT/DSN patterns over `evidence/` and deploy logs | 0 hits | — |
| Skills ZIPs | `shasum -c skills/dist/SHA256SUMS` | 8/8 OK; 0.6.0 hashes `93bd4996…`, `c7e89953…` match SDK_SKILLS_FINAL_VERIFICATION | yes |

## 2. Published artifacts and GitHub

| Item | Observed | Claimed |
|---|---|---|
| npm `supersosdk` | `dist-tags.latest = 0.6.0`, `gitHead 03c3b2d16c2a…`, published 2026-12-08T13:56:30Z | 0.6.0 / `03c3b2d` ✔ |
| npm run `48075247406` | `success`, headSha `03c3b2d…` | ✔ |
| pub.dev `superso_flutter_sdk` | latest 0.6.0, published 13:55:01Z, archive SHA-256 `36af7da0bf78cdf4…` | ✔ |
| GitHub `superso_live` main | `a62c4f78f6a9…` (pushed 13:52:03Z) | `a62c4f7` ✔ |
| GitHub `superso_sdk` main | `03c3b2d16c2a…` (13:52:12Z) | `03c3b2d` ✔ |
| GitHub `superso_flutter_sdk` main | `a2f236e` "Release v0.6.0" | ✔ |
| Order | push (13:52) → pub.dev (13:55:01) → backend/dashboard activation (13:55:15/18) → npm (13:56:30); C (backend for 0.6.0) live since 13:38 | consistent with plan 21 ("0.6.0 after C is in Production") and "push before publication" |

## 3. Production black-box (no credentials, 2026-12-08)

| Request | Status |
|---|---|
| `GET /health`, `GET /ready` | 200, 200 |
| `GET https://superso.live/` | 200; `index.html` SHA-256 prefix **`e07de76d7ad8d7e7`**, the value in the a62c4f7 deploy log. Its asset `index-BvEcXYJ_.js` matches my local build of the current tree |
| `GET /v1/database/collections`, `/v1/users/`, `/v1/payment/gateway`, `/v1/notifications/inbox` | 401 each |
| `POST /v1/payment/refund`, `POST /v1/users` | 401, 401 |
| `GET /api/v1/projects/<random uuid>/{payment/gateway, security/policies, security/modes, payment/gateway/callback-hosts}` | 401 each |
| `POST /v1/stripe/webhook/<random uuid>` | 404 |
| `GET /v1/v1/payment/gateway` (no key and bad key) | 401 with `Deprecation: true`, `Sunset: Wed, 31 Mar 2027 00:00:00 GMT` |
| `GET /v1/v1/database/collections` | 404 (alias correctly narrow) |

Not verifiable without credentials (and not claimed as verified by the reports): key-based authorization in Production; dashboard screens in a signed-in session.

## 4. Inconsistencies found (file:line → fix)

Paths are relative to `audits/superso_general_purpose_architecture/implementation/` unless stated.

| # | Location | Problem | Fix |
|---|---|---|---|
| 1 | `MASTER_EXECUTION_STATUS.md:14` | ARCH-09 "approval … release pending". The dashboard was released at 13:55 (VPS report :87-100, live hash verified) | status per lifecycle (passed, deployed a62c4f7), evidence → FRONTEND report |
| 2 | `MASTER_EXECUTION_STATUS.md:15` | ARCH-10 "approval … publication pending". 0.6.0 is published on both registries | passed (published + verified); keep "parity gate FAIL pending owner on 12 routes" |
| 3 | `MASTER_EXECUTION_STATUS.md:16` | ARCH-11 "pending". Releases, deployment verification and this QA are under way | in-progress |
| 4 | `MASTER_EXECUTION_STATUS.md:20` | "Production: `f8c71de` … npm/pub.dev 0.5.3". Live is `a62c4f7`; SDKs are 0.6.0 | Production `a62c4f7` since 13:55 UTC; SDKs 0.6.0 |
| 5 | `MASTER_EXECUTION_STATUS.md:10` | "skills review open". 0.5.3/0.5.4/0.6.0 skill reviews are recorded (INDEPENDENT_SECURITY_REVIEW_FINAL.md:12, SDK_SKILLS_FINAL_VERIFICATION.md:76) | skills 0.6.0 synced + reviewed |
| 6 | `MASTER_EXECUTION_STATUS.md:18` | broken link `../../../../work/tasks/ARCH-13.md` (one `../` too many) | `../../../work/tasks/ARCH-13.md` |
| 7 | `MASTER_EXECUTION_STATUS.md` (whole) | no rows for the ARCH-13 hotfix release, D/0.6.0 release, or links to final reports | add links to VPS/NPM/PUB_DEV/FRESH/PRODUCTION_VERIFICATION reports |
| 8 | `work/tasks/ARCH-09.md:4` | "approval … owner release approval pending". Approval was given and the release done ("Approve D and 0.6.0") | update status + evidence |
| 9 | `work/tasks/ARCH-10.md:4` | "publication approval pending". Published | update status + evidence |
| 10 | `work/tasks/ARCH-11.md:4` and `:16` | "pending", evidence "(recorded as work proceeds)" is empty | in-progress; link this report and the release reports |
| 11 | `work/tasks/ARCH-07.md:4` | "SDK 0.5.4 publication in progress". 0.5.4 was published at 08:58 | published + verified |
| 12 | `work/TASK_REGISTRY.md:124-126` | ARCH-09/10 approval, ARCH-11 pending. Same staleness as #1-3 | align with the task records |
| 13 | `A0_DATABASE_SECURITY_REPORT.md:3`, `:36` | "approval … awaits owner approval", "Not yet deployed". Deployed `2438cdd` 04:28 UTC | passed/deployed; link the VPS report |
| 14 | `A0B_REALTIME_SECURITY_REPORT.md:3` | same as #13 | same |
| 15 | `AUTHORIZATION_IMPLEMENTATION_REPORT.md:3` | says "deployed to Production 13:38" and then "Not deployed; SDK 0.6.0 and dashboard (D) follow" | delete the trailing "Not deployed…" sentence |
| 16 | `BACKWARD_COMPATIBILITY_REPORT.md:16` | "Result: pending owner sudo", superseded by the section at :20 | "Result: see the Production impact assessment below" |
| 17 | `SDK_SKILLS_FINAL_VERIFICATION.md:1`, `:3` | title "SDK 0.5.3" and "Independent review … open", superseded by the 0.6.0 section (:65-80) | retitle and state the final 0.6.0 status at the top |
| 18 | `VPS_DEPLOYMENT_REPORT.md:20`, `:52`, `:85` | defer the key check to "ARCH-11"/"ARCH-10/11" fresh tests. The fresh tests ran only on Staging; the Production key check is an owner action | point to PRODUCTION_VERIFICATION_REPORT (owner-pending) |
| 19 | `PAYMENT_SECURITY_IMPLEMENTATION_REPORT.md:17`, `:43` | transition reads "until ARCH-08 / SDK 0.6.0". Both have shipped, but transition reads remain (INDEPENDENT_SECURITY_REVIEW_FINAL.md:28) | name the actual end condition (owner sign-off + enforcement switch) |
| 20 | `FRESH_EXTERNAL_PROJECT_TEST_REPORT.md:12`, `PUB_DEV_PUBLICATION_REPORT.md:41` | the Flutter 0.6.0 external "pass" has only the test source, no recorded output/result file, unlike JS (`external_js060_staging_result.json`) | add the run output or mark the result as not preserved |
| 21 | `../README.md:3`, `../21_FINAL_IMPLEMENTATION_PLAN.md:3` | "Planning only — no implementation" with no pointer to the implementation | add a pointer to `implementation/MASTER_EXECUTION_STATUS.md`. Keep the historical text |
| 22 | `work/HANDOVER.md`, `work/ACTIVE_WORK.md`, `PROJECT_STATUS.md`, `releases/RELEASE_REGISTRY.md` | **0 references to ARCH-**. RELEASE_REGISTRY ends at supersosdk 0.5.2. Six Production releases and SDK 0.5.3/0.5.4/0.6.0 (both) plus skill revisions are not registered (AGENTS.md "update affected canonical knowledge/evidence/handover after every actual system change") | register the releases and add ARCH-01 to ACTIVE_WORK/HANDOVER/PROJECT_STATUS |
| 23 | Git state of `superso_live` | `audits/` (all plan + implementation + evidence), `skills/`, `work/tasks/ARCH-01…14.md`, `local/engineering-tools/parity/` are **untracked**, and `work/TASK_REGISTRY.md` is uncommitted. None of the mission's evidence, the skills sources or ZIPs, or the parity gate is in GitHub. Separately, the `supersosdk/` copy tracked in `superso_live` differs from its nested repo (03c3b2d) by 57 files (pre-existing shared-tree state) | owner-approved documentation/tooling commit, scoped to these paths only (do not sweep in other people's changes) |

## 5. Plan coverage (21-document plan, workstreams of plan 21)

| WS | Delivered | Not delivered / deviations |
|---|---|---|
| A0 | `checkRule` (ok, err) on 11 call sites + legacy routes; `parseProjectAndID`; EnsureDefault fix; tests fixed/unfixed; Staging 22/22; Production `2438cdd` with impact assessment, backup/restore | key-based Production check (owner) |
| A0b | realtime read-rule enforcement (off-loop, cache, revocation re-check), per-project token validation (F15), rename/delete rule-checked (interim) → `database.manage` in C | R5 accepted race; F7 (ownership rules on realtime refused, not filtered) |
| A | JS/Flutter 0.5.3: canonical base URL, id encoding, error envelope, inbox POST; published + artifact=source; skills 0.5.3 | git tags `v0.5.3` (plan 19:11) not used, documented deviation (GITHUB_RELEASE_EVIDENCE:39). Nested-path encoding acceptance noted "to be verified in E" (SDK_SKILLS:47), with no closure recorded |
| A-compat | `/v1/v1/{payment,stripe}` alias with Deprecation/Sunset (verified live) | removal by 2027-03-31 (scheduled) |
| B | payments:server, local originals, reserve-then-call idempotency, refund ceiling, reconciliation, HPP pending + callback allowlist, read ownership, T1 trusted amounts, rate limits, masked logs, signed Stripe webhooks; 0.5.4 both SDKs; Staging 23/23; Production `1e8d068` | payments enforcement mode (report-only/enforced) not built; Stripe Checkout trusted amounts, order ref on transaction, stuck child-row resolution deferred; transition key-only reads (owner sign-off); WaafiPay HPP state names unconfirmed on sandbox |
| C | `internal/authz` grammar, roles in own collections, role-source protection, ownership filters, trusted server key, users.* + `POST /v1/users` + AUD-019, notifications/storage/AI policies with report-only transition, inbox from token, owner security API; Staging 27/27; Production `20b7625` | F8 protected `/v1/users` targets; ARCH-14 (aud/typ, HKDF); criterion 4 partial, criterion 6 not re-scanned for all routes; R1/R2 Low |
| D | trusted-key toggle, rule picker, user-management access, notifications/storage/payments settings, callback-host editor, Project Settings → Security; build + unit tests; Staging API 9/9; Production dashboard (hash verified) | would-deny counts, payments enforcement mode, project-wide inbox expression, TRUSTED_PROXIES capability flag (plan 15:11-14); lint, api-client and accessibility suites not run; never checked in a signed-in browser |
| E | parity gate (source-based, self-test 10/10), JS/Flutter 0.6.0 published, artifact=source, fresh external projects on Staging, skills 0.6.0 + review | gate **FAIL** until the owner decides 12 notification routes; plan 13:35-37 runtime route export (`app.GetRoutes()`) and CI enforcement not implemented (no CI workflows; tool untracked); plan-14 fresh-project agent acceptance not run |
| F | 6 Production releases with backup/restore, smoke, rollback paths; publication evidence; final reports; this QA | ARCH-11 still "pending"; canonical knowledge/registry not updated; evidence not committed; human review not done; Production key-based check outstanding |

## 6. Open items (honestly listed in the reports: yes, except #22-23 above)

1. Production key-based verification: script `evidence/production_verify_060.mjs` (dry run on Staging 14/14). Needs a disposable Production project key created by the owner.
2. Parity gate: 12 notification routes pending owner disposition (gate FAIL by design).
3. Owner sign-off on the payment key-only transition read exposure (masked, Medium).
4. ARCH-14 token hardening (owner decision on key rotation).
5. F7 (realtime ownership filtering) and F8 (`/v1/users` protected targets).
6. Human (owner) security review: not performed; all reviews were AI.
7. Dashboard not checked in a signed-in browser session (Staging or Production).
8. Removal of the `/v1/v1` alias by 2027-03-31.
9. Documentation and Git hygiene: items 1-23 in section 4, especially #22 (canonical knowledge/release registry) and #23 (untracked evidence, skills and parity tool).

No report claims Production verification that did not happen. PRODUCTION_VERIFICATION_REPORT.md:17-23, FRONTEND report :16 and the VPS "Not verified" lines state the gaps correctly.
