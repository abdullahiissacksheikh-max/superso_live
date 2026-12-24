# media: requests

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## AssignRoleRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:168`.

```ts
export interface AssignRoleRequest  {
  role: AssignableClassroomRole;
  reason?: string;
}
```

## BreakoutRoomRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:177`.

```ts
export interface BreakoutRoomRequest  {
  title: string;
}
```

## CancelPermissionRequestRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:148`.

```ts
export interface CancelPermissionRequestRequest  {
  request_type: CancellablePermissionRequestType;
}
```

## CreateBreakoutRoomRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:181`.

```ts
export type CreateBreakoutRoomRequest = BreakoutRoomRequest;
```

## CreateJobRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:225`.

```ts
export interface CreateJobRequest  {
  job_type: 'record_composite' | 'record_individual' | 'transcode' | 'package_hls';
  source_ref?: Record<string, unknown>;
  max_retries?: number;
}
```

## CreateSessionRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:29`.

```ts
export interface CreateSessionRequest  {
  title: string;
  description?: string;
  type?: MediaSessionType;
  visibility?: MediaSessionVisibility;
  password?: string;
  session_mode?: MediaSessionMode;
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
  metadata?: Record<string, unknown>;
  opt_in_succession?: boolean;
  host_user_id?: string;
  invite_subjects?: string[];
  call_ring_deadline_sec?: number;
}
```

## CreateVoiceRoomRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:111`.

```ts
export interface CreateVoiceRoomRequest  {
  title: string;
  description?: string;
  visibility?: MediaSessionVisibility;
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
  host_user_id?: string;
}
```

## IssueViewerLeaseRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:231`.

```ts
export interface IssueViewerLeaseRequest  {
  delivery_type?: 'hls';
  participant_id?: string;
  job_id?: string;
}
```

## JoinOptions

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:106`.

```ts
export interface JoinOptions  {
  resume?: boolean;
}
```

## JoinSessionRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:87`.

```ts
export interface JoinSessionRequest  {
  display_name?: string;
  password?: string;
  join_token?: string;
  participant_token?: string;
  platform?: string;
  sdk_version?: string;
  app_version?: string;
  network_type?: string;
}
```

## JoinSpeakerQueueOptions

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:185`.

```ts
export interface JoinSpeakerQueueOptions  {
  reason?: string;
}
```

## ListParticipantsParams

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:22`.

```ts
export interface ListParticipantsParams extends MediaPageParams  {
  status?: ParticipantStatus;
  publishers_only?: boolean;
  is_publisher?: boolean;
  voice_role?: VoiceRole;
}
```

## ListSessionsParams

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:12`.

```ts
export interface ListSessionsParams extends MediaPageParams  {
  status?: MediaSessionStatus;
  voice_room?: boolean;
}
```

## ListVoiceRoomsParams

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:18`.

```ts
export interface ListVoiceRoomsParams extends MediaPageParams  {
  status?: MediaSessionStatus;
}
```

## MediaPageParams

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:7`.

```ts
export interface MediaPageParams  {
  limit?: number;
  offset?: number;
}
```

## MediaStateRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:138`.

```ts
export interface MediaStateRequest  {
  camera_enabled?: boolean;
  microphone_enabled?: boolean;
  screen_share_active?: boolean;
}
```

## ModerationReasonRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:164`.

```ts
export interface ModerationReasonRequest  {
  reason?: string;
}
```

## ParticipantCallOptions

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:245`.

```ts
export interface ParticipantCallOptions  {
  participantToken?: string;
}
```

## PromoteSpeakerRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:189`.

```ts
export interface PromoteSpeakerRequest  {
  entry_id?: string;
}
```

## PushTelemetryRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:162`.

```ts
export type PushTelemetryRequest = TelemetryPayload;
```

## SelfServiceRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:144`.

```ts
export interface SelfServiceRequest  {
  reason?: string;
}
```

## SetConsentRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:219`.

```ts
export interface SetConsentRequest  {
  consent_state: 'pending' | 'granted' | 'denied' | 'withdrawn';
  scope?: string[];
  participant_id?: string;
  user_id?: string;
}
```

## TelemetryPayload

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:152`.

```ts
export interface TelemetryPayload  {
  bitrate_kbps?: number;
  packet_loss_pct?: number;
  rtt_ms?: number;
  jitter_ms?: number;
  network_type?: string;
  ice_state?: string;
  dtls_state?: string;
}
```

## UpdateBreakoutRoomRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:183`.

```ts
export type UpdateBreakoutRoomRequest = BreakoutRoomRequest;
```

## UpdateMediaSettingsRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:193`.

```ts
export interface UpdateMediaSettingsRequest  {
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
```

## UpdateSessionRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:73`.

```ts
export interface UpdateSessionRequest  {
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
```

## UpdateVoiceRoomRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:128`.

```ts
export interface UpdateVoiceRoomRequest  {
  title?: string;
  description?: string;
  topic?: string;
  room_type?: VoiceRoomType;
  allow_listeners_to_speak?: boolean;
  require_hand_raise?: boolean;
  room_locked?: boolean;
}
```

## WaitingRoomDecisionRequest

Root type-only export.

Evidence: `dist/src/media/requests.d.ts:173`.

```ts
export interface WaitingRoomDecisionRequest  {
  reason?: string;
}
```
