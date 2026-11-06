// Run ONLY against the isolated disposable acceptance server; never production.
// FOCUSED_DISPOSABLE_ACCEPTANCE=1 UI_TOOLS=/path/to/node_modules node acceptance/focused-tasks/browser.cjs
// Requires Playwright and installed Google Chrome. No secrets or network traces are saved.
const { chromium } = require(`${process.env.UI_TOOLS}/playwright`);
const crypto = require('node:crypto');
const fs = require('node:fs');
const { execFileSync } = require('node:child_process');
const { createDeveloperFixture } = require('../lib/developer-fixtures.cjs');
const base = 'http://localhost:18081';
const ui = 'http://localhost:5176';
function check(value, message) { if (!value) throw new Error(message); }
function sql(query) {
  const env = { ...process.env };
  for (const name of ['PGSERVICE', 'PGSERVICEFILE', 'PGHOSTADDR']) delete env[name];
  return execFileSync('psql', ['-h', '/tmp', '-p', '5432', '-d', 'superso_focused_browser_20261104', '-Atqc', query], { encoding: 'utf8', env }).trim();
}
async function call(path, { method = 'GET', token, key, body } = {}) {
  const r = await fetch(base + path, { method, headers: {
    'Content-Type': 'application/json', ...(token ? { Authorization: `Bearer ${token}` } : {}), ...(key ? { 'X-API-Key': key } : {}),
  }, ...(body === undefined ? {} : { body: JSON.stringify(body) }) });
  const json = await r.json();
  return { status: r.status, data: json.data, ok: json.success };
}
async function main() {
  check(process.env.FOCUSED_DISPOSABLE_ACCEPTANCE === '1', 'Disposable acceptance opt-in required');
  const suffix = crypto.randomBytes(5).toString('hex');
  const password = crypto.randomBytes(20).toString('hex');
  const email = `focused_${suffix}@example.test`;
  await createDeveloperFixture(base, { full_name: 'Disposable Acceptance', username: `focused_${suffix}`, email, phone: '+254700000001', password, confirm_password: password });
  const login = await call('/api/v1/admin/login', { method: 'POST', body: { email, password } });
  check(login.status === 200, 'Disposable admin login failed');
  const token = login.data.token;
  const project = await call('/api/v1/projects', { method: 'POST', token, body: { name: `Focused Acceptance ${suffix}`, environment: 'development', region: 'africa', color: 'green', timezone: 'Africa/Nairobi' } });
  check(project.status === 201, 'Disposable project creation failed');
  const pid = project.data.id;
  const projectBase = `/api/v1/projects/${pid}`;
  let browser;
  try {
    browser = await chromium.launch({ channel: 'chrome', headless: true });
    const context = await browser.newContext({ permissions: ['clipboard-read', 'clipboard-write'], viewport: { width: 1440, height: 1000 } });
    check((await context.request.post(`${base}/api/v1/admin/login`, { data: { email, password } })).status() === 200, 'Browser fixture login failed');
    const page = await context.newPage();
    const secrets = [];
    await page.goto(`${ui}/dashboard/projects/${pid}/api-keys`);
    await page.getByRole('button', { name: 'New Key', exact: true }).click();
    await page.getByPlaceholder('e.g. Mobile App Key').fill('Disposable Browser Key');
    await page.getByRole('button', { name: 'write', exact: true }).click();
    const creation = page.waitForResponse(r => r.url().endsWith(`/projects/${pid}/api-keys`) && r.request().method() === 'POST');
    await page.getByRole('button', { name: 'Create Key', exact: true }).click();
    const createResponse = await creation;
    check(createResponse.headers()['cache-control'] === 'no-store', 'Create response can be cached');
    const created = await page.getByRole('textbox', { name: 'New API key', exact: true }).inputValue();
    secrets.push(created);
    check(created.length > 20, 'Create did not reveal a full secret');

    async function copySuccess(secret) {
      await page.getByRole('button', { name: 'Copy API Key', exact: true }).click();
      await page.getByRole('status').filter({ hasText: 'API key copied to the clipboard' }).waitFor();
      check(await page.evaluate(() => navigator.clipboard.readText()) === secret, 'Actual clipboard content mismatch');
      await page.evaluate(() => navigator.clipboard.writeText(''));
    }
    async function copyFailure() {
      await page.evaluate(() => {
        window.savedClipboardWrite = navigator.clipboard.writeText.bind(navigator.clipboard);
        window.savedExecCommand = document.execCommand;
        navigator.clipboard.writeText = async () => { throw new Error('Acceptance permission denial'); };
        document.execCommand = () => false;
      });
      await page.getByRole('button', { name: 'Copy API Key', exact: true }).click();
      await page.getByText(/blocked by your browser/).waitFor();
      check(await page.getByText('API key copied to the clipboard.', { exact: true }).count() === 0, 'Failed clipboard write reported success');
      await page.evaluate(() => { navigator.clipboard.writeText = window.savedClipboardWrite; document.execCommand = window.savedExecCommand; });
    }
    await copyFailure();
    await copySuccess(created);
    await page.getByRole('button', { name: 'Done', exact: true }).click();
    check(await page.getByRole('textbox', { name: 'New API key', exact: true }).count() === 0, 'Create secret survived dismissal');
    await page.getByRole('button', { name: 'API key options' }).click();
    await page.getByText('Rotate Key', { exact: true }).click();
    const rotation = page.waitForResponse(r => r.url().endsWith('/rotate') && r.request().method() === 'PUT');
    await page.getByRole('button', { name: 'Rotate Key', exact: true }).click();
    check((await rotation).headers()['cache-control'] === 'no-store', 'Rotate response can be cached');
    const rotated = await page.getByRole('textbox', { name: 'New API key', exact: true }).inputValue();
    secrets.push(rotated);
    check(rotated !== created && rotated.length > 20, 'Rotation did not issue a distinct full secret');
    await copyFailure();
    await copySuccess(rotated);
    await page.getByRole('button', { name: 'Done', exact: true }).click();
    check((await call('/v1/users', { key: created })).status === 401, 'Old API key still accepted');
    check((await call('/v1/users', { key: rotated })).status === 200, 'New API key rejected');
    await page.reload();
    await page.getByRole('button', { name: 'New Key', exact: true }).waitFor();
    const storage = await page.evaluate(() => JSON.stringify({ local: { ...localStorage }, session: { ...sessionStorage } }));
    const list = JSON.stringify((await call(`${projectBase}/api-keys`, { token })).data);
    const html = await page.content();
    const log = fs.readFileSync(process.env.FOCUSED_BACKEND_LOG || '/tmp/superso-focused-server/backend.log', 'utf8');
    check(secrets.every(s => !storage.includes(s) && !list.includes(s) && !html.includes(s) && !log.includes(s)), 'Plaintext API secret leaked');
    console.log('PASS browser create/rotate full-secret clipboard; simulated denial; old/new enforcement; dismissal/reload/storage/list/log checks');

    await page.goto(`${ui}/dashboard/projects/${pid}/auth/settings`);
    const durationNames = ['Access token expiry in minutes', 'Refresh token lifetime in days', 'Session timeout in minutes'];
    for (const name of durationNames) await page.getByRole('spinbutton', { name, exact: true }).fill('0');
    const save = page.waitForResponse(r => r.url().endsWith('/auth/settings') && r.request().method() === 'PUT');
    await page.getByRole('button', { name: /Save Changes/i }).click();
    check((await save).status() === 200, 'Saving unlimited durations failed');
    await page.getByText('Settings saved.', { exact: true }).waitFor();
    await page.reload();
    for (const name of durationNames) {
      await page.getByRole('spinbutton', { name, exact: true }).waitFor();
      check(await page.getByRole('spinbutton', { name, exact: true }).inputValue() === '0', 'Zero duration did not persist after reload');
    }
    await page.getByRole('spinbutton', { name: durationNames[2], exact: true }).fill('-1');
    check(await page.getByRole('button', { name: /Save Changes/i }).isDisabled(), 'Negative duration can be saved');
    console.log('PASS browser all three zero duration save/reload and negative input rejection');

    const overviewPage = `${ui}/dashboard/projects/${pid}/database/overview`;
    const overviewPath = `${projectBase}/database/overview`;
    const overviewRoute = `**${overviewPath}`;
    const empty = await call(overviewPath, { token });
    check(empty.status === 200 && empty.data.collection_count === 0, 'New project overview is not empty');
    for (const list of [empty.data.top_collections, empty.data.daily_trend]) {
      check(Array.isArray(list) && list.length === 0, 'Empty overview lists must be JSON arrays');
    }
    check((await call(overviewPath)).status === 401, 'Anonymous overview request did not return 401');
    await page.goto(overviewPage);
    await page.getByText('No collections yet.', { exact: true }).waitFor();
    await page.reload();
    await page.getByText('No collections yet.', { exact: true }).waitFor();

    // Exercise older and malformed API responses without modifying the backend fixtures.
    let finishOverview;
    const delayedOverview = new Promise(resolve => { finishOverview = resolve; });
    await page.route(overviewRoute, async route => {
      await delayedOverview;
      await route.fulfill({ json: { success: true, data: { ...empty.data, top_collections: null, daily_trend: null } } });
    });
    await page.reload();
    try {
      await page.getByRole('status', { name: 'Loading database overview' }).waitFor();
    } finally {
      finishOverview();
    }
    await page.getByText('No collections yet.', { exact: true }).waitFor();
    await page.unroute(overviewRoute);
    for (const [status, json, message] of [
      [200, { success: true, data: { ...empty.data, daily_trend: [null] } }, 'The database overview returned invalid data.'],
      [500, { success: false, error: { message: 'failed to load overview' } }, 'failed to load overview'],
    ]) {
      await page.route(overviewRoute, route => route.fulfill({ status, json }));
      await page.reload();
      await page.getByRole('alert').filter({ hasText: message }).waitFor();
      await page.unroute(overviewRoute);
    }
    console.log('PASS real new-project overview and refresh, 401 protection, mocked loading, legacy null, malformed and failed responses');

    // Insert only disposable project rows, in the isolated database. Includes
    // >500 documents, nested/soft-deleted data, history and an untouched sibling.
    const coll = `disposable_${suffix}`;
    sql(`INSERT INTO db_collections(project_id,path,name) VALUES ('${pid}','${coll}','${coll}'),('${pid}','${coll}_sibling','${coll}_sibling'); INSERT INTO db_collections(project_id,path,name,parent_path) VALUES ('${pid}','${coll}/d1/children','children','${coll}'); INSERT INTO db_documents(project_id,collection,doc_id,path,data) SELECT '${pid}','${coll}','d'||g,'${coll}/d'||g,'{}'::jsonb FROM generate_series(1,601) g; INSERT INTO db_documents(project_id,collection,doc_id,path,data,is_deleted) VALUES ('${pid}','${coll}/d1/children','nested','${coll}/d1/children/nested','{}',true); UPDATE db_collections SET document_count=601 WHERE project_id='${pid}' AND path='${coll}';`);
    sql(`INSERT INTO db_document_history(project_id,document_id,document_path,version,operation,data) SELECT project_id,id,path,1,'create','{}' FROM db_documents WHERE project_id='${pid}' AND collection='${coll}';`);
    sql(`INSERT INTO db_usage_daily(project_id,date,reads) VALUES ('${pid}', (NOW() AT TIME ZONE 'UTC')::date, 2);`);
    await page.reload();
    await page.getByRole('heading', { name: 'Top Collections' }).waitFor();
    await page.getByRole('cell', { name: coll, exact: true }).waitFor();
    await page.getByRole('heading', { name: '30-Day Trend' }).waitFor();
    console.log('PASS populated Database Overview renders collections and usage trend');
    await page.goto(`${ui}/dashboard/projects/${pid}/database/data`);
    await page.getByRole('button').filter({ has: page.getByText(coll, { exact: true }) }).click();
    await page.getByText('d1', { exact: true }).first().click();
    await page.getByRole('button', { name: 'Delete collection', exact: true }).click();
    const confirm = page.getByRole('button', { name: 'Permanently delete collection', exact: true });
    check(await confirm.isDisabled(), 'Empty collection confirmation enabled deletion');
    await page.getByLabel(/Type the exact collection name/).fill(coll.toUpperCase());
    check(await confirm.isDisabled(), 'Inexact collection confirmation enabled deletion');
    await page.getByLabel(/Type the exact collection name/).fill(coll);
    const deletion = page.waitForResponse(r => r.request().method() === 'DELETE' && r.url().endsWith(`/collections/${coll}`));
    await confirm.click();
    check((await deletion).status() === 200, 'Confirmed collection deletion failed');
    await page.getByRole('dialog', { name: 'Delete collection', exact: true }).waitFor({ state: 'hidden' });
    check(await page.getByRole('button').filter({ has: page.getByText(coll, { exact: true }) }).count() === 0, 'Deleted collection remains in panel');
    check(await page.getByRole('button', { name: 'History', exact: true }).count() === 0, 'Stale selected document remains');
    check(sql(`SELECT count(*) FROM db_documents WHERE project_id='${pid}' AND (collection='${coll}' OR left(collection,length('${coll}')+1)='${coll}/')`) === '0', 'Descendant documents remain');
    check(sql(`SELECT count(*) FROM db_document_history WHERE project_id='${pid}'`) === '0', 'Document history remains');
    check(sql(`SELECT count(*) FROM db_collections WHERE project_id='${pid}' AND path='${coll}_sibling'`) === '1', 'Sibling collection was deleted');
    console.log('PASS browser exact-name confirmation; 602-document recursive purge; sibling preserved; UI panels cleared');
    await context.close();
  } finally {
    if (browser) await browser.close();
    // Delete only this run's disposable fixtures; no project lifecycle services.
    // The owning isolated runner drops the whole disposable database, including
    // protected audit history. Never bypass audit retention with admin deletion.
  }
}
main().catch(error => { console.error(`FAIL focused browser acceptance: ${error.message}`); process.exitCode = 1; });
