# Media Physical Acceptance — Completion Report

Date: 2026-10-12. Scope: the first owner-run physical acceptance session (Run 1) and the fixes that followed. Companion files:
- `CHECKLIST.md`: the 21 scenarios, with Run 1 results and Run 2 columns.
- `FINAL_ACCEPTANCE_AUDIT.md`: gate-by-gate status.

Legend: **[FACT]** is backed by a file, log line or executed test. **[HYPOTHESIS]** is not yet proven. **[OPEN]** is an unresolved question.

## 1. Executive summary

- The repeated browser errors `microphone toggle: NETWORK_ERROR Load failed` and `camera toggle: NETWORK_ERROR Load failed` were not network failures.
  - **[FACT]** The backend's CORS policy did not allow the `X-Media-Participant-Token` request header.
  - The browser SDK sends that header on every participant self-service call, so the browser failed each call's CORS preflight and the request never reached the backend.
- Fixed in `backend/cmd/api/cors.go`. Two regression tests failed before the fix and pass after it.
- **[FACT]** The browser participant now coordinates camera and microphone controls safely: one request in flight, last intent wins, revert to the server value on failure. The Flutter participant has the same policy. Both have unit tests (11 TypeScript, 7 Dart). A new Go integration test covers rapid, concurrent and force-muted media-state changes against the real server.
- The SDK's `NetworkError` now names the failing request.
- Automated verification is green, including the Go integration, WebRTC e2e and Web SDK interop suites that Run 1 skipped. They ran here against a disposable embedded PostgreSQL.
- **Physical acceptance is not complete.** Run 1 gives 3 PASS, 1 FAIL (the defect above, now fixed) and 17 NOT RUN.
- **Update (Run 2, same day):** the CORS fix was confirmed physically (owner report). Run 2 found that **host unmute did not restore the participant's microphone**. That defect, a unified media-state lifecycle (self mic and camera, host moderation, screen share) and the roster's disconnected-row controls are covered in **§16**. Run 3 on that build is required.
- **SDK publication is not authorized.**

## 2. Original observed failures (Run 1)

From the owner's report, screenshots and event JSON (the screenshots and JSON are not in this repository), plus `.run/backend.log` from that run:

- Browser: repeated `microphone toggle: NETWORK_ERROR Load failed` and `camera toggle: NETWORK_ERROR Load failed`.
- Working: session create and start; a second participant ("omo") joined; names were shown; local capture worked; the publisher connected; remote tracks arrived; Flutter joined and showed host video; Flutter received the browser screen share as a separate tile; session end reached Flutter; a later join gave `MEDIA_SESSION_ENDED`.
- Run 1's automated run skipped the Go integration, WebRTC e2e and interop tests (`MEDIA_TEST_DATABASE_URL` unset).

## 3. Root cause of the camera/mic `NETWORK_ERROR`

Path traced: UI click → `media.participants.updateMediaState()` → `HttpClient.send()` → `fetch(PATCH /v1/media/sessions/:sid/participants/:pid/media-state)` with headers `Content-Type`, `x-api-key`, `Authorization` and **`X-Media-Participant-Token`**. The last one is added by `ParticipantTokenStore.headers()` on every self-service call.

**[FACT] The request never reached the backend.**
- `.run/backend.log` from Run 1 contains exactly **two** `PATCH …/media-state` requests in the whole session.
- Both are for participant `c16d2d74…`, whose signalling order (publisher, then subscriber 3 s later) is the Flutter participant's. The browser page opens the subscriber first.
- No browser-originated `media-state` request appears at all.
- The same log shows the browsers' GET polling (`…/participants` ×431, `…/waiting-room/queue` ×255) arriving normally, so the network itself was up.

**[FACT] The browser blocked the request.**
- `backend/cmd/api/main.go` configured CORS with `AllowHeaders: Origin,Content-Type,Accept,Authorization,x-api-key,X-App-Version,X-SDK-Version,X-Device-Model,X-Platform`, which does not include `X-Media-Participant-Token`.
- A cross-origin request from the participant page (`:5174` → `:8080`) carrying that header needs a preflight. The preflight response did not allow the header, so the browser refused to send the real request.
- `fetch()` then rejects with a `TypeError` whose message is `Load failed` in Safari (`Failed to fetch` in Chrome).
- `HttpClient` maps any fetch rejection to `NetworkError` (`code: NETWORK_ERROR`), which is how it surfaced.
- The Flutter client is native (no CORS), which is why its two PATCHes succeeded.

**[FACT] Reproduced by a failing test before the fix.**
- `TestCORSPreflightAllowsEverySDKHeader` sends the browser's preflight (`Origin: http://localhost:5174`, `Access-Control-Request-Headers` including `X-Media-Participant-Token`) for `PATCH …/media-state`, `POST …/leave`, `POST …/request-camera` and `DELETE …/speaker-queue/:id`.
- On the old config it **FAILED** with "preflight does not allow request header "X-Media-Participant-Token"" for all four.

**Answers to §4.1:**

