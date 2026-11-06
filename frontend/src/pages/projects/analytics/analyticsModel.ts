// Analytics page logic, free of React and imports so it can be unit-tested
// (tests/analytics). Types mirror backend/internal/modules/analytics/dto.

export type SourceStatus = 'ok' | 'error' | 'unavailable';
export type Outcome = 'success' | 'failure' | 'other' | 'not_tracked';

export interface RangeInfo {
  from: string;
  to: string;
  timezone: string;
  timezone_fallback: boolean;
  bucket: 'hour' | 'day';
}

/** null = not measurable for the selection (no source / no outcome-tracked source). */
export interface Kpis {
  total_events: number | null;
  outcome_tracked_events: number | null;
  successes: number | null;
  failures: number | null;
  failure_rate: number | null;
  active_end_users: number | null;
  new_end_users: number | null;
  end_users_status: 'ok' | 'error' | 'not_requested';
}

export interface ServiceStat {
  service: string;
  label: string;
  status: SourceStatus;
  source?: string;
  events: number | null;
  successes: number | null;
  failures: number | null;
  outcome_tracked: boolean;
  description?: string;
  outcome_note?: string;
  unavailable_reason?: string;
  error?: string;
}

export interface SeriesPoint {
  bucket_start: string;
  events: number;
  successes: number;
  failures: number;
  by_service: Record<string, number>;
}

export interface Overview {
  range: RangeInfo;
  project: { environment: string; timezone: string };
  partial: boolean;
  kpis: Kpis;
  services: ServiceStat[];
  series: SeriesPoint[];
  generated_at: string;
}

export interface ActivityItem {
  id: string;
  occurred_at: string;
  service: string;
  action: string;
  detail: string;
  outcome: Outcome;
}

export interface ActivityPage {
  range: RangeInfo;
  items: ActivityItem[];
  limit: number;
  offset: number;
  has_more: boolean;
  partial: boolean;
  sources: { service: string; status: SourceStatus | 'excluded'; reason?: string }[];
}

// ── Date ranges ───────────────────────────────────────────────────────────────

export type PresetId = '24h' | '7d' | '30d' | '90d';

export const PRESETS: { id: PresetId; label: string; hours: number }[] = [
  { id: '24h', label: '24 hours', hours: 24 },
  { id: '7d', label: '7 days', hours: 24 * 7 },
  { id: '30d', label: '30 days', hours: 24 * 30 },
  { id: '90d', label: '90 days', hours: 24 * 90 },
];

/** Rolling window ending at `now`, as RFC 3339 bounds for the API. */
export function presetRange(id: PresetId, now: Date): { from: string; to: string } {
  const p = PRESETS.find((x) => x.id === id) ?? PRESETS[1];
  const to = new Date(Math.floor(now.getTime() / 1000) * 1000);
  const from = new Date(to.getTime() - p.hours * 3600 * 1000);
  return { from: toRfc3339(from), to: toRfc3339(to) };
}

function toRfc3339(d: Date): string {
  return d.toISOString().replace(/\.\d{3}Z$/, 'Z');
}

// ── Formatting ────────────────────────────────────────────────────────────────

export function formatCount(n: number | null | undefined): string {
  if (n === null || n === undefined) return '—';
  return new Intl.NumberFormat('en-US').format(n);
}

/** Failure rate as a percentage; null (no outcome data) → "—". */
export function formatRate(r: number | null | undefined): string {
  if (r === null || r === undefined) return '—';
  const pct = r * 100;
  if (pct > 0 && pct < 0.1) return '<0.1%';
  return `${pct.toFixed(pct >= 10 || pct === 0 ? 0 : 1)}%`;
}

/** Bucket label in the report timezone (falls back to UTC on bad names). */
export function bucketLabel(iso: string, bucket: 'hour' | 'day', timeZone: string): string {
  const opts: Intl.DateTimeFormatOptions =
    bucket === 'hour'
      ? { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit', hour12: false }
      : { month: 'short', day: 'numeric' };
  try {
    return new Intl.DateTimeFormat('en-US', { ...opts, timeZone }).format(new Date(iso));
  } catch {
    return new Intl.DateTimeFormat('en-US', { ...opts, timeZone: 'UTC' }).format(new Date(iso));
  }
}

export function formatTimestamp(iso: string, timeZone: string): string {
  const opts: Intl.DateTimeFormatOptions = {
    year: 'numeric', month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false,
  };
  try {
    return new Intl.DateTimeFormat('en-US', { ...opts, timeZone }).format(new Date(iso));
  } catch {
    return new Intl.DateTimeFormat('en-US', { ...opts, timeZone: 'UTC' }).format(new Date(iso));
  }
}

// ── Chart scaling ─────────────────────────────────────────────────────────────

/** A "nice" axis maximum ≥ max (1, 2, 5 × 10^n), at least 1. */
export function niceMax(max: number): number {
  if (!(max > 0)) return 1;
  const exp = Math.pow(10, Math.floor(Math.log10(max)));
  for (const m of [1, 2, 5, 10]) {
    if (m * exp >= max) return m * exp;
  }
  return 10 * exp;
}

/** Bar height in px for a value; non-zero values stay visible (≥ 2px). */
export function barHeight(value: number, axisMax: number, height: number): number {
  if (value <= 0 || axisMax <= 0) return 0;
  return Math.max(2, Math.round((value / axisMax) * height));
}

/** Indices of buckets that get an x-axis label (at most `maxLabels`). */
export function labelIndices(count: number, maxLabels: number): number[] {
  if (count <= 0) return [];
  if (count <= maxLabels) return Array.from({ length: count }, (_, i) => i);
  const step = Math.ceil((count - 1) / (maxLabels - 1));
  const out: number[] = [];
  for (let i = 0; i < count; i += step) out.push(i);
  if (out[out.length - 1] !== count - 1) out.push(count - 1);
  return out;
}

// ── Page state classification ─────────────────────────────────────────────────

export type ViewState = 'unavailable' | 'empty' | 'data';

/** "unavailable": no selected service has a readable source; "empty": every
 *  readable source measured zero events. */
export function viewState(o: Overview): ViewState {
  if (o.kpis.total_events === null) return 'unavailable';
  return o.kpis.total_events === 0 ? 'empty' : 'data';
}

/** Services whose source failed, for the partial-data notice. */
export function failedServices(o: Overview): string[] {
  return o.services.filter((s) => s.status === 'error').map((s) => s.label);
}

/** Readable services sorted by events (desc), then unavailable / failed. */
export function sortedServices(services: ServiceStat[]): ServiceStat[] {
  const rank = (s: ServiceStat) => (s.status === 'ok' ? 0 : s.status === 'error' ? 1 : 2);
  return [...services].sort((a, b) => rank(a) - rank(b) || (b.events ?? 0) - (a.events ?? 0) || a.label.localeCompare(b.label));
}

export const OUTCOME_LABEL: Record<Outcome, string> = {
  success: 'Success',
  failure: 'Failure',
  other: 'Pending / other',
  not_tracked: 'Not recorded',
};

export const PAGE_SIZE = 25;
