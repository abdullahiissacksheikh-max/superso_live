// Shared building blocks for the Media dashboard pages (styles, formatting,
// error surfacing, session picker, pagination, live-feed badge, moderation).
import { useEffect, useState } from 'react';
import { ApiError } from '../../../services/api';
import { mediaService } from '../../../services/media.service';
import type { MediaFeedState } from '../../../hooks/useMediaEvents';
import type {
  ClassroomRole,
  LiveParticipant,
  LiveSession,
  LiveTrack,
  ModerationAction,
  SessionStatus,
} from '../../../types/media.types';
import { useMediaAction } from './useMediaAction';

// ── Formatting ───────────────────────────────────────────────────────────────

/** Backend message plus the machine code (e.g. "… (MEDIA_INSUFFICIENT_RANK)"). */
export function errorText(e: unknown, fallback = 'Request failed'): string {
  if (e instanceof ApiError) return e.code ? `${e.message} (${e.code})` : e.message;
  if (e instanceof Error) return e.message;
  return fallback;
}

export function formatDuration(sec?: number | null): string {
  if (!sec || sec <= 0) return '—';
  const h = Math.floor(sec / 3600);
  const m = Math.floor((sec % 3600) / 60);
  const s = Math.floor(sec % 60);
  if (h > 0) return `${h}h ${m}m`;
  if (m > 0) return `${m}m ${s}s`;
  return `${s}s`;
}

export function formatDate(iso?: string | null): string {
  if (!iso) return '—';
  return new Date(iso).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
}

export function formatTime(iso?: string | null): string {
  if (!iso) return '—';
  return new Date(iso).toLocaleTimeString();
}

export function formatBytes(bytes: number): string {
  if (bytes >= 1_073_741_824) return (bytes / 1_073_741_824).toFixed(2) + ' GB';
  if (bytes >= 1_048_576) return (bytes / 1_048_576).toFixed(2) + ' MB';
  if (bytes >= 1_024) return (bytes / 1_024).toFixed(1) + ' KB';
  return bytes + ' B';
}

export function shortId(id?: string | null): string {
  return id ? `${id.slice(0, 8)}…` : '—';
}

export function participantName(p?: Pick<LiveParticipant, 'display_name' | 'username' | 'is_guest' | 'guest_id' | 'id'> | null): string {
  if (!p) return 'Unknown';
  return p.display_name || p.username || (p.is_guest ? p.guest_id || 'Guest' : shortId(p.id));
}

export const SESSION_STATUS_COLOR: Record<SessionStatus, string> = {
  scheduled: '#6366f1',
  waiting: '#f59e0b',
  live: '#16a34a',
  ended: 'var(--text-tertiary)',
  cancelled: 'var(--error)',
  archived: '#6b7280',
};

// ── Styles ───────────────────────────────────────────────────────────────────

export const card: React.CSSProperties = {
  padding: 16, borderRadius: 'var(--radius-lg)',
  border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-secondary)',
  boxShadow: 'var(--shadow-xs)',
};

export const cardLabel: React.CSSProperties = {
  fontSize: 11, color: 'var(--text-tertiary)',
  textTransform: 'uppercase', letterSpacing: '0.05em', fontWeight: 600,
};

export const th: React.CSSProperties = {
  padding: '10px 14px', textAlign: 'left', fontSize: 'var(--text-xs)', fontWeight: 600,
  color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.04em', whiteSpace: 'nowrap',
};

export const td: React.CSSProperties = { padding: '10px 14px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' };

export const emptyCell: React.CSSProperties = {
  padding: 24, textAlign: 'center', fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)',
};

export const tableWrap: React.CSSProperties = {
  border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflowX: 'auto',
};

export const inputStyle: React.CSSProperties = {
  height: 32, padding: '0 10px', borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-secondary)',
  color: 'var(--text-primary)', fontSize: 'var(--text-sm)', boxSizing: 'border-box',
};

export const primaryBtn: React.CSSProperties = {
  height: 32, padding: '0 14px', borderRadius: 'var(--radius-md)', border: 'none',
  backgroundColor: 'var(--accent)', color: 'var(--text-on-accent)', fontSize: 'var(--text-sm)',
  fontWeight: 500, cursor: 'pointer', whiteSpace: 'nowrap',
};

