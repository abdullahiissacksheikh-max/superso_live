import { useState, useEffect, useCallback } from 'react';
import { useNavigate, useParams, useSearchParams } from 'react-router-dom';
import { mediaService } from '../../../services/media.service';
import { useMediaEvents } from '../../../hooks/useMediaEvents';
import type { LiveParticipant, LiveTrack } from '../../../types/media.types';
import {
  EmptyState, ErrBanner, errorText, ghostBtn, LiveFeedBadge, Loader, PageHeader, Pagination, SessionPicker, TracksTable,
} from './shared';

const LIMIT = 50;

/** GET /sessions/:sid/tracks (+ GET /sessions/:sid/participants for names), session chosen via selector. */
export default function MediaTracksPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [params, setParams] = useSearchParams();
  const sessionId = params.get('session_id');
  const [tracks, setTracks] = useState<LiveTrack[]>([]);
  const [names, setNames] = useState<Map<string, LiveParticipant>>(new Map());
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const selectSession = (sid: string | null) => {
    const next = new URLSearchParams(params);
    if (sid) next.set('session_id', sid); else next.delete('session_id');
    setOffset(0);
    setParams(next, { replace: true });
  };

  const load = useCallback(() => {
    if (!id || !sessionId) { setTracks([]); setTotal(0); return; }
    setLoading(true);
    Promise.all([
      mediaService.listSessionTracks(id, sessionId, { limit: LIMIT, offset }),
      mediaService.listSessionParticipants(id, sessionId, { limit: 200 }),
    ])
      .then(([t, p]) => { setTracks(t.items); setTotal(t.total); setNames(new Map(p.items.map((x) => [x.id, x]))); setError(null); })
      .catch((e) => setError(errorText(e, 'Failed to load tracks')))
      .finally(() => setLoading(false));
  }, [id, sessionId, offset]);

  useEffect(() => { load(); }, [load]);

  const feed = useMediaEvents(id, sessionId, () => load(), {
    enabled: !!sessionId,
    throttleMs: 1500,
    filter: (e) => e.event !== 'participant_speaking_changed',
  });

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', maxWidth: 1200 }}>
      <PageHeader title="Tracks" subtitle="Media tracks published to the SFU for a session.">
        {sessionId && <LiveFeedBadge feed={feed} />}
        {sessionId && <button style={ghostBtn} onClick={load}>Refresh</button>}
        {sessionId && <button style={ghostBtn} onClick={() => navigate(`/dashboard/projects/${id}/media/sessions/${sessionId}`)}>Session detail →</button>}
      </PageHeader>
      {id && <SessionPicker projectId={id} value={sessionId} onChange={selectSession} />}
      {!sessionId ? <EmptyState msg="Select a session to list its tracks." /> : (
        <>
          {error && <ErrBanner msg={error} />}
          {loading && tracks.length === 0 ? <Loader /> : <TracksTable tracks={tracks} names={names} />}
          <Pagination offset={offset} limit={LIMIT} total={total} onChange={setOffset} />
        </>
      )}
    </div>
  );
}
