import { useState, useEffect, useCallback, useMemo } from 'react';
import { useNavigate, useParams, useSearchParams } from 'react-router-dom';
import { mediaService } from '../../../services/media.service';
import { useMediaEvents } from '../../../hooks/useMediaEvents';
import type { BreakoutRoom, LiveParticipant } from '../../../types/media.types';
import {
  card, cardLabel, EmptyState, ErrBanner, errorText, formatDate, ghostBtn, inputStyle, LiveFeedBadge, Loader,
  NoticeBar, PageHeader, participantName, Pill, primaryBtn, dangerBtn, SessionPicker, smallBtn,
} from './shared';
import { useLatestOnly, useMediaAction } from './useMediaAction';

/**
 * Breakout rooms of one session:
 *   GET    /sessions/:sid/breakout-rooms                           → {rooms, total}
 *   POST   /sessions/:sid/breakout-rooms {title}
 *   PATCH  /sessions/:sid/breakout-rooms/:roomId {title}
 *   POST   /sessions/:sid/breakout-rooms/:roomId/close
 *   POST   /sessions/:sid/breakout-rooms/close-all                 → {closed}
 *   DELETE /sessions/:sid/breakout-rooms/:roomId
 *   POST   /sessions/:sid/breakout-rooms/:roomId/participants/:pid/move
 *   POST   /sessions/:sid/breakout-rooms/participants/:pid/return
 *   GET    /sessions/:sid/participants?status=joined (assignment candidates)
 */
export default function MediaBreakoutRoomsPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [params, setParams] = useSearchParams();
  const sessionId = params.get('session_id');

  const [rooms, setRooms] = useState<BreakoutRoom[]>([]);
  const [participants, setParticipants] = useState<LiveParticipant[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const action = useMediaAction();
  const busy = action.pending;
  const reads = useLatestOnly();
  const [newTitle, setNewTitle] = useState('');
  const [renaming, setRenaming] = useState<{ id: string; title: string } | null>(null);
  const [moveSel, setMoveSel] = useState<Record<string, string>>({});

  const selectSession = (sid: string | null) => {
    const next = new URLSearchParams(params);
    if (sid) next.set('session_id', sid); else next.delete('session_id');
    setParams(next, { replace: true });
  };

  const load = useCallback(() => {
    if (!id || !sessionId) { setRooms([]); setParticipants([]); return; }
    setLoading(true);
    const current = reads.begin();
    Promise.all([
      mediaService.listBreakoutRooms(id, sessionId),
      mediaService.listSessionParticipants(id, sessionId, { status: 'joined', limit: 200 }),
    ])
      .then(([r, p]) => { if (current()) { setRooms(r.rooms); setParticipants(p.items); setError(null); } })
      .catch((e) => setError(errorText(e, 'Failed to load breakout rooms')))
      .finally(() => setLoading(false));
  }, [id, sessionId]);

  const clearNotice = action.setNotice;
  useEffect(() => { clearNotice(null); load(); }, [load, clearNotice]);

  const feed = useMediaEvents(id, sessionId, () => load(), {
    enabled: !!sessionId,
    filter: (e) => e.event.startsWith('breakout.') || e.event.startsWith('session_') ||
      e.event === 'participant_joined' || e.event === 'participant_left' || e.event === 'participant_kicked' || e.event === 'participant_banned',
  });

  // Shared pending lifecycle (useMediaAction): one request at a time — also
  // for Enter + click on "Create room" — and "Saving…" on the pending control.
  const run = (key: string, label: string, fn: () => Promise<unknown>, confirmText?: string) =>
    action.run(key, label, fn, { confirm: confirmText, onSuccess: () => load() });

  // participant id → open room it is currently assigned to
  const roomOf = useMemo(() => {
    const m = new Map<string, BreakoutRoom>();
    rooms.filter((r) => r.status === 'open').forEach((r) => r.participant_ids.forEach((pid) => m.set(pid, r)));
    return m;
  }, [rooms]);
  const byId = useMemo(() => new Map(participants.map((p) => [p.id, p])), [participants]);
  const name = (pid: string) => participantName(byId.get(pid) ?? { id: pid, is_guest: false });
  const openRooms = rooms.filter((r) => r.status === 'open');
  const mainSession = participants.filter((p) => !roomOf.has(p.id));

  const sid = sessionId ?? '';
  const pid = id ?? '';

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', maxWidth: 1200 }}>
      <PageHeader title="Breakout Rooms" subtitle="Split a live session's participants into smaller rooms.">
        {sessionId && <LiveFeedBadge feed={feed} />}
        {sessionId && <button style={ghostBtn} onClick={() => navigate(`/dashboard/projects/${id}/media/sessions/${sessionId}`)}>Session detail →</button>}
      </PageHeader>

      {id && <SessionPicker projectId={id} value={sessionId} onChange={selectSession} />}

      {!sessionId ? <EmptyState msg="Select a session to manage its breakout rooms." /> : (
        <>
          {error && <ErrBanner msg={error} />}
          <NoticeBar notice={action.notice} onDismiss={() => action.setNotice(null)} />

          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', alignItems: 'center', marginBottom: 20 }}>
            <input value={newTitle} onChange={(e) => setNewTitle(e.target.value)} placeholder="New room title" style={{ ...inputStyle, width: 240, maxWidth: '100%' }}
              onKeyDown={(e) => { if (e.key === 'Enter' && newTitle.trim()) void run('create', 'Create room', async () => { await mediaService.createBreakoutRoom(pid, sid, newTitle.trim()); setNewTitle(''); }); }} />
            <button style={primaryBtn} disabled={busy !== null || !newTitle.trim()}
              onClick={() => run('create', 'Create room', async () => { await mediaService.createBreakoutRoom(pid, sid, newTitle.trim()); setNewTitle(''); })}>{action.label('create', 'Create room')}</button>
            <button style={ghostBtn} onClick={load}>Refresh</button>
            <span style={{ flex: 1 }} />
            <button style={dangerBtn} disabled={busy !== null || openRooms.length === 0}
              onClick={() => run('close-all', 'Close all rooms', async () => {
                const r = await mediaService.closeAllBreakoutRooms(pid, sid);
                return r;
              }, 'Close every open breakout room and return everyone to the main session?')}>{action.label('close-all', 'Close all')}</button>
          </div>

          {loading && rooms.length === 0 ? <Loader /> : (
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(min(100%, 300px), 1fr))', gap: 16 }}>
              <div style={card}>
                <div style={cardLabel}>Main session ({mainSession.length})</div>
                {mainSession.length === 0 ? <p style={{ fontSize: 12, color: 'var(--text-tertiary)' }}>No joined participants outside breakout rooms.</p> : (
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 6, marginTop: 8 }}>
                    {mainSession.map((p) => (
                      <div key={p.id} style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
                        <span style={{ flex: 1, fontSize: 'var(--text-sm)', color: 'var(--text-primary)', overflow: 'hidden', textOverflow: 'ellipsis' }}>{participantName(p)}</span>
                        <select value={moveSel[p.id] ?? ''} onChange={(e) => setMoveSel({ ...moveSel, [p.id]: e.target.value })} style={{ ...inputStyle, height: 26, fontSize: 11, maxWidth: 140 }} disabled={openRooms.length === 0}>
                          <option value="">{openRooms.length === 0 ? 'No open rooms' : 'Move to…'}</option>
                          {openRooms.map((r) => <option key={r.id} value={r.id}>{r.title}</option>)}
                        </select>
                        <button style={smallBtn('primary')} disabled={busy !== null || !moveSel[p.id]}
                          onClick={() => run(`${p.id}:move`, 'Move participant', async () => { await mediaService.moveToBreakoutRoom(pid, sid, moveSel[p.id], p.id); setMoveSel((m) => ({ ...m, [p.id]: '' })); })}>{action.label(`${p.id}:move`, 'Move')}</button>
                      </div>
                    ))}
                  </div>
                )}
              </div>

              {rooms.length === 0 && <div style={card}><p style={{ margin: 0, fontSize: 12, color: 'var(--text-tertiary)' }}>No breakout rooms yet.</p></div>}

              {rooms.map((r) => (
                <div key={r.id} style={{ ...card, opacity: r.status === 'closed' ? 0.7 : 1 }}>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                    {renaming?.id === r.id ? (
                      <>
                        <input value={renaming.title} onChange={(e) => setRenaming({ id: r.id, title: e.target.value })} style={{ ...inputStyle, height: 26, flex: 1 }} autoFocus />
                        <button style={smallBtn('primary')} disabled={busy !== null || !renaming.title.trim()}
                          onClick={async () => { if (await run(`${r.id}:rename`, 'Rename', () => mediaService.renameBreakoutRoom(pid, sid, r.id, renaming.title.trim()))) setRenaming(null); }}>{action.label(`${r.id}:rename`, 'Save')}</button>
                        <button style={smallBtn()} onClick={() => setRenaming(null)}>Cancel</button>
                      </>
                    ) : (
                      <>
                        <span style={{ flex: 1, fontWeight: 600, color: 'var(--text-primary)', fontSize: 'var(--text-sm)' }}>{r.title}</span>
                        <Pill label={r.status} color={r.status === 'open' ? '#10b981' : 'var(--text-tertiary)'} />
                      </>
                    )}
                  </div>
                  <div style={{ fontSize: 11, color: 'var(--text-tertiary)', marginTop: 4 }}>
                    {r.participant_count} participant(s) · created {formatDate(r.created_at)}{r.ended_at ? ` · closed ${formatDate(r.ended_at)}` : ''}
                  </div>
                  {r.status === 'open' && (
                    <div style={{ display: 'flex', flexDirection: 'column', gap: 4, marginTop: 10 }}>
                      {r.participant_ids.length === 0 ? <span style={{ fontSize: 12, color: 'var(--text-tertiary)' }}>Empty room.</span> : r.participant_ids.map((p) => (
                        <div key={p} style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                          <span style={{ flex: 1, fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>{name(p)}</span>
                          <select value={moveSel[p] ?? ''} onChange={(e) => setMoveSel({ ...moveSel, [p]: e.target.value })} style={{ ...inputStyle, height: 26, fontSize: 11, maxWidth: 120 }}>
                            <option value="">Move to…</option>
                            {openRooms.filter((o) => o.id !== r.id).map((o) => <option key={o.id} value={o.id}>{o.title}</option>)}
                          </select>
                          <button style={smallBtn()} disabled={busy !== null || !moveSel[p]}
                            onClick={() => run(`${p}:move`, 'Move participant', async () => { await mediaService.moveToBreakoutRoom(pid, sid, moveSel[p], p); setMoveSel((m) => ({ ...m, [p]: '' })); })}>{action.label(`${p}:move`, 'Move')}</button>
                          <button style={smallBtn('warn')} disabled={busy !== null}
                            onClick={() => run(`${p}:return`, 'Return to main session', () => mediaService.returnFromBreakout(pid, sid, p))}>{action.label(`${p}:return`, 'Return')}</button>
                        </div>
                      ))}
                    </div>
                  )}
                  <div style={{ display: 'flex', gap: 6, marginTop: 12, flexWrap: 'wrap' }}>
                    {r.status === 'open' && renaming?.id !== r.id && <button style={smallBtn()} disabled={busy !== null} onClick={() => setRenaming({ id: r.id, title: r.title })}>Rename</button>}
                    {r.status === 'open' && <button style={smallBtn('warn')} disabled={busy !== null}
                      onClick={() => run(`${r.id}:close`, 'Close room', () => mediaService.closeBreakoutRoom(pid, sid, r.id), `Close "${r.title}" and return its participants to the main session?`)}>{action.label(`${r.id}:close`, 'Close')}</button>}
                    <button style={smallBtn('danger')} disabled={busy !== null}
                      onClick={() => run(`${r.id}:delete`, 'Delete room', () => mediaService.deleteBreakoutRoom(pid, sid, r.id), `Delete "${r.title}"?`)}>{action.label(`${r.id}:delete`, 'Delete')}</button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </>
      )}
    </div>
  );
}
