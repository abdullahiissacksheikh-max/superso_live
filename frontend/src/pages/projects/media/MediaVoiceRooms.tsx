import { useState, useEffect, useCallback } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  mediaService,
  type VoiceRoom,
  type VoiceRoomType,
  type SessionVisibility,
  type CreateVoiceRoomRequest,
} from '../../../services/media.service';
import { useMediaEvents } from '../../../hooks/useMediaEvents';
import { errorText, LiveFeedBadge, Pagination } from './shared';
import { useLatestOnly, useMediaAction } from './useMediaAction';

// ── Main page ─────────────────────────────────────────────────────────────────

export default function MediaVoiceRoomsPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [rooms, setRooms] = useState<VoiceRoom[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [showCreate, setShowCreate] = useState(false);
  // Shared pending lifecycle (useMediaAction): one request at a time,
  // "Saving…" on the pending button, the server's room replaces the card.
  const action = useMediaAction();
  const actionError = action.notice?.kind === 'err' ? action.notice.text : null;
  const reads = useLatestOnly();
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const PAGE_SIZE = 50;

  const load = useCallback(() => {
    if (!id) return;
    setLoading(true);
    setError(null);
    const current = reads.begin(); // an older, slower read never overwrites a newer one
    mediaService
      .listVoiceRooms(id, { limit: PAGE_SIZE, offset })
      .then((res) => { if (current()) { setRooms(res.items); setTotal(res.total); } })
      .catch((e) => setError(errorText(e, 'Failed to load voice rooms')))
      .finally(() => setLoading(false));
  }, [id, offset]);

  useEffect(() => { load(); }, [load]);

  const feed = useMediaEvents(id, null, () => load(), {
    throttleMs: 1500,
    filter: (e) => e.event.startsWith('voice_room.') || e.event.startsWith('session_') || e.event === 'voice.participant_joined' || e.event === 'participant_left',
  });

  const roomAction = (roomId: string, op: string, label: string, fn: () => Promise<VoiceRoom>, confirm?: string) => {
    void action.run(`${roomId}:${op}`, label, fn, {
      confirm,
      onSuccess: (updated) => { reads.begin(); setRooms((prev) => prev.map((r) => (r.id === roomId ? updated : r))); },
      successText: () => null,
    });
  };
  const handleStart = (roomId: string) => id && roomAction(roomId, 'start', 'Start voice room', () => mediaService.startVoiceRoom(id, roomId));
  const handleEnd = (roomId: string) => id && roomAction(roomId, 'end', 'End voice room', () => mediaService.endVoiceRoom(id, roomId), 'End this live voice room for everyone?');

  // Live rooms first, then most recent
  const liveRooms = rooms.filter((r) => r.status === 'live');
  const otherRooms = rooms.filter((r) => r.status !== 'live');

  return (
    <div style={{ padding: 32 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 24 }}>
        <div>
          <h2 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>
            Voice Rooms
          </h2>
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginTop: 4 }}>
            Enterprise audio rooms with roles, hand raises, and moderation · {total} room{total !== 1 ? 's' : ''} · <LiveFeedBadge feed={feed} />
          </p>
        </div>
        <button onClick={() => setShowCreate(true)} style={primaryBtnStyle}>
          + New Voice Room
        </button>
      </div>

      {actionError && <ErrorBanner message={actionError} onDismiss={() => action.setNotice(null)} />}

      {loading ? (
        <LoadingRows />
      ) : error ? (
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--error)' }}>{error}</p>
      ) : rooms.length === 0 ? (
        <EmptyBox onCreate={() => setShowCreate(true)} />
      ) : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
          {/* Live rooms */}
          {liveRooms.length > 0 && (
            <>
              <SectionDivider label="Live" count={liveRooms.length} />
              {liveRooms.map((r) => (
                <VoiceRoomCard
                  key={r.id}
                  room={r}
                  onStart={() => handleStart(r.id)}
                  onEnd={() => handleEnd(r.id)}
                  busy={action.busy}
                  label={(op, idle) => action.label(`${r.id}:${op}`, idle)}
                  onManage={() => id && navigate(`/dashboard/projects/${id}/media/voice-rooms/${r.id}`)}
                  onClick={() => id && navigate(`/dashboard/projects/${id}/media/voice-rooms/${r.id}`)}
                />
              ))}
            </>
          )}
          {/* Other rooms */}
          {otherRooms.length > 0 && (
            <>
              {liveRooms.length > 0 && <SectionDivider label="Other" count={otherRooms.length} />}
              {otherRooms.map((r) => (
                <VoiceRoomCard
                  key={r.id}
                  room={r}
                  onStart={() => handleStart(r.id)}
                  onEnd={() => handleEnd(r.id)}
                  busy={action.busy}
                  label={(op, idle) => action.label(`${r.id}:${op}`, idle)}
                  onManage={() => id && navigate(`/dashboard/projects/${id}/media/voice-rooms/${r.id}`)}
                  onClick={() => id && navigate(`/dashboard/projects/${id}/media/voice-rooms/${r.id}`)}
                />
              ))}
            </>
          )}
        </div>
      )}
      {!loading && !error && <Pagination offset={offset} limit={PAGE_SIZE} total={total} onChange={setOffset} />}

      {showCreate && id && (
        <CreateVoiceRoomModal
          projectId={id}
          onCreated={(r) => { setRooms((prev) => [r, ...prev]); setShowCreate(false); }}
          onClose={() => setShowCreate(false)}
        />
      )}
    </div>
  );
}

