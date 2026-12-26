# media: responses

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## ActiveSpeakersResult

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:43`.

```ts
export interface ActiveSpeakersResult  {
  speakers: MediaParticipant[];
  count: number;
}
```

## AdmitAllResult

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:58`.

```ts
export interface AdmitAllResult  {
  admitted: number;
}
```

## AIJobResponse

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:197`.

```ts
export interface AIJobResponse  {
  project_id: string;
  result_ref?: Record<string, unknown> | null;
  error_message?: string | null;
  started_at?: string | null;
  metadata: unknown;
  id: string;
  session_id: string;
  purpose: AIPurpose;
  provider: string;
  state: AIJobState;
  created_at: string;
  updated_at: string;
  finished_at?: string | null;
}
```

## AIJobState

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:196`.

```ts
export type AIJobState = 'pending' | 'running' | 'completed' | 'failed' | 'cancelled';
```

## AIPurpose

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:195`.

```ts
export type AIPurpose = 'transcription' | 'moderation' | 'sentiment' | 'summary';
```

## AttendanceEventsResult

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:13`.

```ts
export type AttendanceEventsResult = MediaPage<AttendanceRecord>;
```

## AttendanceSummaryResult

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:77`.

```ts
export interface AttendanceSummaryResult  {
  summary: ParticipantAttendanceSummary[];
  total: number;
}
```

## CloseAllBreakoutRoomsResult

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:67`.

```ts
export interface CloseAllBreakoutRoomsResult  {
  closed: number;
}
```

## DailyUsageResult

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:48`.

```ts
export interface DailyUsageResult  {
  usage: DailyMediaUsage[];
  days: number;
}
```

## DeliveryType

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:156`.

```ts
export type DeliveryType = 'hls' | 'dash' | 'low_latency_hls';
```

## E2EEAlgorithm

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:170`.

```ts
export type E2EEAlgorithm = 'x25519' | 'p-256';
```

## E2EEKeyResponse

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:171`.

```ts
export interface E2EEKeyResponse  {
  membership?: string;
  id: string;
  session_id: string;
  participant_id: string;
  epoch: number;
  public_key: string;
  algorithm: E2EEAlgorithm;
  created_at: string;
}
```

## JobState

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:122`.

```ts
export type JobState = 'pending' | 'claimed' | 'running' | 'done' | 'failed' | 'cancelled';
```

## JobType

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:121`.

```ts
export type JobType = 'record_composite' | 'record_individual' | 'transcode' | 'thumbnail' | 'caption' | 'package_hls';
```

## JoinTokenResolution

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:38`.

```ts
export interface JoinTokenResolution  {
  session: MediaSession;
  valid: boolean;
}
```

## ListBreakoutRoomsResult

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:62`.

```ts
export interface ListBreakoutRoomsResult  {
  rooms: BreakoutRoomWithParticipants[];
  total: number;
}
```

## ListParticipantsResult

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:9`.

```ts
export type ListParticipantsResult = MediaPage<MediaParticipant>;
```

## ListPermissionRequestsResult

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:82`.

```ts
export interface ListPermissionRequestsResult  {
  requests: PermissionRequest[];
  total: number;
}
```

## ListSessionsResult

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:7`.

```ts
export type ListSessionsResult = MediaPage<MediaSession>;
```

## ListVoiceRoomsResult

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:8`.

```ts
export type ListVoiceRoomsResult = MediaPage<VoiceRoom>;
```

## MediaJoinResult

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:15`.

```ts
export interface MediaJoinResult  {
  participant: MediaParticipant;
  participant_token: string;
  participant_token_expires_at: string;
  admission: MediaAdmission;
  waiting_entry?: WaitingRoomEntry;
  breakout_room_id?: string;
  ice_servers: IceServerConfig[] | null;
  media_constraints: MediaConstraints;
  signal_path: string;
}
```

## MediaNode

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:86`.

```ts
export interface MediaNode  {
  id: string;
  external_id: string;
  region: string;
  capacity: number;
  state: 'active' | 'draining' | 'offline';
  created_at: string;
  last_seen_at: string | null;
}
```

## MediaRegion

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:144`.

```ts
export interface MediaRegion  {
  id: string;
  project_id: string;
  name: string;
  display_name: string | null;
  admission_mode: RegionAdmissionMode;
  relay_enabled: boolean;
  max_relay_hops: number;
  created_at: string;
  updated_at: string;
}
```

## PermissionAuditResult

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:12`.

