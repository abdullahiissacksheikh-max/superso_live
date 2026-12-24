# Release manifest and consolidated owner decision package: Superso production (Storage fix release R1, Functions candidate 1)

- Status: draft. **NOT APPROVED.** Paper preparation only ([FUNC-PROD-01](../../work/tasks/FUNC-PROD-01.md)). Revision 4, 25 December 2026, updated to integration tip bf98b84 (includes d991f18). Nothing in this file was executed.
- Plan: [Functions production deployment and rollback plan](../../docs/operations/functions-production-release.md) (Master Runbook phases A–I, scenarios A–E, plus Functions-disable scenario F)
- This file is the **single** owner decision package. It covers the Functions production release, Workstream G (security and release readiness) and every remaining ENG-048 milestone. It supersedes revision 1 (D1–D28).

## Release units

| Unit | Content | Source | Migrations | Status |
|---|---|---|---|---|
| **R1 Core: storage fix + dashboard** | Backend: storage secret-preserving save bound to endpoint and key ID (3848197, c600d7a) plus tests. Dashboard: S3 form fields and saved-secret placeholder (6d3a35d, 02a955e, ef5f85f); reviewed flag-gated Functions dashboard (d6b6ffe), **absent when `VITE_FUNCTIONS_ENABLED` is unset**; API-key scope changes; dependency security upgrades react-router 7.18.5, vite 8.1.7, axios 1.22.0 (0aeda4d, reviewed). | integration/final-completion bf98b84 (draft PR #17). Re-derived `git diff 3b1b400..bf98b84`: **backend is still storage-only** (7 files under `backend/internal/modules/storage`, 4 of them tests, **0 migrations**). Frontend: 14 files (storage form, flag-gated Functions code, API-key modals and types, package.json/lock, tests). bf98b84 has the same backend/frontend tree as d991f18. | none | Code reviewed and merged. Artifacts built (below). Not deployed. Production runs 3b1b400. |
| **R2 Functions candidate 1** | Functions native control plane, authority, observers, gateway, workers, launchers, artifact chain, plus the Functions dashboard (`VITE_FUNCTIONS_ENABLED=true`) | Functions line 4ec8bcb → 09565de6 (observer/artifact series) → prep/functions-production-candidate b1819e2 (renewal, wait, read-back fixes; **960a8690 absent**, independently verified), then Workstream B P4 and P6 (in progress) | functions_001–010 (113 → 123). 011–013 held. | Not fixed. Exact SHA after Workstream B and review (G-1). |

### R1 decision: ship the integration tip as-is

**Recommendation:** ship bf98b84, or the PR #17 head at approval time if its backend/frontend tree is unchanged, with the dashboard built with `VITE_FUNCTIONS_ENABLED` unset. A narrower branch would drop reviewed security upgrades and would need its own review and build, so it is less safe and not simpler. Checked in the built bundle: no Functions routes or navigation (`FunctionsOverview` and `/functions/` paths absent). Functions API-key scopes are hidden unless a key already holds them. One static help sentence mentioning "Invoke Functions" remains in the API-key form text (cosmetic). The open gate from the dependency review still applies: a browser navigation smoke test after the router patch, here in the R1 Phase I watch window (staging smoke first if available).

### R1 artifacts (built 25 Dec in the FUNC-PROD-01 worktree; not uploaded anywhere)

Source: clean `git clone` of this repository checked out at bf98b84 (`vcs.modified=false`), plus a `git archive` export of the same commit. Toolchain: go1.25.0 (cached `GOTOOLCHAIN`), node v24.7.0. Files are under `.run/r1-bf98b84/out/` in the worktree (ignored, local only).

| Artifact | Recipe | SHA-256 (two builds identical) |
|---|---|---|
| **API, production recipe (recommended)** | `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath ./cmd/api` from the clean clone (embeds `vcs.revision=bf98b84c5edb…`, `vcs.modified=false`) | `89c84fe25a84fc345142fad1d8b1b17d0a8589ddd0875a189551a1aac4a17ddb` |
| API, requested recipe | `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags='-s -w -buildid='` from the archive export | `f7ee7bc3d916b46bb592bce661569595fedf16cd45bbd6cc92cbead281cc642a` |
| Dashboard `dist/` (manifest of 6 files) | `env -i` scrubbed environment, `npm ci`, `VITE_API_URL=/api/v1 VITE_STORAGE_ENABLED=true VITE_CLOUDINARY_CLOUD_NAME=dfmf4ssua VITE_CLOUDINARY_UPLOAD_PRESET=yuukey_preset npm run build`, `VITE_FUNCTIONS_ENABLED` unset | manifest `ecc6347b59682944f2b1c482139e3f7dc61b95a2495dd4433aa00ef56022fa67`; `index.html` `f0dec95c…71d`; `assets/index-C6nl9eX6.js` `1cc2c97d…0d92`; `assets/index-BDRaIWvw.css` `f384ba90…e00`; `assets/browser-BoWduoKG.js` `bd97aff3…c76f0`; `favicon.svg` `61bc9a16…3a66`; `icons.svg` `b45fa506…93a` |

**Recipe finding.** The requested `-buildvcs=false -ldflags='-s -w -buildid='` recipe does **not** reproduce the deployed production binary. Building 3b1b400 with it gives `6880b14e…`, while plain `-trimpath` from a clean clone reproduces the recorded api17 production hash **`381ed21d918a7f3f…` exactly**. Production therefore uses the `-trimpath` recipe, which also keeps `vcs.revision`, so Master Runbook Phase D's revision check applies to R1 with no deviation. Use the production-recipe binary for R1. The stripped recipe stays the staging Functions recipe (R2 must choose one recipe and record it).

**Dashboard env caveat.** The exact env of the deployed `3b1b400-ui-storage2` build is recorded only outside this worktree. The release operator must confirm `VITE_API_URL`, `VITE_STORAGE_ENABLED` and the owner-project flags against that recipe before packaging. The dist digests are valid only for the env above, so rebuild the dist if the env differs.

**R1 rollback targets:** API binary 3b1b400 (`381ed21d…`, reproduced locally by the recipe above; on the host it is the current release directory) and dashboard directory `3b1b400-ui-storage2`. No schema change, so Scenario B/A apply cleanly.

- R2 toolchain: go1.25.0 reproducible recipe (`-trimpath -buildvcs=false`); ClamAV 1.5.5 frozen definitions; Jailer stock2 39e226ea; python-v1 images B′ b4017931… / R′ ca4c6e3c… (profiles to 2027-01-20)
- SDK impact: JS and Flutter 0.8.0 are **published** (REL-SDK-080 done) with Functions documented as unavailable on superso.live. R1 needs no SDK change. R2 needs no SDK version change unless review finds a public contract change. Skill-only revisions follow when Functions goes live.
- Security review: R1 done (storage). R2: custody read-back fix reviewed. Workstream B P4/P6 and the production covers are pending.
- Owner approval (identity, date): NOT APPROVED

## Consolidated owner decision package

**MANDATORY** means the release cannot proceed without this decision or action. **OPTIONAL** means it is recommended, but the release can proceed without it, with the stated risk. "Gate" shows when the item can be settled: **now**, or **after M2** (after the staging lifecycle finishes and Workstream B is reviewed). The owner can take every decision in one sitting now. Items marked "after M2" are decided now as a direction and confirmed, with signatures, later.

### A. Production Functions host and configuration

| ID | Item | Class | Options | Recommendation | Risk | Staging evidence reused | Gate |
|---|---|---|---|---|---|---|---|
| A1 | Production Functions host | MANDATORY | (a) existing VDS (owner 24 Dec: no additional server); (b) separate host | **Evidence (master, 24 Dec, DNS only):** superso.live resolves to 84.247.188.51, the same VDS (vmi3850216) that runs Functions staging. Production and staging Functions therefore share one host and kernel. The owner still decides: confirm (a) and accept the shared-host/kernel risk in writing, or choose (b). Either way, order the dated Master Runbook §2/§3/§6 refresh: its 7 Dec hostname and layout are stale. | Wrong host makes the host-bound receipts invalid. A shared kernel lets a staging compromise reach production. | Phase-1 tooling (amd64-rehearsed) | now |
| A2 | Owner-only usage manifest | MANDATORY | Owner ID plus explicit project allowlist, fail closed, no API keys at first activation | Approve. Name the production owner account and the first project. | Tenant use before independent external observation exists | Staging manifest (OwnerID, project pins) | now |
| A3 | Production observer data scope | MANDATORY | (a) column-limited read, no plaintext env values; (b) the staging-equal read including `environment_variables` | **(a)** | (b) widens access next to secrets | Staging master decision (staging only) | now |
| A4 | Signed G1 units and grants: CAP_SETUID ambient (P8), authority RW spool paths, tmpfs work root, asset modes, receipt-derived asset placement (P7), `infrastructure` workers, API authority-client group, start order, EXECUTE grants plus post-migration gate (P5) | MANDATORY | Approve as signed units and manifests; or redesign | Approve. Return StartLimitBurst to default once P6 lands. Add hostcheck items for CapEff and receipt digests. | Launch failures as on staging (EPERM, exit 78); first Functions write denied | Staging drop-ins 21/22/27/28/68; grants 5bbe820f / 775c4122 (0 SECURITY DEFINER) | now |
| A5 | Production alarm route | MANDATORY | Reuse the staging Resend key; or a separate production sending key | Separate production key, same `alerts@` recipient | A shared key couples the stages | OP08 drill passed (alarm ≤5 min) | now |
| A6 | Renewal delegation and cadence | MANDATORY | Operator-run daily renewal; or an attestor timer (≤24 h receipts, 7-day cap, cannot sign activations or releases) | Attestor as designed, plus a named operator for activation re-sign. Monthly image re-sign. ClamAV definitions frozen per 28-day image cycle with an emergency refresh path. | 24 h activations expire, causing an outage | Staging attestor and predicate tests | now |
| A7 | P12 typed authority refusal reasons | OPTIONAL | Now; or first hardening item | Now, if it does not delay P4/P6 | Slow diagnosis (staging needed strace) | — | now |

### B. Observer lifetimes and accepted risks

| ID | Item | Class | Options | Recommendation | Risk | Evidence | Gate |
|---|---|---|---|---|---|---|---|
| B1 | Production **policy** observer `LifetimeSeconds` | MANDATORY | 62–300 s (must be > 61 s: readiness profile vs 60 s deadline) | **120 s** | Longer: a decision outlives a revocation, disable or archive by up to this value (no early revocation exists). ≤61 s: readiness admission is impossible. | Staging 300 s (owner, staging only) | now; confirm after M2 |
| B2 | Production **physical** observer `LifetimeSeconds` **and ReadinessKeys** in the physical manifest | MANDATORY | 62–300 s; ReadinessKeys present | **120 s** plus ReadinessKeys | Without both, readiness and execution jobs are never claimed (staging root cause, 24 Dec) | Staging P13 package (physical 120 + ReadinessKeys, covers 4b241469 / a126d291), pending signature | after M2 |
| B3 | P10 accepted risk (replaces revision 1 D2) | MANDATORY (acknowledgement) | Acknowledge; or require read-back with the observer relaxation | **Acknowledge.** New objects are verified through the gateway-signed put receipt and the ledger, not read back in-transaction (b1819e2 line, independently reviewed). A receipt-signing gateway that stores garbage is detected at the first committed read. That is an availability effect, not integrity. **960a8690 is not needed and stays staging-only** (ENG-049 D-1: keep it staging-only). | Availability only: a failed first read, no plaintext disclosure | 7230047/ca0f2dd/bae9652/b1819e2 reviews; deferred-detection tests; custody 157 pass / 3 environment-only fails | now |
| B4 | P4 stale-ticket remedy form | MANDATORY | Authority ledger fix (abort path, or ticket+digest key); or a standalone observer rotation patch | Whichever Workstream B delivers, reviewed and staging-proven. Not the 960a8690 bundle. | One crash permanently blocks a (project, content) pair | Staging rotation inside f8abc893 plus 3 manual rotations | after M2 |
| B5 | P6 recovery design | MANDATORY | Observer `recover` verifier; launcher "not started" stop record; worker-loss path | Workstream B's recover verifier, plus the stop record if needed. **Production allows zero break-glass DML.** | A stuck slot needs DB DML (10 times on staging) | followups/breakglass-* | after M2 |
| B7 | P14: policy authority `DispatchPolicy=true` | MANDATORY | Required; or readiness and execution assignment fail | Enable in the production authority configuration (signed). Add a hostcheck item. | Without it, the policy observer refuses `assignment`, the worker exits 78 and the job sticks (staging 24–25 Dec, break-glass d2dec3ae) | Staging authority-dispatch step, pin 55acf245, stable 150 s | now |
| B8 | P15: 24 h re-attestation cadence (`renew_from_recorded_approval`) | MANDATORY | (a) daily operator re-attest from the recorded owner approval within the attestor cap; (b) a fresh owner signature each day | (a), with A6's 7-day cap and a named operator. Expiry alarm. | Missed renewal deactivates every worker at receipt expiry (staging: the renewal attempt was blocked and needed a morning signature) | Staging renew 23:04Z (activations to 2026-12-25T23:01:09Z) | now |
| B9 | P16: listener CA custody | MANDATORY | Production listener CA generated on host vs offline; escrow; who may issue | Production's own listener CA, separate from staging, key escrowed to the age recipient, issuance only by signed package | A shared or unescrowed CA links the stages or blocks rotation and recovery | Staging listener-ca.pem (G6 pin 7b4001cf); G2 rotation tooling | now |
| B6 | Include P2/P9/P11 (renewal, bounded wait, worker heartbeat 2.5 s, re-signed activations) | MANDATORY | Include; or carry the cycling | Include (already on the candidate line) | API exits about every 65 s; workers self-cancel | Staging authority a7fcb8cd/8985044c/29468933 and worker 4352e530 stable | now |

### C. Production qualification and activation

| ID | Item | Class | Recommendation | Gate |
|---|---|---|---|---|
| C1 | Phase-1 qualification on the production host | MANDATORY | Receipts are bound to a host, so none of the staging receipts transfer. Rerun Part 1 on the exact R2 binaries. Run Part 2 under the **exact signed G1 units** with a production-identity tenant. Run the OP08 production drill, plus gateway and readiness qualification and the attestor predicate. OP06 "no NIC" and the designs are reused. | after M2 |
| C2 | Production signature ceremony | MANDATORY | About 4 covers (G1 API and grants; G2 inactive install; G3 qualification; G4+G5 compose, start and native switch, folding in the dashboard). `hostcheck.py` must be **all PASS on the production host before any signature**. | after M2 |
| C3 | Ratify the staging remediation log, staging only | MANDATORY | Ratify (EXECUTE grant, CAP_SETUID drop-in, scratch placement, 10 build break-glass runs plus readiness break-glass d2dec3ae, other operator actions) with **no production precedent**. Record the correction: the rollback.sql of the 10 build break-glass runs is unusable (impl008 lease trigger). The readiness break-glass rollback is the validated procedure. | now |
| C4 | Previous-binary rollback for R2 | MANDATORY | Scenario B target is the binary live before R2 (3b1b400, or the R1 build if R1 ships first) **with `FUNCTIONS_CONTROL_PLANE_ENABLED` on and grants kept**: after the Functions migrations the earlier binary refuses to start with the flag off (api18 rehearsal). Scenario E needs its own exact approval. | now |

### D. Storage

| ID | Item | Class | Options | Recommendation | Gate |
|---|---|---|---|---|---|
| D1 | Deploy R1 storage fix | MANDATORY (for M5 closure) | (a) its own small Core release now, through the api17-pattern signed package (no migrations); (b) bundle with R2 | **(a)**. It is low risk and decoupled from Functions. It removes the live hazard "never re-save the S3 form without re-entering the secret". | now |
| D2 | Live check 10, private endpoint refused (O-S2) | OPTIONAL | Verify live (throwaway project, endpoint `https://127.0.0.1:3900`, one upload must fail); or accept the local test (`TestTenantEndpointCannotReachPrivateAddress`, mutation-checked) plus the configuration review | **Verify live** after R1. One owner session, no restart. | after R1 |
| D3 | Live check 12, storage gate off and delete fence (O-S3) | OPTIONAL | Verify live (one window: `SUPERSO_STORAGE_ENABLED=false`, restart, verify, restore, restart); or accept the local `TestStorageGate` evidence | **Accept the local evidence.** Two extra production restarts are not justified. Revisit at the next maintenance window. | now |
| D4 | Garage residuals | OPTIONAL | Accept: expired presign returns 400; wrong region is accepted; no public-read. Escrow the restic key (host loss currently means object loss). | Accept the deviations. Escrow the restic key as the next hardening step. | now |

### E. GitHub, CI and merge order

| ID | Item | Class | Recommendation | Gate |
|---|---|---|---|---|
| E1 | PR #17 (integration/final-completion → main) merge order | MANDATORY | (1) Enable CI (E2, E3) so PR #17 gets hosted runs. (2) Deploy R1 from the exact PR #17 head SHA and verify it in production. (3) Merge PR #17, so main equals production (the rule is that main moves only after verified activation). (4) Functions follow as separate reviewed PRs: reconcile integration/functions-production, then the observer/artifact series 4ec8bcb..09565de6, then the production-candidate commits plus Workstream B. Each merges only after verified production activation of R2. **960a8690 is never merged.** Each push needs its own approval. | now |
| E2 | CI billing variable `SUPERSO_CI_INCLUDED_RUNS=true` | MANDATORY for hosted CI evidence | Set it only after confirming included hosted minutes. Until then the five jobs skip, and a skipped job is not a pass. | now |
| E3 | Required checks on the merge target | OPTIONAL (strongly recommended) | Require the five `ci.yml` jobs (backend, docs, js-sdk, flutter-sdk, dashboard). Remote setting, not yet changed. | after E2 |
| E4 | `npm-release` environment required reviewer | OPTIONAL | Add one before the next npm dispatch (currently no protection rules) | now |

### F. Maintenance window, deployments, rollback and backups

| ID | Item | Class | Recommendation | Gate |
|---|---|---|---|---|
| F1 | Maintenance windows | MANDATORY | R1: one short window (one API restart plus a dashboard switch; WebSocket drop). R2: one longer window with several API restarts, each with a 150 s liveness proof. Announce both. | now |
| F2 | Backend deployment per the Master Runbook | MANDATORY | Phases A–I through the established api17 signed-package pattern: exact SHA in the manifest; migration review (R1 none; R2 113 → 123); reproducible double build plus CI head SHA in place of `vcs.revision` (recorded deviation); read-only pre-flight with the live hash equal to the record; env key names only. Automatic exact rollback. | now |
| F3 | Frontend deployment | MANDATORY | New immutable directory per release (`<rev>-ui-storage3` for R1, `<rev>-ui-functions` for R2) using the `ui-deploy.sh` pattern: both nginx roots, `nginx -t`, watch check, automatic restore | now |
| F4 | Backup gate | MANDATORY | A **real isolated restore** with per-table counts (runbook Phase F), not the marker-only residual accepted for api17. At minimum this applies to R2, which changes the schema. For R1 (no migrations) a fresh dump plus restore is still recommended. Add the Garage restic snapshot. Escrow new Functions keys to the age recipient. Name who runs it. | now |
| F5 | Rollback targets | MANDATORY | R1: binary 3b1b400 (`381ed21d…`) plus dashboard `3b1b400-ui-storage2` (clean Scenario B/A; no schema change). R1 artifacts: API `89c84fe2…`, dist manifest `ecc6347b…`. R2: C4, plus Scenario F (Functions disable to control-plane-only) as in plan §5. | now |

### G. Security and release readiness (Workstream G)

| ID | Item | Class | Exact actions |
|---|---|---|---|
| G1 | Staging super-admin password rotation (exposed in chat) | MANDATORY | **Owner only:** on the owner's Mac, run the existing guarded staging-only reset `.run/eng048/staging-owner-login.py`. Type a **new unique** password locally; only the bcrypt hash crosses SSH. Log in to staging with the registered email to confirm 200. Store it in the password manager. Never paste it into chat, a terminal transcript or an agent session. The operator then confirms read-only that `session_version` increased. |
| G2 | Staging control-listener key rotation (partial text in a local infra transcript) | MANDATORY | **Status:** signed in the morning package, but control-rotate HELD at generation (host cryptography 41.0.7). Nothing changed; the old key is still live. The fix (rotate_listener.py 8495e903, tests 9/9 on 41.0.7 and 44.0.2) is folded into the next consolidated package, which needs **one owner re-sign**. Original plan: operator prepares a signed staging package: new listener key and certificate under the existing worker/listener CA, re-pin the G4/G6 listener-cert chain, re-sign activations, then check health and stability. **Owner only:** review the cover hash and sign once (Touch ID). Schedule it after the staging lifecycle run, so the run is not disrupted. |
| G3 | Production credentials separate from staging | MANDATORY | **Owner only:** attest that the production super-admin password, production API keys and production key material were never reused for staging. The staging bootstrap rule already required a new staging password. Public fingerprint comparison of the production and staging CA, listener and attestor keys is a production read-only action. AGENTS.md permits it only if the owner explicitly reopens production isolation verification. Owner decision: reopen (operator compares public fingerprints only), or attestation only. |
| G4 | No staging exception in production | MANDATORY | Verify on the R2 candidate: 960a8690 absent (already verified); no D-remediate scope; no break-glass tooling in production covers; StartLimitBurst default; lifetimes per B1/B2; observer data scope per A3 |
| G5 | Independent security review of R2 and the production covers | MANDATORY | Reviewer other than the author, before C2 |
| G6 | Secret scan on every push | MANDATORY | As done for PR #17 (clean apart from the documented AWS placeholder) |

### H. Final acceptance criteria

| ID | Criterion | Class |
|---|---|---|
| H1 | Staging M2 closure: the owner run passes build → readiness → activate → invoke with result and logs; N2/N3 latency recorded; no outstanding break-glass. **Met 25 Dec 23:08Z, pending independent verification** (see tracker). P4/P6 staging proof belongs to R2 (Workstream B). | MANDATORY |
| H2 | R1 live: health, ready, Storage SDK paths (acceptance suite storage cases), plus D2/D3 as decided | MANDATORY |
| H3 | **Real superso.live Functions lifecycle** on production, owner-only, under production units, one run per pool: create → upload → validate → build → readiness → activate → invoke → result and logs. Also: `/v1/functions` returns 401 without a key; dashboard Functions pages behind owner mTLS; **zero break-glass DML**; alarm test receipt; 30 min watch. | MANDATORY |
| H4 | Published SDKs against production: `run.sh --published` passes (Core and Storage already passed, run 20261224t183435z-12c34c, 35/0/1 per SDK). Add the Functions case after H3. | MANDATORY |
| H5 | Independent review of the release records; manifest, registry, PROJECT_STATUS, handover and ENG-048 updated; main equals production | MANDATORY |
| H6 | Skill-only revision and docs stating Functions is available, after H3 | MANDATORY for Functions GA |

## Milestone status tracker (evidence-based, 24 Dec 2026)

The 11 remaining milestones, named as in the owner directive:

| # | Milestone | Status | Evidence | Remaining / blocker |
|---|---|---|---|---|
| 1 | Persistent Worker Activation | **PASSED; DONE pending independent verification** | Staging lifecycle 25 Dec 23:08Z: build bb9629bc → version 2918f681 → deployment 80c3136b READY → ACTIVE → execution 815d4d90 output `{"fixture":"superso-owner-run/1","product":440,"sum":42}`, logs complete. N2: build 12.389 s, activate 0.573 s, invoke 38.234 s; N3 35.2 s. Post-run 0 open leases, workers and launchers 0 restarts. | Independent verification (infra session). Receipts renewed to 2026-12-25T23:01Z, so daily renewal (B8) applies. Known limitation: no automatic P6 recovery on staging (R2 item). |
| 2 | Production Functions Backend | **Not started (live)**; candidate in preparation | prep/functions-production-candidate b1819e2: renewal, wait, heartbeat and read-back fixes independently reviewed; 960a8690 absent | Workstream B P4/P6; milestone 1; sections A–C; R2 window |
| 3 | Production Functions Dashboard | **Not started (live)** | Dashboard/backend parity 62/62 operations (ENG-048-SF, local). Production dashboard built with `VITE_FUNCTIONS_ENABLED=false`. | Built and deployed with R2 (F3) after the backend is live |
| 4 | Storage Fix Deployment | **Ready, artifacts built, not deployed** | R1 = bf98b84: backend storage-only, 0 migrations. Reproducible API `89c84fe2…` (production recipe) and dist manifest `ecc6347b…`. Production still on 3b1b400. | D1 approval and window; dashboard env confirmation; Phase F backup |
| 5 | Storage Final Closure | **Open** | Production acceptance passed (see completed list). Local tests for checks 10/12 pass. | Milestone 4. D2 live check 10, D3 check 12 decision, D4 restic key escrow. |
| 6 | GitHub Main Integration | **In progress** | integration/final-completion pushed; draft PR #17 → main; secret scan clean | E1 merge order (after R1 verified); Functions PR series after R2 |
| 7 | Production VDS Deployment | **Not started** | Plan and signed-package pattern ready (api17 precedent). Host evidence under A1. | A1 decision; R1 then R2 per F1–F5 |
| 8 | Permanent CI/CD Activation | **Approval** | candidate-ci hosted runs on `rc/platform-*` (run 51355743237); `ci.yml` reviewed and merged (ENG-049) | E2 billing variable, E3 required checks, first hosted PR #17 run |
| 9 | Credential Rotation | **Open** | Exposures recorded in ENG-048. G2 control-rotate signed but HELD at generation (cryptography 41); fix 8495e903 ready. | G1 owner reset; G2 one owner re-sign; G3 attestation |
| 10 | Production Security Acceptance | **Open** | Storage security review done; custody read-back fix reviewed | G4–G6 on R2, A3/A4, B3–B5 |
| 11 | Final End-to-End Platform Acceptance | **Partial** | Core + Storage + published SDKs passed on production (run 20261224t183435z-12c34c) | H1–H6, including the real superso.live Functions lifecycle (H3) |

### Completed (not counted among the 11)

- npm `supersosdk` 0.8.0 published: publish-npm.yml run 51645584843 (OIDC), head 9f61733, clean install (REL-SDK-080)
- pub.dev `superso_flutter_sdk` 0.8.0 published from d261b37, clean resolve and analyze (REL-SDK-080)
- Official skills 0.8.0 revision 2 done (REL-SDK-080 done)
- Storage production acceptance passed: run 20261224t183435z-12c34c, 35 pass / 0 fail / 1 skip per SDK
- Full public API live (23 Dec) and PR16 integration (CI run 51313502389)

### Short decision list (for the owner sitting)

- **Now:**
  - MANDATORY: A1–A6, B1, B3, B6–B9, C3, C4, D1 (R1 as-is, artifacts above), E1, E2, F1–F5, G1–G6 (G2 = one re-sign).
  - OPTIONAL: A7, D2 (after R1), D3, D4, E3, E4.
- **After M2 (direction now, confirmation and signature later):** B1 confirmation, B2, B4, B5, C1, C2, R2 exact SHA.
- **No longer needed:** SDK publication decisions (published); a production decision on 960a8690 for read-backs (replaced by B3).
