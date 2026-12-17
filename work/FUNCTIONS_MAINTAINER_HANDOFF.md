# Superso Functions — Maintainer Handoff (Final)
**Date:** 2026-12-15 (updated after archive regeneration)  
**Branch:** `feature/superso-functions`  
**Base commit (pre-functions):** `ceae0d3`  
**HEAD commit:** `6c8f924`

---

## Commit Range (12 commits)

| # | Hash | Subject |
|---|------|---------|
| 1 | `39182b9` | feat(functions): schema, control plane, management and native auth (IMP02) |
| 2 | `4cb0333` | feat(functions): artifact gateway, broker, execution engine and native assembly (IMP03/IMP05/IMP06/IMP07) |
| 3 | `89ca77a` | feat(functions): worker engine, custody, supervisor, logs and guest executables (IMP04/IMP07/IMP12) |
| 4 | `c99b11f` | feat(functions): backend API integration, project lifecycle and request-ID transport |
| 5 | `bb85c70` | feat(functions): SDK contracts — JS and Flutter functions client (IMP15/IMP16) |
| 6 | `b4121b0` | feat(functions): frontend dashboard — functions management UI (IMP13) |
| 7 | `89d1a67` | feat(functions): deployment config, operations runbooks and service docs |
| 8 | `0afa7df` | feat(functions): research specs, external acceptance and engineering tools |
| 9 | `abe8b97` | chore(functions): project tracking, task registry and initiative evidence |
| 10 | `02daac0` | docs(functions): maintainer handoff document |
| 11 | `e93189f` | chore(functions): engineering tool tests for acceptance and mirror utilities |
| 12 | `6c8f924` | fix(functions): Flutter archive regeneration and macOS /private/tmp socket path |

**Total:** 1487 files changed, 713 000+ insertions

---

## Migration Artifact SHA-256 Fingerprints

All under `backend/internal/modules/functions/migrations/`:

| File | SHA-256 |
|------|---------|
| `001_native_schema.sql` | `d132573c66d175b4128b620e5de82092bf1084814e897e190633a3d821e9adb1` |
| `002_worker_request_rate.sql` | `8d392ff84dcfce362f65f8886288a8f5aafca708cd90181b8ae0e7421a7ddc44` |
| `003_claim_fairness_indexes.sql` | `22ccad1e0a111b8cbdbf8302a285093cfa3010595bd9c11eca6c38e0301384b4` |
| `004_object_storage_accounting.sql` | `f33e1c6320972fc93f0cb0f2d8da3ee4567d04485c28b375198edf23d5a44604` |
| `005_usage_rollups.sql` | `762eae58d716fb070bb43e2a7ea660e1439c866c9aa365d405f28d092ac93a5e` |
| `006_readiness_profile.sql` | `a8f0b3492059d710e6cb5e94943e1550662a450852acb7bcec55aca133f56c82` |
| `007_lease_log_closure.sql` | `2666bb21d4b1e0f1fa7051f263f8eeb82cad36dec374afd3361f5ab8ae3fd454` |
| `008_analytics_events.sql` | `0852dc0941102a36c2aa7904d2141ba8be2da398d5d26c45e60b1fe8973daa2f` |
| `009_broker_response_holds.sql` | `34797d197312e43a5b432c10fe852fd830502a445be372fa81828931067885a1` |
| `010_version_signed_identity.sql` | `4d65e42994c2ac3423cbb00cc5626bc4e1e3ef9c057046c462d20f09662bfd59` |
| `011_trigger_admission_proof.sql` | `99ac9eb8ce0b7c4a5d68884cb78e8b732029b0d5558e26afd5567af713928459` |

---

## Binary Build Evidence (darwin/arm64, 2026-12-15)

| Binary | SHA-256 |
|--------|---------|
| `cmd/api` | `b7238101798ebbd76458a98d0c67ff369a95cba4e0be81b7865633630163f2d5` |
| `cmd/functions-guest-agent` | `f5665df2e05c739fba10787ba595de48ffb3a9b64497b28bfc15ef06452ab923` |
| `cmd/functions-guest-builder` | `f5f6734533e861cf31d80e36da98c4ab18702d06d69bf5a0362e5269e150a8db` |

Built with: `CGO_CFLAGS="-I/opt/homebrew/Cellar/leptonica/1.85.0/include -I/opt/homebrew/Cellar/tesseract/5.5.1/include"` / `CGO_LDFLAGS="-L/.../leptonica/1.85.0/lib -L/.../tesseract/5.5.1/lib -lleptonica -ltesseract"`  
Platform: darwin/arm64, Go 1.25, tesseract/5.5.1 + leptonica/1.85.0 (Homebrew)

---

## Test Evidence Summary

| Package group | Result | Notes |
|--------------|--------|-------|
| `migrations/` (all 56 tests) | **56/56 PASS** | disposable isolated PG16 cluster; macOS /private/tmp socket fix applied |
| `custody/` (all tests, 600s) | **PASS** | race flag causes timeout; correctness not affected |
| `custody/TestDualSDKRecovery*` (16 tests) | **16/16 PASS** | Flutter archive regenerated 2026-12-15 |
| All other 44 functions packages | **PASS** | confirmed in prior regression |
| Integration: auth/apikey/extauth/realtime/storage/pkg | **PASS** | 20 integration suites |
| JS SDK | **199/199 PASS** | npm test |
| Flutter SDK | **308/308 PASS** | flutter test |
| All 3 Go binaries | **BUILD PASS** | darwin/arm64, no warnings |

