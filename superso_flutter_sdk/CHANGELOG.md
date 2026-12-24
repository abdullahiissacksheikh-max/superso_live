# Changelog

## 0.8.0 (unpublished release candidate)

> **Availability on superso.live for 0.8.0:** Auth, Database and Realtime were exercised against `https://api.superso.live` with a pre-release candidate; final acceptance on this release candidate is recorded in the release manifest. Notifications, Payments and AI keep their 0.7.0 behaviour. The 0.8.0 Storage additions need a storage provider configured for the project. The management entrypoint is for trusted developer tooling only, never for applications, and its end-to-end use against superso.live is not yet verified. **Functions are NOT available on superso.live**: the methods are included, but calls fail until a later platform release. **Media is NOT available on superso.live** (calls, SFU rooms, recording, RTMP/SIP ingest, live HLS, Media AI jobs, encrypted media): it is a separate future milestone. Some Media control routes respond with authentication, but transport, recording and processing do not work. Do not build production features on Functions or Media yet. This notice describes superso.live only; it makes no claim that Functions or Media work on self-hosted deployments.

### Core changes

#### Security

- Realtime connection errors and debug logs no longer contain the API key or
  user token. A failed connect now throws `SupersoError` with code
  `REALTIME_CONNECT_FAILED`, and `disconnect()` returns after one.

#### Storage (needs a storage provider configured for the project)

- Add storage.uploads.putPart, complete and abort. Resume via status using the server-selected chunk size. Optional path, tags and metadata accompany creation. Requires the matching resumable Storage API.
- Fix upload `tags`: they were sent as JSON and stored with brackets and quotes.
- Add `storage.files.createToken` (`POST /v1/storage/files/:fileId/tokens`): a time-limited download link for a private file, with optional download limit and IP allow-list. Needs the `storage.manage` policy, which trusted server keys pass by default. Additive; needs a Core that serves `GET /v1/storage/files/download`.

### Trusted developer tooling (new, not for applications)

- Add the `package:superso_flutter_sdk/superso_management.dart` library (`SupersoManagement`) for trusted Dart developer tooling: collections, rules, indexes, policies, enforcement, would-deny evidence, configuration, operations, audit and authorization. It is not exported by the application library, and the web transport rejects. It needs authorized, short-lived, project-bound management credentials from a caller-supplied `ManagementCredentialProvider`; application keys, user tokens and trusted runtime keys are not management authorization. End-to-end use against superso.live is not yet verified for this release.

### Included but NOT available on superso.live

Do not use these in production applications against superso.live.

#### Functions

- Add the five application runtime methods `functions.invoke`, `invokeAsync`, `getExecution`, `getResult` and `cancelExecution`, using the existing shared transport. No management, secret or worker API is exported.
- Preserve accepted versus completed outcomes and successful null output versus terminal execution failures. Require caller-supplied UUID idempotency keys for mutations; do not retry these POST requests automatically.
- Validate UUID paths and bounded, finite JSON input. Client cancellation is separate from explicit server execution cancellation.
- Not available on superso.live: calls fail until a later platform release. Development and Staging acceptance are in progress, and this release makes no Functions availability claim.

#### Media

- Added optional membership proofs to announced keys and a verifyMediaMembership helper. Use a separately pinned Ed25519 issuer and refresh listings before the 30-second proof expires.

- Use sessions.thumbnailUrl for the private poster of a completed video recording.
  Individual exports require a trusted server, capture_id and participant_id.
  Missing consent returns HTTP 404. Only HLS leases are available.

- Use pauseRecording and resumeRecording for session-wide capture controls.
  Supply breakoutRoomId only when controlling an explicit breakout.
  A camera grant uses video or camera. Screen sharing requires screen.
  A live HLS broadcast requires separate live_audio and live_camera grants.
  For the local SIP gateway, grant sip_audio separately. Leg metadata
  reports connected_ms after termination when available.
- Recording controls, AI, RTMP, SIP, consent and lease requests reuse
  the participant proof for the selected session. Speech transcription
  is unavailable. Request summary, moderation or sentiment for text.
  Obtain an HLS lease without a job for livePlaybackUrl. Use playbackUrl
  for completed jobs. Treat the returned URL as a bearer credential.
- AI jobs expose result, metadata, start and failure details. Payload IDs
  use ai_job_id, sip_leg_id and rtmp_source_id. Deduplicate worker events
  with event_id when supplied, then refresh job state using scoped REST.
- MediaFrameCipher protects encoded frames with AES-256-GCM. Provision
  distinct authenticated keys per track, direction and epoch. Refuse calls
  if encoded transforms cannot be attached. The adapter does not perform
  device authentication or establish trust in server-announced keys.

- Use recordingDetails for paused and partial capture flags. recordingStatus
  keeps returning the original boolean. getConsent accepts participantId.
  Connect protect and unprotect to the native encoded-frame adapter.
- Media: reading AI jobs and results needs a session host or trusted server key; job `source_ref` is hidden from other readers.
- Media: add server-side recording (`startRecording`, `stopRecording`, `recordingStatus`, events `recording.started`/`recording.stopped`). Needs a Core with FFmpeg and readable recording storage.
- Media: add AI job processing (`ai.process` / `processAIJob`) and `playbackUrl(leaseToken)` for recordings. A recording lease now sends the stored participant token.
- **Behaviour change in Core:** creating or cancelling processing jobs needs a session host or a trusted server key; listing SIP legs needs a host or trusted server key; a participant may record only their own consent.

## 0.7.0

Additive minor release: eight notification methods for backend SDK routes that had no Flutter method. Same contract as `supersosdk` 0.7.0. No breaking SDK API changes.

Added:

- `notification.queue.retry(id)` → `POST /v1/notifications/queue/:id/retry`. Server-side: needs the project's `notifications.send` policy (for the signed-in user) or a trusted server key.
- `notification.preferences.categories({userId})` → `GET /v1/notifications/preferences/categories` (`List<NotificationPreferenceCategory>`: `key`, `name`, `enabled`). `user_id` is sent only when given; with a signed-in user the backend takes it from the token.
- `notification.preferences.languages()` → `GET /v1/notifications/preferences/languages` (`List<NotificationLanguageOption>`).
- `notification.preferences.preview({userId, channel, category})` → `POST /v1/notifications/preferences/preview` (`NotificationPreferencePreview`: `willReceive`, `blockedBy`, `channels`, `notes`). `userId` is optional as above and omitted when not given.
- `notification.getEventTemplates(id)` → `GET /v1/notifications/events/:id/templates` (`EventTemplateMappingList`: `items`, `total`).
- `notification.testEvent(id, recipientId:, recipientRef:, context:, channels:, dryRun:)` → `POST /v1/notifications/events/:id/test` (returns `NotificationSendResult`, like `trigger`). Server-side (`notifications.send` policy or trusted server key). The backend does not default `dry_run` — pass `dryRun: true` to avoid real delivery.
- `notification.channels.list()` / `.get(NotificationChannel)` → `GET /v1/notifications/channels[/:channel]` (`NotificationChannelDetail`: `channel`, `name`, `description`, `enabled`), new `NotificationChannelsModule`.
- Path segments are encoded; an empty id or `recipientId` fails with `ValidationError` before any request.
- Not added on purpose: the backend compatibility aliases `PUT /events/:id`, `PUT /events/:id/templates`, `GET /inbox/users/:userId` and `GET /preferences/users/:userId`. They duplicate routes the SDK already calls (`PATCH /events/:id`, `PATCH /events/:id/templates`, `GET /inbox?user_id=`, `GET /preferences?user_id=`).