// ── Voice Room Card ───────────────────────────────────────────────────────────

function VoiceRoomCard({
  room: r,
  onStart,
  onEnd,
  onManage,
  onClick,
  busy,
  label,
}: {
  room: VoiceRoom;
  busy: boolean;
  label: (op: string, idle: string) => string;
  onStart: () => void;
  onEnd: () => void;
  onManage: () => void;
  onClick: () => void;
}) {
  const isLive = r.status === 'live';
  const isPending = r.status === 'scheduled' || r.status === 'waiting';

  return (
    <div
      onClick={onClick}
      style={{
        padding: '14px 16px',
        borderRadius: 'var(--radius-lg)',
        border: `1px solid ${isLive ? 'rgba(22,163,74,0.3)' : 'var(--border-default)'}`,
        backgroundColor: isLive ? 'rgba(22,163,74,0.04)' : 'var(--bg-secondary)',
        display: 'flex',
        alignItems: 'center',
        gap: 14,
        cursor: 'pointer',
        transition: 'border-color 0.15s, background-color 0.15s',
      }}
      onMouseEnter={(e) => { if (!isLive) e.currentTarget.style.borderColor = 'var(--border-strong)'; }}
      onMouseLeave={(e) => { if (!isLive) e.currentTarget.style.borderColor = 'var(--border-default)'; }}
    >
      {/* Icon */}
      <div style={{
        width: 38, height: 38, borderRadius: 'var(--radius-md)',
        backgroundColor: isLive ? 'rgba(22,163,74,0.12)' : 'var(--bg-tertiary)',
        display: 'flex', alignItems: 'center', justifyContent: 'center', flexShrink: 0,
        color: isLive ? '#16a34a' : 'var(--text-tertiary)',
        position: 'relative',
      }}>
        <MicIcon />
        {isLive && (
          <span style={{
            position: 'absolute', top: -3, right: -3,
            width: 10, height: 10, borderRadius: '50%',
            backgroundColor: '#16a34a',
            border: '2px solid var(--bg-secondary)',
            animation: 'pulse 2s ease-in-out infinite',
          }} />
        )}
      </div>

      {/* Title + meta */}
      <div style={{ flex: 1, minWidth: 0 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
          <span style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)' }}>
            {r.title}
          </span>
          {isLive && <LiveBadge />}
          <RoomTypeBadge type={r.room_type ?? 'open'} />
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginTop: 4, flexWrap: 'wrap' }}>
          {isLive && (
            <>
              <MetaChip icon={<ListenerIcon />} label={`${r.total_participants} joined · peak ${r.peak_participants}`} color="#16a34a" />
              {r.require_hand_raise && <MetaChip icon={<HandIcon />} label="hand raise required" color="#d97706" />}
              {r.allow_listeners_to_speak && <MetaChip icon={<SpeakerIcon />} label="listeners may speak" />}
            </>
          )}
          {!isLive && (
            <>
              <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
                {r.total_participants} total participants
              </span>
              {r.duration_sec > 0 && (
                <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
                  {formatDuration(r.duration_sec)}
                </span>
              )}
            </>
          )}
        </div>
      </div>

      {/* Actions */}
      <div
        style={{ display: 'flex', gap: 6, flexShrink: 0 }}
        onClick={(e) => e.stopPropagation()}
      >
        {isPending && (
          <ActionBtn label={label('start', 'Start')} color="#16a34a" onClick={onStart} disabled={busy} />
        )}
        {isLive && (
          <>
            <ActionBtn label="Manage" color="var(--accent)" onClick={onManage} />
            <ActionBtn label={label('end', 'End')} color="#dc2626" onClick={onEnd} disabled={busy} />
          </>
        )}
      </div>
    </div>
  );
}

