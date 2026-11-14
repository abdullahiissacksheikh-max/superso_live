import { Fragment, useState, useEffect, useCallback, useMemo, useRef } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { mediaService } from '../../../services/media.service';
import { useMediaEvents } from '../../../hooks/useMediaEvents';
import type {
  LiveParticipant, MediaAuditEntry, ParticipantStatus, SessionEvent, UpdateVoiceRoomRequest,
  VoiceHostAction, VoiceRole, VoiceRoom, VoiceRoomType,
} from '../../../types/media.types';
import {
  card, cardLabel, dangerBtn, decodeMetadata, emptyCell, EmptyState, ErrBanner, errorText, formatDate, formatDuration,
  formatTime, ghostBtn, InfoRow, inputStyle, LiveFeedBadge, Loader, NoticeBar, Pagination, ParticipantFacts,
  participantName, Pill, primaryBtn, SidePanel, smallBtn, StatCard, StatusBadge, tableWrap, td, th, type Notice,
} from './shared';
import { useLatestOnly, useMediaAction } from './useMediaAction';

type Tab = 'overview' | 'participants' | 'hands' | 'telemetry' | 'timeline' | 'audit';
const TABS: { id: Tab; label: string }[] = [
  { id: 'overview', label: 'Overview & Settings' },
  { id: 'participants', label: 'Participants' },
  { id: 'hands', label: 'Raised Hands' },
  { id: 'telemetry', label: 'Telemetry' },
  { id: 'timeline', label: 'Timeline' },
  { id: 'audit', label: 'Audit' },
];

const ROLE_COLOR: Record<VoiceRole, string> = { host: '#a855f7', moderator: '#6366f1', speaker: '#16a34a', listener: 'var(--text-tertiary)' };

type TabProps = { projectId: string; room: VoiceRoom; refreshKey: number };

/**
 * Voice room detail:
 *   GET   /voice-rooms/:id · PATCH /voice-rooms/:id · POST /voice-rooms/:id/{start,end,transfer-host}
 *   GET   /voice-rooms/:id/participants?status=&voice_role=
 *   POST  /voice-rooms/:id/participants/:pid/{promote,demote,mute,unmute,accept-hand,reject-hand,add-moderator,remove-moderator}
 *   GET   /sessions/:id/timeline · GET /audit?session_id=:id · SSE /sessions/:id/events
 */
