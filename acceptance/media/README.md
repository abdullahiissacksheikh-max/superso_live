# Media Engine — Physical Acceptance Test

This is the owner-run gate that automated tests cannot cover. It needs real browsers with a camera, microphone and screen capture, and a Flutter participant. Everything that can be automated is automated by `run_acceptance.command`. Record results in [`CHECKLIST.md`](CHECKLIST.md).

Nothing here publishes `supersosdk` or `superso_flutter_sdk`.

## 0. What is in this folder

| File | Purpose |
|---|---|
| `run_acceptance.command` | **Single entry point.** Double-click in Finder. It runs the preflight, then all automated checks, then starts the services. It opens two participant tabs and the admin console, prints the manual steps, and stops everything when you press a key. |
| `preflight.sh` | Read-only checks: tools, `backend/.env` (values never printed), ports 8080/5173/5174, frontend `node_modules` working on this OS, and SDK version and changelog agreement. |
| `run_automated.sh [--with-interop]` | All automated checks. Writes a summary with real exit codes to `.run/automated-<timestamp>.txt`. |
| `start.sh` / `stop.sh` | Start and stop, in order: the backend API (built binary), the admin frontend (5173), and the participant page (5174). PIDs and logs go in `.run/`. |
| `web-participant/` | Browser participant built only on the real `supersosdk` source from this repo and the browser's real WebRTC, camera, microphone and screen capture. It labels remote video from the stream id with `parseRemoteStreamId`. "Download evidence (JSON)" exports a timestamped log. |
| `flutter_participant/` + `setup_flutter_participant.sh` | Flutter (macOS desktop) participant built on `superso_flutter_sdk` from this repo and `flutter_webrtc`. |

## 1. Prerequisites (one-time)

1. **Tools.** Required: Go 1.25+ (per `backend/go.mod`), Node 22+, npm, curl and lsof. Optional: Flutter (for §5) and python3 (for the doc and matrix drift check). `preflight.sh` reports what is missing.
2. **Database.** `start.sh` runs the backend with `backend/.env`. The run creates end users and sessions in that database. If `.env` points at production, run `export DATABASE_URL='postgres://…dev…'` in the same Terminal first, or use a development `.env`.
3. **Frontend dependencies for this OS.** If `preflight.sh` says Vite's native binding does not load, run `(cd frontend && npm ci)`. `run_acceptance.command` offers to do this for you.
4. **Optional, for the full automated suite.** Set `MEDIA_TEST_DATABASE_URL` to a **disposable** Postgres database. The Go integration, WebRTC and interop tests migrate it and fill it with test tenants. The scripts refuse to run if it equals `DATABASE_URL`. Without it those tests are reported as `SKIPPED`, not passed. Add `ACCEPTANCE_INTEROP=1` to also run the Web SDK and libwebrtc interop; this installs `@roamhq/wrtc` into `acceptance/media/.tools/` only.
5. **A project API key.**
   1. Open the admin console at http://localhost:5173 once `start.sh` is running. Register or log in as a developer.
   2. Open a project, then **API Keys → Create API Key**.
   3. Set Permissions to **read** and **write**. Leave Allowed Domains and Allowed IPs empty. Copy the key.
   4. In **Media → Settings**, make sure **Enable Media Engine** and **WebRTC (SFU)** are on. Both are on by default.

## 2. Start

Double-click `acceptance/media/run_acceptance.command`, or from Terminal:

```bash
acceptance/media/preflight.sh
acceptance/media/run_automated.sh            # add --with-interop if MEDIA_TEST_DATABASE_URL is set
acceptance/media/start.sh
open http://localhost:5174/ ; open http://localhost:5174/   # tab A (host) and tab B (participant)
```

`start.sh` sets `MEDIA_ICE_INCLUDE_LOOPBACK=true` so browsers on the same machine reach the SFU. To test from another device on your LAN, set `MEDIA_PUBLIC_IPS=<this Mac's LAN IP>` before `start.sh`, and open `http://<LAN IP>:5174` on that device. Browsers need HTTPS for the camera on non-localhost origins, so prefer localhost.

