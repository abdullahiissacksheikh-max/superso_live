// Media Engine v0.4.0 — Admin API types.
// Mirrors backend/internal/modules/media/{dto,model} exactly (snake_case).
// Source of truth: docs/internal/MEDIA_CANONICAL_CONTRACT.md §14.

// ── Enums ────────────────────────────────────────────────────────────────────

export type SessionStatus = 'scheduled' | 'waiting' | 'live' | 'ended' | 'cancelled' | 'archived';
export type SessionType = 'video' | 'audio' | 'screen';
export type SessionVisibility = 'public' | 'private' | 'password_protected' | 'invite_only';
export type SessionMode = 'conference' | 'classroom' | 'webinar' | 'voice';
export type EndedReason =
  | 'host_ended'
  | 'room_empty'
  | 'host_leave_timeout'
  | 'admin_force_end'
  | 'system_shutdown'
  | 'cancelled'
  | 'max_duration'
  | 'expired';

export type ParticipantRole = 'publisher' | 'subscriber' | 'moderator';
export type ParticipantStatus = 'waiting' | 'ready' | 'joined' | 'left' | 'kicked' | 'banned';
export type ParticipantState =
  | 'viewer' | 'waiting' | 'requested' | 'invited' | 'accepted' | 'stage'
  | 'publisher' | 'presenter' | 'muted' | 'removed' | 'kicked';
export type ClassroomRole =
  | 'viewer' | 'audience' | 'speaker' | 'presenter' | 'moderator' | 'co_host'
  | 'assistant_teacher' | 'teacher' | 'owner' | 'guest' | 'external_guest';

export type VoiceRoomType = 'open' | 'stage' | 'moderated';
export type VoiceRole = 'host' | 'moderator' | 'speaker' | 'listener';

export type RequestType = 'camera' | 'microphone' | 'screen' | 'stage' | 'speaking';
export type RequestStatus = 'pending' | 'approved' | 'denied' | 'cancelled' | 'expired';

export type TrackKind = 'audio' | 'video';
export type TrackSource = 'camera' | 'microphone' | 'screen' | 'unknown';

export type WaitingRoomStatus = 'waiting' | 'admitted' | 'rejected' | 'expired' | 'banned';
export type WaitingDecision = 'admit' | 'reject' | 'ban';
export type BreakoutRoomStatus = 'open' | 'closed';
export type SpeakerQueueStatus = 'waiting' | 'speaking' | 'done' | 'removed';
export type AttendanceEvent = 'joined' | 'left' | 'rejoined' | 'kicked' | 'timeout';

/** Canonical host-moderation actions: POST /sessions/:sid/participants/:pid/<action>. */
export type ModerationAction =
  | 'mute' | 'unmute' | 'force-mute' | 'clear-force-mute'
  | 'hide-video' | 'show-video' | 'pin' | 'unpin' | 'spotlight' | 'unspotlight'
  | 'approve-camera' | 'reject-camera' | 'revoke-camera'
  | 'approve-microphone' | 'reject-microphone' | 'revoke-microphone'
  | 'approve-screen' | 'reject-screen' | 'revoke-screen'
  | 'approve-stage' | 'reject-stage' | 'invite-to-stage' | 'remove-from-stage'
  | 'promote' | 'demote' | 'assign-role' | 'kick' | 'ban';

/** Host voice-room actions: POST /voice-rooms/:roomId/participants/:pid/<action>. */
export type VoiceHostAction =
  | 'promote' | 'demote' | 'mute' | 'unmute'
  | 'accept-hand' | 'reject-hand' | 'add-moderator' | 'remove-moderator';

// ── Envelopes ────────────────────────────────────────────────────────────────

/** Paginated list envelope: `data = {items, total, limit, offset, has_more}`. */
export interface Paginated<T> {
  items: T[];
  total: number;
  limit: number;
  offset: number;
  has_more: boolean;
}

export interface PageParams {
  limit?: number;
  offset?: number;
}

// ── Overview / usage / settings / audit ──────────────────────────────────────

export interface PermissionStats {
  pending_requests: number;
  waiting_users: number;
  audience: number;
  on_stage: number;
  publishing: number;
  screen_sharing: number;
  muted: number;
  camera_disabled: number;
  pinned: number;
  spotlighted: number;
}

export interface MediaOverview {
  active_sessions: number;
  active_publishers: number;
  active_subscribers: number;
  live_sessions: number;
  today_sessions: number;
  today_publishers: number;
  today_participants: number;
  today_duration_sec: number;
  today_bandwidth_bytes: number;
  peak_concurrent_participants: number;
  peak_concurrent_publishers: number;
  media_enabled: boolean;
  permission_stats?: PermissionStats;
  updated_at: string;
}

