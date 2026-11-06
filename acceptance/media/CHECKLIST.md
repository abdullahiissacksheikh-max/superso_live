# Media Engine — Physical Acceptance Checklist

Use one copy per run. Status values:
- **PASS (physical)**: a person saw or heard it.
- **FAIL**
- **NOT TESTED**

Automated coverage is listed in its own column; it never makes a physical scenario PASS.

"Observed" says how a result was obtained:
- **owner report**: stated by the owner after the run.
- **log**: shown in `backend.log` or an evidence JSON.

Evidence per run, saved to `acceptance/media/evidence/<run>/`:
- `browser-A.json` and `browser-B.json`: **Download evidence (JSON)** from each tab.
- `flutter.png`: a screenshot of the Flutter app's log.
- `backend.log`: a copy. `start.sh` overwrites `.run/backend.log`.
- The name of the `.run/automated-<ts>.txt` summary.

## Environment

| Item | Run 1 (a.m.) | Run 2 (16:05–17:21) | Run 3 (20:02–20:24) | Run 4 (to do: this build) |
|---|---|---|---|---|
| Build | before the CORS fix | CORS fix | CORS fix + host-mute fix + unified controls | + SFU screen-share fix (§ "Screen share regression"), Admin "Saving…" lifecycle, SDK controls |
| Tester / machine | owner / MacBook Pro, macOS 25.4 arm64 | same | same | |
| Browsers / devices | not recorded | not recorded | not recorded | **record** |
| Flutter | 3.38.9 / Dart 3.10.8 | 3.38.5 / Dart 3.10.4 | same | |
| Database | remote host from `backend/.env`, not confirmed non-production | same | same | **use a local or dev DB** |
| SDKs (unpublished) | 0.5.0 / 0.5.0 | same | same | same |
| Automated summary on the Mac | `automated-20261012-115529.txt` | — | `automated-20261012-200234.txt`: 0 failures; Go integration/WebRTC e2e/interop **SKIPPED** (`MEDIA_TEST_DATABASE_URL` unset) | |

## Results

Before Run 4: run `acceptance/media/stop.sh`, then `run_acceptance.command` (it rebuilds the backend with the SFU fix), then hard-reload every browser tab.

| # | Scenario (README §) | Expected | Run 1 | Run 2 | Run 3 (owner report + `evidence/run3/backend.log`) | Automated coverage (not physical) | Run 4 |
|---|---|---|---|---|---|---|---|
| 1 | Two participants join (4.1) | Both listed by name; host ★ | PASS | PASS | PASS · log: `join` ×3 | interop | |
| 2 | Camera + mic publish/subscribe (4.2) | Each sees **and hears** the other | NOT TESTED | PASS | PASS (camera, microphone, remote media) | interop RTP | |
| 3 | Self mute/unmute ×3 (4.3) | Silence/audio each cycle; roster follows | FAIL (CORS) | PASS | PASS · log: `PATCH media-state` ×23 | `TestMediaStateControls`, SDK control tests | |
| 4 | Host mute → host unmute (4.3) | Host mute silences; host unmute restores | NOT TESTED | FAIL (fixed) | **Host mute: PASS** · log: `POST …/mute` 20:06:48, 20:11:34. **Host unmute: NOT TESTED in the log.** No `POST …/unmute` was recorded in this run, so the owner's "unmute works" may have been a participant self-unmute. | `TestHostMuteUnmuteContract`; RTP mute cycles | |
| 5 | Screen share start (4.4) | Remote screen tile; roster `sharing` | PASS | NOT TESTED | PASS | interop, e2e | |
| 6 | Screen share stop (button) (4.4) | Tile gone; cam/mic continue | NOT TESTED | NOT TESTED | **FAIL:** `Failed to set remote answer sdp: Incompatible send direction` (`screen_share_stopped` still observed). **Fixed in the SFU**; re-test (S3) | `TestWebRTCScreenShareStopStartCycles`, engine unit test, interop answer audit | |
| 7 | Screen share restart (4.4) | New share delivered | NOT TESTED | NOT TESTED | **FAIL:** restart unreliable (same root cause). Fixed; re-test (S4, S6) | same, 3 cycles | |
| 8 | Stop via browser "Stop sharing" (4.4) | Same as the button | NOT TESTED | NOT TESTED | NOT TESTED | SDK lifecycle test (native stop) | |
| 9 | Leave → rejoin (4.5) | Same participant id; one row | NOT TESTED | NOT TESTED | PASS · log: `leave` 20:09:34 → `join` 20:10:06 | interop | |
| 10 | Connection replacement (4.6) | Old tab `MEDIA_SUPERSEDED`, no loop | NOT TESTED | NOT TESTED | NOT TESTED | e2e + interop | |
| 11 | Waiting room admit (4.7) | Waits until admitted | NOT TESTED | NOT TESTED | NOT TESTED | interop | |
| 12 | Waiting room reject (4.7) | Not admitted | NOT TESTED | NOT TESTED | NOT TESTED | Go flows | |
| 13 | Non-host moderation refused (4.8) | `MEDIA_NOT_HOST` / `MEDIA_INSUFFICIENT_RANK` | NOT TESTED | NOT TESTED | NOT TESTED | Go tests | |
| 14 | Kick + rejoin refused (4.8) | `MEDIA_KICKED` both times | NOT TESTED | NOT TESTED | NOT TESTED | interop | |
| 15 | End session + join refused (4.9) | `ended`; `MEDIA_SESSION_ENDED` | PASS | NOT TESTED | NOT TESTED | interop | |
| 16 | Admin console reflects the session (4.9) | Ended session, attendance, audit | NOT TESTED | NOT TESTED | NOT TESTED (log: `hide-video` from the admin console) | Go attendance/audit tests | |
| 17 | Flutter joins Web host (5) | See **and hear** | NOT TESTED | NOT TESTED | NOT TESTED | — | |
| 18 | Flutter mute/unmute (5) | Audio follows | NOT TESTED | NOT TESTED | NOT TESTED | Dart control tests | |
| 19 | Flutter leave → rejoin (5) | Same participant id | NOT TESTED | NOT TESTED | NOT TESTED | — | |
| 20 | Flutter waiting room (5) | Waits until admitted | NOT TESTED | NOT TESTED | NOT TESTED | — | |
| 21 | Shutdown (6) | `stop.sh` reports all ports free | NOT TESTED | NOT TESTED | NOT TESTED | — | |

