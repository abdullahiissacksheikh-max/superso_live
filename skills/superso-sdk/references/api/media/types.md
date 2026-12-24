# media: types

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## AttendanceRecord

Root type-only export.

Evidence: `dist/src/media/types.d.ts:350`.

```ts
export interface AttendanceRecord  {
  id: string;
  session_id: string;
  participant_id: string;
  project_id: string;
  user_id?: string;
  event: AttendanceEvent;
  duration_sec?: number;
  created_at: string;
}
```

## BreakoutRoom

Root type-only export.

Evidence: `dist/src/media/types.d.ts:312`.

```ts
export interface BreakoutRoom  {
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
}
```

## BreakoutRoomParticipant

Root type-only export.

Evidence: `dist/src/media/types.d.ts:329`.

```ts
export interface BreakoutRoomParticipant  {
  id: string;
  breakout_room_id: string;
  session_id: string;
  participant_id: string;
  project_id: string;
  moved_by?: string;
  joined_at: string;
  left_at?: string;
}
```

## BreakoutRoomWithParticipants

Root type-only export.

Evidence: `dist/src/media/types.d.ts:325`.

```ts
export interface BreakoutRoomWithParticipants extends BreakoutRoom  {
  participant_ids: string[];
}
```

## CapabilitiesResponse

Root type-only export.

Evidence: `dist/src/media/types.d.ts:445`.

```ts
export interface CapabilitiesResponse  {
  profile: string;
  version: number;
  codecs: string[];
  features: CapabilityFeatures;
  limits: CapabilityLimits;
  turn_secret_configured: boolean;
}
```

## CapabilityFeatures

Root type-only export.

Evidence: `dist/src/media/types.d.ts:419`.

```ts
export interface CapabilityFeatures  {
  webrtc: boolean;
  voice_rooms: boolean;
  screen_share: boolean;
  waiting_room: boolean;
  moderation: boolean;
  analytics: boolean;
  audit: boolean;
  recording: boolean;
  broadcast: boolean;
  e2ee: boolean;
}
```

## CapabilityLimits

Root type-only export.

Evidence: `dist/src/media/types.d.ts:432`.

```ts
export interface CapabilityLimits  {
  max_sessions: number;
  max_publishers_per_session: number;
  max_participants_per_session: number;
  max_session_duration_sec: number;
  max_video_bitrate_kbps: number;
  max_audio_bitrate_kbps: number;
}
```

## ConnectionQuality

Root type-only export.

Evidence: `dist/src/media/types.d.ts:151`.

```ts
export interface ConnectionQuality  {
  connection_score: number | null;
  network_quality: NetworkQuality | null;
}
```

## DailyMediaUsage

Root type-only export.

Evidence: `dist/src/media/types.d.ts:234`.

```ts
export interface DailyMediaUsage  {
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
  total_dropped_packets: number;
  updated_at: string;
}
```

## IceCandidatePayload

Root type-only export.

Evidence: `dist/src/media/types.d.ts:454`.

```ts
export interface IceCandidatePayload  {
  candidate: string;
  sdpMid?: string | null;
  sdpMLineIndex?: number | null;
}
```

## IceServerConfig

Root type-only export.

Evidence: `dist/src/media/types.d.ts:161`.

```ts
export interface IceServerConfig  {
  urls: string[];
  username?: string;
  credential?: string;
}
```

## MediaConnectionInfo

Root type-only export.

Evidence: `dist/src/media/types.d.ts:465`.

```ts
export interface MediaConnectionInfo  {
  state: MediaConnectionState;
  sessionId?: string;
  role?: SignalingRole;
  participantId?: string;
  breakoutRoomId?: string;
  reconnectAttempts: number;
  lastDisconnectCode?: string;
}
```

## MediaConstraints

Root type-only export.

Evidence: `dist/src/media/types.d.ts:172`.

```ts
export interface MediaConstraints  {
  max_video_bitrate_kbps: number;
  max_audio_bitrate_kbps: number;
  resolution: string;
  fps: number;
  noise_suppression: boolean;
  echo_cancellation: boolean;
  simulcast: false;
}
```

## MediaOverview

Root type-only export.

Evidence: `dist/src/media/types.d.ts:264`.

```ts
export interface MediaOverview  {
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
```

## MediaPage

Root type-only export.

Evidence: `dist/src/media/types.d.ts:11`.

```ts
export interface MediaPage<T>  {
  items: T[];
  total: number;
  limit: number;
  offset: number;
  has_more: boolean;
}
```

## MediaParticipant

Root type-only export.

Evidence: `dist/src/media/types.d.ts:76`.

