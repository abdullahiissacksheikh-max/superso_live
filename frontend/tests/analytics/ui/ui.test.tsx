// Analytics page UI tests (jsdom + real React + real router), run by
// run_ui_tests.mjs. The analytics service is replaced by mockService.ts; the
// page, model and shared components are the real source.
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { MemoryRouter, Outlet, Route, Routes } from 'react-router-dom';
import ProjectAnalytics from '../../../src/pages/projects/analytics/ProjectAnalytics';
import type { ActivityPage, Overview } from '../../../src/pages/projects/analytics/analyticsModel';
import { calls, handlers } from './mockService';

const project = { id: 'p-1', environment: 'development', timezone: 'Africa/Nairobi' };

function overview(over: Partial<Overview> = {}): Overview {
  return {
    range: { from: '2026-10-27T12:00:00Z', to: '2026-11-03T12:00:00Z', timezone: 'Africa/Nairobi', timezone_fallback: false, bucket: 'day' },
    project: { environment: 'development', timezone: 'Africa/Nairobi' },
    partial: false,
    kpis: { total_events: 20, outcome_tracked_events: 12, successes: 7, failures: 4, failure_rate: 4 / 11, active_end_users: 1, new_end_users: 1, end_users_status: 'ok' },
    services: [
      { service: 'ai', label: 'AI Gateway', status: 'ok', source: 'ai_usage_logs', events: 3, successes: 2, failures: 1, outcome_tracked: true, description: 'AI provider chat calls.' },
      { service: 'auth', label: 'Authentication', status: 'ok', source: 'auth_activity', events: 17, successes: null, failures: null, outcome_tracked: false, description: 'Auth events.' },
      { service: 'api_keys', label: 'API Keys', status: 'unavailable', events: null, successes: null, failures: null, outcome_tracked: false, unavailable_reason: 'No per-request history.' },
    ],
    series: [
      { bucket_start: '2026-10-31T21:00:00Z', events: 12, successes: 5, failures: 2, by_service: { ai: 2, auth: 10 } },
      { bucket_start: '2026-11-01T21:00:00Z', events: 8, successes: 2, failures: 2, by_service: { ai: 1, auth: 7 } },
    ],
    generated_at: '2026-11-03T12:00:00Z',
    ...over,
  };
}

function activityPage(offset: number, n: number, hasMore: boolean): ActivityPage {
  return {
    range: overview().range, limit: 25, offset, has_more: hasMore, partial: false,
    items: Array.from({ length: n }, (_, i) => ({ id: `ai:${offset + i}`, occurred_at: '2026-11-01T10:00:00Z', service: 'ai', action: 'chat', detail: 'openai / gpt-x', outcome: i % 2 ? 'failure' : 'success' })),
    sources: [{ service: 'ai', status: 'ok' }],
  };
}

async function flush() { for (let i = 0; i < 5; i++) await act(async () => { await Promise.resolve(); }); }

async function mount() {
  const el = document.createElement('div');
  document.body.innerHTML = '';
  document.body.appendChild(el);
  const root = createRoot(el);
  await act(async () => {
    root.render(
      <MemoryRouter initialEntries={['/p/analytics']}>
        <Routes>
          <Route path="/p" element={<Outlet context={{ project }} />}>
            <Route path="analytics" element={<ProjectAnalytics />} />
          </Route>
        </Routes>
      </MemoryRouter>,
    );
  });
  return { el, unmount: () => act(() => root.unmount()) };
}

const text = (el: Element) => el.textContent ?? '';
function button(el: Element, label: string): HTMLButtonElement {
  const b = [...el.querySelectorAll('button')].find((x) => x.textContent?.trim() === label);
  assert.ok(b, `button "${label}" not found`);
  return b as HTMLButtonElement;
}

test('loading skeleton while the overview request is pending', async () => {
  calls.length = 0;
  handlers.overview = () => new Promise(() => {});
  const { el, unmount } = await mount();
  assert.ok(el.querySelector('[aria-label="Loading analytics"]'), 'skeleton shown');
  assert.equal(calls[0].kind, 'overview');
  assert.equal(calls[0].projectId, 'p-1');
  await unmount();
});

test('renders KPIs, unavailable source, charts with table alternative, and activity from API data', async () => {
  calls.length = 0;
  handlers.overview = async () => overview();
  handlers.activity = async (q) => activityPage(Number(q.offset), 25, true);
  const { el, unmount } = await mount();
  await flush();
  const t = text(el);
  for (const s of ['Recorded events20All', 'Successes7Events', 'Failures4Events', 'Failure rate36%Failures', 'Active end users1Distinct', 'New end users1End-user']) {
    assert.ok(t.replace(/\s+/g, '').includes(s.replace(/\s+/g, '')), `missing KPI ${s}`);
  }
  assert.ok(t.includes('No data source'), 'API Keys shown as no data source, not zero');
  assert.ok(t.includes('not recorded'), 'Authentication outcome shown as not recorded');
  assert.ok(t.includes('Timezone: Africa/Nairobi'));
  assert.equal(el.querySelectorAll('[role="img"]').length, 2, 'two charts');
  assert.ok(el.querySelector('[role="img"]')?.getAttribute('aria-label')?.includes('20 in total'));
  await act(async () => { button(el, 'View as table').click(); });
  assert.ok(text(el).includes('Nov 1'), 'chart data table uses the project timezone (Oct 31 21:00Z = Nov 1 Nairobi)');
  assert.equal(el.querySelectorAll('tbody tr').length >= 25, true, 'activity rows rendered');
  assert.ok(t.includes('openai / gpt-x'));
  await unmount();
});

