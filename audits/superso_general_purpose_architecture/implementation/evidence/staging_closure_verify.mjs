// Closure Staging check (2026-12-08): notification user scoping (H1), would-deny
// counters, capabilities, F7 realtime ownership filtering, ARCH-14 token
// contexts, and the 0.7.0 SDK notification methods (local build).
// Usage (repo root): node <this> http://localhost:8081 <result.json>
// Reads STAGING_DEVELOPER_* from local/.env.accounts (never printed). Creates
// a disposable project; no email/SMS/payment provider is called.
import fs from 'node:fs';
import path from 'node:path';
import { pathToFileURL } from 'node:url';
const [origin, out] = process.argv.slice(2);
if (!/^http:\/\/(localhost|127\.0\.0\.1):8081$/.test(origin || '')) throw new Error('Staging origin only');
// SDK_NPM=1: use the published package installed next to this script (fresh external project).
const { Superso } = process.env.SDK_NPM === '1' ? await import('supersosdk') : await import(pathToFileURL(path.resolve('supersosdk/dist/index.js')).href);
const env = Object.fromEntries(fs.readFileSync(process.env.SUPERSO_ACCOUNTS || 'local/.env.accounts', 'utf8').split('\n').filter(l => /^[A-Z_]+=/.test(l)).map(l => [l.slice(0, l.indexOf('=')), l.slice(l.indexOf('=') + 1)]));
const results = []; const ok = (n, p, d = '') => { results.push({ name: n, pass: !!p, detail: d }); console.log(`${p ? 'PASS' : 'FAIL'}  ${n}${d ? '  — ' + d : ''}`); };
const raw = async (m, url, { body, headers = {}, ct = 'application/json' } = {}) => {
  const r = await fetch(origin + url, { method: m, headers: { ...(body !== undefined ? { 'Content-Type': ct } : {}), ...headers }, body: body === undefined ? undefined : (typeof body === 'string' ? body : JSON.stringify(body)) });
  return { status: r.status, h: r.headers, j: await r.json().catch(() => ({})) };
};
const owner = (m, p, b, jwt) => raw(m, '/api/v1' + p, { body: b ?? undefined, headers: jwt ? { Authorization: 'Bearer ' + jwt } : {} });
const aud = (c) => [].concat(c.aud ?? []);
const claims = (t) => { try { return JSON.parse(Buffer.from(t.split('.')[1], 'base64url').toString()); } catch { return {}; } };

const l = await owner('POST', '/admin/login', { email: env.STAGING_DEVELOPER_EMAIL, password: env.STAGING_DEVELOPER_PASSWORD });
const jwt = l.j?.data?.access_token || l.j?.data?.token;
ok('ARCH-14: dashboard token has aud superso:dashboard, typ access', aud(claims(jwt)).includes('superso:dashboard') && claims(jwt).typ === 'access', `${claims(jwt).aud}/${claims(jwt).typ}`);
const mkProject = async (name) => {
  const pid = (await owner('POST', '/projects/', { name: name + ' ' + Date.now(), description: 'disposable', environment: 'development', region: 'africa', timezone: 'UTC', color: 'blue' }, jwt)).j?.data?.id;
  const key = (await owner('POST', `/projects/${pid}/api-keys/`, { name: 'closure', permissions: ['read', 'write', 'delete'], allowed_domains: [], allowed_ips: [], expires_in: '30d' }, jwt)).j?.data?.plain_key;
  return { pid, key };
};
const P = await mkProject('Closure verify');
ok('disposable project + key', !!P.pid && !!P.key);
const BASE = origin + '/v1';
const mkUser = async (tag) => {
  const s = new Superso({ baseUrl: BASE, apiKey: P.key });
  const email = `closure-${tag}-${Date.now()}@example.test`;
  await s.auth.register({ email, password: 'Correct-Horse-9x!', full_name: tag });
  const lg = await s.auth.login({ email, password: 'Correct-Horse-9x!' });
  s.setAccessToken(lg?.data?.access_token);
  return { s, tok: lg?.data?.access_token, refresh: lg?.data?.refresh_token, id: claims(lg?.data?.access_token).user_id || claims(lg?.data?.access_token).sub };
};
const A = await mkUser('alice'), B = await mkUser('bob');
ok('register + login (two users)', !!A.tok && !!B.tok);
const ca = claims(A.tok);
ok('ARCH-14: end-user token has aud superso:project:<id>, typ access', aud(ca).includes(`superso:project:${P.pid}`) && ca.typ === 'access', `${ca.aud}/${ca.typ}`);
const H = (tok) => ({ 'X-API-Key': P.key, ...(tok ? { Authorization: 'Bearer ' + tok } : {}) });

