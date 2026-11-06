"""Generates docs/media.md endpoint reference from a structured spec and
verifies that the spec covers exactly the routes in docs/internal/media-routes.txt."""
import re, sys

ROOT = sys.argv[1]
import os
HERE = os.path.dirname(os.path.abspath(__file__))
SDK = "https://api.superso.live/v1/media"
ADM = "https://api.superso.live/api/v1/projects/:projectId/media"

ROUTES = open(f"{ROOT}/docs/internal/media-routes.txt").read().splitlines()
SDK_ROUTES = {l.replace("/v1/media", "", 1) for l in ROUTES if " /v1/media" in l}
ADM_ROUTES = {l.replace("/api/v1/projects/:projectId/media", "", 1) for l in ROUTES if " /api/v1/projects/" in l}

SESSION = "`Session` (§3.1)"
PART = "`Participant` (§3.2)"
LIST = lambda t: f"`{{items: {t}[], total, limit, offset, has_more}}`"

E = []  # endpoint specs


def ep(group, method, path, auth, purpose, req="—", resp="—", errors=(), status=200, notes=""):
    E.append(dict(group=group, method=method, path=path, auth=auth, purpose=purpose, req=req, resp=resp,
                  errors=list(errors), status=status, notes=notes))


PAGE = "Query: `limit` (default 50, max 200), `offset`."
PFILTER = "Query: `status` (waiting|ready|joined|left|kicked|banned), `publishers_only=true`, `is_publisher=true|false`, `voice_role`, `limit`, `offset`."

# ── Project ──────────────────────────────────────────────────────────────────
G = "Project"
ep(G, "GET", "/overview", "R", "Live counters and today's usage for the project dashboard.",
   resp="`{active_sessions, active_publishers, active_subscribers, live_sessions, today_sessions, today_publishers, today_participants, today_duration_sec, today_bandwidth_bytes, peak_concurrent_participants, peak_concurrent_publishers, media_enabled, permission_stats}`")
ep(G, "GET", "/usage", "R", "Daily usage rows (sessions, participants, publishers, minutes, bandwidth, peaks).",
   req="Query: `days` (1–90, default 30).", resp="`{usage: UsageDay[], days}`")
ep(G, "GET", "/settings", "R", "Project media settings (created with defaults on first read).", resp="`Settings` (§3.5)")
ep(G, "PUT", "/settings", "D", "Partial update of project media settings. Every field is optional.",
   req="`Settings` fields (§3.5) except `id`, `project_id`, timestamps.", resp="`Settings`",
   errors=["MEDIA_VALIDATION_FAILED (negative limits, connection_timeout_sec outside 15–600, default_resolution not one of 180p…2160p, stun_urls not stun:/stuns:, turn_url not turn:/turns:)"])
ep(G, "GET", "/audit", "admin", "Media audit log (every mutating operation; see §6).",
   req=PAGE + " Filters: `session_id`, `event_type`.", resp=LIST("AuditEntry"))
ep(G, "GET", "/events", "admin", "Dashboard live feed for the whole project (Server-Sent Events).",
   resp="`text/event-stream`: `event: <name>` / `data: {project_id, session_id, event, data, at}`; `: keep-alive` every 15 s.")
ep(G, "GET", "/participants", "R", "Participants across every session of the project.", req=PFILTER, resp=LIST("Participant"))
ep(G, "GET", "/participants/:participantId", "R", "One participant (any session of the project) with its tracks.",
   resp="`{participant: Participant, tracks: Track[]}`", errors=["MEDIA_PARTICIPANT_NOT_FOUND"])
ep(G, "PATCH", "/participants/:participantId/telemetry", "W, P", "Client WebRTC statistics push; drives `connection_score`/`network_quality`.",
   req="`{bitrate_kbps?, packet_loss_pct?, rtt_ms?, jitter_ms?, network_type?, ice_state?, dtls_state?}`",
   resp="`Participant` (200), or `null` with 202 when `analytics_enabled=false` (accepted, not stored).",
   errors=["MEDIA_PARTICIPANT_NOT_FOUND", "MEDIA_PARTICIPANT_MISMATCH", "MEDIA_VALIDATION_FAILED (negative values, packet_loss_pct > 100)"])

# ── Sessions ─────────────────────────────────────────────────────────────────
G = "Sessions"
ep(G, "GET", "/sessions", "R", "List sessions (video/audio; voice rooms are listed under `/voice-rooms`).",
   req=PAGE + " Filter: `status`.", resp=LIST("Session"))
