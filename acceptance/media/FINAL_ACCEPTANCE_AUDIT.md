# Media Engine — Final Acceptance Audit (2026-10-12, after Run 3)

This audit covers SDK 0.5.0. Both `supersosdk` 0.5.0 and `superso_flutter_sdk` 0.5.0 are local source only. Published versions remain 0.4.0 on npm and pub.dev. **Nothing was published, tagged, released or deployed.**

Companion documents:
- `PHYSICAL_ACCEPTANCE_COMPLETION_REPORT.md`: §3 the CORS fix, §16 the host-unmute fix, §17 the screen-share SDP fix, the pending lifecycle and contract verification.
- `CHECKLIST.md`: the 21 scenarios, Runs 1–3, and the S1–S10 / R1–R7 steps for Run 4.
- `docs/internal/MEDIA_CONTROL_INVENTORY.md`: every Admin and SDK control mapped to its route, payload and confirmation.

Status values:
- **PASS**: proven by the cited evidence.
- **FAIL**
- **BLOCKED**: needs a named human or external action.
- **NOT TESTED**

An automated pass is never counted as a physical pass.

## Gates

| # | Gate | State | Evidence | Still required |
|---|---|---|---|---|
| 1 | Root causes reproduced, fixed, regression-tested | **PASS** (engineering) | CORS (§3), host unmute (§16), screen-share SDP (§17). Each regression test failed before its fix (`.run/repro-*.txt`, `evidence/run2`, `evidence/run3`). | Physical re-test of screen share (S1–S10) and host unmute (R2) |
| 2 | Rapid interaction / pending lifecycle | Automated **PASS** · physical **NOT TESTED** | One lifecycle in each runtime:<br>• Admin: `actionRunner.ts`, 7 tests<br>• Web SDK: `controls.ts`, 37 tests<br>• Flutter SDK: `media_state_control.dart`, 30 tests<br>Also server bursts (`TestMediaStateControls`, `TestHostMuteUnmuteContract`) and screen share with rapid clicks giving one picker and no duplicate capture. | R3, R5–R7, S7 |
| 3 | Network recovery; terminal states do not revive | Automated **PASS** · device interruption **NOT TESTED** | As before. New: a renegotiation refused with `SDP_ERROR` now settles the pending operation. | Wi-Fi off/on check |
| 4 | Identity and cleanup (screen-share cycles, leave/rejoin, replacement) | Automated **PASS** · physical: leave/rejoin **PASS** (Run 3); the rest **NOT TESTED** | `TestWebRTCScreenShareStopStartCycles`: 3 cycles; no stale tile; camera/mic continue; one start and one stop event per cycle. Interop: 3 cycles, exactly one live screen track. | S1–S10, #10, #14, #19 |
| 5 | Automated verification | **PASS** | Go, interop and race in the sandbox with a disposable embedded PostgreSQL. Web SDK 175/175; frontend build and 7/7; docs and parity (incl. new schema parity); Flutter on the Mac 225/225 + participant. Details in the table below. On the owner's Mac the database-backed Go suites stay **SKIPPED** until `MEDIA_TEST_DATABASE_URL` is set. | — |
| 6 | Physical acceptance | **BLOCKED (owner, Run 4)** | Run 3: #1, #2, #3, #5, #9 PASS; host mute PASS; #6 and #7 FAIL (now fixed); host unmute not in the log; the others NOT TESTED. | Run 4 |
| 7 | Security | **BLOCKED (owner)** | No authorization weakened. The admin-only routes (archive, purge, audit, dashboard SSE) are not exposed through either SDK. The SFU change alters only answer directions. **Open:** the remote database credential in `backend/.env`. | Confirm non-production; rotate if it was ever committed |
| 8 | Documentation and contract consistency | **PASS** | Matrices 111 rows / 0 gaps / 77 events / no drift. Route parity (JS 105 cases, Dart 105/106, Admin 54 calls). **Schema parity: no client sends or reads a field the backend lacks.** Inventory, checklist, README, CURRENT_STATE (+ regenerated PDF) and both CHANGELOGs updated. | — |
| 9 | SDK publication | **NOT AUTHORIZED** | Gates 6 and 7 are open. Only dry runs were performed. | Release-owner approval |

## Automated results

| Suite | Result | Artifact |
|---|---|---|
| Go build / vet / gofmt / CORS / integration / WebRTC e2e / Web SDK interop (disposable DB) | PASS: 54 tests, 0 failures; 59 interop checks; 216 routes | `.run/automated-20261012-205353.txt` + `.log` |
| Go `-race` | PASS, EXIT=0 | `.run/race-20261012-pass3.txt` |
| Web SDK / Admin frontend / participant / docs + parity | PASS: 175/175; 7/7; schema parity OK; no drift | `.run/automated-20261012-210422.txt` |
| Flutter SDK + participant (owner's Mac) | PASS: 225/225; analyze clean for new files; 1/1; macOS build | `.run/automated-20261012-210518.txt`, `.run/flutter-20261012-210518.log` |

## Decision

| | Status |
|---|---|
| Physical acceptance | NOT COMPLETE |
| Automated verification | PASS |
| Publication | NOT AUTHORIZED |

Blockers:
1. Run 4 (S1–S10, R1–R7, #8, #10–#21).
2. The database credential confirmation.
3. A device network-interruption test.