export default function MediaVoiceRoomDetail() {
  const { id, roomId } = useParams<{ id: string; roomId: string }>();
  const navigate = useNavigate();
  const [room, setRoom] = useState<VoiceRoom | null>(null);
  const [tab, setTab] = useState<Tab>('overview');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const action = useMediaAction();
  const roomReads = useLatestOnly();
  const [refreshKey, setRefreshKey] = useState(0);

  const load = useCallback(() => {
    if (!id || !roomId) return;
    const current = roomReads.begin();
    mediaService.getVoiceRoom(id, roomId)
      .then((r) => { if (current()) { setRoom(r); setError(null); } })
      .catch((e) => setError(errorText(e, 'Failed to load voice room')))
      .finally(() => setLoading(false));
  }, [id, roomId]);

  useEffect(() => { load(); }, [load]);

  const feed = useMediaEvents(id, roomId, (e) => {
    if (e.event.startsWith('session_') || e.event.startsWith('voice_room.') || e.event === 'voice.host_changed' || e.event.startsWith('host_')) load();
    setRefreshKey((k) => k + 1);
  }, { enabled: !!room && room.status !== 'archived', throttleMs: 1000 });

  // Shared pending lifecycle (useMediaAction): "Saving…" on the pending
  // control, the server's room replaces the local one.
  const act = (key: string, label: string, fn: () => Promise<VoiceRoom>, confirmText?: string) =>
    action.run(key, label, fn, { confirm: confirmText, onSuccess: (r) => { roomReads.begin(); setRoom(r); } });

  const base = `/dashboard/projects/${id}/media`;
  if (loading) return <Loader />;
  if (error || !room || !id || !roomId) {
    return (
      <div style={{ padding: 'clamp(16px, 3vw, 32px)' }}>
        <button onClick={() => navigate(`${base}/voice-rooms`)} style={ghostBtn}>← Back to Voice Rooms</button>
        <div style={{ marginTop: 16 }}><ErrBanner msg={error ?? 'Voice room not found'} /></div>
      </div>
    );
  }

  const st = room.status;
  const props: TabProps = { projectId: id, room, refreshKey };

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', maxWidth: 1300 }}>
      <button onClick={() => navigate(`${base}/voice-rooms`)} style={ghostBtn}>← Back to Voice Rooms</button>
      <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', gap: 16, flexWrap: 'wrap', margin: '16px 0' }}>
        <div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap' }}>
            <h2 style={{ fontSize: 'var(--text-2xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>{room.title}</h2>
            <StatusBadge status={st} />
            <Pill label={room.room_type ?? 'open'} color="#6366f1" />
            <LiveFeedBadge feed={feed} />
          </div>
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginTop: 4 }}>
            {room.visibility}{room.room_locked ? ' · locked' : ''}{room.require_hand_raise ? ' · hand raise required' : ''}{room.allow_listeners_to_speak ? ' · listeners may speak' : ''}
            {room.ended_reason ? ` · ended: ${room.ended_reason}` : ''}
          </p>
        </div>
        <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
          <button style={ghostBtn} onClick={() => navigate(`${base}/sessions/${room.id}`)}>Session view →</button>
          <button style={ghostBtn} onClick={() => navigate(`${base}/waiting-queue?session_id=${room.id}`)}>Waiting room →</button>
          {(st === 'scheduled' || st === 'waiting') && <button disabled={action.busy} style={primaryBtn} onClick={() => act('start', 'Start', () => mediaService.startVoiceRoom(id, roomId))}>{action.label('start', 'Start')}</button>}
          {(st === 'live' || st === 'waiting') && <button disabled={action.busy} style={dangerBtn} onClick={() => act('end', 'End', () => mediaService.endVoiceRoom(id, roomId), 'End this voice room for everyone?')}>{action.label('end', 'End')}</button>}
        </div>
      </div>
      <NoticeBar notice={action.notice} onDismiss={() => action.setNotice(null)} />

      <div style={{ display: 'flex', gap: 2, marginBottom: 24, borderBottom: '1px solid var(--border-default)', overflowX: 'auto' }}>
        {TABS.map((t) => (
          <button key={t.id} onClick={() => setTab(t.id)} style={{
            padding: '8px 14px', border: 'none', background: 'none', cursor: 'pointer', whiteSpace: 'nowrap', fontSize: 'var(--text-sm)',
            fontWeight: tab === t.id ? 'var(--font-semibold)' : 'var(--font-normal)', color: tab === t.id ? 'var(--accent)' : 'var(--text-secondary)',
            borderBottom: tab === t.id ? '2px solid var(--accent)' : '2px solid transparent', marginBottom: -1,
          }}>{t.label}</button>
        ))}
      </div>

      {tab === 'overview' && <OverviewTab {...props} onSaved={setRoom} />}
      {tab === 'participants' && <ParticipantsTab {...props} onHostChanged={load} />}
      {tab === 'hands' && <HandsTab {...props} />}
      {tab === 'telemetry' && <TelemetryTab {...props} />}
      {tab === 'timeline' && <TimelineTab {...props} />}
      {tab === 'audit' && <AuditTab {...props} />}
    </div>
  );
}

// ── Overview & settings (PATCH /voice-rooms/:id) ─────────────────────────────

