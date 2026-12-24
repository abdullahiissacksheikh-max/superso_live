# media: events

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## EventsModule

Root runtime export.

Evidence: `dist/src/media/events.d.ts:394`.

```ts
export declare class EventsModule  {
  constructor(realtime: MediaRealtimeClient);
  subscribe(sessionId: string, handler: MediaRawEventHandler): MediaUnsubscribe;
  on<K extends MediaEventName>(sessionId: string, event: K, handler: MediaEventHandler<K>): MediaUnsubscribe;
  onAny<K extends MediaEventName>(sessionId: string, events: readonly K[], handler: (payload: MediaEventPayloadMap[K], event: K) => void): MediaUnsubscribe;
  onSessionStarted(sessionId: string, handler: MediaEventHandler<'session_started'>): MediaUnsubscribe;
  onSessionUpdated(sessionId: string, handler: MediaEventHandler<'session_updated'>): MediaUnsubscribe;
  onSessionEnded(sessionId: string, handler: MediaEventHandler<'session_ended'>): MediaUnsubscribe;
  onSessionArchived(sessionId: string, handler: MediaEventHandler<'session_archived'>): MediaUnsubscribe;
  onRoomEmpty(sessionId: string, handler: MediaEventHandler<'room_empty'>): MediaUnsubscribe;
  onHostLeft(sessionId: string, handler: MediaEventHandler<'host_left'>): MediaUnsubscribe;
  onHostReturned(sessionId: string, handler: MediaEventHandler<'host_returned'>): MediaUnsubscribe;
  onParticipantJoined(sessionId: string, handler: MediaEventHandler<'participant_joined'>): MediaUnsubscribe;
  onParticipantLeft(sessionId: string, handler: MediaEventHandler<'participant_left'>): MediaUnsubscribe;
  onParticipantReconnected(sessionId: string, handler: MediaEventHandler<'participant_reconnected'>): MediaUnsubscribe;
  onKicked(sessionId: string, handler: MediaEventHandler<'participant_kicked'>): MediaUnsubscribe;
  onBanned(sessionId: string, handler: MediaEventHandler<'participant_banned'>): MediaUnsubscribe;
  onMediaStateChanged(sessionId: string, handler: MediaEventHandler<'participant_media_state_changed'>): MediaUnsubscribe;
  onSpeakingChanged(sessionId: string, handler: MediaEventHandler<'participant_speaking_changed'>): MediaUnsubscribe;
  onParticipantStateChanged(sessionId: string, handler: MediaEventHandler<'participant_state_changed'>): MediaUnsubscribe;
  onRoleChanged(sessionId: string, handler: MediaEventHandler<'participant_role_changed'>): MediaUnsubscribe;
  onMuted(sessionId: string, handler: (payload: MediaEventPayloadMap['participant_muted' | 'voice.muted']) => void): MediaUnsubscribe;
  onUnmuted(sessionId: string, handler: (payload: MediaEventPayloadMap['participant_unmuted' | 'voice.unmuted']) => void): MediaUnsubscribe;
  onForceMuted(sessionId: string, handler: MediaEventHandler<'participant_force_muted'>): MediaUnsubscribe;
  onForceMuteCleared(sessionId: string, handler: MediaEventHandler<'participant_force_mute_cleared'>): MediaUnsubscribe;
  onVideoHidden(sessionId: string, handler: MediaEventHandler<'participant_video_hidden'>): MediaUnsubscribe;
  onVideoShown(sessionId: string, handler: MediaEventHandler<'participant_video_visible'>): MediaUnsubscribe;
  onPinned(sessionId: string, handler: MediaEventHandler<'participant_pinned'>): MediaUnsubscribe;
  onUnpinned(sessionId: string, handler: MediaEventHandler<'participant_unpinned'>): MediaUnsubscribe;
  onSpotlightOn(sessionId: string, handler: MediaEventHandler<'participant_spotlighted'>): MediaUnsubscribe;
  onSpotlightOff(sessionId: string, handler: MediaEventHandler<'participant_unspotlighted'>): MediaUnsubscribe;
  onStageRequested(sessionId: string, handler: MediaEventHandler<'participant_requested_stage'>): MediaUnsubscribe;
  onRequestCancelled(sessionId: string, handler: MediaEventHandler<'participant_cancelled_request'>): MediaUnsubscribe;
  onStageApproved(sessionId: string, handler: MediaEventHandler<'participant_stage_approved'>): MediaUnsubscribe;
  onStageRejected(sessionId: string, handler: MediaEventHandler<'participant_stage_rejected'>): MediaUnsubscribe;
  onInvitedToStage(sessionId: string, handler: MediaEventHandler<'participant_invited_to_stage'>): MediaUnsubscribe;
  onStageInviteAccepted(sessionId: string, handler: MediaEventHandler<'participant_invite_accepted'>): MediaUnsubscribe;
  onStageInviteDeclined(sessionId: string, handler: MediaEventHandler<'participant_invite_declined'>): MediaUnsubscribe;
  onRemovedFromStage(sessionId: string, handler: MediaEventHandler<'participant_removed_stage'>): MediaUnsubscribe;
  onPromoted(sessionId: string, handler: MediaEventHandler<'participant_promoted'>): MediaUnsubscribe;
  onDemoted(sessionId: string, handler: MediaEventHandler<'participant_demoted'>): MediaUnsubscribe;
  onCameraRequested(sessionId: string, handler: MediaEventHandler<'camera_requested'>): MediaUnsubscribe;
  onMicrophoneRequested(sessionId: string, handler: MediaEventHandler<'microphone_requested'>): MediaUnsubscribe;
  onScreenRequested(sessionId: string, handler: MediaEventHandler<'screen_requested'>): MediaUnsubscribe;
  onCameraPermissionGranted(sessionId: string, handler: MediaEventHandler<'camera_permission_granted'>): MediaUnsubscribe;
  onCameraPermissionRevoked(sessionId: string, handler: MediaEventHandler<'camera_permission_revoked'>): MediaUnsubscribe;
  onCameraPermissionRejected(sessionId: string, handler: MediaEventHandler<'camera_permission_rejected'>): MediaUnsubscribe;
  onMicrophonePermissionGranted(sessionId: string, handler: MediaEventHandler<'microphone_permission_granted'>): MediaUnsubscribe;
  onMicrophonePermissionRevoked(sessionId: string, handler: MediaEventHandler<'microphone_permission_revoked'>): MediaUnsubscribe;
  onMicrophonePermissionRejected(sessionId: string, handler: MediaEventHandler<'microphone_permission_rejected'>): MediaUnsubscribe;
  onScreenPermissionGranted(sessionId: string, handler: MediaEventHandler<'screen_permission_granted'>): MediaUnsubscribe;
  onScreenPermissionRevoked(sessionId: string, handler: MediaEventHandler<'screen_permission_revoked'>): MediaUnsubscribe;
  onScreenPermissionRejected(sessionId: string, handler: MediaEventHandler<'screen_permission_rejected'>): MediaUnsubscribe;
  onScreenStarted(sessionId: string, handler: MediaEventHandler<'screen_share_started'>): MediaUnsubscribe;
  onScreenStopped(sessionId: string, handler: MediaEventHandler<'screen_share_stopped'>): MediaUnsubscribe;
  onVoiceRoomStarted(sessionId: string, handler: MediaEventHandler<'voice_room.started'>): MediaUnsubscribe;
  onVoiceRoomUpdated(sessionId: string, handler: MediaEventHandler<'voice_room.updated'>): MediaUnsubscribe;
  onVoiceParticipantJoined(sessionId: string, handler: MediaEventHandler<'voice.participant_joined'>): MediaUnsubscribe;
  onHandRaised(sessionId: string, handler: MediaEventHandler<'voice.hand_raised'>): MediaUnsubscribe;
  onHandLowered(sessionId: string, handler: MediaEventHandler<'voice.hand_lowered'>): MediaUnsubscribe;
  onSpeakerPromoted(sessionId: string, handler: MediaEventHandler<'voice.speaker_promoted'>): MediaUnsubscribe;
  onSpeakerRemoved(sessionId: string, handler: MediaEventHandler<'voice.speaker_removed'>): MediaUnsubscribe;
  onVoiceHostChanged(sessionId: string, handler: MediaEventHandler<'voice.host_changed'>): MediaUnsubscribe;
  onModeratorAdded(sessionId: string, handler: MediaEventHandler<'voice.moderator_added'>): MediaUnsubscribe;
  onModeratorRemoved(sessionId: string, handler: MediaEventHandler<'voice.moderator_removed'>): MediaUnsubscribe;
  onWaitingRoomUpdated(sessionId: string, handler: (payload: MediaEventPayloadMap['waiting.participant_joined' | 'waiting.admitted' | 'waiting.rejected' | 'waiting.banned'], event: 'waiting.participant_joined' | 'waiting.admitted' | 'waiting.rejected' | 'waiting.banned') => void): MediaUnsubscribe;
  onAdmitted(sessionId: string, handler: MediaEventHandler<'waiting.admitted'>): MediaUnsubscribe;
  onBreakoutUpdated(sessionId: string, handler: (payload: MediaEventPayloadMap['breakout.created' | 'breakout.updated' | 'breakout.closed' | 'breakout.deleted'], event: 'breakout.created' | 'breakout.updated' | 'breakout.closed' | 'breakout.deleted') => void): MediaUnsubscribe;
  onBreakoutParticipantMoved(sessionId: string, handler: (payload: MediaEventPayloadMap['breakout.participant_joined' | 'breakout.participant_left'], event: 'breakout.participant_joined' | 'breakout.participant_left') => void): MediaUnsubscribe;
  onAttendanceUpdated(sessionId: string, handler: (payload: MediaEventPayloadMap['attendance.joined' | 'attendance.left'], event: 'attendance.joined' | 'attendance.left') => void): MediaUnsubscribe;
  onSpeakerQueueUpdated(sessionId: string, handler: MediaEventHandler<'speaker_queue.updated'>): MediaUnsubscribe;
  onSpeakerQueuePromoted(sessionId: string, handler: MediaEventHandler<'speaker_queue.promoted'>): MediaUnsubscribe;
  onSpeakerQueueDone(sessionId: string, handler: MediaEventHandler<'speaker_queue.done'>): MediaUnsubscribe;
  onSuccessionOffered(sessionId: string, handler: MediaEventHandler<'succession.offered'>): MediaUnsubscribe;
  onSuccessionAccepted(sessionId: string, handler: MediaEventHandler<'succession.accepted'>): MediaUnsubscribe;
  onSuccessionDeclined(sessionId: string, handler: MediaEventHandler<'succession.declined'>): MediaUnsubscribe;
  onCallInvited(sessionId: string, handler: MediaEventHandler<'call.invited'>): MediaUnsubscribe;
  onCallAccepted(sessionId: string, handler: MediaEventHandler<'call.accepted'>): MediaUnsubscribe;
  onCallDeclined(sessionId: string, handler: MediaEventHandler<'call.declined'>): MediaUnsubscribe;
  onCallMissed(sessionId: string, handler: MediaEventHandler<'call.missed'>): MediaUnsubscribe;
  onCallCancelled(sessionId: string, handler: MediaEventHandler<'call.cancelled'>): MediaUnsubscribe;
  onConsentRequested(sessionId: string, handler: MediaEventHandler<'recording.consent_requested'>): MediaUnsubscribe;
  onConsentUpdated(sessionId: string, handler: MediaEventHandler<'recording.consent_updated'>): MediaUnsubscribe;
  onRecordingStarted(sessionId: string, handler: MediaEventHandler<'recording.started'>): MediaUnsubscribe;
  onRecordingStopped(sessionId: string, handler: MediaEventHandler<'recording.stopped'>): MediaUnsubscribe;
  onJobCreated(sessionId: string, handler: MediaEventHandler<'job.created'>): MediaUnsubscribe;
  onJobStateChanged(sessionId: string, handler: MediaEventHandler<'job.state_changed'>): MediaUnsubscribe;
  onJobDone(sessionId: string, handler: MediaEventHandler<'job.done'>): MediaUnsubscribe;
  onJobFailed(sessionId: string, handler: MediaEventHandler<'job.failed'>): MediaUnsubscribe;
  onViewerLeaseExpiring(sessionId: string, handler: MediaEventHandler<'viewer.lease_expiring'>): MediaUnsubscribe;
  onE2EEKeyAnnounced(sessionId: string, handler: MediaEventHandler<'e2ee.key_announced'>): MediaUnsubscribe;
  onE2EEEpochChanged(sessionId: string, handler: MediaEventHandler<'e2ee.epoch_changed'>): MediaUnsubscribe;
  onRtmpSourceLive(sessionId: string, handler: MediaEventHandler<'rtmp.source_live'>): MediaUnsubscribe;
  onRtmpSourceEnded(sessionId: string, handler: MediaEventHandler<'rtmp.source_ended'>): MediaUnsubscribe;
  onAIJobRequested(sessionId: string, handler: MediaEventHandler<'ai.job_requested'>): MediaUnsubscribe;
  onAIJobCancelled(sessionId: string, handler: MediaEventHandler<'ai.job_cancelled'>): MediaUnsubscribe;
  onAIJobCompleted(sessionId: string, handler: MediaEventHandler<'ai.job_completed'>): MediaUnsubscribe;
  onAIJobFailed(sessionId: string, handler: MediaEventHandler<'ai.job_failed'>): MediaUnsubscribe;
  onSipLegDialing(sessionId: string, handler: MediaEventHandler<'sip.leg_dialing'>): MediaUnsubscribe;
  onSipLegConnected(sessionId: string, handler: MediaEventHandler<'sip.leg_connected'>): MediaUnsubscribe;
  onSipLegEnded(sessionId: string, handler: MediaEventHandler<'sip.leg_ended'>): MediaUnsubscribe;
  disconnect(): void;
}
```