ep(G, "POST", "/sessions", "W, U?", "Create a session. With an end-user token the user is the owner (becomes host on first join); a trusted server may pass `host_user_id` instead. Without either the session is server-managed.",
   req="`{title*, description?, type? (video|audio), visibility? (public|private|invite_only|password_protected), password? (required for password_protected, 4–128 chars), session_mode? (conference|classroom|webinar), max_publishers?, max_participants?, waiting_room?, screen_share_enabled?, guest_allowed?, attendance_enabled?, allow_self_unmute?, host_leave_timeout_sec?, topic?, scheduled_at?, expires_at?, metadata?, host_user_id?}`",
   resp=SESSION, status=201,
   errors=["MEDIA_DISABLED", "MEDIA_VALIDATION_FAILED (title 1–200 chars, type/visibility/session_mode enums, capacities > 0, host_leave_timeout_sec 0–86400, password rules, expires_at must be in the future)"])
ep(G, "GET", "/sessions/by-join-token", "R", "Resolve an invitation token to its session (private / invite-only sessions).",
   req="Query: `join_token*`.", resp="`{session: Session, valid}`", errors=["MEDIA_INVALID_REQUEST (missing token)", "MEDIA_SESSION_NOT_FOUND"])
ep(G, "GET", "/sessions/:sessionId", "R", "Get one session. `join_token` is only returned to the dashboard, the owner and privileged participants.", resp=SESSION)
ep(G, "PATCH", "/sessions/:sessionId", "W, U, H", "Partial update of a session's configuration (host only).",
   req="`{title?, description?, topic?, room_locked?, waiting_room?, guest_allowed?, screen_share_enabled?, allow_self_unmute?, max_publishers?, max_participants?, host_leave_timeout_sec?}`",
   resp=SESSION, errors=["MEDIA_SESSION_ENDED", "MEDIA_VALIDATION_FAILED"], notes="Event `session_updated`.")
ep(G, "POST", "/sessions/:sessionId/start", "W (+ U, H when the session has an owner)", "Start a scheduled/waiting session (idempotent on a live session). Enforces `max_sessions`.",
   resp=SESSION, errors=["MEDIA_NOT_HOST", "MEDIA_DISABLED", "MEDIA_SESSION_ENDED", "MEDIA_INVALID_STATE", "MEDIA_SESSION_LIMIT_REACHED"], notes="Event `session_started`.")
ep(G, "POST", "/sessions/:sessionId/end", "W, U, H", "End a live session for everyone (idempotent). Every signaling socket receives `disconnect {MEDIA_SESSION_ENDED}`.",
   resp=SESSION, notes="Event `session_ended {ended_reason: host_ended}`.")
ep(G, "DELETE", "/sessions/:sessionId", "W, U, H", "Cancel a session (history kept; status `cancelled`). A live session is ended first.",
   resp=SESSION, notes="Event `session_ended {ended_reason: cancelled}`.")
ep(G, "POST", "/sessions/:sessionId/archive", "admin", "Archive an ended/cancelled session.", resp=SESSION,
   errors=["MEDIA_INVALID_STATE (not ended/cancelled)"], notes="Event `session_archived`.")
ep(G, "DELETE", "/sessions/:sessionId/purge", "admin", "Hard-delete an ended/cancelled/archived session and every row it owns. The audit log keeps a `session.purged` entry.",
   resp="`null`", errors=["MEDIA_INVALID_STATE (live/scheduled session)"])
ep(G, "GET", "/sessions/:sessionId/events", "admin", "Dashboard live feed for one session (Server-Sent Events, same frames as `/events`).",
   resp="`text/event-stream`")
ep(G, "POST", "/sessions/:sessionId/join", "W, U?", "The single admission gate (contract §5). Authenticated users always get the same participant row; guests get a new row unless `participant_token` resumes one. Returns the participant token used for every participant-scoped call and for signaling.",
   req="`{display_name? (guests), password?, join_token?, participant_token?, platform?, sdk_version?, app_version?, network_type?}`",
   resp="`{participant: Participant, participant_token, participant_token_expires_at, admission: admitted|waiting, waiting_entry?, breakout_room_id?, ice_servers, media_constraints, signal_path}`",
   errors=["MEDIA_SESSION_ENDED", "MEDIA_INVALID_STATE (not started)", "MEDIA_DISABLED", "MEDIA_KICKED", "MEDIA_BANNED", "MEDIA_GUESTS_NOT_ALLOWED", "MEDIA_ROOM_LOCKED", "MEDIA_INVALID_PASSWORD", "MEDIA_FORBIDDEN (missing/invalid join_token)", "MEDIA_PARTICIPANT_MISMATCH (participant_token of another session/user)", "MEDIA_UNAUTHORIZED (invalid access token)"],
   notes="Waiting room: `admission: waiting` + `waiting.participant_joined`.")
