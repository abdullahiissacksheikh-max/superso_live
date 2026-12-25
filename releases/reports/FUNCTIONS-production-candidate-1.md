# Release manifest and consolidated owner decision package: Superso production (Storage fix release R1, Functions release R2)

- Status: draft. **NOT APPROVED.** Paper preparation only ([FUNC-PROD-01](../../work/tasks/FUNC-PROD-01.md)). **Revision 6.5, 26 December 2026: FINAL owner authorization package.** Nothing in this file was executed. No host was accessed to write it.
- Purpose: this is the **single document the owner reads to authorize R1, R2 and production Functions Phase-1**. It supersedes revision 4 (decision IDs A1–H6), revision 2/3 and revision 1 (D1–D28). Revision 4 text is preserved in Git (`prep/functions-production-plan` 7df6466); the revision history is at the end.
- Sources: [ENG-048](../../work/tasks/ENG-048.md) (current to the P6 acceptance and final artifacts, 25 Dec); infrastructure drafts read as evidence, not instructions: `superso_vds/m2-activation/followups/PRODUCTION-DECISION-PACKAGE.md`, `PRODUCTION-HOST-QUALIFICATION-PLAN.md`, `prd-units/PHASE1-RUNSHEET.md`, `prd-tools/{IMAGE-PIPELINE-MAP,PRD-IMAGE-PLAN,PART2-PORT-PLAN}.md`; code at r2b 4d949dd (read-only). The [Functions production plan](../../docs/operations/functions-production-release.md) gives the runbook mapping; where it conflicts with this revision, this revision wins.

## 1. AUTHORIZE

This page is what the owner approves. Everything after it is the supporting record. The owner gives **three production signatures**: S1 (R1), then **S2a** and **S2b**, which together form S2 (R2 + production Phase-1 + go-live). S2 is split into two touches for a technical reason: under boot authority (b) the Part 2, OP08 and predicate plans bind the production runtime image digest, which exists only after Phase-1 step 2c. There is no separate image approval: it is folded into S2a. In §3, "S2" in the "Signed in" column means S2a, because every decision is taken at the sitting. The staging signature T1 is **already given and applied** (25 Dec 15:34Z). Every value referenced below is in §2 and §3.

### 1.1 S1: R1 Storage fix (sign first; it does not wait for Functions)

**Statement for the owner to approve:**

