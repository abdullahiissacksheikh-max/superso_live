import { useState, useEffect, useCallback } from 'react';
import { useNavigate, useParams, useSearchParams } from 'react-router-dom';
import { mediaService } from '../../../services/media.service';
import { useMediaEvents } from '../../../hooks/useMediaEvents';
import type { WaitingDecision, WaitingRoomEntry, WaitingRoomStatus } from '../../../types/media.types';
import {
  EmptyState, ErrBanner, errorText, formatDate, formatTime, ghostBtn, inputStyle, LiveFeedBadge, Loader,
  NoticeBar, PageHeader, Pill, primaryBtn, SessionPicker, smallBtn, tableWrap, td, th, emptyCell,
} from './shared';
import { useLatestOnly, useMediaAction } from './useMediaAction';

const STATUS_COLOR: Record<WaitingRoomStatus, string> = {
  waiting: '#f59e0b',
  admitted: '#10b981',
  rejected: '#ef4444',
  expired: '#6b7280',
  banned: '#dc2626',
};

/**
 * Waiting room of one session:
 *   GET  /sessions/:sid/waiting-room/queue            → {entries, total}
 *   POST /sessions/:sid/waiting-room/:entryId/{admit|reject|ban} {reason?}
 *   POST /sessions/:sid/waiting-room/admit-all        → {admitted}
 * Session chosen with the live-session selector or ?session_id= (link from Session Detail).
 */