ep(G, "GET", "/sessions/:sessionId/participants", "R", "Participants of a session.", req=PFILTER, resp=LIST("Participant"))
ep(G, "GET", "/sessions/:sessionId/speakers", "R", "Participants currently speaking (server-side audio-level detection).", resp="`{speakers: Participant[], count}`")
ep(G, "GET", "/sessions/:sessionId/timeline", "R", "Session event timeline (created, started, joins, leaves, tracks, ended…).", req=PAGE, resp=LIST("SessionEvent"))
ep(G, "GET", "/sessions/:sessionId/tracks", "R", "Every published track (open and ended) with codec, ssrc, packets/bytes/keyframes, duration.", req=PAGE, resp=LIST("Track"))
ep(G, "GET", "/sessions/:sessionId/permission-requests", "R, U, H", "Pending camera/microphone/screen/stage requests.", resp="`{requests: PermissionRequest[], total}`")
ep(G, "GET", "/sessions/:sessionId/permission-audit", "R, U, H", "Before/after snapshots of every permission change.", req=PAGE, resp=LIST("PermissionAuditEntry"))

# ── Participant (self) ───────────────────────────────────────────────────────
G = "Participant"
ep(G, "GET", "/sessions/:sessionId/participants/:participantId", "R", "One participant of the session (public view on the SDK).", resp=PART)
ep(G, "POST", "/sessions/:sessionId/participants/:participantId/leave", "W, P", "Leave immediately: closes the participant's signaling sockets (`disconnect {MEDIA_LEFT}`) and records the departure.",
   resp="`null`", notes="Events `participant_left`, `attendance.left`.")
ep(G, "PATCH", "/sessions/:sessionId/participants/:participantId/media-state", "W, P", "Report the client's media state. Enabling a source the server policy forbids is refused; enabling the microphone while muted (and allowed) clears `is_muted`.",
   req="`{camera_enabled?, microphone_enabled?, screen_share_active?}`", resp=PART,
   errors=["MEDIA_FORBIDDEN (force-muted, permission revoked, muted with can_unmute=false, screen not permitted)", "MEDIA_KICKED", "MEDIA_SESSION_ENDED", "MEDIA_VALIDATION_FAILED (empty body)"],
   notes="Event `participant_media_state_changed` (+ `participant_unmuted {self: true}`).")
SELF = {
    "request-stage": ("Ask to join the stage (webinar/classroom). Re-requesting is idempotent.", "`{reason?}`", "participant_requested_stage, participant_state_changed"),
    "cancel-stage-request": ("Withdraw a pending stage request.", "—", "participant_cancelled_request, participant_state_changed"),
    "accept-stage-invite": ("Accept a host's stage invitation (becomes a publisher).", "—", "participant_invite_accepted, participant_promoted, participant_state_changed"),
    "decline-stage-invite": ("Decline a host's stage invitation.", "—", "participant_invite_declined, participant_state_changed"),
    "request-camera": ("Ask for camera permission.", "`{reason?}`", "camera_requested"),
    "request-microphone": ("Ask for microphone permission.", "`{reason?}`", "microphone_requested"),
    "request-screen": ("Ask for screen-share permission (not in voice rooms).", "`{reason?}`", "screen_requested"),
    "cancel-request": ("Withdraw a pending camera/microphone/screen/stage request.", "`{request_type*: camera|microphone|screen|stage}`", "participant_cancelled_request"),
    "stop-screen-share": ("Stop sharing the screen (state + SFU policy).", "—", "screen_share_stopped, participant_media_state_changed"),
}
for a, (purpose, req, events) in SELF.items():
    ep(G, "POST", f"/sessions/:sessionId/participants/:participantId/{a}", "W, P", purpose, req=req,
       resp="`{participant: Participant, request?: PermissionRequest}`",
       errors=["MEDIA_INVALID_STATE (nothing to cancel / not invited / already granted)", "MEDIA_REQUEST_NOT_FOUND", "MEDIA_NOT_ADMITTED (still in the waiting room)", "MEDIA_KICKED", "MEDIA_SESSION_ENDED", "MEDIA_VALIDATION_FAILED"],
       notes=f"Events: `{events}`.")

