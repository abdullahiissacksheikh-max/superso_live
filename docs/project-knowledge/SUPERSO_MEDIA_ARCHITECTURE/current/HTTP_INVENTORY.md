# Existing HTTP surface and ownership

Static comparison on 13 December 2026 expanded the literal route definitions, participant actions in the four Go action arrays and the two router mounts. The resulting **216 unique method/path pairs** exactly matched the repository golden file. There are 105 shared REST operations, five dashboard-only operations (two SSE streams included) and one SDK-only WebSocket upgrade. Implicit HEAD routes are excluded, as in the Go route inventory test. This audit ran no application, database or network handshake. No distinct Media-specific programmable Management Core endpoint was found in the inspected registrations.

Resolve each suffix below using the surface column. **both** expands to `/v1/media` and `/api/v1/projects/:projectId/media`; **admin** expands only to the latter, **sdk** only to the former. The surface identifies the owning project, derived from the key or dashboard owner check. A session or voice room in a path must resolve in that project. Participant paths use a lookup scoped to its session, except project participant detail/telemetry, which first locate it in the project. Service queries scope breakout, queue and attendance data under the parent session. Retain tenant and member authorization as separate requirements for future private calls.

Every dashboard operation requires the existing authenticated developer session and project ownership. The SDK column describes additional key and actor requirements. R/W/D indicate read/write/delete scopes, U is a signed-in project user, U? optional, H a privileged member, P the targeted participant’s proof. Exact branch conditions are in the handler and service indicated by the table. JSON success envelopes contain `success,message,data`; paginated data includes `items,total,limit,offset,has_more`. Request/response are wire-level summaries; full field definitions live in [request DTOs](../../../../backend/internal/modules/media/dto/requests.go), [response DTOs](../../../../backend/internal/modules/media/dto/responses.go) and the [object reference](../../../media.md). Error cells list route-specific contract errors and shared boundary behavior; exhaustive Media status mapping is in [errors.go](../../../../backend/internal/modules/media/errors/errors.go). Key-layer and dashboard-auth failures can use the platform envelope before a Media handler runs.

Each row is **registered in inspected source**. Named test cases in the [test crosswalk](../../../internal/media-api-matrix.md) and [historical gate audit](../../../../acceptance/media/FINAL_ACCEPTANCE_AUDIT.md) are prior evidence, not new execution. A UI function identifies a service call; a dash means no mapped dashboard control. The [dashboard workflows](DASHBOARD.md) distinguish mounted pages from SDK-only controls. SDK names are joined from each 0.7.0 manifest by HTTP method and path, not inferred from a shared naming convention. All URLs below are relative contract strings; none was contacted.

[Registration](../../../../backend/internal/modules/media/api/routes.go) · [actor resolution](../../../../backend/internal/modules/media/api/middleware.go) · [expanded method/path oracle](../../../internal/media-routes.txt) · [Go registration test](../../../../backend/internal/modules/media/tests/routes_dump_test.go) · [production-independent source and verification limits](CURRENT_STATE.md)

### GET `/overview`

Surface **both**. Access R. Handler `Overview`.

- Request — —
- Response — `200` — `{active_sessions, active_publishers, active_subscribers, live_sessions, today_sessions, today_publishers, today_participants, today_duration_sec, today_bandwidth_bytes, peak_concurrent_participants, peak_concurrent_publishers, media_enabled, permission_stats?, updated_at}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — MediaAnalyticsModule.overview / MediaModule.overview. Dashboard — getOverview.
- Test reference — TestReadEndpoints.

### GET `/usage`

Surface **both**. Access R. Handler `Usage`.

- Request — Query: `days` (default 30). The service uses 30 when the parsed integer is outside 1–90, while the handler echoes the parsed value in `data.days`; that field can differ from the effective window.
- Response — `200` — `{usage: UsageDay[], days}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — UsageModule.get / MediaModule.usage. Dashboard — getUsage.
- Test reference — TestReadEndpoints.

### GET `/settings`

Surface **both**. Access R. Handler `GetSettings`.

