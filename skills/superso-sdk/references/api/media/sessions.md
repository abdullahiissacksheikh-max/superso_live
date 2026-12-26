# media: sessions

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## joinAndStore

Root runtime export.

Evidence: `dist/src/media/sessions.d.ts:13`.

```ts
export declare function joinAndStore(client: HttpClient, tokens: ParticipantTokenStore, path: string, sessionId: string, request: JoinSessionRequest | undefined, options: JoinOptions | undefined, context: 'default' | 'voice'): Promise<MediaJoinResult>;
```

## SessionsModule

Root runtime export.

Evidence: `dist/src/media/sessions.d.ts:23`.

```ts
export declare class SessionsModule implements ISessionsModule  {
  constructor(client: HttpClient, tokens: ParticipantTokenStore);
  list(params?: ListSessionsParams): Promise<ListSessionsResult>;
  create(request: CreateSessionRequest): Promise<MediaSession>;
  resolveJoinToken(joinToken: string): Promise<JoinTokenResolution>;
  get(sessionId: string): Promise<MediaSession>;
  update(sessionId: string, request: UpdateSessionRequest): Promise<MediaSession>;
  start(sessionId: string): Promise<MediaSession>;
  end(sessionId: string): Promise<MediaSession>;
  delete(sessionId: string): Promise<MediaSession>;
  join(sessionId: string, request?: JoinSessionRequest, options?: JoinOptions): Promise<MediaJoinResult>;
  participants(sessionId: string, params?: ListParticipantsParams): Promise<ListParticipantsResult>;
  getParticipant(sessionId: string, participantId: string): Promise<MediaParticipant>;
  timeline(sessionId: string, params?: MediaPageParams): Promise<SessionTimelineResult>;
  tracks(sessionId: string, params?: MediaPageParams): Promise<SessionTracksResult>;
  getPlacement(sessionId: string): Promise<SessionPlacementResult>;
  setConsent(sessionId: string, body: SetConsentRequest): Promise<RecordingConsent>;
  getConsent(sessionId: string, participantId?: string): Promise<RecordingConsent>;
  createJob(sessionId: string, body: CreateJobRequest): Promise<ProcessingJob>;
  listJobs(sessionId: string, state?: string): Promise<ProcessingJob[]>;
  getJob(sessionId: string, jobId: string): Promise<ProcessingJob>;
  cancelJob(sessionId: string, jobId: string): Promise<ProcessingJob>;
  deleteJob(sessionId: string, jobId: string): Promise<void>;
  startRecording(sessionId: string, breakoutRoomId?: string): Promise<void>;
  pauseRecording(sessionId: string, breakoutRoomId?: string): Promise<void>;
  resumeRecording(sessionId: string, breakoutRoomId?: string): Promise<void>;
  stopRecording(sessionId: string, breakoutRoomId?: string): Promise<ProcessingJob>;
  recordingStatus(sessionId: string, breakoutRoomId?: string): Promise<{
        recording: boolean;
        paused: boolean;
        partial: boolean;
    }>;
  issueViewerLease(sessionId: string, body: IssueViewerLeaseRequest, options?: {
        participantToken?: string;
    }): Promise<ViewerLease>;
  renewViewerLease(leaseToken: string): Promise<ViewerLease>;
  revokeViewerLease(leaseToken: string): Promise<void>;
  thumbnailUrl(leaseToken: string): string;
  livePlaybackUrl(leaseToken: string): string;
  playbackUrl(leaseToken: string): string;
  streamDelivery(leaseToken: string): Promise<ViewerLease>;
}
```
