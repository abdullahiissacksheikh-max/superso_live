import { useState, useEffect } from 'react';
import { useParams } from 'react-router-dom';
import { databaseService } from '../../../services/database.service';
import type { OverviewStats } from '../../../types/database.types';

// ── helpers ───────────────────────────────────────────────────────────────────

function fmtBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  if (bytes < 1024 * 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
  return `${(bytes / (1024 * 1024 * 1024)).toFixed(2)} GB`;
}

function fmtNum(n: number): string {
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`;
  if (n >= 1_000) return `${(n / 1_000).toFixed(1)}K`;
  return String(n);
}

// ── sub-components ─────────────────────────────────────────────────────────────

function PageShell({ children }: { children: React.ReactNode }) {
  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 1180 }}>
      {children}
    </div>
  );
}

function StatCard({
  label,
  value,
  accent,
  unit,
}: {
  label: string;
  value: string | number;
  accent?: boolean;
  unit?: string;
}) {
  return (
    <div style={{
      padding: '16px 18px',
      borderRadius: 'var(--radius-lg)',
      border: '1px solid var(--border-default)',
      backgroundColor: 'var(--bg-secondary)',
    }}>
      <div style={{
        fontSize: 'var(--text-xs)',
        color: 'var(--text-tertiary)',
        marginBottom: 6,
        textTransform: 'uppercase',
        letterSpacing: '0.05em',
        fontWeight: 'var(--font-medium)',
      }}>
        {label}
      </div>
      <div style={{
        fontSize: 'var(--text-xl)',
        fontWeight: 'var(--font-bold)',
        color: accent ? 'var(--accent-primary)' : 'var(--text-primary)',
      }}>
        {value}
        {unit && (
          <span style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-regular)', color: 'var(--text-secondary)', marginLeft: 4 }}>
            {unit}
          </span>
        )}
      </div>
    </div>
  );
}

function SectionHeader({ children }: { children: React.ReactNode }) {
  return (
    <h2 style={{
      margin: '28px 0 12px',
      fontSize: 'var(--text-sm)',
      fontWeight: 'var(--font-semibold)',
      color: 'var(--text-secondary)',
      textTransform: 'uppercase',
      letterSpacing: '0.05em',
    }}>
      {children}
    </h2>
  );
}

function LoadingSkeleton() {
  const bar = (w: string, h = 16) => (
    <div style={{
      width: w, height: h,
      borderRadius: 'var(--radius-sm)',
      backgroundColor: 'var(--bg-overlay)',
      marginBottom: 8,
    }} />
  );
  return (
    <div role="status" aria-label="Loading database overview">
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))', gap: 12, marginBottom: 24 }}>
        {[...Array(8)].map((_, i) => (
          <div key={i} style={{ padding: 16, border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', backgroundColor: 'var(--bg-secondary)' }}>
            {bar('60%', 10)}
            {bar('50%', 24)}
          </div>
        ))}
      </div>
    </div>
  );
}

// ── Mini bar chart ─────────────────────────────────────────────────────────────

function TrendChart({ data }: { data: OverviewStats['daily_trend'] }) {
  if (!data.length) return null;

  const maxVal = data.reduce((max, point) => Math.max(max, point.reads, point.writes), 1);
  const BAR_H = 80;

  return (
    <div style={{
      overflowX: 'auto',
      padding: '12px 0',
    }}>
      <div style={{
        display: 'flex',
        alignItems: 'flex-end',
        gap: 3,
        minWidth: data.length * 24,
        height: BAR_H + 28,
      }}>
        {data.map((pt) => {
          const rh = Math.max(2, (pt.reads / maxVal) * BAR_H);
          const wh = Math.max(2, (pt.writes / maxVal) * BAR_H);
          const label = pt.date.slice(5); // MM-DD
          return (
            <div key={pt.date} style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', width: 20 }}>
              <div style={{ display: 'flex', alignItems: 'flex-end', gap: 1, height: BAR_H }}>
                <div style={{ width: 8, height: rh, backgroundColor: 'var(--accent-primary)', borderRadius: '2px 2px 0 0', opacity: 0.8 }} title={`Reads: ${pt.reads}`} />
                <div style={{ width: 8, height: wh, backgroundColor: '#f59e0b', borderRadius: '2px 2px 0 0', opacity: 0.8 }} title={`Writes: ${pt.writes}`} />
              </div>
              <div style={{ fontSize: '0.6rem', color: 'var(--text-tertiary)', marginTop: 4, transform: 'rotate(-45deg)', whiteSpace: 'nowrap' }}>
                {label}
              </div>
            </div>
          );
        })}
      </div>
      <div style={{ display: 'flex', gap: 16, marginTop: 16 }}>
        <LegendDot color="var(--accent-primary)" label="Reads" />
        <LegendDot color="#f59e0b" label="Writes" />
      </div>
    </div>
  );
}

function LegendDot({ color, label }: { color: string; label: string }) {
  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 6, fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>
      <div style={{ width: 10, height: 10, borderRadius: 2, backgroundColor: color }} />
      {label}
    </div>
  );
}

// ── Page ───────────────────────────────────────────────────────────────────────

export default function DatabaseOverview() {
  const { id: projectId } = useParams<{ id: string }>();
  return projectId ? <ProjectDatabaseOverview key={projectId} projectId={projectId} /> : null;
}

function ProjectDatabaseOverview({ projectId }: { projectId: string }) {
  const [result, setResult] = useState<{ stats: OverviewStats } | { error: string } | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    databaseService.getOverview(projectId, controller.signal)
      .then(stats => {
        if (!controller.signal.aborted) setResult({ stats });
      })
      .catch((cause) => {
        if (!controller.signal.aborted) {
          const error = cause instanceof Error ? cause.message : 'Failed to load overview';
          setResult({ error });
        }
      });
    return () => controller.abort();
  }, [projectId]);

  if (!result) return <PageShell><LoadingSkeleton /></PageShell>;
  if ('error' in result) return (
    <PageShell>
      <p role="alert" style={{ color: 'var(--error)' }}>{result.error}</p>
    </PageShell>
  );
  const { stats } = result;

  return (
    <PageShell>
      <div style={{ marginBottom: 24 }}>
        <h1 style={{ margin: 0, fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
          Database Overview
        </h1>
        <p style={{ margin: '6px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
          Real-time stats for your document database.
        </p>
      </div>

      {/* Today stats */}
      <SectionHeader>Today</SectionHeader>
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(160px, 1fr))', gap: 12, marginBottom: 8 }}>
        <StatCard label="Reads" value={fmtNum(stats.reads_today)} accent />
        <StatCard label="Writes" value={fmtNum(stats.writes_today)} />
        <StatCard label="Deletes" value={fmtNum(stats.deletes_today)} />
        <StatCard label="Requests" value={fmtNum(stats.requests_today)} />
        <StatCard label="Bandwidth" value={fmtBytes(stats.bandwidth_today)} />
        <StatCard label="Errors" value={fmtNum(stats.errors_today)} />
        <StatCard label="Avg Query" value={stats.avg_query_ms} unit="ms" />
      </div>

      {/* Database totals */}
      <SectionHeader>Database</SectionHeader>
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(160px, 1fr))', gap: 12, marginBottom: 8 }}>
        <StatCard label="Collections" value={fmtNum(stats.collection_count)} />
        <StatCard label="Documents" value={fmtNum(stats.document_count)} accent />
        <StatCard label="Indexes" value={`${stats.active_index_count} / ${stats.index_count}`} />
        <StatCard label="Storage" value={fmtBytes(stats.storage_bytes)} />
      </div>
      {stats.collection_count === 0 && (
        <p style={{ color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>No collections yet.</p>
      )}

      {/* Top Collections */}
      {stats.top_collections.length > 0 && (
        <>
          <SectionHeader>Top Collections</SectionHeader>
          <div style={{
            border: '1px solid var(--border-default)',
            borderRadius: 'var(--radius-lg)',
            overflow: 'hidden',
            marginBottom: 8,
          }}>
            <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 'var(--text-sm)' }}>
              <thead>
                <tr style={{ backgroundColor: 'var(--bg-overlay)' }}>
                  {['Path', 'Documents', 'Size'].map((h) => (
                    <th key={h} style={{ padding: '8px 14px', textAlign: 'left', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)', borderBottom: '1px solid var(--border-default)' }}>
                      {h}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {stats.top_collections.map((c, i) => (
                  <tr key={c.path} style={{ borderBottom: i < stats.top_collections.length - 1 ? '1px solid var(--border-default)' : 'none' }}>
                    <td style={{ padding: '9px 14px', color: 'var(--text-primary)', fontFamily: 'monospace', fontSize: '0.8rem' }}>{c.path}</td>
                    <td style={{ padding: '9px 14px', color: 'var(--text-primary)' }}>{fmtNum(c.document_count)}</td>
                    <td style={{ padding: '9px 14px', color: 'var(--text-secondary)' }}>{fmtBytes(c.size_bytes)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}

      {/* 30-day trend */}
      {stats.daily_trend.length > 0 && (
        <>
          <SectionHeader>30-Day Trend</SectionHeader>
          <div style={{
            border: '1px solid var(--border-default)',
            borderRadius: 'var(--radius-lg)',
            backgroundColor: 'var(--bg-secondary)',
            padding: '16px 20px',
          }}>
            <TrendChart data={stats.daily_trend} />
          </div>
        </>
      )}
    </PageShell>
  );
}