## MEDIA_CANONICAL_EVENTS

Root runtime export.

Evidence: `dist/src/media/events.d.ts:21`.

```ts
const MEDIA_CANONICAL_EVENTS: readonly ["session_started", "session_updated", "session_ended", "session_archived", "room_empty", "host_left", "host_returned", "participant_joined", "participant_left", "participant_reconnected", "participant_kicked", "participant_banned", "participant_media_state_changed", "participant_speaking_changed", "participant_state_changed", "participant_role_changed", "participant_requested_stage", "participant_cancelled_request", "participant_stage_approved", "participant_stage_rejected", "participant_invited_to_stage", "participant_invite_accepted", "participant_invite_declined", "participant_removed_stage", "participant_promoted", "participant_demoted", "camera_requested", "microphone_requested", "screen_requested", "camera_permission_granted", "camera_permission_revoked", "camera_permission_rejected", "microphone_permission_granted", "microphone_permission_revoked", "microphone_permission_rejected", "screen_permission_granted", "screen_permission_revoked", "screen_permission_rejected", "screen_share_started", "screen_share_stopped", "participant_muted", "participant_unmuted", "participant_force_muted", "participant_force_mute_cleared", "participant_video_hidden", "participant_video_visible", "participant_pinned", "participant_unpinned", "participant_spotlighted", "participant_unspotlighted", "voice_room.started", "voice_room.updated", "voice.participant_joined", "voice.hand_raised", "voice.hand_lowered", "voice.speaker_promoted", "voice.speaker_removed", "voice.muted", "voice.unmuted", "voice.host_changed", "voice.moderator_added", "voice.moderator_removed", "breakout.created", "breakout.updated", "breakout.closed", "breakout.deleted", "breakout.participant_joined", "breakout.participant_left", "waiting.participant_joined", "waiting.admitted", "waiting.rejected", "waiting.banned", "attendance.joined", "attendance.left", "speaker_queue.updated", "speaker_queue.promoted", "speaker_queue.done", "succession.offered", "succession.accepted", "succession.declined", "call.invited", "call.accepted", "call.declined", "call.missed", "call.cancelled", "recording.consent_requested", "recording.consent_updated", "recording.started", "recording.stopped", "job.created", "job.state_changed", "job.done", "job.failed", "viewer.lease_expiring", "e2ee.key_announced", "e2ee.epoch_changed", "rtmp.source_live", "rtmp.source_ended", "ai.job_requested", "ai.job_cancelled", "ai.job_completed", "ai.job_failed", "sip.leg_dialing", "sip.leg_connected", "sip.leg_ended"]
```

