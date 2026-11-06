# Media Engine — Feature Matrix

**Canonical location:** `src/media/MEDIA_FEATURE_MATRIX.md` (this file); `docs/MEDIA_FEATURE_MATRIX.md` points here.

Status vocabulary: COMPLETED, CURRENTLY SUPPORTED, FUTURE EXTENSION, REQUIRES BACKEND CHANGE, REQUIRES SDK CHANGE, UNSUPPORTED.

**Flutter column:** every entry is a method/constant whose route or code is statically verified against the backend (`dart_route_parity.py`, 105/105) and covered by `test/media_test.dart`, which passes (`flutter test` 195/195, Flutter 3.38.9 on the owner's Mac). A row is COMPLETED only when its backend behaviour is covered by an executed Go test.

"Live" tests are automated simulation: Pion peers (`tests/webrtc_e2e_test.go`) and the real Web SDK on libwebrtc with synthetic media (`TestWebSDKInterop`, 40 checks). No physical camera, microphone, screen capture or browser UI was used.

| Feature | Backend | Public API | Realtime | Web SDK | Flutter SDK | Admin UI | Tests | Status |
|---|---|---|---|---|---|---|---|---|
| Session lifecycle (create/get/update/start/end/cancel/archive/purge) | `service/sessions.go` | `/v1/media/sessions*` | `session_started/updated/ended/archived` | `media.sessions` | `MediaSessions` | MediaSessions, MediaSessionDetail | `TestSessionLifecycle`, `TestSweeper` | COMPLETED |
| Start authorization (owner or privileged only) | `api/handlers_sessions.go StartSession` | `POST .../start` | — | `sessions.start` | `sessions.start` | MediaSessions | `TestSessionLifecycle` | COMPLETED |
| Join / leave / rejoin (same identity, no duplicate row) | `service/participants.go Join`, `recordLeave` | `POST .../join`, `.../leave` | `participant_joined/left/reconnected` | `sessions.join`, `participants.leave` | same | MediaParticipants | `TestWebRTCIdentityTravelsWithMedia`, `TestPresenceEvents` | COMPLETED |
| Identity on events and wire (Auth display name; msid = participant id) | `service/identity.go`, `engine/room.go SubscriberStreamID` | event `participant` view | all participant events | `parseRemoteStreamId` | `parseRemoteStreamId` | ParticipantDirectory | `TestWebRTCIdentityTravelsWithMedia`, `TestSubscriberStreamID`, SDK parse tests | COMPLETED |
| Reconnect without duplicates (stale connection superseded) | `engine/room.go Join` | signalling `MEDIA_SUPERSEDED` | — | `mediaReconnectDecision` | `decideSignalingReconnect` | — | `TestWebRTCReconnectSupersedesStaleConnection`, `TestWebRTCEndToEnd`, interop | COMPLETED |
| Failed join / refused handshake surfaces (no hang) | `api/signaling.go` (refusal logged) | `GET /v1/media/signal` HTTP error | — | `connect()` rejects on error-only failure | `connect()` throws | — | 2 JS unit tests, interop waiting-room check | COMPLETED |
| Participant state / presence | `service/participants.go` | `GET .../participants*` | participant events | `sessions.participants`, `participants.*` | same | MediaParticipants/Publishers/Subscribers | `TestReadEndpoints`, `TestPresenceEvents` | COMPLETED |
| Microphone (publish, mute, unmute, force-mute) | `service/policy.go`, `engine` per-packet policy | `.../mute`, `/unmute`, `/force-mute`, `PATCH .../media-state` | `participant_muted/unmuted/force_muted` | `moderation.*`, `participants.updateMediaState` | same | MediaSessionDetail | `TestWebRTCMuteAndScreenShareLifecycle`, `TestWebRTCEndToEnd`, `TestModerationMatrix` | COMPLETED |
| Mute survives reconnect (server-authoritative) | `ConnectionOpened → SetPolicy` | — | — | — | — | — | `TestWebRTCMuteAndScreenShareLifecycle` | COMPLETED |
| Camera (publish, hide/show, permission) | `service/policy.go` | `.../hide-video`, `/show-video`, permission routes | `participant_video_hidden/visible` | `moderation.*` | same | MediaSessionDetail | `TestWebRTCEndToEnd`, `TestModerationMatrix` | COMPLETED |
| Screen share (start, stop, restart, revoke) | `engine/room.go`, `service/sfu_hooks.go` | `.../stop-screen-share`, permission routes | `screen_share_started/stopped` | `permissions.stopScreenShare` | same | MediaSessionDetail, MediaTracks | `TestWebRTCMuteAndScreenShareLifecycle`, `TestWebRTCEndToEnd` | COMPLETED |
| Track lifecycle (persist, end, stats) | `service/sfu_hooks.go` | `GET .../tracks` | `participant_media_state_changed` | `sessions.tracks` | same | MediaTracks | `TestWebRTCEndToEnd` | COMPLETED |
| Waiting room | `service/rooms.go` | `.../waiting-room/*` | `waiting.*` | `media.waitingRoom` | same | MediaWaitingQueue | `TestWaitingRoom` | COMPLETED |
| Speaker queue | `service/rooms.go` | `.../speaker-queue*` | `speaker_queue.updated` | `media.speakerQueue` | same | MediaSessionDetail | `TestSpeakerQueueAndAttendance`, `TestVoiceAndQueueMatrix` | COMPLETED |
| Moderation (rank-guarded, atomic pin) | `service/moderation.go` | `.../participants/:id/<action>` | per-action events | `media.moderation` | same | ModerationPanel | `TestHostAuthorizationAndRanks`, `TestModerationMatrix`, `TestPinUnpinsOthers` | COMPLETED |
| Kick / ban (sticky across reconnect) | `service/moderation.go` | `.../kick`, `/ban` | `participant_kicked/banned` | `moderation.kick/ban` | same | ModerationPanel | `TestKickAndBanAreSticky`, `TestWebRTCEndToEnd` | COMPLETED |
| Breakout rooms (isolated media) | `service/rooms.go` | `.../breakout-rooms*` | `breakout.*` | `media.breakoutRooms` | same | MediaBreakoutRooms | `TestBreakoutRooms`, `TestWebRTCBreakoutIsolation` | COMPLETED |
| Attendance | `service/participants.go` | `.../attendance*` | `attendance.joined/left` | `media.attendance` | same | MediaSessionDetail | `TestAttendanceAndAuditEndpoints`, `TestSpeakerQueueAndAttendance` | COMPLETED |
| Voice rooms (stage/audience, audio-only) | `service/voice.go` | `/v1/media/voice-rooms*` | `voice.*`, `voice_room.*` | `media.voiceRooms` | same | MediaVoiceRooms, MediaVoiceRoomDetail | `TestVoiceRoom`, `TestWebRTCVoiceRoomIsAudioOnly` | COMPLETED |
| Analytics / usage / overview | `repository/observability.go` | `/overview`, `/usage` | — | `media.analytics`, `media.usage` | same | MediaOverview, MediaAnalytics, MediaUsage | `TestReadEndpoints`, `TestComputeQuality` | COMPLETED |
| Telemetry & connection quality | `service/participants.go ComputeQuality` | `PATCH .../telemetry` | — | `media.telemetry` | same | MediaDevices | `TestComputeQuality` | COMPLETED |
| Audit log | `service/audit.go` | admin `/audit`, `.../permission-audit` | — | `permissions.audit` | same | MediaAudit | `TestAttendanceAndAuditEndpoints` | COMPLETED |
| Settings (all fields enforced) | `service/settings.go` | `/settings` | — | `media.settings` | same | MediaSettings | `TestReadEndpoints`, `TestConcurrencyLimits` | COMPLETED |
| Tenant isolation / API-key scopes / token forgery | `api/middleware.go` | all | channel guard | — | — | — | `TestTenantIsolation`, `TestKeyScopes`, `TestParticipantSpoofing`, `TestMediaChannelsAreServerOnly` | COMPLETED |
| Error model (64 codes, no leaks) | `errors/errors.go` | all | — | `MediaError` classes | `MediaException` | errorText | `TestEveryCodeHasAClientStatus`, `TestWrapHidesCause` | COMPLETED |
| Fresh-database migrations (58) | `migrations/` | — | — | — | — | — | executed fresh-DB boot, `TestMigration014UpgradePath` | COMPLETED |
| Rate limiting / abuse throttling | none (no platform limiter) | — | — | — | — | — | — | FUTURE EXTENSION |
| Prometheus metrics endpoint | none | — | — | — | — | — | — | FUTURE EXTENSION |
| Simulcast / SVC | none | — | — | — | — | — | — | UNSUPPORTED |
| Multi-instance SFU | per-process state | — | — | — | — | — | — | FUTURE EXTENSION |
| Node (non-bundler) consumption of `supersosdk` | — | — | — | bundler-only ESM `dist/` | — | — | packed tarball built with Vite | REQUIRES SDK CHANGE |

## Verification dispositions

| Check | Disposition | Evidence |
|---|---|---|
| Go build / vet / tests / race / fresh-DB migrations | PASS — VERIFIED | final report §Test report |
| Web SDK build / typecheck / 137 tests | PASS — VERIFIED | `npm run build && npm run typecheck && npm test` |
| Web SDK ↔ backend ↔ libwebrtc interop (40 checks) | PASS — VERIFIED (automated simulation) | `TestWebSDKInterop` |
| Admin frontend `tsc -b` + `vite build` | FIXED — VERIFIED | corrupted native binaries replaced; build OK |
| Flutter `dart analyze` (0 errors / 0 warnings) + `flutter test` 195/195 | FIXED — VERIFIED | `superso_flutter_sdk/.verify_logs/flutter_verify.log` |
| Acceptance kit (scripts, web + Flutter participants, guide, checklist) | PASS — VERIFIED | `run_automated.sh` green; start/stop verified; web participant tsc + vite build; Flutter participant analyze + test + `flutter build macos` |
| Physical camera/mic/screen in real browsers; Web host + Flutter participant | IMPLEMENTED — PHYSICAL ACCEPTANCE PENDING | owner runs `acceptance/media/run_acceptance.command` and fills `acceptance/media/CHECKLIST.md` |