- Request — —
- Response — `200` — [Settings](../../../media.md#35-settings)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SettingsModule.get / MediaModule.getSettings. Dashboard — getSettings.
- Test reference — TestReadEndpoints.

### PUT `/settings`

Surface **both**. Access D. Handler `UpdateSettings`.

- Request — `Settings` fields (§3.5) except `id`, `project_id`, timestamps.
- Response — `200` — `Settings`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_VALIDATION_FAILED` (negative limits, connection_timeout_sec outside 15–600, default_resolution not one of 180p…2160p, stun_urls not stun:/stuns:, turn_url not turn:/turns:); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SettingsModule.update / MediaModule.updateSettings. Dashboard — updateSettings.
- Test reference — TestAccessRules.

### GET `/audit`

Surface **admin**. Access admin. Handler `AuditLogs`.

- Request — Query: `limit` (default 50, max 200), `offset`. Filters: `session_id`, `event_type`.
- Response — `200` — `{items: AuditEntry[], total, limit, offset, has_more}`
- Errors — 401 (admin JWT missing/invalid); `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — — / —. Dashboard — getAuditLogs.
- Test reference — TestAttendanceAndAuditEndpoints.

### GET `/events`

Surface **admin**. Access admin. Handler `EventStream`.

- Request — —
- Response — `200` — `text/event-stream`: `event: <name>` / `data: {project_id, session_id, event, data, at}`; `: keep-alive` every 15 s.
- Errors — 401 (admin JWT missing/invalid); `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — — / —. Dashboard — useMediaEvents (SSE).
- Test reference — TestDashboardEventStream.

### GET `/participants`

Surface **both**. Access R. Handler `ListProjectParticipants`.

- Request — Query: `status` (waiting|ready|joined|left|kicked|banned), `publishers_only=true`, `is_publisher=true|false`, `voice_role`, `limit` (default 50, max 200), `offset`.
- Response — `200` — `{items: Participant[], total, limit, offset, has_more}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ParticipantsModule.list / MediaParticipantsModule.list. Dashboard — listProjectParticipants.
- Test reference — TestReadEndpoints.

### GET `/participants/:participantId`

Surface **both**. Access R. Handler `ParticipantDetail`.

- Request — —
- Response — `200` — `{participant: Participant, tracks: Track[]}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_PARTICIPANT_NOT_FOUND` (not found in this project); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ParticipantsModule.get / MediaParticipantsModule.get. Dashboard — getParticipantDetail.
- Test reference — TestMalformedAndForeignIDs.

### PATCH `/participants/:participantId/telemetry`

Surface **both**. Access W, P. Handler `Telemetry`.

- Request — `{bitrate_kbps?, packet_loss_pct?, rtt_ms?, jitter_ms?, network_type?, ice_state?, dtls_state?}`
- Response — `200` — `Participant` (200), or `null` with 202 when `analytics_enabled=false` (accepted, not stored).
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_PARTICIPANT_NOT_FOUND`; `MEDIA_PARTICIPANT_MISMATCH`; `MEDIA_VALIDATION_FAILED` (negative values, packet_loss_pct > 100); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — TelemetryModule.push / MediaParticipantsModule.pushTelemetry. Dashboard — —.
- Test reference — TestMalformedAndForeignIDs.

### GET `/sessions`

Surface **both**. Access R. Handler `ListSessions`.

- Request — Query: `limit` (default 50, max 200), `offset`. Filters: `status`, `voice_room` (when supplied, only the literal `true` selects voice rooms; other nonempty values select non-voice).
- Response — `200` — `{items: Session[], total, limit, offset, has_more}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SessionsModule.list / MediaSessionsModule.list. Dashboard — listSessions.
- Test reference — TestMalformedAndForeignIDs.

### POST `/sessions`

Surface **both**. Access W, U?. Handler `CreateSession`.

- Request — `{title*, description?, type? (video|audio), visibility? (public|private|invite_only|password_protected), password? (required for password_protected, 4–128 chars), session_mode? (conference|classroom|webinar), max_publishers?, max_participants?, waiting_room?, screen_share_enabled?, guest_allowed?, attendance_enabled?, allow_self_unmute?, host_leave_timeout_sec?, topic?, scheduled_at?, expires_at?, metadata?, host_user_id?}`
- Response — `201` — [Session](../../../media.md#31-session)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_DISABLED`; `MEDIA_VALIDATION_FAILED` (title 1–200 chars, type/visibility/session_mode enums, capacities > 0, host_leave_timeout_sec 0–86400, password rules, expires_at must be in the future); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SessionsModule.create / MediaSessionsModule.create. Dashboard — createSession.
- Test reference — TestAccessRules.

### GET `/sessions/by-join-token`

Surface **both**. Access R. Handler `SessionByJoinToken`.

- Request — Query: `join_token*`.
- Response — `200` — `{session: Session, valid}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INVALID_REQUEST` (missing token); `MEDIA_SESSION_NOT_FOUND`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SessionsModule.resolveJoinToken / MediaSessionsModule.byJoinToken. Dashboard — —.
- Test reference — TestReadEndpoints.

### GET `/sessions/:sessionId`

Surface **both**. Access R. Handler `GetSession`.

- Request — —
- Response — `200` — [Session](../../../media.md#31-session)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SessionsModule.get / MediaSessionsModule.get. Dashboard — getSession.
- Test reference — TestMalformedAndForeignIDs.

### PATCH `/sessions/:sessionId`

Surface **both**. Access W, U, H. Handler `UpdateSession`.

- Request — `{title?, description?, topic?, room_locked?, waiting_room?, guest_allowed?, screen_share_enabled?, allow_self_unmute?, max_publishers?, max_participants?, host_leave_timeout_sec?}`
- Response — `200` — [Session](../../../media.md#31-session)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SessionsModule.update / MediaSessionsModule.update. Dashboard — updateSession.
- Test reference — TestDashboardEventStream.

### POST `/sessions/:sessionId/start`

Surface **both**. Access W; when the session has an owner, SDK caller must be that owning end user or a non-removed privileged participant authenticated by its end-user JWT. An unowned session accepts any write-key holder. Handler `StartSession`.

- Request — —
- Response — `200` — [Session](../../../media.md#31-session)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_NOT_HOST`; `MEDIA_DISABLED`; `MEDIA_SESSION_ENDED`; `MEDIA_INVALID_STATE`; `MEDIA_SESSION_LIMIT_REACHED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SessionsModule.start / MediaSessionsModule.start. Dashboard — startSession.
- Test reference — TestAccessRules.

### POST `/sessions/:sessionId/end`

Surface **both**. Access W, U, H. Handler `EndSession`.

- Request — —
- Response — `200` — [Session](../../../media.md#31-session)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SessionsModule.end / MediaSessionsModule.end. Dashboard — endSession.
- Test reference — TestSessionLifecycle.

### DELETE `/sessions/:sessionId`

Surface **both**. Access W, U, H. Handler `CancelSession`.

- Request — —
- Response — `200` — [Session](../../../media.md#31-session)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SessionsModule.delete / MediaSessionsModule.cancel. Dashboard — cancelSession.
- Test reference — TestSessionLifecycle.

### POST `/sessions/:sessionId/archive`

Surface **admin**. Access admin. Handler `ArchiveSession`.

- Request — —
- Response — `200` — [Session](../../../media.md#31-session)
- Errors — 401 (admin JWT missing/invalid); `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INVALID_STATE` (not ended/cancelled); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — — / —. Dashboard — archiveSession.
- Test reference — TestSessionLifecycle.

### DELETE `/sessions/:sessionId/purge`

Surface **admin**. Access admin. Handler `PurgeSession`.

- Request — —
- Response — `200` — `null`
- Errors — 401 (admin JWT missing/invalid); `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INVALID_STATE` (live/scheduled session); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — — / —. Dashboard — purgeSession.
- Test reference — TestSessionLifecycle.

### GET `/sessions/:sessionId/events`

Surface **admin**. Access admin. Handler `EventStream`.

- Request — —
- Response — `200` — `text/event-stream`
- Errors — 401 (admin JWT missing/invalid); `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — — / —. Dashboard — useMediaEvents (SSE).
- Test reference — TestDashboardEventStream.

### POST `/sessions/:sessionId/join`

Surface **both**. Access W, U?. Handler `Join`.

- Request — `{display_name? (guests), password?, join_token?, participant_token?, platform?, sdk_version?, app_version?, network_type?}`
- Response — `200` — `{participant: Participant, participant_token, participant_token_expires_at, admission: admitted|waiting, waiting_entry?, breakout_room_id?, ice_servers, media_constraints, signal_path}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_SESSION_ENDED`; `MEDIA_INVALID_STATE` (not started); `MEDIA_DISABLED`; `MEDIA_KICKED`; `MEDIA_BANNED`; `MEDIA_GUESTS_NOT_ALLOWED`; `MEDIA_ROOM_LOCKED`; `MEDIA_INVALID_PASSWORD`; `MEDIA_FORBIDDEN` (missing/invalid join_token); `MEDIA_PARTICIPANT_MISMATCH` (participant_token of another session/user); `MEDIA_UNAUTHORIZED` (invalid access token); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SessionsModule.join / MediaSessionsModule.join. Dashboard — —.
- Test reference — TestAccessRules.

### GET `/sessions/:sessionId/participants`

Surface **both**. Access R. Handler `ListSessionParticipants`.

- Request — Query: `status` (waiting|ready|joined|left|kicked|banned), `publishers_only=true`, `is_publisher=true|false`, `voice_role`, `limit` (default 50, max 200), `offset`.
- Response — `200` — `{items: Participant[], total, limit, offset, has_more}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SessionsModule.participants / MediaSessionsModule.participants. Dashboard — listSessionParticipants.
- Test reference — TestHostMuteUnmuteContract.

### GET `/sessions/:sessionId/speakers`

Surface **both**. Access R. Handler `ActiveSpeakers`.

- Request — —
- Response — `200` — `{speakers: Participant[], count}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SpeakersModule.list / MediaSessionsModule.speakers. Dashboard — getActiveSpeakers.
- Test reference — TestReadEndpoints.

### GET `/sessions/:sessionId/timeline`

Surface **both**. Access R. Handler `Timeline`.

- Request — Query: `limit` (default 200, max 200), `offset`.
- Response — `200` — `{items: SessionEvent[], total, limit, offset, has_more}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SessionsModule.timeline / MediaSessionsModule.timeline. Dashboard — getSessionTimeline.
- Test reference — TestReadEndpoints.

### GET `/sessions/:sessionId/tracks`

Surface **both**. Access R. Handler `Tracks`.

- Request — Query: `limit` (default 50, max 200), `offset`.
- Response — `200` — `{items: Track[], total, limit, offset, has_more}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SessionsModule.tracks / MediaSessionsModule.tracks. Dashboard — listSessionTracks.
- Test reference — TestWebRTCEndToEnd.

### GET `/sessions/:sessionId/permission-requests`

Surface **both**. Access R, U, H. Handler `PendingRequests`.

- Request — —
- Response — `200` — `{requests: PermissionRequest[], total}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — PermissionsModule.listRequests / MediaPermissionsModule.listRequests. Dashboard — listPermissionRequests.
- Test reference — TestStageMediaStateAndForceMute.

### GET `/sessions/:sessionId/permission-audit`

Surface **both**. Access R, U, H. Handler `PermissionAudit`.

- Request — Query: `limit` (default 50, max 200), `offset`.
- Response — `200` — `{items: PermissionAuditEntry[], total, limit, offset, has_more}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — PermissionsModule.audit / MediaPermissionsModule.audit. Dashboard — listPermissionAudit.
- Test reference — TestAttendanceAndAuditEndpoints.

### GET `/sessions/:sessionId/participants/:participantId`

Surface **both**. Access R. Handler `GetSessionParticipant`.

- Request — —
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SessionsModule.getParticipant / MediaSessionsModule.getParticipant. Dashboard — getSessionParticipant.
- Test reference — TestHostMuteUnmuteContract.

### POST `/sessions/:sessionId/participants/:participantId/leave`

Surface **both**. Access W, P. Handler `Leave`.

- Request — —
- Response — `200` — `null`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ParticipantsModule.leave / MediaSessionsModule.leave. Dashboard — —.
- Test reference — TestParticipantSpoofing.

### PATCH `/sessions/:sessionId/participants/:participantId/media-state`

Surface **both**. Access W, P. Handler `MediaState`.

- Request — `{camera_enabled?, microphone_enabled?, screen_share_active?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_FORBIDDEN` (force-muted, permission revoked, muted with can_unmute=false, screen not permitted); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED` (empty body); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ParticipantsModule.updateMediaState / MediaSessionsModule.updateMediaState. Dashboard — —.
- Test reference — TestHostMuteUnmuteContract.

### POST `/sessions/:sessionId/participants/:participantId/request-stage`

Surface **both**. Access W, P. Handler `Self(request-stage)`.

- Request — `{reason?}`
- Response — `200` — `{participant: Participant, request?: PermissionRequest}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INVALID_STATE` (nothing to cancel / not invited / already granted); `MEDIA_REQUEST_NOT_FOUND`; `MEDIA_NOT_ADMITTED` (still in the waiting room); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — PermissionsModule.requestStage / MediaPermissionsModule.requestStage. Dashboard — —.
- Test reference — TestKickAndBanAreSticky.

### POST `/sessions/:sessionId/participants/:participantId/cancel-stage-request`

Surface **both**. Access W, P. Handler `Self(cancel-stage-request)`.

- Request — —
- Response — `200` — `{participant: Participant, request?: PermissionRequest}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_STATE` (nothing to cancel / not invited / already granted); `MEDIA_REQUEST_NOT_FOUND`; `MEDIA_NOT_ADMITTED` (still in the waiting room); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — PermissionsModule.cancelStageRequest / MediaPermissionsModule.cancelStageRequest. Dashboard — —.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/accept-stage-invite`

Surface **both**. Access W, P. Handler `Self(accept-stage-invite)`.

- Request — —
- Response — `200` — `{participant: Participant, request?: PermissionRequest}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_STATE` (nothing to cancel / not invited / already granted); `MEDIA_REQUEST_NOT_FOUND`; `MEDIA_NOT_ADMITTED` (still in the waiting room); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — PermissionsModule.acceptStageInvite / MediaPermissionsModule.acceptStageInvite. Dashboard — —.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/decline-stage-invite`

Surface **both**. Access W, P. Handler `Self(decline-stage-invite)`.

- Request — —
- Response — `200` — `{participant: Participant, request?: PermissionRequest}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_STATE` (nothing to cancel / not invited / already granted); `MEDIA_REQUEST_NOT_FOUND`; `MEDIA_NOT_ADMITTED` (still in the waiting room); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — PermissionsModule.declineStageInvite / MediaPermissionsModule.declineStageInvite. Dashboard — —.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/request-camera`

Surface **both**. Access W, P. Handler `Self(request-camera)`.

- Request — `{reason?}`
- Response — `200` — `{participant: Participant, request?: PermissionRequest}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INVALID_STATE` (nothing to cancel / not invited / already granted); `MEDIA_REQUEST_NOT_FOUND`; `MEDIA_NOT_ADMITTED` (still in the waiting room); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — PermissionsModule.requestCamera / MediaPermissionsModule.requestCamera. Dashboard — —.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/request-microphone`

Surface **both**. Access W, P. Handler `Self(request-microphone)`.

- Request — `{reason?}`
- Response — `200` — `{participant: Participant, request?: PermissionRequest}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INVALID_STATE` (nothing to cancel / not invited / already granted); `MEDIA_REQUEST_NOT_FOUND`; `MEDIA_NOT_ADMITTED` (still in the waiting room); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — PermissionsModule.requestMicrophone / MediaPermissionsModule.requestMicrophone. Dashboard — —.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/request-screen`

Surface **both**. Access W, P. Handler `Self(request-screen)`.

- Request — `{reason?}`
- Response — `200` — `{participant: Participant, request?: PermissionRequest}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INVALID_STATE` (nothing to cancel / not invited / already granted); `MEDIA_REQUEST_NOT_FOUND`; `MEDIA_NOT_ADMITTED` (still in the waiting room); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — PermissionsModule.requestScreen / MediaPermissionsModule.requestScreen. Dashboard — —.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/cancel-request`

Surface **both**. Access W, P. Handler `Self(cancel-request)`.

- Request — `{request_type*: camera|microphone|screen|stage}`
- Response — `200` — `{participant: Participant, request?: PermissionRequest}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INVALID_STATE` (nothing to cancel / not invited / already granted); `MEDIA_REQUEST_NOT_FOUND`; `MEDIA_NOT_ADMITTED` (still in the waiting room); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — PermissionsModule.cancelRequest / MediaPermissionsModule.cancelRequest. Dashboard — —.
- Test reference — TestStageMediaStateAndForceMute.

### POST `/sessions/:sessionId/participants/:participantId/stop-screen-share`

Surface **both**. Access W, P. Handler `Self(stop-screen-share)`.

- Request — —
- Response — `200` — `{participant: Participant, request?: PermissionRequest}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_STATE` (nothing to cancel / not invited / already granted); `MEDIA_REQUEST_NOT_FOUND`; `MEDIA_NOT_ADMITTED` (still in the waiting room); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — PermissionsModule.stopScreenShare / MediaPermissionsModule.stopScreenShare. Dashboard — —.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/approve-camera`

Surface **both**. Access W, U, H. Handler `Moderate(approve-camera)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_REQUEST_NOT_FOUND` (reject without a pending request); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.approveCamera / MediaModerationModule.approveCamera. Dashboard — moderateParticipant.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/reject-camera`

Surface **both**. Access W, U, H. Handler `Moderate(reject-camera)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_REQUEST_NOT_FOUND` (reject without a pending request); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.rejectCamera / MediaModerationModule.rejectCamera. Dashboard — moderateParticipant.
- Test reference — TestStageMediaStateAndForceMute.

### POST `/sessions/:sessionId/participants/:participantId/revoke-camera`

Surface **both**. Access W, U, H. Handler `Moderate(revoke-camera)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.revokeCamera / MediaModerationModule.revokeCamera. Dashboard — moderateParticipant.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/approve-microphone`

Surface **both**. Access W, U, H. Handler `Moderate(approve-microphone)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_REQUEST_NOT_FOUND` (reject without a pending request); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.approveMicrophone / MediaModerationModule.approveMicrophone. Dashboard — moderateParticipant.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/reject-microphone`

Surface **both**. Access W, U, H. Handler `Moderate(reject-microphone)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_REQUEST_NOT_FOUND` (reject without a pending request); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.rejectMicrophone / MediaModerationModule.rejectMicrophone. Dashboard — moderateParticipant.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/revoke-microphone`

Surface **both**. Access W, U, H. Handler `Moderate(revoke-microphone)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.revokeMicrophone / MediaModerationModule.revokeMicrophone. Dashboard — moderateParticipant.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/approve-screen`

Surface **both**. Access W, U, H. Handler `Moderate(approve-screen)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_REQUEST_NOT_FOUND` (reject without a pending request); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.approveScreen / MediaModerationModule.approveScreen. Dashboard — moderateParticipant.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/reject-screen`

Surface **both**. Access W, U, H. Handler `Moderate(reject-screen)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_REQUEST_NOT_FOUND` (reject without a pending request); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.rejectScreen / MediaModerationModule.rejectScreen. Dashboard — moderateParticipant.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/revoke-screen`

Surface **both**. Access W, U, H. Handler `Moderate(revoke-screen)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.revokeScreen / MediaModerationModule.revokeScreen. Dashboard — moderateParticipant.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/mute`

Surface **both**. Access W, U, H. Handler `Moderate(mute)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INSUFFICIENT_RANK` (target of equal/higher rank); `MEDIA_INVALID_REQUEST` (self); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.mute / MediaModerationModule.mute. Dashboard — moderateParticipant.
- Test reference — TestHostAuthorizationAndRanks.

### POST `/sessions/:sessionId/participants/:participantId/unmute`

Surface **both**. Access W, U, H. Handler `Moderate(unmute)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.unmute / MediaModerationModule.unmute. Dashboard — moderateParticipant.
- Test reference — TestHostMuteUnmuteContract.

### POST `/sessions/:sessionId/participants/:participantId/force-mute`

Surface **both**. Access W, U, H. Handler `Moderate(force-mute)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INSUFFICIENT_RANK` (target of equal/higher rank); `MEDIA_INVALID_REQUEST` (self); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.forceMute / MediaModerationModule.forceMute. Dashboard — moderateParticipant.
- Test reference — TestHostAuthorizationAndRanks.

### POST `/sessions/:sessionId/participants/:participantId/clear-force-mute`

Surface **both**. Access W, U, H. Handler `Moderate(clear-force-mute)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.clearForceMute / MediaModerationModule.clearForceMute. Dashboard — moderateParticipant.
- Test reference — TestStageMediaStateAndForceMute.

### POST `/sessions/:sessionId/participants/:participantId/hide-video`

Surface **both**. Access W, U, H. Handler `Moderate(hide-video)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INSUFFICIENT_RANK` (target of equal/higher rank); `MEDIA_INVALID_REQUEST` (self); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.hideVideo / MediaModerationModule.hideVideo. Dashboard — moderateParticipant.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/show-video`

Surface **both**. Access W, U, H. Handler `Moderate(show-video)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.showVideo / MediaModerationModule.showVideo. Dashboard — moderateParticipant.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/pin`

Surface **both**. Access W, U, H. Handler `Moderate(pin)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.pin / MediaModerationModule.pin. Dashboard — moderateParticipant.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/unpin`

Surface **both**. Access W, U, H. Handler `Moderate(unpin)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.unpin / MediaModerationModule.unpin. Dashboard — moderateParticipant.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/spotlight`

Surface **both**. Access W, U, H. Handler `Moderate(spotlight)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.spotlight / MediaModerationModule.spotlight. Dashboard — moderateParticipant.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/unspotlight`

Surface **both**. Access W, U, H. Handler `Moderate(unspotlight)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.unspotlight / MediaModerationModule.unspotlight. Dashboard — moderateParticipant.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/approve-stage`

Surface **both**. Access W, U, H. Handler `Moderate(approve-stage)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.approveStageRequest / MediaModerationModule.approveStageRequest. Dashboard — moderateParticipant.
- Test reference — TestStageMediaStateAndForceMute.

### POST `/sessions/:sessionId/participants/:participantId/reject-stage`

Surface **both**. Access W, U, H. Handler `Moderate(reject-stage)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.rejectStageRequest / MediaModerationModule.rejectStageRequest. Dashboard — moderateParticipant.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/invite-to-stage`

Surface **both**. Access W, U, H. Handler `Moderate(invite-to-stage)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.inviteToStage / MediaModerationModule.inviteToStage. Dashboard — moderateParticipant.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/remove-from-stage`

Surface **both**. Access W, U, H. Handler `Moderate(remove-from-stage)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INSUFFICIENT_RANK` (target of equal/higher rank); `MEDIA_INVALID_REQUEST` (self); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.removeFromStage / MediaModerationModule.removeFromStage. Dashboard — moderateParticipant.
- Test reference — TestStageMediaStateAndForceMute.

### POST `/sessions/:sessionId/participants/:participantId/promote`

Surface **both**. Access W, U, H. Handler `Moderate(promote)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.promote / MediaModerationModule.promote. Dashboard — moderateParticipant.
- Test reference — TestHostAuthorizationAndRanks.

### POST `/sessions/:sessionId/participants/:participantId/demote`

Surface **both**. Access W, U, H. Handler `Moderate(demote)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INSUFFICIENT_RANK` (target of equal/higher rank); `MEDIA_INVALID_REQUEST` (self); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.demote / MediaModerationModule.demote. Dashboard — moderateParticipant.
- Test reference — TestModerationMatrix.

### POST `/sessions/:sessionId/participants/:participantId/assign-role`

Surface **both**. Access W, U, H. Handler `Moderate(assign-role)`.

- Request — `{role*: viewer|audience|speaker|presenter|moderator|co_host|assistant_teacher|teacher|guest|external_guest}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INSUFFICIENT_RANK` (target of equal/higher rank); `MEDIA_INVALID_REQUEST` (self); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.assignRole / MediaModerationModule.assignRole. Dashboard — moderateParticipant.
- Test reference — TestHostAuthorizationAndRanks.

### POST `/sessions/:sessionId/participants/:participantId/kick`

Surface **both**. Access W, U, H. Handler `Moderate(kick)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INSUFFICIENT_RANK` (target of equal/higher rank); `MEDIA_INVALID_REQUEST` (self); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.kick / MediaModerationModule.kick. Dashboard — moderateParticipant.
- Test reference — TestHostAuthorizationAndRanks.

### POST `/sessions/:sessionId/participants/:participantId/ban`

Surface **both**. Access W, U, H. Handler `Moderate(ban)`.

- Request — `{reason?}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INSUFFICIENT_RANK` (target of equal/higher rank); `MEDIA_INVALID_REQUEST` (self); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — ModerationModule.ban / MediaModerationModule.ban. Dashboard — moderateParticipant.
- Test reference — TestKickAndBanAreSticky.

### GET `/sessions/:sessionId/waiting-room/queue`

Surface **both**. Access R, U, H. Handler `WaitingQueue`.

- Request — —
- Response — `200` — `{entries: WaitingEntry[], total}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — WaitingRoomModule.queue / MediaWaitingRoomModule.queue. Dashboard — getWaitingQueue.
- Test reference — TestWaitingRoom.

### POST `/sessions/:sessionId/waiting-room/admit-all`

Surface **both**. Access W, U, H. Handler `AdmitAll`.

- Request — —
- Response — `200` — `{admitted}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_MODERATION_DISABLED`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — WaitingRoomModule.admitAll / MediaWaitingRoomModule.admitAll. Dashboard — admitAllWaiting.
- Test reference — TestWaitingRoom.

### GET `/sessions/:sessionId/waiting-room/:entryId`

Surface **both**. Access R, (P of the entry's participant, or U+H). Handler `WaitingEntry`.

- Request — —
- Response — `200` — `WaitingEntry`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_WAITING_ENTRY_NOT_FOUND` (also returned for other participants' entries); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — WaitingRoomModule.status / MediaWaitingRoomModule.status. Dashboard — getWaitingEntry.
- Test reference — TestMalformedAndForeignIDs.

### POST `/sessions/:sessionId/waiting-room/:entryId/admit`

Surface **both**. Access W, U, H. Handler `DecideWaiting`.

- Request — `{reason?}`
- Response — `200` — `WaitingEntry`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_WAITING_ENTRY_NOT_FOUND`; `MEDIA_CONFLICT` (entry already decided); `MEDIA_MODERATION_DISABLED`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — WaitingRoomModule.admit / MediaWaitingRoomModule.admit. Dashboard — decideWaiting.
- Test reference — TestWaitingRoom.

### POST `/sessions/:sessionId/waiting-room/:entryId/reject`

Surface **both**. Access W, U, H. Handler `DecideWaiting`.

- Request — `{reason?}`
- Response — `200` — `WaitingEntry`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_WAITING_ENTRY_NOT_FOUND`; `MEDIA_CONFLICT` (entry already decided); `MEDIA_MODERATION_DISABLED`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — WaitingRoomModule.reject / MediaWaitingRoomModule.reject. Dashboard — decideWaiting.
- Test reference — TestWaitingRoom.

### POST `/sessions/:sessionId/waiting-room/:entryId/ban`

Surface **both**. Access W, U, H. Handler `DecideWaiting`.

- Request — `{reason?}`
- Response — `200` — `WaitingEntry`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_WAITING_ENTRY_NOT_FOUND`; `MEDIA_CONFLICT` (entry already decided); `MEDIA_MODERATION_DISABLED`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — WaitingRoomModule.ban / MediaWaitingRoomModule.ban. Dashboard — decideWaiting.
- Test reference — TestWaitingRoom.

### GET `/sessions/:sessionId/breakout-rooms`

Surface **both**. Access R. Handler `ListBreakoutRooms`.

- Request — —
- Response — `200` — `{rooms: BreakoutRoom[], total}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — BreakoutRoomsModule.list / MediaBreakoutRoomsModule.list. Dashboard — listBreakoutRooms.
- Test reference — TestReadEndpoints.

### POST `/sessions/:sessionId/breakout-rooms`

Surface **both**. Access W, U, H. Handler `CreateBreakoutRoom`.

- Request — `{title*}` (1–100 chars)
- Response — `201` — `BreakoutRoom` (`{id, session_id, title, status, participant_count, participant_ids, created_at, closed_at}`)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_VALIDATION_FAILED`; `MEDIA_SESSION_ENDED`; `MEDIA_INVALID_STATE` (voice room); `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — BreakoutRoomsModule.create / MediaBreakoutRoomsModule.create. Dashboard — createBreakoutRoom.
- Test reference — TestBreakoutRooms.

### POST `/sessions/:sessionId/breakout-rooms/close-all`

Surface **both**. Access W, U, H. Handler `CloseAllBreakoutRooms`.

- Request — —
- Response — `200` — `{closed}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — BreakoutRoomsModule.closeAll / MediaBreakoutRoomsModule.closeAll. Dashboard — closeAllBreakoutRooms.
- Test reference — TestBreakoutRooms.

### POST `/sessions/:sessionId/breakout-rooms/participants/:participantId/return`

Surface **both**. Access W, U, H. Handler `ReturnFromBreakout`.

- Request — —
- Response — `200` — `null`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_STATE` (not in a breakout room); `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — BreakoutRoomsModule.returnToMain / MediaBreakoutRoomsModule.returnToMain. Dashboard — returnFromBreakout.
- Test reference — TestBreakoutRooms.

### GET `/sessions/:sessionId/breakout-rooms/:roomId`

Surface **both**. Access R. Handler `GetBreakoutRoom`.

- Request — —
- Response — `200` — `BreakoutRoom` (`{id, session_id, title, status, participant_count, participant_ids, created_at, closed_at}`)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_BREAKOUT_NOT_FOUND`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — BreakoutRoomsModule.get / MediaBreakoutRoomsModule.get. Dashboard — getBreakoutRoom.
- Test reference — TestBreakoutRooms.

### PATCH `/sessions/:sessionId/breakout-rooms/:roomId`

Surface **both**. Access W, U, H. Handler `RenameBreakoutRoom`.

- Request — `{title*}`
- Response — `200` — `BreakoutRoom` (`{id, session_id, title, status, participant_count, participant_ids, created_at, closed_at}`)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_BREAKOUT_NOT_FOUND`; `MEDIA_VALIDATION_FAILED`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — BreakoutRoomsModule.update / MediaBreakoutRoomsModule.update. Dashboard — renameBreakoutRoom.
- Test reference — TestBreakoutRooms.

### POST `/sessions/:sessionId/breakout-rooms/:roomId/close`

Surface **both**. Access W, U, H. Handler `CloseBreakoutRoom`.

- Request — —
- Response — `200` — `BreakoutRoom` (`{id, session_id, title, status, participant_count, participant_ids, created_at, closed_at}`)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_BREAKOUT_NOT_FOUND`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — BreakoutRoomsModule.close / MediaBreakoutRoomsModule.close. Dashboard — closeBreakoutRoom.
- Test reference — TestBreakoutRooms.

### DELETE `/sessions/:sessionId/breakout-rooms/:roomId`

Surface **both**. Access W, U, H. Handler `DeleteBreakoutRoom`.

- Request — —
- Response — `200` — `null`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_BREAKOUT_NOT_FOUND`; `MEDIA_CONFLICT` (room still has members); `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — BreakoutRoomsModule.remove / MediaBreakoutRoomsModule.delete. Dashboard — deleteBreakoutRoom.
- Test reference — TestBreakoutRooms.

### POST `/sessions/:sessionId/breakout-rooms/:roomId/participants/:participantId/move`

Surface **both**. Access W, U, H. Handler `MoveToBreakout`.

- Request — —
- Response — `200` — `null`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_BREAKOUT_NOT_FOUND`; `MEDIA_INVALID_STATE` (room closed / participant removed); `MEDIA_SESSION_ENDED`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — BreakoutRoomsModule.move / MediaBreakoutRoomsModule.move. Dashboard — moveToBreakoutRoom.
- Test reference — TestBreakoutRooms.

### GET `/sessions/:sessionId/attendance`

Surface **both**. Access R, U, H. Handler `AttendanceSummary`.

- Request — —
- Response — `200` — `{summary: AttendanceSummary[], total}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — AttendanceModule.summary / MediaAttendanceModule.summary. Dashboard — getAttendanceSummary.
- Test reference — TestAttendanceAndAuditEndpoints.

### GET `/sessions/:sessionId/attendance/events`

Surface **both**. Access R, U, H. Handler `AttendanceEvents`.

- Request — Query: `limit` (default 200, max 200), `offset`.
- Response — `200` — `{items: AttendanceRecord[], total, limit, offset, has_more}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — AttendanceModule.events / MediaAttendanceModule.events. Dashboard — listAttendanceEvents.
- Test reference — TestAttendanceAndAuditEndpoints.

### GET `/sessions/:sessionId/speaker-queue`

Surface **both**. Access R. Handler `SpeakerQueue`.

- Request — —
- Response — `200` — `{session_id, entries: SpeakerQueueEntry[], total}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SpeakerQueueModule.list / MediaSpeakerQueueModule.list. Dashboard — getSpeakerQueue.
- Test reference — TestSpeakerQueueAndAttendance.

### POST `/sessions/:sessionId/speaker-queue`

Surface **both**. Access W, P (body participant). Handler `JoinSpeakerQueue`.

- Request — `{participant_id*, reason?}`
- Response — `201` — `SpeakerQueueEntry`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_PARTICIPANT_MISMATCH`; `MEDIA_PARTICIPANT_NOT_FOUND`; `MEDIA_INVALID_STATE` (not connected/admitted); `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SpeakerQueueModule.join / MediaSpeakerQueueModule.join. Dashboard — enqueueSpeaker.
- Test reference — TestParticipantSpoofing.

### POST `/sessions/:sessionId/speaker-queue/promote`

Surface **both**. Access W, U, H. Handler `PromoteSpeaker`.

- Request — `{entry_id?}`
- Response — `200` — `SpeakerQueueEntry`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INVALID_STATE` (queue empty); `MEDIA_SPEAKER_ENTRY_NOT_FOUND`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SpeakerQueueModule.promote / MediaSpeakerQueueModule.promote. Dashboard — promoteSpeaker.
- Test reference — TestSpeakerQueueAndAttendance.

### POST `/sessions/:sessionId/speaker-queue/entries/:entryId/end`

Surface **both**. Access W, U, H. Handler `EndSpeakerTurn`.

- Request — —
- Response — `200` — `null`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_SPEAKER_ENTRY_NOT_FOUND`; `MEDIA_INVALID_STATE`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SpeakerQueueModule.endTurn / MediaSpeakerQueueModule.endTurn. Dashboard — endSpeakerTurn.
- Test reference — TestVoiceAndQueueMatrix.

### DELETE `/sessions/:sessionId/speaker-queue/entries/:entryId`

Surface **both**. Access W, U, H. Handler `EndSpeakerTurn`.

- Request — —
- Response — `200` — `null`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_SPEAKER_ENTRY_NOT_FOUND`; `MEDIA_INVALID_STATE`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SpeakerQueueModule.remove / MediaSpeakerQueueModule.remove. Dashboard — removeSpeakerEntry.
- Test reference — TestVoiceAndQueueMatrix.

### PATCH `/sessions/:sessionId/speaker-queue/entries/:entryId/priority`

Surface **both**. Access W, U, H. Handler `SpeakerPriority`.

- Request — `{priority*}` (−100…100)
- Response — `200` — `null`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_SPEAKER_ENTRY_NOT_FOUND`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INVALID_STATE`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SpeakerQueueModule.setPriority / MediaSpeakerQueueModule.setPriority. Dashboard — setSpeakerPriority.
- Test reference — TestSpeakerQueueAndAttendance.

### DELETE `/sessions/:sessionId/speaker-queue/:participantId`

Surface **both**. Access W, P or U+H. Handler `LeaveSpeakerQueue`.

- Request — —
- Response — `200` — `null`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_SPEAKER_ENTRY_NOT_FOUND`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — SpeakerQueueModule.leave / MediaSpeakerQueueModule.leave. Dashboard — —.
- Test reference — TestSpeakerQueueAndAttendance.

### GET `/voice-rooms`

Surface **both**. Access R. Handler `ListVoiceRooms`.

- Request — Query: `limit` (default 50, max 200), `offset`. Filter: `status`.
- Response — `200` — `{items: Session[], total, limit, offset, has_more}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — VoiceRoomsModule.list / MediaVoiceRoomsModule.list. Dashboard — listVoiceRooms.
- Test reference — TestReadEndpoints.

### POST `/voice-rooms`

Surface **both**. Access W, U?. Handler `CreateVoiceRoom`.

- Request — `{title*, description?, visibility?, password?, room_type? (open|stage|moderated), allow_listeners_to_speak?, require_hand_raise?, max_participants?, waiting_room?, guest_allowed?, topic?, scheduled_at?, expires_at?, host_user_id?}`
- Response — `201` — [Session](../../../media.md#31-session)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_DISABLED` (media or voice rooms disabled); `MEDIA_VALIDATION_FAILED` (title 1–200 chars, room_type open|stage|moderated, visibility/password rules); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — VoiceRoomsModule.create / MediaVoiceRoomsModule.create. Dashboard — createVoiceRoom.
- Test reference — TestVoiceAndQueueMatrix.

### GET `/voice-rooms/:roomId`

Surface **both**. Access R. Handler `GetSession`.

- Request — —
- Response — `200` — [Session](../../../media.md#31-session)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — VoiceRoomsModule.get / MediaVoiceRoomsModule.get. Dashboard — getVoiceRoom.
- Test reference — TestVoiceRoom.

### PATCH `/voice-rooms/:roomId`

Surface **both**. Access W, U, H. Handler `UpdateVoiceRoom`.

- Request — `{title?, description?, topic?, room_type?, allow_listeners_to_speak?, require_hand_raise?, room_locked?}`
- Response — `200` — [Session](../../../media.md#31-session)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — VoiceRoomsModule.update / MediaVoiceRoomsModule.update. Dashboard — updateVoiceRoom.
- Test reference — TestVoiceAndQueueMatrix.

### POST `/voice-rooms/:roomId/start`

Surface **both**. Access W (+ U, H when owned). Handler `StartSession`.

- Request — —
- Response — `200` — [Session](../../../media.md#31-session)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_NOT_HOST`; `MEDIA_DISABLED`; `MEDIA_SESSION_ENDED`; `MEDIA_INVALID_STATE`; `MEDIA_SESSION_LIMIT_REACHED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — VoiceRoomsModule.start / MediaVoiceRoomsModule.start. Dashboard — startVoiceRoom.
- Test reference — TestVoiceAndQueueMatrix.

### POST `/voice-rooms/:roomId/end`

Surface **both**. Access W, U, H. Handler `EndSession`.

- Request — —
- Response — `200` — [Session](../../../media.md#31-session)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — VoiceRoomsModule.end / MediaVoiceRoomsModule.end. Dashboard — endVoiceRoom.
- Test reference — TestVoiceAndQueueMatrix.

### POST `/voice-rooms/:roomId/transfer-host`

Surface **both**. Access W, U, H (owner). Handler `TransferHost`.

- Request — `{participant_id*}`
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INSUFFICIENT_RANK` (actor is not the owner); `MEDIA_PARTICIPANT_NOT_FOUND`; `MEDIA_INVALID_STATE` (target not connected/removed); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — VoiceRoomsModule.transferHost / MediaVoiceRoomsModule.transferHost. Dashboard — transferVoiceHost.
- Test reference — TestVoiceRoom.

### POST `/voice-rooms/:roomId/join`

Surface **both**. Access W, U?. Handler `Join`.

- Request — Same as session join.
- Response — `200` — Same as session join.
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INVALID_REQUEST` (malformed JSON); Same as session join.; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — VoiceRoomsModule.join / MediaVoiceRoomsModule.join. Dashboard — —.
- Test reference — TestVoiceRoom.

### GET `/voice-rooms/:roomId/participants`

Surface **both**. Access R. Handler `ListSessionParticipants`.

- Request — Query: `status` (waiting|ready|joined|left|kicked|banned), `publishers_only=true`, `is_publisher=true|false`, `voice_role`, `limit` (default 50, max 200), `offset`.
- Response — `200` — `{items: Participant[], total, limit, offset, has_more}`
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — VoiceRoomsModule.participants / MediaVoiceRoomsModule.participants. Dashboard — listVoiceParticipants.
- Test reference — TestVoiceAndQueueMatrix.

### POST `/voice-rooms/:roomId/participants/:participantId/raise-hand`

Surface **both**. Access W, P. Handler `VoiceAction(raise-hand)`.

- Request — —
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — VoiceRoomsModule.raiseHand / MediaVoiceRoomsModule.raiseHand. Dashboard — —.
- Test reference — TestVoiceAndQueueMatrix.

### POST `/voice-rooms/:roomId/participants/:participantId/lower-hand`

Surface **both**. Access W, P. Handler `VoiceAction(lower-hand)`.

- Request — —
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — VoiceRoomsModule.lowerHand / MediaVoiceRoomsModule.lowerHand. Dashboard — —.
- Test reference — TestVoiceAndQueueMatrix.

### POST `/voice-rooms/:roomId/participants/:participantId/promote`

Surface **both**. Access W, U, H. Handler `VoiceAction(promote)`.

- Request — —
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INSUFFICIENT_RANK`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — VoiceRoomsModule.promote / MediaVoiceRoomsModule.promote. Dashboard — voiceAction.
- Test reference — TestVoiceAndQueueMatrix.

### POST `/voice-rooms/:roomId/participants/:participantId/demote`

Surface **both**. Access W, U, H. Handler `VoiceAction(demote)`.

- Request — —
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INSUFFICIENT_RANK`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — VoiceRoomsModule.demote / MediaVoiceRoomsModule.demote. Dashboard — voiceAction.
- Test reference — TestVoiceRoom.

### POST `/voice-rooms/:roomId/participants/:participantId/mute`

Surface **both**. Access W, U, H. Handler `VoiceAction(mute)`.

- Request — —
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INSUFFICIENT_RANK`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — VoiceRoomsModule.mute / MediaVoiceRoomsModule.mute. Dashboard — voiceAction.
- Test reference — TestVoiceAndQueueMatrix.

### POST `/voice-rooms/:roomId/participants/:participantId/unmute`

Surface **both**. Access W, U, H. Handler `VoiceAction(unmute)`.

- Request — —
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INSUFFICIENT_RANK`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — VoiceRoomsModule.unmute / MediaVoiceRoomsModule.unmute. Dashboard — voiceAction.
- Test reference — TestVoiceAndQueueMatrix.

### POST `/voice-rooms/:roomId/participants/:participantId/accept-hand`

Surface **both**. Access W, U, H. Handler `VoiceAction(accept-hand)`.

- Request — —
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INSUFFICIENT_RANK`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — VoiceRoomsModule.acceptHand / MediaVoiceRoomsModule.acceptHand. Dashboard — voiceAction.
- Test reference — TestVoiceRoom.

### POST `/voice-rooms/:roomId/participants/:participantId/reject-hand`

Surface **both**. Access W, U, H. Handler `VoiceAction(reject-hand)`.

- Request — —
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INSUFFICIENT_RANK`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — VoiceRoomsModule.rejectHand / MediaVoiceRoomsModule.rejectHand. Dashboard — voiceAction.
- Test reference — TestVoiceAndQueueMatrix.

### POST `/voice-rooms/:roomId/participants/:participantId/add-moderator`

Surface **both**. Access W, U, H. Handler `VoiceAction(add-moderator)`.

- Request — —
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INSUFFICIENT_RANK`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — VoiceRoomsModule.addModerator / MediaVoiceRoomsModule.addModerator. Dashboard — voiceAction.
- Test reference — TestVoiceAndQueueMatrix.

### POST `/voice-rooms/:roomId/participants/:participantId/remove-moderator`

Surface **both**. Access W, U, H. Handler `VoiceAction(remove-moderator)`.

- Request — —
- Response — `200` — [Participant](../../../media.md#32-participant)
- Errors — SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INSUFFICIENT_RANK`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — VoiceRoomsModule.removeModerator / MediaVoiceRoomsModule.removeModerator. Dashboard — voiceAction.
- Test reference — TestVoiceAndQueueMatrix.

### GET `/signal`

Surface **sdk**. Access R (WebSocket). Handler `SignalUpgrade→SignalHandle`.

- Request — Query: `session_id*`, `role` (publisher|subscriber, default subscriber), `participant_token` (recommended) or `token` (end-user JWT, implicit join), `breakout_room_id?`, `display_name?`, `platform?`, `sdk_version?`, `app_version?`, `network_type?`.
- Response — `101 Switching Protocols`, then [signaling frames](SIGNALING_AND_EVENTS.md).
- Errors — API-key errors 401/403 (platform `extauth` codes); `MEDIA_SESSION_NOT_FOUND`; `MEDIA_SESSION_ENDED`; `MEDIA_INVALID_STATE`; `MEDIA_DISABLED`; `MEDIA_KICKED`; `MEDIA_BANNED`; `MEDIA_NOT_ADMITTED`; `MEDIA_WAITING_ROOM_REQUIRED`; `MEDIA_IN_BREAKOUT`; `MEDIA_BREAKOUT_NOT_FOUND`; `MEDIA_PUBLISH_NOT_ALLOWED`; `MEDIA_SESSION_FULL`; `MEDIA_GUESTS_NOT_ALLOWED`; `MEDIA_ROOM_LOCKED`; `MEDIA_PARTICIPANT_MISMATCH`; `MEDIA_UNAUTHORIZED`; `MEDIA_INVALID_REQUEST`; `MEDIA_INTERNAL` (500, generic message)
- JS / Flutter — MediaConnection / MediaSignalingConnection. Dashboard — —.
- Test reference — TestAttendanceAndAuditEndpoints.


## Schema and error interpretation

`*` marks a required input in the summaries and `?` marks an optional input. Source DTOs distinguish an absent partial-update pointer from a submitted `false`/`0`. UUIDs are JSON strings and timestamps use Go's RFC 3339 JSON time encoding. JSON metadata is an object/raw JSON at its declared boundary. Query values, JSON body fields and path parameters are distinct. All path IDs pass through `uuidParam`; malformed UUIDs can produce `MEDIA_INVALID_REQUEST` before a route's more specific domain error. No path uses a caller-supplied project ID as authority on the SDK surface.

| Wire summary in this inventory | Exact schema authority and conversion |
|---|---|
| Create / update session | `dto.CreateSessionRequest`, `dto.UpdateSessionRequest` in [requests.go](../../../../backend/internal/modules/media/dto/requests.go); service creation/update applies defaults and field validation. `host_user_id` is ignored when an end-user JWT supplies the owner. A write API key without that JWT can submit it, so trusted-server intent needs credential policy, not reliance on this field's comment. |
| Create / update voice room | `dto.CreateVoiceRoomRequest`, `dto.UpdateVoiceRoomRequest` in the same request source. Voice sessions return `dto.SessionResponse`. |
| Join | `dto.JoinRequest` → `dto.JoinResponse`, including the exact `participant_token_expires_at` and `signal_path` wire names. |
| Media state / client telemetry | `dto.MediaStateRequest`, `dto.TelemetryRequest`. Telemetry values describe client observations and are not independent server quality measurements. |
| Self / moderation action body | `Handlers.Self` parses `{reason,request_type}`; `Handlers.Moderate` parses `{reason,role}` in [participant handlers](../../../../backend/internal/modules/media/api/handlers_participants.go). Individual action branches determine which fields matter. |
| Waiting / host transfer / breakout | `dto.ReasonRequest`, `dto.TransferHostRequest`, `dto.BreakoutRoomRequest`. Decision and move/return authorization also use the scoped session and target lookup. |
| Queue mutations | `dto.JoinSpeakerQueueRequest`, `dto.PromoteSpeakerRequest`, `dto.SpeakerPriorityRequest`. Enqueue's body participant must be the SDK caller. |
| Partial project settings | `dto.UpdateSettingsRequest`; read/update data serializes [model.MediaSettings](../../../../backend/internal/modules/media/model/media_settings.go) including configured TURN fields. There is no redacted read DTO in this inspected route. |
| Session / Participant | `dto.SessionResponse`, `dto.ParticipantResponse`, `ToSession`, `ToParticipant` in [responses.go](../../../../backend/internal/modules/media/dto/responses.go). Session join secrets are conditionally included. Participant IP, user agent and email are populated only for the dashboard surface. |
| Join / Overview / WaitingEntry / BreakoutRoom / SpeakerQueue | Named DTOs in the same response source. `BreakoutRoom` embeds `model.BreakoutRoom` plus `participant_ids`; `Overview` includes `updated_at`. |
| Track / UsageDay | [model.LiveTrack](../../../../backend/internal/modules/media/model/live_track.go) / [model.LiveUsage](../../../../backend/internal/modules/media/model/live_usage.go). Bandwidth is recorded publisher ingress, not outbound subscription or TURN billing. |
| SessionEvent / AuditEntry | [model.LiveSessionEvent](../../../../backend/internal/modules/media/model/live_session_event.go) / [model.LiveLog](../../../../backend/internal/modules/media/model/live_log.go). These descriptive names do not introduce new wire object types. |
| PermissionRequest / PermissionAuditEntry | [model.PermissionRequest](../../../../backend/internal/modules/media/model/permission_request.go) / [model.PermissionAudit](../../../../backend/internal/modules/media/model/permission_audit.go). |
| SpeakerQueueEntry / AttendanceRecord / attendance summary | [model.SpeakerQueueEntry](../../../../backend/internal/modules/media/model/speaker_queue.go), [model.AttendanceRecord and ParticipantAttendanceSummary](../../../../backend/internal/modules/media/model/attendance_record.go). |

The linked DTO/model declarations provide the complete field/type definitions for each named shape above. `api/context.go` supplies the success/list envelope and pagination. Invalid/nonpositive limit falls back to the endpoint default, limit caps at 200, and negative/invalid offset becomes zero. Session/voice/participant/track/permission-audit/audit lists default to 50; session timeline and attendance events default to 200. A static summary records the current binding and does not constitute runtime validation of every serialization branch.

Media's `errors.Respond` returns `{success:false,error:{code,message}}`; an internal failure becomes `MEDIA_INTERNAL` with generic `internal server error`, while its cause stays in the server log. A request can fail earlier in platform key or dashboard middleware with a different platform code. The code-to-status map in [errors.go](../../../../backend/internal/modules/media/errors/errors.go) is authoritative.

| HTTP status | Media codes |
|---|---|
| 400 | `MEDIA_INVALID_REQUEST` |
| 401 | `MEDIA_UNAUTHORIZED` |
| 403 | `MEDIA_FORBIDDEN`, `MEDIA_PROJECT_ACCESS_DENIED`, `MEDIA_NOT_HOST`, `MEDIA_INSUFFICIENT_RANK`, `MEDIA_PARTICIPANT_MISMATCH`, `MEDIA_DISABLED`, `MEDIA_MODERATION_DISABLED`, `MEDIA_GUESTS_NOT_ALLOWED`, `MEDIA_ROOM_LOCKED`, `MEDIA_KICKED`, `MEDIA_BANNED`, `MEDIA_PUBLISH_NOT_ALLOWED`, `MEDIA_WAITING_ROOM_REQUIRED`, `MEDIA_NOT_ADMITTED`, `MEDIA_INVALID_PASSWORD` |
| 404 | `MEDIA_SESSION_NOT_FOUND`, `MEDIA_PARTICIPANT_NOT_FOUND`, `MEDIA_BREAKOUT_NOT_FOUND`, `MEDIA_WAITING_ENTRY_NOT_FOUND`, `MEDIA_SPEAKER_ENTRY_NOT_FOUND`, `MEDIA_REQUEST_NOT_FOUND`, `MEDIA_NOT_FOUND` |
| 409 | `MEDIA_IN_BREAKOUT`, `MEDIA_SESSION_ENDED`, `MEDIA_INVALID_STATE`, `MEDIA_CONFLICT`, `MEDIA_SESSION_FULL`, `MEDIA_SESSION_LIMIT_REACHED` |
| 422 | `MEDIA_VALIDATION_FAILED` |
| 500 | `MEDIA_INTERNAL`; unknown/untyped failures map to internal behavior |

Signaling frame errors such as `SDP_ERROR` and `INVALID_MESSAGE` have their own wire contract in [signaling and events](SIGNALING_AND_EVENTS.md). A browser cannot reliably read a rejected WebSocket upgrade's JSON body. Apps should use a bounded preflight and authoritative state fetch when deciding whether to retry.