Changed (source-compatible):

- `userId` is now optional for user-scoped preferences and devices and sent only when given: `preferences.get([userId])`, `preferences.update({userId, …})`, `preferences.reset([userId])`, `devices.register({userId, required deviceToken, required platform, …})` and `devices.list({userId})`. With a signed-in user, omit it.
- `devices.update()` / `devices.unregister()` reject an empty, `.` or `..` `deviceId` with `ValidationError` before any request (previously wrapped as `NotificationError`).
- Docs: `preferences.list()` / `listAll()` are project-wide listings for a trusted server key; with a user token use `preferences.get()`.
- Errors (unchanged mapping, now tested): 403 `FORBIDDEN_USER` → `PermissionError`, 403 `TRUSTED_KEY_REQUIRED` → `TrustedKeyRequiredError`, 401 `MISSING_ACCESS_TOKEN` → `UserTokenRequiredError`; 415 `UNSUPPORTED_MEDIA_TYPE` is a `NotificationError` with `status` 415 and `backendCode` set.

Security notes (backend behaviour):
- **Notification preferences and devices** are user-scoped like the inbox. With a signed-in user the user id comes from the access token; a different `user_id` → 403 `FORBIDDEN_USER`, and another user's device → 404. Without a token a trusted server key may name any user. `GET /preferences/all` (project-wide) needs a trusted server key (403 `TRUSTED_KEY_REQUIRED`). Request bodies must be JSON objects (otherwise 415 `UNSUPPORTED_MEDIA_TYPE`; the SDK always sends JSON).
- **Applies even in report-only projects:** `FORBIDDEN_USER`, `TRUSTED_KEY_REQUIRED` for a signed-in (non-trusted) caller of `preferences/all`, and the 415. Only key-only calls without a user token depend on the enforcement mode: report-only projects continue (logged, `X-Superso-Policy: would-deny notifications.user_data`); enforced projects answer 401 `MISSING_ACCESS_TOKEN` (or 403 `TRUSTED_KEY_REQUIRED` for project-wide lists).
- **Payments:** reading a user's payment (`transaction`, `status`, Stripe `paymentIntents.get`, `customers.get`) requires that user's access token or a trusted / `payments:server` key. A public key without a user token now gets 404 for a user's payment (the 0.5.4 key-only transition reads are removed).

## 0.6.0

Minor release for the backend authorization layer (ARCH-08: project policies, application-owned roles, trusted server keys). Same contract as `supersosdk` 0.6.0. Requires a backend with ARCH-08 deployed.

Breaking:

- **Strict base URL:** a `baseUrl` without an API version segment (`https://api.superso.live`) now throws `ConfigurationError` (a `ValidationError`) instead of logging a warning, and payment/Stripe requests no longer get `/v1` added for such a base. `allowUnversionedBaseUrl: true` (on `Superso` / `SupersoConfig`) is an explicit opt-out for a reverse proxy that adds the version itself; the base is then used exactly as given.
- **Removed** `notification.queue.get/history/statistics/worker` and `notification.logs()` (deprecated in 0.5.3; dashboard-only, they never reached an SDK route).
- **Typed errors:** 403 `POLICY_DENIED` is now `PolicyDeniedError`, 403 `TRUSTED_KEY_REQUIRED` is `TrustedKeyRequiredError` (both `PermissionError` subclasses), 401 `MISSING_ACCESS_TOKEN` is `UserTokenRequiredError` (an `AuthenticationError`). `code`, `status`, `details` and `backendCode` are unchanged, so `on PermissionError` / `on AuthenticationError` handlers keep working; only exact `runtimeType` comparisons change. `errorFromResponse` takes an optional fourth `backendCode` argument.
- **Behaviour of the backend (not the SDK) that apps will see:** the notification inbox belongs to the signed-in user (a different `userId` → 403 `FORBIDDEN_USER`; key-only `inbox.listAll()` → `TrustedKeyRequiredError`; in enforced projects key-only inbox calls → `UserTokenRequiredError`); `auth.users.*` and notification send/broadcast/trigger/schedules need a policy or a trusted key.

- **Backend behaviour (since backend 20b7625):** SDK collection rename/delete need the `database.manage` policy or a trusted server key; once a project is enforced (new projects are; existing projects start report-only) key-only notification send, storage writes/management and AI chat are denied; `storage.write` and `ai.chat` default to a signed-in user.

Added:

