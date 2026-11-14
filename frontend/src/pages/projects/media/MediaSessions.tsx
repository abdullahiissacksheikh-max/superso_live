import { useState, useEffect, useCallback } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  mediaService,
  type LiveSession,
  type CreateSessionRequest,
  type SessionStatus,
} from '../../../services/media.service';
import { useMediaEvents } from '../../../hooks/useMediaEvents';
import { errorText, LiveFeedBadge, SESSION_STATUS_COLOR as STATUS_COLORS } from './shared';
import { useLatestOnly, useMediaAction } from './useMediaAction';

const STATUS_FILTERS: { label: string; value: string }[] = [
  { label: 'All', value: '' },
  { label: 'Live', value: 'live' },
  { label: 'Waiting', value: 'waiting' },
  { label: 'Scheduled', value: 'scheduled' },
  { label: 'Ended', value: 'ended' },
  { label: 'Cancelled', value: 'cancelled' },
  { label: 'Archived', value: 'archived' },
];

export default function MediaSessionsPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [sessions, setSessions] = useState<LiveSession[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [status, setStatus] = useState<SessionStatus | ''>('');
  const [offset, setOffset] = useState(0);
  const [showCreate, setShowCreate] = useState(false);
  // Row actions share one pending lifecycle (useMediaAction): one request at a
  // time, "Saving…" on the pending button, the server's session replaces the
  // row, the server's error is shown on failure.
  const action = useMediaAction();
  const actionError = action.notice?.kind === 'err' ? action.notice.text : null;
  const reads = useLatestOnly();
  // Session queued for permanent deletion — drives the confirmation dialog.
  const [pendingDelete, setPendingDelete] = useState<LiveSession | null>(null);
  const [deleting, setDeleting] = useState(false);
  const [toast, setToast] = useState<{ kind: 'success' | 'error'; text: string } | null>(null);

  const limit = 20;

  const load = useCallback(() => {
    if (!id) return;
    setLoading(true);
    setError(null);
    const current = reads.begin(); // an older, slower read never overwrites a newer one
    mediaService
      .listSessions(id, { limit, offset, status })
      .then((res) => { if (current()) { setSessions(res.items); setTotal(res.total); } })
      .catch((e) => setError(errorText(e, 'Failed to load sessions')))
      .finally(() => setLoading(false));
  }, [id, status, offset]);

  useEffect(() => { load(); }, [load]);

  // Project-wide live feed: refresh the list on session lifecycle changes.
  const feed = useMediaEvents(id, null, () => load(), {
    throttleMs: 1500,
    filter: (e) => e.event.startsWith('session_') || e.event === 'voice_room.started' || e.event === 'voice_room.updated' || e.event === 'participant_joined' || e.event === 'participant_left',
  });

  // Auto-dismiss toasts.
  useEffect(() => {
    if (!toast) return;
    const t = setTimeout(() => setToast(null), 4000);
    return () => clearTimeout(t);
  }, [toast]);

  const rowAction = (sessionId: string, op: string, label: string, fn: () => Promise<LiveSession>, confirm?: string) => {
    if (!id) return;
    void action.run(`${sessionId}:${op}`, label, fn, {
      confirm,
      onSuccess: (updated) => { reads.begin(); setSessions((prev) => prev.map((s) => (s.id === sessionId ? updated : s))); },
      successText: () => null,
    });
  };
  const handleStart = (sessionId: string) => id && rowAction(sessionId, 'start', 'Start session', () => mediaService.startSession(id, sessionId));
  const handleEnd = (sessionId: string) => id && rowAction(sessionId, 'end', 'End session', () => mediaService.endSession(id, sessionId), 'End this live session for everyone?');
  const handleCancel = (sessionId: string) => id && rowAction(sessionId, 'cancel', 'Cancel session', () => mediaService.cancelSession(id, sessionId), 'Cancel this session? History is kept.');
  const handleArchive = (sessionId: string) => id && rowAction(sessionId, 'archive', 'Archive session', () => mediaService.archiveSession(id, sessionId));

  /**
   * Permanently deletes the session queued in `pendingDelete`.
   * Guarded by the confirmation dialog; `deleting` prevents duplicate submits.
   * Re-loads the list afterwards so pagination totals and the active status
   * filter stay correct rather than drifting from the server.
   */
  const confirmDelete = async () => {
    if (!id || !pendingDelete || deleting) return;
    setDeleting(true);
    action.setNotice(null);
    try {
      await mediaService.purgeSession(id, pendingDelete.id);
      // Remove immediately for instant feedback, then reconcile with the server.
      setSessions((prev) => prev.filter((s) => s.id !== pendingDelete.id));
      setTotal((t) => Math.max(0, t - 1));
      setPendingDelete(null);
      setToast({ kind: 'success', text: 'Session deleted' });
      load();
    } catch (e) {
      setToast({ kind: 'error', text: errorText(e, 'Failed to delete session') });
    } finally {
      setDeleting(false);
    }
  };

  return (
    <div style={{ padding: 32 }}>
      {/* Header */}
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 24 }}>
        <div>
          <h2 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>
            Live Sessions
          </h2>
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginTop: 4 }}>
            {total} total session{total !== 1 ? 's' : ''} · <LiveFeedBadge feed={feed} />
          </p>
        </div>
        <button
          onClick={() => setShowCreate(true)}
          style={{
            height: 36, padding: '0 16px', borderRadius: 'var(--radius-md)',
            border: 'none', backgroundColor: 'var(--accent)', color: 'var(--text-on-accent)',
            fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', cursor: 'pointer',
          }}
        >
          + New Session
        </button>
      </div>

      {/* Status filter */}
      <div style={{ display: 'flex', gap: 8, marginBottom: 20 }}>
        {STATUS_FILTERS.map((f) => (
          <button
            key={f.value}
            onClick={() => { setStatus(f.value as SessionStatus | ''); setOffset(0); }}
            style={{
              height: 30, padding: '0 12px', borderRadius: 'var(--radius-full)',
              border: `1px solid ${status === f.value ? 'var(--accent)' : 'var(--border-default)'}`,
              backgroundColor: status === f.value ? 'rgba(99,102,241,0.1)' : 'transparent',
              color: status === f.value ? 'var(--accent)' : 'var(--text-secondary)',
              fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)', cursor: 'pointer',
              transition: 'all var(--transition-fast)',
            }}
          >
            {f.label}
          </button>
        ))}
      </div>

      {actionError && (
        <div style={{ marginBottom: 16, padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: 'rgba(239,68,68,0.08)', border: '1px solid rgba(239,68,68,0.2)' }}>
          <p style={{ margin: 0, fontSize: 'var(--text-sm)', color: 'var(--error)' }}>{actionError}</p>
        </div>
      )}

      {loading ? (
        <LoadingState />
      ) : error ? (
        <PageError message={error} onRetry={load} />
      ) : sessions.length === 0 ? (
        <EmptyState onCreate={() => setShowCreate(true)} filter={status} />
      ) : (
        <>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            {sessions.map((s) => (
              <SessionRow
                key={s.id}
                session={s}
                onStart={() => handleStart(s.id)}
                onEnd={() => handleEnd(s.id)}
                onDelete={() => handleCancel(s.id)}
                onArchive={() => handleArchive(s.id)}
                onPurge={() => setPendingDelete(s)}
                busy={action.busy}
                label={(op, idle) => action.label(`${s.id}:${op}`, idle)}
                onView={() => navigate(`/dashboard/projects/${id}/media/sessions/${s.id}`)}
              />
            ))}
          </div>

          {/* Pagination */}
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginTop: 20 }}>
            <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
              Showing {offset + 1}–{Math.min(offset + limit, total)} of {total}
            </span>
            <div style={{ display: 'flex', gap: 8 }}>
              <PageBtn label="← Prev" disabled={offset === 0} onClick={() => setOffset(Math.max(0, offset - limit))} />
              <PageBtn label="Next →" disabled={offset + limit >= total} onClick={() => setOffset(offset + limit)} />
            </div>
          </div>
        </>
      )}

      {showCreate && id && (
        <CreateSessionModal
          projectId={id}
          onCreated={(s) => { setSessions((prev) => [s, ...prev]); setTotal((t) => t + 1); setShowCreate(false); }}
          onClose={() => setShowCreate(false)}
        />
      )}

      {pendingDelete && (
        <Overlay onClose={() => { if (!deleting) setPendingDelete(null); }}>
        <ModalCard title="Delete Session" onClose={() => { if (!deleting) setPendingDelete(null); }}>
          <p style={{ margin: 0, fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', lineHeight: 1.6 }}>
            This will permanently remove the session and its runtime records.
            This action cannot be undone.
          </p>
          <p style={{ margin: '10px 0 0', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
            {pendingDelete.title}
          </p>
          <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8, marginTop: 20 }}>
            <button
              onClick={() => setPendingDelete(null)}
              disabled={deleting}
              style={{
                height: 34, padding: '0 14px', borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)', backgroundColor: 'transparent',
                color: 'var(--text-secondary)', fontSize: 'var(--text-sm)',
                cursor: deleting ? 'default' : 'pointer', opacity: deleting ? 0.5 : 1,
              }}
            >
              Cancel
            </button>
            <button
              onClick={confirmDelete}
              disabled={deleting}
              style={{
                height: 34, padding: '0 14px', borderRadius: 'var(--radius-md)',
                border: 'none', backgroundColor: 'var(--error)', color: '#fff',
                fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)',
                cursor: deleting ? 'default' : 'pointer', opacity: deleting ? 0.7 : 1,
                display: 'flex', alignItems: 'center', gap: 8,
              }}
            >
              {/* Reuses the page's shared Spinner; wrapper recolours the
                  stroke to white for legibility on the red button. */}
              {deleting && (
                <span style={{ display: 'inline-flex', color: '#fff', ['--text-tertiary' as string]: '#fff' }}>
                  <Spinner />
                </span>
              )}
              {deleting ? 'Deleting…' : 'Delete'}
            </button>
          </div>
        </ModalCard>
        </Overlay>
      )}

      {toast && <Toast kind={toast.kind} text={toast.text} onClose={() => setToast(null)} />}
    </div>
  );
}