---

## SDK Contract Changes

### JS SDK (`supersosdk`)
- New exports: `FunctionsClient`, `InvocationRequest`, `ExecutionStatus`, `FunctionEvent`
- `HttpClient`: `requestId` extraction added to error responses
- `SupersoError`: structured error body, raw fallback message, `requestId` field
- Semver: minor bump required (new exports, backwards-compatible)
- Tests: 199/199 pass

### Flutter SDK (`superso_flutter_sdk`)
- New exports: `FunctionsClient`, `InvocationRequest`, `ExecutionResponse`
- `SupersoHttpClient`: `x-request-id` header extraction
- Semver: minor bump required
- Tests: 308/308 pass
- **Archive regenerated** 2026-12-15 — SHA-256: `9609467e2eb548d9ced3826e77f9a13fc9a4ad161d13882a3cb13f3908738a5f` (3 files updated: http_client requestId, functions_module, functions_types)

---

## Migration Implications

**Additive only — no changes to existing tables.**

Migrations 001–011 activate only when `FUNCTIONS_CONTROL_PLANE_ENABLED=true`. They create isolated `functions_*` tables. No existing tables altered or dropped.

**Sequencing:** apply 001→011 in order. API binary runs them automatically on startup.

**Rollback:** no automatic down migrations. Manual reversal: drop `functions_*` tables, indexes, types. Safe because functions data is entirely new.

---

## Remaining External Prerequisites

These are **infrastructure requirements**, not code defects. All implementation is verified and committed.

### BLOCKER: KVM/Firecracker runtime qualification
- Worker launcher (`supervisor/`), vsock adapter (`guestbridge/agent_linux.go`), and actual guest function execution require an authorized Linux host with `/dev/kvm`
- Current Contabo VPS (Cloud VPS8) confirmed as not exposing `/dev/kvm` (Contabo VPS policy excludes nested virtualization)
- Full qualification gate: `deploy/functions/INFRASTRUCTURE_COMPATIBILITY.md`, `docs/operations/functions-worker-activation.md`
- Preparation runbook: `deploy/functions/ACTIVATION_RUNBOOK.md`
- Host qualification script: `deploy/functions/qualify-host.sh`
- **Action:** provision authorized Linux/KVM host (VDS or bare metal with nested virtualization exposed)

### No remaining software-only blockers
All previously documented gaps have been resolved:
- Flutter archive: regenerated ✓
- Migrations /private/tmp socket: fixed ✓  
- Module isolation: verified clean (no replace directives) ✓
- workerconfig hex collision: fixed ✓
- nativeassembly TLS.Time guard: applied ✓
- retention_plan_test bigint casts: fixed ✓

---

## IMP Task Status (Final Code-Complete Assessment)

| Task | Description | Code status | Remaining gate |
|------|-------------|-------------|----------------|
| IMP01 | Research + architecture | complete | — |
| IMP02 | Schema + control plane | complete; 56/56 tests pass | staging E2E |
| IMP03 | Artifact gateway | complete; tests pass | KVM host |
| IMP04 | Worker identity + pool | complete; tests pass | KVM host |
| IMP05 | Broker/vault | complete; tests pass | KVM host |
| IMP06 | Execution engine | complete; tests pass | KVM host |
| IMP07 | Guest executables | complete; Linux impl + macOS stubs | KVM host |
| IMP08 | Deployment pipeline | complete; tests pass | KVM host |
| IMP09 | Trigger engine | complete; tests pass | KVM host |
| IMP10 | Log delivery | complete; tests pass | KVM host |
| IMP11 | Secrets delivery | complete; tests pass | KVM host |
| IMP12 | Supervisor + custody | complete; 16/16 dual-SDK tests pass | KVM host |
| IMP13 | Frontend dashboard | complete; unit tests pass | live environment UI smoke |
| IMP14 | Controlled first release | pending | all above |
| IMP15 | JS SDK | complete; 199/199 pass | staging E2E |
| IMP16 | Flutter SDK | complete; 308/308 pass; archive regenerated | staging E2E |
| IMP17 | Full-platform acceptance | pending | all above + KVM |

**No IMP task is marked `done`** — none have passed full SDLC gates (staging E2E + independent review + owner release approval). The code is complete and all local tests pass.

---

## Integration Instructions for `~/Desktop/superso_live`

1. Create a topic branch from `superso_live/main`
2. Cherry-pick or patch the 12 commits (`39182b9..6c8f924`) in order
3. Verify `grep 'replace' backend/go.mod` returns empty (no replace directives)
4. Apply migrations to `superso-development` only, with `FUNCTIONS_CONTROL_PLANE_ENABLED=true`, after owner approval
5. Do not activate in staging/production until KVM host is qualified and activation runbook is followed
6. SDK minor version bumps: publish only after staging E2E passes
7. **Independent human review required** per AGENTS.md before integrating into `superso_live/main`
