// Offline only. The independently delivered digest binds both the target build
// and the separate operator's projection. Never accept pins from the evidence.
import {createHash} from 'node:crypto'
import {readFileSync} from 'node:fs'
import {pathToFileURL} from 'node:url'
import {verifyMeasuredExecution} from './acceptance.mjs'

const hash = input => createHash('sha256').update(input).digest('hex')
const check = ok => { if (!ok) throw new Error('unverified stage receipt') }

export async function verifyStage(revision,pin,projection,packet) {
  check(/^[0-9a-f]{40}$/.test(revision) && hash(projection)===pin)
  const {expected,challenge,execution,artifactSHA256,attempts,revision:approved}=JSON.parse(projection)
  const {deployment,receipt,observation}=JSON.parse(packet)
  check(expected.stage==='staging' && approved===revision && execution===receipt.execution &&
    artifactSHA256===deployment.artifactSHA256 && Number.isSafeInteger(attempts) &&
    attempts>0 && attempts===receipt.attempts && typeof challenge==='string' && /^[0-9a-f]{64}$/.test(challenge))
  const result=await verifyMeasuredExecution({expected,deployment,receipt,observation})
  check(result.observedStop && result.logsComplete &&
    receipt.output.digest===hash(['superso.fixture.v1',challenge,...receipt.output.ids].join('|')))
  return {revision,stage:'staging',packetSHA256:hash(packet),projectionSHA256:pin,
    signedStop:true,challengeMatched:true,sdkReportsCompleteLogs:true}
}

if (process.argv[1] && pathToFileURL(process.argv[1]).href===import.meta.url) {
  try {
    const [revision,pin,projection,packet]=process.argv.slice(2)
    check(process.argv.length===6)
    console.log(JSON.stringify(await verifyStage(revision,pin,readFileSync(projection),readFileSync(packet))))
  } catch {
    console.error('Staging receipt rejected. Reconcile independent records before proceeding.')
    process.exitCode=1
  }
}
