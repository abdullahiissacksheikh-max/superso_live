// Fresh external project using only the published supersosdk@0.6.0 against local Staging.
import fs from 'node:fs';
import { Superso, ConfigurationError, PolicyDeniedError, TrustedKeyRequiredError, PermissionError, AuthorizationErrorCodes } from 'supersosdk';
const ACC = process.argv[2], ORIGIN = 'http://localhost:8081';
const env = Object.fromEntries(fs.readFileSync(ACC, 'utf8').split('\n').filter(l => /^[A-Z_]+=/.test(l)).map(l => [l.slice(0, l.indexOf('=')), l.slice(l.indexOf('=') + 1)]));
const res = []; const ok = (n, p, d = '') => { res.push({ n, p, d }); console.log(`${p ? 'PASS' : 'FAIL'}  ${n}${d ? '  — ' + d : ''}`); };
const owner = async (m, p, b, jwt) => { const r = await fetch(ORIGIN + '/api/v1' + p, { method: m, headers: { 'Content-Type': 'application/json', ...(jwt ? { Authorization: 'Bearer ' + jwt } : {}) }, body: b ? JSON.stringify(b) : undefined }); return { status: r.status, j: await r.json().catch(() => ({})) }; };
const jwtResp = (await owner('POST', '/admin/login', { email: env.STAGING_DEVELOPER_EMAIL, password: env.STAGING_DEVELOPER_PASSWORD })).j?.data; const jwt = jwtResp?.access_token || jwtResp?.token;
const pid = (await owner('POST', '/projects/', { name: 'External 0.6.0 ' + Date.now(), description: 'disposable', environment: 'development', region: 'africa', timezone: 'UTC', color: 'blue' }, jwt)).j?.data?.id;
const apiKey = (await owner('POST', `/projects/${pid}/api-keys/`, { name: 'ext', permissions: ['read', 'write', 'delete'], allowed_domains: [], allowed_ips: [], expires_in: '30d' }, jwt)).j?.data?.plain_key;
ok('disposable project + key', !!pid && !!apiKey);
await owner('PUT', `/projects/${pid}/database/rules`, { collection: 'notes', rules: { read: 'owner', write: 'owner' } }, jwt);
await owner('POST', `/projects/${pid}/database/rules/deploy`, { collection: 'notes' }, jwt);
try { new Superso({ baseUrl: ORIGIN, apiKey }); ok('unversioned base rejected', false); } catch (e) { ok('unversioned base rejected (ConfigurationError)', e instanceof ConfigurationError); }
const BASE = ORIGIN + '/v1';
const mk = async (tag) => { const s = new Superso({ baseUrl: BASE, apiKey }); const email = `ext-${tag}-${Date.now()}@example.test`; await s.auth.register({ email, password: 'Correct-Horse-9x!', full_name: tag }); const l = await s.auth.login({ email, password: 'Correct-Horse-9x!' }); s.setAccessToken(l?.data?.access_token); return s; };
const alice = await mk('alice'), bob = await mk('bob');
ok('register + login through the SDK', !!alice && !!bob);
await alice.database.documents.create('notes', { t: 'a' }, 'a1');
await bob.database.documents.create('notes', { t: 'b' }, 'b1');
const list = await alice.database.documents.list('notes');
const ids = (list?.data?.items || []).map(d => d.docId ?? d.doc_id ?? d.id);
ok('owner rule: alice lists only her note', ids.includes('a1') && !ids.includes('b1'), JSON.stringify(ids));
try { await alice.database.documents.get('notes', 'b1'); ok('alice reads bob note denied', false); } catch (e) { ok('alice reads bob note denied (403 ACCESS_DENIED)', e.status === 403 && e.backendCode === 'ACCESS_DENIED', `${e.name} ${e.backendCode}`); }
try { await alice.auth.users.create({ email: `x-${Date.now()}@example.test` }); ok('users.create without policy denied', false); } catch (e) { ok('users.create without policy → PolicyDeniedError(users.create)', e instanceof PolicyDeniedError && e.policy === 'users.create', `${e.name} ${e.policy}`); }
try { await alice.payment.hpp.refund({ transactionId: 't1', amount: 1 }); ok('refund with public key denied', false); } catch (e) { ok('refund with public key → TrustedKeyRequiredError', e instanceof TrustedKeyRequiredError, e.name); }
try { await alice.notification.send({ channel: 'inapp', recipient_id: 'x', body: 'b' }); ok('send by app user denied', false); } catch (e) { ok('notification send (new project enforced) → POLICY_DENIED', e.backendCode === AuthorizationErrorCodes.POLICY_DENIED, `${e.name} ${e.backendCode}`); }
const dev = await alice.auth.devices.list().catch(e => e);
ok('auth.devices.list works for a signed-in user', !(dev instanceof Error), dev instanceof Error ? dev.message : 'ok');
const failed = res.filter(r => !r.p).length;
fs.writeFileSync(process.argv[3], JSON.stringify({ at: new Date().toISOString(), sdk: 'supersosdk@0.6.0 (npm)', target: 'local Staging', results: res }, null, 2));
console.log(`\n${res.length - failed}/${res.length} passed`); process.exit(failed ? 1 : 0);
