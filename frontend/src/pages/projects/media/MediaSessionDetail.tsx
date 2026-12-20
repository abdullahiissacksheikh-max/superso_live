import { storageEnabled } from '../../../storageAvailability';
import { Fragment, useState, useEffect, useCallback, useMemo, useRef } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { mediaService } from '../../../services/media.service';
import { useMediaEvents } from '../../../hooks/useMediaEvents';
import type {
  AIJob,
  AttendanceRecord,
  E2EEKey,
  LiveParticipant,
  LiveSession,
  LiveTrack,
  ModerationAction,
  ParticipantAttendanceSummary,
  ParticipantStatus,
  PermissionAuditEntry,
  PermissionRequest,
  RtmpSource,
  SessionEvent,
  SipLeg,
  SpeakerQueueEntry,
  UpdateSessionRequest,
} from '../../../types/media.types';
import {
  card, cardLabel, dangerBtn, emptyCell, EmptyState, ErrBanner, errorText, formatDate,
  formatDuration, formatTime, ghostBtn, InfoRow, inputStyle, LiveFeedBadge, Loader, ModerationPanel,
  NoticeBar, Pagination, ParticipantFacts, participantName, Pill, primaryBtn, SidePanel, smallBtn,
  StatCard, StatusBadge, tableWrap, td, th, TracksTable, type Notice,
} from './shared';
import { useLatestOnly, useMediaAction } from './useMediaAction';

type Tab =
  | 'overview' | 'settings' | 'participants' | 'speakers' | 'queue'
  | 'requests' | 'permission-audit' | 'attendance' | 'timeline' | 'tracks' | 'f12';

const TABS: { id: Tab; label: string }[] = [
  { id: 'overview', label: 'Overview' },
  { id: 'settings', label: 'Settings' },
  { id: 'participants', label: 'Participants' },
  { id: 'speakers', label: 'Active Speakers' },
  { id: 'queue', label: 'Speaker Queue' },
  { id: 'requests', label: 'Permission Requests' },
  { id: 'permission-audit', label: 'Permission Audit' },
  { id: 'attendance', label: 'Attendance' },
  { id: 'timeline', label: 'Timeline' },
  { id: 'tracks', label: 'Tracks' },
  { id: 'f12', label: storageEnabled ? 'Recording / E2EE / RTMP / AI / SIP' : 'E2EE / RTMP / AI / SIP' },
];

type TabProps = { projectId: string; session: LiveSession; refreshKey: number; names: Map<string, LiveParticipant> };

