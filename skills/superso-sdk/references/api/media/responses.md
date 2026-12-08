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

## PermissionAuditResult

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:12`.

```ts
export type PermissionAuditResult = MediaPage<PermissionAuditEntry>;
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

## WaitingRoomQueue

Root type-only export.

Evidence: `dist/src/media/responses.d.ts:53`.

```ts
export interface WaitingRoomQueue  {
  entries: WaitingRoomEntry[];
  total: number;
}
```