| Question | Answer |
|---|---|
| Which request | `PATCH …/media-state` |
| SDK method | `participants.updateMediaState` |
| Reached backend? | No |
| HTTP response? | None for the real request; the browser stopped at the preflight |
| Auth, lookup or validation failure? | None reached |
| Error type | Browser policy block surfaced as a transport error (`NETWORK_ERROR`), not a real transport failure |
| Local media changed before confirmation? | Yes: the old page toggled `track.enabled` first, then reverted on error |
| Client/server divergence? | The server value never changed. The old page reverted the local track, but each click flipped state again, so the button could disagree with the roster. |

**Other calls hit by the same root cause** (all send the participant token from the browser):
- `participants.leave`
- `waitingRoom.status` (the waiting-room poll)
- permission requests
- the speaker queue
- `telemetry.push`

So Run 1's browser leave/rejoin and waiting-room scenarios would also have failed. They are NOT RUN in the checklist and must be exercised in Run 2.

## 4. The fix, at source level

1. **`backend/cmd/api/cors.go` (new).**
   - `corsConfig()` holds the API's CORS policy, which was previously inline in `main.go`.
   - `AllowHeaders` now includes `mediaAPI.ParticipantTokenHeader` (`X-Media-Participant-Token`), referenced as a constant so it cannot drift.
   - Origins and methods are unchanged; no permission was loosened.
   - `main.go` now calls `app.Use(cors.New(corsConfig()))`.
2. **`supersosdk/src/client/HttpClient.ts`.** A fetch rejection becomes `NetworkError("<METHOD> <path> failed before a response was received: <reason>")`. The error code is unchanged. The path has ids only; credentials travel in headers and are not logged.
3. **Browser participant controls**
   - **`acceptance/media/web-participant/media-controls.ts` (new)**, used by `main.ts`. Policy: the local track follows the click; at most one server request in flight per control; clicks during a request coalesce, last intent wins; the response is the confirmed state; a server-held different value (for example force-muted) is adopted; on failure the local track reverts to the confirmed value and the error is logged; no automatic retry; `dispose()` on leave or session end. No sleeps or timers.
   - Roster polling reconciles via `adopt(value, generation)`, which ignores reads issued before the last request settled, so a slow poll cannot undo a fresh click.
   - Leave and session end now stop the local tracks, releasing the camera and microphone.
4. **Flutter participant controls**
   - **`acceptance/media/flutter_participant/lib/media_control.dart` (new)** has the same policy, used by `main.dart`.
   - The Flutter app also gained a Camera on/off button.
5. **`acceptance/media/preflight.sh`** warns when `DATABASE_URL` points at a remote host. Run 1 used a remote Neon database.
6. **`acceptance/media/run_automated.sh`** now runs `go test ./cmd/api` and the participant control unit tests.

## 5. Network recovery and media lifecycle

These are existing behaviours, re-verified rather than changed:
- The signalling client reconnects with bounded exponential backoff. `MEDIA_KICKED`, `MEDIA_BANNED`, `MEDIA_SESSION_ENDED`, `MEDIA_LEFT` and `MEDIA_SUPERSEDED` are terminal (`mediaReconnectDecision`, JS unit tests). Attempts stop at `maxReconnectAttempts`.
- A refused handshake rejects `connect()`, and a refused reconnect keeps backing off.
- The server keeps a participant `joined` for `LeaveGrace` across a drop, so there is no duplicate row (Pion e2e).
- A newer connection supersedes the old one, with no loop (e2e + interop).
- The browser page rebuilds its PeerConnection on `reconnected`.
- REST control calls made while offline fail with `NETWORK_ERROR` and the control reverts to the server value (unit test). The next click works.

**[OPEN]** A real network interruption (Wi-Fi off/on) during audio, screen share and toggles has not been run on devices. It is in the checklist's Run 2 extra checks.

## 6. Identity / rejoin

No changes. Existing evidence: same participant id on rejoin, one roster row, display name kept, supersede without duplicates (`TestWebRTCIdentityTravelsWithMedia`, `TestWebRTCReconnectSupersedesStaleConnection`, interop). The new `TestMediaStateControls` also asserts that a 40-request concurrent burst leaves exactly one participant row.

## 7. Screen-sharing lifecycle

No changes. Start, stop (button and native), restart and cleanup are covered by the Pion e2e and libwebrtc interop tests. Run 1 confirmed physically only that the share was delivered to Flutter. Flutter screen *publishing* is not claimed: the Flutter participant publishes camera and microphone only.

## 8. Backend authorization and state findings