## MEDIA_EVENT_NAMES

Root runtime export.

Evidence: `dist/src/media/events.d.ts:27`.

```ts
const MEDIA_EVENT_NAMES: readonly ["session_started", "session_updated", "session_ended", "session_archived", "room_empty", "host_left", "host_returned", "participant_joined", "participant_left", "participant_reconnected", "participant_kicked", "participant_banned", "participant_media_state_changed", "participant_speaking_changed", "participant_state_changed", "participant_role_changed", "participant_requested_stage", "participant_cancelled_request", "participant_stage_approved", "participant_stage_rejected", "participant_invited_to_stage", "participant_invite_accepted", "participant_invite_declined", "participant_removed_stage", "participant_promoted", "participant_demoted", "camera_requested", "microphone_requested", "screen_requested", "camera_permission_granted", "camera_permission_revoked", "camera_permission_rejected", "microphone_permission_granted", "microphone_permission_revoked", "microphone_permission_rejected", "screen_permission_granted", "screen_permission_revoked", "screen_permission_rejected", "screen_share_started", "screen_share_stopped", "participant_muted", "participant_unmuted", "participant_force_muted", "participant_force_mute_cleared", "participant_video_hidden", "participant_video_visible", "participant_pinned", "participant_unpinned", "participant_spotlighted", "participant_unspotlighted", "voice_room.started", "voice_room.updated", "voice.participant_joined", "voice.hand_raised", "voice.hand_lowered", "voice.speaker_promoted", "voice.speaker_removed", "voice.muted", "voice.unmuted", "voice.host_changed", "voice.moderator_added", "voice.moderator_removed", "breakout.created", "breakout.updated", "breakout.closed", "breakout.deleted", "breakout.participant_joined", "breakout.participant_left", "waiting.participant_joined", "waiting.admitted", "waiting.rejected", "waiting.banned", "attendance.joined", "attendance.left", "speaker_queue.updated", "speaker_queue.promoted", "speaker_queue.done", "succession.offered", "succession.accepted", "succession.declined", "call.invited", "call.accepted", "call.declined", "call.missed", "call.cancelled", "recording.consent_requested", "recording.consent_updated", "recording.started", "recording.stopped", "job.created", "job.state_changed", "job.done", "job.failed", "viewer.lease_expiring", "e2ee.key_announced", "e2ee.epoch_changed", "rtmp.source_live", "rtmp.source_ended", "ai.job_requested", "ai.job_cancelled", "ai.job_completed", "ai.job_failed", "sip.leg_dialing", "sip.leg_connected", "sip.leg_ended"]
```