```ts
export interface MediaParticipant  {
  id: string;
  session_id: string;
  user_id?: string;
  status: ParticipantStatus;
  role: ParticipantRole;
  is_publisher: boolean;
  connection_state: string;
  network_quality: NetworkQuality | '';
  display_name?: string;
  username?: string;
  avatar_url?: string;
  guest_id?: string;
  is_guest: boolean;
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
  request_type?: PermissionRequestType;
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
  succession_offered?: boolean;
}
```

## MediaParticipantDetail

Root type-only export.

Evidence: `dist/src/media/types.d.ts:156`.

```ts
export interface MediaParticipantDetail  {
  participant: MediaParticipant;
  tracks: Track[];
}
```

## MediaSession

Root type-only export.

Evidence: `dist/src/media/types.d.ts:19`.

```ts
export interface MediaSession  {
  id: string;
  project_id: string;
  title: string;
  description?: string;
  topic?: string;
  type: MediaSessionType;
  status: MediaSessionStatus;
  visibility: MediaSessionVisibility;
  session_mode: MediaSessionMode;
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
  ended_reason?: MediaSessionEndedReason;
  archived_at?: string;
  host_left_at?: string;
  host_leave_timeout_sec: number;
  last_activity_at?: string;
  capability_snapshot?: CapabilitiesResponse;
  opt_in_succession: boolean;
  created_by?: string;
  created_at: string;
  updated_at: string;
}
```

## MediaSettings

Root type-only export.

Evidence: `dist/src/media/types.d.ts:281`.

```ts
export interface MediaSettings  {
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
  stun_urls: string[];
  turn_enabled: boolean;
  turn_url?: string;
  turn_username?: string;
  turn_credential?: string;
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
```

## ParticipantAttendanceSummary

Root type-only export.

Evidence: `dist/src/media/types.d.ts:340`.

```ts
export interface ParticipantAttendanceSummary  {
  participant_id: string;
  user_id?: string;
  join_count: number;
  total_duration_sec: number;
  first_joined_at?: string;
  last_left_at?: string;
  present: boolean;
}
```

## PermissionAuditEntry

Root type-only export.

Evidence: `dist/src/media/types.d.ts:392`.

```ts
export interface PermissionAuditEntry  {
  id: string;
  session_id: string;
  participant_id: string;
  project_id: string;
  changed_by?: string;
  action: string;
  previous_state?: PermissionSnapshot;
  new_state?: PermissionSnapshot;
  reason?: string;
  created_at: string;
}
```

## PermissionRequest

Root type-only export.

Evidence: `dist/src/media/types.d.ts:377`.

```ts
export interface PermissionRequest  {
  id: string;
  session_id: string;
  participant_id: string;
  project_id: string;
  request_type: PermissionRequestType;
  status: PermissionRequestStatus;
  reason?: string;
  reviewed_by?: string;
  reviewed_at?: string;
  expires_at?: string;
  created_at: string;
  updated_at: string;
}
```

## PermissionSnapshot

Root type-only export.

Evidence: `dist/src/media/types.d.ts:407`.

```ts
export interface PermissionSnapshot  {
  participant_state: string;
  camera_permission: boolean;
  microphone_permission: boolean;
  screen_permission: boolean;
  publish_permission: boolean;
  can_unmute: boolean;
  is_muted: boolean;
  is_pinned: boolean;
  is_spotlighted: boolean;
}
```

## PermissionStats

Root type-only export.

Evidence: `dist/src/media/types.d.ts:251`.

```ts
export interface PermissionStats  {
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
```

## SessionDescriptionPayload

Root type-only export.

Evidence: `dist/src/media/types.d.ts:460`.

```ts
export interface SessionDescriptionPayload  {
  type: 'offer' | 'answer';
  sdp: string;
}
```

## SpeakerQueueEntry

Root type-only export.

Evidence: `dist/src/media/types.d.ts:361`.

```ts
export interface SpeakerQueueEntry  {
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
```

## TimelineEvent

Root type-only export.

Evidence: `dist/src/media/types.d.ts:197`.

```ts
export interface TimelineEvent  {
  id: string;
  session_id: string;
  project_id: string;
  participant_id?: string;
  event_type: string;
  data?: unknown;
  created_at: string;
}
```

## Track

Root type-only export.

Evidence: `dist/src/media/types.d.ts:207`.

```ts
export interface Track  {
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
```

## VoiceRoom

Root type-only export.

Evidence: `dist/src/media/types.d.ts:68`.

```ts
export interface VoiceRoom extends MediaSession  {
  room_type: VoiceRoomType;
}
```

## WaitingRoomEntry

Root type-only export.

Evidence: `dist/src/media/types.d.ts:183`.

```ts
export interface WaitingRoomEntry  {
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
  participant?: MediaParticipant;
}
```
