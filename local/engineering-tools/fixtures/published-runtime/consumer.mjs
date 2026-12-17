import { Superso } from 'supersosdk';
import { readFileSync } from 'node:fs';

const fixture = JSON.parse(readFileSync(0, 'utf8'));
const makeClient = () => new Superso({
  baseUrl: process.env.SUPERSO_BASE_URL,
  apiKey: process.env.SUPERSO_API_KEY,
});
const owner = makeClient();
const other = makeClient();
const guest = makeClient();
const passed = [];
function check(name, result) {
  if (!result) throw new Error(name);
  passed.push(name);
}
async function denied(action, allowedStatuses) {
  try { await action(); } catch (error) { return allowedStatuses.includes(error.status); }
  return false;
}
try {
  check('owner-login', (await owner.auth.login(fixture.owner)).success);
  const doc = (await owner.database.documents.get(fixture.collection, fixture.id)).data;
  check('document-read', doc.doc_id === fixture.id && doc.data.body === 'after');
  const page = (await owner.database.collection(fixture.collection).where('title', '==', 'stable_value').get()).data;
  check('query', page.items.some(item => item.doc_id === fixture.id));
  check('owner-policy', (await owner.auth.users.list()).success);
  check('other-login', (await other.auth.login(fixture.other)).success);
  check('other-policy-denial', await denied(() => other.auth.users.list(), [403]));
  check('guest-document-denial', await denied(() => guest.database.documents.get(fixture.collection, fixture.id), [401, 403]));
  process.stdout.write(JSON.stringify(passed));
} catch {
  process.exitCode = 1;
} finally {
  for (const client of [owner, other, guest]) {
    client.media.disconnectRealtime();
    client.storage.disconnectRealtime();
    client.realtime.disconnect();
  }
}
