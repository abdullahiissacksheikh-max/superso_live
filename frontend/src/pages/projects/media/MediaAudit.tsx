import { Fragment, useState, useEffect, useCallback } from 'react';
import { useParams, useSearchParams } from 'react-router-dom';
import { mediaService } from '../../../services/media.service';
import type { MediaAuditEntry } from '../../../types/media.types';
import {
  decodeMetadata, ErrBanner, errorText, formatDate, ghostBtn, inputStyle, Loader, PageHeader, Pagination,
  smallBtn, tableWrap, td, th, emptyCell,
} from './shared';

const LIMIT = 50;

/** GET /audit?event_type=&session_id=&limit=&offset= (admin only). */
export default function MediaAuditPage() {
  const { id } = useParams<{ id: string }>();
  const [params, setParams] = useSearchParams();
  const eventType = params.get('event_type') ?? '';
  const sessionId = params.get('session_id') ?? '';
  const [draft, setDraft] = useState({ eventType, sessionId });
  const [entries, setEntries] = useState<MediaAuditEntry[]>([]);
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [open, setOpen] = useState<string | null>(null);

  const load = useCallback(() => {
    if (!id) return;
    setLoading(true);
    mediaService.getAuditLogs(id, { event_type: eventType, session_id: sessionId, limit: LIMIT, offset })
      .then((r) => { setEntries(r.items); setTotal(r.total); setError(null); })
      .catch((e) => setError(errorText(e, 'Failed to load audit logs')))
      .finally(() => setLoading(false));
  }, [id, eventType, sessionId, offset]);

  useEffect(() => { load(); }, [load]);

  const apply = () => {
    const next = new URLSearchParams();
    if (draft.eventType.trim()) next.set('event_type', draft.eventType.trim());
    if (draft.sessionId.trim()) next.set('session_id', draft.sessionId.trim());
    setOffset(0);
    setParams(next, { replace: true });
  };

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', maxWidth: 1200 }}>
      <PageHeader title="Audit Logs" subtitle={`Immutable record of Media Engine actions · ${total} entries`} />
      <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', marginBottom: 16 }}>
        <input value={draft.eventType} onChange={(e) => setDraft({ ...draft, eventType: e.target.value })} placeholder="event_type (e.g. participant.kick)" style={{ ...inputStyle, width: 240, maxWidth: '100%' }} onKeyDown={(e) => e.key === 'Enter' && apply()} />
        <input value={draft.sessionId} onChange={(e) => setDraft({ ...draft, sessionId: e.target.value })} placeholder="session_id (UUID)" style={{ ...inputStyle, width: 300, maxWidth: '100%', fontFamily: 'monospace' }} onKeyDown={(e) => e.key === 'Enter' && apply()} />
        <button style={ghostBtn} onClick={apply}>Apply</button>
        {(eventType || sessionId) && <button style={ghostBtn} onClick={() => { setDraft({ eventType: '', sessionId: '' }); setOffset(0); setParams(new URLSearchParams(), { replace: true }); }}>Clear</button>}
      </div>
      {error && <ErrBanner msg={error} />}
      {loading && entries.length === 0 ? <Loader /> : (
        <div style={tableWrap}>
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead><tr style={{ backgroundColor: 'var(--bg-tertiary)' }}>
              {['Time', 'Event', 'Actor', 'Session', 'Participant', 'Result', 'Message', ''].map((h) => <th key={h} style={th}>{h}</th>)}
            </tr></thead>
            <tbody>
              {entries.length === 0 ? <tr><td colSpan={8} style={emptyCell}>No audit entries match.</td></tr> : entries.map((a) => {
                const meta = decodeMetadata(a.metadata);
                return (
                  <Fragment key={a.id}>
                    <tr style={{ borderTop: '1px solid var(--border-default)' }}>
                      <td style={{ ...td, fontSize: 11, whiteSpace: 'nowrap' }}>{formatDate(a.created_at)}</td>
                      <td style={{ ...td, fontFamily: 'monospace', color: 'var(--text-primary)' }}>{a.event_type}</td>
                      <td style={{ ...td, fontSize: 11 }}>{a.actor_type}{a.actor_id ? ` · ${a.actor_id.slice(0, 8)}` : ''}</td>
                      <td style={{ ...td, fontFamily: 'monospace', fontSize: 11 }}>{a.session_id ? a.session_id.slice(0, 8) : '—'}</td>
                      <td style={{ ...td, fontFamily: 'monospace', fontSize: 11 }}>{a.participant_id ? a.participant_id.slice(0, 8) : '—'}</td>
                      <td style={{ ...td, color: a.result === 'success' ? '#16a34a' : '#ef4444', fontWeight: 500 }}>{a.result}</td>
                      <td style={{ ...td, maxWidth: 280, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{a.message ?? '—'}</td>
                      <td style={td}>{meta && Object.keys(meta).length > 0 && <button style={smallBtn()} onClick={() => setOpen(open === a.id ? null : a.id)}>{open === a.id ? 'Hide' : 'Meta'}</button>}</td>
                    </tr>
                    {open === a.id && meta && (
                      <tr><td colSpan={8} style={{ ...td, backgroundColor: 'var(--bg-tertiary)' }}>
                        <pre style={{ margin: 0, fontSize: 11, whiteSpace: 'pre-wrap' }}>{JSON.stringify(meta, null, 2)}</pre>
                        {a.ip_address && <div style={{ fontSize: 11, marginTop: 4 }}>IP: {a.ip_address}</div>}
                      </td></tr>
                    )}
                  </Fragment>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
      <Pagination offset={offset} limit={LIMIT} total={total} onChange={setOffset} />
    </div>
  );
}