// ── Create Modal ──────────────────────────────────────────────────────────────

function CreateVoiceRoomModal({
  projectId,
  onCreated,
  onClose,
}: {
  projectId: string;
  onCreated: (r: VoiceRoom) => void;
  onClose: () => void;
}) {
  const [title, setTitle] = useState('');
  const [roomType, setRoomType] = useState<VoiceRoomType>('open');
  const [visibility, setVisibility] = useState<SessionVisibility>('public');
  const [allowListeners, setAllowListeners] = useState(true);
  const [requireHand, setRequireHand] = useState(false);
  const [saving, setSaving] = useState(false);
  const [err, setErr] = useState<string | null>(null);

  const submit = async () => {
    if (!title.trim()) { setErr('Title is required'); return; }
    setSaving(true); setErr(null);
    try {
      const req: CreateVoiceRoomRequest = {
        title,
        room_type: roomType,
        visibility,
        allow_listeners_to_speak: allowListeners,
        require_hand_raise: requireHand,
      };
      const r = await mediaService.createVoiceRoom(projectId, req);
      onCreated(r);
    } catch (e) {
      setErr(errorText(e, 'Failed to create voice room'));
    } finally { setSaving(false); }
  };

  return (
    <Overlay onClose={onClose}>
      <div style={{ ...modalStyle, width: 440 }}>
        <div style={modalHeaderStyle}>
          <h3 style={modalTitleStyle}>New Voice Room</h3>
          <button onClick={onClose} style={closeBtn}>×</button>
        </div>

        <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
          <div>
            <label style={labelStyle}>Room Name</label>
            <input value={title} onChange={(e) => setTitle(e.target.value)} placeholder="e.g. Team Standup" style={inputStyle} autoFocus />
          </div>

          <div>
            <label style={labelStyle}>Room Type</label>
            <select value={roomType} onChange={(e) => setRoomType(e.target.value as VoiceRoomType)} style={inputStyle}>
              <option value="open">Open — everyone can speak</option>
              <option value="stage">Stage — only host/speakers</option>
              <option value="moderated">Moderated — hand raise required</option>
            </select>
          </div>

          <div>
            <label style={labelStyle}>Visibility</label>
            <select value={visibility} onChange={(e) => setVisibility(e.target.value as SessionVisibility)} style={inputStyle}>
              <option value="public">Public</option>
              <option value="private">Private</option>
              <option value="invite_only">Invite Only</option>
            </select>
          </div>

          <div style={{ display: 'flex', flexDirection: 'column', gap: 8, paddingTop: 4 }}>
            <CheckRow
              label="Allow listeners to request speaker role"
              checked={allowListeners}
              onChange={setAllowListeners}
            />
            <CheckRow
              label="Require hand raise to speak"
              checked={requireHand}
              onChange={setRequireHand}
            />
          </div>
        </div>

        {err && <p style={{ margin: '10px 0 0', fontSize: 'var(--text-xs)', color: 'var(--error)' }}>{err}</p>}
        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8, marginTop: 20 }}>
          <button onClick={onClose} style={cancelBtnStyle}>Cancel</button>
          <button onClick={submit} disabled={saving} style={primaryBtnStyle}>{saving ? 'Creating…' : 'Create Room'}</button>
        </div>
      </div>
    </Overlay>
  );
}

