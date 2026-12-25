// Browser acceptance for the Functions dashboard against the local mock API
// (mock-api.mjs). No real backend, credentials or provider. See tests/functions/README.md.
// Usage: PW_TOOLS=<node_modules with playwright> node run.mjs <screenshotDir>
import { pathToFileURL } from 'node:url';
if (!process.env.PW_TOOLS || !process.argv[2]) { console.error('usage: PW_TOOLS=<node_modules> node run.mjs <screenshotDir>'); process.exit(2); }
const { chromium } = await import(pathToFileURL(`${process.env.PW_TOOLS}/playwright/index.mjs`).href);
const SHOTS = process.argv[2];
const ON = 'http://127.0.0.1:4173', OFF = 'http://127.0.0.1:4174', MOCK = 'http://127.0.0.1:4599';
const P = '6f1c2a4e-8b3d-4c5e-9f70-1a2b3c4d5e6f', F = '0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d', E = '66666666-7777-4888-8999-aaaaaaaaaaaa';
const results = [];
const setMode = m => fetch(`${MOCK}/__mock/mode/${m}`);
const browser = await chromium.launch();
async function step(name, page, fn) {
  try { await fn(); results.push({ step: name, result: 'PASS' }); }
  catch (e) { results.push({ step: name, result: 'FAIL', error: String(e.message || e).split('\n')[0] }); }
  try { await page.screenshot({ path: `${SHOTS}/${String(results.length).padStart(2, '0')}-${name.replace(/[^a-z0-9]+/gi, '-').toLowerCase()}.png`, fullPage: true }); } catch {}
}
const expectText = async (page, text, timeout = 8000) => page.getByText(text, { exact: false }).first().waitFor({ state: 'visible', timeout });
async function login(page, origin) {
  await page.goto(`${origin}/login`);
  await page.getByLabel('Email').fill('owner@example.test');
  await page.getByLabel('Password', { exact: true }).fill('not-a-real-password');
  await page.getByRole('button', { name: 'Sign in' }).click();
  await page.waitForURL(/\/dashboard/, { timeout: 10000 });
}
const errors = [];
async function newPage() {
  const ctx = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  const page = await ctx.newPage();
  page.on('pageerror', e => errors.push(`pageerror: ${e.message}`));
  return page;
}

// ---- Flag-on build ----
await setMode('ok');
await fetch(`${MOCK}/api/v1/admin/logout`, { method: 'POST' });
let page = await newPage();
const root = `${ON}/dashboard/projects/${P}`;
const fn = `${root}/functions/${F}`;
await step('on: login (mocked)', page, () => login(page, ON));
await step('on: project page', page, async () => { await page.goto(`${root}/overview`); await expectText(page, 'Acceptance Project'); });
await step('on: Functions nav visible', page, async () => { await page.locator('button.ss-sidebar-item', { hasText: /^Functions$/ }).first().waitFor({ timeout: 8000 }); });
await step('on: Functions nav icon rendered', page, async () => { const n = await page.locator('button.ss-sidebar-item', { hasText: /^Functions$/ }).first().locator('svg').count(); if (n !== 1) throw new Error(`svg count ${n}`); });
await step('on: functions list', page, async () => {
  await page.locator('button.ss-sidebar-item', { hasText: /^Functions$/ }).first().click();
  await page.waitForURL(/\/functions$/); await expectText(page, 'hello-world');
});
await step('on: create-function form', page, async () => {
  await page.getByRole('button', { name: 'Create function' }).click();
  await page.getByRole('form', { name: 'Create function' }).waitFor();
  await page.getByLabel('Function name').fill('created-fn');
  await expectText(page, 'Selected runtime');
  await page.getByRole('button', { name: 'Create draft' }).click();
  await expectText(page, 'Created created-fn.');
});
await step('on: function detail overview', page, async () => { await page.goto(fn); await expectText(page, 'Function overview'); await page.getByRole('navigation', { name: 'Function workflow' }).waitFor(); });
const tabs = [['source', 'Source'], ['builds', 'Builds'], ['versions', 'Versions'], ['configuration', 'Configuration'], ['deployments', 'Deployments'], ['executions', 'Executions']];
const idHints = { source: '11111111-2222-4333-8444-555555555555', builds: '22222222-3333-4444-8555-666666666666', versions: '33333333-4444-4555-8666-777777777777', configuration: 'GREETING', deployments: '55555555-6666-4777-8888-999999999999', executions: E };
for (const [slug, label] of tabs) {
  await step(`on: tab ${label}`, page, async () => {
    await page.getByRole('navigation', { name: 'Function workflow' }).getByRole('link', { name: label, exact: true }).click();
    await page.waitForURL(new RegExp(`/${slug}$`));
    await expectText(page, idHints[slug]);
  });
}
await step('on: deployments readiness-pending note', page, async () => { await page.goto(`${fn}/deployments`); await expectText(page, 'Readiness pending'); });
await step('on: invoke result display', page, async () => {
  await page.goto(`${fn}/run`);
  await page.getByLabel('JSON input').fill('{"name":"acceptance"}');
  await page.locator('form').getByRole('button', { name: /run|invoke|execute/i }).first().click();
  await expectText(page, 'hello from mock');
});
await step('on: execution detail + result', page, async () => { await page.goto(`${fn}/executions/${E}`); await page.getByRole('button', { name: 'Retrieve terminal result' }).click(); await expectText(page, 'hello from mock'); });
await step('on: execution logs view', page, async () => { await page.goto(`${fn}/executions/${E}/logs`); await expectText(page, 'mock log line one'); });
await step('on: build logs view', page, async () => { await page.goto(`${fn}/builds`); await page.getByRole('button', { name: 'Inspect build and logs' }).first().click(); await expectText(page, 'Build details'); await expectText(page, 'mock log line one'); });