## MediaEventBase

Root type-only export.

Evidence: `dist/src/media/events.d.ts:29`.

```ts
export interface MediaEventBase  {
  event_id?: string;
  session_id: string;
}
```

## MediaEventHandler

Root type-only export.

Evidence: `dist/src/media/events.d.ts:362`.

```ts
export type MediaEventHandler<K extends MediaEventName = MediaEventName> = (payload: MediaEventPayloadMap[K]) => void;
```

## MediaEventName

Root type-only export.

Evidence: `dist/src/media/events.d.ts:356`.

```ts
export type MediaEventName = keyof MediaEventPayloadMap;
```

## MediaEventPayloadMap

Root type-only export.

Evidence: `dist/src/media/events.d.ts:61`.

```ts
export interface MediaEventPayloadMap  {
  session_started: MediaEventBase & {
        status: MediaSessionStatus;
        started_at?: string;
    };
  session_updated: MediaEventBase & {
        session: MediaSession;
    };
  session_ended: MediaEventBase & {
        status: MediaSessionStatus;
        ended_reason: MediaSessionEndedReason;
        ended_at?: string;
    };
  session_archived: MediaEventBase & {
        archived_at?: string;
    };
  room_empty: MediaEventBase;
  host_left: MediaEventBase & {
        host_left_at: string;
        timeout_sec: number;
    };
  host_returned: MediaEventBase & {
        returned_at: string;
    };
  participant_joined: ParticipantEventPayload & {
        rejoin: boolean;
    };
  participant_left: ParticipantEventPayload & {
        duration_sec: number;
        reason: string;
    };
  participant_reconnected: ParticipantEventPayload & {
        reconnect_count: number;
    };
  participant_kicked: ParticipantEventPayload;
  participant_banned: ParticipantEventPayload;
  participant_media_state_changed: ParticipantEventPayload;
  participant_speaking_changed: MediaEventBase & {
        participant_id: string;
        is_speaking: boolean;
        audio_level: number;
        last_spoke_at?: string | null;
    };
  participant_state_changed: PermissionRequestEventPayload;
  participant_role_changed: ParticipantEventPayload & {
        role: ClassroomRole;
    };
  participant_requested_stage: PermissionRequestEventPayload;
  participant_cancelled_request: PermissionRequestEventPayload;
  participant_stage_approved: ParticipantEventPayload;
  participant_stage_rejected: ParticipantEventPayload;
  participant_invited_to_stage: ParticipantEventPayload;
  participant_invite_accepted: ParticipantEventPayload;
  participant_invite_declined: ParticipantEventPayload;
  participant_removed_stage: ParticipantEventPayload;
  participant_promoted: ParticipantEventPayload;
  participant_demoted: ParticipantEventPayload;
  camera_requested: PermissionRequestEventPayload;
  microphone_requested: PermissionRequestEventPayload;
  screen_requested: PermissionRequestEventPayload;
  camera_permission_granted: ParticipantEventPayload;
  camera_permission_revoked: ParticipantEventPayload;
  camera_permission_rejected: ParticipantEventPayload;
  microphone_permission_granted: ParticipantEventPayload;
  microphone_permission_revoked: ParticipantEventPayload;
  microphone_permission_rejected: ParticipantEventPayload;
  screen_permission_granted: ParticipantEventPayload;
  screen_permission_revoked: ParticipantEventPayload;
  screen_permission_rejected: ParticipantEventPayload;
  screen_share_started: ParticipantEventPayload;
  screen_share_stopped: ParticipantEventPayload;
  participant_muted: ParticipantEventPayload;
  participant_unmuted: ParticipantEventPayload & {
        self?: boolean;
    };
  participant_force_muted: ParticipantEventPayload;
  participant_force_mute_cleared: ParticipantEventPayload;
  participant_video_hidden: ParticipantEventPayload;
  participant_video_visible: ParticipantEventPayload;
  participant_pinned: ParticipantEventPayload;
  participant_unpinned: ParticipantEventPayload;
  participant_spotlighted: ParticipantEventPayload;
  participant_unspotlighted: ParticipantEventPayload;
  'voice_room.started': MediaEventBase & {
        status: MediaSessionStatus;
        started_at?: string;
    };
  'voice_room.updated': MediaEventBase & {
        session: MediaSession;
    };
  'voice.participant_joined': VoiceParticipantEventPayload;
  'voice.hand_raised': VoiceParticipantEventPayload;
  'voice.hand_lowered': VoiceParticipantEventPayload;
  'voice.speaker_promoted': VoiceParticipantEventPayload;
  'voice.speaker_removed': VoiceParticipantEventPayload;
  'voice.muted': VoiceParticipantEventPayload;
  'voice.unmuted': VoiceParticipantEventPayload;
  'voice.host_changed': ParticipantEventPayload & {
        new_host_participant_id: string;
    };
  'voice.moderator_added': VoiceParticipantEventPayload;
  'voice.moderator_removed': VoiceParticipantEventPayload;
  'breakout.created': MediaEventBase & {
        room: BreakoutRoomWithParticipants;
    };
  'breakout.updated': MediaEventBase & {
        room: BreakoutRoom;
    };
  'breakout.closed': MediaEventBase & {
        room_id: string;
    };
  'breakout.deleted': MediaEventBase & {
        room_id: string;
    };
  'breakout.participant_joined': MediaEventBase & {
        room_id: string;
        participant_id: string;
    };
  'breakout.participant_left': MediaEventBase & {
        room_id?: string;
        participant_id: string;
        returned?: boolean;
    };
  'waiting.participant_joined': ParticipantEventPayload & {
        entry: WaitingRoomEntry;
    };
  'waiting.admitted': WaitingDecisionEventPayload;
  'waiting.rejected': WaitingDecisionEventPayload;
  'waiting.banned': WaitingDecisionEventPayload;
  'attendance.joined': MediaEventBase & {
        participant_id: string;
        event: AttendanceEvent;
    };
  'attendance.left': MediaEventBase & {
        participant_id: string;
        event: AttendanceEvent;
        duration_sec: number;
    };
  'speaker_queue.updated': MediaEventBase & {
        queue: SpeakerQueueEntry[];
    };
  'speaker_queue.promoted': MediaEventBase & {
        entry_id: string;
        participant_id: string;
    };
  'speaker_queue.done': MediaEventBase & {
        entry_id: string;
        participant_id: string;
    };
  'succession.offered': MediaEventBase & {
        offered_participant_id: string;
    };
  'succession.accepted': ParticipantEventPayload & {
        new_host_participant_id: string;
    };
  'succession.declined': ParticipantEventPayload;
  'recording.consent_requested': MediaEventBase & {
        participant_id: string;
    };
  'recording.consent_updated': MediaEventBase & {
        participant_id: string | null;
        consent_state: 'pending' | 'granted' | 'denied' | 'withdrawn';
        scope: string[];
    };
  'recording.started': MediaEventBase & {
        breakout_room_id?: string;
    };
  'recording.stopped': MediaEventBase & {
        breakout_room_id?: string;
    };
  'job.created': MediaEventBase & {
        job_id: string;
        job_type: string;
    };
  'job.state_changed': MediaEventBase & {
        job_id: string;
        job_type: string;
        state: 'pending' | 'claimed' | 'running' | 'done' | 'failed' | 'cancelled';
        progress_pct: number | null;
    };
  'job.done': MediaEventBase & {
        job_id: string;
        job_type: string;
        result_ref: Record<string, unknown> | null;
    };
  'job.failed': MediaEventBase & {
        job_id: string;
        job_type: string;
        error_message: string | null;
        retry_count: number;
    };
  'viewer.lease_expiring': MediaEventBase & {
        lease_token: string;
        expires_at: string;
    };
  'e2ee.key_announced': MediaEventBase & {
        participant_id: string;
        epoch: number;
        algorithm: string;
    };
  'e2ee.epoch_changed': MediaEventBase & {
        participant_id: string;
        epoch: number;
        algorithm: string;
    };
  'rtmp.source_live': MediaEventBase & {
        rtmp_source_id: string;
        name: string;
        state?: import('./responses.js').RtmpState;
    };
  'rtmp.source_ended': MediaEventBase & {
        rtmp_source_id: string;
        name: string;
        state?: import('./responses.js').RtmpState;
    };
  'ai.job_requested': MediaEventBase & {
        ai_job_id: string;
        purpose: string;
    };
  'ai.job_cancelled': MediaEventBase & {
        ai_job_id: string;
    };
  'ai.job_completed': MediaEventBase & {
        ai_job_id: string;
        purpose: string;
    };
  'ai.job_failed': MediaEventBase & {
        ai_job_id: string;
        error_message?: string;
    };
  'sip.leg_dialing': MediaEventBase & {
        sip_leg_id: string;
        direction: string;
        phone_number: string;
    };
  'sip.leg_connected': MediaEventBase & {
        sip_leg_id: string;
        state?: import('./responses.js').SipLegState;
    };
  'sip.leg_ended': MediaEventBase & {
        sip_leg_id: string;
        state?: import('./responses.js').SipLegState;
    };
  'call.invited': MediaEventBase & {
        invite_id: string;
        invitee_id: string;
        deadline: string;
    };
  'call.accepted': MediaEventBase & {
        invite_id: string;
        invitee_id: string;
        participant_id: string;
    };
  'call.declined': MediaEventBase & {
        invite_id: string;
        invitee_id: string;
        participant_id: string;
    };
  'call.missed': MediaEventBase & {
        invite_id: string;
        invitee_id: string;
    };
  'call.cancelled': MediaEventBase;
}
```