/** Transient bottom-right notification. Auto-dismisses after 4s. */
function Toast({ kind, text, onClose }: { kind: 'success' | 'error'; text: string; onClose: () => void }) {
  const accent = kind === 'success' ? '#16a34a' : 'var(--error)';
  return (
    <div
      role="status"
      onClick={onClose}
      style={{
        position: 'fixed', right: 24, bottom: 24, zIndex: 1000,
        minWidth: 240, maxWidth: 420,
        padding: '12px 16px',
        borderRadius: 'var(--radius-lg)',
        border: `1px solid ${accent}`,
        backgroundColor: 'var(--bg-secondary)',
        boxShadow: '0 8px 24px rgba(0,0,0,0.35)',
        display: 'flex', alignItems: 'center', gap: 10,
        cursor: 'pointer',
      }}
    >
      <span style={{ width: 8, height: 8, borderRadius: '50%', backgroundColor: accent, flexShrink: 0 }} />
      <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>{text}</span>
    </div>
  );
}

function SessionRow({
  session,
  onStart,
  onEnd,
  onDelete,
  onPurge,
  onArchive,
  onView,
  busy,
  label,
}: {
  session: LiveSession;
  busy: boolean;
  label: (op: string, idle: string) => string;
  onStart: () => void;
  onEnd: () => void;
  onDelete: () => void;
  onPurge: () => void;
  onArchive: () => void;
  onView: () => void;
}) {
  const color = STATUS_COLORS[session.status];
  return (
    <div style={{
      padding: '14px 16px',
      borderRadius: 'var(--radius-lg)',
      border: '1px solid var(--border-default)',
      backgroundColor: 'var(--bg-secondary)',
      display: 'flex',
      alignItems: 'center',
      gap: 16,
    }}>
      {/* Status dot */}
      <div style={{ width: 8, height: 8, borderRadius: '50%', backgroundColor: color, flexShrink: 0 }} />

      {/* Info */}
      <div style={{ flex: 1, minWidth: 0 }}>
        <p style={{ margin: 0, fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)', whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>
          {session.title}
        </p>
        <p style={{ margin: '2px 0 0', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
          {session.type.toUpperCase()} · {session.session_mode}{session.voice_room ? ' · Voice Room' : ''} · {session.status} · {session.total_participants} participants · {session.peak_participants} peak{session.waiting_room ? ' · waiting room' : ''}{session.room_locked ? ' · locked' : ''}
        </p>
      </div>

      {/* Duration */}
      <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', flexShrink: 0 }}>
        {formatDuration(session.duration_sec)}
      </span>

      {/* Actions */}
      <div style={{ display: 'flex', gap: 6, flexShrink: 0 }}>
        {(session.status === 'scheduled' || session.status === 'waiting') && (
          <ActionBtn label={label('start', 'Start')} color="#16a34a" onClick={onStart} disabled={busy} />
        )}
        {(session.status === 'live' || session.status === 'waiting') && (
          <ActionBtn label={label('end', 'End')} color="#d97706" onClick={onEnd} disabled={busy} />
        )}
        {(session.status === 'scheduled' || session.status === 'waiting') && (
          <ActionBtn label={label('cancel', 'Cancel')} color="var(--error)" onClick={onDelete} disabled={busy} />
        )}
        {/* Permanent delete — only offered once a session has finished.
            Hidden entirely for live/waiting/scheduled so an in-progress
            classroom cannot be destroyed; the backend enforces the same rule
            with a 409 regardless of what the UI shows. */}
        {(session.status === 'ended' || session.status === 'cancelled') && (
          <ActionBtn label={label('archive', 'Archive')} color="var(--text-secondary)" onClick={onArchive} disabled={busy} />
        )}
        {(session.status === 'ended' || session.status === 'cancelled' || session.status === 'archived') && (
          <ActionBtn label="Delete" color="var(--error)" onClick={onPurge} disabled={busy} />
        )}
        <ActionBtn label="Details →" color="var(--text-secondary)" onClick={onView} />
      </div>
    </div>
  );
}

function ActionBtn({ label, color, onClick, disabled = false }: { label: string; color: string; onClick: () => void; disabled?: boolean }) {
  return (
    <button
      onClick={onClick}
      disabled={disabled}
      style={{
        height: 28, padding: '0 10px',
        borderRadius: 'var(--radius-md)',
        border: `1px solid ${color}`,
        backgroundColor: 'transparent',
        color, fontSize: 'var(--text-xs)',
        fontWeight: 'var(--font-medium)', cursor: disabled ? 'default' : 'pointer', opacity: disabled ? 0.6 : 1,
      }}
    >
      {label}
    </button>
  );
}

function PageBtn({ label, disabled, onClick }: { label: string; disabled: boolean; onClick: () => void }) {
  return (
    <button
      onClick={onClick}
      disabled={disabled}
      style={{
        height: 30, padding: '0 12px',
        borderRadius: 'var(--radius-md)',
        border: '1px solid var(--border-default)',
        backgroundColor: 'transparent',
        color: disabled ? 'var(--text-tertiary)' : 'var(--text-secondary)',
        fontSize: 'var(--text-xs)', cursor: disabled ? 'default' : 'pointer',
      }}
    >
      {label}
    </button>
  );
}

function CreateSessionModal({
  projectId,
  onCreated,
  onClose,
}: {
  projectId: string;
  onCreated: (s: LiveSession) => void;
  onClose: () => void;
}) {
  const [form, setForm] = useState<CreateSessionRequest>({ title: '', type: 'video', visibility: 'public' });
  const [saving, setSaving] = useState(false);
  const [err, setErr] = useState<string | null>(null);

  const submit = async () => {
    if (!form.title.trim()) { setErr('Title is required'); return; }
    setSaving(true); setErr(null);
    try {
      const s = await mediaService.createSession(projectId, form);
      onCreated(s);
    } catch (e) {
      setErr(errorText(e, 'Failed to create session'));
    } finally {
      setSaving(false);
    }
  };

  return (
    <Overlay onClose={onClose}>
      <ModalCard title="New Session" onClose={onClose}>
        <FieldRow label="Title">
          <input
            value={form.title}
            onChange={(e) => setForm({ ...form, title: e.target.value })}
            placeholder="e.g. Weekly Standup"
            style={inputStyle}
          />
        </FieldRow>
        <FieldRow label="Type">
          <select value={form.type} onChange={(e) => setForm({ ...form, type: e.target.value as CreateSessionRequest['type'] })} style={inputStyle}>
            <option value="video">Video</option>
            <option value="audio">Audio</option>
            <option value="screen">Screen Share</option>
          </select>
        </FieldRow>
        <FieldRow label="Visibility">
          <select value={form.visibility} onChange={(e) => setForm({ ...form, visibility: e.target.value as CreateSessionRequest['visibility'] })} style={inputStyle}>
            <option value="public">Public</option>
            <option value="private">Private</option>
            <option value="invite_only">Invite Only</option>
            <option value="password_protected">Password Protected</option>
          </select>
        </FieldRow>
        {form.visibility === 'password_protected' && (
          <FieldRow label="Password">
            <input type="password" value={form.password ?? ''} onChange={(e) => setForm({ ...form, password: e.target.value })} style={inputStyle} />
          </FieldRow>
        )}
        <FieldRow label="Mode">
          <select value={form.session_mode ?? 'conference'} onChange={(e) => setForm({ ...form, session_mode: e.target.value as CreateSessionRequest['session_mode'] })} style={inputStyle}>
            <option value="conference">Conference</option>
            <option value="classroom">Classroom</option>
            <option value="webinar">Webinar</option>
          </select>
        </FieldRow>
        <FieldRow label="Max participants (0 = project limit)">
          <input type="number" min={0} value={form.max_participants ?? 0} onChange={(e) => setForm({ ...form, max_participants: Number(e.target.value) || undefined })} style={inputStyle} />
        </FieldRow>
        <div style={{ display: 'flex', gap: 16, flexWrap: 'wrap', marginBottom: 14, fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
          <label><input type="checkbox" checked={form.waiting_room ?? false} onChange={(e) => setForm({ ...form, waiting_room: e.target.checked })} /> Waiting room</label>
          <label><input type="checkbox" checked={form.guest_allowed ?? true} onChange={(e) => setForm({ ...form, guest_allowed: e.target.checked })} /> Guests allowed</label>
          <label><input type="checkbox" checked={form.screen_share_enabled ?? true} onChange={(e) => setForm({ ...form, screen_share_enabled: e.target.checked })} /> Screen share</label>
        </div>
        {err && <p style={{ margin: '0 0 12px', fontSize: 'var(--text-xs)', color: 'var(--error)' }}>{err}</p>}
        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
          <button onClick={onClose} style={cancelBtnStyle}>Cancel</button>
          <button onClick={submit} disabled={saving} style={primaryBtnStyle}>
            {saving ? 'Creating…' : 'Create Session'}
          </button>
        </div>
      </ModalCard>
    </Overlay>
  );
}

// ── Shared UI ─────────────────────────────────────────────────────────────────

function Overlay({ children, onClose }: { children: React.ReactNode; onClose: () => void }) {
  return (
    <div
      onClick={onClose}
      style={{ position: 'fixed', inset: 0, backgroundColor: 'rgba(0,0,0,0.5)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 1000 }}
    >
      <div onClick={(e) => e.stopPropagation()}>{children}</div>
    </div>
  );
}

function ModalCard({ title, children, onClose }: { title: string; children: React.ReactNode; onClose: () => void }) {
  return (
    <div style={{ width: 400, backgroundColor: 'var(--bg-primary)', borderRadius: 'var(--radius-lg)', border: '1px solid var(--border-default)', padding: 24 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 20 }}>
        <h3 style={{ margin: 0, fontSize: 'var(--text-base)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>{title}</h3>
        <button onClick={onClose} style={{ background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-tertiary)', fontSize: 18, lineHeight: 1 }}>×</button>
      </div>
      {children}
    </div>
  );
}

function FieldRow({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div style={{ marginBottom: 14 }}>
      <label style={{ display: 'block', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)', marginBottom: 6, textTransform: 'uppercase', letterSpacing: '0.04em' }}>
        {label}
      </label>
      {children}
    </div>
  );
}

function EmptyState({ onCreate, filter }: { onCreate: () => void; filter?: string }) {
  return (
    <div style={{ padding: '48px 0', textAlign: 'center' }}>
      <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', marginBottom: 16 }}>{filter ? `No ${filter} sessions.` : 'No sessions yet.'}</p>
      <button onClick={onCreate} style={primaryBtnStyle}>{filter ? 'Create a session' : 'Create your first session'}</button>
    </div>
  );
}

function LoadingState() {
  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
      <Spinner />
      <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>Loading sessions…</span>
    </div>
  );
}

function PageError({ message, onRetry }: { message: string; onRetry: () => void }) {
  return (
    <div>
      <p style={{ fontSize: 'var(--text-sm)', color: 'var(--error)', marginBottom: 12 }}>{message}</p>
      <button onClick={onRetry} style={cancelBtnStyle}>Retry</button>
    </div>
  );
}

function Spinner() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--text-tertiary)" strokeWidth="2"
      style={{ animation: 'spin 0.7s linear infinite' }}>
      <style>{`@keyframes spin{to{transform:rotate(360deg)}}`}</style>
      <path d="M12 2v4M12 18v4M4.93 4.93l2.83 2.83M16.24 16.24l2.83 2.83M2 12h4M18 12h4M4.93 19.07l2.83-2.83M16.24 7.76l2.83-2.83" />
    </svg>
  );
}

function formatDuration(sec: number): string {
  const h = Math.floor(sec / 3600);
  const m = Math.floor((sec % 3600) / 60);
  if (h > 0) return `${h}h ${m}m`;
  return `${m}m`;
}

const inputStyle: React.CSSProperties = {
  width: '100%', height: 36, padding: '0 10px',
  borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)',
  backgroundColor: 'var(--bg-secondary)', color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)', boxSizing: 'border-box',
};

const primaryBtnStyle: React.CSSProperties = {
  height: 36, padding: '0 16px', borderRadius: 'var(--radius-md)',
  border: 'none', backgroundColor: 'var(--accent)', color: 'var(--text-on-accent)',
  fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', cursor: 'pointer',
};

const cancelBtnStyle: React.CSSProperties = {
  height: 36, padding: '0 16px', borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-default)', backgroundColor: 'transparent',
  color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer',
};