- **[FACT]** `media-state` requires the participant's proof. Without the token, the request is refused (`TestMediaStateControls`).
- **[FACT]** A force-muted participant cannot unmute itself (`403 MEDIA_FORBIDDEN`), while the camera stays under the participant's control.
- **[FACT]** Concurrent media-state writes do not corrupt state; the last committed write wins (`TestMediaStateControls`).
- **[FACT]** Repeated `participant_speaking_changed` events are genuine transitions, not duplicates. The SFU emits only when `want != speaking` (talking ≈ audio-level packets within 700 ms), with a 300 ms minimum between changes (`engine/room.go` pump). No deduplication was added.
- **[HYPOTHESIS]** Each emission runs in its own goroutine (`go …SpeakingChanged`), so two transitions closer than the DB round trip could be published out of order. The 300 ms spacing makes this unlikely. Not observed; recorded for follow-up, not changed.
- Unrelated noise in Run 1's log: `failed to update api key last_used_at … context deadline exceeded` and `schedule: … neon.tech … no such host`. These are remote-database latency and connectivity issues outside Media.

## 9. Files changed (this pass)

| File | Why |
|---|---|
| `backend/cmd/api/cors.go` (new), `backend/cmd/api/main.go` | Root-cause fix (CORS allow-list) |
| `backend/cmd/api/cors_test.go` (new) | Regression: preflight for 4 self-service routes, plus a scan of every `X-…` header in both SDK sources against the allow-list |
| `backend/internal/modules/media/tests/media_controls_test.go` (new) | Server-side rapid, concurrent, independent and force-mute control behaviour |
| `supersosdk/src/client/HttpClient.ts`, `supersosdk/tests/media-signaling.test.ts`, `supersosdk/CHANGELOG.md` | Diagnosable `NETWORK_ERROR` and its regression test |
| `acceptance/media/web-participant/{media-controls.ts, media-controls.test.ts, tsconfig.test.json, main.ts}` | Control coordination and tests |
| `acceptance/media/flutter_participant/{lib/media_control.dart, lib/main.dart, test/media_control_test.dart, test/widget_test.dart}` | Flutter twin, Camera button, tests |
| `acceptance/media/{preflight.sh, run_automated.sh, README.md, CHECKLIST.md}` | Remote-DB warning, new test steps, Run 2 instructions, honest checklist |
| `docs/internal/media-api-matrix.md` | Regenerated; it now lists the new Go test against `media-state` |

## 10. Tests added

- **Go**
  - `TestCORSPreflightAllowsEverySDKHeader` (failed before the fix)
  - `TestCORSAllowsEveryCustomHeaderInTheSDKSources`
  - `TestMediaStateControls`
- **TypeScript (SDK):** "updateMediaState: a fetch rejection is a typed NETWORK_ERROR naming the request (no false success)"
- **TypeScript (participant):** 11 `MediaControl` tests:
  - single toggle
  - rapid ON→OFF→ON→OFF, ON→OFF→ON, and 20 clicks
  - failure and revert, and click during failure
  - server-held value
  - adopt, and stale adopt
  - dispose
  - `set()` to the held value; this exposed a stuck-pending bug in the first draft, fixed before handoff
- **Dart (participant):** 7 `MediaControl` tests, mirroring the TypeScript ones, plus the widget test updated for the Camera button.

## 11. Exact commands run

Sandbox (Linux arm64, Go 1.27.1, Node 22.23, embedded PostgreSQL as the disposable `MEDIA_TEST_DATABASE_URL`; `DATABASE_URL` not used by the tests):

```
go test ./cmd/api -run TestCORS          → FAIL before fix (4 routes refuse X-Media-Participant-Token), PASS after
acceptance/media/run_automated.sh --only go --with-interop   (summary .run/automated-20261012-145801.txt)
   PASS go build · go vet · gofmt · go test ./cmd/api · CommonJS build · go test media+realtime: 50 PASS / 0 FAIL,
        "Web SDK interop: 40 checks passed", "216 media routes"
   (the -race step hit the shell timeout inside that script; re-run below)
runtests (embedded pg) ./internal/modules/media/... ./internal/modules/realtime/... ./cmd/api/... -p 1 -count=1 -race   (with interop env)
   ok media/engine · media/errors · media/service · media/tests (52.2 s) · realtime/engine · cmd/api — no data races
   (output of this run was not saved to a file; a confirmatory re-run without the interop env is saved:)
runtests (embedded pg) -race ./internal/modules/media/tests/... then cmd/api + remaining media/realtime packages   (.run/race-20261012.txt)
   ok media/tests (32.3 s) · cmd/api · media/engine · media/errors · media/service · realtime/engine — EXIT=0 both parts
acceptance/media/run_automated.sh --only websdk --only frontend --only docs   (.run/automated-20261012-150218.txt)
   PASS npm build · typecheck · npm test 138/138 · npm pack --dry-run · frontend build · participant tsc · vite build ·
        participant media-controls 11/11 · generators (111 rows / 0 gaps / 77 events / 0 unresolved)
   FAIL "generated docs/matrices: DRIFT" — expected: the matrix lists Go tests per route, and TestMediaStateControls is new.
        Re-run → PASS "no drift".
```

Owner's Mac (macOS arm64, Flutter 3.38.9 / Dart 3.10.8), via `acceptance/media/verify_flutter.command` (log `.run/flutter-20261012-150337.log`):

