import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type { CSSProperties, ReactNode } from 'react';
import { useOutletContext } from 'react-router-dom';
import type { Project } from '../../../types/project.types';
import { ENVIRONMENT_LABEL } from '../../../types/project.types';
import { analyticsService } from '../../../services/analytics.service';
import Skeleton from '../../../components/ui/Skeleton';
import {
  OUTCOME_LABEL, PAGE_SIZE, PRESETS,
  barHeight, bucketLabel, failedServices, formatCount, formatRate, formatTimestamp,
  labelIndices, niceMax, presetRange, sortedServices, viewState,
} from './analyticsModel';
import type { ActivityPage, Overview, PresetId, SeriesPoint, ServiceStat } from './analyticsModel';

// Project Analytics — cross-service activity from the platform's existing
// event records (see docs/internal/ANALYTICS.md). Every number comes from the
// API; nothing here is sample data.

const SERVICE_OPTIONS: { id: string; label: string }[] = [
  { id: '', label: 'All services' },
  { id: 'auth', label: 'Authentication' },
  { id: 'database', label: 'Database' },
  { id: 'realtime', label: 'Realtime' },
  { id: 'media', label: 'Media' },
  { id: 'storage', label: 'Storage' },
  { id: 'notifications', label: 'Notifications' },
  { id: 'payments', label: 'Payment Gateways' },
  { id: 'ai', label: 'AI Gateway' },
];

const SUCCESS = 'var(--success)';
const FAILURE = 'var(--error)';
const NEUTRAL = 'var(--text-secondary)';

function errMessage(e: unknown, fallback: string): string {
  return e instanceof Error && e.message ? e.message : fallback;
}

export default function ProjectAnalytics() {
  const { project } = useOutletContext<{ project: Project }>();
  // Keyed by project: switching projects starts from a clean state instead of
  // briefly showing the previous project's numbers.
  return <AnalyticsPage key={project.id} project={project} />;
}