# ── Host moderation ──────────────────────────────────────────────────────────
G = "Moderation"
MOD = {
    "approve-camera": ("Grant camera permission (resolves a pending request).", "camera_permission_granted"),
    "reject-camera": ("Reject a pending camera request.", "camera_permission_rejected"),
    "revoke-camera": ("Revoke camera permission; camera packets are dropped by the SFU.", "camera_permission_revoked"),
    "approve-microphone": ("Grant microphone permission.", "microphone_permission_granted"),
    "reject-microphone": ("Reject a pending microphone request.", "microphone_permission_rejected"),
    "revoke-microphone": ("Revoke microphone permission; audio packets are dropped.", "microphone_permission_revoked"),
    "approve-screen": ("Grant screen-share permission (not in voice rooms).", "screen_permission_granted"),
    "reject-screen": ("Reject a pending screen request.", "screen_permission_rejected"),
    "revoke-screen": ("Revoke screen permission; an active share stops (screen packets dropped).", "screen_permission_revoked (+ screen_share_stopped)"),
    "mute": ("Mute (the participant may unmute itself).", "participant_muted"),
    "unmute": ("Unmute. Refused while force-muted.", "participant_unmuted"),
    "force-mute": ("Force mute: audio dropped by the SFU, self-unmute refused until cleared.", "participant_force_muted"),
    "clear-force-mute": ("Clear a force mute (the participant may unmute again).", "participant_force_mute_cleared"),
    "hide-video": ("Hide the participant's camera (camera packets dropped).", "participant_video_hidden"),
    "show-video": ("Show the participant's camera again.", "participant_video_visible"),
    "pin": ("Pin (unpins any other pinned participant).", "participant_pinned"),
    "unpin": ("Unpin.", "participant_unpinned"),
    "spotlight": ("Spotlight.", "participant_spotlighted"),
    "unspotlight": ("Remove the spotlight.", "participant_unspotlighted"),
    "approve-stage": ("Approve a pending stage request (publish permission granted).", "participant_stage_approved, participant_promoted, participant_state_changed"),
    "reject-stage": ("Reject a pending stage request.", "participant_stage_rejected, participant_state_changed"),
    "invite-to-stage": ("Invite to the stage.", "participant_invited_to_stage, participant_state_changed"),
    "remove-from-stage": ("Remove from the stage; publisher connections are closed (`MEDIA_PUBLISH_REVOKED`).", "participant_removed_stage, participant_demoted, participant_state_changed"),
    "promote": ("Promote to publisher directly.", "participant_promoted, participant_state_changed"),
    "demote": ("Demote to viewer; publisher connections are closed when publishing is no longer allowed.", "participant_demoted, participant_state_changed"),
    "assign-role": ("Assign a classroom role strictly below the actor's own rank (`owner` cannot be assigned; guests only get guest/viewer roles).", "participant_role_changed"),
    "kick": ("Remove from the session (sticky: cannot rejoin). Sockets receive `disconnect {MEDIA_KICKED}`.", "participant_kicked"),
    "ban": ("Ban permanently from the session. Sockets receive `disconnect {MEDIA_BANNED}`.", "participant_banned"),
}
RANKED = {"mute", "force-mute", "hide-video", "remove-from-stage", "demote", "assign-role", "kick", "ban"}
for a, (purpose, events) in MOD.items():
    req = "`{role*: viewer|audience|speaker|presenter|moderator|co_host|assistant_teacher|teacher|guest|external_guest}`" if a == "assign-role" else "`{reason?}`"
    errs = ["MEDIA_MODERATION_DISABLED (SDK, project setting)", "MEDIA_INVALID_STATE", "MEDIA_SESSION_ENDED"]
    if a in RANKED:
        errs = ["MEDIA_INSUFFICIENT_RANK (target of equal/higher rank)", "MEDIA_INVALID_REQUEST (self)"] + errs
    if a.startswith(("approve", "reject")) and a not in ("approve-stage", "reject-stage"):
        errs.append("MEDIA_REQUEST_NOT_FOUND (reject without a pending request)")
    if a == "assign-role":
        errs.append("MEDIA_VALIDATION_FAILED")
    ep(G, "POST", f"/sessions/:sessionId/participants/:participantId/{a}", "W, U, H", purpose, req=req, resp=PART,
       errors=errs, notes=f"Events: `{events}` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.")

# ── Waiting room ─────────────────────────────────────────────────────────────
G = "Waiting room"
ep(G, "GET", "/sessions/:sessionId/waiting-room/queue", "R, U, H", "Waiting participants in order (each entry embeds the participant).",
   resp="`{entries: WaitingEntry[], total}`")
ep(G, "POST", "/sessions/:sessionId/waiting-room/admit-all", "W, U, H", "Admit everyone waiting.", resp="`{admitted}`",
   errors=["MEDIA_MODERATION_DISABLED", "MEDIA_SESSION_ENDED"], notes="Event `waiting.admitted` per entry.")
ep(G, "GET", "/sessions/:sessionId/waiting-room/:entryId", "R, (P of the entry's participant, or U+H)", "One waiting entry — lets a waiting client poll its own status.",
   resp="`WaitingEntry`", errors=["MEDIA_WAITING_ENTRY_NOT_FOUND (also returned for other participants' entries)"])