```
PASS flutter pub get / dart analyze / flutter test (SDK): +195 All tests passed
PASS flutter pub get / flutter analyze ("No issues found!") / flutter test (participant): +8 All tests passed
WARN flutter pub publish --dry-run — only "checked-in files are modified in git"
setup_flutter_participant.sh → flutter build macos --debug ✓ Built
```

## 12. Results summary

| Suite | Result |
|---|---|
| Go build / vet / gofmt (media + cmd/api) | PASS |
| Go unit + integration + WebRTC e2e (media/realtime) | PASS (50) |
| Web SDK ↔ backend interop (libwebrtc) | PASS (40 checks) |
| Go `-race` (media, realtime, cmd/api) | PASS (`.run/race-20261012.txt`; the earlier run that included interop also passed, but its output was not saved) |
| CORS regression (cmd/api) | PASS (FAIL before fix) |
| Web SDK build / typecheck / tests / pack | PASS (138/138) |
| Admin frontend build | PASS |
| Participant tsc / vite build / control tests | PASS (11/11) |
| Generated docs/matrices | PASS (after expected regeneration) |
| Flutter SDK analyze / tests | PASS (195/195) |
| Flutter participant analyze / tests / macOS build | PASS (8/8) |
| Physical acceptance | NOT COMPLETE — see §13 |

## 13. Physical acceptance results

Run 1 (pre-fix), from `CHECKLIST.md`:
- **PASS (owner report):** #1, #5, #15.
- **FAIL:** #3. Root cause fixed; re-test required.
- **NOT RUN:** 17 scenarios. #2, #4, #17 and #18 were only partly observed: tracks and events were seen, but audio was never confirmed as heard.

3 + 1 + 17 = 21. The `CHECKLIST.md` decision line, which earlier said 4 PASS, has been corrected to match its rows.

Evidence:
- `acceptance/media/.run/backend.log` (Run 1).
- The owner's screenshots and event JSON, which are **not** in the repository. Place them in `acceptance/media/evidence/run1/` if they should be referenced.

**Required Run 2 (owner):**
1. `acceptance/media/stop.sh`. The services from Run 1 are still running the pre-fix backend.
2. Optionally `export DATABASE_URL=<local dev db>`, and `export MEDIA_TEST_DATABASE_URL=<disposable db> ACCEPTANCE_INTEROP=1` so the full suite runs.
3. Double-click `run_acceptance.command`. It rebuilds the backend with the fix.
4. Do all 21 scenarios plus the "Extra checks for Run 2", recording what you **hear** for #2, #4, #17 and #18.
5. Save the evidence files in `acceptance/media/evidence/run2/` and fill in the Run 2 columns.

## 14. Remaining limitations

- Physical Run 2 has not been performed (human-only).
- A real network interruption on devices has not been run.
- **[OPEN]** Run 1 used a remote Neon database from `backend/.env`, which was not confirmed as non-production. That file holds a live database credential. Its git status could not be checked from the sandbox. If it has ever been committed, rotate the credential.
- Flutter screen publishing is not provided by the Flutter participant.
- The speaking-event ordering hypothesis in §8 is not tested.

## 15. Final release decision

| | Status |
|---|---|
| Root-cause fix (camera/mic `NETWORK_ERROR`) | **FIXED — VERIFIED by regression tests**. Physical re-test pending. |
| Automated verification | **PASS** (all suites, including those previously skipped) |
| Physical acceptance | **NOT COMPLETE.** Run 1: 3 PASS, 1 FAIL (fixed), 17 NOT RUN. Run 2 required. |
| SDK publication | **NOT AUTHORIZED.** Neither SDK published. |

## 16. Run 2 follow-up: host moderation, unified media-state lifecycle, screen share

### 16.1 Run 2 observations (owner report, 2026-10-12 16:05–17:21)

**[FACT]** The owner reported these as working:
- Web and Flutter log in and join.
- Local preview and remote video.
- Self microphone mute/unmute.
- Self camera on/off.
- The roster reflects media state.
- `(saving…)` for self controls.

**[FACT]** The owner also reported:
- **Host mute works, but host unmute does not reliably restore the participant's microphone.**
- The roster showed mute/unmute/kick on a `left/disconnected` participant.
- Screen share has no pending state.

Evidence: `evidence/run2/backend.log`, a copy of `.run/backend.log` from that run. JWT values are not logged; the existing Auth middleware logs only a 25-character header prefix.

### 16.2 Root cause: host unmute

**[FACT]** Server contract (`service/moderation.go`):
- `mute` sets `is_muted=true` and `microphone_enabled=false`. The SFU stops forwarding audio (`MediaPolicy`: audio requires `!IsMuted`).
- `unmute` sets `is_muted=false`. It deliberately does **not** set `microphone_enabled=true`: the server never turns someone's microphone on remotely.

`TestHostMuteUnmuteContract` §1–2 now pins this down.