function OverviewTab({ projectId, room, onSaved }: TabProps & { onSaved: (r: VoiceRoom) => void }) {
  const initial = useMemo(() => ({
    title: room.title, description: room.description ?? '', topic: room.topic ?? '',
    room_type: (room.room_type ?? 'open') as VoiceRoomType,
    allow_listeners_to_speak: room.allow_listeners_to_speak, require_hand_raise: room.require_hand_raise, room_locked: room.room_locked,
  }), [room]);
  const [form, setForm] = useState(initial);
  const [saving, setSaving] = useState(false);
  const [notice, setNotice] = useState<Notice>(null);
  // Live refreshes re-sync only the fields the host has not edited, so an
  // event never silently discards unsaved changes.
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
  const terminal = ['ended', 'cancelled', 'archived'].includes(room.status);

  const save = async () => {
    const diff: UpdateVoiceRoomRequest = {};
    (Object.keys(form) as (keyof typeof form)[]).forEach((k) => { if (form[k] !== initial[k]) (diff as Record<string, unknown>)[k] = form[k]; });
    if (Object.keys(diff).length === 0) { setNotice({ kind: 'ok', text: 'Nothing to save' }); return; }
    setSaving(true); setNotice(null);
    try { onSaved(await mediaService.updateVoiceRoom(projectId, room.id, diff)); setNotice({ kind: 'ok', text: 'Voice room updated' }); }
    catch (e) { setNotice({ kind: 'err', text: errorText(e, 'Update failed') }); }
    finally { setSaving(false); }
  };

  const check = (k: 'allow_listeners_to_speak' | 'require_hand_raise' | 'room_locked', label: string) => (
    <label style={{ display: 'flex', gap: 8, alignItems: 'center', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
      <input type="checkbox" disabled={terminal} checked={form[k]} onChange={(e) => setForm({ ...form, [k]: e.target.checked })} />{label}
    </label>
  );
  const text = (k: 'title' | 'description' | 'topic', label: string) => (
    <label style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
      {label}<input disabled={terminal} value={form[k]} onChange={(e) => setForm({ ...form, [k]: e.target.value })} style={{ ...inputStyle, width: '100%' }} />
    </label>
  );

  return (
    <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(min(100%, 320px), 1fr))', gap: 20 }}>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(150px, 1fr))', gap: 12 }}>
          <StatCard label="Total participants" value={room.total_participants} />
          <StatCard label="Peak participants" value={room.peak_participants} />
          <StatCard label="Duration" value={formatDuration(room.duration_sec)} />
          <StatCard label="Max participants" value={room.max_participants || '∞'} />
        </div>
        <div style={card}>
          <div style={cardLabel}>Details</div>
          <InfoRow label="Room ID" value={room.id} mono />
          <InfoRow label="Host participant" value={room.host_participant_id ?? '—'} mono />
          {room.join_token && <InfoRow label="Join token" value={room.join_token} mono />}
          <InfoRow label="Waiting room" value={room.waiting_room ? 'Yes' : 'No'} />
          <InfoRow label="Guests allowed" value={room.guest_allowed ? 'Yes' : 'No'} />
          {room.scheduled_at && <InfoRow label="Scheduled" value={formatDate(room.scheduled_at)} />}
          {room.started_at && <InfoRow label="Started" value={formatDate(room.started_at)} />}
          {room.ended_at && <InfoRow label="Ended" value={formatDate(room.ended_at)} />}
          <InfoRow label="Created" value={formatDate(room.created_at)} />
        </div>
      </div>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
        <div style={cardLabel}>Settings</div>
        {terminal && <p style={{ margin: 0, fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>This room is {room.status}; settings are read-only.</p>}
        <NoticeBar notice={notice} onDismiss={() => setNotice(null)} />
        {text('title', 'Title')}{text('description', 'Description')}{text('topic', 'Topic')}
        <label style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
          Room type
          <select disabled={terminal} value={form.room_type} onChange={(e) => setForm({ ...form, room_type: e.target.value as VoiceRoomType })} style={{ ...inputStyle, width: 200 }}>
            <option value="open">open</option><option value="stage">stage</option><option value="moderated">moderated</option>
          </select>
        </label>
        {check('allow_listeners_to_speak', 'Allow listeners to speak')}
        {check('require_hand_raise', 'Require hand raise')}
        {check('room_locked', 'Room locked')}
        {!terminal && (
          <div style={{ display: 'flex', gap: 8 }}>
            <button style={primaryBtn} disabled={saving} onClick={save}>{saving ? 'Saving…' : 'Save changes'}</button>
            <button style={ghostBtn} disabled={saving} onClick={() => setForm(initial)}>Reset</button>
          </div>
        )}
      </div>
    </div>
  );
}

// ── Participants + voice host actions + transfer host ───────────────────────

const LIMIT = 50;

function useVoiceParticipants(projectId: string, roomId: string, refreshKey: number, status: ParticipantStatus | '', voiceRole: VoiceRole | '', offset: number) {
  const [items, setItems] = useState<LiveParticipant[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const reads = useLatestOnly();
  const load = useCallback(() => {
    const current = reads.begin(); // filters change quickly; an older read never overwrites a newer one
    mediaService.listVoiceParticipants(projectId, roomId, { status, voice_role: voiceRole || undefined, limit: LIMIT, offset })
      .then((r) => { if (current()) { setItems(r.items); setTotal(r.total); setError(null); } })
      .catch((e) => setError(errorText(e, 'Failed to load participants')))
      .finally(() => setLoading(false));
  }, [projectId, roomId, status, voiceRole, offset, reads]);
  useEffect(() => { load(); }, [load, refreshKey]);
  return { items, setItems, total, loading, error, load };
}

function voiceActionsFor(p: LiveParticipant): { action: VoiceHostAction; label: string; tone: 'default' | 'primary' | 'danger' | 'warn' }[] {
  if (p.status === 'kicked' || p.status === 'banned' || p.status === 'left') return [];
  const role = p.voice_role ?? 'listener';
  const out: { action: VoiceHostAction; label: string; tone: 'default' | 'primary' | 'danger' | 'warn' }[] = [];
  if (p.hand_raised_at) { out.push({ action: 'accept-hand', label: 'Accept hand', tone: 'primary' }); out.push({ action: 'reject-hand', label: 'Reject hand', tone: 'default' }); }
  if (role === 'listener') out.push({ action: 'promote', label: 'Promote to speaker', tone: 'primary' });
  if (role === 'speaker') out.push({ action: 'demote', label: 'Demote to listener', tone: 'warn' });
  if (role !== 'host') out.push(p.is_muted ? { action: 'unmute', label: 'Unmute', tone: 'default' } : { action: 'mute', label: 'Mute', tone: 'warn' });
  if (role === 'listener' || role === 'speaker') out.push({ action: 'add-moderator', label: 'Make moderator', tone: 'default' });
  if (role === 'moderator') out.push({ action: 'remove-moderator', label: 'Remove moderator', tone: 'warn' });
  return out;
}

function ParticipantsTab({ projectId, room, refreshKey, onHostChanged }: TabProps & { onHostChanged: () => void }) {
  const [status, setStatus] = useState<ParticipantStatus | ''>('joined');
  const [voiceRole, setVoiceRole] = useState<VoiceRole | ''>('');
  const [offset, setOffset] = useState(0);
  const { items, setItems, total, loading, error, load } = useVoiceParticipants(projectId, room.id, refreshKey, status, voiceRole, offset);
  const action = useMediaAction();
  const busy = action.pending;
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const terminal = ['ended', 'cancelled', 'archived'].includes(room.status);

  const run = (p: LiveParticipant, act: VoiceHostAction) =>
    action.run(`${p.id}:${act}`, act, () => mediaService.voiceAction(projectId, room.id, p.id, act), {
      onSuccess: (u) => setItems((prev) => prev.map((x) => (x.id === u.id ? u : x))),
      successText: (u) => `${act} applied to ${participantName(u)}`,
    });

  const transfer = (p: LiveParticipant) =>
    action.run(`${p.id}:transfer`, 'Transfer host', () => mediaService.transferVoiceHost(projectId, room.id, p.id), {
      confirm: `Transfer host to ${participantName(p)}?`,
      onSuccess: () => { load(); onHostChanged(); },
      successText: () => `${participantName(p)} is now the host`,
    });

  const selected = items.find((p) => p.id === selectedId) ?? null;

  return (
    <div style={{ display: 'flex', gap: 20, alignItems: 'flex-start', flexWrap: 'wrap' }}>
      <div style={{ flex: 1, minWidth: 'min(100%, 340px)' }}>
        <div style={{ display: 'flex', gap: 8, marginBottom: 12, flexWrap: 'wrap' }}>
          <select value={status} onChange={(e) => { setStatus(e.target.value as ParticipantStatus | ''); setOffset(0); }} style={{ ...inputStyle, width: 150 }}>
            <option value="">All statuses</option>
            {(['joined', 'ready', 'waiting', 'left', 'kicked', 'banned'] as ParticipantStatus[]).map((s) => <option key={s} value={s}>{s}</option>)}
          </select>
          <select value={voiceRole} onChange={(e) => { setVoiceRole(e.target.value as VoiceRole | ''); setOffset(0); }} style={{ ...inputStyle, width: 150 }}>
            <option value="">All voice roles</option>
            {(['host', 'moderator', 'speaker', 'listener'] as VoiceRole[]).map((r) => <option key={r} value={r}>{r}</option>)}
          </select>
          <button style={ghostBtn} onClick={load}>Refresh</button>
        </div>
        {error && <ErrBanner msg={error} />}
        <NoticeBar notice={action.notice} onDismiss={() => action.setNotice(null)} />
        <div style={tableWrap}>
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead><tr style={{ backgroundColor: 'var(--bg-tertiary)' }}>{['Participant', 'Voice role', 'Audio', 'Status', 'Actions'].map((h) => <th key={h} style={th}>{h}</th>)}</tr></thead>
            <tbody>
              {loading ? <tr><td colSpan={5} style={emptyCell}>Loading…</td></tr>
                : items.length === 0 ? <tr><td colSpan={5} style={emptyCell}>No participants.</td></tr>
                : items.map((p) => {
                  const role = p.voice_role ?? 'listener';
                  const acts = terminal ? [] : voiceActionsFor(p);
                  const canTransfer = !terminal && !p.is_host && !p.is_guest && (p.status === 'joined' || p.status === 'ready');
                  return (
                    <tr key={p.id} style={{ borderTop: '1px solid var(--border-default)', backgroundColor: p.id === selectedId ? 'var(--bg-tertiary)' : undefined }}>
                      <td style={{ ...td, cursor: 'pointer' }} onClick={() => setSelectedId(p.id === selectedId ? null : p.id)}>
                        <div style={{ color: 'var(--text-primary)' }}>{participantName(p)} {p.is_host && <Pill label="host" color="#a855f7" />}</div>
                        {p.email && <div style={{ fontSize: 10, color: 'var(--text-tertiary)' }}>{p.email}</div>}
                      </td>
                      <td style={td}><Pill label={role} color={ROLE_COLOR[role]} />{p.hand_raised_at && <span title={formatTime(p.hand_raised_at)} style={{ marginLeft: 6, fontSize: 11, color: '#d97706' }}>✋ raised</span>}</td>
                      <td style={{ ...td, fontSize: 11 }}>
                        {p.force_muted ? 'force-muted' : p.is_muted ? 'muted' : p.microphone_enabled ? 'mic on' : 'mic off'}
                        {p.is_speaking && <span style={{ color: '#16a34a' }}> · speaking{p.audio_level != null ? ` (${p.audio_level.toFixed(0)})` : ''}</span>}
                      </td>
                      <td style={td}>{p.status}</td>
                      <td style={td}>
                        <div style={{ display: 'flex', gap: 4, flexWrap: 'wrap' }}>
                          {acts.map((a) => (
                            <button key={a.action} style={smallBtn(a.tone)} disabled={busy !== null} onClick={() => run(p, a.action)}>
                              {action.label(`${p.id}:${a.action}`, a.label)}
                            </button>
                          ))}
                          {canTransfer && <button style={smallBtn('danger')} disabled={busy !== null} onClick={() => transfer(p)}>{action.label(`${p.id}:transfer`, 'Make host')}</button>}
                          {acts.length === 0 && !canTransfer && <span style={{ fontSize: 11, color: 'var(--text-tertiary)' }}>—</span>}
                        </div>
                      </td>
                    </tr>
                  );
                })}
            </tbody>
          </table>
        </div>
        <Pagination offset={offset} limit={LIMIT} total={total} onChange={setOffset} />
      </div>
      {selected && (
        <SidePanel title={participantName(selected)} subtitle={`${selected.voice_role ?? 'listener'} · ${selected.status}`} onClose={() => setSelectedId(null)}>
          <ParticipantFacts p={selected} />
        </SidePanel>
      )}
    </div>
  );
}

// ── Raised hands ─────────────────────────────────────────────────────────────

function HandsTab({ projectId, room, refreshKey }: TabProps) {
  const { items, setItems, loading, error } = useVoiceParticipants(projectId, room.id, refreshKey, 'joined', '', 0);
  const action = useMediaAction();
  const busy = action.pending;
  const hands = items.filter((p) => p.hand_raised_at).sort((a, b) => (a.hand_raised_at ?? '').localeCompare(b.hand_raised_at ?? ''));

  const run = (p: LiveParticipant, act: 'accept-hand' | 'reject-hand') =>
    action.run(`${p.id}:${act}`, act, () => mediaService.voiceAction(projectId, room.id, p.id, act), {
      onSuccess: (u) => setItems((prev) => prev.map((x) => (x.id === u.id ? u : x))),
      successText: (u) => `${act === 'accept-hand' ? 'Accepted' : 'Rejected'} ${participantName(u)}`,
    });

  if (loading) return <Loader />;
  return (
    <div>
      {error && <ErrBanner msg={error} />}
      <NoticeBar notice={action.notice} onDismiss={() => action.setNotice(null)} />
      {items.length >= LIMIT && <p style={{ fontSize: 11, color: 'var(--text-tertiary)' }}>Showing raised hands among the first {LIMIT} joined participants.</p>}
      {hands.length === 0 ? <EmptyState msg="No raised hands." /> : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
          {hands.map((p) => (
            <div key={p.id} style={{ ...card, display: 'flex', alignItems: 'center', gap: 12 }}>
              <div style={{ flex: 1 }}>
                <div style={{ fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>{participantName(p)}</div>
                <div style={{ fontSize: 11, color: 'var(--text-tertiary)' }}>{p.voice_role ?? 'listener'} · raised {formatTime(p.hand_raised_at)}</div>
              </div>
              <button style={smallBtn('primary')} disabled={busy !== null} onClick={() => run(p, 'accept-hand')}>{action.label(`${p.id}:accept-hand`, 'Accept')}</button>
              <button style={smallBtn()} disabled={busy !== null} onClick={() => run(p, 'reject-hand')}>{action.label(`${p.id}:reject-hand`, 'Reject')}</button>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

// ── Telemetry (per participant, from participant data) ───────────────────────

function TelemetryTab({ projectId, room, refreshKey }: TabProps) {
  const [offset, setOffset] = useState(0);
  const { items, total, loading, error } = useVoiceParticipants(projectId, room.id, refreshKey, 'joined', '', offset);
  if (loading) return <Loader />;
  const num = (v: number | undefined, unit: string, digits = 0) => (v == null ? '—' : `${v.toFixed(digits)}${unit}`);
  return (
    <div>
      {error && <ErrBanner msg={error} />}
      <p style={{ fontSize: 11, color: 'var(--text-tertiary)', marginTop: 0 }}>Latest values reported by each participant's SDK (PATCH /participants/:id/telemetry). Joined participants only.</p>
      <div style={tableWrap}>
        <table style={{ width: '100%', borderCollapse: 'collapse' }}>
          <thead><tr style={{ backgroundColor: 'var(--bg-tertiary)' }}>
            {['Participant', 'Quality', 'Score', 'Bitrate', 'RTT', 'Loss', 'Jitter', 'ICE / DTLS', 'Network', 'Reconnects', 'Last seen'].map((h) => <th key={h} style={th}>{h}</th>)}
          </tr></thead>
          <tbody>
            {items.length === 0 ? <tr><td colSpan={11} style={emptyCell}>No joined participants.</td></tr> : items.map((p) => (
              <tr key={p.id} style={{ borderTop: '1px solid var(--border-default)' }}>
                <td style={{ ...td, color: 'var(--text-primary)' }}>{participantName(p)}</td>
                <td style={td}>{p.network_quality}</td>
                <td style={td}>{p.connection_score != null ? `${p.connection_score}/100` : '—'}</td>
                <td style={td}>{num(p.bitrate_kbps, ' kbps')}</td>
                <td style={td}>{num(p.rtt_ms, ' ms')}</td>
                <td style={td}>{num(p.packet_loss_pct, '%', 1)}</td>
                <td style={td}>{num(p.jitter_ms, ' ms', 1)}</td>
                <td style={{ ...td, fontSize: 11 }}>{p.ice_state ?? '—'} / {p.dtls_state ?? '—'}</td>
                <td style={td}>{p.network_type ?? '—'}</td>
                <td style={td}>{p.reconnect_count}</td>
                <td style={{ ...td, fontSize: 11 }}>{formatTime(p.last_seen_at)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <Pagination offset={offset} limit={LIMIT} total={total} onChange={setOffset} />
    </div>
  );
}

// ── Timeline (GET /sessions/:id/timeline) ────────────────────────────────────

function TimelineTab({ projectId, room, refreshKey }: TabProps) {
  const L = 100;
  const [items, setItems] = useState<SessionEvent[]>([]);
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  useEffect(() => {
    mediaService.getSessionTimeline(projectId, room.id, { limit: L, offset })
      .then((r) => { setItems(r.items); setTotal(r.total); setError(null); })
      .catch((e) => setError(errorText(e)))
      .finally(() => setLoading(false));
  }, [projectId, room.id, offset, refreshKey]);
  if (loading) return <Loader />;
  return (
    <div>
      {error && <ErrBanner msg={error} />}
      {items.length === 0 ? <EmptyState msg="No timeline events yet." /> : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
          {items.map((e) => (
            <div key={e.id} style={{ ...card, padding: '8px 14px', display: 'flex', gap: 12, alignItems: 'baseline', flexWrap: 'wrap' }}>
              <span style={{ fontFamily: 'monospace', fontSize: 12, color: 'var(--text-primary)' }}>{e.event_type}</span>
              {e.participant_id && <span style={{ fontSize: 11, fontFamily: 'monospace', color: 'var(--text-secondary)' }}>{e.participant_id.slice(0, 8)}</span>}
              <span style={{ fontSize: 11, color: 'var(--text-tertiary)', marginLeft: 'auto' }}>{formatDate(e.created_at)}</span>
            </div>
          ))}
        </div>
      )}
      <Pagination offset={offset} limit={L} total={total} onChange={setOffset} />
    </div>
  );
}

// ── Audit (GET /audit?session_id=:roomId) ────────────────────────────────────

function AuditTab({ projectId, room, refreshKey }: TabProps) {
  const L = 50;
  const [items, setItems] = useState<MediaAuditEntry[]>([]);
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const [eventType, setEventType] = useState('');
  const [applied, setApplied] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [open, setOpen] = useState<string | null>(null);
  useEffect(() => {
    mediaService.getAuditLogs(projectId, { session_id: room.id, event_type: applied, limit: L, offset })
      .then((r) => { setItems(r.items); setTotal(r.total); setError(null); })
      .catch((e) => setError(errorText(e)))
      .finally(() => setLoading(false));
  }, [projectId, room.id, applied, offset, refreshKey]);
  return (
    <div>
      <div style={{ display: 'flex', gap: 8, marginBottom: 12, flexWrap: 'wrap' }}>
        <input value={eventType} onChange={(e) => setEventType(e.target.value)} placeholder="event_type (e.g. voice.promote)" style={{ ...inputStyle, width: 260, maxWidth: '100%' }}
          onKeyDown={(e) => { if (e.key === 'Enter') { setOffset(0); setApplied(eventType.trim()); } }} />
        <button style={ghostBtn} onClick={() => { setOffset(0); setApplied(eventType.trim()); }}>Filter</button>
      </div>
      {error && <ErrBanner msg={error} />}
      {loading ? <Loader /> : (
        <div style={tableWrap}>
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead><tr style={{ backgroundColor: 'var(--bg-tertiary)' }}>{['Time', 'Event', 'Actor', 'Participant', 'Result', 'Message', ''].map((h) => <th key={h} style={th}>{h}</th>)}</tr></thead>
            <tbody>
              {items.length === 0 ? <tr><td colSpan={7} style={emptyCell}>No audit entries for this room.</td></tr> : items.map((a) => {
                const meta = decodeMetadata(a.metadata);
                return (
                  <Fragment key={a.id}>
                    <tr style={{ borderTop: '1px solid var(--border-default)' }}>
                      <td style={{ ...td, fontSize: 11 }}>{formatDate(a.created_at)}</td>
                      <td style={{ ...td, fontFamily: 'monospace', color: 'var(--text-primary)' }}>{a.event_type}</td>
                      <td style={{ ...td, fontSize: 11 }}>{a.actor_type}{a.actor_id ? ` · ${a.actor_id.slice(0, 8)}` : ''}</td>
                      <td style={{ ...td, fontFamily: 'monospace', fontSize: 11 }}>{a.participant_id ? a.participant_id.slice(0, 8) : '—'}</td>
                      <td style={{ ...td, color: a.result === 'success' ? '#16a34a' : '#ef4444' }}>{a.result}</td>
                      <td style={td}>{a.message ?? '—'}</td>
                      <td style={td}>{meta && Object.keys(meta).length > 0 && <button style={smallBtn()} onClick={() => setOpen(open === a.id ? null : a.id)}>{open === a.id ? 'Hide' : 'Meta'}</button>}</td>
                    </tr>
                    {open === a.id && meta && <tr><td colSpan={7} style={{ ...td, backgroundColor: 'var(--bg-tertiary)' }}><pre style={{ margin: 0, fontSize: 11, whiteSpace: 'pre-wrap' }}>{JSON.stringify(meta, null, 2)}</pre></td></tr>}
                  </Fragment>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
      <Pagination offset={offset} limit={L} total={total} onChange={setOffset} />
    </div>
  );
}