export const dangerBtn: React.CSSProperties = {
  height: 32, padding: '0 14px', borderRadius: 'var(--radius-md)',
  border: '1px solid #ef444440', backgroundColor: 'rgba(239,68,68,0.08)', color: '#ef4444',
  fontSize: 'var(--text-sm)', cursor: 'pointer', whiteSpace: 'nowrap',
};

export const ghostBtn: React.CSSProperties = {
  height: 32, padding: '0 12px', borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-secondary)',
  color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer', whiteSpace: 'nowrap',
};

export const smallBtn = (tone: 'default' | 'primary' | 'danger' | 'warn' = 'default'): React.CSSProperties => {
  const c = tone === 'primary' ? 'var(--accent)' : tone === 'danger' ? '#ef4444' : tone === 'warn' ? '#d97706' : 'var(--text-secondary)';
  return {
    height: 26, padding: '0 9px', borderRadius: 'var(--radius-sm)',
    border: `1px solid ${tone === 'default' ? 'var(--border-default)' : c}`,
    backgroundColor: 'transparent', color: c, fontSize: 11, fontWeight: 500,
    cursor: 'pointer', whiteSpace: 'nowrap',
  };
};

// ── Small components ─────────────────────────────────────────────────────────

export function PageHeader({ title, subtitle, children }: { title: string; subtitle?: React.ReactNode; children?: React.ReactNode }) {
  return (
    <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', gap: 16, flexWrap: 'wrap', marginBottom: 24 }}>
      <div style={{ minWidth: 0 }}>
        <h2 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0, letterSpacing: 'var(--tracking-tight)' }}>{title}</h2>
        {subtitle && <div style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginTop: 4 }}>{subtitle}</div>}
      </div>
      {children && <div style={{ display: 'flex', gap: 8, alignItems: 'center', flexWrap: 'wrap' }}>{children}</div>}
    </div>
  );
}

export function ErrBanner({ msg, onDismiss }: { msg: string; onDismiss?: () => void }) {
  return (
    <div role="alert" style={{ padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: 'rgba(239,68,68,0.1)', border: '1px solid rgba(239,68,68,0.2)', color: '#ef4444', fontSize: 'var(--text-sm)', marginBottom: 16, display: 'flex', justifyContent: 'space-between', gap: 12 }}>
      <span>{msg}</span>
      {onDismiss && <button onClick={onDismiss} style={{ background: 'none', border: 'none', color: '#ef4444', cursor: 'pointer', fontSize: 16, lineHeight: 1, padding: 0 }}>×</button>}
    </div>
  );
}

export type Notice = { kind: 'ok' | 'err'; text: string } | null;

export function NoticeBar({ notice, onDismiss }: { notice: Notice; onDismiss: () => void }) {
  if (!notice) return null;
  const ok = notice.kind === 'ok';
  return (
    <div role={ok ? 'status' : 'alert'} style={{
      padding: '8px 14px', borderRadius: 'var(--radius-md)', marginBottom: 12, fontSize: 'var(--text-sm)',
      backgroundColor: ok ? 'rgba(22,163,74,0.1)' : 'rgba(239,68,68,0.1)', color: ok ? '#16a34a' : '#ef4444',
      display: 'flex', justifyContent: 'space-between', gap: 12,
    }}>
      <span>{notice.text}</span>
      <button onClick={onDismiss} style={{ background: 'none', border: 'none', color: 'inherit', cursor: 'pointer', fontSize: 16, lineHeight: 1, padding: 0 }}>×</button>
    </div>
  );
}

