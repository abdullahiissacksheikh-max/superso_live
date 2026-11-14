// Project-wide participant table shared by the Participants, Publishers and
// Subscribers pages:
//   GET /participants?status=&is_publisher=&voice_role=&limit=&offset=
//   GET /participants/:participantId → {participant, tracks}
//   POST /sessions/:sid/participants/:pid/<moderation action>   (ModerationPanel)
// Refreshed by the project-wide live feed (GET /events, SSE).
import { useState, useEffect, useCallback } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { mediaService } from '../../../services/media.service';
import { useMediaEvents } from '../../../hooks/useMediaEvents';
import type { LiveParticipant, LiveTrack, ParticipantStatus, VoiceRole } from '../../../types/media.types';
import {
  cardLabel, emptyCell, ErrBanner, errorText, formatDuration, formatTime, ghostBtn, inputStyle, LiveFeedBadge,
  ModerationPanel, PageHeader, Pagination, ParticipantFacts, participantName, Pill, SidePanel, tableWrap, td, th,
} from './shared';

const LIMIT = 50;
const STATUSES: ParticipantStatus[] = ['joined', 'ready', 'waiting', 'left', 'kicked', 'banned'];
const VOICE_ROLES: VoiceRole[] = ['host', 'moderator', 'speaker', 'listener'];

