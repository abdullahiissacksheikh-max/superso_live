# Superso Media Engine — Final Audit (v0.4.0)

Date: 2026-10-01 · Scope: Media module (backend, JS SDK, Flutter SDK, Admin
frontend, docs) against `docs/internal/MEDIA_CANONICAL_CONTRACT.md`.
Baseline: `docs/MEDIA_ENGINE_CURRENT_STATE.md` (forensic audit before the
rebuild).

Every statement below is backed by a command that was run in the build
environment, or by a source location. "Static" means verified by a
source-analysis script because the toolchain was unavailable (§9).

---

## 1. Verdict

**PASS with one environment-bound verification gap:** the Flutter SDK could
not be compiled or tested here (no Dart toolchain obtainable — evidence in
§9). Its route and event parity were verified statically against the backend
route inventory and event catalogue. `dart analyze` and `flutter test` must be
run before publishing `superso_flutter_sdk` 0.4.0.

No unresolved critical or high finding. No known broken public route, fake
SDK method, tenant-isolation gap or production blocker.

## 2. Evidence (commands run)

| Check | Command | Result |
|---|---|---|
| Backend build | `go build ./...` | OK |
| Backend vet | `go vet ./...` | OK |
| Backend tests | `go test ./... -count=1 -v` against PostgreSQL 18 | 41 tests, 0 failures (`ok` for media/engine, media/errors, media/service, media/tests, realtime/engine) |
| Race detector | `go test -race` on media + realtime/engine | 0 data races (after the fix in §7, F-10) |
| Stability | media integration suite run 3× consecutively | 3/3 green |
| Fresh-database boot | real server binary on an empty PostgreSQL, with `MEDIA_*` env | 58 migrations applied, server listening, Media routes answer with auth errors as expected |
| JS SDK | `npm run typecheck && npm run build && npm test` | typecheck OK, build OK, 132/132 tests |
| Frontend | `tsc -b` | OK |
| Frontend bundle | `vite build --minify false` (WASI rolldown, §9) | built, 222 modules |
| Flutter route parity | `dart_route_parity.py` (static) | 105 Dart calls resolved; 105/105 SDK REST routes covered; 0 calls to unregistered routes |
| Frontend route parity | `frontend_route_parity.py` (static) | 54 dashboard calls, all resolve to registered Admin routes |
| Docs coverage | `gen_media_doc.py` | 111 endpoint entries = 106 SDK + 5 Admin-only routes; every registered route documented, nothing undocumented |
| Matrices | `gen_matrices.py` | API matrix: 111 rows, 0 gaps, 0 routes without a Go test call; event matrix: 77 events, every trigger resolved, every event asserted by a behavioural test |

The analysis scripts are in `docs/internal/tools/media/` (see its README);
every check above can be re-run from the repository root.

## 3. Architecture

| Layer | Location | Verified |
|---|---|---|
| Routes | `api/routes.go` — one `register()` for both surfaces | 216 registered routes (106 SDK + 110 Admin); `TestRouteInventory` fails on duplicates and on any drift from `docs/internal/media-routes.txt` |
| Middleware | `api/middleware.go` | admin JWT + project ownership; SDK API-key scope + optional end-user JWT; session/participant tenant scope; user / host / self / self-or-host guards |
| Handlers | `api/handlers_*.go`, `api/signaling.go`, `api/stream.go` | DTO decode → one service call → envelope |
| Services | `service/*.go` | business rules, transactions, rank policy, events, audit; the same methods serve both surfaces |
| Repository | `repository/*.go` (`Store`) | SQL only; every child lookup takes `sessionID` (e.g. `GetSpeakerEntry(ctx, sessionID, id)`) |
| Engine | `engine/*.go` | Pion SFU, rooms, policy enforcement on RTP, signaling sessions |
| Errors | `errors/errors.go` | single `MEDIA_*` code table; 5xx messages generic |

Platform systems are reused, not rebuilt: Auth end-user JWT (`extauth`),
admin JWT, project repository, API keys, `internal/database`, the Realtime
hub. Media writes no users, issues no platform JWTs and owns no API keys.

## 4. Database

- **Migration 014** (`migrations/014_media_platform_integrity.sql`): drops
  orphaned tables/columns, normalises legacy enums, adds CHECK constraints,
  backfills `project_id` from the owning session, removes corrupt
  cross-session rows, adds composite foreign keys `(session_id, project_id)`
  and `(participant_id, session_id)` on every session-owned table, a partial
  unique index on `(session_id, user_id)`, and hot-path indexes.