Use a second browser profile or a private window for tab B if you want fully separate sign-ins. Each tab keeps its own session in memory, so two normal tabs also work.

## 3. Identities

In **each** tab enter the API base URL (`http://localhost:8080/v1`) and the API key. Then **Register** a different user (for example `host+acc@example.test` and `guest+acc@example.test`, password at least 8 characters, a Name). On later runs, use **Log in**. The name you register is the name everyone else must see.

## 4. Browser scenarios (tab A = host, tab B = participant)

Each step lists the action, then **the expected result**. Record pass or fail in `CHECKLIST.md`.

1. **Two participants join.**
   - A: Create + start, then Join. **The roster shows A as ★host and status `joined`.**
   - B: paste the session id or open A's share link, then Join. **Both rosters list both names.**
2. **Camera and microphone.**
   - A and B: Start camera + microphone, and allow the browser prompt.
   - **Each sees the other's video tile, labelled with the other's registered name and `main`.** The label must never be red ("UNIDENTIFIED" or "name not yet loaded" for more than 2 s).
   - **Each hears the other.** Use headphones to avoid echo.
   - **The roster shows Mic on and Cam on for both.**
3. **Repeated mute and unmute.**
   - B: Mute microphone, then Unmute microphone, three times.
   - **A hears silence and audio each time.** **The roster Mic column follows.** **No error lines appear in the log.**
   - A (host): use the roster **mute** toggle on B. **The toggle shows `muting…`, then `unmute`.**
   - **A no longer hears B.** **B's button reads `Unmute microphone (muted by host)`.**
   - A: use **unmute** on B. **Without B clicking anything, A hears B again** (B's mic was on). B's log shows `server confirmed microphone_enabled=true`.
   - B: mute yourself, then A mutes and unmutes B. **B stays muted** (B's own choice).
   - While host-muted, B presses Unmute microphone. The server decides: it either unmutes B (`allow_self_unmute`) or logs the refusal with its error code.
4. **Screen share stop and restart.**
   - B: Start screen share and pick a window. **The button shows `Starting screen share…` until the server confirms, then `Stop screen share`.** **A sees a second tile for B labelled `screen`.** **The roster shows Screen `sharing`.**
   - B: Stop screen share. **The button shows `Stopping screen share…`, then `Start screen share`.** **A's screen tile disappears.** **B's camera and audio continue.** **Within about 2 s the roster shows Screen `—`.**
   - B: Start screen share again. **A sees the new share labelled `screen`.**
   - B: end the share with the browser's own **Stop sharing** bar. **This behaves the same as stopping with the button.**
   - Repeat stop → start at least three times in the same session (checklist S1–S10). **No `Failed to set remote answer sdp` line ever appears.** That was the Run 3 defect, fixed in the SFU.
5. **Leave and rejoin identity.**
   - B: Leave. **A's roster shows B `left`.** **A's tiles for B disappear.**
   - B: Join, then Start camera + microphone.
   - **B has the same participant id as before.** **There is still exactly one roster row for B.** **A's new tile carries B's name.**
6. **Reconnect replacement.**
   - Open a third tab, log in as B, Join the same session, and Start camera + microphone.
   - **The old B tab logs `publisher connection terminated: MEDIA_SUPERSEDED` and does not reconnect.**
   - **A still sees exactly one B tile and one B roster row.**
   - Close the extra tab.
7. **Waiting room.**
   - A: tick Waiting room, Create + start a new session, then Join.
   - B: Join that session id. **B's log says "in the waiting room".**
   - **A's Waiting room list shows B's name.**
   - A: admit. **B's log says "admitted by the host".** B: Start camera + microphone. **Media flows both ways.**
   - Repeat with **reject**. **B is not admitted, and the log shows the status.**
8. **Host permissions and moderation.**
   - B tries a host action. Both tabs show the same roster buttons; the server decides. Example: B presses **kick** on A. **The log shows `MEDIA_NOT_HOST` or `MEDIA_INSUFFICIENT_RANK`, and nothing happens.**
   - A: kick B. **B's log shows `MEDIA_KICKED` and its media stops.**
   - B: Join again. **It is refused with `MEDIA_KICKED`.**
9. **Session termination.**
   - A: End session. **Both tabs show session `ended`.**
   - B: Join again. **It is refused with `MEDIA_SESSION_ENDED`.**
   - Admin console → Media → Sessions: **the session is `ended`, with attendance and audit entries present.**

At the end, click **Download evidence (JSON)** in each tab. Save the files as `acceptance/media/evidence/<run>/browser-A.json` and `browser-B.json`, together with a copy of `.run/backend.log` and a screenshot of the Flutter app's log. Reference these from `CHECKLIST.md`.

**Every media-state control follows one lifecycle:** self microphone, self camera, the host's per-participant mute toggle, and screen share. It ships in both SDKs: `supersosdk` `src/media/controls.ts` (`MediaStateControl`, `ScreenShareLifecycle`) and its Dart twin `superso_flutter_sdk` `media_state_control.dart`. Both participant apps use it from the SDK. The Admin console uses the same semantics (`frontend/src/pages/projects/media/actionRunner.ts`).
- **OFF takes effect at once. ON takes effect only after the server confirms it.** A click never makes a muted participant audible.
- At most one operation is in flight. Rapid clicks coalesce, and the last click wins.
- Pending is shown as `(saving…)`, `muting…`/`unmuting…`, or `Starting screen share…`/`Stopping screen share…`, until the server confirms. Screen share is confirmed by the server-reported `screen_share_active`, not by the click.
- On failure the control returns to the server's value and the error is logged. Nothing is retried automatically.
- A **host mute** is a server restriction, separate from your own preference:
  - When the host unmutes you, your microphone comes back only if it was on before; if you had muted yourself, it stays muted.
  - While you are host-muted, clicking Unmute is a request to the server, which allows it or refuses it.
- In the roster, departed or removed participants cannot be live-moderated. Their mute button is disabled, with the reason shown as a tooltip.
- Run the "Screen share regression" (S1–S10) and "Host moderation and controls" (R1–R7) sections in `CHECKLIST.md`.

## 5. Flutter participant joins a Web host

Requires Flutter and Xcode on this Mac. The app is a macOS desktop Flutter app.

```bash
acceptance/media/setup_flutter_participant.sh --run
```

The first run creates `flutter_participant/macos/`, adds the camera, microphone and network entitlements and the usage strings, then runs `flutter pub get`, `flutter analyze` and `flutter build macos --debug`, and launches the app.

1. Web tab A: Create + start, Join, then Start camera + microphone.
2. Flutter app: enter the same API base URL and key and a registered user's email and password. Press **Log in**, paste A's session id, and press **Join + publish**. Allow the camera and microphone prompts.
3. **Expected:**
   - A sees a tile labelled with the Flutter user's name.
   - The Flutter app shows A's tile labelled with A's name; it is never "UNLABELED".
   - Audio works both ways.
   - Flutter **Mute mic / Unmute mic** silences and restores audio at A, and A's roster Mic column follows.
   - Flutter **Leave**: A's roster shows `left`. Join again: same participant id.
4. With A's waiting room on: the Flutter app logs "in the waiting room" until A admits it.

## 6. Shutdown and cleanup

- Press any key in the `run_acceptance.command` window, or run `acceptance/media/stop.sh`. It stops the three services and checks that ports 8080, 5173 and 5174 are free.
- Logs and the built API binary stay in `acceptance/media/.run/`. Delete that folder to clean up.
- `acceptance/media/.tools/` (interop only) and `flutter_participant/{macos,build,.dart_tool}` can be deleted at any time.
- Test users and sessions remain in the database you used. Remove them from the admin console (Authentication → Users; Media → Sessions → purge) if needed.

## 7. When something fails

- `.run/backend.log`: refused joins are logged as `media: signaling refused code=… reason=…`, and identity problems as `media: identity lookup …`.
- The participant log shows every SDK error with its `MEDIA_*` code.
- No video between tabs on the same Mac usually means ICE. The participant log shows `publisher/subscriber PeerConnection failed`. `start.sh` already sets `MEDIA_ICE_INCLUDE_LOOPBACK=true`. For other devices, set `MEDIA_PUBLIC_IPS` (see §2).