export default function ParticipantDirectory({
  title,
  subtitle,
  isPublisher,
}: {
  title: string;
  subtitle: string;
  /** Fixed `is_publisher` filter (Publishers = true, Subscribers = false); undefined = user-selectable. */
  isPublisher?: boolean;
}) {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [items, setItems] = useState<LiveParticipant[]>([]);
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const [status, setStatus] = useState<ParticipantStatus | ''>('joined');
  const [voiceRole, setVoiceRole] = useState<VoiceRole | ''>('');
  const [pubFilter, setPubFilter] = useState<'' | 'true' | 'false'>('');
  const [search, setSearch] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [selected, setSelected] = useState<LiveParticipant | null>(null);
  const [tracks, setTracks] = useState<LiveTrack[]>([]);
  const [detailErr, setDetailErr] = useState<string | null>(null);

  const publisher = isPublisher ?? (pubFilter === '' ? undefined : pubFilter === 'true');

  const load = useCallback(() => {
    if (!id) return;
    mediaService.listProjectParticipants(id, {
      status, is_publisher: publisher, voice_role: voiceRole || undefined, limit: LIMIT, offset,
    })
      .then((r) => {
        setItems(r.items); setTotal(r.total); setError(null);
        setSelected((cur) => (cur ? r.items.find((x) => x.id === cur.id) ?? cur : cur));
      })
      .catch((e) => setError(errorText(e, 'Failed to load participants')))
      .finally(() => setLoading(false));
  }, [id, status, publisher, voiceRole, offset]);

  useEffect(() => { setLoading(true); load(); }, [load]);

  const feed = useMediaEvents(id, null, () => load(), {
    throttleMs: 1500,
    filter: (e) => e.event.startsWith('participant_') || e.event.startsWith('voice.') || e.event.startsWith('session_') ||
      e.event.endsWith('_permission_granted') || e.event.endsWith('_permission_revoked') || e.event.startsWith('screen_share_'),
  });

  const open = async (p: LiveParticipant) => {
    if (selected?.id === p.id) { setSelected(null); return; }
    setSelected(p); setTracks([]); setDetailErr(null);
    if (!id) return;
    try {
      const d = await mediaService.getParticipantDetail(id, p.id);
      setSelected(d.participant); setTracks(d.tracks);
    } catch (e) { setDetailErr(errorText(e, 'Failed to load participant detail')); }
  };

  const q = search.trim().toLowerCase();
  const rows = q ? items.filter((p) => [p.display_name, p.username, p.email, p.id, p.user_id, p.ip_address].some((v) => v?.toLowerCase().includes(q))) : items;

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', maxWidth: 1400 }}>
      <PageHeader title={title} subtitle={`${subtitle} · ${total} total`}>
        <LiveFeedBadge feed={feed} />
        <button style={ghostBtn} onClick={load}>Refresh</button>
      </PageHeader>

      <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', marginBottom: 16 }}>
        <select value={status} onChange={(e) => { setStatus(e.target.value as ParticipantStatus | ''); setOffset(0); }} style={{ ...inputStyle, width: 150 }} aria-label="Status">
          <option value="">All statuses</option>
          {STATUSES.map((s) => <option key={s} value={s}>{s}</option>)}
        </select>
        <select value={voiceRole} onChange={(e) => { setVoiceRole(e.target.value as VoiceRole | ''); setOffset(0); }} style={{ ...inputStyle, width: 150 }} aria-label="Voice role">
          <option value="">Any voice role</option>
          {VOICE_ROLES.map((r) => <option key={r} value={r}>{r}</option>)}
        </select>
        {isPublisher === undefined && (
          <select value={pubFilter} onChange={(e) => { setPubFilter(e.target.value as '' | 'true' | 'false'); setOffset(0); }} style={{ ...inputStyle, width: 170 }} aria-label="Publisher">
            <option value="">Publishers & subscribers</option>
            <option value="true">Publishers only</option>
            <option value="false">Subscribers only</option>
          </select>
        )}
        <input value={search} onChange={(e) => setSearch(e.target.value)} placeholder="Filter this page (name, email, id, IP)" style={{ ...inputStyle, width: 260, maxWidth: '100%' }} />
      </div>

      {error && <ErrBanner msg={error} />}

      <div style={{ display: 'flex', gap: 20, alignItems: 'flex-start', flexWrap: 'wrap' }}>
        <div style={{ flex: 1, minWidth: 'min(100%, 340px)' }}>
          <div style={tableWrap}>
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead><tr style={{ backgroundColor: 'var(--bg-tertiary)' }}>
                {['Participant', 'Session', 'Role', 'Media', 'Network', 'Status', 'Joined', 'Duration'].map((h) => <th key={h} style={th}>{h}</th>)}
              </tr></thead>
              <tbody>
                {loading ? <tr><td colSpan={8} style={emptyCell}>Loading…</td></tr>
                  : rows.length === 0 ? <tr><td colSpan={8} style={emptyCell}>No participants match.</td></tr>
                  : rows.map((p) => (
                    <tr key={p.id} onClick={() => void open(p)}
                      style={{ borderTop: '1px solid var(--border-default)', cursor: 'pointer', backgroundColor: selected?.id === p.id ? 'var(--bg-tertiary)' : undefined }}>
                      <td style={td}>
                        <div style={{ color: 'var(--text-primary)', display: 'flex', gap: 6, alignItems: 'center', flexWrap: 'wrap' }}>
                          {participantName(p)}
                          {p.is_host && <Pill label="host" color="#a855f7" />}
                          {p.is_guest && <Pill label="guest" />}
                        </div>
                        {p.email && <div style={{ fontSize: 10, color: 'var(--text-tertiary)' }}>{p.email}</div>}
                      </td>
                      <td style={td}>
                        <button style={{ background: 'none', border: 'none', padding: 0, color: 'var(--accent)', cursor: 'pointer', fontFamily: 'monospace', fontSize: 11 }}
                          onClick={(e) => { e.stopPropagation(); navigate(`/dashboard/projects/${id}/media/sessions/${p.session_id}`); }}>{p.session_id.slice(0, 8)}</button>
                      </td>
                      <td style={{ ...td, fontSize: 12 }}>
                        {p.is_publisher ? 'publisher' : 'subscriber'} · {p.classroom_role}{p.voice_role ? ` · ${p.voice_role}` : ''}
                      </td>
                      <td style={{ ...td, fontSize: 11 }}>
                        cam {p.camera_enabled ? 'on' : 'off'} · mic {p.force_muted ? 'force-muted' : p.is_muted ? 'muted' : p.microphone_enabled ? 'on' : 'off'}
                        {p.screen_share_active ? ' · screen' : ''}
                        {p.is_speaking && <span style={{ color: '#16a34a' }}> · speaking</span>}
                      </td>
                      <td style={{ ...td, fontSize: 11 }}>
                        {p.network_quality}{p.rtt_ms != null ? ` · ${p.rtt_ms}ms` : ''}{p.packet_loss_pct != null ? ` · ${p.packet_loss_pct.toFixed(1)}%` : ''}
                      </td>
                      <td style={td}>{p.status}</td>
                      <td style={{ ...td, fontSize: 11 }}>{formatTime(p.joined_at)}</td>
                      <td style={{ ...td, fontSize: 11 }}>{formatDuration(p.duration_sec)}</td>
                    </tr>
                  ))}
              </tbody>
            </table>
          </div>
          <Pagination offset={offset} limit={LIMIT} total={total} onChange={setOffset} />
        </div>

        {selected && id && (
          <SidePanel title={participantName(selected)} subtitle={`${selected.status} · ${selected.classroom_role}`} onClose={() => setSelected(null)}>
            {detailErr && <ErrBanner msg={detailErr} />}
            <ModerationPanel projectId={id} participant={selected}
              onUpdated={(u) => { setSelected(u); setItems((prev) => prev.map((x) => (x.id === u.id ? u : x))); }} />
            <div style={{ marginTop: 16 }}><ParticipantFacts p={selected} /></div>
            <div style={{ ...cardLabel, marginTop: 16 }}>Tracks ({tracks.length})</div>
            {tracks.length === 0 ? <p style={{ fontSize: 12, color: 'var(--text-tertiary)' }}>No tracks.</p> : tracks.map((t) => (
              <div key={t.id} style={{ fontSize: 11, color: 'var(--text-secondary)', padding: '4px 0', borderBottom: '1px solid var(--border-default)' }}>
                {t.kind}/{t.source} · {t.codec ?? '—'} · {t.ended_at ? 'ended' : 'live'}
              </div>
            ))}
          </SidePanel>
        )}
      </div>
    </div>
  );
}