- `auth.users.create(CreateUserRequest(email:, phone:, fullName:, password:, metadata:))` → `POST /v1/users`. For a signed-in app admin allowed by the project's `users.create` policy, or a trusted server key (legacy `users:admin` keys keep working). Without `email` or `phone` it fails with `ValidationError` before any request.
- `auth.devices.list()`, `trust(id)`, `untrust(id)` (`/v1/auth/devices*`, signed-in user) and the `AuthDevice` model.
- `PolicyDeniedError.policy` (from `error.details.policy`), `AuthorizationErrorCodes` (`POLICY_DENIED`, `TRUSTED_KEY_REQUIRED`, `MISSING_ACCESS_TOKEN`, `POLICY_UNAVAILABLE`, `FORBIDDEN_USER`, `USER_ID_REQUIRED`, `ROLE_SOURCE_NOT_PROTECTED`, `ROLE_SOURCE_IN_USE`, plus `all`) and `isAuthorizationPolicyError(error)` (true for `PolicyDeniedError`, `TrustedKeyRequiredError`, `UserTokenRequiredError` and a 503 `POLICY_UNAVAILABLE`). `POLICY_UNAVAILABLE` stays a `ServerError`. The typed errors pass through the Notification, Storage, AI and Payment wrappers unchanged.
- Notification inbox: `readAll`, `archiveAll`, `deleteAll` take an optional `userId` (omit it for the signed-in user; source-compatible); every inbox `userId` is documented as optional.
- Notification, AI and Storage errors now keep `backendCode` when re-wrapped (e.g. `USER_ID_REQUIRED`). `POLICY_UNAVAILABLE` (503) passes through every module wrapper, Media included, as `ServerError`; Media now also passes `PermissionError` through.
- Payments: own-transaction read semantics documented (a signed-in user sees only their own payments; key-only reads of a user's payment are deprecated server-side); server-only operations also accept a signed-in user allowed by `payments.merchant`.

Migration:

1. Use `baseUrl: 'https://api.superso.live/v1'` (one client for every module). Apps that kept an origin-only base for payments must switch to the versioned base.
2. Replace calls to the removed queue/logs methods: they always failed; queue statistics and delivery logs are in the dashboard.
3. Sign the user in before inbox calls and drop `userId` (`inbox.list()`, `inbox.readAll()`); keep `userId` only on your server with a trusted key.
4. Move user administration either to your server (trusted key) or to signed-in app admins via the `users.*` policies; catch `PolicyDeniedError` for denials.

## 0.5.4

Backward-compatible additions for the backend payment hardening (ARCH-07). Requires a backend with ARCH-07 deployed; against an older backend the new fields and header are ignored.

- **Trusted amounts:** `purchase`, `preauthorize`, `hpp.purchase` and `stripe.createPaymentIntent` accept `order: PaymentOrderRef(collection:, docId:)`. The server reads the price from that database document (the collection must deny writes to end users) and ignores the client amount; `amount`/`amountMinor` become optional when `order` is given.
- **Idempotency:** `purchase`, `preauthorize`, `reversal`, `commit`, `cancel`, `hpp.purchase`, `hpp.refund`, `stripe.createPaymentIntent` and `stripe.createRefund` accept `idempotencyKey` (sent as `Idempotency-Key`); the backend uses it for refund, reversal, commit, cancel and Stripe refunds — reuse it to retry one of those safely. `stripe.createRefund` sends a new key per call when none is given, so two partial refunds of one order are never merged. Purchases are de-duplicated by `referenceId`; `PaymentResult.idempotentReplay` is `true` for a stored result. A reference reused for a different request (other user, amount, currency or phone) fails with `409 IDEMPOTENCY_KEY_REUSED`; an HPP retry returns the same `hppUrl`.
- **Server-only operations:** refunds, reversals, commit, cancel and Stripe capture/cancel/refund need a server key with the `payments:server` scope; other keys get `403 TRUSTED_KEY_REQUIRED`. Never call them from an app.
- **Errors:** new `PaymentErrorCodes` constants for `SupersoError.backendCode`. Payment errors re-wrapped as `PaymentError` now keep `backendCode`, and a 422 carrying a payment rule code (`REFUND_EXCEEDS_ORIGINAL`, `ORDER_NOT_PAYABLE`, …) is a `PaymentError`, not `GatewayNotConfiguredError`.
- **Reads:** a signed-in user never sees another user's payment; non-server keys get a masked phone and no provider raw data. Reading a user's payment with a key and no user token is deprecated and will need a `payments:server` key in 0.6.0.

## 0.5.3

Backward-compatible fixes (ARCH-05). Canonical configuration: one client with `baseUrl: 'https://api.superso.live/v1'` and your project API key.

- **Payments:** Flutter payment paths were already correct; with an unversioned base, payment/Stripe requests now keep `/v1` (same rule as the JavaScript SDK).
- **Base URL validation:** the base is trimmed and normalized; invalid values (no http/https, no host, credentials, query, fragment, empty/`.`/`..` segments, repeated version segments) throw `ConfigurationError` (a `ValidationError`). A base without a version segment logs a warning through the configured logger and will be rejected in 0.6.0.
- **Ids encoded:** user and database ids are percent-encoded; empty, `.` and `..` ids are rejected with `ValidationError`.
- **Dashboard-only methods deprecated:** `notification.queue.get/statistics/worker/history` and `notification.logs()` called routes that do not exist on the SDK API; they now reject with `UnsupportedOperationError` without a request and will be removed in 0.6.0.
- **Payment reference:** `purchase` and `hpp.purchase` require `referenceId` or `invoiceId`, `preauthorize` requires `referenceId` (the backend always required them).
- **Errors:** `backendCode` and `retryAfterSeconds` now read the real envelope (`error.code`, `error.retry_after`); new `requiredPermission`.
- **Inbox click:** `notification.inbox.click()` now sends `POST` (it sent `PATCH`, which the backend rejects).
- `SupersoError.details` keeps its 0.5.2 shape.

## 0.5.2 (published 2026-12-07)

- Add `auth.google` / `auth.facebook` `start()` and `complete()` (redirect handoff with PKCE S256), `Pkce` helpers (the app supplies SHA-256), and `RequestOptions.disableRetry`. Neither OAuth call is retried. Requires the matching backend endpoints.
- Deprecate `signInUrl()`: it cannot work.
- Examples show the `superso_` API key prefix. No SDK code change; earlier `sp_` keys keep working.

- Add optional project metadata to registration, first-time phone login, and profile updates; decode optional user metadata and owner-managed role labels.
- Allow passwordless `auth.email.change` for a phone-only account after recent server-verified sign-in. Password accounts still need their current password; confirmation still requires the actor-bound email OTP.
- Expose `backendCode` and `retryAfterSeconds` on policy errors. No automatic retry of OTP or credential requests was added.
- `/v1/users/*` requires a separate `users:admin` project key plus the matching action permission. Store this key only on a trusted server, never in Flutter/mobile code.
- Unpublished candidate; do not use against the existing production backend until Auth vNext is deployed and verified.

All notable changes to `superso_flutter_sdk` are documented in this file.

## 0.5.1

- Update the hosted API URL in the quick start, API documentation, and example
  to `https://api.superso.live/v1`.
- Allow the example to use a local or custom API base through
  `--dart-define=SUPERSO_API_BASE_URL=...`.
- No change to the SDK's required `baseUrl`, public API, or transport behavior.

## 0.5.0

Minor release mirroring `supersosdk` 0.5.0: additive Media APIs plus fixes. One observable behaviour change — `ValidationError.status` reports 422 for a backend 422 (see Migration).

Added:

- `parseRemoteStreamId(streamId)` / `RemoteStreamIdentity` / `RemoteStreamKind` / `mediaScreenStreamSuffix`: the SFU forwards every track in a MediaStream whose id is the publisher's participant id (`<participant_id>`; screen share `<participant_id>-screen`). In `flutter_webrtc`'s `onTrack`, `parseRemoteStreamId(event.streams.first.id)` resolves the owner with no REST lookup.
- `MediaDisconnectCodes.superseded` (`MEDIA_SUPERSEDED`): a newer connection of the same participant+role replaced this one; `decideSignalingReconnect` returns `SignalingReconnectAction.none`.
- Media-state control lifecycle (`media_state_control.dart`, twin of `supersosdk` `src/media/controls.ts`): `MediaStateControl`, `MediaServerState` (+ `microphone` / `camera` / `screenShare` / `hostMute` row mappers), `MediaControlSnapshot`, `ScreenShareLifecycle` (with `ScreenShareLifecycleDeps` platform glue), `ServerConfirmation`, `SerialTask`. Purely client-side: no new endpoint or event. Screen capture itself is the app's (flutter_webrtc) and platform-dependent.

Backend (no SDK change): the SFU now answers a publisher re-offer with RFC 3264-compatible directions (`inactive` for an m-line the client stopped sending on), so flutter_webrtc no longer rejects the answer after a screen share is stopped with `removeTrack`.

Fixed:

- `Superso(httpClient: ...)`: an injected client's `config` is now the instance's `config`, so `setAccessToken()` / token capture reach the injected client (previously a second, unrelated config was built).
- `ValidationError.status` is now the real HTTP status (400 or 422), so `PaymentModule` maps a backend 422 to `GatewayNotConfiguredError` as documented.

Migration: code that tested `error.status == 400` to detect a backend 422 must test `error is ValidationError` (or `status == 422`). Apps that mapped remote tracks to people via the device-chosen stream id must switch to `parseRemoteStreamId`.

## 0.4.0

**Media Engine v0.4.0 contract**, mirroring `supersosdk` 0.4.0. `lib/src/media` now maps 1:1 onto `backend/internal/modules/media/api/routes.go` (SDK router `/v1/media`): every one of the 105 REST routes has exactly one SDK method and every SDK method has a registered route. Breaking for Media callers.

Added:

- Participant tokens (`MediaParticipantTokens`): `sessions.join()` / `voiceRooms.join()` store the issued token; participant-scoped calls send it as `X-Media-Participant-Token`; signaling sends it as `participant_token`; `join()` resumes with it.
- Sessions: `update()`, `join()`, `getParticipant()`, `leave()`, `updateMediaState()`, `timeline()`, `tracks()`, `speakers()`, `cancel()`; permissions `listRequests()` / `audit()`; participant list filters and the `{items,total,limit,offset,has_more}` page envelope (`MediaPage`).
- Moderation: the full host set incl. `forceMute`, `clearForceMute`, `assignRole`, `kick`, `ban`; permissions: request/cancel/accept/decline/stop-screen-share self-service returning `{participant, request?}`.
- Voice rooms: `update()`, `transferHost()`, `join()`, raise/lower hand and every host action.
- Waiting room (`queue`, `status`, `admit`, `reject`, `ban`, `admitAll`), breakout rooms (full host set incl. `closeAll`, `returnToMain`), speaker queue and attendance modules.
- Signaling: `ready` metadata, `track_info`, `disconnect` frames with the v0.4.0 reconnect rules (no reconnect after `MEDIA_KICKED`/`MEDIA_BANNED`/`MEDIA_SESSION_ENDED`/`MEDIA_LEFT`; breakout re-routing on `MEDIA_BREAKOUT_MOVED`/`MEDIA_BREAKOUT_CLOSED`).
- Events: `MediaEvents.all` equals the backend `AllEvents` (77 names, incl. the nine permission decisions in `MediaEvents.permissionDecisions`).
- Errors carry the backend `MEDIA_*` code (`MediaErrorCodes`); `MEDIA_NOT_HOST` / `MEDIA_INSUFFICIENT_RANK` raise `HostAuthorizationError`.

Changed:

- `permissions.cancelRequest()` rejects `MediaRequestType.speaking` (legacy value only).

Removed:

- `MediaClassroomModule` (use attendance / speaker queue), session-level raise/lower hand and `requestScreenShare` (use the permission self-service calls), waiting-room enqueue (use `join`), stage-v007 events (`stage.*`), `classroom.*` events, `publisher_joined`, `subscriber_joined`, `permissions_updated`, `participant_permission_updated`; settings `simulcast_enabled`, `adaptive_bitrate_enabled`; removed session fields (`reactions_enabled`, `polls_enabled`, `classroom_mode`, `stage_locked`, `speaker_timer_seconds`, `spatial_audio_enabled`).

Verification note: no Dart/Flutter toolchain could be installed in the build environment (see `docs/internal/MEDIA_ENGINE_FINAL_AUDIT.md`); route and event parity were verified by static analysis against the backend route inventory, and `dart analyze` / `flutter test` must be run before publishing.

## 0.3.12

**Public Media endpoint synchronization audit**, mirroring `supersosdk` 0.3.12. Every active Media feature's documented endpoint set was inventoried against `docs/media.md`, the backend routers, and this SDK. One real gap was found and fixed; everything else already matched exactly.

Added:

- `MediaSessionsModule.speakers(sessionId)` — `GET /v1/media/sessions/:sessionId/speakers` (docs §19 "Active Speaker Detection"), exposed as `superso.media.sessions.speakers(sessionId)`. This route was always documented as an SDK (`X-API-Key`) endpoint but the backend only ever registered it on the Admin-JWT router; the Flutter SDK simply had no method for it. The backend gap is now closed (`SDKHandler.GetActiveSpeakers`, delegating to the same, already-implemented `MediaServices.GetActiveSpeakers`), so this is now a real, working call returning `List<MediaParticipant>`.

No routes were removed, renamed, or rerouted through the Admin API. No other gaps were found — every other documented Video/Audio/Voice Room/Screen Share/Participant/Moderation/Waiting Room/Stage/Permission/Breakout Room/Speaker Queue/Analytics/Telemetry endpoint already had a corresponding, correctly-scoped (non-Admin-coupled) SDK method.

## 0.3.11

**Feature removal — Classroom, Polls, Whiteboard, Reactions, Chat, and Webhooks were removed from Media Core**, mirroring `supersosdk` 0.3.11. See `docs/media.md` for the full removal record. This is a breaking change for any caller using the removed methods/event names; there are no replacement endpoints.

Removed from `MediaClassroomModule` (`superso.media.classroom`):

- `sendReaction()`, `reactionSummary()`, `createPoll()`, `listPolls()`, `vote()`, `pollResults()`, `raiseHand()`, `lowerHand()` — the backend Admin routes and SDK routes backing these were removed. The module now exposes only its still-supported subset: `attendanceSummary()`, `listSpeakerQueue()`, `joinSpeakerQueue()`, `leaveSpeakerQueue()` (class kept as `MediaClassroomModule`, not renamed).

Removed from `MediaClassroomEvents`:

- `reaction`, `pollCreated`, `pollActivated`, `pollEnded`, `pollResults`, `pollVoteReceived`, `handRaised`, `handLowered`, `stageLocked`, `stageUnlocked`.

Unaffected (kept as-is): `attendanceJoined`, `attendanceLeft`, `speakerPromoted`, `speakerDone`, `speakerQueueUpdated`, `roleChanged`, `forceMuted`, `forceMuteCleared` — these back still-active Attendance, Speaker Queue, and SDK Moderation functionality. `MediaStageEvents.handRaised`/`handLowered` and `MediaVoiceRoomEvents.handRaised`/`handLowered` are unrelated, unaffected features. The Flutter SDK never implemented Webhooks, Chat, or Whiteboard client methods, so there is no other SDK-facing change for those three features.

## 0.3.10

Analytics + Telemetry audit, mirroring `supersosdk` 0.3.10.

`MediaSessionsModule.timeline()`/`.tracks()`, `MediaModule.usage()`, and
`MediaParticipantsModule.pushTelemetry()` were verified against the real
backend and found route-complete, matching the same
`GET /usage`/`GET /sessions/:id/timeline`/`PATCH /participants/:id/telemetry`
contract as the JS SDK. `timeline()`/`tracks()`/`usage()` already use this
SDK's established `List<MediaResource>` pattern (real data accessible via
`.raw` alongside typed getters), consistent with every other list endpoint
here — no change needed there.