export default function MediaSessionDetailPage() {
  const { id, sessionId } = useParams<{ id: string; sessionId: string }>();
  const navigate = useNavigate();
  const [session, setSession] = useState<LiveSession | null>(null);
  const [tab, setTab] = useState<Tab>('overview');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const action = useMediaAction();
  const sessionReads = useLatestOnly();
  const nameReads = useLatestOnly();
  const [refreshKey, setRefreshKey] = useState(0);
  const [names, setNames] = useState<Map<string, LiveParticipant>>(new Map());

  const loadSession = useCallback(() => {
    if (!id || !sessionId) return;
    const current = sessionReads.begin(); // a slower, older read never overwrites a newer one
    mediaService.getSession(id, sessionId)
      .then((s) => { if (current()) { setSession(s); setError(null); } })
      .catch((e) => setError(errorText(e, 'Failed to load session')))
      .finally(() => setLoading(false));
  }, [id, sessionId]);

  // Participant index for name resolution in queue/attendance/requests/tracks.
  const loadNames = useCallback(() => {
    if (!id || !sessionId) return;
    const current = nameReads.begin();
    mediaService.listSessionParticipants(id, sessionId, { limit: 200 })
      .then((r) => { if (current()) setNames(new Map(r.items.map((p) => [p.id, p]))); })
      .catch(() => { /* names are cosmetic; tabs surface their own errors */ });
  }, [id, sessionId]);

  useEffect(() => { setLoading(true); loadSession(); loadNames(); }, [loadSession, loadNames]);

  const feed = useMediaEvents(id, sessionId, (e) => {
    if (e.event.startsWith('session_') || e.event === 'host_left' || e.event === 'host_returned' || e.event === 'room_empty') loadSession();
    loadNames();
    setRefreshKey((k) => k + 1);
  }, { enabled: !!session && session.status !== 'archived' });

  // Session lifecycle: one operation at a time, "Saving…" on the pending
  // control, the server's session replaces the local one (useMediaAction).
  const act = (key: string, label: string, fn: () => Promise<LiveSession>, confirmText?: string) =>
    action.run(key, label, fn, { confirm: confirmText, onSuccess: (s) => { sessionReads.begin(); setSession(s); } });

  const purge = () => {
    if (!id || !sessionId) return;
    void action.run('purge', 'Delete', () => mediaService.purgeSession(id, sessionId), {
      confirm: 'Permanently delete this session and all of its runtime records? This cannot be undone.',
      onSuccess: () => navigate(`/dashboard/projects/${id}/media/sessions`),
      successText: () => null,
    });
  };

  if (loading) return <Loader />;
  if (error || !session || !id || !sessionId) {
    return (
      <div style={{ padding: 'clamp(16px, 3vw, 32px)' }}>
        <button onClick={() => navigate(`/dashboard/projects/${id}/media/sessions`)} style={ghostBtn}>← Back to Sessions</button>
        <div style={{ marginTop: 16 }}><ErrBanner msg={error ?? 'Session not found'} /></div>
      </div>
    );
  }

  const st = session.status;
  const base = `/dashboard/projects/${id}/media`;
  const tabProps: TabProps = { projectId: id, session, refreshKey, names };

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', maxWidth: 1200 }}>
      <button onClick={() => navigate(`${base}/sessions`)} style={ghostBtn}>← Back to Sessions</button>

      <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', gap: 16, flexWrap: 'wrap', marginTop: 16, marginBottom: 16 }}>
        <div style={{ minWidth: 0 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap' }}>
            <h2 style={{ fontSize: 'var(--text-2xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>{session.title}</h2>
            <StatusBadge status={st} />
            <LiveFeedBadge feed={feed} />
          </div>
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginTop: 4 }}>
            {session.type} · {session.session_mode} · {session.visibility}
            {session.voice_room && ' · voice room'}
            {session.room_locked && ' · locked'}
            {session.waiting_room && ' · waiting room'}
            {session.ended_reason && ` · ended: ${session.ended_reason}`}
          </p>
        </div>
        <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
          <button style={ghostBtn} onClick={() => navigate(`${base}/waiting-queue?session_id=${session.id}`)}>Waiting room →</button>
          <button style={ghostBtn} onClick={() => navigate(`${base}/breakout-rooms?session_id=${session.id}`)}>Breakout rooms →</button>
          {session.voice_room && <button style={ghostBtn} onClick={() => navigate(`${base}/voice-rooms/${session.id}`)}>Voice room view →</button>}
          {(st === 'scheduled' || st === 'waiting') && (
            <button disabled={action.busy} style={primaryBtn} onClick={() => act('start', 'Start', () => mediaService.startSession(id, sessionId))}>{action.label('start', 'Start')}</button>
          )}
          {(st === 'live' || st === 'waiting') && (
            <button disabled={action.busy} style={dangerBtn} onClick={() => act('end', 'End', () => mediaService.endSession(id, sessionId), 'End this session for everyone?')}>{action.label('end', 'End')}</button>
          )}
          {(st === 'scheduled' || st === 'waiting') && (
            <button disabled={action.busy} style={dangerBtn} onClick={() => act('cancel', 'Cancel', () => mediaService.cancelSession(id, sessionId), 'Cancel this session?')}>{action.label('cancel', 'Cancel')}</button>
          )}
          {(st === 'ended' || st === 'cancelled') && (
            <button disabled={action.busy} style={ghostBtn} onClick={() => act('archive', 'Archive', () => mediaService.archiveSession(id, sessionId))}>{action.label('archive', 'Archive')}</button>
          )}
          {(st === 'ended' || st === 'cancelled' || st === 'archived') && (
            <button disabled={action.busy} style={dangerBtn} onClick={purge}>{action.label('purge', 'Delete permanently')}</button>
          )}
        </div>
      </div>

      <NoticeBar notice={action.notice} onDismiss={() => action.setNotice(null)} />

      <div style={{ display: 'flex', gap: 2, marginBottom: 24, borderBottom: '1px solid var(--border-default)', overflowX: 'auto' }}>
        {TABS.map((t) => (
          <button
            key={t.id}
            onClick={() => setTab(t.id)}
            style={{
              padding: '8px 14px', border: 'none', background: 'none', cursor: 'pointer', whiteSpace: 'nowrap',
              fontSize: 'var(--text-sm)', fontWeight: tab === t.id ? 'var(--font-semibold)' : 'var(--font-normal)',
              color: tab === t.id ? 'var(--accent)' : 'var(--text-secondary)',
              borderBottom: tab === t.id ? '2px solid var(--accent)' : '2px solid transparent', marginBottom: -1,
            }}
          >
            {t.label}
          </button>
        ))}
      </div>

      {tab === 'overview' && <OverviewTab session={session} />}
      {tab === 'settings' && <SettingsTab projectId={id} session={session} onSaved={setSession} />}
      {tab === 'participants' && <ParticipantsTab {...tabProps} />}
      {tab === 'speakers' && <SpeakersTab {...tabProps} />}
      {tab === 'queue' && <SpeakerQueueTab {...tabProps} />}
      {tab === 'requests' && <RequestsTab {...tabProps} />}
      {tab === 'permission-audit' && <PermissionAuditTab {...tabProps} />}
      {tab === 'attendance' && <AttendanceTab {...tabProps} />}
      {tab === 'timeline' && <TimelineTab {...tabProps} />}
      {tab === 'tracks' && <TracksTab {...tabProps} />}
      {tab === 'f12' && <F12Tab key={id + session.id} {...tabProps} />}
    </div>
  );
}

// ── Overview ─────────────────────────────────────────────────────────────────

function OverviewTab({ session: s }: { session: LiveSession }) {
  return (
    <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(200px, 1fr))', gap: 16 }}>
      <StatCard label="Total Participants" value={s.total_participants} />
      <StatCard label="Peak Participants" value={s.peak_participants} />
      <StatCard label="Peak Publishers" value={s.peak_publishers} />
      <StatCard label="Duration" value={formatDuration(s.duration_sec)} />
      <StatCard label="Max Participants" value={s.max_participants || '∞'} />
      <StatCard label="Max Publishers" value={s.max_publishers || '∞'} />
      <div style={{ gridColumn: '1/-1', ...card }}>
        <div style={cardLabel}>Details</div>
        <InfoRow label="Session ID" value={s.id} mono />
        {s.description && <InfoRow label="Description" value={s.description} />}
        {s.topic && <InfoRow label="Topic" value={s.topic} />}
        {s.join_token && <InfoRow label="Join token" value={s.join_token} mono />}
        {s.host_participant_id && <InfoRow label="Host participant" value={s.host_participant_id} mono />}
        <InfoRow label="Guests allowed" value={s.guest_allowed ? 'Yes' : 'No'} />
        <InfoRow label="Screen share" value={s.screen_share_enabled ? 'Enabled' : 'Disabled'} />
        <InfoRow label="Self-unmute" value={s.allow_self_unmute ? 'Allowed' : 'Not allowed'} />
        <InfoRow label="Attendance" value={s.attendance_enabled ? 'Recorded' : 'Off'} />
        <InfoRow label="Host leave timeout" value={s.host_leave_timeout_sec ? `${s.host_leave_timeout_sec}s` : 'Disabled'} />
        {s.host_left_at && <InfoRow label="Host left at" value={formatDate(s.host_left_at)} />}
        {s.scheduled_at && <InfoRow label="Scheduled" value={formatDate(s.scheduled_at)} />}
        {s.started_at && <InfoRow label="Started" value={formatDate(s.started_at)} />}
        {s.ended_at && <InfoRow label="Ended" value={formatDate(s.ended_at)} />}
        {s.archived_at && <InfoRow label="Archived" value={formatDate(s.archived_at)} />}
        <InfoRow label="Created" value={formatDate(s.created_at)} />
      </div>
    </div>
  );
}

// ── Settings (PATCH /sessions/:id) ───────────────────────────────────────────