## MediaRawEventHandler

Root type-only export.

Evidence: `dist/src/media/events.d.ts:363`.

```ts
export type MediaRawEventHandler = (message: MediaRealtimeMessage) => void;
```

## MediaRealtimeClient

Root runtime export.

Evidence: `dist/src/media/events.d.ts:369`.

```ts
export declare class MediaRealtimeClient  {
  constructor(client: HttpClient);
  subscribe(sessionId: string, handler: MediaRawEventHandler): MediaUnsubscribe;
  on<K extends MediaEventName>(sessionId: string, event: K, handler: MediaEventHandler<K>): MediaUnsubscribe;
  dispatch(channel: string, message: MediaRealtimeMessage): void;
  disconnect(): void;
}
```

## MediaRealtimeMessage

Root type-only export.

Evidence: `dist/src/media/events.d.ts:358`.

```ts
export interface MediaRealtimeMessage  {
  event: string;
  data: unknown;
}
```

## MediaUnsubscribe

Root type-only export.

Evidence: `dist/src/media/events.d.ts:5`.

```ts
export type MediaUnsubscribe = () => void;
```

## ParticipantEventPayload

Root type-only export.

Evidence: `dist/src/media/events.d.ts:40`.

```ts
export interface ParticipantEventPayload extends MediaEventBase  {
  participant_id: string;
  participant: MediaParticipant;
  actor_id?: string | null;
  actor_type?: MediaActorType;
  reason?: string;
}
```

## PermissionRequestEventPayload

Root type-only export.

Evidence: `dist/src/media/events.d.ts:48`.

```ts
export interface PermissionRequestEventPayload extends ParticipantEventPayload  {
  request_id?: string;
  request_type?: PermissionRequestType;
}
```

## SimpleEmitter

Root runtime export.

Evidence: `dist/src/media/events.d.ts:10`.

```ts
export declare class SimpleEmitter<EventMap extends object>  {
  on<K extends keyof EventMap>(event: K, handler: (payload: EventMap[K]) => void): MediaUnsubscribe;
  emit<K extends keyof EventMap>(event: K, payload: EventMap[K]): void;
  clear(): void;
}
```

## VoiceParticipantEventPayload

Root type-only export.

Evidence: `dist/src/media/events.d.ts:53`.

```ts
export interface VoiceParticipantEventPayload extends ParticipantEventPayload  {
  voice_role?: VoiceRole;
}
```

## WaitingDecisionEventPayload

Root type-only export.

Evidence: `dist/src/media/events.d.ts:57`.

```ts
export interface WaitingDecisionEventPayload extends ParticipantEventPayload  {
  entry_id: string;
  entry: WaitingRoomEntry;
}
```