// ── Micro components ──────────────────────────────────────────────────────────

function SectionDivider({ label, count }: { label: string; count: number }) {
  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 8, margin: '8px 0 2px', padding: '0 4px' }}>
      <span style={{ fontSize: '0.65rem', fontWeight: 'var(--font-semibold)', letterSpacing: '0.06em', textTransform: 'uppercase', color: 'var(--text-tertiary)' }}>
        {label}
      </span>
      <span style={{ fontSize: '0.65rem', color: 'var(--text-tertiary)' }}>· {count}</span>
    </div>
  );
}

function LiveBadge() {
  return (
    <span style={{
      display: 'inline-flex', alignItems: 'center', gap: 4,
      fontSize: '0.6rem', fontWeight: 'var(--font-semibold)', letterSpacing: '0.08em',
      textTransform: 'uppercase', color: '#16a34a',
      backgroundColor: 'rgba(22,163,74,0.1)', border: '1px solid rgba(22,163,74,0.2)',
      borderRadius: 4, padding: '1px 6px',
    }}>
      <span style={{ width: 5, height: 5, borderRadius: '50%', backgroundColor: '#16a34a', flexShrink: 0 }} />
      LIVE
    </span>
  );
}

const ROOM_TYPE_COLORS: Record<VoiceRoomType, { bg: string; fg: string }> = {
  open:      { bg: 'rgba(59,130,246,0.08)',  fg: '#3b82f6' },
  stage:     { bg: 'rgba(168,85,247,0.08)', fg: '#a855f7' },
  moderated: { bg: 'rgba(245,158,11,0.08)', fg: '#f59e0b' },
};

function RoomTypeBadge({ type }: { type: VoiceRoomType }) {
  const c = ROOM_TYPE_COLORS[type] ?? ROOM_TYPE_COLORS.open;
  return (
    <span style={{
      fontSize: '0.6rem', fontWeight: 'var(--font-medium)', letterSpacing: '0.04em',
      color: c.fg, backgroundColor: c.bg, borderRadius: 4, padding: '1px 6px',
      textTransform: 'capitalize',
    }}>
      {type}
    </span>
  );
}

function MetaChip({ icon, label, color }: { icon: React.ReactNode; label: string; color?: string }) {
  return (
    <span style={{ display: 'flex', alignItems: 'center', gap: 3, fontSize: 'var(--text-xs)', color: color ?? 'var(--text-tertiary)' }}>
      {icon}
      {label}
    </span>
  );
}

function CheckRow({ label, checked, onChange }: { label: string; checked: boolean; onChange: (v: boolean) => void }) {
  return (
    <label style={{ display: 'flex', alignItems: 'center', gap: 8, cursor: 'pointer' }}>
      <input type="checkbox" checked={checked} onChange={(e) => onChange(e.target.checked)} style={{ cursor: 'pointer' }} />
      <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>{label}</span>
    </label>
  );
}

function Overlay({ children, onClose }: { children: React.ReactNode; onClose: () => void }) {
  return (
    <div onClick={onClose} style={{ position: 'fixed', inset: 0, backgroundColor: 'rgba(0,0,0,0.5)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 1000 }}>
      <div onClick={(e) => e.stopPropagation()}>{children}</div>
    </div>
  );
}

function EmptyBox({ onCreate }: { onCreate: () => void }) {
  return (
    <div style={{ padding: '64px 0', textAlign: 'center' }}>
      <div style={{ width: 48, height: 48, borderRadius: 'var(--radius-lg)', backgroundColor: 'var(--bg-tertiary)', display: 'flex', alignItems: 'center', justifyContent: 'center', margin: '0 auto 16px', color: 'var(--text-tertiary)' }}>
        <MicIcon size={22} />
      </div>
      <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginBottom: 4 }}>No voice rooms yet.</p>
      <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginBottom: 20 }}>Create your first room to get started with enterprise audio.</p>
      <button onClick={onCreate} style={primaryBtnStyle}>Create Voice Room</button>
    </div>
  );
}