export function Loader({ label = 'Loading…' }: { label?: string }) {
  return <div style={{ padding: 32, textAlign: 'center', color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)' }}>{label}</div>;
}

export function EmptyState({ msg }: { msg: string }) {
  return <div style={{ padding: '40px 24px', textAlign: 'center', color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)' }}>{msg}</div>;
}

export function StatusBadge({ status }: { status: string }) {
  const color = SESSION_STATUS_COLOR[status as SessionStatus] ?? 'var(--text-tertiary)';
  return (
    <span style={{ padding: '2px 8px', borderRadius: 'var(--radius-full)', fontSize: 12, fontWeight: 600, color, border: `1px solid ${color}`, whiteSpace: 'nowrap' }}>
      {status}
    </span>
  );
}

export function Pill({ label, color = 'var(--text-secondary)' }: { label: string; color?: string }) {
  return (
    <span style={{ display: 'inline-block', fontSize: 10, padding: '1px 7px', borderRadius: 'var(--radius-full)', border: `1px solid ${color}`, color, fontWeight: 600, whiteSpace: 'nowrap', textTransform: 'uppercase', letterSpacing: '0.03em' }}>
      {label}
    </span>
  );
}

export function StatCard({ label, value }: { label: string; value: React.ReactNode }) {
  return (
    <div style={card}>
      <div style={cardLabel}>{label}</div>
      <div style={{ fontSize: 'var(--text-2xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', marginTop: 4, fontVariantNumeric: 'tabular-nums' }}>{value}</div>
    </div>
  );
}

export function InfoRow({ label, value, mono }: { label: string; value: React.ReactNode; mono?: boolean }) {
  return (
    <div style={{ display: 'flex', justifyContent: 'space-between', gap: 12, padding: '5px 0', borderBottom: '1px solid var(--border-default)' }}>
      <span style={{ fontSize: 12, color: 'var(--text-tertiary)', flexShrink: 0 }}>{label}</span>
      <span style={{ fontSize: 12, color: 'var(--text-secondary)', fontFamily: mono ? 'monospace' : undefined, textAlign: 'right', overflowWrap: 'anywhere' }}>{value ?? '—'}</span>
    </div>
  );
}

export function Pagination({ offset, limit, total, onChange }: { offset: number; limit: number; total: number; onChange: (offset: number) => void }) {
  if (total <= limit && offset === 0) return null;
  return (
    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginTop: 16, gap: 12, flexWrap: 'wrap' }}>
      <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
        {total === 0 ? 0 : offset + 1}–{Math.min(offset + limit, total)} of {total}
      </span>
      <div style={{ display: 'flex', gap: 8 }}>
        <button style={ghostBtn} disabled={offset === 0} onClick={() => onChange(Math.max(0, offset - limit))}>← Prev</button>
        <button style={ghostBtn} disabled={offset + limit >= total} onClick={() => onChange(offset + limit)}>Next →</button>
      </div>
    </div>
  );
}

/** Small indicator of the SSE live feed state. */
export function LiveFeedBadge({ feed }: { feed: MediaFeedState }) {
  const map: Record<string, { c: string; t: string }> = {
    open: { c: '#16a34a', t: 'Live updates' },
    connecting: { c: '#f59e0b', t: 'Connecting…' },
    reconnecting: { c: '#f59e0b', t: 'Reconnecting…' },
    closed: { c: '#ef4444', t: 'Live feed off' },
    idle: { c: 'var(--text-tertiary)', t: 'Live feed idle' },
  };
  const s = map[feed.status] ?? map.idle;
  return (
    <span title={feed.error ?? undefined} style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontSize: 'var(--text-xs)', color: s.c, whiteSpace: 'nowrap' }}>
      <span style={{ width: 7, height: 7, borderRadius: '50%', backgroundColor: s.c }} />
      {s.t}
    </span>
  );
}

// ── Session picker ───────────────────────────────────────────────────────────

/**
 * Selects a session for session-scoped pages (breakout, waiting room, tracks).
 * Lists live sessions by default (GET /sessions?status=live); the admin can
 * switch the status filter. The current value is always kept as an option.
 */
