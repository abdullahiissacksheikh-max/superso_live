import { useEffect, useRef, useState } from 'react';
import { BASE_URL } from '../services/api';
import { mediaEventsPath } from '../services/media.service';
import type { MediaStreamEvent } from '../types/media.types';
import { tokenStore } from '../utils/token';

export type MediaFeedStatus = 'idle' | 'connecting' | 'open' | 'reconnecting' | 'closed';

export interface MediaFeedState {
  status: MediaFeedStatus;
  /** Last fatal error (auth / not found) — the feed stops retrying. */
  error: string | null;
  lastEvent: MediaStreamEvent | null;
}

interface Options {
  /** false pauses the feed (no connection). Default true. */
  enabled?: boolean;
  /**
   * Minimum delay between two `onChange` calls. Events are coalesced: the
   * first event of a burst schedules one call after `throttleMs`.
   * Default 750 ms. The raw `onEvent` callback is never throttled.
   */
  throttleMs?: number;
  /** Optional per-event predicate for `onChange` (e.g. ignore speaking ticks). */
  filter?: (e: MediaStreamEvent) => boolean;
  /** Called for every parsed event (unthrottled). */
  onEvent?: (e: MediaStreamEvent) => void;
}

const MAX_BACKOFF_MS = 30_000;

/**
 * Consumes the dashboard live feed (Server-Sent Events) of the Media Admin API:
 *   GET /api/v1/projects/:projectId/media/events               (whole project)
 *   GET /api/v1/projects/:projectId/media/sessions/:id/events  (one session)
 *
 * EventSource cannot send headers, so the stream is read with fetch + a
 * ReadableStream reader and the same `Authorization: Bearer <admin JWT>` the
 * axios instance uses (tokenStore). Frames (`event:` / `data:` lines separated
 * by a blank line; `:` comment keep-alives) are parsed incrementally.
 * The connection auto-reconnects with exponential backoff (1 s → 30 s) and is
 * aborted on unmount or when the scope changes. 401/403/404 stop retrying.
 *
 * `onChange` is the throttled "something changed → refetch" callback.
 */
export function useMediaEvents(
  projectId: string | undefined,
  sessionId: string | null | undefined,
  onChange: (e: MediaStreamEvent) => void,
  options: Options = {},
): MediaFeedState {
  const { enabled = true, throttleMs = 750 } = options;
  const [state, setState] = useState<MediaFeedState>({ status: 'idle', error: null, lastEvent: null });

  // Keep the latest callbacks without re-opening the stream on every render.
  const onChangeRef = useRef(onChange);
  const optsRef = useRef(options);
  useEffect(() => {
    onChangeRef.current = onChange;
    optsRef.current = options;
  });

  useEffect(() => {
    if (!projectId || !enabled) {
      setState((s) => ({ ...s, status: 'idle' }));
      return;
    }

    const controller = new AbortController();
    let retryTimer: ReturnType<typeof setTimeout> | null = null;
    let throttleTimer: ReturnType<typeof setTimeout> | null = null;
    let pending: MediaStreamEvent | null = null;
    let attempt = 0;
    let stopped = false;

    const url = `${BASE_URL}${mediaEventsPath(projectId, sessionId)}`;

    const dispatch = (evt: MediaStreamEvent) => {
      optsRef.current.onEvent?.(evt);
      setState((s) => ({ ...s, lastEvent: evt }));
      const f = optsRef.current.filter;
      if (f && !f(evt)) return;
      pending = evt;
      if (throttleTimer) return;
      throttleTimer = setTimeout(() => {
        throttleTimer = null;
        if (pending && !stopped) onChangeRef.current(pending);
        pending = null;
      }, throttleMs);
    };

    const parseFrame = (frame: string) => {
      let name = '';
      const data: string[] = [];
      for (const raw of frame.split('\n')) {
        const line = raw.endsWith('\r') ? raw.slice(0, -1) : raw;
        if (!line || line.startsWith(':')) continue; // keep-alive / comment
        const idx = line.indexOf(':');
        const field = idx === -1 ? line : line.slice(0, idx);
        let value = idx === -1 ? '' : line.slice(idx + 1);
        if (value.startsWith(' ')) value = value.slice(1);
        if (field === 'event') name = value;
        else if (field === 'data') data.push(value);
      }
      if (data.length === 0) return;
      try {
        const parsed = JSON.parse(data.join('\n')) as Partial<MediaStreamEvent>;
        dispatch({
          project_id: parsed.project_id ?? projectId,
          session_id: parsed.session_id ?? '',
          event: parsed.event ?? name,
          data: (parsed.data as MediaStreamEvent['data']) ?? null,
          at: parsed.at ?? new Date().toISOString(),
        });
      } catch {
        /* ignore malformed frame */
      }
    };

    const scheduleReconnect = () => {
      if (stopped) return;
      const delay = Math.min(MAX_BACKOFF_MS, 1000 * 2 ** attempt);
      attempt += 1;
      setState((s) => ({ ...s, status: 'reconnecting' }));
      retryTimer = setTimeout(connect, delay);
    };

    async function connect() {
      if (stopped) return;
      setState((s) => ({ ...s, status: attempt === 0 ? 'connecting' : 'reconnecting' }));
      const token = tokenStore.get();
      try {
        const res = await fetch(url, {
          credentials: 'include',
          method: 'GET',
          headers: {
            Accept: 'text/event-stream',
            ...(token ? { Authorization: `Bearer ${token}` } : {}),
          },
          cache: 'no-store',
          signal: controller.signal,
        });
        if (!res.ok || !res.body) {
          if (res.status === 401 || res.status === 403 || res.status === 404) {
            let msg = `Live feed unavailable (HTTP ${res.status})`;
            try {
              const body = (await res.json()) as { error?: { message?: string; code?: string } };
              if (body?.error?.message) msg = `${body.error.message}${body.error.code ? ` (${body.error.code})` : ''}`;
            } catch { /* not JSON */ }
            stopped = true;
            setState((s) => ({ ...s, status: 'closed', error: msg }));
            return;
          }
          scheduleReconnect();
          return;
        }
        attempt = 0;
        setState((s) => ({ ...s, status: 'open', error: null }));

        const reader = res.body.getReader();
        const decoder = new TextDecoder();
        let buffer = '';
        for (;;) {
          const { value, done } = await reader.read();
          if (done) break;
          buffer += decoder.decode(value, { stream: true });
          // Frames are separated by a blank line (\n\n or \r\n\r\n).
          let sep: RegExpExecArray | null;
          const re = /\r?\n\r?\n/;
          while ((sep = re.exec(buffer)) !== null) {
            const frame = buffer.slice(0, sep.index);
            buffer = buffer.slice(sep.index + sep[0].length);
            parseFrame(frame);
          }
        }
        scheduleReconnect(); // server closed the stream
      } catch (err) {
        if (controller.signal.aborted) return;
        void err;
        scheduleReconnect();
      }
    }

    void connect();

    return () => {
      stopped = true;
      controller.abort();
      if (retryTimer) clearTimeout(retryTimer);
      if (throttleTimer) clearTimeout(throttleTimer);
    };
  }, [projectId, sessionId, enabled, throttleMs]);

  return state;
}