// ARCH-14 cross-context.
ok('ARCH-14: end-user token refused on the dashboard API', (await owner('GET', '/projects/', null, A.tok)).status === 401);
ok('ARCH-14: dashboard token refused as an end-user token', (await raw('GET', '/v1/auth/me', { headers: H(jwt) })).status === 401);
ok('ARCH-14: refresh token refused as an access token', (await raw('GET', '/v1/auth/me', { headers: H(A.refresh) })).status === 401);
const rf = await raw('POST', '/v1/auth/refresh', { body: { refresh_token: A.refresh }, headers: { 'X-API-Key': P.key } });
ok('ARCH-14: refresh issues a new-format access token', rf.status === 200 && claims(rf.j?.data?.access_token).typ === 'access', String(rf.status));
// Refresh rotates the session: continue with the new access token.
const oldTok = A.tok;
A.tok = rf.j?.data?.access_token; A.s.setAccessToken(A.tok);
ok('rotated (pre-refresh) access token no longer accepted', (await raw('GET', '/v1/auth/me', { headers: H(oldTok) })).status === 401);

// H1 / user scoping.
const reg = await raw('POST', '/v1/notifications/devices', { body: { device_token: 'closure-a-' + Date.now(), platform: 'web' }, headers: H(A.tok) });
ok('device registered to the token user', reg.status === 201 && reg.j?.data?.user_id === ca.user_id, `${reg.status} owner-match=${reg.j?.data?.user_id === ca.user_id}`);
const cross = await raw('POST', '/v1/notifications/devices', { body: { user_id: claims(B.tok).user_id, device_token: 'x-' + Date.now(), platform: 'web' }, headers: H(A.tok) });
ok('another user_id refused (403 FORBIDDEN_USER)', cross.status === 403 && cross.j?.error?.code === 'FORBIDDEN_USER', String(cross.status));
const form = await raw('POST', '/v1/notifications/devices', { body: 'UserID=' + claims(B.tok).user_id + '&device_token=f&platform=web', ct: 'application/x-www-form-urlencoded', headers: H(A.tok) });
ok('form body refused (415)', form.status === 415, String(form.status));
const del = await raw('DELETE', `/v1/notifications/devices/${reg.j?.data?.id}`, { headers: H(B.tok) });
ok("bob cannot deactivate alice's device (404)", del.status === 404, String(del.status));
const all = await raw('GET', '/v1/notifications/preferences/all', { headers: H(A.tok) });
ok('project-wide preferences need a trusted key (403)', all.status === 403 && all.j?.error?.code === 'TRUSTED_KEY_REQUIRED', String(all.status));
ok('key-only device list refused in an enforced project (401)', (await raw('GET', `/v1/notifications/devices?user_id=${ca.user_id}`, { headers: H() })).status === 401);

// 0.7.0 SDK methods (local build).
const tryCall = async (n, f, accept = () => true) => { try { const v = await f(); ok(n, accept(v), 'ok'); } catch (e) { ok(n, false, `${e.name} ${e.status ?? ''} ${e.backendCode ?? ''}`); } };
await tryCall('0.7.0 preferences.languages()', () => A.s.notification.preferences.languages());
await tryCall('0.7.0 preferences.categories() without user id (token user)', () => A.s.notification.preferences.categories());
await tryCall('0.7.0 channels.list()', () => A.s.notification.channels.list());
await tryCall('0.7.0 preferences.get() without user id', () => A.s.notification.preferences.get());
await tryCall('0.7.0 devices.list() without user id', () => A.s.notification.devices.list());

