// Analytics page logic: ranges, formatting, chart scaling, state classification.
// Run (from frontend/): node node_modules/typescript/bin/tsc -p tests/analytics && node node_modules/.tmp/analytics-tests/tests/analytics/analyticsModel.test.js
import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
  barHeight, bucketLabel, failedServices, formatCount, formatRate, formatTimestamp,
  labelIndices, niceMax, presetRange, sortedServices, viewState,
} from '../../src/pages/projects/analytics/analyticsModel.js';
import type { Overview, ServiceStat } from '../../src/pages/projects/analytics/analyticsModel.js';

test('presets are rolling windows ending now, second-aligned RFC 3339', () => {
  const now = new Date('2026-11-03T12:34:56.789Z');
  assert.deepEqual(presetRange('24h', now), { from: '2026-11-02T12:34:56Z', to: '2026-11-03T12:34:56Z' });
  assert.deepEqual(presetRange('90d', now), { from: '2026-08-05T12:34:56Z', to: '2026-11-03T12:34:56Z' });
});

test('counts and rates: null is shown as "—", never as 0', () => {
  assert.equal(formatCount(null), '—');
  assert.equal(formatCount(0), '0');
  assert.equal(formatCount(1234567), '1,234,567');
  assert.equal(formatRate(null), '—');
  assert.equal(formatRate(0), '0%');
  assert.equal(formatRate(0.0004), '<0.1%');
  assert.equal(formatRate(4 / 11), '36%');
  assert.equal(formatRate(0.025), '2.5%');
});

test('bucket labels and timestamps use the report timezone', () => {
  // 2026-10-20T21:00Z is local midnight of Oct 21 in Nairobi (UTC+3).
  assert.equal(bucketLabel('2026-10-20T21:00:00Z', 'day', 'Africa/Nairobi'), 'Oct 21');
  assert.equal(bucketLabel('2026-10-20T21:00:00Z', 'day', 'UTC'), 'Oct 20');
  assert.match(bucketLabel('2026-10-20T21:00:00Z', 'hour', 'Africa/Nairobi'), /Oct 21, 00:00/);
  assert.equal(bucketLabel('2026-10-20T21:00:00Z', 'day', 'Not/AZone'), 'Oct 20'); // falls back to UTC
  assert.match(formatTimestamp('2026-10-20T21:00:05Z', 'Africa/Nairobi'), /Oct 21, 2026, 00:00:05/);
});

test('chart scaling: nice maxima, visible non-zero bars, zero bars empty', () => {
  assert.equal(niceMax(0), 1);
  assert.equal(niceMax(7), 10);
  assert.equal(niceMax(13), 20);
  assert.equal(niceMax(450), 500);
  assert.equal(niceMax(1000), 1000);
  assert.equal(barHeight(0, 10, 140), 0);
  assert.equal(barHeight(1, 1000, 140), 2);
  assert.equal(barHeight(10, 10, 140), 140);
});

test('axis labels: all when few, bounded and including the last when many', () => {
  assert.deepEqual(labelIndices(0, 8), []);
  assert.deepEqual(labelIndices(5, 8), [0, 1, 2, 3, 4]);
  const many = labelIndices(90, 8);
  assert.ok(many.length <= 9 && many[0] === 0 && many[many.length - 1] === 89);
});

function svc(p: Partial<ServiceStat>): ServiceStat {
  return { service: 's', label: 'S', status: 'ok', events: 0, successes: null, failures: null, outcome_tracked: false, ...p };
}

test('empty vs data, failed services, ordering', () => {
  const o = {
    kpis: { total_events: 0 },
    services: [
      svc({ service: 'api_keys', label: 'API Keys', status: 'unavailable', events: null }),
      svc({ service: 'ai', label: 'AI Gateway', status: 'error', events: null }),
      svc({ service: 'db', label: 'Database', events: 3 }),
      svc({ service: 'auth', label: 'Authentication', events: 9 }),
    ],
  } as unknown as Overview;
  assert.equal(viewState(o), 'empty');
  assert.equal(viewState({ ...o, kpis: { ...o.kpis, total_events: null } } as Overview), 'unavailable');
  assert.equal(viewState({ ...o, kpis: { ...o.kpis, total_events: 1 } } as Overview), 'data');
  assert.deepEqual(failedServices(o), ['AI Gateway']);
  assert.deepEqual(sortedServices(o.services).map((s) => s.service), ['auth', 'db', 'ai', 'api_keys']);
});
