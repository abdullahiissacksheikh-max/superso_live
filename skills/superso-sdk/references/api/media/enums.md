# media: enums

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## AssignableClassroomRole

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:52`.

```ts
export type AssignableClassroomRole = Exclude<ClassroomRole, 'owner'>;
```

## AttendanceEvent

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:56`.

```ts
export type AttendanceEvent = 'joined' | 'left' | 'rejoined' | 'kicked' | 'timeout';
```

## BreakoutRoomStatus

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:42`.

```ts
export type BreakoutRoomStatus = 'open' | 'closed';
```

## CancellablePermissionRequestType

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:46`.

```ts
export type CancellablePermissionRequestType = Exclude<PermissionRequestType, 'speaking'>;
```

## ClassroomRole

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:50`.

```ts
export type ClassroomRole = 'viewer' | 'audience' | 'speaker' | 'presenter' | 'moderator' | 'co_host' | 'assistant_teacher' | 'teacher' | 'owner' | 'guest' | 'external_guest';
```

## MediaActorType

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:58`.

```ts
export type MediaActorType = 'admin' | 'participant' | 'api_key' | 'system';
```

## MediaAdmission

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:60`.

```ts
export type MediaAdmission = 'admitted' | 'waiting';
```

## MediaConnectionState

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:62`.

```ts
export type MediaConnectionState = 'idle' | 'connecting' | 'open' | 'reconnecting' | 'closed';
```

## MediaSessionEndedReason

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:12`.

```ts
export type MediaSessionEndedReason = 'host_ended' | 'room_empty' | 'host_leave_timeout' | 'admin_force_end' | 'system_shutdown' | 'cancelled' | 'max_duration' | 'expired';
```

## MediaSessionMode

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:16`.

```ts
export type MediaSessionMode = 'conference' | 'classroom' | 'webinar' | 'voice' | 'call';
```

## MediaSessionStatus

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:10`.

```ts
export type MediaSessionStatus = 'scheduled' | 'waiting' | 'live' | 'ended' | 'cancelled' | 'archived';
```

## MediaSessionType

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:8`.

```ts
export type MediaSessionType = 'video' | 'audio' | 'screen';
```

## MediaSessionVisibility

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:14`.

```ts
export type MediaSessionVisibility = 'public' | 'private' | 'invite_only' | 'password_protected';
```

## NetworkQuality

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:28`.

```ts
export type NetworkQuality = 'excellent' | 'good' | 'fair' | 'poor';
```

## ParticipantRole

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:18`.

```ts
export type ParticipantRole = 'publisher' | 'subscriber' | 'moderator';
```

## ParticipantState

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:26`.

```ts
export type ParticipantState = 'viewer' | 'waiting' | 'requested' | 'invited' | 'accepted' | 'stage' | 'publisher' | 'presenter' | 'muted' | 'removed' | 'kicked';
```

## ParticipantStatus

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:24`.

```ts
export type ParticipantStatus = 'waiting' | 'ready' | 'joined' | 'left' | 'kicked' | 'banned';
```

## PermissionRequestStatus

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:48`.

```ts
export type PermissionRequestStatus = 'pending' | 'approved' | 'denied' | 'cancelled' | 'expired';
```

## PermissionRequestType

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:44`.

```ts
export type PermissionRequestType = 'camera' | 'microphone' | 'screen' | 'stage' | 'speaking';
```

## SignalingRole

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:64`.

```ts
export type SignalingRole = 'publisher' | 'subscriber';
```

## SpeakerQueueStatus

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:54`.

```ts
export type SpeakerQueueStatus = 'waiting' | 'speaking' | 'done' | 'removed';
```

## TrackKind

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:34`.

```ts
export type TrackKind = 'audio' | 'video';
```

## TrackLabelSource

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:38`.

```ts
export type TrackLabelSource = 'camera' | 'microphone' | 'screen';
```

## TrackSource

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:36`.

```ts
export type TrackSource = 'camera' | 'microphone' | 'screen' | 'unknown';
```

## VoiceRole

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:32`.

```ts
export type VoiceRole = 'host' | 'moderator' | 'speaker' | 'listener';
```

## VoiceRoomType

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:30`.

```ts
export type VoiceRoomType = 'open' | 'stage' | 'moderated';
```

## WaitingRoomStatus

Root type-only export.

Evidence: `dist/src/media/enums.d.ts:40`.

```ts
export type WaitingRoomStatus = 'waiting' | 'admitted' | 'rejected' | 'expired' | 'banned';
```