export interface MediaUsageDay {
  id: string;
  project_id: string;
  date: string;
  total_sessions: number;
  total_duration_sec: number;
  total_publishers: number;
  total_participants: number;
  peak_concurrent_publishers: number;
  peak_concurrent_participants: number;
  total_bandwidth_bytes: number;
  total_errors: number;
  updated_at: string;
}

export interface MediaAuditEntry {
  id: string;
  project_id: string;
  session_id?: string;
  event_type: string;
  actor_id?: string;
  actor_type: string;
  participant_id?: string;
  ip_address?: string;
  result: string;
  message?: string;
  /** Go `[]byte` column: serialised as a base64 string of the JSON document. */
  metadata: string | Record<string, unknown> | null;
  created_at: string;
}

export interface AuditQuery extends PageParams {
  event_type?: string;
  session_id?: string;
}

export interface MediaSettings {
  id: string;
  project_id: string;
  enabled: boolean;
  max_sessions: number;
  max_publishers_per_session: number;
  max_participants_per_session: number;
  max_session_duration_sec: number;
  connection_timeout_sec: number;
  voice_rooms_enabled: boolean;
  webrtc_enabled: boolean;
  stun_urls: string[] | null;
  turn_enabled: boolean;
  turn_url?: string;
  turn_configured: boolean;
  turn_secret_configured: boolean;
  e2ee_enabled: boolean;
  max_video_bitrate_kbps: number;
  max_audio_bitrate_kbps: number;
  default_resolution: string;
  default_fps: number;
  noise_suppression: boolean;
  echo_cancellation: boolean;
  waiting_room_default: boolean;
  screen_share_default: boolean;
  moderation_enabled: boolean;
  analytics_enabled: boolean;
  audit_enabled: boolean;
  created_at: string;
  updated_at: string;
}

export interface UpdateSettingsRequest {
  enabled?: boolean;
  max_sessions?: number;
  max_publishers_per_session?: number;
  max_participants_per_session?: number;
  max_session_duration_sec?: number;
  connection_timeout_sec?: number;
  voice_rooms_enabled?: boolean;
  webrtc_enabled?: boolean;
  stun_urls?: string[];
  turn_enabled?: boolean;
  turn_url?: string;
  turn_username?: string;
  turn_credential?: string;
  turn_secret?: string;
  max_minutes_per_month?: number;
  e2ee_enabled?: boolean;
  max_video_bitrate_kbps?: number;
  max_audio_bitrate_kbps?: number;
  default_resolution?: string;
  default_fps?: number;
  noise_suppression?: boolean;
  echo_cancellation?: boolean;
  waiting_room_default?: boolean;
  screen_share_default?: boolean;
  moderation_enabled?: boolean;
  analytics_enabled?: boolean;
  audit_enabled?: boolean;
}

// ── Sessions ─────────────────────────────────────────────────────────────────

export interface LiveSession {
  id: string;
  project_id: string;
  title: string;
  description?: string;
  topic?: string;
  type: SessionType;
  status: SessionStatus;
  visibility: SessionVisibility;
  session_mode: SessionMode;
  voice_room: boolean;
  room_type?: VoiceRoomType;
  allow_listeners_to_speak: boolean;
  require_hand_raise: boolean;
  host_participant_id?: string;
  max_publishers: number;
  max_participants: number;
  waiting_room: boolean;
  room_locked: boolean;
  screen_share_enabled: boolean;
  guest_allowed: boolean;
  attendance_enabled: boolean;
  allow_self_unmute: boolean;
  join_token?: string;
  metadata?: Record<string, unknown>;
  peak_publishers: number;
  peak_participants: number;
  total_participants: number;
  duration_sec: number;
  scheduled_at?: string;
  started_at?: string;
  ended_at?: string;
  expires_at?: string;
  ended_reason?: EndedReason;
  archived_at?: string;
  host_left_at?: string;
  host_leave_timeout_sec: number;
  last_activity_at?: string;
  created_by?: string;
  created_at: string;
  updated_at: string;
}

/** Voice rooms are sessions with `voice_room = true`. */
export type VoiceRoom = LiveSession;

export interface SessionListQuery extends PageParams {
  status?: SessionStatus | '';
  voice_room?: boolean;
}

export interface CreateSessionRequest {
  title: string;
  description?: string;
  type?: SessionType;
  visibility?: SessionVisibility;
  password?: string;
  session_mode?: SessionMode;
  max_publishers?: number;
  max_participants?: number;
  waiting_room?: boolean;
  screen_share_enabled?: boolean;
  guest_allowed?: boolean;
  attendance_enabled?: boolean;
  allow_self_unmute?: boolean;
  host_leave_timeout_sec?: number;
  topic?: string;
  scheduled_at?: string;
  expires_at?: string;
}

