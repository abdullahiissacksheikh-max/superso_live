import assert from 'node:assert/strict';
import { test } from 'node:test';
import api from '../../src/services/api';
import { functionsWorkspaceService as functions } from '../../src/services/functions.service';

test('Functions detail reads preserve owner routes, scope, and cancellation', async () => {
  const original = api.defaults.adapter;
  const calls: [string | undefined, string | undefined, unknown, unknown][] = [];
  const { signal } = new AbortController();
  api.defaults.adapter = async config => {
    calls.push([config.method, config.url, config.signal, config.headers.get('Idempotency-Key')]);
    return { status: 200, statusText: 'OK', config, headers: {}, data: { success: true, data: { id: 'detail' } } };
  };
  try {
    const results = await Promise.all([
      functions.source('project/1', 'function/1', 'source/1', signal),
      functions.configuration('project/1', 'function/1', 'config/1', signal),
      functions.trigger('project/1', 'function/1', 'trigger/1', signal),
      functions.secret('project/1', 'secret/1', signal),
    ]);
    assert.deepEqual(results.map(result => result.id), Array(4).fill('detail'));
    const base = '/projects/project%2F1/functions';
    assert.deepEqual(calls, [
      [ 'get', base + '/function%2F1/sources/source%2F1', signal, undefined ],
      [ 'get', base + '/function%2F1/configurations/config%2F1', signal, undefined ],
      [ 'get', base + '/function%2F1/triggers/trigger%2F1', signal, undefined ],
      [ 'get', base + '/secrets/secret%2F1', signal, undefined ],
    ]);
    api.defaults.adapter = async config => ({
      status: 200, statusText: 'OK', config, headers: {},
      data: { success: false, error: { message: 'Access denied' } },
    });
    await assert.rejects(functions.secret('project/1', 'secret/1'), /Access denied/);
  } finally {
    api.defaults.adapter = original;
  }
});