for d, ev, purpose in (("admit", "waiting.admitted", "Admit: participant becomes `ready` and may connect."),
                       ("reject", "waiting.rejected", "Reject: the participant must wait again on its next join."),
                       ("ban", "waiting.banned", "Ban from the session (permanent).")):
    ep(G, "POST", f"/sessions/:sessionId/waiting-room/:entryId/{d}", "W, U, H", purpose, req="`{reason?}`", resp="`WaitingEntry`",
       errors=["MEDIA_WAITING_ENTRY_NOT_FOUND", "MEDIA_CONFLICT (entry already decided)", "MEDIA_MODERATION_DISABLED", "MEDIA_SESSION_ENDED"],
       notes=f"Event `{ev}`.")

# ── Breakout rooms ───────────────────────────────────────────────────────────
G = "Breakout rooms"
BR = "`BreakoutRoom` (`{id, session_id, title, status, participant_count, participant_ids, created_at, closed_at}`)"
ep(G, "GET", "/sessions/:sessionId/breakout-rooms", "R", "Breakout rooms of the session.", resp="`{rooms: BreakoutRoom[], total}`")
ep(G, "POST", "/sessions/:sessionId/breakout-rooms", "W, U, H", "Create a breakout room (an isolated SFU room).", req="`{title*}` (1–100 chars)", resp=BR, status=201,
   errors=["MEDIA_VALIDATION_FAILED", "MEDIA_SESSION_ENDED", "MEDIA_INVALID_STATE (voice room)", "MEDIA_MODERATION_DISABLED"], notes="Event `breakout.created`.")
ep(G, "POST", "/sessions/:sessionId/breakout-rooms/close-all", "W, U, H", "Close every open room; members return to the main room (`disconnect {MEDIA_BREAKOUT_CLOSED}`).", resp="`{closed}`",
   errors=["MEDIA_MODERATION_DISABLED"], notes="Events `breakout.closed`, `breakout.participant_left`.")
ep(G, "POST", "/sessions/:sessionId/breakout-rooms/participants/:participantId/return", "W, U, H", "Return a participant to the main room.", resp="`null`",
   errors=["MEDIA_INVALID_STATE (not in a breakout room)", "MEDIA_MODERATION_DISABLED"], notes="Event `breakout.participant_left {returned: true}`.")
ep(G, "GET", "/sessions/:sessionId/breakout-rooms/:roomId", "R", "One breakout room with its member ids.", resp=BR, errors=["MEDIA_BREAKOUT_NOT_FOUND"])
ep(G, "PATCH", "/sessions/:sessionId/breakout-rooms/:roomId", "W, U, H", "Rename.", req="`{title*}`", resp=BR, errors=["MEDIA_BREAKOUT_NOT_FOUND", "MEDIA_VALIDATION_FAILED", "MEDIA_MODERATION_DISABLED"], notes="Event `breakout.updated`.")
ep(G, "POST", "/sessions/:sessionId/breakout-rooms/:roomId/close", "W, U, H", "Close a room; members return to the main room.", resp=BR, errors=["MEDIA_BREAKOUT_NOT_FOUND", "MEDIA_MODERATION_DISABLED"], notes="Event `breakout.closed`.")
ep(G, "DELETE", "/sessions/:sessionId/breakout-rooms/:roomId", "W, U, H", "Delete an empty room.", resp="`null`", errors=["MEDIA_BREAKOUT_NOT_FOUND", "MEDIA_CONFLICT (room still has members)", "MEDIA_MODERATION_DISABLED"], notes="Event `breakout.deleted`.")
ep(G, "POST", "/sessions/:sessionId/breakout-rooms/:roomId/participants/:participantId/move", "W, U, H", "Move a participant into a room. Its main-room sockets receive `disconnect {MEDIA_BREAKOUT_MOVED, reason: <roomId>}`; reconnect with `breakout_room_id`.",
   resp="`null`", errors=["MEDIA_BREAKOUT_NOT_FOUND", "MEDIA_INVALID_STATE (room closed / participant removed)", "MEDIA_SESSION_ENDED", "MEDIA_MODERATION_DISABLED"], notes="Event `breakout.participant_joined`.")

# ── Attendance & speaker queue ───────────────────────────────────────────────
G = "Attendance & speaker queue"
ep(G, "GET", "/sessions/:sessionId/attendance", "R, U, H", "Per-participant attendance summary (first join, last leave, total time, rejoins).", resp="`{summary: AttendanceSummary[], total}`")
ep(G, "GET", "/sessions/:sessionId/attendance/events", "R, U, H", "Raw attendance events (joined, left, rejoined, kicked, timeout).", req=PAGE, resp=LIST("AttendanceRecord"))
SQ = "`{session_id, entries: SpeakerQueueEntry[], total}`"
ep(G, "GET", "/sessions/:sessionId/speaker-queue", "R", "The speaker queue (waiting + speaking) in order.", resp=SQ)
ep(G, "POST", "/sessions/:sessionId/speaker-queue", "W, P (body participant)", "Join the speaker queue (idempotent).", req="`{participant_id*, reason?}`", resp="`SpeakerQueueEntry`", status=201,
   errors=["MEDIA_PARTICIPANT_MISMATCH", "MEDIA_PARTICIPANT_NOT_FOUND", "MEDIA_INVALID_STATE (not connected/admitted)", "MEDIA_SESSION_ENDED", "MEDIA_VALIDATION_FAILED"], notes="Event `speaker_queue.updated`.")