// ---- Permissions / availability (flag-on) ----
for (const [m, expect] of [['403', /permission/i], ['503', /unavailable|temporarily/i], ['404route', /not enabled on this server/i]]) {
  await step(`on: functions list under ${m}`, page, async () => {
    await setMode(m); await page.goto(`${root}/functions`);
    await page.getByRole('alert').filter({ hasText: expect }).first().waitFor({ timeout: 8000 });
    if (await page.getByText(/\bundefined\b|\[object Object\]/).count()) throw new Error('raw/garbled error text shown');
  });
  await step(`on: function detail under ${m}`, page, async () => {
    await page.goto(fn);
    await page.getByRole('alert').filter({ hasText: expect }).first().waitFor({ timeout: 8000 });
  });
}
await step('on: request ID shown on 503', page, async () => { await setMode('503'); await page.goto(`${root}/functions`); await expectText(page, 'req-mock-503'); });
await step('on: recovery after 503 via Retry', page, async () => { await setMode('ok'); await page.getByRole('button', { name: 'Retry' }).first().click(); await expectText(page, 'hello-world'); });
await step('on: 401 ends session and returns to login', page, async () => {
  await setMode('401'); await page.goto(`${root}/functions`);
  // Mock /session stays logged-in server-side; the in-memory token is cleared and auth-expired fires.
  await page.waitForURL(/\/login/, { timeout: 8000 });
});
await setMode('ok');

// ---- Flag-off build ----
const page2 = await newPage(); let offNote = '';
await fetch(`${MOCK}/api/v1/admin/logout`, { method: 'POST' });
await step('off: login (mocked)', page2, () => login(page2, OFF));
await step('off: project page, no Functions nav', page2, async () => {
  await page2.goto(`${OFF}/dashboard/projects/${P}/overview`); await expectText(page2, 'Acceptance Project');
  await page2.waitForTimeout(500);
  const n = await page2.getByRole('button', { name: 'Functions', exact: true }).count() + await page2.getByRole('link', { name: 'Functions', exact: true }).count();
  const card = await page2.getByText('Manage server functions').count();
  if (n || card) throw new Error(`Functions nav links=${n} cards=${card}`);
});
await step('off: direct functions URL unavailable', page2, async () => {
  await page2.goto(`${OFF}/dashboard/projects/${P}/functions`); await page2.waitForTimeout(1000);
  if (/\/functions/.test(page2.url())) throw new Error(`still at ${page2.url()}`);
  if (await page2.getByRole('heading', { name: 'Functions' }).count()) throw new Error('Functions heading rendered');
  offNote = `redirected to ${new URL(page2.url()).pathname}`;
});
await step('off: direct function detail URL unavailable', page2, async () => {
  await page2.goto(`${OFF}/dashboard/projects/${P}/functions/${F}/run`); await page2.waitForTimeout(1000);
  if (/\/functions/.test(page2.url())) throw new Error(`still at ${page2.url()}`);
});

results.find(r => r.step === 'off: direct functions URL unavailable').note = offNote;
await browser.close();
const unknown = await (await fetch(`${MOCK}/__mock/unknown`)).json();
console.log(JSON.stringify({ results, pageErrors: errors, unstubbedRoutes: unknown.data }, null, 1));
console.log(`\n${results.filter(r => r.result === 'PASS').length}/${results.length} PASS`);