function AnalyticsPage({ project }: { project: Project }) {
  const projectId = project.id;
  const [preset, setPreset] = useState<PresetId>('7d');
  const [service, setService] = useState('');
  const [range, setRange] = useState(() => presetRange('7d', new Date()));
  const [overview, setOverview] = useState<Overview | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const reqId = useRef(0);

  const services = useMemo(() => (service ? [service] : undefined), [service]);

  const load = useCallback(() => {
    const id = ++reqId.current;
    setLoading(true);
    setError(null);
    analyticsService.overview(projectId, { ...range, services })
      .then((o) => { if (id === reqId.current) setOverview(o); })
      .catch((e) => { if (id === reqId.current) { setOverview(null); setError(errMessage(e, 'Analytics could not be loaded.')); } })
      .finally(() => { if (id === reqId.current) setLoading(false); });
  }, [projectId, range, services]);

  useEffect(() => { load(); }, [load]);

  function choosePreset(p: PresetId) {
    setPreset(p);
    setRange(presetRange(p, new Date()));
  }
  function refresh() {
    setRange(presetRange(preset, new Date()));
  }

  const tz = overview?.range.timezone ?? project.timezone ?? 'UTC';

  return (
    <div style={{ padding: '32px 40px 80px', maxWidth: 1180 }}>
      <header style={{ display: 'flex', flexWrap: 'wrap', gap: 16, alignItems: 'flex-start', justifyContent: 'space-between', marginBottom: 24 }}>
        <div style={{ minWidth: 260, flex: '1 1 320px' }}>
          <h1 style={{ margin: 0, fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>Analytics</h1>
          <p style={{ margin: '4px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', maxWidth: 620 }}>
            Activity recorded by this project's services, counted from their event logs.
          </p>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6, marginTop: 10 }}>
            <Chip>{ENVIRONMENT_LABEL[project.environment] ?? project.environment}</Chip>
            <Chip>Timezone: {tz}{overview?.range.timezone_fallback ? ' (project timezone not recognised)' : ''}</Chip>
          </div>
        </div>
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, alignItems: 'center' }}>
          <label style={srOnly} htmlFor="analytics-service">Service</label>
          <select id="analytics-service" value={service} onChange={(e) => setService(e.target.value)} style={selectStyle} disabled={loading && !overview}>
            {SERVICE_OPTIONS.map((o) => <option key={o.id} value={o.id}>{o.label}</option>)}
          </select>
          <div role="group" aria-label="Date range" style={{ display: 'flex', background: 'var(--bg-secondary)', borderRadius: 'var(--radius-md)', padding: 3, gap: 2 }}>
            {PRESETS.map((p) => (
              <button key={p.id} type="button" aria-pressed={preset === p.id} onClick={() => choosePreset(p.id)} style={segStyle(preset === p.id)}>
                {p.label}
              </button>
            ))}
          </div>
          <button type="button" onClick={refresh} disabled={loading} style={ghostBtn} aria-label="Refresh analytics">
            {loading ? 'Loading…' : 'Refresh'}
          </button>
        </div>
      </header>

      {overview && (
        <p style={{ margin: '0 0 18px', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
          {formatTimestamp(overview.range.from, tz)} → {formatTimestamp(overview.range.to, tz)} · {overview.range.bucket === 'hour' ? 'Hourly' : 'Daily'} buckets in {tz}
        </p>
      )}

      {error && !loading && (
        <Banner tone="error">
          <span>{error}</span>
          <button type="button" onClick={load} style={linkBtn}>Retry</button>
        </Banner>
      )}

      {loading && !overview && <LoadingState />}

      {overview && (
        <div style={{ opacity: loading ? 0.6 : 1, transition: 'opacity var(--transition-fast)' }} aria-busy={loading}>
          {overview.partial && <PartialNotice overview={overview} />}
          <KpiGrid overview={overview} />
          {viewState(overview) === 'unavailable' ? (
            <EmptyState unavailable />
          ) : viewState(overview) === 'empty' ? (
            <EmptyState />
          ) : (
            <>
              <Card title="Activity over time" subtitle={`Recorded events per ${overview.range.bucket}, all included services.`}>
                <BarChart series={overview.series} bucket={overview.range.bucket} tz={tz} mode="events" />
              </Card>
              <Card
                title="Success vs failure"
                subtitle={`Only services that record outcomes (${overview.services.filter((s) => s.outcome_tracked && s.status === 'ok').map((s) => s.label).join(', ') || 'none in this selection'}).`}
              >
                {!overview.kpis.outcome_tracked_events
                  ? <Muted>{overview.kpis.outcome_tracked_events === null
                    ? 'The selected service does not record success or failure.'
                    : 'No outcome-tracked events in this range.'}</Muted>
                  : <BarChart series={overview.series} bucket={overview.range.bucket} tz={tz} mode="outcome" />}
              </Card>
            </>
          )}
          <ServiceBreakdown services={overview.services} />
          <ActivityTable projectId={projectId} range={range} services={services} tz={tz} />
        </div>
      )}
    </div>
  );
}

// ── KPIs ─────────────────────────────────────────────────────────────────────

function KpiGrid({ overview }: { overview: Overview }) {
  const k = overview.kpis;
  const endUsersNote = k.end_users_status === 'not_requested'
    ? 'Select Authentication or All services to see this.'
    : k.end_users_status === 'error' ? 'Could not be read.' : undefined;
  const outcomeNote = k.successes === null ? 'Not recorded by the selected service.' : undefined;
  const totalNote = k.total_events === null ? 'No data source for the selected service.' : undefined;
  return (
    <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(160px, 1fr))', gap: 12, marginBottom: 20 }}>
      <Kpi label="Recorded events" value={formatCount(k.total_events)} sub={totalNote} hint="All events recorded by the included services in this range." />
      <Kpi label="Successes" value={formatCount(k.successes)} color={k.successes ? SUCCESS : undefined} sub={outcomeNote} hint="Events with a success result, from services that record outcomes." />
      <Kpi label="Failures" value={formatCount(k.failures)} color={(k.failures ?? 0) > 0 ? FAILURE : undefined} sub={outcomeNote} hint="Events with a failure result, from services that record outcomes." />
      <Kpi label="Failure rate" value={formatRate(k.failure_rate)} sub={outcomeNote} hint="Failures ÷ (successes + failures); — when there are none." />
      <Kpi label="Active end users" value={formatCount(k.active_end_users)} sub={endUsersNote} hint="Distinct end users with any recorded authentication event (sign-in, refresh, verification…)." />
      <Kpi label="New end users" value={formatCount(k.new_end_users)} sub={endUsersNote} hint="End-user accounts created in this range that still exist." />
    </div>
  );
}