### Fixed

- `pushTelemetry()` previously discarded the entire response body
  (`ApiResponse<void>`, `decoder: (_) {}`), even though docs/media.md §25
  documents the server as returning "the full updated participant object"
  — the same response `supersosdk`'s `telemetry.push()` already surfaces as
  a `MediaParticipant`. There was no way to read the just-recomputed
  `connection_score`/`network_quality` without an extra, separate `get()`
  call. Now returns `ApiResponse<MediaParticipant>`, decoded with the same
  `_participant` decoder `get()` already uses.

## 0.3.9

Speaker Queue + Attendance audit, mirroring `supersosdk` 0.3.9. No code
changes were required in this SDK.

`MediaClassroomModule.listSpeakerQueue()`/`joinSpeakerQueue()`/
`leaveSpeakerQueue()`/`attendanceSummary()` were verified against the real
backend and found route-complete, matching the exact same
`GET/POST/DELETE .../speaker-queue` and `GET .../attendance` contract as
the JS SDK.

The response-shape bug fixed in `supersosdk` 0.3.9 (bare-array responses
mistyped as `{ queue: [...] }` / `{ summary: [...] }`) does not affect this
SDK: `_resourceList`'s decoder already checks `data is List<dynamic>`
before falling back to a keyed wrapper, so it has always decoded these
bare-array responses correctly.

