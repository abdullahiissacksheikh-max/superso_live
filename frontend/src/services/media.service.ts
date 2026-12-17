import api, { ApiError } from './api';
import type { ApiResponse } from '../types/admin.types';
import type {
  AIJob,
  AttendanceRecord,
  AuditQuery,
  BreakoutRoom,
  MediaCapabilities,
  BreakoutRoomParticipant,
  CreateSessionRequest,
  CreateVoiceRoomRequest,
  E2EEKey,
  LiveParticipant,
  LiveSession,
  LiveTrack,
  MediaAuditEntry,
  MediaOverview,
  MediaSettings,
  MediaUsageDay,
  ModerationAction,
  ModerationBody,
  PageParams,
  Paginated,
  ParticipantAttendanceSummary,
  ParticipantListQuery,
  PermissionAuditEntry,
  PermissionRequest,
  RtmpSource,
  SessionEvent,
  SessionListQuery,
  SipLeg,
  SpeakerQueue,
  SpeakerQueueEntry,
  UpdateSessionRequest,
  UpdateSettingsRequest,
  UpdateVoiceRoomRequest,
  VoiceHostAction,
  VoiceRoom,
  WaitingDecision,
  WaitingRoomEntry,
} from '../types/media.types';

// Re-export the Media types so pages can keep importing them from the service.
export type * from '../types/media.types';

// Admin API base: /api/v1/projects/:projectId/media (the axios instance already
// targets /api/v1 and attaches the admin JWT). Every function below maps 1:1 to
// a route declared in backend/internal/modules/media/api/routes.go.
const base = (projectId: string) => `/projects/${projectId}/media`;
const sess = (projectId: string, sessionId: string) => `${base(projectId)}/sessions/${sessionId}`;

/** Path of the dashboard SSE feed (relative to the API base URL). */
export const mediaEventsPath = (projectId: string, sessionId?: string | null) =>
  sessionId ? `${sess(projectId, sessionId)}/events` : `${base(projectId)}/events`;

// ── Envelope helpers ─────────────────────────────────────────────────────────

function unwrap<T>(body: ApiResponse<T>, fallback: string): T {
  if (!body.success) throw new ApiError(body.error?.message ?? fallback, body.error?.code);
  return body.data as T;
}

/** Drops undefined / empty-string query params so filters are only sent when set. */
function clean(params?: object): Record<string, string | number | boolean> | undefined {
  if (!params) return undefined;
  const out: Record<string, string | number | boolean> = {};
  for (const [k, v] of Object.entries(params)) {
    if (v === undefined || v === null || v === '') continue;
    out[k] = v as string | number | boolean;
  }
  return out;
}

async function get<T>(url: string, fallback: string, params?: object): Promise<T> {
  const { data } = await api.get<ApiResponse<T>>(url, { params: clean(params) });
  return unwrap(data, fallback);
}

async function getPage<T>(url: string, fallback: string, params?: object): Promise<Paginated<T>> {
  const p = await get<Paginated<T>>(url, fallback, params);
  return { ...p, items: p?.items ?? [] };
}

async function post<T>(url: string, fallback: string, body?: unknown): Promise<T> {
  const { data } = await api.post<ApiResponse<T>>(url, body ?? {});
  return unwrap(data, fallback);
}

async function patch<T>(url: string, fallback: string, body: unknown): Promise<T> {
  const { data } = await api.patch<ApiResponse<T>>(url, body);
  return unwrap(data, fallback);
}

async function put<T>(url: string, fallback: string, body: unknown): Promise<T> {
  const { data } = await api.put<ApiResponse<T>>(url, body);
  return unwrap(data, fallback);
}

async function del<T>(url: string, fallback: string): Promise<T> {
  const { data } = await api.delete<ApiResponse<T>>(url);
  return unwrap(data, fallback);
}

// ── Service ──────────────────────────────────────────────────────────────────