**[FACT]** The participant clients (Web `main.ts` and Flutter `main.dart`) set their microphone control to the server's `microphone_enabled` on every roster read. The control therefore did this:
1. On host mute it read `false` and disabled the local audio track.
2. On host unmute it read `false` again. The track stayed disabled and nothing was sent.

The SFU forwarded again after the unmute, but the participant was sending silence. Evidence:
- `evidence/run2/backend.log`: `POST …/unmute` at 16:16:19, then **no** `PATCH …/media-state` from that participant until 16:16:46, when the participant clicked themselves.
- `evidence/run2/repro-host-unmute-previous-control.txt`: the previous control logic sends 0 requests after a host unmute and leaves the track disabled.

The underlying flaw: the client merged two different things, the **participant's own preference** and a **host-imposed restriction**, into one value.

### 16.3 Fix (smallest correct change; no backend, SDK or contract change)

**One lifecycle for every media-state control.** `acceptance/media/web-participant/media-controls.ts` and its Dart twin `flutter_participant/lib/media_control.dart` (`MediaControl`):
- **State:**
  - `desired` is the user's preference.
  - `confirmed` is the server value.
  - `blocked` is a server restriction: `is_muted || force_muted || !microphone_permission`; for the camera, `!camera_permission`.
  - `pending` means an operation is in flight.
- **Local effect = `desired && confirmed && !blocked`.** OFF takes effect immediately (fail-safe). ON takes effect only after the server confirms it. A UI click can never make a muted participant audible.
- **One operation in flight.** Clicks are coalesced and the last click wins. A failure reverts to the server value and logs the error, with no retry. Reads issued before the last operation settled are ignored (generation). `dispose()` on leave, session end or publisher termination ends every pending state.
- **While blocked, nothing is sent automatically.** Clicking Unmute is an explicit self-unmute request. The server allows it (`allow_self_unmute`) or refuses it (`MEDIA_FORBIDDEN`).
- **When a fresh read shows the restriction lifted, the participant's own preference is re-asserted** with its own `PATCH …/media-state`:
  - a microphone that was on comes back on;
  - one the participant muted stays muted.
  - The server authorizes that PATCH. Nothing bypasses moderation.

**Applied to each control:**
- **Self microphone and camera:** confirmed by the PATCH response. The button shows `(saving…)` or the restriction, e.g. `(muted by host)`.
- **Host moderation (Web roster):** each participant row has **one** mute/unmute toggle backed by `MediaControl`, with value = `is_muted`.
  - It shows `muting…` or `unmuting…` until the moderation response confirms.
  - Rapid clicks coalesce. A 409 for a force-muted participant reverts the toggle and is logged.
  - Kick shows `kicking…`, is disabled while in flight, and the confirmation is logged.
- **Screen share:** `ScreenShare` in `media-controls.ts` (browser glue in `main.ts`).
  - It shows `Starting screen share…` / `Stopping screen share…` until the server reports `screen_share_active` (set by the SFU when the screen track starts or ends). It never claims success on the click.
  - Confirmation comes only from reads issued after the operation began (`ServerConfirmation`).
  - At most one capture is held, and one picker opens for rapid clicks.
  - The browser's "Stop sharing" takes the same path as the button; pressed during startup, it aborts the start.
  - Permission denied or cancelled, renegotiation failure, a publisher replaced while the picker is open, publisher closed or failed, and leave/end all release the capture and clear the pending state.
  - If the server reports the share ended (e.g. screen permission revoked), the local capture is released.
  - Publisher renegotiation now reports failure to its caller, and a run waiting for an answer is aborted when the publisher closes, fails or is terminated, so no pending state can hang.
  - The Flutter participant does not expose screen share. It is not implemented there, and `flutter_webrtc` desktop capture would need a separate source picker. It still receives and renders screen tiles.
- **Authoritative reads are serialized** (`SerialTask`): one read at a time, and requests made meanwhile collapse into one more. Realtime events that can change a control trigger such a read; their payloads are never applied directly, so a late event cannot overwrite newer state. The event names come from `MEDIA_CANONICAL_EVENTS`. Flutter uses the same design: the `media.events(sid)` stream plus a serialized `_refresh`. The 2 s poll remains a backstop.
- **Disconnected rows (Web roster):**
  - `kicked` / `banned` rows have no controls ("no moderation possible"); the server refuses with `MEDIA_INVALID_STATE` anyway.
  - `left` and other non-`joined` rows have **mute disabled**, with the reason as the title.
  - A force-muted row has unmute disabled ("clear the force mute in the admin console first").
  - kick stays available on `left` rows because the server accepts it and it prevents a rejoin, matching the admin console, which disables controls only for removed participants.
  - No lifecycle semantics or statuses changed.
- The roster Mic column now shows `on` only when the participant can be heard: `microphone_enabled && !is_muted && !force_muted`.

**Not changed:** backend, Auth, Database, Realtime, the Media Engine, both SDKs, endpoints, events and error codes.

**[FACT] Unified across SDKs.** The SDKs expose state-changing calls and typed errors; they do not own local tracks or UI. The lifecycle therefore lives in the participant apps, as twin implementations with mirrored tests. Adding a controller to either SDK would be new public API, which was not requested.

