// Offline operator test. Requires the pinned local Go toolchain and Node.
import assert from 'node:assert/strict';
import {execFileSync} from 'node:child_process';
import {verifyMeasuredExecution} from './acceptance.mjs';

const packet=execFileSync('../local/go.sh', ['run','./internal/modules/functions/hostobservation/testdata/roundtrip.go'], {
  cwd:new URL('../../backend/',import.meta.url),
  env:{...process.env,GOPROXY:'off'},timeout:120000,maxBuffer:65536
});
const evidence=JSON.parse(packet);
const verified=await verifyMeasuredExecution(evidence);
assert.equal(verified.observedStop,true);
assert.equal(verified.logsComplete,false);
assert.equal(verified.attempt,evidence.expected.attempt);
const original=evidence.observation.Stop;
evidence.observation.Stop=Object.fromEntries(Object.entries(original).reverse());
await assert.rejects(verifyMeasuredExecution(evidence));
console.log('Synthetic signed Go observation verified in Node, reordered record rejected.');