test('activity pagination requests the next offset', async () => {
  calls.length = 0;
  handlers.overview = async () => overview();
  handlers.activity = async (q) => activityPage(Number(q.offset), 25, Number(q.offset) === 0);
  const { el, unmount } = await mount();
  await flush();
  await act(async () => { button(el, 'Older ›').click(); });
  await flush();
  const offsets = calls.filter((c) => c.kind === 'activity').map((c) => c.q.offset);
  assert.equal(offsets[offsets.length - 1], 25);
  assert.ok(text(el).includes('Showing 26–50'));
  assert.equal(button(el, 'Older ›').disabled, true, 'no more pages');
  await unmount();
});

test('empty state when every source measured zero', async () => {
  handlers.overview = async () => overview({ kpis: { ...overview().kpis, total_events: 0, outcome_tracked_events: 0, successes: 0, failures: 0, failure_rate: null }, series: [] });
  handlers.activity = async () => activityPage(0, 0, false);
  const { el, unmount } = await mount();
  await flush();
  assert.ok(text(el).includes('No activity recorded in this range'));
  assert.ok(text(el).replace(/\s+/g, '').includes('Failurerate—'), 'null rate shown as —');
  await unmount();
});

test('error state with a working retry', async () => {
  calls.length = 0;
  let fail = true;
  handlers.overview = async () => { if (fail) throw new Error('analytics data could not be read; please retry'); return overview(); };
  handlers.activity = async () => activityPage(0, 1, false);
  const { el, unmount } = await mount();
  await flush();
  const alert = el.querySelector('[role="alert"]');
  assert.ok(alert && text(alert).includes('could not be read'), 'error banner');
  assert.ok(!text(el).includes('Recorded events'), 'no numbers shown on error');
  fail = false;
  await act(async () => { button(el, 'Retry').click(); });
  await flush();
  assert.ok(text(el).includes('Recorded events'), 'recovers after retry');
  assert.equal(el.querySelector('[role="alert"]'), null);
  await unmount();
});

test('partial data notice names the failed source', async () => {
  handlers.overview = async () => overview({
    partial: true,
    services: [...overview().services, { service: 'payments', label: 'Payment Gateways', status: 'error', events: null, successes: null, failures: null, outcome_tracked: true, error: 'x' }],
  });
  handlers.activity = async () => activityPage(0, 1, false);
  const { el, unmount } = await mount();
  await flush();
  assert.ok(text(el).includes('Partial data: Payment Gateways could not be read'));
  assert.ok(text(el).includes('Could not be read'));
  await unmount();
});

test('date range preset and service filter are sent to the API', async () => {
  calls.length = 0;
  handlers.overview = async () => overview();
  handlers.activity = async () => activityPage(0, 1, false);
  const { el, unmount } = await mount();
  await flush();
  await act(async () => { button(el, '30 days').click(); });
  await flush();
  const ov = calls.filter((c) => c.kind === 'overview');
  const last = ov[ov.length - 1].q as { from: string; to: string };
  assert.equal(Date.parse(last.to) - Date.parse(last.from), 30 * 24 * 3600 * 1000);
  const select = el.querySelector('#analytics-service') as HTMLSelectElement;
  await act(async () => {
    select.value = 'ai';
    select.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await flush();
  const ov2 = calls.filter((c) => c.kind === 'overview');
  assert.deepEqual(ov2[ov2.length - 1].q.services, ['ai']);
  const act2 = calls.filter((c) => c.kind === 'activity');
  assert.deepEqual(act2[act2.length - 1].q.services, ['ai']);
  const outcome = el.querySelector('#analytics-outcome') as HTMLSelectElement;
  await act(async () => {
    outcome.value = 'failure';
    outcome.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await flush();
  const act3 = calls.filter((c) => c.kind === 'activity');
  assert.equal(act3[act3.length - 1].q.outcome, 'failure');
  assert.equal(act3[act3.length - 1].q.offset, 0);
  await unmount();
});


test('a service without outcomes shows outcome KPIs as not recorded, not 0', async () => {
  handlers.overview = async () => overview({
    kpis: { total_events: 4, outcome_tracked_events: null, successes: null, failures: null, failure_rate: null, active_end_users: null, new_end_users: null, end_users_status: 'not_requested' },
    services: [{ service: 'media', label: 'Media', status: 'ok', events: 4, successes: null, failures: null, outcome_tracked: false }],
  });
  handlers.activity = async () => activityPage(0, 0, false);
  const { el, unmount } = await mount();
  await flush();
  const t = text(el).replace(/\s+/g, '');
  assert.ok(t.includes('Successes—'), 'successes shown as —');
  assert.ok(!t.includes('Successes0'), 'never 0');
  assert.ok(text(el).includes('Not recorded by the selected service.'));
  assert.ok(text(el).includes('does not record success or failure'));
  await unmount();
});

test('a selection with no data source shows the unavailable state', async () => {
  handlers.overview = async () => overview({
    kpis: { total_events: null, outcome_tracked_events: null, successes: null, failures: null, failure_rate: null, active_end_users: null, new_end_users: null, end_users_status: 'not_requested' },
    services: [{ service: 'api_keys', label: 'API Keys', status: 'unavailable', events: null, successes: null, failures: null, outcome_tracked: false, unavailable_reason: 'No per-request history.' }],
    series: [],
  });
  handlers.activity = async () => activityPage(0, 0, false);
  const { el, unmount } = await mount();
  await flush();
  assert.ok(text(el).includes('No data source for this selection'));
  assert.ok(text(el).replace(/\s+/g, '').includes('Recordedevents—'));
  await unmount();
});