ep(G, "POST", "/sessions/:sessionId/speaker-queue/promote", "W, U, H", "Promote the next (or a given) entry to speaking; the current speaker's turn ends.", req="`{entry_id?}`", resp="`SpeakerQueueEntry`",
   errors=["MEDIA_INVALID_STATE (queue empty)", "MEDIA_SPEAKER_ENTRY_NOT_FOUND", "MEDIA_MODERATION_DISABLED"], notes="Events `speaker_queue.promoted`, `speaker_queue.done`, `speaker_queue.updated`.")
ep(G, "POST", "/sessions/:sessionId/speaker-queue/entries/:entryId/end", "W, U, H", "End a speaking turn (`done`).", resp="`null`",
   errors=["MEDIA_SPEAKER_ENTRY_NOT_FOUND", "MEDIA_INVALID_STATE", "MEDIA_MODERATION_DISABLED"], notes="Event `speaker_queue.done`.")
ep(G, "DELETE", "/sessions/:sessionId/speaker-queue/entries/:entryId", "W, U, H", "Remove an entry (`removed`).", resp="`null`",
   errors=["MEDIA_SPEAKER_ENTRY_NOT_FOUND", "MEDIA_INVALID_STATE", "MEDIA_MODERATION_DISABLED"], notes="Event `speaker_queue.updated`.")
ep(G, "PATCH", "/sessions/:sessionId/speaker-queue/entries/:entryId/priority", "W, U, H", "Set an entry's priority (higher first).", req="`{priority*}` (−100…100)", resp="`null`",
   errors=["MEDIA_SPEAKER_ENTRY_NOT_FOUND", "MEDIA_VALIDATION_FAILED", "MEDIA_INVALID_STATE", "MEDIA_MODERATION_DISABLED"], notes="Event `speaker_queue.updated`.")
ep(G, "DELETE", "/sessions/:sessionId/speaker-queue/:participantId", "W, P or U+H", "Leave the speaker queue (self) or remove a participant (host).", resp="`null`",
   errors=["MEDIA_SPEAKER_ENTRY_NOT_FOUND"], notes="Event `speaker_queue.updated`.")

# ── Voice rooms ──────────────────────────────────────────────────────────────
G = "Voice rooms"
ep(G, "GET", "/voice-rooms", "R", "List voice rooms.", req=PAGE + " Filter: `status`.", resp=LIST("Session"))
ep(G, "POST", "/voice-rooms", "W, U?", "Create a voice room (audio session, `voice_room=true`). The creator becomes voice host on first join.",
   req="`{title*, description?, visibility?, password?, room_type? (open|stage|moderated), allow_listeners_to_speak?, require_hand_raise?, max_participants?, waiting_room?, guest_allowed?, topic?, scheduled_at?, expires_at?, host_user_id?}`",
   resp=SESSION, status=201, errors=["MEDIA_DISABLED (media or voice rooms disabled)", "MEDIA_VALIDATION_FAILED (title 1–200 chars, room_type open|stage|moderated, visibility/password rules)"])
ep(G, "GET", "/voice-rooms/:roomId", "R", "Get a voice room (a video session id returns 404).", resp=SESSION)
ep(G, "PATCH", "/voice-rooms/:roomId", "W, U, H", "Partial update.", req="`{title?, description?, topic?, room_type?, allow_listeners_to_speak?, require_hand_raise?, room_locked?}`", resp=SESSION,
   errors=["MEDIA_SESSION_ENDED", "MEDIA_VALIDATION_FAILED"], notes="Event `voice_room.updated`.")
ep(G, "POST", "/voice-rooms/:roomId/start", "W (+ U, H when owned)", "Start the voice room.", resp=SESSION,
   errors=["MEDIA_NOT_HOST", "MEDIA_DISABLED", "MEDIA_SESSION_ENDED", "MEDIA_INVALID_STATE", "MEDIA_SESSION_LIMIT_REACHED"], notes="Event `voice_room.started`.")
