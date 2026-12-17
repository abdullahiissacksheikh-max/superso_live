import {createHash} from 'node:crypto'
import {execFileSync} from 'node:child_process'
import assert from 'node:assert/strict'
import {verifyStage} from './check-staging.mjs'

const hash=x=>createHash('sha256').update(x).digest('hex')
const {expected,receipt,deployment,observation}=JSON.parse(execFileSync('../local/go.sh',
  ['run','./internal/modules/functions/hostobservation/testdata/roundtrip.go'],
  {cwd:new URL('../../backend/',import.meta.url),env:{TMPDIR:'/tmp',HOME:process.env.HOME,PATH:process.env.PATH,GOPROXY:'off'}}))
const revision='f'.repeat(40),challenge='0'.repeat(64)
const projection=JSON.stringify({expected,challenge,execution:receipt.execution,
  artifactSHA256:deployment.artifactSHA256,attempts:1,revision})
receipt.attempts=1
receipt.logsIncomplete=false
receipt.output.digest=hash(['superso.fixture.v1',challenge,...receipt.output.ids].join('|'))
const packet=JSON.stringify({receipt,deployment,observation})
const pin=hash(projection)
const verify=(p=packet,r=revision,d=pin)=>verifyStage(r,d,projection,p)
assert.equal((await verify()).signedStop,true)
await assert.rejects(verify(packet,'a'.repeat(40)))
await assert.rejects(verify(packet,revision,'a'.repeat(64)))
for(const change of [
  p=>p.receipt.attempts++,p=>p.receipt.logsIncomplete=true,p=>delete p.receipt.logsIncomplete,
  p=>p.receipt.output.digest='a'.repeat(64),p=>p.deployment.declaredStage='development',
  p=>p.observation.Stop.Measurements.DurationMS++,p=>p.observation.Signature='',
]){
  const p=JSON.parse(packet)
  change(p)
  await assert.rejects(verify(JSON.stringify(p)))
}
console.log('Synthetic staging check passed. Nine mismatches refused.')
