import { useState, useEffect, useCallback, useMemo } from 'react';
import { useParams } from 'react-router-dom';
import { mediaService } from '../../../services/media.service';
import type { LiveParticipant, ParticipantStatus } from '../../../types/media.types';
import {
  card, cardLabel, ErrBanner, errorText, ghostBtn, inputStyle, Loader, PageHeader, StatCard,
} from './shared';

const PAGE = 200;
const MAX_PAGES = 10; // aggregate at most 2 000 participants per load

type Dim = 'browser' | 'os' | 'device_type' | 'platform' | 'sdk_version' | 'network_type';
const DIMS: { key: Dim; label: string }[] = [
  { key: 'browser', label: 'Browser' },
  { key: 'os', label: 'Operating system' },
  { key: 'device_type', label: 'Device type' },
  { key: 'platform', label: 'Platform' },
  { key: 'sdk_version', label: 'SDK version' },
  { key: 'network_type', label: 'Network type' },
];

/**
 * Real device breakdown aggregated client-side from GET /participants
 * (browser, os, device_type, platform, sdk_version, network_type are reported by the SDK at join / telemetry).
 */
export default function MediaDevicesPage() {
  const { id } = useParams<{ id: string }>();
  const [status, setStatus] = useState<ParticipantStatus | ''>('');
  const [items, setItems] = useState<LiveParticipant[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    if (!id) return;
    setLoading(true);
    try {
      const all: LiveParticipant[] = [];
      let offset = 0;
      let t = 0;
      for (let i = 0; i < MAX_PAGES; i++) {
        const r = await mediaService.listProjectParticipants(id, { status, limit: PAGE, offset });
        all.push(...r.items);
        t = r.total;
        if (!r.has_more) break;
        offset += PAGE;
      }
      setItems(all); setTotal(t); setError(null);
    } catch (e) {
      setError(errorText(e, 'Failed to load participants'));
    } finally { setLoading(false); }
  }, [id, status]);

  useEffect(() => { void load(); }, [load]);

  const groups = useMemo(() => {
    const out = {} as Record<Dim, [string, number][]>;
    for (const d of DIMS) {
      const m = new Map<string, number>();
      for (const p of items) {
        const raw = d.key === 'browser' ? (p.browser ? `${p.browser}${p.browser_version ? ` ${p.browser_version.split('.')[0]}` : ''}` : '') : (p[d.key] ?? '');
        const k = raw || 'unknown';
        m.set(k, (m.get(k) ?? 0) + 1);
      }
      out[d.key] = [...m.entries()].sort((a, b) => b[1] - a[1]);
    }
    return out;
  }, [items]);

  const quality = useMemo(() => {
    const m = new Map<string, number>();
    items.forEach((p) => m.set(p.network_quality || 'unknown', (m.get(p.network_quality || 'unknown') ?? 0) + 1));
    return [...m.entries()].sort((a, b) => b[1] - a[1]);
  }, [items]);

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', maxWidth: 1200 }}>
      <PageHeader title="Devices" subtitle="Client environments reported by participants (from GET /participants).">
        <select value={status} onChange={(e) => setStatus(e.target.value as ParticipantStatus | '')} style={{ ...inputStyle, width: 150 }}>
          <option value="">All participants</option>
          <option value="joined">Joined (live)</option>
          <option value="left">Left</option>
        </select>
        <button style={ghostBtn} onClick={() => void load()}>Refresh</button>
      </PageHeader>
      {error && <ErrBanner msg={error} />}
      {loading ? <Loader /> : (
        <>
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(180px, 1fr))', gap: 16, marginBottom: 24 }}>
            <StatCard label="Participants analysed" value={items.length} />
            <StatCard label="Total matching" value={total} />
            <StatCard label="Guests" value={items.filter((p) => p.is_guest).length} />
          </div>
          {items.length < total && (
            <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginTop: -12 }}>Breakdown covers the {items.length} most recent participants.</p>
          )}
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(min(100%, 280px), 1fr))', gap: 16 }}>
            {[...DIMS.map((d) => ({ label: d.label, rows: groups[d.key] })), { label: 'Network quality', rows: quality }].map((g) => (
              <div key={g.label} style={card}>
                <div style={cardLabel}>{g.label}</div>
                {g.rows.length === 0 ? <p style={{ fontSize: 12, color: 'var(--text-tertiary)' }}>No data.</p> : (
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 6, marginTop: 10 }}>
                    {g.rows.slice(0, 10).map(([k, n]) => {
                      const pct = items.length ? Math.round((n / items.length) * 100) : 0;
                      return (
                        <div key={k}>
                          <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 12, color: 'var(--text-secondary)' }}>
                            <span style={{ color: k === 'unknown' ? 'var(--text-tertiary)' : 'var(--text-primary)' }}>{k}</span>
                            <span>{n} · {pct}%</span>
                          </div>
                          <div style={{ height: 4, borderRadius: 2, backgroundColor: 'var(--bg-tertiary)', marginTop: 2 }}>
                            <div style={{ width: `${pct}%`, height: '100%', borderRadius: 2, backgroundColor: 'var(--accent)' }} />
                          </div>
                        </div>
                      );
                    })}
                  </div>
                )}
              </div>
            ))}
          </div>
        </>
      )}
    </div>
  );
}