/** PATCH /sessions/:sessionId — partial update. */
export interface UpdateSessionRequest {
  title?: string;
  description?: string;
  topic?: string;
  room_locked?: boolean;
  waiting_room?: boolean;
  guest_allowed?: boolean;
  screen_share_enabled?: boolean;
  allow_self_unmute?: boolean;
  max_publishers?: number;
  max_participants?: number;
  host_leave_timeout_sec?: number;
}

export interface CreateVoiceRoomRequest {
  title: string;
  description?: string;
  visibility?: SessionVisibility;
  password?: string;
  room_type?: VoiceRoomType;
  allow_listeners_to_speak?: boolean;
  require_hand_raise?: boolean;
  max_participants?: number;
  waiting_room?: boolean;
  guest_allowed?: boolean;
  topic?: string;
  scheduled_at?: string;
  expires_at?: string;
}

export interface UpdateVoiceRoomRequest {
  title?: string;
  description?: string;
  topic?: string;
  room_type?: VoiceRoomType;
  allow_listeners_to_speak?: boolean;
  require_hand_raise?: boolean;
  room_locked?: boolean;
}

// ── Participants ─────────────────────────────────────────────────────────────

export interface LiveParticipant {
  id: string;
  session_id: string;
  user_id?: string;
  status: ParticipantStatus;
  role: ParticipantRole;
  is_publisher: boolean;
  connection_state: string;
  network_quality: string;

  display_name?: string;
  username?: string;
  avatar_url?: string;
  guest_id?: string;
  is_guest: boolean;
  /** Admin-only private fields. */
  email?: string;
  ip_address?: string;
  user_agent?: string;
  country?: string;

  browser?: string;
  browser_version?: string;
  os?: string;
  device_type?: string;
  platform?: string;
  network_type?: string;
  sdk_version?: string;
  app_version?: string;

  camera_enabled: boolean;
  microphone_enabled: boolean;
  screen_share_active: boolean;
  had_camera: boolean;
  had_microphone: boolean;
  had_screen: boolean;

  is_speaking: boolean;
  audio_level?: number;
  last_spoke_at?: string;
  total_spoke_sec: number;

  participant_state: ParticipantState;
  classroom_role: ClassroomRole;
  voice_role?: VoiceRole;
  is_host: boolean;
  camera_permission: boolean;
  microphone_permission: boolean;
  screen_permission: boolean;
  publish_permission: boolean;
  can_unmute: boolean;
  is_muted: boolean;
  force_muted: boolean;
  video_hidden: boolean;
  is_pinned: boolean;
  is_spotlighted: boolean;
  hand_raised_at?: string;
  request_type?: string;
  request_reason?: string;
  stage_requested_at?: string;
  invited_at?: string;

  bitrate_kbps?: number;
  packet_loss_pct?: number;
  rtt_ms?: number;
  jitter_ms?: number;
  connection_score?: number;
  ice_state?: string;
  dtls_state?: string;

  disconnect_reason?: string;
  reconnect_count: number;
  joined_at: string;
  left_at?: string;
  last_seen_at?: string;
  duration_sec: number;
}

export interface ParticipantListQuery extends PageParams {
  status?: ParticipantStatus | '';
  publishers_only?: boolean;
  is_publisher?: boolean;
  voice_role?: VoiceRole;
}

export interface ModerationBody {
  reason?: string;
  /** Only for `assign-role`. */
  role?: ClassroomRole;
}

// ── Tracks / timeline ────────────────────────────────────────────────────────

export interface LiveTrack {
  id: string;
  session_id: string;
  project_id: string;
  participant_id: string;
  track_id: string;
  kind: TrackKind;
  source: TrackSource;
  codec?: string;
  ssrc?: number;
  rid?: string;
  mid?: string;
  muted: boolean;
  enabled: boolean;
  bitrate_kbps?: number;
  width?: number;
  height?: number;
  fps?: number;
  keyframe_count: number;
  packets_sent: number;
  bytes_sent: number;
  started_at: string;
  ended_at?: string;
  duration_sec: number;
  created_at: string;
}

export interface SessionEvent {
  id: string;
  session_id: string;
  project_id: string;
  participant_id?: string;
  event_type: string;
  data?: unknown;
  created_at: string;
}

// ── Permissions ──────────────────────────────────────────────────────────────

export interface PermissionRequest {
  id: string;
  session_id: string;
  participant_id: string;
  project_id: string;
  request_type: RequestType;
  status: RequestStatus;
  reason?: string;
  reviewed_by?: string;
  reviewed_at?: string;
  expires_at?: string;
  created_at: string;
  updated_at: string;
}