## 0.3.8

Breakout Rooms + Classroom audit, mirroring `supersosdk` 0.3.8.
`MediaRoomsModule`'s 2 breakout-room routes and `MediaClassroomModule`'s 12
Classroom Engine routes were verified against the real backend and found
route-complete — all use the generic `MediaResource` wrapper for breakout
rooms (an established, pre-existing pattern; no incorrect typed fields to
fix there, unlike the JS SDK's dedicated `BreakoutRoom` interface).

### Fixed

- `MediaClassroomModule.raiseHand()`/`lowerHand()` declared and decoded
  their response as [MediaParticipant] — but the backend's
  `SDKClassroomHandler.RaiseHandV7`/`LowerHandV7` respond with `data: null`.
  Every call silently produced an empty-shell participant (`id: ''`, every
  other field `null`) instead of reflecting the real (empty) response.
  Changed both methods' return type to `Future<ApiResponse<void>>`, matching
  `supersosdk`'s `classroom.raiseHand()`/`lowerHand()`, which already
  correctly returned `Promise<void>`.

### Added

- `MediaSession` gained the ten Enterprise v7 classroom-configuration
  fields (`sessionMode`, `classroomMode`, `attendanceEnabled`,
  `reactionsEnabled`, `pollsEnabled`, `stageLocked`, `speakerTimerSeconds`,
  `allowSelfUnmute`, `topic`, `spatialAudioEnabled`) for parity with
  `supersosdk`'s `MediaSession` interface, which already declared these.
  The backend previously never returned any of these fields on a session
  response at all (see the backend note below) — `stageLocked` in
  particular is actively written by `classroom.lockStage`/`unlockStage`,
  so a host locking the stage had no way to read that state back through
  any session fetch on either SDK.

### Backend note (not a Flutter SDK change)

`repository.GetSession`/`ListSessions` never selected the ten
`live_sessions` classroom-configuration columns back out of the database,
and `dto.SessionResponse` never carried them, so no session response from
the Admin API or the SDK API included them — regardless of their real
value in the database. Fixed on the backend; both SDKs now correctly
receive these fields.

## 0.3.7

Stage + Permission Engine audit, mirroring `supersosdk` 0.3.7.
`MediaModerationModule`'s stage self-service methods and
`MediaPermissionsModule`'s six Permission Engine methods were verified
against the real backend routes and found route-complete. Two real bugs
found and fixed, plus the same three missing dotted stage events added to
`supersosdk` 0.3.7 (this SDK already had zero of the three, unlike the JS
SDK which was missing only two — this codebase never had `stage.hand_raised`
paired correctly with a `hand_lowered`, nor either invite event).

### Fixed

- `MediaPermissionsModule.requestCamera()`/`requestMicrophone()`/
  `requestScreen()` declared and decoded their response as
  [MediaParticipant] — but the backend's `RequestCamera`/`RequestMicrophone`/
  `RequestScreen` handlers actually respond with a `PermissionRequestResponse`
  (a request record: `id`, `request_type`, `status`, `reason`, `reviewed_by`,
  `reviewed_at`, `expires_at`, `created_at`, `updated_at` — a completely
  different shape). Every call to these three methods was silently decoding
  the wrong type. Added a new `PermissionRequest` model
  (`lib/src/media/media_types.dart`, mirroring `supersosdk`'s `PermissionRequest`
  interface exactly) and changed these three methods' return type to
  `Future<ApiResponse<PermissionRequest>>`.

### Added

- `MediaStageEvents.handLowered` (`'stage.hand_lowered'`),
  `.inviteAccepted` (`'stage.invite_accepted'`), `.inviteDeclined`
  (`'stage.invite_declined'`) — all three are real, dispatched events this
  catalogue was missing entirely.
- `PermissionRequest` class (`lib/src/media/media_types.dart`).

## 0.3.6

Moderation + Waiting Room audit, mirroring `supersosdk` 0.3.6.
`MediaModerationModule` (approve/reject/revoke camera/microphone/screen,
mute/unmute/forceMute/clearForceMute, hideVideo/showVideo,
pin/unpin/spotlight/unspotlight, the stage actions, promote/demote,
assignRole) and `kick` on the participants API were verified against the
real Go route registration and found complete and correct. The Waiting
Room's two SDK methods (`enqueueWaitingRoom`, `getWaitingRoomEntry`) were
verified to correctly and deliberately omit the Admin-JWT-only management
actions, matching `docs/media.md` exactly.

Two real gaps, both event-catalogue accuracy, neither a route change —
identical in nature to the two found in `supersosdk` 0.3.6:

1. `MediaParticipantEvents.updated` (`participant_updated`) was modeled but
   never actually broadcast by any backend code — checked every
   `broadcastMedia`/`permEvent`/`stageEvent` call site to confirm. Removed.
2. The backend's `KickParticipant` was fixed (this release's backend
   change, see the platform-level notes) to finally broadcast
   `participant_kicked` — a name this catalogue did not yet have. Added as
   `MediaParticipantEvents.kicked`.

### Added

- `MediaParticipantEvents.kicked` (`'participant_kicked'`).

### Removed

- `MediaParticipantEvents.updated` (`'participant_updated'`) — never
  dispatched by the backend. Each moderation action already emits its own
  specifically-named event (`muted`, `pinned`, `videoHidden`, `kicked`,
  ...); there was never a generic catch-all.

## 0.3.5

Voice Rooms + Screen Share audit, mirroring `supersosdk` 0.3.5. Both
features' REST/SDK route coverage were already complete and correct
(`MediaVoiceRoomsModule` and the screen-share methods on
`MediaPermissionsModule`/`MediaModerationModule` already matched the real
backend routes exactly, including correctly omitting the Admin-JWT-only
Voice Room moderation and screen-share-approval actions this SDK's API key
cannot reach). Two real bugs and one real gap were found and fixed, all in
`MediaParticipant`.

### Fixed

- `MediaParticipant.handRaised` read a `hand_raised` JSON key that does not
  exist in any real backend response (docs/media.md §14.7: the field is
  `hand_raised_at`, a nullable timestamp) — every decoded participant had
  `handRaised == null` regardless of actual state. Now derived from
  `hand_raised_at != null`, and the raw timestamp is exposed as the new
  `handRaisedAt` field.
- `MediaParticipant.screenSharing` read a `screen_sharing` JSON key that
  does not exist — the real field is `screen_share_active`. Every decoded
  participant had `screenSharing == null` regardless of actual state.

### Added

