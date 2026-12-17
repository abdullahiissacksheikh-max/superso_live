import { test } from 'node:test';
import assert from 'node:assert/strict';
import { queueCsv } from '../../src/pages/projects/notification/queueCsv.ts';

test('queue export preserves visible fields, quotes cells and omits private columns', () => {
  const csv = queueCsv([{ id: '1', channel: 'email', source: 'a,"b"', provider: ' =x',
    status: 'pending', attempts: 2, created_at: 'today', recipient_ref: 'private', payload: 'sensitive' }]);
  assert.equal(csv, 'id,channel,source,provider,status,attempts,created_at\r\n"1","email","a,""b""","\' =x","pending","2","today"\r\n');
});
