// End-to-end smoke of the built JS SDK against a local stage, in a temporary
// project with no delivery integrations (nothing is emailed or texted).
// Usage: node local/smoke-auth.mjs development|staging
import { readFileSync } from 'node:fs';
import { randomUUID } from 'node:crypto';
import { Superso } from '../supersosdk/dist/index.js';

const stage = process.argv[2];
const ports = { development: [8080, 5173], staging: [8081, 5174] }[stage];
if (!ports) throw new Error('stage must be development or staging');
const [api, web] = ports;
const env = Object.fromEntries(readFileSync('local/.env.accounts', 'utf8').split('\n')
  .filter(l => l.includes('=') && !l.startsWith('#')).map(l => [l.slice(0, l.indexOf('=')), l.slice(l.indexOf('=') + 1)]));
const S = stage.toUpperCase();
let failures = 0;
const check = (label, ok, extra = '') => { console.log(`${ok ? 'PASS' : 'FAIL'} ${stage} ${label} ${extra}`); if (!ok) failures++; };
const dash = `http://localhost:${api}/api/v1`;
let cookie = '';
const call = async (method, path, body) => {
  const r = await fetch(dash + path, { method, headers: { 'Content-Type': 'application/json', Origin: `http://localhost:${web}`, Cookie: cookie }, body: body && JSON.stringify(body) });
  const set = r.headers.getSetCookie?.()[0]; if (set) cookie = set.split(';')[0];
  return { status: r.status, body: await r.json().catch(() => ({})) };
};
const status = async fn => { try { await fn(); return 200; } catch (e) { return e.status ?? e.statusCode ?? String(e.name); } };

await call('POST', '/admin/login', { email: env[`${S}_DEVELOPER_EMAIL`], password: env[`${S}_DEVELOPER_PASSWORD`] });
const created = await call('POST', '/projects/', { name: `zz-smoke-${Date.now()}`, description: 'temporary verification record', environment: 'development', region: 'africa', timezone: 'UTC', color: 'gray' });
const projectId = created.body.data?.id;
check('temporary project created', created.status === 201);
try {
  const k = await call('POST', `/projects/${projectId}/api-keys/`, { name: 'smoke', permissions: ['read', 'write'], expires_in: 'never', allowed_domains: [], allowed_ips: [] });
  const plain = k.body.data?.plain_key ?? '';
  check('new key uses superso_dev_ prefix', k.status === 201 && plain.startsWith('superso_dev_'), `status ${k.status}`);
  const sdk = new Superso({ baseUrl: `http://localhost:${api}/v1`, apiKey: plain });
  const other = new Superso({ baseUrl: `http://localhost:${api === 8080 ? 8081 : 8080}/v1`, apiKey: plain });
  const email = `smoke-${randomUUID()}@example.test`, password = `Sm0ke!${randomUUID()}`;
  check('SDK register', await status(() => sdk.auth.register({ email, password, full_name: 'Smoke User' })) === 200);
  let login; check('SDK login', await status(async () => { login = await sdk.auth.login({ email, password }); }) === 200);
  if (login?.data?.access_token) sdk.setAccessToken(login.data.access_token);
  check('SDK me', await status(() => sdk.auth.me()) === 200);
  check('SDK refresh', await status(() => sdk.auth.refresh(login?.data?.refresh_token)) === 200);
  check('wrong password rejected', await status(() => sdk.auth.login({ email, password: 'wrong-Passw0rd!' })) !== 200);
  check('key refused by the other stage', await status(() => other.auth.login({ email, password })) !== 200);
  const off = await call('PUT', `/projects/${projectId}/auth/providers/email`, { is_enabled: false, confirm_lockout: true, allow_registration: true, allow_login: true, min_password_length: 8, password_policy: 'standard', require_email_verification: false, allow_password_reset: true });
  check('email provider disabled by owner', off.status === 200, `status ${off.status}`);
  const denied = await status(() => sdk.auth.login({ email, password }));
  check('disabled provider rejects SDK login', denied === 403, `got ${denied}`);
  const bare = await fetch(`http://localhost:${api}/v1/auth/google`);
  check('OAuth navigation without a started flow is refused', bare.status === 400, `status ${bare.status}`);
  const start = await fetch(`http://localhost:${api}/v1/auth/google/start`, { method: 'POST', headers: { 'x-api-key': plain, 'Content-Type': 'application/json' }, body: JSON.stringify({ redirect_uri: 'com.example.smoke://cb', code_challenge: 'a'.repeat(43) }) });
  check('OAuth start refused without a configured provider', start.status === 403, `status ${start.status}`);
} finally {
  const del = await call('DELETE', `/projects/${projectId}`);
  check('temporary project removed', del.status === 200);
  await call('POST', '/admin/logout');
}
console.log(`FAILURES ${failures}`);
process.exit(failures ? 1 : 0);