- `MediaParticipant.isSpeaking`, `.audioLevel`, `.lastSpokeAt`,
  `.totalSpokeSec` (Voice Rooms, docs/media.md §14.7) — previously only
  reachable via `.raw`.
- `MediaParticipant.screenPermission`, `.screenRequestedAt`,
  `.screenStartedAt` (Screen Share) — previously only reachable via `.raw`.
- `stage.screen_share_requested`, `.screenShareApproved`,
  `.screenShareRejected`, `.screenShareRevoked`, `.screenShareStopped` to
  `MediaStageEvents` (`media_events.dart`) — real, broadcast events
  (`stageEvent()` in `service/media_services.go`) that neither SDK
  previously modeled, even though `docs/media.md` already documented them.

## 0.3.4

Video/Audio completeness: adds the raw WebRTC signaling transport
(`GET /v1/media/signal`) that was entirely absent from this SDK's Media
module. Every other piece of the documented Video/Audio contract (session
lifecycle, participants, permissions, moderation, telemetry, voice rooms)
was already implemented and unaffected; this release closes the one real
gap found in a full audit against `docs/media.md` and `supersosdk`
(mirrored 1:1 from its `signaling.ts`/`connection.ts`/`websocket.ts`,
`publishers.ts`, `subscribers.ts`).

This is signaling-transport-only, exactly like `supersosdk`: no WebRTC
media-capture engine (no `RTCPeerConnection`, no camera/microphone capture)
is bundled. The host Flutter application supplies its own WebRTC plugin
(e.g. `flutter_webrtc`) and wires its offer/answer/ICE-candidate calls
through the connection this module returns — no new package dependency was
added.

### Added

- `lib/src/media/media_signaling.dart` (new file):
  - `SignalingRole` enum (`publisher`/`subscriber`).
  - `IceServerConfig`, `IceCandidatePayload`, `SessionDescriptionPayload`,
    `MediaSignalingReady`, `MediaSignalingError`, `MediaSignalingInfo`
    models — Dart port of `supersosdk/src/media/types.ts`'s signaling
    section.
  - `MediaSignalingConnection` — the connection class itself. Exchanges
    `ready`/`offer`/`answer`/`ice_candidate`/`ping`/`pong`/`error` frames
    over the shared `RealtimeSocket` transport, reconnects automatically
    with the documented exponential backoff (100ms→200ms→...→30s cap), and
    exposes `onReady` (carrying the `ice_servers` the docs require the
    peer connection be configured with — see the `docs/media.md` fixes
    below), `onOffer`, `onAnswer`, `onIceCandidate`, `onParticipantJoined`,
    `onParticipantLeft`, `onSessionEnded`, `onError`, `onAuthMissing`,
    `connectionState`, `state`, `isConnected`, `info()`, `sendOffer()`,
    `sendAnswer()`, `sendIceCandidate()`, `restartIce()`, `disconnect()`,
    `dispose()`.
- `MediaModule.publishers` (`MediaPublishersModule`) and
  `MediaModule.subscribers` (`MediaSubscribersModule`) — each own a
  `MediaSignalingConnection` and expose `join(sessionId)` /  `leave()`,
  matching `supersosdk`'s `media.publishers`/`media.subscribers`.
- `MediaModule.websocket` — an independent `MediaSignalingConnection` for
  opening a raw signaling connection directly with either role, matching
  `supersosdk`'s `media.websocket`.
- `RealtimeSocket.reconnectAttempts` (`lib/src/realtime/realtime_socket.dart`)
  — a small additive getter needed by `MediaSignalingInfo`; no existing
  behavior changed.

### Fixed (documentation only — no other SDK code affected)

- `docs/media.md` §24.1 "Message Protocol": added the `ready` message (the
  backend has always sent it immediately after connect — `engine/signaling.go`
  — but no SDK and no version of this document ever modeled it, so neither
  SDK exposed the ICE server list the docs' own "Locked Systems" section
  requires the peer connection be configured with). Also removed the false
  claim that `participant_joined`/`participant_left`/`session_ended` are
  sent over this socket — they are not; that lifecycle is delivered on the
  separate `media.<sessionId>` Realtime channel (§24.2), which every SDK
  already correctly subscribes to.
- `docs/media.md` §24.2 "Enterprise Events": replaced a stale dotted-name
  event table (`participant.joined`, `session.started`, `active_speaker`,
  `hand_raised`, `spotlight_on`, ...) that predated both SDKs' own v0.3.0
  event-name corrections (see `supersosdk`'s `events.ts` — every one of
  those dotted names was already documented there as fictitious) with the
  real, underscore-separated names both SDKs have used correctly all along.
- `docs/media.md` §12/§13: updated the publisher/subscriber signaling
  diagrams to show the `ready` step before the offer/answer exchange.

## 0.3.3

Media cleanup: removes obsolete Invitations, Share Links, Lobby Chat, Session
Chat, and Whiteboard APIs from the Media module, mirroring `supersosdk` 0.3.3
exactly. These features are being retired platform-wide; the backend no
longer serves their endpoints. All other Media/Live Classroom functionality
(sessions, participants, publishers, subscribers, voice rooms, breakout
rooms, waiting room, tracks, devices, analytics, usage, audit logs, media
settings, reactions, polls, attendance, speaker queue, stage
invite/accept/decline, moderation, and classroom controls) is unchanged.

### Removed

- `MediaWhiteboardModule` (`superso.media.whiteboard`) and its ten methods —
  `start()`, `getActive()`, `end()`, `updatePermissions()`, `clear()`,
  `listActions()`, `draw()`, `addShape()`, `addText()`, `erase()`, `undo()`,
  `redo()`, `sendPointer()`.
- `MediaInvitesModule` (`superso.media.invites`) and its five methods —
  `create()`, `createLink()`, `validate()`, `accept()`, `resolveLink()`.
- `MediaClassroomModule.sendChatMessage()` and `.listChat()` (Session Chat).
- `MediaRoomsModule.listLobbyChat()` and `.sendLobbyMessage()` (Lobby Chat).
- Models: `WhiteboardSession`, `WhiteboardAction`, `WhiteboardActionLog`
  (`lib/src/media/media_types.dart`).
- `WhiteboardPermissionError` (`lib/src/media/media_module.dart`); the
  `WHITEBOARD_DRAW_NOT_PERMITTED` special case in `withMediaErrors()` is gone
  along with it.
- `MediaEvent.asWhiteboardAction` getter.
- Event catalogues: `MediaWhiteboardEvents` (entire class); the five
  `classroom.chat_message*` entries from `MediaClassroomEvents`; the three
  `lobby.*` entries from `MediaRoomEvents` (`lib/src/media/media_events.dart`).
- `MediaModule.whiteboard` and `MediaModule.invites` fields.

This does **not** touch `acceptStageInvite()` / `declineStageInvite()` /
`inviteToStage()` (the unrelated "invite a participant onto the stage"
raise-hand flow), `MediaSession.joinToken` (the unrelated per-session
identity token), or any other working Media API.

## 0.3.2

Notification Event Engine completion: mirrors `supersosdk` 0.3.2 exactly. See
`docs/notification.md`'s "Events" section for the full reference.

> Note: the originating spec for this release called for a bump to `0.3.1`,
> but that version number was already used by the OTP migration entry below.
> This release is `0.3.2` instead so no history is overwritten.

