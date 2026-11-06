# Media Engine — Continuation Checkpoint

Resume point for the Fable 5 master task. Update after every step.

## Outstanding from previous report (2026-10-12 first pass)

1. Admin Vite build "Bus error" — **FIXED — VERIFIED** (see below).
2. Flutter `dart analyze` / `flutter test` — in progress.
3. Browser / WebRTC automation — in progress.
4. Docs at required `src/media/` paths — pending.
5. Stale `docs/MEDIA_ENGINE_CURRENT_STATE.pdf` — pending.
6. Independent final review — pending.

## Log

- Vite: root cause = corrupted native binaries in `frontend/node_modules` from an interrupted install (stale `.nanoid-SAqBfevg/` temp dir present). `rolldown-binding.linux-arm64-gnu.node` was 12,419,991 bytes (registry: 18,142,344; `file` reports "missing section headers at 18142280"); `lightningcss.linux-arm64-gnu.node` 6,568,080 bytes (differs from registry). Loading the binding alone reproduced SIGBUS (exit 135). Clean `npm ci` in `/tmp/fe` → build OK. Replaced the two files in place with the verified registry copies (`cmp` identical) → `npm run build` OK in the project (`✓ built`, 222 modules, `dist/index.html` + JS/CSS assets).
- Flutter: toolchain unobtainable in the sandbox (network probe: storage.googleapis.com, dl.google.com, pub.dev, flutter-io.cn mirrors, release-assets.githubusercontent.com, conda all blocked; no npm/PyPI redistribution). The owner's Mac has Flutter 3.38.9 / Dart 3.10.8 (`/Users/abdullahi/flutter/bin/flutter`). Ran `flutter_media_verify.command` (repo root) via Finder → log `superso_flutter_sdk/.verify_logs/flutter_verify.log`.
  - Run 1: pub get OK; `dart analyze lib test` exit 0 (0 errors, 0 warnings, 81 infos); `flutter test` 191 pass / 4 fail — all 4 outside Media (3 auth tests: `Superso(httpClient:)` built a second config so `setAccessToken` never reached the injected client; 1 payment: `ValidationError` hard-coded status 400 so 422 → `GatewayNotConfiguredError` mapping was unreachable). Files dated 2026-08-01..03, pre-date the Media work.
  - Fixed: `Superso` uses the injected client's config; `ValidationError` carries the real status (400/422) in Dart and TS (`errorFromResponse` passes it). JS SDK re-run 135/135.
  - Run 2: `flutter test` → `+195: All tests passed!` (exit 0). `flutter analyze` exits 1 only because infos are fatal by default; `publish --dry-run` exit 65 only for "4 checked-in files are modified in git" (uncommitted work).
