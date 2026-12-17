// Loopback-only consumer. No SDK headers are copied to signed deliveries.
import {readFileSync} from 'node:fs';
import {Superso} from './dist/index.js';
import assert from 'node:assert/strict';

const input = JSON.parse(readFileSync(0, 'utf8'));
for (const base of [input.storage, input.media]) assert.match(base, /^http:\/\/127\.0\.0\.1:\d+$/);
const client = (base) => new Superso({baseUrl: base + '/v1', apiKey: input.key});
const token = await client(input.storage).storage.file.createToken(input.file, {expiresIn:120, maxDownloads:1});
const link = new URL(token.data.signed_url);
assert.equal(link.origin, input.storage);
assert.equal(link.pathname, '/v1/storage/files/download');
assert.equal(link.searchParams.get('token'), token.data.token);
const request = (url) => fetch(url,{redirect:'error',credentials:'omit'});
const signed = await request(link);
assert.equal(signed.status, 200);
assert.equal(await signed.text(), 'parity-fixture');
assert.equal((await request(link)).status, 404);
const stream = new URL(client(input.media).media.sessions.playbackUrl(input.lease));
assert.equal(stream.origin, input.media);
assert.equal(stream.pathname, '/v1/media/leases/' + input.lease + '/stream');
const playlist = await request(stream);
assert.equal(playlist.status,200);
const segments = (await playlist.text()).split(/\r?\n/).filter(s=>s && !s.startsWith('#'));
assert.ok(segments.length >= 2);
for (const path of segments) {
  assert.match(path,/^segments\/[0-9a-f-]{36}$/);
  const response = await request(new URL(path, stream));
  assert.equal(response.status, 200);
  assert.equal(new Uint8Array(await response.arrayBuffer())[0],0x47);
}
console.log('PASS protocol-client js');