ep(G, "POST", "/voice-rooms/:roomId/end", "W, U, H", "End the voice room.", resp=SESSION, notes="Event `session_ended`.")
ep(G, "POST", "/voice-rooms/:roomId/transfer-host", "W, U, H (owner)", "Transfer voice host to another participant.", req="`{participant_id*}`", resp=PART,
   errors=["MEDIA_INSUFFICIENT_RANK (actor is not the owner)", "MEDIA_PARTICIPANT_NOT_FOUND", "MEDIA_INVALID_STATE (target not connected/removed)", "MEDIA_SESSION_ENDED"], notes="Event `voice.host_changed`.")
ep(G, "POST", "/voice-rooms/:roomId/join", "W, U?", "Join a voice room (same admission gate as session join). Joiners of `stage`/`moderated` rooms are listeners.",
   req="Same as session join.", resp="Same as session join.", errors=["Same as session join."])
ep(G, "GET", "/voice-rooms/:roomId/participants", "R", "Voice room participants.", req=PFILTER, resp=LIST("Participant"))
VOICE = {
    "raise-hand": ("W, P", "Raise hand (listener asks to speak).", "voice.hand_raised"),
    "lower-hand": ("W, P", "Lower own hand.", "voice.hand_lowered"),
    "promote": ("W, U, H", "Promote to speaker (may publish).", "voice.speaker_promoted"),
    "demote": ("W, U, H", "Demote to listener (publisher sockets closed).", "voice.speaker_removed"),
    "mute": ("W, U, H", "Mute a speaker.", "voice.muted"),
    "unmute": ("W, U, H", "Unmute a speaker.", "voice.unmuted"),
    "accept-hand": ("W, U, H", "Accept a raised hand (promote to speaker).", "voice.speaker_promoted"),
    "reject-hand": ("W, U, H", "Reject a raised hand.", "voice.hand_lowered"),
    "add-moderator": ("W, U, H", "Make a voice moderator (rank rules apply).", "voice.moderator_added"),
    "remove-moderator": ("W, U, H", "Remove voice moderator (back to speaker).", "voice.moderator_removed"),
}
for a, (auth, purpose, ev) in VOICE.items():
    errs = ["MEDIA_INVALID_STATE (hand not raised / role unchanged / removed participant)", "MEDIA_SESSION_ENDED"]
    if "H" in auth:
        errs = ["MEDIA_INSUFFICIENT_RANK", "MEDIA_MODERATION_DISABLED"] + errs
    ep(G, "POST", f"/voice-rooms/:roomId/participants/:participantId/{a}", auth, purpose, resp=PART, errors=errs, notes=f"Event `{ev}`.")

# ── Signaling ────────────────────────────────────────────────────────────────
G = "Signaling"
ep(G, "GET", "/signal", "R (WebSocket)", "WebRTC signaling WebSocket (one per role). See §5.",
   req="Query: `session_id*`, `role` (publisher|subscriber, default subscriber), `participant_token` (recommended) or `token` (end-user JWT, implicit join), `breakout_room_id?`, `display_name?`, `platform?`, `sdk_version?`, `app_version?`, `network_type?`.",
   resp="`101 Switching Protocols`, then frames (§5).",
   errors=["MEDIA_SESSION_NOT_FOUND", "MEDIA_SESSION_ENDED", "MEDIA_INVALID_STATE", "MEDIA_DISABLED", "MEDIA_KICKED", "MEDIA_BANNED", "MEDIA_NOT_ADMITTED", "MEDIA_WAITING_ROOM_REQUIRED", "MEDIA_IN_BREAKOUT", "MEDIA_BREAKOUT_NOT_FOUND", "MEDIA_PUBLISH_NOT_ALLOWED", "MEDIA_SESSION_FULL", "MEDIA_GUESTS_NOT_ALLOWED", "MEDIA_ROOM_LOCKED", "MEDIA_PARTICIPANT_MISMATCH", "MEDIA_UNAUTHORIZED", "MEDIA_INVALID_REQUEST"])

# ── coverage check ───────────────────────────────────────────────────────────
spec_sdk, spec_adm = set(), set()
for e in E:
    k = f"{e['method']} {e['path']}"
    if e["auth"] == "admin":
        spec_adm.add(k)
    elif e["path"] == "/signal":
        spec_sdk.add(k)
    else:
        spec_sdk.add(k); spec_adm.add(k)
problems = []
problems += [f"route not documented (SDK): {r}" for r in sorted(SDK_ROUTES - spec_sdk)]
problems += [f"documented but not registered (SDK): {r}" for r in sorted(spec_sdk - SDK_ROUTES)]
problems += [f"route not documented (Admin): {r}" for r in sorted(ADM_ROUTES - spec_adm)]
problems += [f"documented but not registered (Admin): {r}" for r in sorted(spec_adm - ADM_ROUTES)]
if problems:
    print("\n".join(problems)); sys.exit(1)