function Kpi({ label, value, hint, sub, color }: { label: string; value: string; hint: string; sub?: string; color?: string }) {
  return (
    <div title={hint} style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: '14px 16px', background: 'var(--bg-primary)' }}>
      <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.04em' }}>{label}</div>
      <div style={{ fontSize: '1.4rem', fontWeight: 'var(--font-semibold)', color: color ?? 'var(--text-primary)', marginTop: 6 }}>{value}</div>
      <div style={{ fontSize: '0.7rem', color: 'var(--text-tertiary)', marginTop: 4, lineHeight: 1.35 }}>{hint}</div>
      {sub && <div style={{ fontSize: '0.7rem', color: 'var(--text-secondary)', marginTop: 4, lineHeight: 1.35 }}>{sub}</div>}
    </div>
  );
}

// ── Chart ────────────────────────────────────────────────────────────────────

const CHART_H = 140;

function BarChart({ series, bucket, tz, mode }: { series: SeriesPoint[]; bucket: 'hour' | 'day'; tz: string; mode: 'events' | 'outcome' }) {
  const [showTable, setShowTable] = useState(false);
  const max = niceMax(Math.max(0, ...series.map((p) => (mode === 'events' ? p.events : Math.max(p.successes, p.failures)))));
  const labels = new Set(labelIndices(series.length, 8));
  const total = series.reduce((s, p) => s + (mode === 'events' ? p.events : p.successes + p.failures), 0);
  const aria = mode === 'events'
    ? `Bar chart of recorded events per ${bucket}: ${formatCount(total)} in total across ${series.length} buckets.`
    : `Bar chart of successes and failures per ${bucket}.`;
  return (
    <div>
      <div style={{ display: 'flex', gap: 8 }}>
        <div aria-hidden style={{ display: 'flex', flexDirection: 'column', justifyContent: 'space-between', height: CHART_H, fontSize: '0.65rem', color: 'var(--text-tertiary)', textAlign: 'right', minWidth: 28 }}>
          <span>{formatCount(max)}</span><span>{formatCount(max / 2)}</span><span>0</span>
        </div>
        <div role="img" aria-label={aria} style={{ flex: 1, minWidth: 0 }}>
          <div style={{ display: 'flex', alignItems: 'flex-end', gap: series.length > 60 ? 1 : 3, height: CHART_H, borderBottom: '1px solid var(--border-default)' }}>
            {series.map((p) => {
              const label = bucketLabel(p.bucket_start, bucket, tz);
              if (mode === 'events') {
                return (
                  <div key={p.bucket_start} title={`${label}: ${formatCount(p.events)} events`}
                    style={{ flex: 1, minWidth: 1, height: barHeight(p.events, max, CHART_H), background: 'var(--accent)', opacity: 0.85, borderRadius: '2px 2px 0 0' }} />
                );
              }
              return (
                <div key={p.bucket_start} title={`${label}: ${formatCount(p.successes)} successes, ${formatCount(p.failures)} failures`}
                  style={{ flex: 1, minWidth: 2, display: 'flex', alignItems: 'flex-end', gap: 1, height: '100%' }}>
                  <div style={{ flex: 1, height: barHeight(p.successes, max, CHART_H), background: SUCCESS, borderRadius: '2px 2px 0 0' }} />
                  <div style={{ flex: 1, height: barHeight(p.failures, max, CHART_H), background: FAILURE, borderRadius: '2px 2px 0 0' }} />
                </div>
              );
            })}
          </div>
          <div aria-hidden style={{ display: 'flex', gap: series.length > 60 ? 1 : 3, marginTop: 6, fontSize: '0.62rem', color: 'var(--text-tertiary)' }}>
            {series.map((p, i) => (
              <div key={p.bucket_start} style={{ flex: 1, minWidth: 1, overflow: 'visible', whiteSpace: 'nowrap', textAlign: 'center' }}>
                {labels.has(i) ? bucketLabel(p.bucket_start, bucket, tz) : ''}
              </div>
            ))}
          </div>
        </div>
      </div>
      <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between', gap: 8, marginTop: 10 }}>
        <div style={{ display: 'flex', gap: 14, fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>
          {mode === 'events'
            ? <Legend color="var(--accent)" label="Recorded events" />
            : <><Legend color={SUCCESS} label="Successes" /><Legend color={FAILURE} label="Failures" /></>}
        </div>
        <button type="button" onClick={() => setShowTable((v) => !v)} style={linkBtn} aria-expanded={showTable}>
          {showTable ? 'Hide data table' : 'View as table'}
        </button>
      </div>
      {showTable && (
        <div style={{ maxHeight: 260, overflow: 'auto', marginTop: 8, border: '1px solid var(--border-default)', borderRadius: 'var(--radius-md)' }}>
          <table style={tableStyle}>
            <caption style={srOnly}>{aria}</caption>
            <thead><tr><Th>{bucket === 'hour' ? 'Hour' : 'Day'} ({tz})</Th>{mode === 'events' ? <Th right>Events</Th> : <><Th right>Successes</Th><Th right>Failures</Th></>}</tr></thead>
            <tbody>
              {series.map((p) => (
                <tr key={p.bucket_start}>
                  <Td>{bucketLabel(p.bucket_start, bucket, tz)}</Td>
                  {mode === 'events' ? <Td right>{formatCount(p.events)}</Td> : <><Td right>{formatCount(p.successes)}</Td><Td right>{formatCount(p.failures)}</Td></>}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}

function Legend({ color, label }: { color: string; label: string }) {
  return <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}><span style={{ width: 10, height: 10, borderRadius: 2, background: color }} />{label}</span>;
}

// ── Service breakdown ─────────────────────────────────────────────────────────

function ServiceBreakdown({ services }: { services: ServiceStat[] }) {
  const rows = sortedServices(services);
  const maxEv = Math.max(1, ...rows.map((s) => s.events ?? 0));
  return (
    <Card title="Usage by service" subtitle="Each service's own event log. Unavailable means the service keeps no per-event record to count — not zero activity.">
      <div style={{ overflowX: 'auto' }}>
        <table style={tableStyle}>
          <caption style={srOnly}>Recorded events, successes and failures by service</caption>
          <thead><tr><Th>Service</Th><Th right>Events</Th><Th right>Successes</Th><Th right>Failures</Th><Th>What is counted</Th></tr></thead>
          <tbody>
            {rows.map((s) => (
              <tr key={s.service}>
                <Td>
                  <div style={{ fontWeight: 'var(--font-medium)', color: 'var(--text-primary)' }}>{s.label}</div>
                  {s.status === 'ok' && (
                    <div aria-hidden style={{ marginTop: 6, height: 4, background: 'var(--bg-tertiary)', borderRadius: 2, width: 120 }}>
                      <div style={{ width: `${((s.events ?? 0) / maxEv) * 100}%`, height: '100%', background: 'var(--accent)', borderRadius: 2 }} />
                    </div>
                  )}
                </Td>
                {s.status === 'ok' ? (
                  <>
                    <Td right>{formatCount(s.events)}</Td>
                    <Td right>{s.outcome_tracked ? <span style={{ color: SUCCESS }}>{formatCount(s.successes)}</span> : <NotRecorded />}</Td>
                    <Td right>{s.outcome_tracked ? <span style={{ color: (s.failures ?? 0) > 0 ? FAILURE : undefined }}>{formatCount(s.failures)}</span> : <NotRecorded />}</Td>
                  </>
                ) : (
                  <td colSpan={3} style={{ ...tdStyle, textAlign: 'right' }}>
                    <StatusPill tone={s.status === 'error' ? 'error' : 'neutral'}>{s.status === 'error' ? 'Could not be read' : 'No data source'}</StatusPill>
                  </td>
                )}
                <Td>
                  <div style={{ color: 'var(--text-secondary)', fontSize: 'var(--text-xs)', lineHeight: 1.45, maxWidth: 380 }}>
                    {s.status === 'unavailable' ? s.unavailable_reason : s.description}
                    {s.status !== 'unavailable' && s.outcome_note && <div style={{ color: 'var(--text-tertiary)', marginTop: 2 }}>{s.outcome_note}</div>}
                    {s.source && <div style={{ color: 'var(--text-tertiary)', marginTop: 2, fontFamily: 'var(--font-mono)' }}>source: {s.source}</div>}
                  </div>
                </Td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </Card>
  );
}

function NotRecorded() {
  return <span title="This service does not record success or failure" style={{ color: 'var(--text-tertiary)' }}>not recorded</span>;
}

// ── Activity ────────────────────────────────────────────────────────────────

function ActivityTable({ projectId, range, services, tz }: { projectId: string; range: { from: string; to: string }; services?: string[]; tz: string }) {
  const [outcome, setOutcome] = useState<'' | 'success' | 'failure'>('');
  const [offset, setOffset] = useState(0);
  const [page, setPage] = useState<ActivityPage | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const reqId = useRef(0);

  useEffect(() => { setOffset(0); }, [projectId, range, services, outcome]);

  const load = useCallback(() => {
    const id = ++reqId.current;
    setLoading(true);
    setError(null);
    analyticsService.activity(projectId, { ...range, services, outcome, limit: PAGE_SIZE, offset })
      .then((p) => { if (id === reqId.current) setPage(p); })
      .catch((e) => { if (id === reqId.current) { setPage(null); setError(errMessage(e, 'Activity could not be loaded.')); } })
      .finally(() => { if (id === reqId.current) setLoading(false); });
  }, [projectId, range, services, outcome, offset]);

  useEffect(() => { load(); }, [load]);

  const excluded = page?.sources.filter((s) => s.status === 'excluded').map((s) => s.service) ?? [];
  const failed = page?.sources.filter((s) => s.status === 'error').map((s) => s.service) ?? [];

  return (
    <Card
      title="Recent activity"
      subtitle={`Newest first, timestamps in ${tz}. Shows the event type and safe context only — no user identifiers, IP addresses or payloads.`}
      action={(
        <>
          <label style={srOnly} htmlFor="analytics-outcome">Result</label>
          <select id="analytics-outcome" value={outcome} onChange={(e) => setOutcome(e.target.value as '' | 'success' | 'failure')} style={selectStyle}>
            <option value="">All results</option>
            <option value="success">Successes only</option>
            <option value="failure">Failures only</option>
          </select>
        </>
      )}
    >
      {outcome && excluded.length > 0 && (
        <Muted>Not included because they do not record results: {excluded.join(', ')}.</Muted>
      )}
      {failed.length > 0 && <Banner tone="warning"><span>Some sources could not be read and are missing from this list: {failed.join(', ')}.</span></Banner>}
      {error && (
        <Banner tone="error"><span>{error}</span><button type="button" onClick={load} style={linkBtn}>Retry</button></Banner>
      )}
      {loading && !page && <div style={{ display: 'grid', gap: 8 }}>{[0, 1, 2, 3, 4].map((i) => <Skeleton key={i} height={34} />)}</div>}
      {page && page.items.length === 0 && !loading && <Muted>No activity recorded in this range{outcome ? ' for this result' : ''}.</Muted>}
      {page && page.items.length > 0 && (
        <div style={{ overflowX: 'auto', opacity: loading ? 0.6 : 1 }} aria-busy={loading}>
          <table style={tableStyle}>
            <caption style={srOnly}>Recent activity</caption>
            <thead><tr><Th>Time</Th><Th>Service</Th><Th>Event</Th><Th>Context</Th><Th>Result</Th></tr></thead>
            <tbody>
              {page.items.map((it) => (
                <tr key={it.id}>
                  <Td><span style={{ whiteSpace: 'nowrap', fontFamily: 'var(--font-mono)', fontSize: 'var(--text-xs)' }}>{formatTimestamp(it.occurred_at, tz)}</span></Td>
                  <Td>{SERVICE_OPTIONS.find((o) => o.id === it.service)?.label ?? it.service}</Td>
                  <Td><span style={{ fontFamily: 'var(--font-mono)', fontSize: 'var(--text-xs)' }}>{it.action}</span></Td>
                  <Td><span style={{ color: 'var(--text-secondary)' }}>{it.detail || '—'}</span></Td>
                  <Td><StatusPill tone={it.outcome === 'success' ? 'success' : it.outcome === 'failure' ? 'error' : 'neutral'}>{OUTCOME_LABEL[it.outcome] ?? it.outcome}</StatusPill></Td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {page && (page.offset > 0 || page.has_more) && (
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'flex-end', gap: 10, marginTop: 12, fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>
          <button type="button" style={ghostBtn} disabled={loading || offset === 0} onClick={() => setOffset(Math.max(0, offset - PAGE_SIZE))}>‹ Newer</button>
          <span>Showing {formatCount(page.offset + 1)}–{formatCount(page.offset + page.items.length)}</span>
          <button type="button" style={ghostBtn} disabled={loading || !page.has_more || offset + PAGE_SIZE > 5000} onClick={() => setOffset(offset + PAGE_SIZE)}>Older ›</button>
        </div>
      )}
    </Card>
  );
}

// ── States ────────────────────────────────────────────────────────────────────

function LoadingState() {
  return (
    <div aria-busy="true" aria-label="Loading analytics">
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(160px, 1fr))', gap: 12, marginBottom: 20 }}>
        {[0, 1, 2, 3, 4, 5].map((i) => <Skeleton key={i} height={92} borderRadius="var(--radius-lg)" />)}
      </div>
      <Skeleton height={220} borderRadius="var(--radius-lg)" style={{ marginBottom: 16 }} />
      <Skeleton height={300} borderRadius="var(--radius-lg)" />
    </div>
  );
}

function EmptyState({ unavailable = false }: { unavailable?: boolean }) {
  if (unavailable) {
    return (
      <div style={{ padding: '36px 24px', textAlign: 'center', border: '1px dashed var(--border-default)', borderRadius: 'var(--radius-lg)', marginBottom: 20 }}>
        <div style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)' }}>No data source for this selection</div>
        <p style={{ margin: '6px auto 0', maxWidth: 520, fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', lineHeight: 1.5 }}>
          The selected service does not keep a per-event record that can be counted. See “Usage by service” below for the reason.
        </p>
      </div>
    );
  }
  return (
    <div style={{ padding: '36px 24px', textAlign: 'center', border: '1px dashed var(--border-default)', borderRadius: 'var(--radius-lg)', marginBottom: 20 }}>
      <div style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)' }}>No activity recorded in this range</div>
      <p style={{ margin: '6px auto 0', maxWidth: 520, fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', lineHeight: 1.5 }}>
        Events appear here once your apps use this project's services through an API key — sign-ins, database operations,
        uploads, notifications, payments, AI calls and media sessions. Try a longer date range.
      </p>
    </div>
  );
}

function PartialNotice({ overview }: { overview: Overview }) {
  const failed = failedServices(overview);
  const parts: string[] = [];
  if (failed.length) parts.push(`${failed.join(', ')} could not be read`);
  if (overview.kpis.end_users_status === 'error') parts.push('end-user counts could not be read');
  return (
    <Banner tone="warning">
      <span>Partial data: {parts.join('; ')}. Totals exclude them — they are not counted as zero.</span>
    </Banner>
  );
}

// ── Primitives ────────────────────────────────────────────────────────────────

function Card({ title, subtitle, action, children }: { title: string; subtitle?: string; action?: ReactNode; children: ReactNode }) {
  return (
    <section style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: '16px 18px', marginBottom: 16, background: 'var(--bg-primary)' }}>
      <div style={{ display: 'flex', flexWrap: 'wrap', gap: 10, alignItems: 'flex-start', justifyContent: 'space-between', marginBottom: 14 }}>
        <div>
          <h2 style={{ margin: 0, fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>{title}</h2>
          {subtitle && <p style={{ margin: '3px 0 0', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', maxWidth: 720 }}>{subtitle}</p>}
        </div>
        {action && <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>{action}</div>}
      </div>
      {children}
    </section>
  );
}

function Banner({ tone, children }: { tone: 'error' | 'warning'; children: ReactNode }) {
  const c = tone === 'error'
    ? { bg: 'var(--error-bg)', border: 'var(--error)', fg: 'var(--error)' }
    : { bg: 'rgba(245,158,11,0.08)', border: 'rgba(245,158,11,0.35)', fg: '#b45309' };
  return (
    <div role={tone === 'error' ? 'alert' : 'status'} style={{ display: 'flex', flexWrap: 'wrap', gap: 12, alignItems: 'center', justifyContent: 'space-between', padding: '10px 14px', marginBottom: 14, borderRadius: 'var(--radius-md)', background: c.bg, border: `1px solid ${c.border}`, color: c.fg, fontSize: 'var(--text-sm)' }}>
      {children}
    </div>
  );
}

function StatusPill({ tone, children }: { tone: 'success' | 'error' | 'neutral'; children: ReactNode }) {
  const fg = tone === 'success' ? SUCCESS : tone === 'error' ? FAILURE : NEUTRAL;
  const bg = tone === 'success' ? 'var(--success-bg)' : tone === 'error' ? 'var(--error-bg)' : 'var(--bg-tertiary)';
  return <span style={{ display: 'inline-block', padding: '2px 8px', borderRadius: 'var(--radius-full)', fontSize: '0.7rem', fontWeight: 'var(--font-medium)', color: fg, background: bg, whiteSpace: 'nowrap' }}>{children}</span>;
}

function Chip({ children }: { children: ReactNode }) {
  return <span style={{ fontSize: '0.7rem', color: 'var(--text-secondary)', background: 'var(--bg-secondary)', border: '1px solid var(--border-default)', borderRadius: 'var(--radius-full)', padding: '2px 10px' }}>{children}</span>;
}

function Muted({ children }: { children: ReactNode }) {
  return <p style={{ margin: '0 0 10px', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{children}</p>;
}

function Th({ children, right }: { children: ReactNode; right?: boolean }) {
  return <th scope="col" style={{ textAlign: right ? 'right' : 'left', padding: '8px 12px', fontSize: '0.68rem', textTransform: 'uppercase', letterSpacing: '0.04em', color: 'var(--text-tertiary)', fontWeight: 'var(--font-medium)', background: 'var(--bg-secondary)', borderBottom: '1px solid var(--border-default)', whiteSpace: 'nowrap' }}>{children}</th>;
}

const tdStyle: CSSProperties = { padding: '10px 12px', borderBottom: '1px solid var(--border-default)', fontSize: 'var(--text-sm)', color: 'var(--text-primary)', verticalAlign: 'top' };

function Td({ children, right }: { children: ReactNode; right?: boolean }) {
  return <td style={{ ...tdStyle, textAlign: right ? 'right' : 'left' }}>{children}</td>;
}

const tableStyle: CSSProperties = { width: '100%', borderCollapse: 'collapse' };
const srOnly: CSSProperties = { position: 'absolute', width: 1, height: 1, padding: 0, margin: -1, overflow: 'hidden', clip: 'rect(0,0,0,0)', whiteSpace: 'nowrap', border: 0 };
const selectStyle: CSSProperties = { height: 32, padding: '0 10px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'var(--bg-primary)', color: 'var(--text-primary)', fontSize: 'var(--text-xs)' };
const ghostBtn: CSSProperties = { height: 32, padding: '0 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'var(--bg-primary)', color: 'var(--text-primary)', fontSize: 'var(--text-xs)', cursor: 'pointer' };
const linkBtn: CSSProperties = { background: 'none', border: 'none', padding: 0, color: 'var(--text-primary)', textDecoration: 'underline', fontSize: 'var(--text-xs)', cursor: 'pointer' };

function segStyle(active: boolean): CSSProperties {
  return {
    height: 26, padding: '0 10px', borderRadius: 'calc(var(--radius-md) - 2px)', fontSize: 'var(--text-xs)', cursor: 'pointer',
    border: active ? '1px solid var(--border-default)' : '1px solid transparent',
    background: active ? 'var(--bg-primary)' : 'transparent',
    color: active ? 'var(--text-primary)' : 'var(--text-secondary)',
    fontWeight: active ? 'var(--font-medium)' : 'var(--font-regular)',
  };
}
