import { Superso, SupersoError } from 'supersosdk';

async function login(client, credentials) {
  const result = await client.auth.login({
    email: credentials.email, password: credentials.password,
    options: { sendLoginAlertSMS: false, sendLoginAlertEmail: false },
  });
  if (!result.success || !result.data?.user?.id || !client.getAccessToken()) {
    throw new Error('Sign-in did not establish a user session.');
  }
  return result.data.user.id;
}

async function requireDenied(action, acceptedStatuses) {
  try {
    await action();
  } catch (error) {
    if (error instanceof SupersoError && acceptedStatuses.includes(error.status)) return;
    throw error;
  }
  throw new Error('The server allowed a prohibited operation.');
}

async function checkNote(documents, path, id, expectedText) {
  const { success, data } = await documents.get(path, id);
  if (!success || data?.doc_id !== id || data.data?.text !== expectedText) {
    throw new Error('The owner read did not return the expected note.');
  }
}

export async function verifyRuntime(baseUrl, apiKey, ownerLogin, otherLogin, path) {
  const config = { baseUrl, apiKey };
  const owner = new Superso(config);
  const other = new Superso(config);
  const guest = new Superso(config);

  const ownerId = await login(owner, ownerLogin);
  const otherId = await login(other, otherLogin);
  if (ownerId === otherId) throw new Error('Verification requires two distinct users.');

  const notes = owner.database.documents;
  const created = await notes.create(path, { text: 'First draft' });
  const id = created.data?.doc_id;
  if (!created.success || typeof id !== 'string' || !id) throw new Error('Note creation failed.');
  await checkNote(notes, path, id, 'First draft');
  await notes.update(path, id, { text: 'Revised draft' });
  await checkNote(notes, path, id, 'Revised draft');

  await requireDenied(() => other.database.documents.get(path, id), [403]);
  await requireDenied(() => other.database.documents.update(path, id, { text: 'Other user edit' }), [403]);
  await requireDenied(() => guest.database.documents.get(path, id), [401, 403]);
  await requireDenied(() => notes.list(path), [403]);
  await checkNote(notes, path, id, 'Revised draft');
  return true;
}