# ── render ───────────────────────────────────────────────────────────────────
AUTO = {"R": "API key errors (401/403, platform codes)", "W": "API key errors (401/403, platform codes)", "D": "API key errors (401/403, platform codes)"}


def errors_for(e):
    errs = []
    a = e["auth"]
    p = e["path"]
    if a == "admin":
        errs.append("401 (admin JWT missing/invalid)")
        errs.append("MEDIA_PROJECT_ACCESS_DENIED")
    elif e["path"] == "/signal":
        errs.append("API-key errors 401/403 (platform `extauth` codes)")
    else:
        errs.append("SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`")
    if ":sessionId" in p or ":roomId" in p.split("/")[2:3] or p.startswith("/voice-rooms/:roomId"):
        errs.append("MEDIA_SESSION_NOT_FOUND (unknown id or another project's session)")
    if ":participantId" in p:
        errs.append("MEDIA_PARTICIPANT_NOT_FOUND (not a participant of this session)")
    if "U" in [x.strip() for x in re.split(r"[,()+ ]", a)]:
        errs.append("MEDIA_UNAUTHORIZED (SDK: end-user access token required)")
    if "H" in [x.strip() for x in re.split(r"[,()+ ]", a)]:
        errs.append("MEDIA_NOT_HOST (SDK: caller is not a privileged participant)")
    if re.search(r"\bP\b", a):
        errs.append("MEDIA_PARTICIPANT_MISMATCH (no proof for this participant)")
    if e["method"] in ("POST", "PUT", "PATCH") and e["req"] not in ("—",) and not e["req"].startswith("Query"):
        errs.append("MEDIA_INVALID_REQUEST (malformed JSON)")
    for x in e["errors"]:
        if x not in errs:
            errs.append(x)
    errs.append("MEDIA_INTERNAL (500, generic message)")
    return errs


out = []
w = out.append
w(open(f"{HERE}/media_doc_head.md").read().rstrip() + "\n")
w("\n## 8. Endpoint reference\n")
w("Every endpoint below is registered once in `backend/internal/modules/media/api/routes.go` and exists on **both** surfaces unless marked *Admin only* or *SDK only*. "
  "Full URLs: SDK `" + SDK + "<path>`, Admin `" + ADM + "<path>`. The authoritative route list is `docs/internal/media-routes.txt` (enforced by the Go test suite); this reference is checked against it.\n")
w("Auth legend: **R/W/D** API-key scope (SDK) · **U** end-user access token · **U?** optional · **H** privileged participant of the session (rank rules §2.3) · **P** participant proof (§2.2) · **admin** dashboard JWT of the project owner. On the Admin surface the admin always acts with owner rank (`actor_type: admin`).\n")
groups = []
for e in E:
    if e["group"] not in groups:
        groups.append(e["group"])
n = 0
for gi, g in enumerate(groups, 1):
    w(f"\n### 8.{gi} {g}\n")
    for e in [x for x in E if x["group"] == g]:
        n += 1
        surf = "Admin only" if e["auth"] == "admin" else ("SDK only" if e["path"] == "/signal" else "Admin + SDK")
        w(f"\n#### {e['method']} {e['path']}\n")
        w(f"- **METHOD**: `{e['method']}`")
        w(f"- **PATH**: `{e['path']}` ({surf})")
        urls = []
        if e["auth"] != "admin":
            urls.append(f"`{SDK}{e['path']}`" if e["path"] != "/signal" else f"`wss://api.superso.live/v1/media/signal`")
        if e["path"] != "/signal":
            urls.append(f"`{ADM}{e['path']}`")
        w(f"- **FULL URL**: " + " · ".join(urls))
        w(f"- **AUTH**: {e['auth']}")
        w(f"- **REQUEST**: {e['req']}")
        w(f"- **RESPONSE**: " + (e['resp'] if e['path'] == "/signal" else f"`{e['status']}` — {e['resp']}"))
        def fmt(x):
            m = re.match(r"(MEDIA_[A-Z_]+)(.*)", x)
            return f"`{m.group(1)}`{m.group(2)}" if m else x
        w(f"- **ERRORS**: " + "; ".join(fmt(x) for x in errors_for(e)))
        w(f"- **PURPOSE**: {e['purpose']}" + (f" {e['notes']}" if e["notes"] else ""))
w(open(f"{HERE}/media_doc_tail.md").read())
open(f"{ROOT}/docs/media.md", "w").write("\n".join(out))
print(f"docs/media.md: {n} endpoints documented; SDK routes {len(SDK_ROUTES)}, admin routes {len(ADM_ROUTES)} — all covered")

# Also emit the spec as JSON for the API matrix generator.
import json
json.dump(E, open(f"{sys.argv[2]}", "w"), indent=1)
