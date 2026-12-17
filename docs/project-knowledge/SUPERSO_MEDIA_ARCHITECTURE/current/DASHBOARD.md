# Dashboard workflows and telemetry

The existing owner dashboard has fourteen top-level Media tabs and session/voice-room detail pages. Each suffix below is relative to the authenticated project's admin Media prefix. The inspected UI uses REST for snapshots and actions, and SSE for refresh. A static binding verifies the control source and service call, not current browser operability. [Navigation](../../../../frontend/src/pages/projects/media/MediaLayout.tsx) · [pages](../../../../frontend/src/pages/projects/media) · [service bindings](../../../../frontend/src/services/media.service.ts) · [complete operations](HTTP_INVENTORY.md)

| Page | Current backend contract | Interpretation and design |
|---|---|---|
| Overview | GET /overview, /sessions | Preserve live counts, recent sessions and permission stats. Show a stale timestamp if refresh fails. |
| Sessions and history | /sessions list/create; start/end/cancel/archive/purge actions | Keep historical and active filters within one directory. Expose destructive actions only with state preconditions. |
| Session detail | /sessions/:sessionId plus participants, speakers, timeline, tracks, permission-requests, permission-audit, attendance, speaker-queue and participant moderation | Re-fetch authoritative state on event or after error. Show server confirmation for force mute, stage, camera/screen grant, pin and spotlight. |
| Participants | /participants, /participants/:participantId | Cross-session directory and participant detail with latest known state. |
| Publishers | /participants?is_publisher=true | Participant-level filter; label as such. |
| Subscribers | /participants?is_publisher=false | Means receive-only/non-publishing participants by stored flag. It excludes people who both publish and subscribe and does not count subscriber transports. |
| Voice rooms and detail | /voice-rooms and room start/end/join/participants/transfer-host and voice actions; timeline and audit by session | Preserve moderator, hand, speaker and listener semantics. |
| Breakout rooms | /sessions/:sessionId/breakout-rooms; move/return, close, close-all, rename and delete | Display durable assignment separately from successful reconnection. |
| Waiting queue | /sessions/:sessionId/waiting-room/queue, admit-all and entry admit/reject/ban | Admission state is durable. Avoid announcing that media connected on admission. |
| Tracks | /sessions/:sessionId/tracks and participants | Per-track source, codec, SSRC, packet/byte counters and lifecycle. Zero/absent telemetry cannot establish measured quality. |
| Devices | /participants and participant client metadata | Device observation, not a camera inventory or remote hardware controller. |
| Analytics | /usage?days=… | Aggregates daily joins, sessions, duration and peaks. Distinct people or subscriber playback time require a defined metric first. |
| Usage | /usage?days=… | Current track-end `st.Bytes` counts incoming RTP bytes per publisher. TURN, outbound fan-out, retransmits, recording and provider billing need separate meters. |
| Audit logs | /audit with filter and pagination | Distinguish permission audit, session timeline and best-effort operational logs. |
| Settings | GET/PUT /settings | Persist limits, media feature toggles, ICE settings and capture hints. Project read response currently returns the settings model. Design write-only relay configuration and redacted read DTO before private-room rollout. |

Developer-facing proposed additions are quality percentiles with sample size and time window, quota utilization with explicit units, recorder state and artifact retention. Gate them on a documented measurement source and a project-scoped management API. Operator-only proposed telemetry includes node placement, open peer connections by role, load/packet drops, ICE candidate-pair and relay ratios, drain status and recording-worker backlog. Keep infrastructure identities and cross-project traffic in an operator-only surface. Until a collector exists, show “unavailable.” [RTP counter origin](../../../../backend/internal/modules/media/engine/room.go) · [track-end accounting](../../../../backend/internal/modules/media/service/sfu_hooks.go) · [action tests](../../../../frontend/tests/media/actionRunner.test.ts) · [existing control inventory](../../../internal/MEDIA_CONTROL_INVENTORY.md)