export function SessionPicker({
  projectId,
  value,
  onChange,
  defaultStatus = 'live',
}: {
  projectId: string;
  value: string | null;
  onChange: (sessionId: string | null) => void;
  defaultStatus?: SessionStatus | '';
}) {
  const [status, setStatus] = useState<SessionStatus | ''>(defaultStatus);
  const [sessions, setSessions] = useState<LiveSession[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [current, setCurrent] = useState<LiveSession | null>(null);

  useEffect(() => {
    let alive = true;
    setLoading(true);
    setError(null);
    mediaService.listSessions(projectId, { status, limit: 100 })
      .then((r) => { if (alive) setSessions(r.items); })
      .catch((e) => { if (alive) setError(errorText(e)); })
      .finally(() => { if (alive) setLoading(false); });
    return () => { alive = false; };
  }, [projectId, status]);

  // Resolve the selected session when it is not part of the filtered list.
  useEffect(() => {
    if (!value) { setCurrent(null); return; }
    if (sessions.some((s) => s.id === value)) { setCurrent(null); return; }
    let alive = true;
    mediaService.getSession(projectId, value)
      .then((s) => { if (alive) setCurrent(s); })
      .catch(() => { if (alive) setCurrent(null); });
    return () => { alive = false; };
  }, [projectId, value, sessions]);

  const options = current ? [current, ...sessions] : sessions;

  return (
    <div style={{ display: 'flex', gap: 8, alignItems: 'center', flexWrap: 'wrap', marginBottom: 20 }}>
      <label style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.04em' }}>Session</label>
      <select value={status} onChange={(e) => setStatus(e.target.value as SessionStatus | '')} style={{ ...inputStyle, width: 130 }} aria-label="Session status filter">
        <option value="live">Live</option>
        <option value="waiting">Waiting</option>
        <option value="scheduled">Scheduled</option>
        <option value="ended">Ended</option>
        <option value="">All</option>
      </select>
      <select
        value={value ?? ''}
        onChange={(e) => onChange(e.target.value || null)}
        style={{ ...inputStyle, minWidth: 260, maxWidth: '100%' }}
        aria-label="Session"
      >
        <option value="">{loading ? 'Loading sessions…' : options.length === 0 ? 'No sessions match' : 'Select a session…'}</option>
        {options.map((s) => (
          <option key={s.id} value={s.id}>
            {s.title} · {s.status}{s.voice_room ? ' · voice' : ''} · {s.id.slice(0, 8)}
          </option>
        ))}
      </select>
      {error && <span style={{ fontSize: 'var(--text-xs)', color: '#ef4444' }}>{error}</span>}
    </div>
  );
}

// ── Moderation panel ─────────────────────────────────────────────────────────

const ASSIGNABLE_ROLES: ClassroomRole[] = [
  'teacher', 'co_host', 'assistant_teacher', 'moderator', 'presenter', 'speaker', 'audience', 'viewer', 'guest', 'external_guest',
];

/**
 * Canonical host moderation for one participant:
 * POST /sessions/:sid/participants/:pid/<action> {reason?, role?}.
 * The backend enforces rank rules; its error message and code are shown
 * verbatim (e.g. MEDIA_INSUFFICIENT_RANK) — success is only reported after the
 * server confirmed and the returned participant replaces the local copy.
 */
export function ModerationPanel({
  projectId,
  participant: p,
  onUpdated,
}: {
  projectId: string;
  participant: LiveParticipant;
  onUpdated: (p: LiveParticipant) => void;
}) {
  const [reason, setReason] = useState('');
  const [role, setRole] = useState<ClassroomRole>('moderator');
  // Shared pending lifecycle (useMediaAction): one moderation request at a
  // time, "Saving…" on the pending control, the server's participant replaces
  // the local copy, the server's error (with its MEDIA_* code) on failure.
  const action = useMediaAction();
  const busy = action.pending;

  const clearNotice = action.setNotice;
  useEffect(() => { clearNotice(null); }, [p.id]); // reset the notice when another participant is selected

  const run = (act: ModerationAction, confirmText?: string) =>
    action.run(act, act, () => mediaService.moderateParticipant(projectId, p.session_id, p.id, act, {
      reason: reason.trim() || undefined,
      role: act === 'assign-role' ? role : undefined,
    }), { confirm: confirmText, onSuccess: onUpdated, successText: () => `${act} applied` });

  const removed = p.status === 'kicked' || p.status === 'banned';
  // Server preconditions that are known from the participant row
  // (service/moderation.go): the request would be refused with
  // MEDIA_INVALID_STATE, so the control is disabled with the reason instead
  // of looking operational.
  const onStage = p.participant_state === 'publisher' || p.participant_state === 'presenter' || p.participant_state === 'stage';
  const blockedReason: Partial<Record<ModerationAction, string>> = {
    'approve-stage': p.participant_state !== 'requested' ? 'No pending stage request' : undefined,
    'reject-stage': p.participant_state !== 'requested' ? 'No pending stage request' : undefined,
    'invite-to-stage': p.participant_state === 'publisher' || p.participant_state === 'presenter' ? 'Already on stage' : undefined,
    'remove-from-stage': !onStage ? 'Not on stage' : undefined,
    unmute: p.force_muted ? 'Force-muted — clear the force mute first' : undefined,
  };
  const Btn = ({ action: act, label, tone, confirmText }: { action: ModerationAction; label: string; tone?: 'default' | 'primary' | 'danger' | 'warn'; confirmText?: string }) => (
    <button
      style={{ ...smallBtn(tone), opacity: busy && busy !== act ? 0.6 : 1 }}
      disabled={busy !== null || removed || !!blockedReason[act]}
      title={blockedReason[act] ?? undefined}
      onClick={() => run(act, confirmText)}
    >
      {action.label(act, label)}
    </button>
  );
  const group: React.CSSProperties = { display: 'flex', gap: 5, flexWrap: 'wrap', marginTop: 4 };
  const label: React.CSSProperties = { fontSize: 10, color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.05em', marginTop: 10 };

  return (
    <div>
      {removed && <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', margin: '0 0 8px' }}>Participant was {p.status}; no further moderation is possible.</p>}
      <NoticeBar notice={action.notice} onDismiss={() => action.setNotice(null)} />
      <input
        value={reason}
        onChange={(e) => setReason(e.target.value)}
        placeholder="Reason (optional, sent with the action)"
        style={{ ...inputStyle, width: '100%' }}
      />

      <div style={label}>Audio</div>
      <div style={group}>
        {p.is_muted ? <Btn action="unmute" label="Unmute" /> : <Btn action="mute" label="Mute" />}
        {p.force_muted ? <Btn action="clear-force-mute" label="Clear force-mute" tone="warn" /> : <Btn action="force-mute" label="Force-mute" tone="warn" />}
      </div>

      <div style={label}>Video & layout</div>
      <div style={group}>
        {p.video_hidden ? <Btn action="show-video" label="Show video" /> : <Btn action="hide-video" label="Hide video" />}
        {p.is_pinned ? <Btn action="unpin" label="Unpin" /> : <Btn action="pin" label="Pin" />}
        {p.is_spotlighted ? <Btn action="unspotlight" label="Unspotlight" /> : <Btn action="spotlight" label="Spotlight" />}
      </div>

      <div style={label}>Permissions (camera {p.camera_permission ? 'on' : 'off'} · mic {p.microphone_permission ? 'on' : 'off'} · screen {p.screen_permission ? 'on' : 'off'})</div>
      <div style={group}>
        <Btn action="approve-camera" label="Approve cam" tone="primary" />
        <Btn action="reject-camera" label="Reject cam" />
        <Btn action="revoke-camera" label="Revoke cam" tone="warn" />
      </div>
      <div style={group}>
        <Btn action="approve-microphone" label="Approve mic" tone="primary" />
        <Btn action="reject-microphone" label="Reject mic" />
        <Btn action="revoke-microphone" label="Revoke mic" tone="warn" />
      </div>
      <div style={group}>
        <Btn action="approve-screen" label="Approve screen" tone="primary" />
        <Btn action="reject-screen" label="Reject screen" />
        <Btn action="revoke-screen" label="Revoke screen" tone="warn" />
      </div>

      <div style={label}>Stage (state: {p.participant_state})</div>
      <div style={group}>
        <Btn action="approve-stage" label="Approve stage" tone="primary" />
        <Btn action="reject-stage" label="Reject stage" />
        <Btn action="invite-to-stage" label="Invite to stage" />
        <Btn action="remove-from-stage" label="Remove from stage" tone="warn" />
        <Btn action="promote" label="Promote" tone="primary" />
        <Btn action="demote" label="Demote" tone="warn" />
      </div>

      <div style={label}>Role (current: {p.classroom_role}{p.is_host ? ', host' : ''})</div>
      <div style={{ ...group, alignItems: 'center' }}>
        <select value={role} onChange={(e) => setRole(e.target.value as ClassroomRole)} style={{ ...inputStyle, height: 26, fontSize: 11 }} disabled={removed}>
          {/* guest / external_guest are reserved for guests (service/moderation.go assign-role) */}
          {ASSIGNABLE_ROLES.filter((r) => p.is_guest || (r !== 'guest' && r !== 'external_guest')).map((r) => <option key={r} value={r}>{r}</option>)}
        </select>
        <Btn action="assign-role" label="Assign role" tone="primary" />
      </div>

      <div style={label}>Removal</div>
      <div style={group}>
        <Btn action="kick" label="Kick" tone="danger" confirmText="Kick this participant from the session?" />
        <Btn action="ban" label="Ban" tone="danger" confirmText="Ban this participant? They can never rejoin this session." />
      </div>
    </div>
  );
}

/** Read-only participant facts used by detail side panels. */
export function ParticipantFacts({ p }: { p: LiveParticipant }) {
  return (
    <div>
      <InfoRow label="Participant ID" value={p.id} mono />
      <InfoRow label="Session" value={p.session_id} mono />
      {p.user_id && <InfoRow label="User ID" value={p.user_id} mono />}
      {p.email && <InfoRow label="Email" value={p.email} />}
      <InfoRow label="Status" value={p.status} />
      <InfoRow label="Role / state" value={`${p.role} · ${p.participant_state}`} />
      <InfoRow label="Classroom role" value={p.classroom_role} />
      {p.voice_role && <InfoRow label="Voice role" value={p.voice_role} />}
      <InfoRow label="Host" value={p.is_host ? 'Yes' : 'No'} />
      <InfoRow label="Muted / force-muted" value={`${p.is_muted ? 'yes' : 'no'} / ${p.force_muted ? 'yes' : 'no'}`} />
      <InfoRow label="Can unmute" value={p.can_unmute ? 'Yes' : 'No'} />
      <InfoRow label="Publish permission" value={p.publish_permission ? 'Yes' : 'No'} />
      <InfoRow label="Media (cam/mic/screen)" value={`${p.camera_enabled ? 'on' : 'off'} / ${p.microphone_enabled ? 'on' : 'off'} / ${p.screen_share_active ? 'on' : 'off'}`} />
      <InfoRow label="Speaking" value={p.is_speaking ? `yes${p.audio_level != null ? ` (${p.audio_level.toFixed(0)})` : ''}` : 'no'} />
      {p.request_type && <InfoRow label="Pending request" value={`${p.request_type}${p.request_reason ? ` — ${p.request_reason}` : ''}`} />}
      {p.hand_raised_at && <InfoRow label="Hand raised" value={formatTime(p.hand_raised_at)} />}
      <InfoRow label="Connection" value={`${p.connection_state} · ${p.network_quality}`} />
      {p.connection_score != null && <InfoRow label="Score" value={`${p.connection_score}/100`} />}
      {p.bitrate_kbps != null && <InfoRow label="Bitrate" value={`${p.bitrate_kbps} kbps`} />}
      {p.rtt_ms != null && <InfoRow label="RTT" value={`${p.rtt_ms} ms`} />}
      {p.packet_loss_pct != null && <InfoRow label="Packet loss" value={`${p.packet_loss_pct.toFixed(1)}%`} />}
      {p.jitter_ms != null && <InfoRow label="Jitter" value={`${p.jitter_ms.toFixed(1)} ms`} />}
      {p.ice_state && <InfoRow label="ICE / DTLS" value={`${p.ice_state} / ${p.dtls_state ?? '—'}`} />}
      {p.ip_address && <InfoRow label="IP" value={p.ip_address} mono />}
      {p.browser && <InfoRow label="Browser" value={`${p.browser}${p.browser_version ? ` ${p.browser_version}` : ''}`} />}
      {p.os && <InfoRow label="OS" value={p.os} />}
      {p.device_type && <InfoRow label="Device" value={p.device_type} />}
      {p.platform && <InfoRow label="Platform" value={p.platform} />}
      {p.sdk_version && <InfoRow label="SDK" value={p.sdk_version} />}
      {p.user_agent && <InfoRow label="User agent" value={p.user_agent} />}
      <InfoRow label="Reconnects" value={String(p.reconnect_count)} />
      {p.disconnect_reason && <InfoRow label="Disconnect reason" value={p.disconnect_reason} />}
      <InfoRow label="Joined" value={formatDate(p.joined_at)} />
      {p.left_at && <InfoRow label="Left" value={formatDate(p.left_at)} />}
      <InfoRow label="Duration" value={formatDuration(p.duration_sec)} />
    </div>
  );
}

export function SidePanel({ title, subtitle, onClose, children }: { title: string; subtitle?: string; onClose: () => void; children: React.ReactNode }) {
  return (
    <div style={{
      width: 340, maxWidth: '100%', flexShrink: 0, border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)',
      backgroundColor: 'var(--bg-secondary)', position: 'sticky', top: 32, maxHeight: 'calc(100vh - 80px)', overflowY: 'auto',
    }}>
      <div style={{ padding: '14px 16px', borderBottom: '1px solid var(--border-default)', display: 'flex', alignItems: 'center', gap: 10 }}>
        <div style={{ flex: 1, minWidth: 0 }}>
          <div style={{ fontSize: 'var(--text-sm)', fontWeight: 600, color: 'var(--text-primary)', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{title}</div>
          {subtitle && <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{subtitle}</div>}
        </div>
        <button onClick={onClose} aria-label="Close" style={{ background: 'none', border: 'none', color: 'var(--text-tertiary)', cursor: 'pointer', fontSize: 18, lineHeight: 1, padding: 0 }}>×</button>
      </div>
      <div style={{ padding: 16 }}>{children}</div>
    </div>
  );
}

/** Decodes an audit `metadata` field (base64 JSON from Go `[]byte`, or an object). */
export function decodeMetadata(m: unknown): Record<string, unknown> | null {
  if (!m) return null;
  if (typeof m === 'object') return m as Record<string, unknown>;
  if (typeof m === 'string') {
    try { return JSON.parse(m) as Record<string, unknown>; } catch { /* maybe base64 */ }
    try { return JSON.parse(atob(m)) as Record<string, unknown>; } catch { return null; }
  }
  return null;
}

// ── Tracks table ─────────────────────────────────────────────────────────────

export function TracksTable({ tracks, names }: { tracks: LiveTrack[]; names: Map<string, LiveParticipant> }) {
  return (
    <div style={tableWrap}>
      <table style={{ width: '100%', borderCollapse: 'collapse' }}>
        <thead><tr style={{ backgroundColor: 'var(--bg-tertiary)' }}>
          {['Participant', 'Kind', 'Source', 'Codec', 'SSRC / MID', 'Packets', 'Bytes', 'Started', 'Duration', 'State'].map((h) => <th key={h} style={th}>{h}</th>)}
        </tr></thead>
        <tbody>
          {tracks.length === 0 ? <tr><td colSpan={10} style={emptyCell}>No tracks recorded for this session.</td></tr> : tracks.map((t) => (
            <tr key={t.id} style={{ borderTop: '1px solid var(--border-default)' }}>
              <td style={{ ...td, color: 'var(--text-primary)' }}>{participantName(names.get(t.participant_id) ?? { id: t.participant_id, is_guest: false })}</td>
              <td style={td}>{t.kind}</td>
              <td style={td}><Pill label={t.source} color={t.source === 'screen' ? '#f59e0b' : t.source === 'camera' ? '#6366f1' : t.source === 'microphone' ? '#10b981' : undefined} /></td>
              <td style={td}>{t.codec ?? '—'}</td>
              <td style={{ ...td, fontFamily: 'monospace', fontSize: 11 }}>{t.ssrc ?? '—'} / {t.mid ?? '—'}</td>
              <td style={td}>{t.packets_sent.toLocaleString()}</td>
              <td style={td}>{formatBytes(t.bytes_sent)}</td>
              <td style={{ ...td, fontSize: 11 }}>{formatTime(t.started_at)}</td>
              <td style={td}>{t.ended_at ? formatDuration(t.duration_sec) : 'active'}</td>
              <td style={td}>{t.ended_at ? 'ended' : <Pill label="live" color="#16a34a" />}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