- Browser automation: Playwright/Puppeteer browser downloads blocked (`cdn.playwright.dev` → 403 "blocked by network allowlist"). Used `@roamhq/wrtc` 0.10.0 (libwebrtc, Chrome's WebRTC engine, from npm) in Node 22 with synthetic audio/video sources, driving the real Web SDK (CommonJS build of `src/`) against the in-process backend: `supersosdk/tests/interop/webrtc-interop.cjs`, launched by Go test `TestWebSDKInterop` (`backend/.../media/tests/js_interop_test.go`, skipped unless MEDIA_JS_INTEROP_SDK / MEDIA_JS_INTEROP_WRTC are set). Result: 40/40 checks; full media suite + interop pass, also under `-race`.
  - Defects found by interop and fixed:
    1. Web SDK `MediaConnection.connect()` hung forever when the handshake was refused on runtimes that fire `error` without `close` (Node 22 WebSocket on HTTP 403) — also stalled reconnect attempts. Fixed in `src/media/connection.ts` (finalise on error-before-open; ignore a late close). Tests: 2 new unit tests (JS 137/137) + interop "connect() rejects (no hang)".
    2. Refused signalling handshakes were not logged server-side → `api/signaling.go` logs `media: signaling refused` (INFO) with code/reason/project/session/role.
  - Behaviour confirmed (not a defect): a real browser may reuse the subscriber transceiver on screen-share restart, so receiver track ids do not match publisher track ids — identity must come from `parseRemoteStreamId(streams[0].id)` (it does; check passes).
  - Packaging finding: `dist/` is a bundler-only ESM build (`moduleResolution: Bundler`, extensionless imports) — `require('supersosdk')` / Node ESM import fail (`ERR_UNSUPPORTED_DIR_IMPORT`); same in the published 0.4.0 tarball. Vite consumption of the packed 0.5.0 tarball verified OK. `package.json` `"module"` pointed at non-existent `dist/index.mjs` → fixed to `dist/index.js`.
- Docs: canonical `src/media/MEDIA_ENGINE_CURRENT_STATE.md` + `src/media/MEDIA_FEATURE_MATRIX.md`; `docs/` copies replaced by pointers; `docs/MEDIA_ENGINE_CURRENT_STATE.pdf` regenerated from the canonical Markdown (pandoc → LibreOffice, 8 pages). Changelogs updated (0.5.0 Fixed + Migration).
- Independent review (agent a93398f3055d8ae41): 0 blocker/high, 2 medium, 5 low. Resolution:
  - M1 supersede kills second tab/device / separate screen-share PC → documented as contract (one publisher + one subscriber PC per participant; screen share on the same publisher PC; second device takes over) in both SDK docstrings and CURRENT_STATE; multi-PC publishing listed as future extension.
  - M2 Go lifecycle test claimed more than it asserted → now asserts flag off + track `ended_at` + `screen_share_stopped` after stop; comment corrected (same-PC restart with uninterrupted cam/mic is covered by the libwebrtc interop).
  - L3 vacuous checks → participant_reconnected now waits for Alice's own event; JS reconnect test asserts exactly one new socket and that a late close after error does not schedule a second.
  - L4 supersede now uses idempotent `Conn.Close` (closeOnce).
  - L5 late `track_info` → SDK docs now require `track_info` BEFORE the offer (msid fixed at receive time).
  - L6 late TrackEnded from a superseded conn could clear a flag → `sourceChanged(…, false)` skips clearing while `CountLiveTracks` > 0 (new repository method). E2E asserts the invariant; the reverse ordering is not deterministically reproducible on loopback (verified: the test also passes with the guard disabled, so the guard is covered by review, not by a failing-first test).
  - L7 log amplification → INVALID_MESSAGE / UNKNOWN_TYPE error frames log at DEBUG.
  - Minor: enrichMany now logs users missing from a batch.
- Re-ran after fixes: go build/vet OK; media+realtime tests OK incl. interop (40 checks) and `-race`; JS 137/137.
- Final report written (`docs/internal/MEDIA_ENGINE_FABLE5_FINAL_REPORT.md`). Remaining: physical browser/device session (BLOCKED — ENVIRONMENT, handoff in report) and one confirmatory re-run of `flutter_media_verify.command` (only doc comments changed in `media_signaling.dart` after the last Mac run).

## Acceptance-kit pass (2026-10-12)

- Built `acceptance/media/`: `run_acceptance.command` (entry point), `preflight.sh`, `run_automated.sh` (`--with-interop`, `--only go|websdk|frontend|docs|flutter`), `start.sh`/`stop.sh`, `setup_flutter_participant.sh`, `verify_flutter.command`, `web-participant/` (real supersosdk source + browser WebRTC), `flutter_participant/` (real superso_flutter_sdk + flutter_webrtc, macOS), `README.md`, `CHECKLIST.md`, `.gitignore`.
- Verified in sandbox: preflight exit 0; start.sh → backend `/health` ok on fresh DB (58 migrations), admin :5173 and participant :5174 served (main.ts transformed with supersosdk); stop.sh frees all ports; `run_automated.sh` sections websdk/frontend/docs PASS (JS 137/137, generators 0 gaps, no drift) and go+interop PASS (49 tests, 0 failures, 40 interop checks, `-race` clean).
- Verified on the owner's Mac via `verify_flutter.command`: run 1 found 20 analyzer issues in the new Flutter participant (wrong module for `updateMediaState`/`leave` — they are on `media.sessions`; template widget test from `flutter create`). Fixed; run 2: SDK analyze clean, `flutter test` 195/195, participant analyze "No issues found!", participant widget test +1, `flutter build macos --debug` ✓ Built. Publish dry-run: only the uncommitted-files warning.
- Finding: `frontend/node_modules` is Linux-only (installed from the sandbox) → preflight detects and prints `(cd frontend && npm ci)`; `run_acceptance.command` offers to run it.
- Docs: CURRENT_STATE §31/§33/§35, matrix dispositions, PDF regenerated; final report rewritten with A/B/C/D statuses.
- Status: A Implementation COMPLETED — VERIFIED · B Automated verification COMPLETED — VERIFIED · C Physical acceptance PENDING (owner) · D Publication NOT PUBLISHED.

## Physical acceptance Run 1 follow-up (2026-10-12)

- Run 1 defect: browser `microphone/camera toggle: NETWORK_ERROR Load failed`.
  - Evidence: `.run/backend.log` contains no browser `PATCH …/media-state`; the only 2 came from the Flutter participant.
  - Root cause: the CORS `AllowHeaders` did not include `X-Media-Participant-Token`, so the preflight failed and `fetch` rejected with a TypeError.
  - Also affected in the browser: leave, waiting-room status, permission requests, speaker queue, telemetry.
  - Fix: `backend/cmd/api/cors.go`. Regression tests: `cors_test.go`, which failed before the fix, plus a scan of the SDK sources for `X-…` headers.
- Control coordination, the same policy in Web and Flutter: `MediaControl` (`web-participant/media-controls.ts`, `flutter_participant/lib/media_control.dart`).
- SDK `HttpClient` network-error message now names the request. Tests: JS 138/138, participant 11/11, Dart 7 + widget test.
- Server: `TestMediaStateControls`.
- Speaking events: genuine transitions (700 ms window, 300 ms hysteresis); no change made.
- Deliverables: `acceptance/media/PHYSICAL_ACCEPTANCE_COMPLETION_REPORT.md` and `FINAL_ACCEPTANCE_AUDIT.md`. `CHECKLIST.md` was rewritten. Run 1 result: 3 PASS, 1 FAIL (fixed), 17 NOT RUN.
- Open:
  - owner Run 2;
  - confirm the `backend/.env` Neon DB is non-production, and rotate its credential if it was ever committed.
- Publication: NOT AUTHORIZED.

## Run 2 follow-up: host moderation + unified media-state lifecycle (2026-10-12 p.m.)

- **Run 2 (owner report).** Working: join, video, self mic and camera, roster, `(saving…)`. FAIL: host unmute did not restore the participant's microphone.
- **Root cause, in the participant apps (Web + Flutter):** the microphone control mirrored `microphone_enabled`. The server's `mute` sets that field false; `unmute` only clears `is_muted` and by design never re-enables a microphone. The participant therefore stayed silent after an unmute.
  - Evidence: `acceptance/media/evidence/run2/backend.log` (unmute at 16:16:19, no participant PATCH until 16:16:46) and `repro-host-unmute-previous-control.txt`.
- **Fix: one lifecycle for every media-state control** (`media-controls.ts` `MediaControl` / `ScreenShare` / `SerialTask` / `ServerConfirmation`; Dart `MediaControl`):
  - The participant's preference is kept separate from the server restriction (`blocked`).
  - ON takes effect only after the server confirms it; OFF is immediate.
  - When the restriction is lifted, the participant's own preference is re-asserted by its own PATCH.
  - Host mute is a single toggle with `muting…`/`unmuting…`.
  - Screen share shows `Starting…`/`Stopping…` until the server reports `screen_share_active`. The browser's native stop is handled. Denial, cancel, leave, publisher change and abort all clean up.
  - Authoritative reads are serialized and triggered by events.
  - Removed or left roster rows cannot be live-moderated.
  - No backend, SDK, endpoint or event changes.
- **Tests:** Go `TestHostMuteUnmuteContract` (new); TS 35 (was 11); Dart 16 + widget (was 7 + 1).
- **Runs:**
  - Go 51 PASS plus 40 interop checks; `-race` clean (`race-20261012-pass2.txt`).
  - JS 138/138; participant 35/35; matrices with no drift.
  - Flutter on the Mac: SDK 195/195, participant 17/17, built (`flutter-20261012-173809.log`).
- **Self-inflicted, fixed:** an edit dropped the execute bit on `run_automated.sh` (Mac exit 126); restored and re-run.
- **Status:** physical Run 3 pending (R1–R13 + #4–#21); DB credential open; publication NOT AUTHORIZED.

## Run 3 follow-up: screen-share SDP, unified pending lifecycle, contract verification (2026-10-12 evening)

- **Run 3 (owner report):** join, A/V, self mic/cam, host mute and leave/rejoin worked. The `POST …/unmute` is not in the log. Screen-share stop failed with `Incompatible send direction`, and restart was unreliable.
- **Root cause, SFU:** Pion v3 answers `recvonly` to a `recvonly` re-offer after `removeTrack`, violating RFC 3264. libwebrtc rejects it, and every later renegotiation fails.
  - **Fix:** `engine/sdpdir.go` sends the RFC-conformant answer (`inactive`).
  - **Reproduced** by the new e2e test, the engine unit test and the interop answer audit (`.run/repro-screenshare-*.txt`).
- **Pending lifecycle:**
  - Admin console: `actionRunner.ts` / `useMediaAction.ts`. Fixed missing pending states, duplicate submits, discarded unsaved edits, out-of-order reads, and controls that looked active but would be refused.
  - SDKs: `controls.ts` / `media_state_control.dart`, moved from the participant apps. Also fixed a stuck pending state when `send()` throws synchronously.
- **Contract verification:** new `schema_parity.py` (request/response fields of 3 clients vs the Go DTOs). No mismatch found.
- **Runs:**
  - Go: 54 tests pass plus 59 interop checks; `-race` clean.
  - Web SDK 175/175; Admin console 7/7; docs: no drift.
  - Flutter (Mac): 225/225, participant 1/1, macOS build.
- **Status:**
  - Physical Run 4 pending (S1–S10, R1–R7, #8, #10–#21).
  - Database credential open.
  - Publication NOT AUTHORIZED.