- **Upgrade path tested** (`TestMigration014UpgradePath`): a database at 013
  seeded with duplicates, wrong `project_id`, legacy states, stale `joined`
  rows and cross-session tracks/waiting entries is upgraded; the test checks
  every repair and that the new constraints reject each corruption class;
  re-running 014 is a no-op.
- **Transactions & concurrency:** join, moderation, waiting-room decisions,
  breakout moves and speaker-queue changes run in transactions with row locks
  (`LockSession`, `LockParticipant`, advisory lock for the speaker queue).
  Concurrent joins of one user converge on one row (unique index +
  `TestConcurrencyLimits`). Capacity is reserved atomically (§7, F-03).
- Fresh-database boot verified with the real binary (§2).

## 5. Security

| Threat | Control | Test |
|---|---|---|
| Project A reading/modifying project B | route scope 404, service re-checks, composite FKs | `TestTenantIsolation`, `TestMalformedAndForeignIDs`, `TestDashboardEventStream` (SSE feed is tenant-scoped) |
| Admin of another project | `adminProject` ownership check → `MEDIA_PROJECT_ACCESS_DENIED` | `TestTenantIsolation`, `TestDashboardEventStream` |
| IDOR on child ids (participant, waiting entry, breakout room, speaker entry) | every lookup is session-scoped | `TestWaitingRoom` (other participant's entry → 404), `TestBreakoutRooms` (room via other session → 404), `TestMalformedAndForeignIDs` |
| Participant spoofing | HMAC participant tokens bound to participant+session+project; P-proof middleware | `TestParticipantSpoofing`, `TestTokenRejectsForgeryAndExpiry` |
| Privilege escalation | strict rank rules; assign-role below own rank; owner not assignable | `TestHostAuthorizationAndRanks`, `TestRankOrdering`, `TestVoiceRoom` |
| JWT of another project | end-user tokens validated with the key's project | `TestTenantIsolation` |
| API-key scope | read/write/delete per route | `TestKeyScopes` |
| Kick/ban bypass | sticky status, checked at join, token resume and signaling (incl. after upgrade) | `TestKickAndBanAreSticky`, `TestWaitingRoom`, `TestWebRTCEndToEnd` |
| Waiting-room bypass | signaling refuses non-admitted participants and implicit joins | `TestWaitingRoom` |
| Forged realtime events | `media.*` publish refused by the hub (`CHANNEL_READONLY`) | `TestMediaChannelsAreServerOnly` |
| Private data exposure | email/IP/user-agent Admin-only; `join_token` only for owner/privileged/dashboard | `TestPublicViewHidesPrivateFields`, `TestReadEndpoints`, event payload check in `TestStageMediaStateAndForceMute` |
| Malformed input / error leakage | 4xx `MEDIA_*` codes, generic 5xx, page size clamped | `TestMalformedAndForeignIDs` |
| Concurrency abuse | atomic seat reservations | `TestConcurrencyLimits` |
| Server policy override | RTP-path enforcement in the SFU | `TestWebRTCEndToEnd`, `TestWebRTCVoiceRoomIsAudioOnly` |

Residual (accepted, low): join-password brute force relies on the platform
API-key rate limiter; long-term TURN credentials are readable with a `read`
key (they are delivered to every client in `ice_servers` anyway — ephemeral
TURN credentials are recommended).

## 6. Realtime, WebRTC, SDKs, frontend, docs

- **Realtime:** 77 canonical events (`service.AllEvents`), all emitted on
  `media.<sessionId>` with the session's project id and mirrored to the
  dashboard SSE feed. Payloads never carry private fields. The event matrix
  lists trigger, payload, persistence and test for each.
- **WebRTC/SFU** (real Pion clients over loopback ICE): two-way audio+video,
  identity (tracks attributed to the right participant), self-exclusion,
  camera+microphone+screen coexisting, screen revoke not affecting the
  camera, force-mute/revoke dropping packets and recovering after clear,
  speaking detection, subscriber reconnect within grace with track recovery,
  kick disconnect frame + track end statistics, breakout isolation, return
  to the main room, voice room audio-only and listener publish refusal.
- **JS SDK 0.4.0:** 132 tests incl. a contract test per public REST method
  (method, URL, query, body, headers), live checks against the backend
  route inventory and `events.go` (both directions), reconnect rules.
- **Flutter SDK 0.4.0:** see §1/§9; static parity 105/105 routes, 77/77
  events, error codes and disconnect codes identical to the backend.
- **Frontend:** every dashboard call resolves to a registered Admin route;
  live updates via the SSE feed; `tsc -b` and bundle OK.
- **Docs:** `docs/media.md` (generated endpoint reference, METHOD / PATH /
  FULL URL / AUTH / REQUEST / RESPONSE / ERRORS / PURPOSE for all 111
  entries), `docs/internal/media-api-matrix.md`,
  `docs/internal/media-event-matrix.md`, contract addendum updated.

## 7. Findings fixed in this phase

Found by the new tests or the review, fixed, and covered by a test:

| # | Severity | Finding | Fix | Test |
|---|---|---|---|---|
| F-01 | High | Track end never persisted: `EndTrack` SQL failed with `42P08` (ambiguous parameter types) and the error was discarded | explicit casts; `ended_at IS NULL` guard | `TestWebRTCEndToEnd` |
| F-02 | Medium | 20 best-effort writes discarded errors silently | `warn()` logs every failure; the test harness fails any test that logs one | all integration tests |
| F-03 | Medium | Capacity check was read-then-connect (concurrent connects could exceed `max_participants` / `max_publishers`) | atomic per-session seat/publisher reservations | `TestConcurrencyLimits` |
| F-04 | High | Late Pion callbacks could write to a WebSocket after it was returned to the connection pool (data race; a recycled connection could receive another client's frames) | writes are disabled before `Run` returns; server close guarded | `-race` run clean |
| F-05 | Medium | `attendance.left` / leave record missing for stays under one second | close attendance for every connected stay | `TestPresenceEvents` |
| F-06 | Medium | Voice rooms forwarded video | policy: no video in voice rooms | `TestMediaPolicy`, `TestWebRTCVoiceRoomIsAudioOnly` |
| F-07 | Low | Signaling refusal after upgrade sent `err.Error()` (could include internal causes) | `PublicMessage()` | `TestWrapHidesCause` |
| F-08 | Low | Sweeper ignored expired *scheduled* sessions and swallowed end errors | include scheduled (cancel), log errors | `TestSweeper` |
| F-09 | Low | List responses echoed an unclamped `limit`; page caps differed (100/200/1000) | single max 200 | `TestMalformedAndForeignIDs` |
| F-10 | Low | `cancel-request` accepted `speaking` (no route creates it) | rejected server-side and in both SDKs | `TestStageMediaStateAndForceMute` |
| F-11 | Medium | JS SDK and Flutter catalogue missed the 9 permission-decision events | added with typed payloads/helpers; tests compare with `events.go` | JS `media-events.test`, Flutter catalogue test |
| F-12 | High (platform) | Fresh database could not be migrated: `auth_005` alters `auth_otps`, created by `extauth_004`, but `main.go` applied all auth migrations first | `main.go` applies extauth between auth_004 and auth_005 (existing databases unaffected) | fresh-database boot (§2) |
| F-13 | Medium (deployability) | SFU had no NAT / port-range configuration (unusable behind cloud NAT) | `MEDIA_PUBLIC_IPS`, `MEDIA_UDP_PORT_MIN/MAX`, `MEDIA_ICE_INCLUDE_LOOPBACK` (validated at startup) | `TestNetworkConfigValidation`, boot test |

## 8. E2E scenarios (§25)

| Scenario | Result | Test |
|---|---|---|
| Video meeting: A creates, B joins, both publish and receive audio+video, identities correct | PASS | `TestWebRTCEndToEnd` |
| Voice room: host audio reaches listener, no video | PASS | `TestWebRTCVoiceRoomIsAudioOnly` |
| Screen share coexists with camera+mic; stopping it keeps the camera | PASS | `TestWebRTCEndToEnd` |
| Waiting room: enqueue, host sees queue, admit → active, reject, ban | PASS | `TestWaitingRoom` |
| Breakout: create, move, join room, isolation, move back, close | PASS | `TestWebRTCBreakoutIsolation`, `TestBreakoutRooms` |
| Moderation: mute/kick/permissions; participant cannot override policy | PASS | `TestWebRTCEndToEnd`, `TestStageMediaStateAndForceMute`, `TestModerationMatrix` |
| Reconnect: drop signaling, reconnect, state and tracks recovered | PASS | `TestWebRTCEndToEnd`, `TestPresenceEvents` |

## 9. Environment limitations (with evidence)

- **Dart/Flutter toolchain unavailable.** pub.dev, storage.googleapis.com and
  conda channels are blocked from the build environment. The only Dart binary
  obtainable (from the npm package `sass-embedded-linux-arm64`) is the AOT
  runtime: `dart a.dart` → "is not an AOT snapshot, it cannot be run with
  'dartaotruntime'"; `dart analyze` → same. Flutter verification is therefore
  static (route parity, event set equality, error/disconnect codes, bracket
  balance, test symbol references).
- **Native Node binaries crash in the sandbox** (`Bus error` loading
  `@rolldown/binding-linux-arm64-gnu` and `lightningcss-linux-arm64-gnu`).
  The frontend was bundled in a copy using the WASI rolldown binding with
  minification off; `tsc -b` runs normally. Production CI should run the
  standard `npm run build`.

## 10. Deployment notes

- One backend instance per session's media (SFU state is in memory); on
  start the server reconciles stale connections and open tracks.
- Behind NAT set `MEDIA_PUBLIC_IPS` and open the `MEDIA_UDP_PORT_MIN/MAX`
  range.
- No simulcast; one encoding per track.
- Pre-existing, unrelated: `gofmt` reports two realtime files
  (`realtime/engine/client.go`, `hub.go`) with comment alignment only.

## 11. Manager final table (§27)

| Area | PASS/FAIL | Evidence |
|---|---|---|
| Media architecture | PASS | §3; one `register()`; handler→service→repository per row of the API matrix |
| Database | PASS | migration 014 + `TestMigration014UpgradePath`; fresh-DB boot (58 migrations) |
| Repositories | PASS | session-scoped lookups; F-01, F-09 fixed |
| Services | PASS | 12 unit tests; 28 integration tests; race-clean |
| Admin routes | PASS | 110 routes, all documented, all used or covered by tests; dashboard parity script |
| SDK routes | PASS | 106 routes; JS contract + live inventory test; Flutter static parity 105/105 |
| Auth | PASS | `TestKeyScopes`, `TestTenantIsolation`, `TestParticipantSpoofing`, token unit tests |
| Tenant isolation | PASS | §5 table; SSE tenant test |
| Realtime | PASS | 77/77 events asserted; `media.*` read-only test |
| WebRTC/SFU | PASS | Pion E2E tests (3); race-clean after F-04 |
| Audio | PASS | two-way audio, force-mute drop/recovery, speaking detection |
| Video | PASS | two-way video, hide/revoke, keyframe stats |
| Screen share | PASS | coexistence, revoke keeps camera, permission flow |
| Voice | PASS | `TestVoiceRoom`, `TestVoiceAndQueueMatrix`, audio-only E2E |
| Waiting room | PASS | `TestWaitingRoom` |
| Breakout | PASS | `TestBreakoutRooms`, `TestWebRTCBreakoutIsolation` |
| Moderation | PASS | `TestModerationMatrix`, `TestStageMediaStateAndForceMute`, ranks |
| Attendance | PASS | `TestSpeakerQueueAndAttendance`, `TestPresenceEvents` (F-05) |
| Speaker queue | PASS | `TestSpeakerQueueAndAttendance`, `TestVoiceAndQueueMatrix` |
| Telemetry | PASS | `TestParticipantSpoofing` (proof), validation in `TestMalformedAndForeignIDs` |
| Audit | PASS | audit rows asserted in lifecycle/waiting/stage/moderation tests; event matrix "Persisted Audit" column |
| JS SDK | PASS | 132/132; version 0.4.0 |
| Flutter SDK | PASS (static) | parity scripts; `dart analyze`/`flutter test` pending a Dart toolchain (§9); version 0.4.0 |
| Frontend | PASS | `tsc -b`, bundle, route parity |
| Documentation | PASS | `docs/media.md` (111 entries, generated and checked), API + event matrices, contract |
| Tests | PASS | 41 Go tests + 132 JS tests, 3× stable, race-clean |
| Security | PASS | §5; 13 findings fixed (§7), 0 open critical/high |
| Final audit | PASS | this document |