function SettingsTab({ projectId, session, onSaved }: { projectId: string; session: LiveSession; onSaved: (s: LiveSession) => void }) {
  const initial = useMemo(() => ({
    title: session.title,
    description: session.description ?? '',
    topic: session.topic ?? '',
    room_locked: session.room_locked,
    waiting_room: session.waiting_room,
    guest_allowed: session.guest_allowed,
    screen_share_enabled: session.screen_share_enabled,
    allow_self_unmute: session.allow_self_unmute,
    max_publishers: session.max_publishers,
    max_participants: session.max_participants,
    host_leave_timeout_sec: session.host_leave_timeout_sec,
  }), [session]);
  const [form, setForm] = useState(initial);
  const [saving, setSaving] = useState(false);
  const [notice, setNotice] = useState<Notice>(null);
  // A live session is refreshed by events while the host may be editing.
  // Re-sync only the fields the host has NOT changed, so a refresh never
  // silently discards unsaved edits (previously the whole form was reset).
  const lastInitial = useRef(initial);
  useEffect(() => {
    const prev = lastInitial.current;
    lastInitial.current = initial;
    setForm((f) => {
      const next = { ...initial };
      (Object.keys(f) as (keyof typeof f)[]).forEach((k) => {
        if (f[k] !== prev[k]) (next as Record<string, unknown>)[k] = f[k];
      });
      return next;
    });
  }, [initial]);

  const terminal = ['ended', 'cancelled', 'archived'].includes(session.status);

  const save = async () => {
    const diff: UpdateSessionRequest = {};
    (Object.keys(form) as (keyof typeof form)[]).forEach((k) => {
      if (form[k] !== initial[k]) (diff as Record<string, unknown>)[k] = form[k];
    });
    if (Object.keys(diff).length === 0) { setNotice({ kind: 'ok', text: 'Nothing to save' }); return; }
    setSaving(true); setNotice(null);
    try {
      onSaved(await mediaService.updateSession(projectId, session.id, diff));
      setNotice({ kind: 'ok', text: 'Session updated' });
    } catch (e) {
      setNotice({ kind: 'err', text: errorText(e, 'Update failed') });
    } finally { setSaving(false); }
  };

  const toggle = (k: 'room_locked' | 'waiting_room' | 'guest_allowed' | 'screen_share_enabled' | 'allow_self_unmute', label: string) => (
    <label style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', cursor: terminal ? 'default' : 'pointer' }}>
      <input type="checkbox" disabled={terminal} checked={form[k]} onChange={(e) => setForm({ ...form, [k]: e.target.checked })} />
      {label}
    </label>
  );
  const num = (k: 'max_publishers' | 'max_participants' | 'host_leave_timeout_sec', label: string, hint: string) => (
    <label style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
      {label}
      <input type="number" min={0} disabled={terminal} value={form[k]} onChange={(e) => setForm({ ...form, [k]: Number(e.target.value) })} style={{ ...inputStyle, width: 160 }} />
      <span>{hint}</span>
    </label>
  );
  const text = (k: 'title' | 'description' | 'topic', label: string) => (
    <label style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
      {label}
      <input disabled={terminal} value={form[k]} onChange={(e) => setForm({ ...form, [k]: e.target.value })} style={{ ...inputStyle, width: '100%' }} />
    </label>
  );

  return (
    <div style={{ maxWidth: 640, display: 'flex', flexDirection: 'column', gap: 16 }}>
      {terminal && <p style={{ margin: 0, fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>This session is {session.status}; its configuration can no longer be changed.</p>}
      <NoticeBar notice={notice} onDismiss={() => setNotice(null)} />
      {text('title', 'Title')}
      {text('description', 'Description')}
      {text('topic', 'Topic')}
      <div style={{ ...card, display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(220px, 1fr))', gap: 10 }}>
        {toggle('room_locked', 'Room locked (non-privileged joins refused)')}
        {toggle('waiting_room', 'Waiting room')}
        {toggle('guest_allowed', 'Guests allowed')}
        {toggle('screen_share_enabled', 'Screen share enabled')}
        {toggle('allow_self_unmute', 'Allow self-unmute')}
      </div>
      <div style={{ display: 'flex', gap: 16, flexWrap: 'wrap' }}>
        {num('max_publishers', 'Max publishers', '0 = project limit')}
        {num('max_participants', 'Max participants', '0 = project limit')}
        {num('host_leave_timeout_sec', 'Host leave timeout (s)', '0 disables auto-end')}
      </div>
      {!terminal && (
        <div style={{ display: 'flex', gap: 8 }}>
          <button onClick={save} disabled={saving} style={primaryBtn}>{saving ? 'Saving…' : 'Save changes'}</button>
          <button onClick={() => setForm(initial)} disabled={saving} style={ghostBtn}>Reset</button>
        </div>
      )}
    </div>
  );
}

// ── Participants + moderation ────────────────────────────────────────────────

const P_LIMIT = 50;

function ParticipantsTab({ projectId, session, refreshKey }: TabProps) {
  const [items, setItems] = useState<LiveParticipant[]>([]);
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const [status, setStatus] = useState<ParticipantStatus | ''>('');
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [selectedId, setSelectedId] = useState<string | null>(null);

  const load = useCallback(() => {
    mediaService.listSessionParticipants(projectId, session.id, { limit: P_LIMIT, offset, status })
      .then((r) => { setItems(r.items); setTotal(r.total); setError(null); })
      .catch((e) => setError(errorText(e)))
      .finally(() => setLoading(false));
  }, [projectId, session.id, offset, status]);

  useEffect(() => { load(); }, [load, refreshKey]);

  const selected = items.find((p) => p.id === selectedId) ?? null;

  return (
    <div style={{ display: 'flex', gap: 20, alignItems: 'flex-start', flexWrap: 'wrap' }}>
      <div style={{ flex: 1, minWidth: 'min(100%, 320px)' }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 12, gap: 8, flexWrap: 'wrap' }}>
          <select value={status} onChange={(e) => { setStatus(e.target.value as ParticipantStatus | ''); setOffset(0); }} style={{ ...inputStyle, width: 160 }}>
            <option value="">All statuses</option>
            {(['joined', 'ready', 'waiting', 'left', 'kicked', 'banned'] as ParticipantStatus[]).map((s) => <option key={s} value={s}>{s}</option>)}
          </select>
          <button onClick={load} style={ghostBtn}>Refresh</button>
        </div>
        {error && <ErrBanner msg={error} />}
        <div style={tableWrap}>
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead><tr style={{ backgroundColor: 'var(--bg-tertiary)' }}>
              {['Participant', 'Role', 'State', 'Media', 'Status', 'Joined'].map((h) => <th key={h} style={th}>{h}</th>)}
            </tr></thead>
            <tbody>
              {loading ? <tr><td colSpan={6} style={emptyCell}>Loading…</td></tr>
                : items.length === 0 ? <tr><td colSpan={6} style={emptyCell}>No participants.</td></tr>
                : items.map((p) => (
                  <tr key={p.id} onClick={() => setSelectedId(p.id === selectedId ? null : p.id)}
                    style={{ borderTop: '1px solid var(--border-default)', cursor: 'pointer', backgroundColor: p.id === selectedId ? 'var(--bg-tertiary)' : undefined }}>
                    <td style={td}>
                      <div style={{ color: 'var(--text-primary)' }}>{participantName(p)} {p.is_host && <Pill label="host" color="#a855f7" />}</div>
                      {p.email && <div style={{ fontSize: 10, color: 'var(--text-tertiary)' }}>{p.email}</div>}
                    </td>
                    <td style={td}>{p.classroom_role}{p.voice_role ? ` · ${p.voice_role}` : ''}</td>
                    <td style={td}>{p.participant_state}{p.request_type ? ` · req ${p.request_type}` : ''}</td>
                    <td style={{ ...td, fontSize: 11 }}>
                      cam {p.camera_enabled ? 'on' : 'off'} · mic {p.force_muted ? 'force-muted' : p.is_muted ? 'muted' : p.microphone_enabled ? 'on' : 'off'}
                      {p.screen_share_active ? ' · screen' : ''}{p.is_speaking ? ' · speaking' : ''}
                    </td>
                    <td style={td}>{p.status}</td>
                    <td style={{ ...td, fontSize: 11 }}>{formatTime(p.joined_at)}</td>
                  </tr>
                ))}
            </tbody>
          </table>
        </div>
        <Pagination offset={offset} limit={P_LIMIT} total={total} onChange={setOffset} />
      </div>
      {selected && (
        <SidePanel title={participantName(selected)} subtitle={`${selected.status} · ${selected.classroom_role}`} onClose={() => setSelectedId(null)}>
          <ModerationPanel projectId={projectId} participant={selected}
            onUpdated={(u) => setItems((prev) => prev.map((x) => (x.id === u.id ? u : x)))} />
          <div style={{ marginTop: 16 }}><ParticipantFacts p={selected} /></div>
        </SidePanel>
      )}
    </div>
  );
}

// ── Active speakers ──────────────────────────────────────────────────────────

function SpeakersTab({ projectId, session, refreshKey }: TabProps) {
  const [speakers, setSpeakers] = useState<LiveParticipant[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const load = useCallback(() => {
    mediaService.getActiveSpeakers(projectId, session.id)
      .then((r) => { setSpeakers(r.speakers); setError(null); })
      .catch((e) => setError(errorText(e)))
      .finally(() => setLoading(false));
  }, [projectId, session.id]);
  useEffect(() => { load(); }, [load, refreshKey]);

  if (loading) return <Loader />;
  return (
    <div>
      {error && <ErrBanner msg={error} />}
      {speakers.length === 0 ? <EmptyState msg="No active speakers right now." /> : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
          {speakers.map((p) => (
            <div key={p.id} style={{ ...card, display: 'flex', alignItems: 'center', gap: 12 }}>
              <span style={{ width: 8, height: 8, borderRadius: '50%', backgroundColor: p.is_speaking ? '#16a34a' : 'var(--border-default)' }} />
              <div style={{ flex: 1 }}>
                <div style={{ fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>{participantName(p)}</div>
                <div style={{ fontSize: 11, color: 'var(--text-tertiary)' }}>{p.classroom_role} · {p.is_speaking ? 'speaking' : 'idle'}{p.last_spoke_at ? ` · last spoke ${formatTime(p.last_spoke_at)}` : ''}</div>
              </div>
              {p.audio_level != null && <span style={{ fontSize: 11, color: '#16a34a' }}>level {p.audio_level.toFixed(0)}</span>}
              <span style={{ fontSize: 11, color: 'var(--text-tertiary)' }}>{formatDuration(p.total_spoke_sec)}</span>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

// ── Speaker queue ────────────────────────────────────────────────────────────

function SpeakerQueueTab({ projectId, session, refreshKey, names }: TabProps) {
  const [entries, setEntries] = useState<SpeakerQueueEntry[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const action = useMediaAction();
  const reads = useLatestOnly();
  const busy = action.pending;
  const [priorities, setPriorities] = useState<Record<string, number>>({});
  const [addPid, setAddPid] = useState('');
  const [addReason, setAddReason] = useState('');

  const load = useCallback(() => {
    const current = reads.begin();
    mediaService.getSpeakerQueue(projectId, session.id)
      .then((q) => { if (current()) { setEntries(q.entries); setError(null); } })
      .catch((e) => setError(errorText(e)))
      .finally(() => setLoading(false));
  }, [projectId, session.id]);
  useEffect(() => { load(); }, [load, refreshKey]);

  const run = (key: string, label: string, fn: () => Promise<unknown>) =>
    action.run(key, label, fn, { onSuccess: () => load() });

  const queued = new Set(entries.map((e) => e.participant_id));
  const candidates = [...names.values()].filter((p) => !queued.has(p.id) && (p.status === 'joined' || p.status === 'ready'));

  if (loading) return <Loader />;
  return (
    <div>
      {error && <ErrBanner msg={error} />}
      <NoticeBar notice={action.notice} onDismiss={() => action.setNotice(null)} />
      <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', marginBottom: 16, alignItems: 'center' }}>
        <button style={primaryBtn} disabled={busy !== null || !entries.some((e) => e.status === 'waiting')}
          onClick={() => run('next', 'Promote next', () => mediaService.promoteSpeaker(projectId, session.id))}>{action.label('next', 'Promote next')}</button>
        <button style={ghostBtn} onClick={load}>Refresh</button>
        <span style={{ flex: 1 }} />
        <select value={addPid} onChange={(e) => setAddPid(e.target.value)} style={{ ...inputStyle, minWidth: 'min(100%, 200px)' }}>
          <option value="">Add participant to queue…</option>
          {candidates.map((p) => <option key={p.id} value={p.id}>{participantName(p)}</option>)}
        </select>
        <input value={addReason} onChange={(e) => setAddReason(e.target.value)} placeholder="Reason (optional)" style={{ ...inputStyle, width: 180 }} />
        <button style={ghostBtn} disabled={!addPid || busy !== null}
          onClick={() => run('add', 'Enqueue', async () => { await mediaService.enqueueSpeaker(projectId, session.id, addPid, addReason.trim() || undefined); setAddPid(''); setAddReason(''); })}>{action.label('add', 'Add')}</button>
      </div>
      <div style={tableWrap}>
        <table style={{ width: '100%', borderCollapse: 'collapse' }}>
          <thead><tr style={{ backgroundColor: 'var(--bg-tertiary)' }}>
            {['#', 'Participant', 'Status', 'Reason', 'Priority', 'Since', 'Actions'].map((h) => <th key={h} style={th}>{h}</th>)}
          </tr></thead>
          <tbody>
            {entries.length === 0 ? <tr><td colSpan={7} style={emptyCell}>The speaker queue is empty.</td></tr> : entries.map((e) => (
              <tr key={e.id} style={{ borderTop: '1px solid var(--border-default)' }}>
                <td style={td}>{e.position}</td>
                <td style={{ ...td, color: 'var(--text-primary)' }}>{participantName(names.get(e.participant_id) ?? { id: e.participant_id, is_guest: false })}</td>
                <td style={td}><Pill label={e.status} color={e.status === 'speaking' ? '#16a34a' : '#f59e0b'} /></td>
                <td style={td}>{e.reason ?? '—'}</td>
                <td style={td}>
                  <div style={{ display: 'flex', gap: 4, alignItems: 'center' }}>
                    <input type="number" value={priorities[e.id] ?? e.priority} onChange={(ev) => setPriorities({ ...priorities, [e.id]: Number(ev.target.value) })} style={{ ...inputStyle, width: 64, height: 26 }} />
                    <button style={smallBtn()} disabled={busy !== null || (priorities[e.id] ?? e.priority) === e.priority}
                      onClick={() => run(`${e.id}:priority`, 'Set priority', () => mediaService.setSpeakerPriority(projectId, session.id, e.id, priorities[e.id] ?? e.priority))}>{action.label(`${e.id}:priority`, 'Set')}</button>
                  </div>
                </td>
                <td style={{ ...td, fontSize: 11 }}>{formatTime(e.started_at ?? e.created_at)}</td>
                <td style={td}>
                  <div style={{ display: 'flex', gap: 4, flexWrap: 'wrap' }}>
                    {e.status === 'waiting' && <button style={smallBtn('primary')} disabled={busy !== null}
                      onClick={() => run(`${e.id}:promote`, 'Promote', () => mediaService.promoteSpeaker(projectId, session.id, e.id))}>{action.label(`${e.id}:promote`, 'Promote')}</button>}
                    {e.status === 'speaking' && <button style={smallBtn('warn')} disabled={busy !== null}
                      onClick={() => run(`${e.id}:end`, 'End turn', () => mediaService.endSpeakerTurn(projectId, session.id, e.id))}>{action.label(`${e.id}:end`, 'End turn')}</button>}
                    <button style={smallBtn('danger')} disabled={busy !== null}
                      onClick={() => run(`${e.id}:remove`, 'Remove', () => mediaService.removeSpeakerEntry(projectId, session.id, e.id))}>{action.label(`${e.id}:remove`, 'Remove')}</button>
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

// ── Permission requests ──────────────────────────────────────────────────────

const REQUEST_ACTIONS: Record<string, [ModerationAction, ModerationAction] | null> = {
  camera: ['approve-camera', 'reject-camera'],
  microphone: ['approve-microphone', 'reject-microphone'],
  screen: ['approve-screen', 'reject-screen'],
  stage: ['approve-stage', 'reject-stage'],
  speaking: null, // no dedicated host decision route exists for "speaking" requests
};

function RequestsTab({ projectId, session, refreshKey, names }: TabProps) {
  const [requests, setRequests] = useState<PermissionRequest[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const action = useMediaAction();
  const reads = useLatestOnly();
  const busy = action.pending;

  const load = useCallback(() => {
    const current = reads.begin();
    mediaService.listPermissionRequests(projectId, session.id)
      .then((r) => { if (current()) { setRequests(r.requests); setError(null); } })
      .catch((e) => setError(errorText(e)))
      .finally(() => setLoading(false));
  }, [projectId, session.id]);
  useEffect(() => { load(); }, [load, refreshKey]);

  const decide = (r: PermissionRequest, act: ModerationAction) =>
    action.run(`${r.id}:${act}`, act, () => mediaService.moderateParticipant(projectId, session.id, r.participant_id, act), {
      onSuccess: () => load(),
      successText: () => `${act} applied`,
    });

  if (loading) return <Loader />;
  return (
    <div>
      {error && <ErrBanner msg={error} />}
      <NoticeBar notice={action.notice} onDismiss={() => action.setNotice(null)} />
      <div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: 12 }}><button style={ghostBtn} onClick={load}>Refresh</button></div>
      <div style={tableWrap}>
        <table style={{ width: '100%', borderCollapse: 'collapse' }}>
          <thead><tr style={{ backgroundColor: 'var(--bg-tertiary)' }}>
            {['Participant', 'Type', 'Reason', 'Requested', 'Decision'].map((h) => <th key={h} style={th}>{h}</th>)}
          </tr></thead>
          <tbody>
            {requests.length === 0 ? <tr><td colSpan={5} style={emptyCell}>No pending permission requests.</td></tr> : requests.map((r) => {
              const acts = REQUEST_ACTIONS[r.request_type];
              return (
                <tr key={r.id} style={{ borderTop: '1px solid var(--border-default)' }}>
                  <td style={{ ...td, color: 'var(--text-primary)' }}>{participantName(names.get(r.participant_id) ?? { id: r.participant_id, is_guest: false })}</td>
                  <td style={td}><Pill label={r.request_type} /></td>
                  <td style={td}>{r.reason ?? '—'}</td>
                  <td style={{ ...td, fontSize: 11 }}>{formatTime(r.created_at)}</td>
                  <td style={td}>
                    {acts ? (
                      <div style={{ display: 'flex', gap: 4 }}>
                        <button style={smallBtn('primary')} disabled={busy !== null} onClick={() => decide(r, acts[0])}>{action.label(`${r.id}:${acts[0]}`, 'Approve')}</button>
                        <button style={smallBtn('danger')} disabled={busy !== null} onClick={() => decide(r, acts[1])}>{action.label(`${r.id}:${acts[1]}`, 'Reject')}</button>
                      </div>
                    ) : <span style={{ fontSize: 11, color: 'var(--text-tertiary)' }}>No host action for this type</span>}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </div>
  );
}

// ── Permission audit ─────────────────────────────────────────────────────────

function PermissionAuditTab({ projectId, session, refreshKey, names }: TabProps) {
  const LIMIT = 50;
  const [items, setItems] = useState<PermissionAuditEntry[]>([]);
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [open, setOpen] = useState<string | null>(null);

  useEffect(() => {
    mediaService.listPermissionAudit(projectId, session.id, { limit: LIMIT, offset })
      .then((r) => { setItems(r.items); setTotal(r.total); setError(null); })
      .catch((e) => setError(errorText(e)))
      .finally(() => setLoading(false));
  }, [projectId, session.id, offset, refreshKey]);

  if (loading) return <Loader />;
  return (
    <div>
      {error && <ErrBanner msg={error} />}
      <div style={tableWrap}>
        <table style={{ width: '100%', borderCollapse: 'collapse' }}>
          <thead><tr style={{ backgroundColor: 'var(--bg-tertiary)' }}>
            {['Time', 'Participant', 'Action', 'Changed by', 'Reason', ''].map((h) => <th key={h} style={th}>{h}</th>)}
          </tr></thead>
          <tbody>
            {items.length === 0 ? <tr><td colSpan={6} style={emptyCell}>No permission changes recorded.</td></tr> : items.map((a) => (
              <Fragment key={a.id}>
                <tr style={{ borderTop: '1px solid var(--border-default)' }}>
                  <td style={{ ...td, fontSize: 11 }}>{formatDate(a.created_at)}</td>
                  <td style={td}>{participantName(names.get(a.participant_id) ?? { id: a.participant_id, is_guest: false })}</td>
                  <td style={{ ...td, fontFamily: 'monospace', color: 'var(--text-primary)' }}>{a.action}</td>
                  <td style={{ ...td, fontFamily: 'monospace', fontSize: 11 }}>{a.changed_by ? (names.has(a.changed_by) ? participantName(names.get(a.changed_by)) : a.changed_by.slice(0, 8)) : 'admin/system'}</td>
                  <td style={td}>{a.reason ?? '—'}</td>
                  <td style={td}><button style={smallBtn()} onClick={() => setOpen(open === a.id ? null : a.id)}>{open === a.id ? 'Hide' : 'Diff'}</button></td>
                </tr>
                {open === a.id && (
                  <tr><td colSpan={6} style={{ ...td, backgroundColor: 'var(--bg-tertiary)' }}>
                    <StateDiff before={a.previous_state} after={a.new_state} />
                  </td></tr>
                )}
              </Fragment>
            ))}
          </tbody>
        </table>
      </div>
      <Pagination offset={offset} limit={LIMIT} total={total} onChange={setOffset} />
    </div>
  );
}

function StateDiff({ before, after }: { before?: Record<string, unknown>; after?: Record<string, unknown> }) {
  const keys = Array.from(new Set([...Object.keys(before ?? {}), ...Object.keys(after ?? {})]));
  if (keys.length === 0) return <span style={{ fontSize: 11 }}>No snapshot.</span>;
  return (
    <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(220px, 1fr))', gap: 4, fontSize: 11, fontFamily: 'monospace' }}>
      {keys.map((k) => {
        const b = JSON.stringify(before?.[k]); const a = JSON.stringify(after?.[k]);
        return <span key={k} style={{ color: a !== b ? 'var(--accent)' : 'var(--text-tertiary)' }}>{k}: {b} → {a}</span>;
      })}
    </div>
  );
}

// ── Attendance ───────────────────────────────────────────────────────────────

function AttendanceTab({ projectId, session, refreshKey, names }: TabProps) {
  const LIMIT = 100;
  const [summary, setSummary] = useState<ParticipantAttendanceSummary[]>([]);
  const [events, setEvents] = useState<AttendanceRecord[]>([]);
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    Promise.all([
      mediaService.getAttendanceSummary(projectId, session.id),
      mediaService.listAttendanceEvents(projectId, session.id, { limit: LIMIT, offset }),
    ])
      .then(([s, e]) => { setSummary(s.summary); setEvents(e.items); setTotal(e.total); setError(null); })
      .catch((e) => setError(errorText(e)))
      .finally(() => setLoading(false));
  }, [projectId, session.id, offset, refreshKey]);

  const name = (pid: string) => participantName(names.get(pid) ?? { id: pid, is_guest: false });

  if (loading) return <Loader />;
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 24 }}>
      {error && <ErrBanner msg={error} />}
      {!session.attendance_enabled && <p style={{ margin: 0, fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>Attendance recording is disabled for this session.</p>}
      <div>
        <div style={{ ...cardLabel, marginBottom: 8 }}>Summary ({summary.length})</div>
        <div style={tableWrap}>
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead><tr style={{ backgroundColor: 'var(--bg-tertiary)' }}>
              {['Participant', 'Present', 'Joins', 'Total time', 'First joined', 'Last left'].map((h) => <th key={h} style={th}>{h}</th>)}
            </tr></thead>
            <tbody>
              {summary.length === 0 ? <tr><td colSpan={6} style={emptyCell}>No attendance recorded.</td></tr> : summary.map((s) => (
                <tr key={s.participant_id} style={{ borderTop: '1px solid var(--border-default)' }}>
                  <td style={{ ...td, color: 'var(--text-primary)' }}>{name(s.participant_id)}</td>
                  <td style={td}>{s.present ? <Pill label="present" color="#16a34a" /> : 'no'}</td>
                  <td style={td}>{s.join_count}</td>
                  <td style={td}>{formatDuration(s.total_duration_sec)}</td>
                  <td style={{ ...td, fontSize: 11 }}>{formatDate(s.first_joined_at)}</td>
                  <td style={{ ...td, fontSize: 11 }}>{formatDate(s.last_left_at)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
      <div>
        <div style={{ ...cardLabel, marginBottom: 8 }}>Events ({total})</div>
        <div style={tableWrap}>
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead><tr style={{ backgroundColor: 'var(--bg-tertiary)' }}>
              {['Time', 'Participant', 'Event', 'Duration'].map((h) => <th key={h} style={th}>{h}</th>)}
            </tr></thead>
            <tbody>
              {events.length === 0 ? <tr><td colSpan={4} style={emptyCell}>No attendance events.</td></tr> : events.map((e) => (
                <tr key={e.id} style={{ borderTop: '1px solid var(--border-default)' }}>
                  <td style={{ ...td, fontSize: 11 }}>{formatDate(e.created_at)}</td>
                  <td style={td}>{name(e.participant_id)}</td>
                  <td style={td}><Pill label={e.event} color={e.event === 'joined' || e.event === 'rejoined' ? '#16a34a' : 'var(--text-tertiary)'} /></td>
                  <td style={td}>{formatDuration(e.duration_sec)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <Pagination offset={offset} limit={LIMIT} total={total} onChange={setOffset} />
      </div>
    </div>
  );
}

// ── Timeline ─────────────────────────────────────────────────────────────────

function TimelineTab({ projectId, session, refreshKey, names }: TabProps) {
  const LIMIT = 100;
  const [items, setItems] = useState<SessionEvent[]>([]);
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    mediaService.getSessionTimeline(projectId, session.id, { limit: LIMIT, offset })
      .then((r) => { setItems(r.items); setTotal(r.total); setError(null); })
      .catch((e) => setError(errorText(e)))
      .finally(() => setLoading(false));
  }, [projectId, session.id, offset, refreshKey]);

  if (loading) return <Loader />;
  return (
    <div>
      {error && <ErrBanner msg={error} />}
      {items.length === 0 ? <EmptyState msg="No timeline events yet." /> : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
          {items.map((e) => (
            <div key={e.id} style={{ ...card, padding: '10px 14px' }}>
              <div style={{ display: 'flex', gap: 12, alignItems: 'baseline', flexWrap: 'wrap' }}>
                <span style={{ fontFamily: 'monospace', fontSize: 12, color: 'var(--text-primary)' }}>{e.event_type}</span>
                {e.participant_id && <span style={{ fontSize: 11, color: 'var(--text-secondary)' }}>{participantName(names.get(e.participant_id) ?? { id: e.participant_id, is_guest: false })}</span>}
                <span style={{ fontSize: 11, color: 'var(--text-tertiary)', marginLeft: 'auto' }}>{formatDate(e.created_at)}</span>
              </div>
              {e.data != null && typeof e.data === 'object' && Object.keys(e.data as object).length > 0 && (
                <pre style={{ margin: '6px 0 0', fontSize: 11, color: 'var(--text-secondary)', backgroundColor: 'var(--bg-tertiary)', borderRadius: 4, padding: '4px 8px', overflow: 'auto', maxHeight: 100 }}>
                  {JSON.stringify(e.data, null, 2)}
                </pre>
              )}
            </div>
          ))}
        </div>
      )}
      <Pagination offset={offset} limit={LIMIT} total={total} onChange={setOffset} />
    </div>
  );
}

// ── Tracks ───────────────────────────────────────────────────────────────────

function TracksTab({ projectId, session, refreshKey, names }: TabProps) {
  const LIMIT = 50;
  const [items, setItems] = useState<LiveTrack[]>([]);
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    mediaService.listSessionTracks(projectId, session.id, { limit: LIMIT, offset })
      .then((r) => { setItems(r.items); setTotal(r.total); setError(null); })
      .catch((e) => setError(errorText(e)))
      .finally(() => setLoading(false));
  }, [projectId, session.id, offset, refreshKey]);

  if (loading) return <Loader />;
  return (
    <div>
      {error && <ErrBanner msg={error} />}
      <TracksTable tracks={items} names={names} />
      <Pagination offset={offset} limit={LIMIT} total={total} onChange={setOffset} />
    </div>
  );
}

// ── F12 — E2EE / RTMP / AI / SIP ─────────────────────────────────────────────

type F12Color = string;

function f12Badge(state: string): { label: string; color: F12Color } {
  switch (state) {
    case 'live': case 'active': case 'connected': case 'completed': return { label: state, color: 'var(--color-success, #22c55e)' };
    case 'connecting': case 'pending': case 'dialing': case 'ringing': case 'running': return { label: state, color: 'var(--color-warn, #f59e0b)' };
    case 'error': case 'failed': return { label: state, color: 'var(--color-danger, #ef4444)' };
    default: return { label: state, color: 'var(--text-tertiary)' };
  }
}

function F12Badge({ state }: { state: string }) {
  const { label, color } = f12Badge(state);
  return <Pill label={label} color={color} />;
}

function SectionTitle({ title }: { title: string }) {
  return <div style={{ ...cardLabel, marginBottom: 8 }}>{title}</div>;
}

export function F12Tab({ projectId, session, refreshKey }: Pick<TabProps, 'projectId' | 'session' | 'refreshKey'>) {
  const sid = session.id;
  const action = useMediaAction();
  const [revision, reload] = useState(0);
  const [failed, setFailed] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);
  const [recording, setRecording] = useState<Awaited<ReturnType<typeof mediaService.recording>>>();
  const [jobs, setJobs] = useState<Awaited<ReturnType<typeof mediaService.processingJobs>>>([]);
  const [e2eeKeys, setE2eeKeys] = useState<E2EEKey[]>([]);
  const [rtmpSources, setRtmpSources] = useState<RtmpSource[]>([]);
  const [aiJobs, setAiJobs] = useState<AIJob[]>([]);
  const [sipLegs, setSipLegs] = useState<SipLeg[]>([]);

  useEffect(() => {
    let current = true;
    setLoading(true);
    Promise.allSettled([
      mediaService.listE2EEKeys(projectId, sid),
      mediaService.listRtmpSources(projectId, sid),
      mediaService.listAIJobs(projectId, sid),
      mediaService.listSipLegs(projectId, sid),
      storageEnabled ? mediaService.recording(projectId, sid) : undefined,
      storageEnabled ? mediaService.processingJobs(projectId, sid) : [],
    ]).then(results => {
      if (!current) return;
      const [keys, sources, ai, sip, status, processing] = results;
      setE2eeKeys(keys.status === 'fulfilled' ? keys.value.keys : []);
      setRtmpSources(sources.status === 'fulfilled' ? sources.value.sources : []);
      setAiJobs(ai.status === 'fulfilled' ? ai.value.jobs : []);
      setSipLegs(sip.status === 'fulfilled' ? sip.value.legs : []);
      setRecording(status.status === 'fulfilled' ? status.value : undefined);
      setJobs(processing.status === 'fulfilled' ? processing.value : []);
      setFailed(['E2EE', 'RTMP', 'AI', 'SIP', 'recording', 'processing'].filter((_, i) => results[i].status === 'rejected'));
      setLoading(false);
    });
    return () => { current = false; };
  }, [projectId, sid, refreshKey, revision]);

  const refresh = () => reload(n => n + 1);
  function command(op: 'start' | 'pause' | 'resume' | 'stop', label: string) {
    return <button style={smallBtn()} disabled={action.busy || loading || (op === 'start' && session.status !== 'live')}
      onClick={() => void action.run(op, label, () => mediaService.recordingAction(projectId, sid, op)).then(refresh)}>
      {action.label(op, label)}
    </button>;
  }
  if (loading) return <Loader />;

  const hasAny = e2eeKeys.length > 0 || rtmpSources.length > 0 || aiJobs.length > 0 || sipLegs.length > 0;

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 20 }}>
      {failed.length > 0 && <div role="alert">Could not load {failed.join(', ')}. <button onClick={refresh}>Retry</button></div>}
      {storageEnabled && <div style={card}>
        <SectionTitle title="Main room recording" />
        <button style={smallBtn()} disabled={action.busy} onClick={refresh}>Refresh status</button>
        <NoticeBar notice={action.notice} onDismiss={() => action.setNotice(null)} />
        {recording && <>
          <p>{recording.paused ? 'Paused' : recording.recording ? 'Recording' : 'Stopped'}{recording.partial && ' · Partial capture'}</p>
          <p>Only tracks with participant consent are included.</p>
          {recording.recording || recording.paused ? <>
            {recording.paused ? command('resume', 'Resume recording') : command('pause', 'Pause recording')}
            {command('stop', 'Stop recording')}
          </> : command('start', 'Start recording')}
        </>}
        {jobs.map(j => <p key={j.id}>{j.job_type} <F12Badge state={j.state} /></p>)}
      </div>}
      {!hasAny && !failed.length && <EmptyState msg="No E2EE keys, RTMP sources, AI jobs, or SIP legs for this session." />}

      {e2eeKeys.length > 0 && (
        <div style={card}>
          <SectionTitle title={`E2EE Public Keys — ${e2eeKeys.length} participant${e2eeKeys.length !== 1 ? 's' : ''} announced`} />
          <div style={tableWrap}>
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr>
                  <th style={th}>Participant</th>
                  <th style={th}>Epoch</th>
                  <th style={th}>Key ID</th>
                  <th style={th}>Announced</th>
                </tr>
              </thead>
              <tbody>
                {e2eeKeys.map((k) => (
                  <tr key={k.id}>
                    <td style={{ ...td, fontFamily: 'monospace', fontSize: 11 }}>{k.participant_id.slice(0, 8)}…</td>
                    <td style={td}>{k.epoch}</td>
                    <td style={{ ...td, fontFamily: 'monospace', fontSize: 11 }}>{k.id.slice(0, 8)}…</td>
                    <td style={td}>{formatDate(k.created_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {rtmpSources.length > 0 && (
        <div style={card}>
          <SectionTitle title="RTMP Ingest Sources" />
          <div style={tableWrap}>
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr>
                  <th style={th}>Name</th>
                  <th style={th}>Stream Key Prefix</th>
                  <th style={th}>State</th>
                  <th style={th}>Created</th>
                </tr>
              </thead>
              <tbody>
                {rtmpSources.map((s) => (
                  <tr key={s.id}>
                    <td style={td}>{s.name}</td>
                    <td style={{ ...td, fontFamily: 'monospace', fontSize: 11 }}>{s.stream_key_prefix}…</td>
                    <td style={td}><F12Badge state={s.state} /></td>
                    <td style={td}>{formatDate(s.created_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {aiJobs.length > 0 && (
        <div style={card}>
          <SectionTitle title="AI Processing Jobs" />
          <div style={tableWrap}>
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr>
                  <th style={th}>Purpose</th>
                  <th style={th}>Provider</th>
                  <th style={th}>State</th>
                  <th style={th}>Created</th>
                </tr>
              </thead>
              <tbody>
                {aiJobs.map((j) => (
                  <tr key={j.id}>
                    <td style={td}>{j.purpose}</td>
                    <td style={td}>{j.provider}</td>
                    <td style={td}><F12Badge state={j.state} /></td>
                    <td style={td}>{formatDate(j.created_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {sipLegs.length > 0 && (
        <div style={card}>
          <SectionTitle title="SIP / Telephony Legs" />
          <div style={tableWrap}>
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr>
                  <th style={th}>Phone</th>
                  <th style={th}>Direction</th>
                  <th style={th}>Provider</th>
                  <th style={th}>State</th>
                  <th style={th}>Created</th>
                </tr>
              </thead>
              <tbody>
                {sipLegs.map((l) => (
                  <tr key={l.id}>
                    <td style={{ ...td, fontFamily: 'monospace', fontSize: 11 }}>{l.phone_number_masked}</td>
                    <td style={td}>{l.direction}</td>
                    <td style={td}>{l.carrier_provider}</td>
                    <td style={td}><F12Badge state={l.state} /></td>
                    <td style={td}>{formatDate(l.created_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  );
}