### 16.4 Tests added or updated

- **Go: `TestHostMuteUnmuteContract`** (`backend/internal/modules/media/tests/host_moderation_test.go`) covers:
  - mute and unmute semantics, including that the mic is never enabled remotely;
  - restoration by the participant's own PATCH;
  - a self-muted participant staying muted;
  - self-unmute under `allow_self_unmute` true and false;
  - force-mute: self-unmute 403, host unmute 409, then clear;
  - 10 rapid sequential toggles and a 20-request concurrent burst with the final write winning and one participant row;
  - non-host refused (`MEDIA_NOT_HOST` / `MEDIA_INSUFFICIENT_RANK`);
  - a kicked participant cannot be moderated (409).
- **RTP level (existing, re-run):**
  - `TestWebRTCMuteAndScreenShareLifecycle`: host mute stops audio forwarding and unmute resumes it, three cycles, plus across a reconnect.
  - `TestWebSDKInterop`: 40 checks, including three RTP mute/unmute cycles and screen-share stop, reconcile and restart.
- **TypeScript: `media-controls.test.ts` 35 tests** (was 11):
  - self controls: pending, OFF immediate / ON after confirmation, rapid coalescing, 20 alternating clicks, failure rollback with no retry, policy override, stale reads, dispose;
  - host moderation as seen by the participant: mute; unmute restores; self-muted stays muted; explicit self-unmute; force-mute 403 keeps the preference; repeated cycles; a stale read cannot re-impose a mute;
  - the host toggle: coalescing; 409 rollback;
  - `SerialTask`; `ServerConfirmation`;
  - screen share: Start→Stop×2; native stop after and during start; permission denied; leave during the picker and during confirmation; publisher replaced; renegotiation failure; abort; rapid clicks give one picker and no duplicate capture; a stale read cannot confirm; server-ended share releases the capture.
- **Dart: `media_control_test.dart` 16 tests** (was 7), mirroring the self and host-moderation TS tests. The widget test is unchanged.

### 16.5 Results (exact)

