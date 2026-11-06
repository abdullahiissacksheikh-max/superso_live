// Real disposable acceptance only. Never writes secrets to output, screenshots or traces.
const { chromium } = require(`${process.env.UI_TOOLS}/playwright`);
const crypto = require('node:crypto');
const fs = require('node:fs');
const { execFileSync } = require('node:child_process');
const { createDeveloperFixture } = require('../lib/developer-fixtures.cjs');
const base = 'http://localhost:18082';
const ui = 'http://localhost:5176';
function check(value, message) { if (!value) throw new Error(message); }
function sql(query) {
  const env = { ...process.env };
  for (const name of ['PGSERVICE', 'PGSERVICEFILE', 'PGHOSTADDR']) delete env[name];
  return execFileSync('psql', ['-h', '/tmp', '-p', '5432', '-d', process.env.API_COPY_DB, '-Atqc', query], { encoding: 'utf8', env }).trim();
}
async function call(path, { method = 'GET', token, key, body } = {}) {
  const response = await fetch(base + path, { method, headers: {
    'Content-Type': 'application/json', ...(token ? { Authorization: `Bearer ${token}` } : {}), ...(key ? { 'X-API-Key': key } : {}),
  }, ...(body === undefined ? {} : { body: JSON.stringify(body) }) });
  const json = await response.json();
  return { status: response.status, data: json.data, json, headers: response.headers };
}
async function newAdmin(tag) {
  const suffix = crypto.randomBytes(6).toString('hex');
  const password = crypto.randomBytes(20).toString('hex');
  const email = `copy_${tag}_${suffix}@example.test`;
  await createDeveloperFixture(base, { full_name: 'Disposable Copy Acceptance', username: `copy_${suffix}`, email, phone: '+254700000001', password, confirm_password: password });
  const login = await call('/api/v1/admin/login', { method: 'POST', body: { email, password } });
  check(login.status === 200, 'Disposable admin login failed');
  return { token: login.data.token, email, password };
}
async function newProject(token, name) {
  const project = await call('/api/v1/projects', { method: 'POST', token, body: { name, environment: 'development', region: 'africa', color: 'green', timezone: 'Africa/Nairobi' } });
  check(project.status === 201, 'Disposable project creation failed');
  return project.data.id;
}
async function main() {
  check(process.env.API_COPY_DISPOSABLE_ACCEPTANCE === '1' && /^superso_copy_acceptance_\d+_\d+$/.test(process.env.API_COPY_DB || ''), 'Disposable acceptance opt-in required');
  const owner = await newAdmin('owner');
  const token = owner.token;
  const outsider = (await newAdmin('outsider')).token;
  const pid = await newProject(token, 'Disposable Repeat Copy');
  const otherPid = await newProject(token, 'Disposable Other Project');
  const outsiderPid = await newProject(outsider, 'Disposable Outsider Project');
  const projectBase = `/api/v1/projects/${pid}`;
  const secrets = [];
  const browsersLogs = [];
  const browser = await chromium.launch({ channel: 'chrome', headless: true });
  try {
    const context = await browser.newContext({ permissions: ['clipboard-read', 'clipboard-write'], viewport: { width: 1440, height: 1000 } });
    check((await context.request.post(`${base}/api/v1/admin/login`, { data: { email: owner.email, password: owner.password } })).status() === 200, 'Browser fixture login failed');
    const page = await context.newPage();
    page.on('console', msg => browsersLogs.push(msg.text()));
    page.on('pageerror', error => browsersLogs.push(error.message));
    await page.goto(`${ui}/dashboard/projects/${pid}/api-keys`);
    await page.getByRole('button', { name: 'New Key', exact: true }).click();
    await page.getByPlaceholder('e.g. Mobile App Key').fill('Disposable Repeat Copy Key');
    await page.getByRole('button', { name: 'write', exact: true }).click();
    const creation = page.waitForResponse(r => r.url().endsWith(`/projects/${pid}/api-keys`) && r.request().method() === 'POST');
    await page.getByRole('button', { name: 'Create Key', exact: true }).click();
    const response = await creation;
    check(response.status() === 201 && response.headers()['cache-control'] === 'no-store', 'Creation failed or response cacheable');
    const createdJSON = await response.json();
    const id = createdJSON.data.api_key.id;
    const created = await page.getByRole('textbox', { name: 'New API key', exact: true }).inputValue();
    secrets.push(created);
    check(created.length > 20 && created === createdJSON.data.plain_key, 'Creation did not reveal complete secret');
    async function clipboardEquals(secret) {
      check(await page.evaluate(() => navigator.clipboard.readText()) === secret, 'Actual clipboard mismatch');
    }
    async function menuCopy() {
      await page.getByRole('button', { name: 'API key options' }).click();
      await page.getByRole('button', { name: 'Copy API Key', exact: true }).click();
    }
    async function success(secret) {
      await page.getByRole('status').filter({ hasText: 'API key copied to the clipboard' }).waitFor();
      await clipboardEquals(secret);
    }
    await page.getByRole('button', { name: 'Copy API Key', exact: true }).click();
    await success(created);
    await page.getByRole('button', { name: 'Done', exact: true }).click();
    const copyPath = `${projectBase}/api-keys/${id}/copy`;
    const hash = crypto.createHash('sha256').update(created).digest('hex');
    check(sql(`SELECT key_hash FROM api_keys WHERE id='${id}'`) === hash, 'Authentication hash is not original secret SHA256');
    check((await call('/v1/users', { key: created })).status === 200, 'Original key authentication failed');
    for (let i = 0; i < 2; i++) {
      await page.reload();
      await page.getByRole('button', { name: 'New Key', exact: true }).waitFor();
      await page.evaluate(() => navigator.clipboard.writeText('copy acceptance sentinel'));
      const pending = page.waitForResponse(r => r.url().endsWith(`/api-keys/${id}/copy`));
      await menuCopy();
      const copied = await pending;
      check(copied.status() === 200 && copied.headers()['cache-control'] === 'no-store', 'Repeat copy failed or cacheable');
      await success(created);
      check(sql(`SELECT key_hash FROM api_keys WHERE id='${id}'`) === hash, 'Copy changed authentication hash');
    }
    console.log('PASS real Chrome creation initial full-key copy; reload + repeat menu copy exact same key twice; no rotation/hash change; authentication');

    await page.evaluate(() => {
      window.originalClipboardWrite = navigator.clipboard.writeText.bind(navigator.clipboard);
      window.originalExecCommand = document.execCommand;
      navigator.clipboard.writeText = async () => { throw new DOMException('Acceptance denied', 'NotAllowedError'); };
      document.execCommand = () => false;
    });
    await menuCopy();
    await page.getByRole('alert').waitFor();
    check(await page.getByText('API key copied to the clipboard.', { exact: true }).count() === 0, 'Denied clipboard write reported success');
    await page.evaluate(() => { navigator.clipboard.writeText = window.originalClipboardWrite; document.execCommand = window.originalExecCommand; });
    console.log('PASS real Chrome clipboard rejection reports failure without false success');

    for (const [tag, path, options, expected] of [
      ['anonymous', copyPath, {}, 401],
      ['other owner', copyPath, { token: outsider }, 404],
      ['same owner wrong project', `/api/v1/projects/${otherPid}/api-keys/${id}/copy`, { token }, 404],
      ['other owner own project/key mismatch', `/api/v1/projects/${outsiderPid}/api-keys/${id}/copy`, { token: outsider }, 404],
      ['API key instead of admin', copyPath, { key: created }, 401],
    ]) {
      const denied = await call(path, { method: 'POST', ...options });
      check(denied.status === expected, `${tag} unexpected authorization result`);
      check(!JSON.stringify(denied.json).includes(created), `${tag} received secret`);
    }
    check((await call(copyPath, { token })).status === 405 || (await call(copyPath, { token })).status === 404, 'GET unexpectedly retrieves secret');
    console.log('PASS anonymous/API-key-only unauthorized; cross owner/project/key access denied; GET cannot retrieve');

    const rotation = await call(`${projectBase}/api-keys/${id}/rotate`, { method: 'PUT', token });
    check(rotation.status === 200 && rotation.headers.get('cache-control') === 'no-store', 'Rotation failed or cacheable');
    const rotated = rotation.data.plain_key;
    secrets.push(rotated);
    check(rotated !== created && rotated.length > 20, 'Rotation did not issue distinct full secret');
    check((await call('/v1/users', { key: created })).status === 401, 'Old key authentication accepted after rotation');
    check((await call('/v1/users', { key: rotated })).status === 200, 'Rotated key authentication rejected');
    await page.reload();
    await page.getByRole('button', { name: 'New Key', exact: true }).waitFor();
    await menuCopy();
    await success(rotated);
    check((await call(copyPath, { method: 'POST', token })).data.plain_key === rotated, 'Backend repeat copy differs after rotation');
    console.log('PASS rotation old-key rejection/new-key authentication and repeat menu/backend copy exact rotated secret');

    const dump = execFileSync('pg_dump', ['-h', '/tmp', '-p', '5432', '-d', process.env.API_COPY_DB, '--data-only', '--table=api_keys'], { encoding: 'utf8' });
    check(secrets.every(s => !dump.includes(s)), 'Database contains original plaintext secret');
    // Discover the encrypted field only to construct a hash-only legacy fixture.
    const encryptedColumn = sql("SELECT column_name FROM information_schema.columns WHERE table_schema='public' AND table_name='api_keys' AND (column_name LIKE '%cipher%' OR column_name LIKE '%encrypted%')");
    check(/^[a-z_]+$/.test(encryptedColumn), 'Encrypted storage field absent or ambiguous');
    const cipher = sql(`SELECT ${encryptedColumn} FROM api_keys WHERE id='${id}'`);
    check(cipher.length > 32 && !secrets.some(s => cipher.includes(s)), 'Encrypted storage missing or plaintext');
    const listResponse = await call(`${projectBase}/api-keys`, { token });
    const detailResponse = await call(`${projectBase}/api-keys/${id}`, { token });
    check(listResponse.status === 200 && detailResponse.status === 200, 'Metadata list/detail failed');
    const list = JSON.stringify(listResponse.json);
    const detail = JSON.stringify(detailResponse.json);
    check(!list.includes(cipher) && !detail.includes(cipher), 'Encrypted storage leaked via metadata API');
    sql(`UPDATE api_keys SET ${encryptedColumn}=NULL WHERE id='${id}'`);
    const legacy = await call(copyPath, { method: 'POST', token });
    check(legacy.status === 409 && /[Rr]otat/.test(JSON.stringify(legacy.json)), 'Legacy hash-only key did not request one-time rotation');
    check((await call('/v1/users', { key: rotated })).status === 200, 'Legacy key no longer authenticates');
    await page.reload();
    await page.getByRole('button', { name: 'New Key', exact: true }).waitFor();
    await page.evaluate(() => navigator.clipboard.writeText('legacy clipboard sentinel'));
    await menuCopy();
    await page.getByRole('alert').filter({ hasText: /[Rr]otat/ }).waitFor();
    await clipboardEquals('legacy clipboard sentinel');
    check(sql(`SELECT key_hash FROM api_keys WHERE id='${id}'`) === crypto.createHash('sha256').update(rotated).digest('hex'), 'Legacy copy rotated key');
    const legacyRotation = await call(`${projectBase}/api-keys/${id}/rotate`, { method: 'PUT', token });
    check(legacyRotation.status === 200, 'Legacy one-time rotation failed');
    secrets.push(legacyRotation.data.plain_key);
    check((await call(copyPath, { method: 'POST', token })).data.plain_key === legacyRotation.data.plain_key, 'Legacy rotation did not enable repeat copy');
    console.log('PASS ciphertext persisted/plaintext absent; list/detail omit ciphertext; legacy key preserved/authenticates/clipboard untouched; explicit one-time rotation enables copy');

    await page.reload();
    await page.getByRole('button', { name: 'New Key', exact: true }).waitFor();
    const storage = await page.evaluate(() => JSON.stringify({ local: { ...localStorage }, session: { ...sessionStorage } }));
    const html = await page.content();
    const log = fs.readFileSync(process.env.API_COPY_BACKEND_LOG, 'utf8');
    check(secrets.every(s => !storage.includes(s) && !list.includes(s) && !detail.includes(s) && !html.includes(s) && !log.includes(s) && !browsersLogs.some(l => l.includes(s))), 'Plaintext secret leaked to browser storage/list/detail/DOM/log');
    await page.evaluate(() => navigator.clipboard.writeText(''));
    console.log('PASS plaintext absent from browser storage, ordinary metadata, post-copy DOM, browser console and backend logs; clipboard cleared');
    await context.close();
  } finally { await browser.close(); }
}
main().catch(error => { console.error(`FAIL independent repeatable API-key acceptance: ${error.message}`); process.exitCode = 1; });
