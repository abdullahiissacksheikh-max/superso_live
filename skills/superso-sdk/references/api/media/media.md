# media: media

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## MediaModule

Root runtime export.

Evidence: `dist/src/media/media.d.ts:45`.

```ts
export declare class MediaModule implements SdkModule  {
  readonly client: HttpClient;
  readonly participantTokens: ParticipantTokenStore;
  readonly sessions: SessionsModule;
  readonly participants: ParticipantsModule;
  readonly voiceRooms: VoiceRoomsModule;
  readonly telemetry: TelemetryModule;
  readonly usage: UsageModule;
  readonly analytics: MediaAnalyticsModule;
  readonly settings: SettingsModule;
  readonly moderation: ModerationModule;
  readonly permissions: PermissionsModule;
  readonly breakoutRooms: BreakoutRoomsModule;
  readonly waitingRoom: WaitingRoomModule;
  readonly speakerQueue: SpeakerQueueModule;
  readonly attendance: AttendanceModule;
  readonly speakers: SpeakersModule;
  readonly publishers: PublishersModule;
  readonly subscribers: SubscribersModule;
  readonly websocket: WebSocketModule;
  readonly events: EventsModule;
  readonly e2ee: E2EEModule;
  readonly rtmp: RtmpModule;
  readonly ai: MediaAIModule;
  readonly sip: SipModule;
  constructor(client: HttpClient);
  onParticipantJoined(sessionId: string, handler: MediaEventHandler<'participant_joined'>): MediaUnsubscribe;
  onParticipantLeft(sessionId: string, handler: MediaEventHandler<'participant_left'>): MediaUnsubscribe;
  onSessionStarted(sessionId: string, handler: MediaEventHandler<'session_started'>): MediaUnsubscribe;
  onSessionEnded(sessionId: string, handler: MediaEventHandler<'session_ended'>): MediaUnsubscribe;
  onMuted(sessionId: string, handler: Parameters<EventsModule['onMuted']>[1]): MediaUnsubscribe;
  onWebSocketClosed(handler: Parameters<WebSocketModule['onClose']>[0]): MediaUnsubscribe;
  subscribe(sessionId: string, handler: MediaRawEventHandler): MediaUnsubscribe;
  disconnectRealtime(): void;
}
```