| Suite | Result | Artifact |
|---|---|---|
| Go build / vet / gofmt / CORS (cmd/api) | PASS | `.run/automated-20261012-172922.txt` |
| Go media + realtime: integration, WebRTC e2e, Web SDK interop (disposable embedded PostgreSQL on 127.0.0.1) | PASS: 51 tests, 0 failures; 40 interop checks; 216 routes | same + `.log` |
| Go `-race` (media/tests with interop; cmd/api, engine, errors, service, realtime) | PASS, EXIT=0 both parts; 36 tests in media/tests | `.run/race-20261012-pass2.txt` |
| Web SDK build / typecheck / tests / pack dry run | PASS: 138/138 | `.run/automated-20261012-173359.txt` |
| Admin frontend build; participant tsc + vite build | PASS | same |
| Participant lifecycle tests (TS) | PASS: 35/35 | same |
| Docs/matrices | PASS: 111 rows, 0 gaps, 77 events, no drift. The first run drifted as expected: the matrix lists Go tests per route and gained `TestHostMuteUnmuteContract`. | `.run/automated-20261012-173434.txt` |
| Flutter SDK analyze / tests (owner's Mac) | PASS: 195/195 | `.run/automated-20261012-173810.txt`, `.run/flutter-20261012-173809.log` |
| Flutter participant analyze / tests / macOS build | PASS: no issues; 17/17 (16 control + 1 widget); built | same log |
| Flutter publish dry run | WARN: uncommitted files only | same |

Two problems in this pass, both fixed:
- My edit to `run_automated.sh` dropped its execute bit. The first Mac run failed with exit 126 (`flutter-20261012-173637.log`). Restored, and the re-run passed.
- The first TS compile used `Array.prototype.at`, which is not in the ES2020 lib. Replaced with a helper.

### 16.6 Physical status after this pass

- Run 2 (owner report): #1, #2, #3 PASS; #4 FAIL (fixed here); every other scenario NOT TESTED.
- **No scenario affected by this fix has been physically re-tested.**
- Run 3 must perform #4–#21 and the new checks R1–R13 in `CHECKLIST.md`, recording what is heard. Start with `stop.sh`, then `run_acceptance.command`, then a hard reload of both browser tabs.

### 16.7 Remaining limitations and open items

- **[OPEN]** Runs 1 and 2 used the remote database from `backend/.env`. Confirm it is non-production. If `backend/.env` was ever committed, rotate the credential.
- Restoring after a host unmute depends on the participant's client re-asserting its preference, which is correct by design because the server never enables a microphone remotely. A third-party client that mirrors `microphone_enabled` would show the original symptom. That is an integration note for SDK users, not a server defect.
- While host-muted, the participant's button acts as "request unmute". A participant who wants to stay muted after the host lifts the mute must mute again once unmuted.
- Flutter has no host-moderation UI and no screen share in the participant app (not implemented there).
- Device-level network interruption is still NOT TESTED physically.

### 16.8 Decision

| | Status |
|---|---|
| Host unmute defect | **FIXED — automated PASS**; physical re-test pending (R1–R6) |
| Unified lifecycle (self mic/cam, host mute, screen share) | **Implemented — automated PASS**; physical NOT TESTED (R7–R13) |
| Automated verification | **PASS** |
| Physical acceptance | **NOT COMPLETE** |
| SDK publication | **NOT AUTHORIZED** |

## 17. Run 3 follow-up: screen-share SDP fix, unified pending lifecycle (Admin, Web SDK, Flutter SDK), contract verification

### 17.1 Run 3 (owner report, 20:02–20:24; `evidence/run3/backend.log`)

**Working:** login, join, camera, microphone, remote media, host mute, leave → rejoin.

**Host unmute:** reported working, but **no `POST …/unmute` appears in the Run 3 log** (only 2 × `…/mute`). It is recorded as NOT TESTED (checklist R2).

**Screen share:**
- **[FACT]** Start worked.
- **[FACT]** Stop raised `Failed to set remote answer sdp: Incompatible send direction`, although `screen_share_stopped` was still recorded.
- **[FACT]** Restart was unreliable.

### 17.2 Root cause (SFU, not the frontend)

**[FACT]** A browser stops a screen share with `pc.removeTrack(sender)` and renegotiates on the same publisher connection. The removed transceiver is `recvonly` in the re-offer, so RFC 3264 §6.1 allows only `sendonly` or `inactive` in the answer.

**[FACT]** Pion v3.2.40 answered `recvonly`:
- it writes `t.Direction()` (`sdp.go addTransceiverSDP`);
- its transceiver for the remote track stays `recvonly` (`peerconnection.go` SetRemoteDescription changes only sendrecv → sendonly);
- v3 has no public setter.

**[FACT]** Current libwebrtc (Chrome, Safari, flutter_webrtc) rejects that answer. The browser's publisher connection is then left in `have-local-offer`, and every later answer repeats the same `recvonly` line for each stopped m-line. Every later renegotiation fails, including the next screen share. This is why restart was unreliable.

**[FACT]** The server still saw the stop because Pion stops the receiver when the SSRC disappears, which emits `screen_share_stopped`.

**Reproduced** (`.run/repro-screenshare-*.txt`, copied to `evidence/run3/`):

| Test | Result before the fix |
|---|---|
| Pion e2e | `mid 2: offer recvonly, answer recvonly` |
| Engine unit test | same |
| libwebrtc interop audit | 9 answers checked; every one after the first stop violated the rule; the violations grew with each cycle |

**Why earlier tests missed it:**
- The old interop's libwebrtc (`@roamhq/wrtc`) does not enforce the rule.
- The Go e2e stopped shares by closing the connection rather than with `removeTrack`.

### 17.3 Fix (smallest correct, in the responsible layer)

`backend/internal/modules/media/engine/sdpdir.go`, called from `signaling.go`:
- `answerPublisherOffer` applies Pion's answer locally, then sends the client an RFC 3264-conformant version (`conformAnswerDirections`): only m-line directions that violate the rule are narrowed, e.g. `recvonly` → `inactive`.
- Pion refuses a modified local description ("new sdp does not match previous answer"). The two versions differ only on m-lines where neither side sends media, so media behaviour is identical.
- A compliant answer is sent byte-for-byte unchanged.
- Client-facing `SDP_ERROR` messages are unchanged; failures are now logged server-side.
- `pion/sdp/v3` moved from an indirect to a direct dependency in `go.mod`. It was already in the module graph; no new package.

Client hardening (`acceptance/media/web-participant/main.ts`): a renegotiation the SFU refuses (an `SDP_ERROR` frame) now rejects the pending operation instead of waiting until the publisher closes.

### 17.4 Unified pending lifecycle

**Admin console:**
- `frontend/src/pages/projects/media/actionRunner.ts` and `useMediaAction.ts`: one operation per panel, "Saving…" on the pending control, confirmation from the server response, the server error with its code on failure, settling on unmount, no timers.
- `LatestOnly` drops out-of-order reads.
- Applied to every Media mutation control (inventory: `docs/internal/MEDIA_CONTROL_INVENTORY.md`).

**Confirmed defects fixed in the Admin console:**
- Sessions and voice-room list Start/End/Cancel/Archive had **no pending state**, so double clicks sent duplicate requests.
- Breakout "Create" could be submitted again with Enter while pending.
- Speaker-queue rows shared one pending key across four buttons.
- Session and voice-room settings forms **discarded unsaved edits** on any live refresh.
- Moderation controls the server would refuse (stage actions, unmute while force-muted, guest roles for non-guests) looked active.
- Event and mutation reloads could apply out of order.

**Web SDK and Flutter SDK:**
- The lifecycle moved from the participant apps into the SDKs: `supersosdk` `src/media/controls.ts` and `superso_flutter_sdk` `media_state_control.dart` (`MediaStateControl`, `ScreenShareLifecycle`, `ServerConfirmation`, `SerialTask`, row mappers).
- Both participant apps now use the SDK classes; the app-local copies were removed.
- It is client-side only: no endpoint or event was added.
- **Defect found and fixed while porting, in both SDKs:** a `send()` that throws synchronously, e.g. "Sign in first", left the control stuck "pending". There is a regression test in each SDK.

### 17.5 SDK ↔ API verification

| Check | Result |
|---|---|
| Route parity: JS contract (105 cases) | PASS |
| Route parity: Dart | 105/106 REST routes; the 106th is the WebSocket `GET /signal` |
| Route parity: Admin frontend | 54 calls resolve |
| New `docs/internal/tools/media/schema_parity.py` (in `run_automated.sh`) | 59 Web SDK and 104 Flutter request-body fields and 60 interface/model pairs across the 3 clients checked against the Go DTOs, models and handler-bound anonymous structs |
| Events | 77, equal to `AllEvents` in both SDK test suites |

**[FACT]** No client sends or reads a field the backend does not have. **No API, route, payload or event mismatch was found** in the audited scope, so no SDK request/response code changed. The only unmodelled backend fields are admin-only private data (`email`, `ip_address`, `user_agent` in Flutter's participant) and the Admin create forms' `host_user_id` / `metadata`.

### 17.6 Results (exact)

| Suite | Environment | Result | Artifact |
|---|---|---|---|
| Go build / vet / gofmt / CORS | sandbox | PASS | `.run/automated-20261012-205353.txt` |
| Go media + realtime integration, WebRTC e2e, Web SDK interop | sandbox, disposable embedded Postgres 127.0.0.1 | **PASS: 54 tests, 0 failures; 59 interop checks** (incl. 3 in-session stop/start cycles and the RFC 3264 answer audit); 216 routes | same + `.log` |
| Go `-race` (media/tests incl. interop; cmd/api, engine, errors, service, realtime) | sandbox | PASS, EXIT=0 both parts (37 tests in media/tests) | `.run/race-20261012-pass3.txt` |
| New: `TestWebRTCScreenShareStopStartCycles` | sandbox DB | PASS (FAIL before the fix) | `repro-screenshare-before-fix.txt` |
| New: engine `TestPublisherAnswerDirectionsAcrossScreenShareCycles` + `TestConformAnswerDirectionsLeavesCompliantAnswersUntouched` | no DB | PASS (FAIL with the fix disabled) | `repro-screenshare-engine-unfixed.txt` |
| Web SDK build / typecheck / tests / pack dry run | sandbox | PASS: 175/175 (138 → 175) | `.run/automated-20261012-210422.txt` |
| Admin frontend build + Media console lifecycle tests | sandbox | PASS; 7/7 | same |
| Participant tsc / vite build | sandbox | PASS | same |
| Docs: route coverage, Dart parity, frontend parity, schema parity, matrices (111 rows / 0 gaps / 77 events), drift | sandbox | PASS; no drift (first run drifted only for the new Go tests) | same |
| Flutter SDK analyze / tests | owner's Mac | PASS: 225/225 (195 → 225); 81 pre-existing infos, none in new files | `.run/automated-20261012-210518.txt`, `.run/flutter-20261012-210518.log` |
| Flutter participant analyze / tests / macOS build | owner's Mac | PASS: no issues; 1/1; built | same |
| Flutter publish dry run | owner's Mac | WARN: uncommitted files only | same |

**On the owner's Mac** the Go integration, e2e and interop suites remain **SKIPPED** until `MEDIA_TEST_DATABASE_URL` points at a disposable database. They ran in the engineering sandbox against a disposable embedded PostgreSQL. `DATABASE_URL` was never used by any test.

### 17.7 Remaining physical checks and limitations

- **Run 4:**
  - Screen share S1–S10, including the browser's native "Stop sharing", three or more cycles, and camera/mic continuity.
  - R1–R7, including host unmute, which is not in the Run 3 log.
  - Every scenario still NOT TESTED (#8, #10–#21).
- **Flutter:**
  - Screen capture is not implemented in the acceptance app and is not claimed.
  - The SDK provides the lifecycle and signalling; capture is the app's job through flutter_webrtc and depends on the platform.
- **[OPEN]** Runs 1–3 used the remote database from `backend/.env`; confirm it is non-production.
- **[OPEN]** Admin-console UI behaviour is verified by source inspection, unit tests and a type-checked build, **not physically** (R5–R7).

### 17.8 Decision

| | Status |
|---|---|
| Screen-share stop/restart defect | **FIXED — automated PASS** (e2e, engine, interop); physical S1–S10 pending |
| Unified pending lifecycle (Admin, Web SDK, Flutter SDK) | **Implemented — automated PASS**; physical R5–R7 pending |
| SDK ↔ API contracts | **Verified — no mismatch found** |
| Physical acceptance | **NOT COMPLETE** |
| SDK publication | **NOT AUTHORIZED** — nothing published, tagged, released or deployed |