export interface PermissionAuditEntry {
  id: string;
  session_id: string;
  participant_id: string;
  project_id: string;
  changed_by?: string;
  action: string;
  previous_state?: Record<string, unknown>;
  new_state?: Record<string, unknown>;
  reason?: string;
  created_at: string;
}

// ── Waiting room ─────────────────────────────────────────────────────────────

export interface WaitingRoomEntry {
  id: string;
  session_id: string;
  participant_id: string;
  status: WaitingRoomStatus;
  position: number;
  reviewed_at?: string;
  ban_reason?: string;
  ban_expires_at?: string;
  created_at: string;
  updated_at: string;
  /** Embedded by the queue endpoint. */
  participant?: LiveParticipant;
}

// ── Breakout rooms ───────────────────────────────────────────────────────────

export interface BreakoutRoom {
  id: string;
  session_id: string;
  project_id: string;
  title: string;
  status: BreakoutRoomStatus;
  created_by?: string;
  participant_count: number;
  created_at: string;
  ended_at?: string;
  updated_at: string;
  participant_ids: string[];
}

export interface BreakoutRoomParticipant {
  id: string;
  breakout_room_id: string;
  session_id: string;
  participant_id: string;
  project_id: string;
  moved_by?: string;
  joined_at: string;
  left_at?: string;
}

// ── Attendance / speaker queue ───────────────────────────────────────────────

export interface AttendanceRecord {
  id: string;
  session_id: string;
  participant_id: string;
  project_id: string;
  user_id?: string;
  event: AttendanceEvent;
  duration_sec?: number;
  created_at: string;
}

export interface ParticipantAttendanceSummary {
  participant_id: string;
  user_id?: string;
  join_count: number;
  total_duration_sec: number;
  first_joined_at?: string;
  last_left_at?: string;
  present: boolean;
}

export interface SpeakerQueueEntry {
  id: string;
  session_id: string;
  participant_id: string;
  project_id: string;
  position: number;
  status: SpeakerQueueStatus;
  reason?: string;
  priority: number;
  started_at?: string;
  ended_at?: string;
  duration_sec?: number;
  created_at: string;
  updated_at: string;
}

export interface SpeakerQueue {
  session_id: string;
  entries: SpeakerQueueEntry[];
  total: number;
}

// ── Capabilities (F04) ───────────────────────────────────────────────────────

/** Feature flags returned by `GET /media/capabilities`. */
export interface MediaCapabilityFeatures {
  turn: boolean;
  expiring_turn_credentials: boolean;
  waiting_room: boolean;
  breakout_rooms: boolean;
  speaker_queue: boolean;
  e2ee: boolean;
  receiver_stats: boolean;
}

/** Numeric limits returned by `GET /media/capabilities`. */
export interface MediaCapabilityLimits {
  max_sessions: number;
  max_publishers_per_session: number;
  max_participants_per_session: number;
  max_session_duration_sec: number;
}

/** Response from `GET /media/capabilities`. */
export interface MediaCapabilities {
  sfu_mode: string;
  audio_codecs: string[];
  video_codecs: string[];
  extensions: string[];
  features: MediaCapabilityFeatures;
  limits: MediaCapabilityLimits;
}

// ── F12 — E2EE / RTMP / AI / SIP ────────────────────────────────────────────

export interface E2EEKey {
  id: string;
  session_id: string;
  participant_id: string;
  epoch: number;
  public_key: string;
  algorithm: string;
  created_at: string;
}

export type RtmpSourceState = 'idle' | 'connecting' | 'live' | 'ended' | 'error';

export interface RtmpSource {
  id: string;
  session_id: string;
  name: string;
  stream_key_prefix: string;
  state: RtmpSourceState;
  created_at: string;
  updated_at: string;
}

export type AIJobState = 'pending' | 'running' | 'completed' | 'failed' | 'cancelled';
export type AIJobPurpose = 'transcription' | 'moderation' | 'sentiment' | 'summary';

export interface AIJob {
  id: string;
  session_id: string;
  purpose: AIJobPurpose;
  provider: string;
  state: AIJobState;
  result_ref?: unknown;
  error_message?: string;
  metadata: unknown;
  started_at?: string;
  finished_at?: string;
  created_at: string;
  updated_at: string;
}

export type SipLegState = 'dialing' | 'ringing' | 'connected' | 'held' | 'ended' | 'failed';

export interface SipLeg {
  id: string;
  session_id: string;
  phone_number_masked: string;
  direction: 'outbound' | 'inbound';
  carrier_provider: string;
  state: SipLegState;
  created_at: string;
  updated_at: string;
}

// ── Live feed (Server-Sent Events) ───────────────────────────────────────────

/** One frame of GET /media/events or /media/sessions/:id/events. */
export interface MediaStreamEvent {
  project_id: string;
  session_id: string;
  event: string;
  data: Record<string, unknown> | null;
  at: string;
}