```ts
export type PermissionAuditResult = MediaPage<PermissionAuditEntry>;
```

## ProcessingJob

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:123`.

```ts
export interface ProcessingJob  {
  id: string;
  session_id: string;
  project_id: string;
  job_type: JobType;
  state: JobState;
  source_ref: Record<string, unknown> | null;
  output_profile: string | null;
  worker_id: string | null;
  claimed_at: string | null;
  progress_pct: number | null;
  result_ref: Record<string, unknown> | null;
  error_message: string | null;
  retry_count: number;
  max_retries: number;
  created_at: string;
  updated_at: string;
  started_at: string | null;
  finished_at: string | null;
}
```

## RecordingConsent

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:110`.

```ts
export interface RecordingConsent  {
  id: string;
  session_id: string;
  project_id: string;
  participant_id: string | null;
  user_id: string | null;
  consent_state: RecordingConsentState;
  scope: string[];
  created_at: string;
  updated_at: string;
}
```

## RecordingConsentState

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:109`.

```ts
export type RecordingConsentState = 'pending' | 'granted' | 'denied' | 'withdrawn';
```

## RegionAdmissionMode

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:143`.

```ts
export type RegionAdmissionMode = 'preferred' | 'required' | 'disabled';
```

## RtmpSourceResponse

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:183`.

```ts
export interface RtmpSourceResponse  {
  id: string;
  session_id: string;
  name: string;
  stream_key_prefix: string;
  state: RtmpState;
  ingest_url?: string | null;
  created_at: string;
  updated_at: string;
  stream_key?: string;
}
```

## RtmpState

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:182`.

```ts
export type RtmpState = 'idle' | 'connecting' | 'live' | 'ended' | 'error';
```

## SelfServiceResult

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:32`.

```ts
export interface SelfServiceResult  {
  participant: MediaParticipant;
  request?: PermissionRequest;
}
```

## SessionPlacement

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:95`.

```ts
export interface SessionPlacement  {
  id: string;
  session_id: string;
  node_id: string;
  epoch: number;
  state: 'active' | 'ending' | 'ended';
  created_at: string;
  ended_at: string | null;
}
```

## SessionPlacementResult

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:104`.

```ts
export interface SessionPlacementResult  {
  placement: SessionPlacement;
  node: MediaNode;
  epoch: number;
}
```

## SessionTimelineResult

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:10`.

```ts
export type SessionTimelineResult = MediaPage<TimelineEvent>;
```

## SessionTracksResult

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:11`.

```ts
export type SessionTracksResult = MediaPage<Track>;
```

## SipDirection

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:212`.

```ts
export type SipDirection = 'inbound' | 'outbound';
```

## SipLegResponse

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:214`.

```ts
export interface SipLegResponse  {
  id: string;
  session_id: string;
  direction: SipDirection;
  phone_number: string;
  display_name?: string | null;
  state: SipLegState;
  carrier_provider: string;
  carrier_ref?: string | null;
  metadata?: {
        connected_at?: string;
        terminal_at?: string;
        connected_ms?: number;
        [key: string]: unknown;
    };
  created_at: string;
  updated_at: string;
}
```

## SipLegState

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:213`.

```ts
export type SipLegState = 'dialing' | 'ringing' | 'connected' | 'held' | 'ended' | 'failed';
```

## SpeakerQueueResult

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:71`.

```ts
export interface SpeakerQueueResult  {
  session_id: string;
  entries: SpeakerQueueEntry[];
  total: number;
}
```

## ViewerLease

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:157`.

```ts
export interface ViewerLease  {
  id: string;
  session_id: string;
  project_id: string;
  participant_id: string | null;
  delivery_type: DeliveryType;
  state: ViewerLeaseState;
  lease_token: string;
  expires_at: string;
  job_id: string | null;
  created_at: string;
  revoked_at: string | null;
}
```

## ViewerLeaseState

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:155`.

```ts
export type ViewerLeaseState = 'active' | 'expired' | 'revoked';
```

## WaitingRoomQueue

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:53`.

```ts
export interface WaitingRoomQueue  {
  entries: WaitingRoomEntry[];
  total: number;
}
```
