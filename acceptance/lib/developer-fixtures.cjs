// Only for disposable acceptance servers provisioned by the web setup.
// Public registration is intentionally unavailable; fixtures use Super Admin.
exports.createDeveloperFixture = async function createDeveloperFixture(base, profile) {
  const email = process.env.SUPERSO_TEST_OWNER_EMAIL;
  const password = process.env.SUPERSO_TEST_OWNER_PASSWORD;
  if (!email || !password) throw new Error('Acceptance owner credentials must be provisioned by the isolated runner');
  const login = await fetch(`${base}/api/v1/admin/login`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ email, password }) });
  const auth = await login.json();
  if (login.status !== 200 || typeof auth.data?.token !== 'string') throw new Error('Disposable fixture owner login failed');
  const created = await fetch(`${base}/api/v1/admin/developers`, { method: 'POST', headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${auth.data.token}` }, body: JSON.stringify(profile) });
  if (created.status !== 201) throw new Error('Authorized disposable developer creation failed');
};
