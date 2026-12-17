import { build } from '../../../../../frontend/node_modules/vite/dist/node/index.js'
import { resolve } from 'node:path'
import { pathToFileURL, fileURLToPath } from 'node:url'

const { chromium } = await import(pathToFileURL(resolve(process.env.PLAYWRIGHT_CORE, 'index.mjs')))
const [port, issuer] = process.argv.slice(2)
if (!/^\d{4,5}$/.test(port) || !/^[\w-]{43}$/.test(issuer)) throw Error()
const origin = 'http://127.0.0.1:' + port
const bundle = await build({configFile:false,envDir:false,publicDir:false,logLevel:'silent',
  build:{write:false,lib:{entry:fileURLToPath(new URL('network.ts',import.meta.url)),formats:['iife'],name:'CodecPeer'}}})
const chrome = await chromium.launch({channel:'chrome',args:['--use-mock-keychain','--disable-background-networking',
  '--disable-component-update','--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1']})
let stage = 0
try {
  const page = await chrome.newPage({serviceWorkers:'block'})
  await page.route('**/*', route => route.request().url() === origin + '/' ?
    route.continue() : route.abort())
  await page.goto(origin)
  stage = 1
  await page.addScriptTag({content:(Array.isArray(bundle) ? bundle[0] : bundle).output[0].code})
  stage = 2
  const proof = await page.evaluate(pin => window.CodecPeer.run(pin), issuer)
  if (proof !== 3) throw Error()
  console.log('PASS browser WebCodecs Opus VP8, stale and revoked rejection, fresh reconnect')
} catch {
  console.error('Browser failed',stage)
  process.exitCode = 1
} finally {
  await chrome.close()
}