### Added

- `NotificationModule.createEvent()` / `.updateEvent()` / `.deleteEvent()` /
  `.listEvents()` / `.getEvent()` / `.mapTemplates()` / `.updateStatus()` /
  `.triggerEvent()` (alias of `.trigger()`) — flat, Event-suffixed methods,
  backed by a new internal `EventsModule` (`lib/src/notification/notification_module.dart`).
  Not exposed as a public `.events` property, matching how `send()`/
  `broadcast()`/`trigger()` are flat methods rather than submodules — this
  mirrors `supersosdk`'s `NotificationEventsModule` exposure exactly.
- `NotificationModule.getEventHistory(id)` — the backend's `GET
  /notifications/events/:id/history` endpoint is new in this release; this
  method did not previously exist because the endpoint didn't either.
- `NotificationEvent`, `EventTemplateMapping`, `NotificationEventPage`, and
  `EventHistoryResult` models in `lib/src/notification/notification_types.dart`.
- `EventError` in `lib/src/notification/notification_module.dart`.

### Changed

- Template mapping is now optional when creating or updating an event
  (`createEvent(eventKey: ..., name: ...)` with no `templates` is valid — map
  channels later with `mapTemplates()`). Only `trigger()`/`triggerEvent()`
  still requires at least one mapping, throwing `EventError`/`TriggerError`
  (HTTP 422, `event_no_templates`) if none exist.

## 0.3.1

Backend upgrade: Email Verification and Password Reset are now exclusively
OTP-based across the whole platform (backend, both SDKs, Admin Dashboard).
See the backend and `supersosdk` changelogs for the full account of what
changed there.

### Audit — no SDK code changes required

`lib/src/auth` was audited end-to-end against this migration and found to
already be fully OTP-first, mirroring `supersosdk/src/auth` exactly:

- `EmailModule.sendVerification` / `EmailModule.verify` — always sent and
  validated a numeric code; there was never a link-based variant anywhere in
  this package.
- `PasswordModule.forgot` / `PasswordModule.reset` — `reset()` has always
  taken a `code` parameter, never a reset token or callback URL.

No `link`, `token`, or callback-URL concept exists anywhere under `lib/src/auth`
(verified by search). The retired backend flow
(`POST /auth/email/verify-link`, `AuthSettings.VerificationMethod`) was never
reachable through this SDK and required no client-side removal.

### Changed

- Doc comments on `EmailModule.sendVerification`/`verify` and
  `PasswordModule.forgot` now state explicitly that these flows are OTP-only.
- Version bumped to `0.3.1` to track the platform-wide OTP migration and stay
  aligned with `supersosdk`, even though this package's public API and
  behavior are unchanged.

## 0.3.0+1

Publishability pass. No API changes, no functionality removed.

### Fixed — compile errors

- **Parser failure in `media_module.dart` and `realtime_types.dart`.**
  `data is Map<String, dynamic> ? a : b` is genuinely ambiguous to the Dart
  parser: it reads `Map<String, dynamic>?` as a nullable type and then fails on
  the rest of the conditional, cascading into `expected ':'`,
  `missing_identifier`, and `non_bool_condition`. Both `dataAsMap` getters are
  now written as blocks with a promoted local.
- **`realtime_module.dart` used `SupersoError` without importing it.**
- **`realtime_socket.dart` used pattern-matching (`if (x case final String y
  when ...)`) inside a map literal.** Rewritten as plain null checks — the
  behaviour is identical and it removes any dependency on pattern support.
- **`NotificationSchedule` declared `this.createdAt` / `this.updatedAt` in its
  constructor with no matching fields.** Fields added.
- **`notification_module.dart` called `Iterable.firstOrNull`**, which lives in
  `package:collection`, not `dart:core`. Replaced with an explicit loop, so no
  new dependency was needed.
- **`storage_module.dart` called `Stream.whereType`**, which does not exist —
  `whereType` is on `Iterable`. Replaced with `where` + `map`.
- **Bare `const {}` literals** replaced with `const <String, dynamic>{}` so
  inference can never resolve them as a `Set`.

### Fixed — behaviour

- **Constructing `Superso` no longer opens a WebSocket.** `RealtimeModule`
  wired its internal frame listener to the lazily-connecting `messages` stream,
  so merely building the SDK dialled the network and produced unhandled async
  errors. `RealtimeSocket` now exposes `rawMessages` for internal wiring, and
  lazy connects log their failure instead of throwing into the void.
- **Cancellation no longer leaks an unhandled error** when a request completes
  after its `CancelToken` fired.

### Changed — packaging

- `http_parser` moved from `dev_dependencies` to `dependencies`: it is imported
  from `lib/src/utils/mime.dart`, so it is a real runtime dependency.
- Package description shortened to 145 characters (pub.dev penalises anything
  over 180).
- Added `topics` for pub.dev discoverability, and a `.gitignore` covering
  `build/`, `.dart_tool/`, and `pubspec.lock` so build output is never
  published. Existing artifacts removed from the tree.
- `public_member_api_docs` is still enabled as a lint but is no longer promoted
  to an error. Documentation completeness is a pub.dev *score* dimension, not a
  publishability gate, and promoting a style lint to an error breaks
  `flutter analyze` for any consumer analysing their whole dependency tree.
  Removed `missing_return` from the error list — it no longer exists in current
  SDKs and an unrecognised code is itself a warning.

### Fixed — tests

- The cancellation test never passed its token to a request, so it asserted a
  throw that could not happen. It now exercises `CancelToken` through the
  shared client, which is the layer the feature lives in, and a second test
  covers cancelling a request already in flight.
- `withMediaErrors` and `mapRealtimeRestError` only looked for the backend's
  error code nested under `error`. The shared client hands the error object
  through directly for most endpoints, so `WHITEBOARD_DRAW_NOT_PERMITTED` was
  never matched and surfaced as a generic host-authorization failure. Both now
  accept either shape.

## 0.3.0

Initial release of the official Flutter SDK. Version numbering tracks the
JavaScript SDK (`supersosdk`) so a given version of either speaks the same
backend contract.

### Added — core

- **`Superso`** — the single entry point. One instance shares one
  `SupersoConfig` and one `SupersoHttpClient` across every module, so headers,
  base URLs, and token handling are never duplicated.
- **`SupersoHttpClient`** — the only component permitted to build headers,
  resolve URLs, or issue requests. Attaches `x-api-key` and
  `Authorization: Bearer` automatically. Built on `package:http` rather than
  `dart:io` so the SDK works unchanged on Flutter Web.
- **Typed error hierarchy** — `SupersoError` plus `ValidationError`,
  `AuthenticationError`, `PermissionError`, `NotFoundError`, `ConflictError`,
  `RateLimitError`, `ServerError`, `NetworkError`, `CancelledError`. Status
  mapping and `code` values are identical to the JavaScript SDK, so
  error-handling logic ports across unchanged.
- **`CancelToken`** — the Dart equivalent of `AbortSignal`. One token can abort
  any number of in-flight requests.
- **`RetryPolicy`** — automatic retry of transport failures and 5xx/429
  responses, restricted to idempotent verbs. Not present in the JavaScript SDK;
  added because mobile clients routinely fail requests for reasons that resolve
  within a second (Wi-Fi/cellular handover). `RetryPolicy.none` restores the
  JavaScript SDK's single-attempt behaviour exactly.
- **Interceptors and logging** — `addRequestInterceptor`,
  `addResponseInterceptor`, and a `SupersoLogger`. The SDK never writes to the
  console uninvited.
- **`dispose()`** — explicit teardown of the connection pool and stream
  controllers, so a Flutter `State` cannot leak them.

### Added — auth

Full parity with `supersosdk/src/auth`:

- `login`, `register`, `logout`, `refresh`, `me`, `deleteAccount`
- `auth.email.*` — register, login, send/verify verification, change and
  confirm-change, generic send/verify OTP
- `auth.phone.*` — passwordless send/verify OTP, login, change and
  confirm-change
- `auth.password.*` — forgot and reset
- `auth.profile.update`
- `auth.users.*` — list, get, update, delete, disable, enable
- `auth.google` / `auth.facebook` — OAuth URL resolution
- `auth.tokens.*` — token accessors
- **Automatic session capture** — every token-returning call stores its tokens
  on the shared client, so an authenticated user is never silently downgraded
  to a guest. Ports the JavaScript SDK's v0.2.8 fix.
- **`authStateChanges`** — a broadcast `Stream<AuthState>` for `StreamBuilder`.
  No JavaScript counterpart; added because Flutter apps almost always need to
  rebuild on sign-in state.
- **`restoreSession()`** — rehydrate a persisted session without a network call.

### Added — database

Full parity with `supersosdk/src/database`:

- `database.collections.*` — list, create, get, rename, delete
- `database.documents.*` — create, get, set, update, patch, delete, restore,
  exists, list
- **Fluent `QueryBuilder`** — `where`, `orderBy`, `limit`, `offset`, `select`,
  `startAfter`, `startAt`, `distinct`, `explain`, terminating in `get`, `count`,
  or `exists`
- All 23 documented `where` operators as a type-safe `WhereOperator` enum
- `batch`, `transaction`, `bulkUpsert`
- `serverTimestamp()` and `increment()` sentinels
- Database-specific errors mapped from the documented `error.code`:
  `CollectionNotFoundError`, `DocumentNotFoundError`, `PermissionDeniedError`,
  `TransactionFailedError`, `ReservedFieldConflictError`,
  `QueryPatternInvalidError`, `CollectionLimitReachedError`,
  `IndexRequiredError`
- Client-side rejection of batches exceeding the documented 500-operation limit,
  rather than letting the server reject the whole request

### Added — storage

Full parity with `supersosdk/src/storage`: `bucket` CRUD, `file`
upload/list/get/delete, chunked upload sessions, and realtime `file.uploaded` /
`file.deleted` streams. Storage-specific errors (`BucketError`, `UploadError`,
`QuotaExceededError`, `MultipartError`, `StorageProviderError`), with `413`
always mapping to a quota error and `415` always to a multipart error.

Two Dart-specific adaptations, both forced by platform differences:

- **`upload` takes raw bytes plus an explicit filename**, not a `File`. Dart
  has no single cross-platform file type — `dart:io`'s `File` does not exist on
  Web — so bytes are the one representation that works identically on mobile,
  desktop, and Web. Content type is inferred from the extension, with an
  explicit override available.
- **`uploads.watch()`** returns a progress `Stream`; the JavaScript SDK leaves
  polling to the caller.

`file.download()` is additive: the browser SDK hands `cdnUrl` to an `<img>`
tag, but a Flutter app usually needs the bytes.

### Added — realtime

Full parity with `supersosdk/src/realtime`: connection lifecycle, channel
subscribe/unsubscribe, presence (set/online/away/busy/invisible/read),
broadcast publish, the REST fallback client, and the typed database bridge via
`databaseCollection()` / `databaseDocument()`.

Where the JavaScript SDK uses an emitter (`on(event, handler)`), this exposes
typed `Stream`s. A `StreamSubscription` already provides cancellation and works
directly with `StreamBuilder`, so an emitter would be redundant and less
idiomatic. Request/acknowledgement correlation, heartbeats, and
exponential-backoff reconnection are handled by a shared `RealtimeSocket` used
internally by realtime, storage, and media — the JavaScript SDK duplicates this
logic per module, which in Dart would guarantee the copies drift.

### Added — media

Full parity with `supersosdk/src/media`, the largest module: sessions,
participants, telemetry, self-service permissions, all 26 host moderation
routes, the complete whiteboard drawing engine (strokes, shapes, text, erase,
clear, per-participant undo/redo, live pointer, replay-log sync), the classroom
engine (reactions, polls, chat, speaker queue, attendance, hand raising), voice
rooms, breakout rooms, waiting room, lobby chat, invitations, share links,
overview, usage, and settings.

Realtime session events are exposed as `media.events(sessionId)` and
`media.on(sessionId, eventName)`, with the complete verified event catalogue in
`media_events.dart`. `HostAuthorizationError` and `WhiteboardPermissionError`
make the two most common 403s self-explaining.

### Added — notification

Full parity with `supersosdk/src/notification`: send, broadcast, trigger, the
complete 18-method inbox surface, templates, schedules (with `pause`/`resume`
shorthands), queue inspection, device registration, preferences, providers,
logs, and analytics.

### Added — payment

Full parity with `supersosdk/src/payment`: all 10 WaafiPay-family routes
(purchase, reversal, preauthorize, commit, cancel, status, transaction lookup,
HPP purchase, refund, gateway discovery) and all 7 Stripe routes (payment
intents create/get/capture/cancel, customers create/get, setup intents,
checkout sessions, refunds).

`waitForCompletion()` and `watch()` are additive polling helpers — a `Future`
and a `Stream` are what a Dart caller awaiting a payment actually wants.

An unrecognized `PaymentStatus` decodes as `pending`, never `declined`: a
status the SDK does not know must never be mistaken for a definitive failure,
since that could trigger a double charge or a wrong refund.

### Added — ai

Full parity with `supersosdk/src/ai`: `chat`, `complete`, stateful multi-turn
`session()`, and the static provider and model reference lookups. The
`choices` and `usage` convenience views are synthesized client-side from the
backend's flat response, exactly as the JavaScript SDK does.

### Parity

Endpoint parity with the JavaScript SDK is **136 / 136**, verified by
extracting every endpoint from both codebases and diffing them. One genuine gap
was found and closed during that audit: `POST /v1/stripe/payment-intents/:piId/cancel`.

Operations the JavaScript SDK deliberately omits — Admin-Dashboard-only
surfaces such as storage usage, media analytics, payment logs, and AI
usage/limits — are omitted here too, and the reason is documented on the
relevant class. Their data shapes are still declared where the JavaScript SDK
declares them, so consumers receiving one through another channel have a type.

### Verification

Written to Dart 3 / strict-analysis standards (`strict-casts`,
`strict-inference`, `strict-raw-types`, `public_member_api_docs: error`).
`flutter analyze` and `flutter test` were **not** run — no Dart or Flutter
toolchain was available in the authoring environment, and the SDK download is
blocked by that environment's network allowlist. Run both locally before
publishing.