> I authorize release **R1** to production superso.live on `superso-owner.service`:
> - commit `bf98b84c5edb28744bd4ef2b308cae6fd1699f22` (PR #17);
> - API `89c84fe25a84fc345142fad1d8b1b17d0a8589ddd0875a189551a1aac4a17ddb`;
> - dashboard manifest `ecc6347b59682944f2b1c482139e3f7dc61b95a2495dd4433aa00ef56022fa67`;
> - deployed with package prep/r1-deploy-package `36e5489` (`deploy/production/r1/R1-RUNBOOK.md`, review complete).
>
> It covers:
> - a binary-only API swap that keeps the `storage.conf` drop-in and the Garage nft rule;
> - the dashboard switch to a new immutable directory;
> - live storage check 10 (check 12 per O-01);
> - automatic rollback to 3b1b400 (`381ed21d…`) and `3b1b400-ui-storage2`;
> - after verification, the merge of PR #17 into `main` and its push.
>
> I ratify decisions **OD-01 to OD-27** as recorded in revision 6 §3, with the values I enter at the sitting. I decide the R1 gates and waivers as listed below. I attest production credential separation (G3) as stated below.

**R1 gates and waivers (from the R1 runbook "Owner gates and waivers"):**

| Gate | Recommendation | Why |
|---|---|---|
| Master Runbook **A.1** release manifest | **Satisfied, not waived**: §2.1 of this document names `bf98b84…`, the artifact digests and the rollback target. | It is already written. |
| **Same-candidate staging evidence** | **Waive for R1 only.** | The backend is storage-only (7 files, 0 migrations), independently reviewed, with reproducible artifacts and an exact automatic rollback. The protected staging dashboard deploy is a separate gated process. The browser navigation smoke runs in the production watch window (R1-4). Risk: the router patch is first exercised in production, with a rollback in one step. |
| Master Runbook **Phase F** isolated restore rehearsal | **Waive for R1 only.** **Not waivable for R2** (W2-1). | R1 has no schema change. The package still takes a verified `pg_dump` (TOC checked against every live table, sha recorded), the globals and the on-host restic snapshot. |
| User notice (Master Runbook **A.4**) | **Satisfy: send the notice.** | One short API restart drops realtime and WebSocket connections. Keep check 12 off (O-01) so there are no extra restarts. |

**G3 attestation (OD-19, OD-27 (a)).** The owner attests that the production super-admin password, API keys, key material and `JWT_SECRET` were never reused for staging, and that the admin UUIDs are disjoint. The attestation is backed by the **read-only** check `deploy/security/credential_separation_check.py` (prep/security-closure), which prints only verdicts. **The Master's attempt to run it was blocked by the session safety classifier.** The owner must either **allow** the Master to run it, or **run it**: `python3 -I credential_separation_check.py` as root on the VDS, then record the verdicts in S1. Recommendation: if any verdict is not "distinct", R1 may still proceed (it does not change token handling), but S2 is not presented until that verdict is fixed by a staging-side change.

### 1.2 S2 = S2a + S2b: R2 Functions + production Phase-1 + go-live (production key)

**Order (explicit):**
1. R1 live.
2. **S2a sitting.** It authorizes the R2 production deploy window and run-sheet steps 1–3, including 2c.
3. R2 deploy: `r2_api_deploy`, migrate 113 → 123, P5, API `263f904d`.
4. Cover copy and kernel hold.
5. Steps 1, 1b, 2a, 2a′ (supervisor unit), 2b, 2c, 3, all under S2a. Step 3, gateway qualification, runs after 2c and **before** S2b.
6. **S2b.** Steps 4–9 need S2b.
7. Steps 4–9.
8. Go-live.

**S2a, at the sitting (D4 production key), authorizes the R2 production deploy window and Phase-1 steps 1–3, including the image construction (2c):**
- Release **R2**: `release/functions-production-r2-release` `76efa23172044eb24802992c0c2b4255952569bc` (R1 + r2b 88a1f3b + the dashboard fix) with the binaries in §2.2. R2 production build (deploy package prep/r2-deploy-package `3ea04b7`, review complete): API `263f904d`, migrate `1117fe50`.
- The migration 113 → 123 with `FUNCTIONS_CONTROL_PLANE_ENABLED=true` in the same restart, `SUPERSO_BACKGROUND_WORKERS` unset, the P5 grants and post-migration gate, and the OD-20 rollback mode (scenario B per N8).
- The §3 decisions (as `decisions.json`).
- **S2a documents:**
  - the pinned tool package (`prd_sha256sums`);
  - the run sheet;
  - `image_procedure` `084285b9`, which replaces the separate image approval.
- Steps 1–3: step 1 identities and units; 1b; 2a keys; 2a′ the supervisor unit; 2b worker leaves (OD-12 (b)); 2c the production images and the offline build policy (OD-11 (b)); step 3 gateway qualification.
- **Product scope acknowledgement (owner acknowledges in S2a):** on stage=production, **Functions works only for projects in the DEVELOPMENT environment**; the product refuses production-environment projects on the Functions path (review, scan, authority, supervisor; api18 "source blockers 2"; the Part 2 client binds `Environment=="development"`). Go-live therefore means Functions is visible and operational on superso.live **for development-environment projects, owner-only at first**. Support for production-environment projects is a later product change.

**S2b, after step 3 (D4 key; the plans bind the image digests produced by 2c): one signature over the mechanically generated plans, as exact bytes.**
- **S2b documents:**
  - the **Part 1 plan**. It is generated after R2 and 2c, because the suite runner enforces a ≤ 24 h window and requires the installed binaries to equal the plan. It has 43 binaries, including 16 added changed security packages, and 2 proposed exclusions: `TestStageControlCLI` and `TestEndToEndWithRealAuthority`, which need the Go toolchain at runtime. The owner approves or refuses the exclusions;
  - the Part 2 plan;
  - the OP08 plan;
  - the predicate.
- The lane values come from the dual-signed image receipts. S2b authorizes steps 4–9:
- qualification;
- predicate → receipts;
- readiness;
- compose and activation;
- DB roles;
- one real job per pool;
- `api_native_prd`, worker activation, the dashboard flag-on build (activation manifest `4085bc59`), the production lifecycle acceptance, and the R2 merge into `main` and its push (OD-25).

**S2a owner steps** (exact commands: `OWNER-STEPS-S2.md` `d6b0b258`):
1. Enroll the production key. This prints the D4 pin.
2. Fill in `decisions.json`. Recommendations:
   - D1: (a) share clamd. D2: accept the provisional slices.
   - D3: a deployment UUIDv4, ports, ids, alarm address, jail ids 1990/1991/1992 and records_gid 1993 (all verified free).
   - D4: (b) a production key.
   - P1 and P13: 120 s each. P15: per OD-05. P16: no-ca-key.
   - leaf_approval: cover-preauthorized. vault_age_recipient: the owner's production recipient. Boot authority: (b).
3. to 6. The Master binds and assembles the package; the digests are printed.
7. The reviewer recomputes the package and hands over the cover digest.
8. The owner compares the digest and the decisions in the Approval dialog, types the digest, and confirms with Touch ID.

**Hardware steps the owner performs:**
1. **D4 production key enrollment**: a new Secure Enclave key (Touch ID) at the sitting (OD-10 (b)).
2. **S2a** cover signature with that key, at the sitting.
3. **S2b** signature with that key, after step 3.
4. The OP08 nonce confirmation during step 4. This is a confirmation, not a signature.

**When S2a is presented:**
- the §6.2 items marked "S2" are closed;
- `render.py` renders with no `OPEN` values (they need the §3 values);
- hostcheck_prd pre-mode is ready;
- the independent security review of the production covers is done.

Every state-changing prd tool verifies the owner cover and the pinned tree before it acts.

**Host conditions from S2a to step 9 (preconditions; the operator enforces them, and any breach stops the run):**
- **Kernel packages are held** from S2a to step 9. The kernel release `6.8.0-155-generic` is pinned.
- The Part 2 plan pins the **boot id** with a ≤ 24 h window starting at S2b, so **no host reboot is allowed between S2b and step 4**.
- **clamd definitions stay frozen** (freshclam masked; enforced) through the build-policy window.
- After any host reboot, the operator re-activates the artifact chain. `superso-clamd` is pulled in by the supervisor, by design.
- At the sitting, the operator records **sha256 of the production Assignment public key** as evidence.

**Post-go-live obligation:** the 30-day rotations are planned but are **not yet tools**. They must be built and run **within 30 days of go-live**.

### 1.3 Owner actions that are not signatures

| Action | Reference |
|---|---|
| Buy **GitHub Pro** and set `SUPERSO_CI_INCLUDED_RUNS=true`, then protect `main` with the single required check "CI required gate" | OD-17 |
| **G1** staging password rotation: run `deploy/security/staging-admin-rotate.py` on the owner's Mac (password typed locally). Afterwards, re-create that admin's CI principals. | OD-18 |
| **Approve OD-14** (production policy observer reads configuration columns, including customers' plaintext environment values). If refused, the observer stays `9a8a6c1f` and Functions cannot run in production. | OD-14 |
| **Confirm the boot authority (b)**: forced, because (a) would use the staging boot key for the production build policy | OD-11 |
| **Import the new portal identity** if not yet done: `security import ~/Desktop/superso_vds/trust3a/out/owner-new.pem -k ~/Library/Keychains/login.keychain-db`, then open the dashboard with it. The old leaf 41A8C72A… expires 2026-12-25 18:07:28Z. | trust3a |
| Allow or run the credential separation check | OD-19 |
| Create the production Resend sending key | OD-15 |
| Announce windows W1 and W2 | OD-16 |

### 1.4 At a glance

**What changes.** Two releases on `superso-owner.service` (user `superso-api`, `/opt/superso/owner/<full-sha>/api`, 127.0.0.1:19081 behind nginx :443) on VDS vmi3850216 (84.247.188.51), which also runs Functions staging.

| | R1: Storage fix (Core) | R2: Functions |
|---|---|---|
| Backend | Storage secret-preserving save (storage module only, 0 migrations) | Functions control plane, authority, observers, gateway, workers, launchers, artifact chain; migrations 113 → 123 |
| Dashboard | S3 form fix, dependency security upgrades, Functions UI **absent** | Dashboard fix plus Functions UI on (`VITE_FUNCTIONS_ENABLED=true`) |
| Host | Binary swap only | New production Functions units, identities, keys, slices and ports beside staging; Phase-1 qualification; API native mode |
| Users see | One short API restart | Several API restarts. Functions visible and operational **only for development-environment projects**, owner-only at first; production-environment projects are refused on the Functions path (later product change) |

**Order.** R1 live (storage checks, merge PR #17) → **S2a** → R2 deploy (`r2_api_deploy`, 113 → 123, P5, API `263f904d`) → cover copy + kernel hold → steps 1, 1b, 2a, 2a′, 2b, 2c, 3 → **S2b** → steps 4–9 → API native → workers active → dashboard flag on → production lifecycle acceptance → CI on → merge R2 (§5).

**Risk.**
- R1: low.
- R2: high. The schema change cannot be undone by a binary swap. The host and kernel are shared with staging. Native mode couples superso.live to Functions health unless the §5.4 safeguards are in place.
- Known limitations stay visible (§6.2): the P6 R2 deviation (about 1 s of unmetered guest time when a worker dies during guest boot), and the build-fix availability nits.

**Rollback.**
- R1: automatic exact rollback (3b1b400 `381ed21d…`, `3b1b400-ui-storage2`).
- R2 before the migration restart: nothing changed. After it: **scenario B to the R1 binary `89c84fe2` with `FUNCTIONS_CONTROL_PLANE_ENABLED` on and grants kept** (gate N8 satisfied by rehearsal), or roll forward (OD-20).
- Functions problems with Core healthy: scenario F (control-plane-only).
- Dashboard: the previous directory.

## 2. Exact versions

### 2.1 R1 (Core storage fix + dashboard, Functions UI off)

| Item | Value |
|---|---|
| Source | PR #17 head (integration/final-completion → main). Artifacts were built from bf98b84. Checked locally: the current integration/final-completion (c272276) differs from bf98b84 only in `work/tasks/ENG-048.md`, so the backend/frontend tree is unchanged. **Gate:** at approval, the PR #17 head must have the same backend/frontend tree as bf98b84, otherwise rebuild. |
| Backend delta | `git diff 3b1b400..bf98b84`: 7 files under `backend/internal/modules/storage` (4 tests), **0 migrations** |
| API artifact | `89c84fe25a84fc345142fad1d8b1b17d0a8589ddd0875a189551a1aac4a17ddb` (production recipe, below) |
| Dashboard artifact | `dist/` manifest `ecc6347b59682944f2b1c482139e3f7dc61b95a2495dd4433aa00ef56022fa67` |
| Durable copy | `.run/eng048/r1-bf98b84` in the master repository (API and manifest re-verified by the consolidated dependency review) |
| Rollback | API build 3b1b400, `381ed21d918a7f3f…` (`/opt/superso/owner/3b1b40010ebc0d70bad5cfe122edcffceaae843c/api`, the running binary); dashboard directory `3b1b400-ui-storage2` |

### R1 artifacts (built 25 Dec in the FUNC-PROD-01 worktree; not uploaded anywhere)

Source: clean `git clone` at bf98b84 (`vcs.modified=false`) plus a `git archive` export of the same commit. Toolchain: go1.25.0, node v24.7.0.

| Artifact | Recipe | SHA-256 (two builds identical) |
|---|---|---|
| **API, production recipe (use this)** | `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath ./cmd/api` from the clean clone (embeds `vcs.revision=bf98b84c5edb…`) | `89c84fe25a84fc345142fad1d8b1b17d0a8589ddd0875a189551a1aac4a17ddb` |
| API, stripped recipe (not for R1) | `-trimpath -buildvcs=false -ldflags='-s -w -buildid='` from the archive export | `f7ee7bc3d916b46bb592bce661569595fedf16cd45bbd6cc92cbead281cc642a` |
| Dashboard `dist/` (6 files) | `env -i`, `npm ci`, `VITE_API_URL=/api/v1 VITE_STORAGE_ENABLED=true VITE_CLOUDINARY_CLOUD_NAME=dfmf4ssua VITE_CLOUDINARY_UPLOAD_PRESET=yuukey_preset npm run build`, `VITE_FUNCTIONS_ENABLED` unset | manifest `ecc6347b…fa67`; `index.html` `f0dec95c…71d`; `assets/index-C6nl9eX6.js` `1cc2c97d…0d92`; `assets/index-BDRaIWvw.css` `f384ba90…e00`; `assets/browser-BoWduoKG.js` `bd97aff3…c76f0`; `favicon.svg` `61bc9a16…3a66`; `icons.svg` `b45fa506…93a` |

- Recipe finding: plain `-trimpath` from a clean clone reproduces the deployed 3b1b400 binary `381ed21d…` exactly. The stripped recipe does not (`6880b14e…`). The Master Runbook Phase D `vcs.revision` check therefore applies to R1 with no deviation.
- Bundle check: no Functions routes or navigation in the built bundle. Functions API-key scopes stay hidden unless a key already holds them. One static help sentence mentions "Invoke Functions" (cosmetic).
- Dashboard env caveat: the env of the deployed `3b1b400-ui-storage2` build is recorded outside this repository. Before packaging, the operator confirms `VITE_API_URL`, `VITE_STORAGE_ENABLED` and the Cloudinary values against that recipe. If they differ, rebuild; the digests above are valid only for the env shown.

### 2.2 R2 (Functions)

| Item | Value |
|---|---|
| Source | **`release/functions-production-r2-release` `76efa23172044eb24802992c0c2b4255952569bc`** = R1 + r2b 88a1f3b (the P6 acceptance candidate) + the dashboard fix. It contains the R1 storage fix. It merges into `main` after go-live. |
| API | **R2 production build: API `263f904d`, migrate `1117fe50`** (deploy package prep/r2-deploy-package `3ea04b7`, review complete). `-buildvcs=false` reference build: `9d8f688b`. The deploy-time build from a plain clone at the deployed commit must reproduce the production digest; it is recorded in the deploy record. |
| Functions binaries (stripped recipe, shared by both stages, as applied on staging by T1) | functions-authority `29aafcbc`, functions-observer **`4b2900d5`** (`4b2900d551f228f21ff3ec3e80d54592cc779b8400a311c73b04d7baece2a06b`; OD-14; if OD-14 is refused: `9a8a6c1f`), functions-worker `7eb32984`, functions-launcher `cf462882`, functions-gateway `ecd23311`, functions-artifact-review `a61af542`, functions-artifact-scan `f61e2bec`, functions-artifact-supervisor `9fd46e44` |
| Migrations | functions_001…010 (113 → 123). 011–013 held (development only). |
| Dashboard | Activation build (`VITE_FUNCTIONS_ENABLED=true`): manifest `4085bc59`. Flag-off build of the same commit: manifest `82bd1924`. Same env as R1. Directory `<76efa23>-ui-functions`. |
| Guest images | Boot-authority decision OD-11. (a): staging python-v1 images B′ `b4017931…` / R′ `ca4c6e3c…`, profiles **expire 2027-01-20**. (b): new production images, digests recorded at Phase-1 step 2c. |
| Toolchain | go1.25.0; ClamAV 1.5.5 frozen definitions (28221); Jailer stock2 `39e226ea` |
| SDK impact | JS and Flutter 0.8.0 are published (REL-SDK-080 done), with Functions documented as unavailable on superso.live. R1: no SDK change. R2: no SDK version change unless review finds a public contract change. Skill-only revision after the production lifecycle acceptance (H6). Backend, JS SDK, Flutter SDK, JS skill and Flutter skill impact are recorded independently per release. |

## Consolidated owner decision package

### 3. Mandatory owner decisions

Each decision is needed before the signature named in its "Signed in" column. All can be taken in one sitting now. The values feed `prd-units/params.json` and the `prd-tools/*.json` files; the tools refuse any `OPEN` value.

| # | Decision | Recommendation | Risk if recommended option | Consequence of the other option, or of no decision | Signed in |
|---|---|---|---|---|---|
| OD-01 | **Shared-host acceptance (A1).** Production Functions runs on vmi3850216 beside staging: one kernel, one PostgreSQL cluster (`superso_production`, `superso_staging`, `superso_development`). Production API already runs there (evidence: run sheet §0, ENG-048). | **Accept**, conditional on the isolation in the qualification plan: disjoint identities (no shared groups except the D1 clamd group), production-only keys and paths, distinct ports, slices, stage-scoped artifact chain, hostcheck_prd I1–I16, and the §5.4 safeguards. Order the dated Master Runbook §2/§3/§6 refresh (its 7 Dec host text is stale; 13.140.213.128 is **not** the production host). | A kernel or KVM escape from a staging guest reaches production. A staging resource spike can affect production if the slices are wrong. | (b) a separate host: no shared kernel, but new host build, new qualification, contradicts the owner's 24 Dec "no additional server" decision, and delays R2. No decision: R2 cannot be signed. | S2 |
| OD-02 | **Release units and order.** R1 and R2 exactly as in §2, order as in §5. | Approve. R1 first and independent of Functions. | None beyond each release. | Bundling R1 into R2 keeps the live storage hazard ("never re-save the S3 form without re-entering the secret") until R2. | S1 (R1), S2 (R2) |
| OD-03 | **Production observer lifetimes P1 (policy) and P13 (physical)**, plus ReadinessKeys in the physical manifest. Bounds: policy ≥ 61 s, physical ≥ 62 s, both ≤ 300 s. No early revocation exists, so a decision lives its full lifetime. | **Physical 120 s + ReadinessKeys** (staging-proven). **Policy 120 s** (a shorter revocation window than staging's 300 s; above the only lifetime failure found, the 61 s readiness floor). Phase-1 step 9 proves it. | Policy 120 s is not exercised on staging; a readiness failure at step 9 would need a new S2 value. | 300 s (staging-proven for policy): a disable, revocation or archive can be outlived by up to 5 minutes. ≤ 61 s: readiness admission is impossible. Missing ReadinessKeys: readiness and execution jobs are never claimed. | S2 |
| OD-04 | **P14: policy authority `DispatchPolicy=true`** (ExecutionPolicy off). Defect fix, not a choice. | Acknowledge. Composer gate and hostcheck check it. | None. | Without it the policy observer refuses `assignment`, the worker exits 78 and jobs stick (staging break-glass d2dec3ae). | S2 |
| OD-05 | **P15: re-attestation cadence.** Receipts and activations last ≤ 24 h. The predicate window must cover the cadence (attestor refuses its seed without `renewal-policy.json`). | **Daily renewal from the recorded owner approval** (`renew_from_recorded_approval`) by a production renewal timer under the attestor key, which cannot sign activations or releases. Predicate evidence age **7 days**; requalify weekly; lifetime 86 400 s; named operator; expiry alarms at T−6 h and T−1 h. | A compromised renewal path can extend an activation by up to 7 days without a new owner signature. | (b) a fresh owner signature every day: an outage whenever a signature is missed. No decision: the production stack stops every 24 h. The production daily renewal driver `renew_prd` is complete (infra, §6.3). | S2 |
| OD-06 | **P16: control-listener CA custody.** (a) offline production listener CA (leaf-only rotation); (b) no-CA-key model (CA key never persisted; each rotation = new CA + G6 re-sign). | **(b) no-CA-key.** It is the staging model, proven live by the G2 rotation (25 Dec 05:13Z), and leaves no CA key to protect. Activations are re-signed daily anyway, so a G6 re-sign per rotation costs nothing extra. Production gets its own listener CA, separate from staging. Changes the revision 4 recommendation (escrowed CA). | Each rotation is a signed package step. | (a) needs an owner custody path for the CA key that is **not implemented** in the tools (`keys.json`); it would delay R2. | S2 |
| OD-07 | **D1: clamd.** (a) share staging's `superso-clamd`; (b) a separate production instance. | **(a) share.** Read-only scanner, frozen and pinned definitions; saves ≈ 1 GiB RAM (measured 976 MiB). | A definitions update is one event for both stages and changes both ScanDigests. | (b) costs ≈ 1 GiB and one more unit to qualify. | S2 |
| OD-08 | **D2: slices.** Production `superso-functions-production.slice` 8 GiB / 400 % / TasksMax 1024; staging slice 6 GiB / 300 % (a staging change). | Accept the provisional values for Phase-1; **re-fix them from the Part 2 peaks** before go-live (inside S2's gate rule, no new signature unless a value rises). | Limits not yet measured. | No caps: staging can starve production (or the reverse). | S2 (production), T1 (staging slice) |
| OD-09 | **D3: deployment id, ports, ids, alarm recipient.** | Fresh UUIDv4 generated at the sitting; ports 127.0.0.1:18543–18545 (verified free); workers uid 1987/1988/1989 (build/readiness/execution), worker gid 1983 (`sfn-prd-workers`), gateway uid 1983 / gid 1984 (`sfn-prd-gateway`); **production jail ids 1990/1991/1992** and **records_gid 1993** (verified free; disjoint from staging); alarm recipient: the owner. | None (verified free 25 Dec, read-only). | Any overlap with staging is refused by the render gates. | S2 |
| OD-10 | **D4: production cover key.** (a) reuse `owner.der` (staging/signature-1 key); (b) a production-specific Secure Enclave key. | **(b)**, enrolled at the sitting (one Touch ID enrollment). Staging covers are signed often (36 superseded so far); a separate key means no staging-habit signature can authorize production. | One more key and pin to manage. | (a): one key authorizes both stages. | enrollment at the sitting; used for S2 |
| OD-11 | **Boot authority.** Every guest image embeds `/superso/boot-authority.pub` and boot profiles (guestbuild `native_linux.go:163`, guestbridge `agent_linux.go:97`). (a) production reuses the staging boot / target-boot authority and images; (b) production images with production boot keys. | **(b) production images: FORCED.** (a) cannot support production builds without signing the production build policy with the **staging boot key**, which is cross-stage key use. The owner confirms (b). Staging images also **expire 2027-01-20**. Production gets 5 new key roles (target-boot, build-verifier, build-approver, role-verifier, image-approver). The image pipeline was accepted after two rounds of independent review. The image approval is folded into S2a as `image_procedure` `084285b9`. | Longest Phase-1 step; recurring every ≤ 28 days per stage, each cycle invalidates receipts and reruns the guest qualification parts. | (a): one signing authority spans both stages; a staging boot-key compromise reaches production guests; production images still expire 2027-01-20. Not a viable production option. | S2a |
| OD-12 | **leaf_approval** (worker leaf certificates, step 2b). (a) intake signature: the owner signs the request inventory after step 2; (b) cover-preauthorized: S2 authorizes exactly one draining leaf per pool for requests that pass the mechanical gates. | **(b).** Leaves are single use, sandboxed principals, draining until activation. | A gate defect would issue a leaf without a human look at the inventory. | (a) adds one owner signature in the middle of Phase-1, inside the 24 h window. | S2 |
| OD-13 | **vault_age_recipient.** The production gateway vault key is wrapped to this age recipient as `public/vault.age`; never stored unwrapped off the host. | Name the owner's production custody age recipient (the same custody practice as the CA key). Also use it for the restic key escrow (optional item O-04). | None. | `generate_keys_prd` refuses without it: Phase-1 step 2a cannot run. Without escrow, host loss means loss of stored Functions objects. | S2 |
| OD-14 | **Production observer access to configuration and secret-reference columns.** `observer/role.go:110` grants these columns to the **policy** role only in development/staging. Readiness-admit/finish must recompute `ConfigurationSnapshotSHA256`. Without these columns the production policy observer cannot approve readiness, so **activation and invocation cannot be approved and Functions cannot run**. **Code change prepared:** prep/functions-observer-prd-config 7473e28 (FUNC-PROD-06), **PENDING approval**. The production POLICY observer gets the same column set as staging; the physical observer gets none. New observer digest `4b2900d551f228f21ff3ec3e80d54592cc779b8400a311c73b04d7baece2a06b` replaces `9a8a6c1f` in R2; the staging swap T1 carries it. | **Approve; grant to the production policy observer role only**, exactly: `functions_configurations`(id, project_id, environment, function_id, content_hash, limits, environment_variables, invocation_policy, retry_policy); `functions_secret_refs`(configuration_id, project_id, environment, secret_id, version_id, name); `functions_secrets`(id, revoked, deleted_at); `functions_secret_versions`(id, revoked, purged_at); `functions_grants`(project_id, environment, configuration_id, service, actions, resources, mode, limits). **No secret material is granted:** ciphertext, wrapped_key, nonce and key_id are excluded. Supersedes revision 4 A3(a). | **Stated plainly:** `functions_configurations.environment_variables` holds **customers' plaintext configuration values**. Secrets are stored separately, and an environment variable may not reuse a secret's name. The observer reads and hashes these values to bind the deployment configuration. Staging has the same exposure. Approving means accepting that the production policy observer (owner-only, read-only role, statement_timeout 5 s, pg_hba-confined) can read them. | Without it Functions cannot run in production. A snapshot redesign that avoids reading values is a larger code change with no staging evidence. | S2 (+ T1) |
| OD-15 | **Alarm recipient and Resend key (A6).** Today `/etc/superso/alarm/resend.key` is **shared by both stages** (security review, 25 Dec). | A **separate production Resend sending key** at a production-only path, readable only by the production alarm unit; recipient the owner (`alerts@`). Review the alarm-mail rate limits (the staging alarm-mail unit hit its start-rate limit on 24 Dec; an alarm storm must not suppress delivery). | One more key. | Keeping the shared key couples the stages: a staging revocation or rate-limit event silences production alarms, and a staging compromise can send as production. | S2 (owner creates the key; operator installs it by reference) |
| OD-16 | **Maintenance windows and backup operator.** | **W1 (R1):** ≈ 30 min, one API restart + dashboard switch. **W2 (R2 + Phase-1):** one day: R2 deploy (one restart), Phase-1 ≈ 6–7 h (steps 1–3 ≈ 1.5 h, step 4 ≈ 2–3 h, steps 5–8 ≈ 1.5 h, step 9 ≈ 1 h), API native switch (one restart), go-live. Announce both. Name the backup/restore operator (real isolated restore is mandatory for R2). | WebSocket/media drop at each restart. | No window: no R1/R2. | S1 (W1), S2 (W2) |
| OD-17 | **CI billing and branch protection.** Branch protection and rulesets on this **private** repository return 403 "Upgrade to GitHub Pro or make this repository public", so required checks need GitHub Pro (paid plan) or a public repository. Estimated usage: ~23 billed minutes per run × ~130 runs a month ≈ **3,000 min/month** (range 1,600–4,000); Free includes 2,000, Pro 3,000. The only required check is **"CI required gate"**, an aggregate job that fails unless every heavy job succeeds (branch prep/ci-activation 8321f6b; owner commands in [CI/CD, section "CI activation readiness — 25 December 2026"](../../docs/operations/cicd.md)). Until activation, merging that branch makes CI runs red (intended). | **(a) GitHub Pro + `SUPERSO_CI_INCLUDED_RUNS=true` + protection requiring only "CI required gate" on `main`.** Budget ~1,000 overage minutes a month or enable setup-go caching. Activate before merging R2; recommended before merging PR #17. Jobs skip unless the variable is set, and a skipped required check passes, which is why the aggregate gate is the required check. | Recurring cost (Pro plan plus possible overage minutes). | (b) Variable only: CI runs but is advisory, nothing enforces it, so a red run does not block a merge. (c) Public repository: not recommended (exposes the private code and history). No decision: no hosted CI evidence for the merges. | owner GitHub settings and billing (no signature) |
| OD-18 | **G1: staging super-admin password rotation** (exposed in chat). | Owner only, on the owner's Mac: run `deploy/security/staging-admin-rotate.py` (branch prep/security-closure). Type a new unique password locally (never in chat or an agent session); store it in the password manager. The reset raises `session_version`, which revokes every session of that admin. The flow proves that an old session and the old password are refused and the new password is accepted. | **Side effect:** that admin's CI principals must be re-created afterwards. | The exposed staging credential stays valid. | owner action (no signature) |
| OD-19 | **G3: production credential separation.** Covers the production super-admin password, production API keys and key material, and (with OD-27) distinct `JWT_SECRET` values and disjoint admin UUIDs between staging and production. | Owner attests in S1, backed by the read-only check `deploy/security/credential_separation_check.py` (branch prep/security-closure; prints verdicts only, no secret values). **The Master's attempt to run it on the host was blocked by the session safety classifier, so it has not run.** The check therefore needs either (i) the owner explicitly allowing the Master to run it, or (ii) the owner running it: `python3 -I credential_separation_check.py` as root on the VDS, and recording the verdicts in S1. | Relies on the owner's statement plus the verdict output. | Without the check, OD-27 (a) is an unverified attestation; without either, S1 cannot record G3. | S1 |
| OD-20 | **R2 rollback mode after the migration.** **Owner gate N8 (rollback B validity) is SATISFIED by evidence, no waiver needed:** rollback-B rehearsal PASS 20/20 on PostgreSQL 18.7 with the exact production build, along the production migration path to 123. R2 `263f904d` with the flag ON: ready. R1 `89c84fe2` with the flag ON and grants kept: ready. R1 OFF and R2 OFF: refused. P5 PASS after each. Evidence `m2-activation/r2-tools/rollback-b-evidence-20261225.txt` (sha `5034a19f`). This corrects revision 5's "previous binary is not a valid target". | **Scenario B** (R1 `89c84fe2`, flag ON, grants kept, migrations stay) as the automatic rollback; **roll forward** for defects that need a fix. Pre-authorize in S2 the rehearsed **reverse migration** (api18 `unmigrate` 123 → 113) **only while no Functions data exists** (before Phase-1 step 9), with a fresh dump first. After step 9, reverse migration is scenario E and needs its own approval. | A rehearsed but never production-run tool. | No pre-authorization: any post-migration failure before go-live waits for a new owner signature while the API runs at 123. | S2 |
| OD-21 | **Owner-only usage manifest (A2).** | Owner ID plus an explicit project allowlist, fail closed, no API keys at first activation. Name the production owner account and the first project. The owner admin id is recorded after the production one-time setup (as in staging S2-0). | None. | Tenant use before external observation exists. | S2 |
| OD-22 | **P5 grants rule and post-migration gate.** API role EXECUTE on every DDL-owned public function except `pg_stat_statements_reset`; gate: no missing EXECUTE, no unlisted SECURITY DEFINER. | Approve as part of the R2 migration step. | None. | Without it the first Functions write is denied (staging needed 37 grants). | S2 |
| OD-23 | **Readiness-log evidence.** Readiness leases close with `logs_incomplete=true` (synthetic probe); production qualification has no readiness-log evidence. | Accept for the first release; record it. | Readiness diagnosis relies on the result, not logs. | Adding a flush path is a code change and a new review. | S2 |
| OD-24 | **Ratify the staging remediation log, staging only (C3).** EXECUTE grant, CAP_SETUID drop-in, scratch placement, 10 build break-glass runs (their rollback.sql is unusable: impl008 lease trigger), readiness break-glass d2dec3ae (the validated procedure), the 2c build session 20261224T230742Z, renewals, authority-dispatch, alarm-mail reset, the P6 rerun Master reset. **No production precedent; production allows zero break-glass DML.** | Ratify. | None. | Unratified staging actions stay open audit items. | T1 |
| OD-26 | **P10 accepted availability risk (B3).** New objects are verified through the gateway-signed put receipt and the ledger, not read back in the creating transaction. A receipt-signing gateway that stores bad ciphertext is detected at the first committed read. | Acknowledge (independently reviewed; 960a8690 stays staging-only and is never merged). | A failed first read (availability), no plaintext disclosure. | Requiring in-transaction read-back reintroduces the observer relaxation that is excluded from production. | S2 |
| OD-25 | **Go-live inside S2.** Fold worker activation, dashboard flag on and the lifecycle acceptance into S2 with automatic stop gates (hostcheck_prd I1–I16 all PASS after step 9, M2 verifier checklist PASS, staging hostcheck PASS). | **Fold** (minimizes signatures). | The owner has no separate checkpoint between qualification and go-live; the gates replace it. | A separate go-live cover (run sheet default) adds one signature. | S2 |
| OD-27 | **Stage binding of tokens (security blocker B1).** Dashboard, media and project tokens are not bound to a stage: the audience is the constant `superso:dashboard` and the signing key is derived only from `JWT_SECRET` (`backend/pkg/tokenkeys/tokenkeys.go:33,36,58,67`; `pkg/auth/jwt.go:41`). On the shared host, a shared `JWT_SECRET` plus a shared admin UUID would make a staging session valid on production. (a) attest distinct `JWT_SECRET` values and disjoint admin UUIDs, verified read-only by `credential_separation_check.py` (OD-19); (b) code fix: add the stage to key derivation and audience. | **(a) now**, as part of OD-19 (G3) in S1; **(b) as a follow-up** (its own task, review, and SDK/token compatibility assessment). | (a) depends on configuration staying distinct; a future copy of the staging env to production reopens the hole until (b) lands. | No decision: production cannot be released on the shared host, because staging session validity on production is unexcluded. (b) now: delays R1/R2 and invalidates all live sessions at deploy. | S1 |

### 4. Optional recommendations (the release can proceed without them, with the stated risk)

| # | Item | Recommendation | Risk if skipped |
|---|---|---|---|
| O-01 | Storage live check 12 (storage gate off and delete fence) | Accept the local `TestStorageGate` evidence; revisit at the next window | Two extra production restarts are not justified |
| O-02 | Garage residuals | Accept: expired presign returns 400; wrong region accepted; no public-read | Documented deviations |
| O-03 | `npm-release` environment required reviewer | Add before the next npm dispatch | An npm dispatch has no second reviewer |
| O-04 | Restic key escrow to the OD-13 recipient | Next hardening step | Host loss means object loss |
| O-05 | Staging receipts and image cycle | Schedule the staging image regeneration before 2027-01-20 together with the production image build (OD-11 (b)) | Staging Functions stops at expiry |
| O-06 | Destroy the old staging listener key backup (`/var/lib/superso-sig2b-control/backup-20261225T051351Z`) | After full P6 acceptance on staging | Old key material persists root-only |
| O-07 | Missing regression test for expired re-delivery after a successful launch | Add in the first hardening batch (order already guarantees it) | Coverage gap only |
| O-08 | JS SDK 0.8.1 id URL-encoding on media routes | Before the Media launch, not this release | None for R1/R2 |
| O-09 | **Known risk B2:** stored provider credentials are encrypted with a key = SHA256(`JWT_SECRET`) (`pkg/crypto/encrypt.go:28-30`). The production `JWT_SECRET` cannot be rotated without losing those credentials, and a leak of it also decrypts them. Remediation: a separate encryption key plus a re-encryption tool | Record as an accepted known risk for R1/R2; remediate as a follow-up. Becomes **mandatory before** any production `JWT_SECRET` rotation | Rotation is blocked; one secret protects both token signing and stored credentials |

### 5. Release sequence

Gate rule (Master Runbook): a stop condition ends the run and is recorded here. Every state-changing step runs from a reviewed, signed package with automatic exact rollback (api17 pattern), by the single operator holding the release lock. The production lock is `/opt/superso/.release.lock`; no step holds both stage locks.

#### 5.1 R1 (window W1; signature S1)

| Step | Action | Backup / check | Rollback |
|---|---|---|---|
| R1-0 | Read-only pre-flight: live exe `381ed21d…`, dashboard root `3b1b400-ui-storage2`, `superso_production` at 113 migrations with 0 `functions_*` tables, `storage.conf` drop-in and the Garage nft rule present, dashboard env confirmed | — | — |
| R1-1 | Backup: binary, dashboard dir, unit + drop-ins, nginx `-T`, env key names only, fresh `pg_dump` + isolated restore (recommended; no schema change), Garage restic snapshot | restore check | — |
| R1-2 | **Binary-only swap:** install `/opt/superso/owner/<bf98b84 full sha>/api` (`89c84fe2…`), repoint `superso-owner`, restart. **Do not touch** the `storage.conf` drop-in or the Garage nft rule. | 180 s health/ready, `vcs.revision` check, watch check | Automatic scenario B to `/opt/superso/owner/3b1b4001…/api` (`381ed21d…`) |
| R1-3 | Dashboard: new immutable dir `<rev>-ui-storage3` (`ecc6347b…`), both nginx roots, `nginx -t`, reload | watch check | Scenario A to `3b1b400-ui-storage2` |
| R1-4 | Verify: `/health`, `/ready`, storage SDK acceptance cases, browser navigation smoke (router patch gate), **storage check 10** (throwaway project, endpoint `https://127.0.0.1:3900`, one upload must fail), check 12 per O-01 | evidence in this file | R1-2/R1-3 rollback |
| R1-5 | **Merge PR #17** into main (push authorized by S1), so main equals production | secret scan | — (no production effect) |

#### 5.2 R2 build and staging evidence (before S2)

| Step | Action |
|---|---|
| R2-1 | **Done.** R2 branch `release/functions-production-r2-release` 76efa23 (R1 + r2b 88a1f3b + dashboard fix); one PR into `main` after go-live (replaces the revision 4 multi-PR order). Binaries in §2.2. |
| R2-2 | **Done.** Staging T1 applied 25 Dec 15:34Z (r2b 88a1f3b set, OD-14 observer, staging slice, ratifications). P6 acceptance PASSED (§6.1). |
| R2-3 | Production tooling complete and VM-tested (§6.3); `render.py` renders with no `OPEN` values; `test_prd.py` and `vm_test.sh` pass; hostcheck_prd pre-mode items ready. No staging exception in the production set: 960a8690 absent, no D-remediate scope, no break-glass tooling in production covers, worker StartLimitBurst default. Then S2 is presented. |

#### 5.3 R2 deploy, Phase-1 and go-live (window W2; signatures S2a then S2b)

Order: **S2a** (sitting) → W2-0 to W2-2 (R2 deploy: `r2_api_deploy`, migrate 113 → 123, P5, API `263f904d`) → cover copy + kernel hold → W2-3 to W2-5 (steps 1, 1b, 2a, 2a′ supervisor unit, 2b, 2c, 3; S2a scope ends at step 3) → **S2b** → W2-6 onward (steps 4–9, go-live) under S2b's plans. The §1.2 host conditions hold throughout. The run sheet §0a order is fixed by code: hostcheck_prd I16 requires the R2 API on `superso-owner`, so the R2 deploy and migration come **before** Phase-1 step 1.

| Step | Action | Backup / gate | Rollback |
|---|---|---|---|
| W2-0 | Read-only pre-flight: live exe = R1 `89c84fe2…`, dashboard = R1 dir, 113 migrations, staging hostcheck PASS | — | — |
| W2-1 | Backup: **real isolated restore with per-table counts** (mandatory), restic snapshot, binary/dist/unit/drop-ins/nginx, grants snapshot and prior-ACL rollback SQL | stop on any missing table | — |
| W2-2 | **R2 deploy + migration in one restart:** install `/opt/superso/owner/<76efa23 full sha>/api` (production recipe, digest recorded at deploy); set `FUNCTIONS_CONTROL_PLANE_ENABLED=true` **in the same restart** that runs migrations 113 → 123; native off; **`SUPERSO_BACKGROUND_WORKERS` UNSET** (the API exits at startup in production if it is set; unset means all workers, including `infrastructure`; the staging drop-in 68 must not be copied); P5 grants + post-migration gate (OD-22) | 180 s health/ready; `/v1/functions` 401 without key; migrations 123 | Before restart: nothing changed. After migration: scenario B to R1 `89c84fe2` with the flag ON and grants kept (N8 rehearsed), or roll forward / reverse-migrate per OD-20. |
| W2-3 | Phase-1 step 1: production identities and rendered units, inactive (staging slice applied in T1); then step 1b **asset placement** (`prd-tools/place_assets_prd.py`): copies the stage-independent guest kernel, jailer, firecracker and the build-pool scratch filesystem from read-only, digest-verified sources into `/var/lib/superso-functions-assets-production/<pool>/<sha256>` (files 0444 root, pool dirs 0555). The production runtime and build images come from 2c, not 1b. | hostcheck_prd pre-mode (I3, I6, I7, I10, I15, I16); 1b: the P7 hostcheck item verifies every placed asset | `install_prd` rollback; 1b rollback removes only what it created |
| W2-4 | Step 2a keys (OD-06, OD-13); 2a′ production artifact supervisor unit; 2b worker requests → CA → leaves (OD-12 (b)) → 3 draining enrollment rows; 2c production images + offline build policy (OD-11 (b)) | I2, I7; identical double image build; window ≤ 28 d | key rollback (unpinned only); `enroll-rollback.sql`; images unpublished |
| W2-5 | Step 3 gateway qualification (gateway-only G6 activation); last step under S2a, before S2b | TLS 1.3 mutual pins | stop gateway |
| W2-6 | Step 4 **qualification:** Part 1 → Part 2 (build lane; D2 measurements) → OP08 on the production alarm route, under the production launcher's exact sandbox properties (P8) | plan pass; OP02 targets; CapEff ⊇ CAP_SETUID; owner OP08 nonce | stop units |
| W2-7 | Step 5 **predicate → receipts:** the production predicate signed in S2b (D4 key, window per OD-05) → `approval.json` from the 3 manifests → attestor keygen (renewal record first) → receipts. The 24 h clock starts. | I8; predicate gates | delete receipts |
| W2-8 | Step 6 **readiness** qualification | — | — |
| W2-9 | Step 7 **compose:** G3 (DispatchPolicy, OD-04) → G4 → observer (OD-03 lifetimes, OD-14 columns, OD-21 manifest) → G6 pools + placement (**activation**, NotAfter ≤ receipts) | I9, I11, I12 | backups, place rollback |
| W2-10 | Step 8 DB: observer roles + pg_hba | I3, I13; hostcheck_prd run 2 | role rollback |
| W2-11 | **api_native_prd:** API native switch (second EnvironmentFile, authority-client group), control Role `superso_live`; workers start only after the API is native; safeguards §5.4 installed and tested | 150 s liveness; workers 0 restarts | fallback drop-in → control-plane-only, restart |
| W2-12 | **Worker activation** (draining → active) and Phase-1 step 9: one real job per pool, P6 recover exercised once | M2 verifier checklist; hostcheck_prd run 3 (I1–I16 all PASS); staging hostcheck PASS | kill switch; scenario F |
| W2-13 | **Dashboard flag on:** `<76efa23>-ui-functions` (manifest `4085bc59`) | watch check | Scenario A to the R1 dir |
| W2-14 | **Production lifecycle acceptance (H3):** owner-only, under production units: create → upload → validate → build → readiness → activate → invoke → result → logs; run on a **development-environment** project (production-environment projects are refused on the Functions path, by design for this release); `/v1/functions` 401 without key; dashboard behind owner mTLS; **zero break-glass DML**; alarm test receipt; 30 min watch; N2/N3 latency recorded | evidence in this file | scenario F; scenario A |
| W2-15 | **CI activation** (OD-17; may be done earlier) and **merge R2** (76efa23 branch) into main (push authorized by S2) | hosted CI green on the merge head | — |
| W2-16 | Records: this manifest, registry, PROJECT_STATUS, handover, ENG-048; H4 published-SDK Functions case; H6 skill-only revision | independent review | — |

#### 5.4 Shared-host blast-radius safeguards (all required before W2-11)

- `superso-owner.service` uses **Wants=/After=** (never Requires=/BindsTo=) toward Functions units, so a Functions unit failure never stops the Core API.
- A pre-installed, tested **fallback drop-in** returns the API to control-plane-only (native off) in one restart (scenario F).
- **Expiry alarms:** receipts and activations (24 h; T−6 h and T−1 h), image profiles (28 d; staging 2027-01-20), worker leaves, listener leaf, owner portal CA; plus alarm coverage of `superso-owner` liveness and the stale-stop watch (N4).
- Separate slices (OD-08), disjoint identities and ports, one release lock per stage; staging changes only in a quiet window (no open lease, receipts > 3 h).
- Production allows **zero** break-glass DML. Any break-glass need fails the release (P6).

#### 5.5 Rollback summary

| Symptom | Scenario | Target |
|---|---|---|
| R1 API unhealthy | B (automatic) | 3b1b400 `381ed21d…` |
| Dashboard broken, API healthy | A | previous dashboard dir (`3b1b400-ui-storage2` for R1; the R1 dir for R2) |
| R2 API unhealthy after migration | B (N8 rehearsed) / roll forward / reverse-migrate (OD-20) | R1 `89c84fe2` with `FUNCTIONS_CONTROL_PLANE_ENABLED` on and grants kept; or a corrected R2 build; or 113 via `unmigrate` before step 9 only |
| Functions misbehaves, Core healthy | F | control-plane-only: close admission → workers draining → stop workers, launchers, gateway, observers, authorities → prove 0 VMMs/cgroups → reconcile → fallback drop-in → keep evidence |
| Env key error | C | backed-up drop-in (never rotate `JWT_SECRET` or `API_KEY_ENCRYPTION_KEY`) |
| nginx error | D | backed-up site files (test both sites) |
| Data corruption | E (destructive) | W2-1 dump; separate owner approval |

## 6. Current evidence

### 6.1 Done or passed

| Item | Status | Evidence |
|---|---|---|
| M2 / Persistent Worker Activation (staging lifecycle) | **DONE** | Owner run: build bb9629bc → version 2918f681 → deployment 80c3136b READY → ACTIVE → execution 815d4d90, output `{"fixture":"superso-owner-run/1","product":440,"sum":42}`, logs complete. Independently verified (DB, observer journal, 0 restarts, no residue). |
| SDK 0.8.0 (npm and pub.dev, skills r2) | **DONE** | REL-SDK-080: npm run 51645584843 (OIDC); pub.dev from d261b37 |
| Production Storage acceptance | **PASSED** | run 20261224t183435z-12c34c, 35 pass / 0 fail / 1 skip per SDK |
| R1 code and artifacts | **Reviewed; artifacts reproducible**; not deployed | §2.1 |
| R2 code (P2/P9/P10/P11, P4, P6 + N1/N1-a, P12, artifact stage scoping, r2b build-pool fixes A/B) | **Independently reviewed** | r2b 4d949dd APPROVE WITH NITS; 960a8690 absent |
| G2 staging control-listener rotation | **DONE** | new CA aeb8448f, leaf to 2027-01-24 |
| **P6 acceptance (staging, candidate r2b 88a1f3b, T1 applied 25 Dec 15:34Z)** | **PASSED** | Plain build SUCCEEDED (build 610271f1, version 26a28b8e, measured stop 8155 ms, artifact verified, logs complete, 0 restarts). R1 PASS (identical retry refused with ledger-hold-mismatch inside 120 s; accepted after 120 s with a new ledger generation). R2 **PASS WITH DEVIATION** (see §6.2 known limitations). R3, R4 (readiness + build), R5, R6 (readiness + build) PASS. Execution smoke under T1: sum 42 / product 440. |
| OD-14 observer change (prep/functions-observer-prd-config 7473e28, FUNC-PROD-06) | **Independently reviewed** (APPROVE WITH NITS); live on staging via T1; **owner approval pending** | observer `4b2900d5…` |
| Build-pool fix (r2b 88a1f3b) | **Independently reviewed**; staging-proven by the P6 acceptance | availability nits in §6.2 |
| R1 deploy package | **Review complete** | prep/r1-deploy-package 36e5489 |
| R2 deploy package and production build | **Review complete** | prep/r2-deploy-package 3ea04b7; API `263f904d`, migrate `1117fe50` |
| R2 owner gate N8 (rollback B validity) | **SATISFIED** (no waiver) | rehearsal 20/20 on PostgreSQL 18.7; `rollback-b-evidence-20261225.txt` sha `5034a19f` (OD-20) |
| Production tooling (infra) | **Complete** (paper/VM; nothing ran on the production host) | §6.3; vm_chain 22/22 |

### 6.2 Open items and known limitations (none of these is PASSED)

**Known limitations (accepted with S2 unless the owner objects):**
- **P6 R2 deviation:** a worker killed during guest boot leaves no stop record. The lease settles automatically through recover-unmetered with 0 usage and `logs_incomplete`. About 1 s of guest time is unmetered.
- **Build-fix review availability nits:** cancellation latency up to about 12.5 s under project-row contention; connection pinning; budgets are per stage.
- Readiness leases close with `logs_incomplete=true` (OD-23).
- **Product scope:** on stage=production, **Functions works only for projects in the DEVELOPMENT environment**; the product refuses production-environment projects on the Functions path (review/scan/authority/supervisor; api18 "source blockers 2"; the Part 2 client binds `Environment=="development"`). Production-environment project support is a later product change; the owner acknowledges this in S2.
- Known risk B2: provider credentials are encrypted with a key derived from `JWT_SECRET` (O-09).

| Item | Status | Needed by |
|---|---|---|
| OD-14 owner approval (code reviewed, APPROVE WITH NITS; staging via T1) | **OPEN** (owner) | S2 |
| Owner values for §3 (OD-03, OD-09 id, OD-11, OD-13, OD-15, OD-16, OD-21) feeding `render.py` | **OPEN** (owner sitting) | S2 |
| Independent security review of the production covers | **OPEN** | S2 |
| Master Runbook §2/§3/§6 refresh | **OPEN** | S2 |
| Deploy-time rebuild reproduces API `263f904d` | **At deploy** (by design) | W2-2 |
| Dashboard browser navigation smoke after the router patch | **OPEN** | R1-4 |
| Storage live check 10 | **OPEN** | R1-4 |
| G1 staging password rotation (`staging-admin-rotate.py`; CI principals re-created after); G3 attestation with the separation check (host run blocked by the session classifier: owner allows it or runs it) | **OPEN** (owner) | S1 |
| GitHub Pro + `SUPERSO_CI_INCLUDED_RUNS` + protection (OD-17) | **OPEN** (owner) | merge R2 |
| 30-day rotations (planned, not yet tools) | **OPEN**: post-go-live obligation, within 30 days of go-live | go-live + 30 d |
| OD-27 (b) stage-bound token derivation and audience (B1 follow-up); B2 separate encryption key + re-encryption tool | **OPEN** (follow-up, not written) | after R2 |

### 6.3 Production tooling status (paper/VM only; nothing ran on the production host)

- **Complete (infra report, 25 Dec; vm_chain 22/22):**
  - `render.py`; `hostcheck_prd.py` (I1–I16); install, keys, worker certs, attestor, composers, activation signing and pool placement; observer roles; the production unit templates and artifact units;
  - `api_native_prd` with the fence rules and ReadWritePaths, `renew_prd` (daily renewal driver, OD-05), `expiry_watch_prd` (expiry alarms), the production stale-stop watch, the migration-coupling procedure (OD-20) and the jail-id disjointness check.
- Image pipeline (OD-11 (b)): **accepted after independent review (two rounds)**. Every state-changing prd tool verifies the owner cover and the pinned tool tree before it acts.
- Part 2 boots real Firecracker guests. The local VMs have no KVM, so the first real Part 2 run is Phase-1 step 4 on the host.
- Not yet tools: the 30-day rotations (planned; post-go-live obligation within 30 days).
- This document did not re-check the tooling itself; the status is as reported by infrastructure.

### 6.4 Milestone tracker (11 milestones from the owner directive)

| # | Milestone | Status |
|---|---|---|
| 1 | Persistent Worker Activation | **DONE** |
| 2 | Production Functions Backend | Ready for S2: R2 76efa23 fixed; P6 acceptance PASSED on staging; not deployed |
| 3 | Production Functions Dashboard | Ready for S2: activation manifest `4085bc59`; not deployed |
| 4 | Storage Fix Deployment | Ready; artifacts built; awaits S1 |
| 5 | Storage Final Closure | Open: R1, check 10, O-01 |
| 6 | GitHub Main Integration | In progress: PR #17 after R1; one R2 PR after go-live |
| 7 | Production VDS Deployment | Not started: S1, then S2 |
| 8 | Permanent CI/CD Activation | Approval: OD-17 (GitHub Pro needed for required checks on the private repo) |
| 9 | Credential Rotation | Open: G2 done; G1 and G3 open |
| 10 | Production Security Acceptance | Open: production cover review, G3, OD-14 approval |
| 11 | Final End-to-End Platform Acceptance | Partial: Core + Storage + SDKs passed; H3/H4 open |

## 7. Signatures: exactly which and when

| # | Signature | Key | When | Covers |
|---|---|---|---|---|
| **S1** | **R1 authorization** (one cover) | existing owner key (api17 pattern) | At or right after the sitting; R1 does not wait for Functions | OD-02 (R1), OD-16 (W1), OD-19 attestation with the separation-check verdicts, OD-27 (a); the release approval for the exact PR #17 head; R1 artifacts `89c84fe2…` / `ecc6347b…`; binary-only swap; dashboard; checks 10/12; PR #17 merge and push; the signed record of all §3 decisions |
| T1 | Staging swap (staging authority only) | staging owner key | **Given and applied 25 Dec 15:34Z** | r2b 88a1f3b set, OD-14 observer, staging slice (OD-08), ratifications (OD-24); P6 acceptance PASSED |
| **S2a** | **R2 deploy window + Phase-1 cover** (one cover over one SHA256SUMS) | **D4 production key** (enrolled at the sitting) | At the sitting, after R1 is live, the §6.2 S2 items are closed and hostcheck_prd pre-mode is ready | It covers:<br>• R2 release approval: 76efa23, API `263f904d`, migrate `1117fe50` and every hash in §2.2;<br>• W2; migration + P5 gate; OD-20 rollback mode (scenario B per N8);<br>• the product scope acknowledgement;<br>• all §3 decisions (`decisions.json`);<br>• documents: the pinned tool package (`prd_sha256sums`), the run sheet, `image_procedure` `084285b9`;<br>• Phase-1 steps 1, 1b, 2a, 2a′, 2b, 2c, 3 (scope: "steps 1–3 incl. 2c; steps 4–9 need S2b"), and the leaf pre-authorization (OD-12 (b)).<br>Exact owner commands: `OWNER-STEPS-S2.md` `d6b0b258`. |
| **S2b** | **Generated plans** (one signature, exact bytes) | D4 key | After Phase-1 step 3 (2c produces the image digests the plans bind) | Documents: the Part 1 plan (43 binaries, 2 proposed exclusions; generated after R2 + 2c), the Part 2 plan, the OP08 plan and the predicate, with lane values from the dual-signed image receipts. It authorizes Phase-1 steps 4–9, `api_native_prd`, worker activation, the dashboard flag on, the lifecycle acceptance (OD-25) and the R2 merge and push. |

**Count:** **three production signatures: S1, S2a, S2b.** There is no separate image approval: it is folded into S2a. The predicate is part of S2b. The staging signature T1 is already given. Non-signature owner actions: D4 key enrollment (Touch ID), G1 password reset (then re-create that admin's CI principals), running or allowing the credential separation check, the production Resend key, GitHub Pro, the CI variable and branch protection (OD-17), the window announcements.

## Revision history

- **Revision 6.5, 26 Dec 2026**: §5.3 W2-3 describes step 1b (asset placement, `place_assets_prd.py`, the P7 hostcheck check, a rollback that removes only what it created; images come from 2c).
- **Revision 6.4, 26 Dec 2026**: step 3 (gateway qualification) placed under S2a, after 2c and before S2b. The order now reads … → steps 1, 1b, 2a, 2a′, 2b, 2c, 3 → S2b → steps 4–9 → go-live in §1.2, §1.4, §5.3 and §7. 1b and 2a′ added to the §5.3 table.
- **Revision 6.3, 26 Dec 2026**: explicit order everywhere (R1 live → S2a → R2 deploy → cover copy + kernel hold → steps 1, 1b, 2a, 2a′, 2b, 2c → S2b → steps 4–9 → go-live). S2a documents: `prd_sha256sums`, run sheet, `image_procedure` 084285b9 (replaces b891a8bc). The Part 1 plan moved to S2b (≤ 24 h window, installed binaries must equal the plan). The S2a owner steps summary refers to OWNER-STEPS-S2.md d6b0b258. records_gid 1993 added to D3.
- **Revision 6.2, 25 Dec 2026**:
  - S2 split into S2a (sitting: D4 enrollment + Phase-1 cover incl. `image_procedure` b891a8bc, Part 1 plan with 43 binaries and 2 proposed exclusions, run sheet, pinned tree; steps 1–3) and S2b (after step 2c: part2_plan + op08_plan + predicate; steps 4–9). Count: S1, S2a, S2b.
  - OD-11 (b) forced: (a) would need cross-stage use of the staging boot key.
  - Host conditions added: kernel hold with 6.8.0-155-generic pinned, the boot-id window, frozen clamd definitions, artifact-chain re-activation after a reboot, the Assignment public-key sha recorded.
  - Jail ids 1990/1991/1992 added to D3. The image pipeline was accepted after two review rounds, and the prd tools verify the cover and the pinned tree.
- **Revision 6.1, 25 Dec 2026**: go-live product scope stated (Functions only for development-environment projects on stage=production; owner acknowledges in S2); R2 owner gate N8 satisfied by the rollback-B rehearsal (20/20, evidence sha 5034a19f), so scenario B to R1 with the flag on and grants kept is valid again (corrects revision 5's OD-20 text); R2 deploy package 3ea04b7 review-complete; R2 production build API 263f904d, migrate 1117fe50.
- **Revision 6, 25 Dec 2026 (FINAL owner authorization package)**: §1 is now the AUTHORIZE page (the S1 statement with its gates and waivers and the G3 check; S2 scope and the owner's hardware steps; non-signature owner actions). P6 acceptance PASSED (r2b 88a1f3b, T1 applied 15:34Z) with known limitations listed. Final artifacts: R2 76efa23, Functions binaries (observer 4b2900d5, worker 7eb32984, supervisor 9fd46e44), dashboard 4085bc59 / 82bd1924; R1 deploy package 36e5489. Production tooling complete (infra). 30-day rotations recorded as a post-go-live obligation. §3–§5 unchanged apart from the artifact references.
- **Revision 5.3, 25 Dec 2026**: OD-17 rewritten (private-repo protection needs GitHub Pro; usage estimate ≈ 3,000 min/month; single required check "CI required gate" on prep/ci-activation 8321f6b; options (a) Pro + variable + protection, (b) advisory only, (c) public). §6.2 OD-14 row: independent review APPROVE WITH NITS, pending owner approval.
- **Revision 5.2, 25 Dec 2026**: OD-14 updated with the prepared code change (prep/functions-observer-prd-config 7473e28, FUNC-PROD-06, pending), the exact columns, the excluded secret material, the plain statement on plaintext environment values, and the new observer digest `4b2900d5…` (replaces `9a8a6c1f`; carried by T1).
- **Revision 5.1, 25 Dec 2026**: security review findings added: OD-27 token stage binding (blocker B1; (a) attestation now, (b) code fix follow-up), O-09 known risk B2 (`JWT_SECRET`-derived credential encryption), OD-15 shared alarm key, OD-18 new rotation flow and CI-principal side effect, OD-19 separation check (host run blocked by the session classifier; owner allows or runs it).
- **Revision 5, 25 Dec 2026**: restructured as the single authorization document (summary, exact versions, 26 numbered mandatory decisions OD-01…OD-26 (OD-27 added in revision 5.1), optional items, release sequence with backups/rollback/safeguards, evidence, signatures). Corrections to revision 4:
  - E1 multi-PR merge order replaced by one R2 PR.
  - R2 source is merge(main after R1, r2b 4d949dd); b1819e2/c5d6841 are superseded.
  - 13.140.213.128 is not the production host; production runs on `superso-owner.service` on vmi3850216.
  - `SUPERSO_BACKGROUND_WORKERS` stays unset in production; plan G5's `infrastructure` worker set must not be copied.
  - R1 is a binary-only swap (keep `storage.conf` and the Garage nft rule).
  - The previous-binary rollback after the R2 migration (revision 4 C4) is replaced by roll forward / reverse-migrate (OD-20).
  - A3(a), no configuration values for the observer, is replaced by OD-14: without the columns Functions cannot run.
  - B9 (escrowed listener CA) is replaced by OD-06 (no-CA-key): the offline-CA custody path is not implemented.
  - M1 is DONE (independently verified); P6 readiness checks passed; the build pool is OPEN.
  - New decisions: boot authority, leaf_approval, vault_age_recipient, D1–D4, R2 rollback mode, go-live folding, readiness-log evidence.
- Revision 4, 25 Dec 2026: R1 re-derived on bf98b84; reproducible R1 artifacts; recipe finding; P14–P16 added (B7–B9); G2 re-sign; M1 passed pending verification.
- Revision 3, 24 Dec 2026: 11-milestone tracker; DNS evidence for the shared host.
- Revision 2, 24 Dec 2026: one final package (A–H), R1 added, P10 recast as accepted risk B3, SDK publication decisions dropped.
- Revision 1, 24 Dec 2026: decisions D1–D28.