### Screen share regression (Run 4 — Web participant; record what you see on the OTHER tab)

All steps are **NOT TESTED** on this build. Keep camera and microphone on throughout. Record what tab A shows and hears for tab B.

| Step | Action (tab B) | Expected | Run 4 |
|---|---|---|---|
| S1 | Start screen share; pick a window | `Starting screen share…`, then `Stop screen share`. A sees B's `screen` tile. A's roster: Screen `sharing`. | |
| S2 | Verify remote screen | A's screen tile shows moving content; A still sees B's camera and hears B | |
| S3 | Stop with the app's **Stop screen share** button | `Stopping screen share…`, then `Start screen share`. **No** `Failed to set remote answer sdp` line in B's log. A's screen tile disappears; roster `—` within ~2 s. | |
| S4 | Start again in the same session | As S1. A sees the **new** share (exactly one screen tile). | |
| S5 | Stop with the browser's own **Stop sharing** bar | B's log shows `platform "Stop sharing" pressed`. Same result as S3. | |
| S6 | Start again | As S1 | |
| S7 | Repeat S3–S6 at least three times | Every cycle as above; never two screen tiles at A; no error lines | |
| S8 | Throughout S1–S7 | B's camera and microphone keep working (A sees and hears B) | |
| S9 | After each transition | A's event log shows `screen_share_started`/`screen_share_stopped` once per transition. B's button never stays on "…ing". | |
| S10 | Recoverability: cancel the picker; then deny permission (browser settings); then leave while the picker is open | An error line with the reason; the button returns to `Start screen share`; no capture indicator remains after leaving | |

### Host moderation and controls (Run 4)

| Step | Action | Expected | Run 4 |
|---|---|---|---|
| R1 | A mutes B from the roster | `Saving…`, then `unmute`. A cannot hear B. B's button: `Unmute microphone (muted by host)`. | |
| R2 | A unmutes B (B's mic was on) | `Saving…`, then `mute`. **A hears B again without B clicking.** backend.log shows `POST …/unmute`, then B's `PATCH …/media-state`. | |
| R3 | R1/R2 three times, then rapid clicks | One request at a time; the final state matches the last click | |
| R4 | B mutes itself; A mutes and unmutes B | B stays muted | |
| R5 | Admin console → Session → Participants → a participant: every moderation button | `Saving…` on the clicked button only; the others are disabled; the panel shows the confirmed result or the server's error (with its `MEDIA_*` code). Stage buttons are disabled with a reason when not applicable. | |
| R6 | Admin console: Sessions list Start/End/Cancel/Archive; Waiting queue; Breakout rooms; Speaker queue; Voice rooms | `Saving…` on the pending control, never stuck; double-click sends one request | |
| R7 | Admin console: edit session settings while B joins or leaves (live events) | Unsaved edits are kept; Save shows `Saving…`, then "Session updated" | |

## Failures and follow-ups

| # | Description | Evidence | Owner |
|---|---|---|---|
| 6, 7 (Run 3) | `Incompatible send direction` on screen-share stop; restart unreliable | `evidence/run3/`; `.run/repro-screenshare-*.txt` | engineering: **fixed** (SFU answer directions); owner: S1–S10 |
| 4 (Run 3) | Host unmute not in the Run 3 log | `evidence/run3/backend.log` | owner: R2 |
| 17–20 | Flutter physical scenarios never run | — | owner |
| env | Runs 1–3 used the remote DB from `backend/.env`, not confirmed non-production | backend.log | owner: confirm / local DB |

## Decision

- **Physical acceptance: NOT COMPLETE.** Run 4 must cover S1–S10, R1–R7 and #8, #10–#21.
- **Automated verification: PASS** (see `FINAL_ACCEPTANCE_AUDIT.md`), including the database-backed suites run in the engineering sandbox.
- **SDK publication: NOT AUTHORIZED** — neither SDK is published.