// Report-only project: counter + owner endpoints.
const R = await mkProject('Closure report-only');
await owner('PUT', `/projects/${R.pid}/security/modes/notifications`, { mode: 'report_only' }, jwt);
const ro = await raw('GET', '/v1/notifications/devices?user_id=someone', { headers: { 'X-API-Key': R.key } });
ok('report-only key-only call continues with would-deny header', ro.status === 200 && (ro.h.get('x-superso-policy') || '').includes('notifications.user_data'), `${ro.status} ${ro.h.get('x-superso-policy')}`);
const wd = await owner('GET', `/projects/${R.pid}/security/would-deny?days=7`, null, jwt);
ok('would-deny count recorded and readable by the owner', wd.status === 200 && (wd.j?.data?.policies || []).some(p => p.policy === 'notifications.user_data' && p.count >= 1), JSON.stringify(wd.j?.data?.policies));
ok('would-deny refused for another developer token-less', (await owner('GET', `/projects/${R.pid}/security/would-deny`, null, A.tok)).status === 401);
const cap = await owner('GET', `/projects/${P.pid}/security/capabilities`, null, jwt);
ok('capabilities endpoint (boolean only)', cap.status === 200 && typeof cap.j?.data?.trusted_proxies_configured === 'boolean', JSON.stringify(cap.j?.data));

// F7 realtime ownership filtering.
await owner('PUT', `/projects/${P.pid}/database/rules`, { collection: 'notes', rules: { read: 'owner', write: 'owner' } }, jwt);
await owner('POST', `/projects/${P.pid}/database/rules/deploy`, { collection: 'notes' }, jwt);
const wsOpen = (tok) => new Promise((resolve, reject) => {
  const ws = new WebSocket(`${origin.replace(/^http/, 'ws')}/v1/realtime?api_key=${encodeURIComponent(P.key)}${tok ? '&token=' + encodeURIComponent(tok) : ''}`);
  const msgs = []; ws.onmessage = (m) => { try { msgs.push(JSON.parse(m.data)); } catch { } };
  ws.onopen = () => resolve({ ws, msgs }); ws.onerror = (e) => reject(new Error('ws error'));
});
const sleep = (ms) => new Promise(r => setTimeout(r, ms));
const subscribe = async (c) => { await sleep(300); c.ws.send(JSON.stringify({ type: 'subscribe', channel: 'database:notes', id: 's1' })); for (let i = 0; i < 30; i++) { await sleep(100); const m = c.msgs.find(x => x.type === 'subscribed' || (x.type === 'error' && x.id === 's1') || x.code === 'ACCESS_DENIED'); if (m) return m; } return {}; };
const wa = await wsOpen(A.tok), wn = await wsOpen(null);
let sa = await subscribe(wa); if (sa.type !== 'subscribed') { await sleep(500); wa.msgs.length = 0; sa = await subscribe(wa); }
ok('F7: signed-in user subscribes to an owner-ruled collection', sa.type === 'subscribed', JSON.stringify(sa));
let sn = await subscribe(wn); if (sn.type === 'subscribed') { await sleep(500); }
ok('F7: anonymous subscriber refused', sn.type !== 'subscribed', JSON.stringify(sn));
await A.s.database.documents.create('notes', { t: 'mine' }, 'f7-a');
await B.s.database.documents.create('notes', { t: 'bobs' }, 'f7-b');
await sleep(2500);
const evDocs = wa.msgs.filter(m => m.type === 'event').map(m => m.data?.doc_id ?? m.data?.data?.doc_id);
ok('F7: alice receives her document event and not bob\'s', evDocs.includes('f7-a') && !evDocs.includes('f7-b'), JSON.stringify(evDocs));
wa.ws.close(); wn.ws.close();

const failed = results.filter(r => !r.pass).length;
fs.writeFileSync(out, JSON.stringify({ at: new Date().toISOString(), target: 'local Staging', sdk: process.env.SDK_NPM === '1' ? 'supersosdk@0.7.0 (npm, fresh project)' : 'supersosdk 0.7.0 (local build, unpublished)', passed: results.length - failed, total: results.length, results }, null, 2));
console.log(`\n${results.length - failed}/${results.length} passed`); process.exit(failed ? 1 : 0);