export const mediaService = {
  // ── Project level ─────────────────────────────────────────────────────────

  /** GET /overview */
  getOverview: (projectId: string) =>
    get<MediaOverview>(`${base(projectId)}/overview`, 'Failed to load overview'),

  /** GET /usage?days= */
  getUsage: (projectId: string, days = 30) =>
    get<{ usage: MediaUsageDay[] | null; days: number }>(`${base(projectId)}/usage`, 'Failed to load usage', { days })
      .then((r) => ({ usage: r.usage ?? [], days: r.days })),

  /** GET /settings */
  getSettings: (projectId: string) =>
    get<MediaSettings>(`${base(projectId)}/settings`, 'Failed to load settings'),

  /** PUT /settings (partial) */
  updateSettings: (projectId: string, payload: UpdateSettingsRequest) =>
    put<MediaSettings>(`${base(projectId)}/settings`, 'Failed to update settings', payload),

  /** GET /capabilities (F04) — project capability profile */
  getCapabilities: (projectId: string) =>
    get<MediaCapabilities>(`${base(projectId)}/capabilities`, 'Failed to load capabilities'),

  /** GET /audit?event_type=&session_id=&limit=&offset= (admin only) */
  getAuditLogs: (projectId: string, query: AuditQuery = {}) =>
    getPage<MediaAuditEntry>(`${base(projectId)}/audit`, 'Failed to load audit logs', query),

  // ── Participants (project-wide) ───────────────────────────────────────────

  /** GET /participants?status=&publishers_only=&is_publisher=&voice_role=&limit=&offset= */
  listProjectParticipants: (projectId: string, query: ParticipantListQuery = {}) =>
    getPage<LiveParticipant>(`${base(projectId)}/participants`, 'Failed to load participants', query),

  /** GET /participants/:participantId → {participant, tracks} */
  getParticipantDetail: (projectId: string, participantId: string) =>
    get<{ participant: LiveParticipant; tracks: LiveTrack[] | null }>(
      `${base(projectId)}/participants/${participantId}`, 'Failed to load participant',
    ).then((r) => ({ participant: r.participant, tracks: r.tracks ?? [] })),

  // ── Sessions ──────────────────────────────────────────────────────────────

  /** GET /sessions?status=&voice_room=&limit=&offset= */
  listSessions: (projectId: string, query: SessionListQuery = {}) =>
    getPage<LiveSession>(`${base(projectId)}/sessions`, 'Failed to load sessions', query),

  /** GET /sessions/:sessionId */
  getSession: (projectId: string, sessionId: string) =>
    get<LiveSession>(sess(projectId, sessionId), 'Failed to load session'),

  /** POST /sessions */
  createSession: (projectId: string, req: CreateSessionRequest) =>
    post<LiveSession>(`${base(projectId)}/sessions`, 'Failed to create session', req),

  /** PATCH /sessions/:sessionId (partial) */
  updateSession: (projectId: string, sessionId: string, req: UpdateSessionRequest) =>
    patch<LiveSession>(sess(projectId, sessionId), 'Failed to update session', req),

  /** POST /sessions/:sessionId/start */
  startSession: (projectId: string, sessionId: string) =>
    post<LiveSession>(`${sess(projectId, sessionId)}/start`, 'Failed to start session'),

  /** POST /sessions/:sessionId/end */
  endSession: (projectId: string, sessionId: string) =>
    post<LiveSession>(`${sess(projectId, sessionId)}/end`, 'Failed to end session'),

  /** DELETE /sessions/:sessionId — cancels a scheduled/waiting session (history kept). */
  cancelSession: (projectId: string, sessionId: string) =>
    del<LiveSession>(sess(projectId, sessionId), 'Failed to cancel session'),

  /** POST /sessions/:sessionId/archive (admin only; ended|cancelled → archived) */
  archiveSession: (projectId: string, sessionId: string) =>
    post<LiveSession>(`${sess(projectId, sessionId)}/archive`, 'Failed to archive session'),

  /** DELETE /sessions/:sessionId/purge (admin only; hard delete of ended|cancelled|archived) */
  purgeSession: (projectId: string, sessionId: string) =>
    del<null>(`${sess(projectId, sessionId)}/purge`, 'Failed to delete session'),

  // ── Session participants / live state ─────────────────────────────────────

  /** GET /sessions/:sessionId/participants?status=&is_publisher=&voice_role=&limit=&offset= */
  listSessionParticipants: (projectId: string, sessionId: string, query: ParticipantListQuery = {}) =>
    getPage<LiveParticipant>(`${sess(projectId, sessionId)}/participants`, 'Failed to load participants', query),

  /** GET /sessions/:sessionId/participants/:participantId */
  getSessionParticipant: (projectId: string, sessionId: string, participantId: string) =>
    get<LiveParticipant>(`${sess(projectId, sessionId)}/participants/${participantId}`, 'Failed to load participant'),

  /** GET /sessions/:sessionId/speakers → {speakers, count} */
  getActiveSpeakers: (projectId: string, sessionId: string) =>
    get<{ speakers: LiveParticipant[] | null; count: number }>(`${sess(projectId, sessionId)}/speakers`, 'Failed to load speakers')
      .then((r) => ({ speakers: r.speakers ?? [], count: r.count })),

  /** GET /sessions/:sessionId/timeline?limit=&offset= */
  getSessionTimeline: (projectId: string, sessionId: string, page: PageParams = {}) =>
    getPage<SessionEvent>(`${sess(projectId, sessionId)}/timeline`, 'Failed to load timeline', page),

  /** GET /sessions/:sessionId/tracks?limit=&offset= */
  listSessionTracks: (projectId: string, sessionId: string, page: PageParams = {}) =>
    getPage<LiveTrack>(`${sess(projectId, sessionId)}/tracks`, 'Failed to load tracks', page),

  /** GET /sessions/:sessionId/permission-requests → {requests, total} (pending only) */
  listPermissionRequests: (projectId: string, sessionId: string) =>
    get<{ requests: PermissionRequest[] | null; total: number }>(
      `${sess(projectId, sessionId)}/permission-requests`, 'Failed to load permission requests',
    ).then((r) => ({ requests: r.requests ?? [], total: r.total })),

  /** GET /sessions/:sessionId/permission-audit?limit=&offset= */
  listPermissionAudit: (projectId: string, sessionId: string, page: PageParams = {}) =>
    getPage<PermissionAuditEntry>(`${sess(projectId, sessionId)}/permission-audit`, 'Failed to load permission audit', page),

  // ── Canonical host moderation ─────────────────────────────────────────────

  /**
   * POST /sessions/:sessionId/participants/:participantId/<action> with optional
   * {reason} (and {role} for assign-role). Returns the updated participant.
   */
  moderateParticipant: (
    projectId: string,
    sessionId: string,
    participantId: string,
    action: ModerationAction,
    body: ModerationBody = {},
  ) =>
    post<LiveParticipant>(
      `${sess(projectId, sessionId)}/participants/${participantId}/${action}`,
      `Failed to ${action.replace(/-/g, ' ')}`,
      clean(body) ?? {},
    ),

  // ── Waiting room ──────────────────────────────────────────────────────────

  /** GET /sessions/:sessionId/waiting-room/queue → {entries, total} */
  getWaitingQueue: (projectId: string, sessionId: string) =>
    get<{ entries: WaitingRoomEntry[] | null; total: number }>(
      `${sess(projectId, sessionId)}/waiting-room/queue`, 'Failed to load waiting queue',
    ).then((r) => ({ entries: r.entries ?? [], total: r.total })),

  /** GET /sessions/:sessionId/waiting-room/:entryId */
  getWaitingEntry: (projectId: string, sessionId: string, entryId: string) =>
    get<WaitingRoomEntry>(`${sess(projectId, sessionId)}/waiting-room/${entryId}`, 'Failed to load waiting entry'),

  /** POST /sessions/:sessionId/waiting-room/admit-all → {admitted} */
  admitAllWaiting: (projectId: string, sessionId: string) =>
    post<{ admitted: number }>(`${sess(projectId, sessionId)}/waiting-room/admit-all`, 'Failed to admit all'),

  /** POST /sessions/:sessionId/waiting-room/:entryId/{admit|reject|ban} {reason?} */
  decideWaiting: (projectId: string, sessionId: string, entryId: string, decision: WaitingDecision, reason?: string) =>
    post<WaitingRoomEntry>(
      `${sess(projectId, sessionId)}/waiting-room/${entryId}/${decision}`,
      `Failed to ${decision} participant`,
      reason ? { reason } : {},
    ),

  // ── Breakout rooms ────────────────────────────────────────────────────────

  /** GET /sessions/:sessionId/breakout-rooms → {rooms, total} */
  listBreakoutRooms: (projectId: string, sessionId: string) =>
    get<{ rooms: BreakoutRoom[] | null; total: number }>(`${sess(projectId, sessionId)}/breakout-rooms`, 'Failed to load breakout rooms')
      .then((r) => ({ rooms: (r.rooms ?? []).map((x) => ({ ...x, participant_ids: x.participant_ids ?? [] })), total: r.total })),

  /** GET /sessions/:sessionId/breakout-rooms/:roomId */
  getBreakoutRoom: (projectId: string, sessionId: string, roomId: string) =>
    get<BreakoutRoom>(`${sess(projectId, sessionId)}/breakout-rooms/${roomId}`, 'Failed to load breakout room'),

  /** POST /sessions/:sessionId/breakout-rooms {title} */
  createBreakoutRoom: (projectId: string, sessionId: string, title: string) =>
    post<BreakoutRoom>(`${sess(projectId, sessionId)}/breakout-rooms`, 'Failed to create breakout room', { title }),

  /** PATCH /sessions/:sessionId/breakout-rooms/:roomId {title} */
  renameBreakoutRoom: (projectId: string, sessionId: string, roomId: string, title: string) =>
    patch<BreakoutRoom>(`${sess(projectId, sessionId)}/breakout-rooms/${roomId}`, 'Failed to rename breakout room', { title }),

  /** POST /sessions/:sessionId/breakout-rooms/:roomId/close */
  closeBreakoutRoom: (projectId: string, sessionId: string, roomId: string) =>
    post<null>(`${sess(projectId, sessionId)}/breakout-rooms/${roomId}/close`, 'Failed to close breakout room'),

  /** POST /sessions/:sessionId/breakout-rooms/close-all → {closed} */
  closeAllBreakoutRooms: (projectId: string, sessionId: string) =>
    post<{ closed: number }>(`${sess(projectId, sessionId)}/breakout-rooms/close-all`, 'Failed to close breakout rooms'),

  /** DELETE /sessions/:sessionId/breakout-rooms/:roomId */
  deleteBreakoutRoom: (projectId: string, sessionId: string, roomId: string) =>
    del<null>(`${sess(projectId, sessionId)}/breakout-rooms/${roomId}`, 'Failed to delete breakout room'),

  /** POST /sessions/:sessionId/breakout-rooms/:roomId/participants/:participantId/move */
  moveToBreakoutRoom: (projectId: string, sessionId: string, roomId: string, participantId: string) =>
    post<BreakoutRoomParticipant>(
      `${sess(projectId, sessionId)}/breakout-rooms/${roomId}/participants/${participantId}/move`,
      'Failed to move participant',
    ),

  /** POST /sessions/:sessionId/breakout-rooms/participants/:participantId/return */
  returnFromBreakout: (projectId: string, sessionId: string, participantId: string) =>
    post<null>(
      `${sess(projectId, sessionId)}/breakout-rooms/participants/${participantId}/return`,
      'Failed to return participant to the main session',
    ),

  // ── Attendance ────────────────────────────────────────────────────────────

  /** GET /sessions/:sessionId/attendance → {summary, total} */
  getAttendanceSummary: (projectId: string, sessionId: string) =>
    get<{ summary: ParticipantAttendanceSummary[] | null; total: number }>(
      `${sess(projectId, sessionId)}/attendance`, 'Failed to load attendance',
    ).then((r) => ({ summary: r.summary ?? [], total: r.total })),

  /** GET /sessions/:sessionId/attendance/events?limit=&offset= */
  listAttendanceEvents: (projectId: string, sessionId: string, page: PageParams = {}) =>
    getPage<AttendanceRecord>(`${sess(projectId, sessionId)}/attendance/events`, 'Failed to load attendance events', page),

  // ── Speaker queue ─────────────────────────────────────────────────────────

  /** GET /sessions/:sessionId/speaker-queue → {session_id, entries, total} */
  getSpeakerQueue: (projectId: string, sessionId: string) =>
    get<SpeakerQueue>(`${sess(projectId, sessionId)}/speaker-queue`, 'Failed to load speaker queue')
      .then((r) => ({ ...r, entries: r.entries ?? [] })),

  /** POST /sessions/:sessionId/speaker-queue {participant_id, reason?} (admins may enqueue anyone) */
  enqueueSpeaker: (projectId: string, sessionId: string, participantId: string, reason?: string) =>
    post<SpeakerQueueEntry>(`${sess(projectId, sessionId)}/speaker-queue`, 'Failed to add to speaker queue',
      reason ? { participant_id: participantId, reason } : { participant_id: participantId }),

  /** POST /sessions/:sessionId/speaker-queue/promote {entry_id?} (default: next in queue) */
  promoteSpeaker: (projectId: string, sessionId: string, entryId?: string) =>
    post<SpeakerQueueEntry>(`${sess(projectId, sessionId)}/speaker-queue/promote`, 'Failed to promote speaker',
      entryId ? { entry_id: entryId } : {}),

  /** POST /sessions/:sessionId/speaker-queue/entries/:entryId/end */
  endSpeakerTurn: (projectId: string, sessionId: string, entryId: string) =>
    post<null>(`${sess(projectId, sessionId)}/speaker-queue/entries/${entryId}/end`, 'Failed to end speaker turn'),

  /** DELETE /sessions/:sessionId/speaker-queue/entries/:entryId */
  removeSpeakerEntry: (projectId: string, sessionId: string, entryId: string) =>
    del<null>(`${sess(projectId, sessionId)}/speaker-queue/entries/${entryId}`, 'Failed to remove from speaker queue'),

  /** PATCH /sessions/:sessionId/speaker-queue/entries/:entryId/priority {priority} */
  setSpeakerPriority: (projectId: string, sessionId: string, entryId: string, priority: number) =>
    patch<null>(`${sess(projectId, sessionId)}/speaker-queue/entries/${entryId}/priority`, 'Failed to set priority', { priority }),

  // ── Voice rooms ───────────────────────────────────────────────────────────

  /** GET /voice-rooms?status=&limit=&offset= */
  listVoiceRooms: (projectId: string, query: SessionListQuery = {}) =>
    getPage<VoiceRoom>(`${base(projectId)}/voice-rooms`, 'Failed to load voice rooms', { ...query, voice_room: undefined }),

  /** GET /voice-rooms/:roomId */
  getVoiceRoom: (projectId: string, roomId: string) =>
    get<VoiceRoom>(`${base(projectId)}/voice-rooms/${roomId}`, 'Failed to load voice room'),

  /** POST /voice-rooms */
  createVoiceRoom: (projectId: string, req: CreateVoiceRoomRequest) =>
    post<VoiceRoom>(`${base(projectId)}/voice-rooms`, 'Failed to create voice room', req),

  /** PATCH /voice-rooms/:roomId (partial) */
  updateVoiceRoom: (projectId: string, roomId: string, req: UpdateVoiceRoomRequest) =>
    patch<VoiceRoom>(`${base(projectId)}/voice-rooms/${roomId}`, 'Failed to update voice room', req),

  /** POST /voice-rooms/:roomId/start */
  startVoiceRoom: (projectId: string, roomId: string) =>
    post<VoiceRoom>(`${base(projectId)}/voice-rooms/${roomId}/start`, 'Failed to start voice room'),

  /** POST /voice-rooms/:roomId/end */
  endVoiceRoom: (projectId: string, roomId: string) =>
    post<VoiceRoom>(`${base(projectId)}/voice-rooms/${roomId}/end`, 'Failed to end voice room'),

  /** POST /voice-rooms/:roomId/transfer-host {participant_id} → new host participant */
  transferVoiceHost: (projectId: string, roomId: string, participantId: string) =>
    post<LiveParticipant>(`${base(projectId)}/voice-rooms/${roomId}/transfer-host`, 'Failed to transfer host',
      { participant_id: participantId }),

  /** GET /voice-rooms/:roomId/participants?voice_role=&status=&limit=&offset= */
  listVoiceParticipants: (projectId: string, roomId: string, query: ParticipantListQuery = {}) =>
    getPage<LiveParticipant>(`${base(projectId)}/voice-rooms/${roomId}/participants`, 'Failed to load voice participants', query),

  /** POST /voice-rooms/:roomId/participants/:participantId/<host action> → participant */
  voiceAction: (projectId: string, roomId: string, participantId: string, action: VoiceHostAction) =>
    post<LiveParticipant>(
      `${base(projectId)}/voice-rooms/${roomId}/participants/${participantId}/${action}`,
      `Failed to ${action.replace(/-/g, ' ')}`,
    ),

  recording: (project: string, id: string) =>
    get<{ recording: boolean; paused: boolean; partial: boolean }>(
      `${sess(project, id)}/recording`, 'Failed to load recording status'),
  recordingAction: (project: string, id: string, action: 'start' | 'pause' | 'resume' | 'stop') =>
    api.post<ApiResponse<unknown>>(`${sess(project, id)}/recording/${action}`, {}, {
      // Stop flushes the encoder and uploads private tracks before returning.
      timeout: action === 'stop' ? 120_000 : 30_000,
    }).then(({ data }) => unwrap(data, 'Recording command failed')),
  processingJobs: (project: string, id: string) =>
    get<{ id: string; job_type: string; state: string }[] | null>(
      `${sess(project, id)}/jobs`, 'Failed to load processing jobs').then(rows => rows ?? []),

  listE2EEKeys: (projectId: string, sessionId: string) =>
    get<(E2EEKey)[] | null>(
      `${sess(projectId, sessionId)}/e2ee/keys`, 'Failed to load keys',
    ).then(rows => ({ keys: rows ?? [], total: rows?.length ?? 0 })),

  listRtmpSources: (projectId: string, sessionId: string) =>
    get<(RtmpSource)[] | null>(
      `${sess(projectId, sessionId)}/rtmp-sources`, 'Failed to load sources',
    ).then(rows => ({ sources: rows ?? [], total: rows?.length ?? 0 })),

  listAIJobs: (projectId: string, sessionId: string) =>
    get<(AIJob)[] | null>(
      `${sess(projectId, sessionId)}/ai-jobs`, 'Failed to load jobs',
    ).then(rows => ({ jobs: rows ?? [], total: rows?.length ?? 0 })),

  listSipLegs: (projectId: string, sessionId: string) =>
    get<(Omit<SipLeg, 'phone_number_masked'> & { phone_number: string })[] | null>(
      `${sess(projectId, sessionId)}/sip/legs`, 'Failed to load legs',
    ).then(rows => ({ legs: (rows ?? []).map(({ id, session_id, direction, state, carrier_provider, created_at, updated_at, phone_number }) => ({
        id, session_id, direction, state, carrier_provider, created_at, updated_at,
        phone_number_masked: '••••' + (phone_number.length > 4 ? phone_number.slice(-4) : ''),
      })), total: rows?.length ?? 0 })),

};