export default function MediaWaitingQueuePage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [params, setParams] = useSearchParams();
  const sessionId = params.get('session_id');

  const [entries, setEntries] = useState<WaitingRoomEntry[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const action = useMediaAction();
  const busy = action.pending;
  const reads = useLatestOnly();
  const [reason, setReason] = useState('');

  const selectSession = (sid: string | null) => {
    const next = new URLSearchParams(params);
    if (sid) next.set('session_id', sid); else next.delete('session_id');
    setParams(next, { replace: true });
  };

  const load = useCallback(() => {
    if (!id || !sessionId) { setEntries([]); setTotal(0); return; }
    setLoading(true);
    const current = reads.begin(); // a stale read (older request, previous session) never overwrites a newer one
    mediaService.getWaitingQueue(id, sessionId)
      .then((r) => { if (current()) { setEntries(r.entries); setTotal(r.total); setError(null); } })
      .catch((e) => setError(errorText(e, 'Failed to load waiting queue')))
      .finally(() => setLoading(false));
  }, [id, sessionId]);

  const clearNotice = action.setNotice;
  useEffect(() => { clearNotice(null); load(); }, [load, clearNotice]);

  const feed = useMediaEvents(id, sessionId, () => load(), {
    enabled: !!sessionId,
    filter: (e) => e.event.startsWith('waiting.') || e.event.startsWith('session_') || e.event === 'participant_left',
  });

  // Shared pending lifecycle (useMediaAction): one decision at a time,
  // "Saving…" on the pending control, then a fresh read of the queue.
  const decide = (entry: WaitingRoomEntry, decision: WaitingDecision) => {
    if (!id || !sessionId) return;
    void action.run(`${entry.id}:${decision}`, decision, () => mediaService.decideWaiting(id, sessionId, entry.id, decision, reason.trim() || undefined), {
      confirm: decision === 'ban' ? 'Ban this participant from the session?' : undefined,
      onSuccess: () => load(),
      successText: () => `Participant ${decision === 'admit' ? 'admitted' : decision === 'reject' ? 'rejected' : 'banned'}`,
    });
  };

  const admitAll = () => {
    if (!id || !sessionId) return;
    void action.run('all', 'Admit all', () => mediaService.admitAllWaiting(id, sessionId), {
      onSuccess: () => load(),
      successText: (r) => `Admitted ${r.admitted} participant(s)`,
    });
  };

  const waiting = entries.filter((e) => e.status === 'waiting').length;

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', maxWidth: 1200 }}>
      <PageHeader title="Waiting Queue" subtitle="Admit, reject or ban participants waiting to enter a session.">
        {sessionId && <LiveFeedBadge feed={feed} />}
        {sessionId && <button style={ghostBtn} onClick={() => navigate(`/dashboard/projects/${id}/media/sessions/${sessionId}`)}>Session detail →</button>}
      </PageHeader>

      {id && <SessionPicker projectId={id} value={sessionId} onChange={selectSession} />}

      {!sessionId ? <EmptyState msg="Select a session to view its waiting room." /> : (
        <>
          {error && <ErrBanner msg={error} />}
          <NoticeBar notice={action.notice} onDismiss={() => action.setNotice(null)} />
          <div style={{ display: 'flex', gap: 8, alignItems: 'center', flexWrap: 'wrap', marginBottom: 16 }}>
            <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>{waiting} waiting · {total} total</span>
            <span style={{ flex: 1 }} />
            <input value={reason} onChange={(e) => setReason(e.target.value)} placeholder="Reason (optional, sent with decision)" style={{ ...inputStyle, width: 260, maxWidth: '100%' }} />
            <button style={ghostBtn} onClick={load}>Refresh</button>
            <button style={primaryBtn} disabled={busy !== null || waiting === 0} onClick={admitAll}>{action.label('all', `Admit all (${waiting})`)}</button>
          </div>
          {loading && entries.length === 0 ? <Loader /> : (
            <div style={tableWrap}>
              <table style={{ width: '100%', borderCollapse: 'collapse' }}>
                <thead><tr style={{ backgroundColor: 'var(--bg-tertiary)' }}>
                  {['#', 'Participant', 'Status', 'Waiting since', 'Reviewed', 'Actions'].map((h) => <th key={h} style={th}>{h}</th>)}
                </tr></thead>
                <tbody>
                  {entries.length === 0 ? <tr><td colSpan={6} style={emptyCell}>The waiting room is empty.</td></tr> : entries.map((e) => {
                    const p = e.participant;
                    return (
                      <tr key={e.id} style={{ borderTop: '1px solid var(--border-default)' }}>
                        <td style={td}>{e.position || '—'}</td>
                        <td style={td}>
                          <div style={{ color: 'var(--text-primary)' }}>{p ? (p.display_name || p.username || (p.is_guest ? 'Guest' : e.participant_id.slice(0, 8))) : e.participant_id.slice(0, 8)}</div>
                          {p?.email && <div style={{ fontSize: 10, color: 'var(--text-tertiary)' }}>{p.email}</div>}
                          {p?.ip_address && <div style={{ fontSize: 10, color: 'var(--text-tertiary)', fontFamily: 'monospace' }}>{p.ip_address}</div>}
                        </td>
                        <td style={td}>
                          <Pill label={e.status} color={STATUS_COLOR[e.status]} />
                          {e.ban_reason && <div style={{ fontSize: 10, color: 'var(--text-tertiary)', marginTop: 2 }}>{e.ban_reason}</div>}
                        </td>
                        <td style={{ ...td, fontSize: 11 }}>{formatTime(e.created_at)}</td>
                        <td style={{ ...td, fontSize: 11 }}>{formatDate(e.reviewed_at)}</td>
                        <td style={td}>
                          {e.status === 'waiting' ? (
                            <div style={{ display: 'flex', gap: 4 }}>
                              <button style={smallBtn('primary')} disabled={busy !== null} onClick={() => decide(e, 'admit')}>{action.label(`${e.id}:admit`, 'Admit')}</button>
                              <button style={smallBtn()} disabled={busy !== null} onClick={() => decide(e, 'reject')}>{action.label(`${e.id}:reject`, 'Reject')}</button>
                              <button style={smallBtn('danger')} disabled={busy !== null} onClick={() => decide(e, 'ban')}>{action.label(`${e.id}:ban`, 'Ban')}</button>
                            </div>
                          ) : '—'}
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          )}
        </>
      )}
    </div>
  );
}