function ErrorBanner({ message, onDismiss }: { message: string; onDismiss: () => void }) {
  return (
    <div style={{ marginBottom: 16, padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: 'rgba(239,68,68,0.08)', border: '1px solid rgba(239,68,68,0.2)', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
      <p style={{ margin: 0, fontSize: 'var(--text-sm)', color: 'var(--error)' }}>{message}</p>
      <button onClick={onDismiss} style={{ background: 'none', border: 'none', color: 'var(--error)', cursor: 'pointer', fontSize: 16, lineHeight: 1, padding: 0 }}>×</button>
    </div>
  );
}

function LoadingRows() {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
      {[0, 1, 2].map((i) => (
        <div key={i} style={{ height: 66, borderRadius: 'var(--radius-lg)', backgroundColor: 'var(--bg-secondary)', border: '1px solid var(--border-default)', animation: 'pulse 1.5s ease-in-out infinite' }} />
      ))}
    </div>
  );
}

function ActionBtn({ label, color, onClick, disabled = false }: { label: string; color: string; onClick: () => void; disabled?: boolean }) {
  return (
    <button onClick={onClick} disabled={disabled} style={{ height: 28, padding: '0 10px', borderRadius: 'var(--radius-md)', border: `1px solid ${color}`, backgroundColor: 'transparent', color, fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)', cursor: disabled ? 'default' : 'pointer', opacity: disabled ? 0.6 : 1 }}>
      {label}
    </button>
  );
}

// ── Icons ─────────────────────────────────────────────────────────────────────

function MicIcon({ size = 16 }: { size?: number }) {
  return <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><rect x="9" y="2" width="6" height="11" rx="3" /><path d="M5 10a7 7 0 0 0 14 0M12 19v4M8 23h8" /></svg>;
}

function SpeakerIcon() {
  return <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5" /><path d="M19.07 4.93a10 10 0 0 1 0 14.14M15.54 8.46a5 5 0 0 1 0 7.07" /></svg>;
}

function ListenerIcon() {
  return <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round"><circle cx="12" cy="12" r="10" /><path d="M8 12h8M12 8v8" /></svg>;
}

function HandIcon() {
  return <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round"><path d="M18 11V6a2 2 0 0 0-2-2v0a2 2 0 0 0-2 2v0M14 10V4a2 2 0 0 0-2-2v0a2 2 0 0 0-2 2v2M10 10.5V6a2 2 0 0 0-2-2v0a2 2 0 0 0-2 2v8" /><path d="M18 8a2 2 0 0 1 4 0v6a8 8 0 0 1-8 8h-2c-2.8 0-4.5-.86-5.99-2.34l-3.6-3.6a2 2 0 0 1 2.83-2.82L7 15" /></svg>;
}

// ── Utilities ─────────────────────────────────────────────────────────────────

function formatDuration(sec: number): string {
  const h = Math.floor(sec / 3600); const m = Math.floor((sec % 3600) / 60);
  return h > 0 ? `${h}h ${m}m` : `${m}m`;
}

// ── Styles ────────────────────────────────────────────────────────────────────

const primaryBtnStyle: React.CSSProperties = { height: 36, padding: '0 16px', borderRadius: 'var(--radius-md)', border: 'none', backgroundColor: 'var(--accent)', color: 'var(--text-on-accent)', fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', cursor: 'pointer' };
const cancelBtnStyle: React.CSSProperties = { height: 36, padding: '0 16px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', backgroundColor: 'transparent', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer' };
const inputStyle: React.CSSProperties = { width: '100%', height: 36, padding: '0 10px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-secondary)', color: 'var(--text-primary)', fontSize: 'var(--text-sm)', boxSizing: 'border-box' };
const labelStyle: React.CSSProperties = { display: 'block', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)', marginBottom: 6, textTransform: 'uppercase' as const, letterSpacing: '0.04em' };
const modalStyle: React.CSSProperties = { backgroundColor: 'var(--bg-primary)', borderRadius: 'var(--radius-lg)', border: '1px solid var(--border-default)', padding: 24 };
const modalHeaderStyle: React.CSSProperties = { display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 20 };
const modalTitleStyle: React.CSSProperties = { margin: 0, fontSize: 'var(--text-base)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' };
const closeBtn: React.CSSProperties = { background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-tertiary)', fontSize: 18, lineHeight: 1 };
