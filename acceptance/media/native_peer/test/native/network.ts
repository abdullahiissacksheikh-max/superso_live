import {MediaFrameCipher} from '../../../../../supersosdk/src/media/e2ee-crypto'
import {verifyMediaMembership} from '../../../../../supersosdk/src/media/e2ee'

const ensure = (ok: unknown) => { if (!ok) throw Error('probe') }
const decode = (v: string) => Uint8Array.from(atob(v.replace(/-/g,'+').replace(/_/g,'/')), c=>c.charCodeAt(0))
const id = (n: number) => n + '2345678-0123-4567-8123-456789abcdef'

async function transcode(video: boolean, bytes: Uint8Array) {
  // Decode the incoming sample and encode independent synthetic return media.
  const vp8 = {codec:'vp8',width:64,height:64,framerate:30,bitrate:256000}
  const opus = {codec:'opus',numberOfChannels:1,sampleRate:48000,bitrate:64000}
  let count = 0, failure = false
  const error = () => { failure = true }
  const decoder = new (video ? VideoDecoder : AudioDecoder)({error,output(frame) {
    if (frame instanceof VideoFrame ? video && frame.displayWidth === 64 && frame.displayHeight === 64 :
      !video && frame.sampleRate === 48000 && frame.numberOfFrames > 0) count++
    frame.close()
  }})
  if (decoder instanceof VideoDecoder) decoder.configure(vp8)
  else decoder.configure(opus)
  decoder.decode(new (video ? EncodedVideoChunk : EncodedAudioChunk)({type:'key',timestamp:0,data:bytes}))
  await decoder.flush()
  decoder.close()
  ensure(!failure && count === 1)
  const encoded: Uint8Array[] = []
  const encoder = new (video ? VideoEncoder : AudioEncoder)({error,output(chunk) {
    const dst = new Uint8Array(chunk.byteLength)
    chunk.copyTo(dst)
    encoded.push(dst)
  }})
  if (encoder instanceof VideoEncoder) {
    encoder.configure(vp8)
    const frame = new VideoFrame(new Uint8Array(6144).fill(98),
      {format:'I420',codedWidth:64,codedHeight:64,timestamp:0})
    encoder.encode(frame, {keyFrame:true})
    frame.close()
  } else {
    encoder.configure(opus)
    const pcm = Float32Array.from({length:960}, (_,i)=>Math.sin(i/12)*0.25)
    for (let i=0;i<3;i++) {
      const frame = new AudioData({format:'f32',sampleRate:48000,numberOfFrames:960,
        numberOfChannels:1,timestamp:i*20000,data:pcm})
      encoder.encode(frame)
      frame.close()
    }
  }
  await encoder.flush()
  encoder.close()
  ensure(!failure && encoded.length && encoded[0].length)
  return encoded[0]
}

async function refused(expected: string, task: ()=>Promise<unknown>) {
  try { await task() } catch (error) { ensure(error instanceof Error && error.message===expected); return }
  throw Error('unexpected acceptance')
}

export async function run(pin: string) {
  const issuer = decode(pin)
  const {subtle} = crypto
  let ws!: WebSocket
  let streams = new Map<string,MediaFrameCipher>()
  let prior: Uint8Array
  let messages!: ReadableStreamDefaultReader<unknown>
  const receive = async () => {
    const msg = await messages.read()
    ensure(!msg.done)
    return msg.value
  }
  const decrypt = async (kind: string, frame: Uint8Array) => {
    const lane = streams.get('device/'+kind)
    if (!lane) throw Error('revoked')
    return lane.open(frame)
  }
  for (let epoch=1;epoch<=3;epoch++) {
    if (epoch!==2) {
      ws = new WebSocket('ws://'+location.host+'/browser')
      ws.binaryType = 'arraybuffer'
      messages = new ReadableStream({start(c) {
        ws.onmessage = e=>c.enqueue(e.data)
        ws.onclose = ()=>c.close()
      }}).getReader()
      await new Promise((resolve,reject) => { ws.onopen=resolve; ws.onerror=reject })
    }
    const pair = await subtle.generateKey({name:'X25519'},false,['deriveBits'])
    if (!('publicKey' in pair)) throw Error('keypair required')
    ws.send(await subtle.exportKey('spki',pair.publicKey))
    const row = JSON.parse(await receive() as string)
    ensure(row.algorithm==='x25519' && await verifyMediaMembership(row,issuer,
      {project:id(1),session:id(2),participant:id(3),epoch}))
    const key = await subtle.importKey('spki',decode(row.public_key),'X25519',false,[])
    const secret = await subtle.deriveBits({name:'X25519',public:key},pair.privateKey,256)
    const base = await subtle.importKey('raw',secret,'HKDF',false,['deriveKey'])
    for (const direction of ['device','browser']) for (const kind of ['audio','video']) {
      const name = direction+'/'+kind
      const info = new TextEncoder().encode('superso-codec-test/'+epoch+'/'+name)
      const fresh = await subtle.deriveKey({name:'HKDF',salt:new Uint8Array(32),info,hash:'SHA-256'},
        base,{name:'AES-GCM',length:256},false,['encrypt','decrypt'])
      if (epoch===2) streams.get(name)!.rotate(fresh,epoch)
      else streams.set(name,new MediaFrameCipher(fresh,epoch))
    }
    if (epoch>1) await refused('Stale media epoch',()=>decrypt('video',prior))
    for (const kind of ['audio','video']) {
      const packet = new Uint8Array(await receive() as ArrayBuffer)
      const clear = await decrypt(kind,packet)
      const encoded = await transcode(kind==='video',clear)
      ws.send(await streams.get('browser/'+kind)!.seal(encoded))
      prior = packet
    }
    ws.send('decoded')
    const next = await receive()
    if (epoch===1) ensure(next==='rotate')
    else if (epoch===2) {
      ensure(next==='revoked')
      streams.clear()
      await refused('revoked',()=>decrypt('video',prior))
      const closed = new Promise(resolve=>ws.addEventListener('close',e=>resolve(e.code),{once:true}))
      ws.send('closed')
      ensure(await closed===4003 && (await messages.read()).done)
    } else {
      ensure(next==='complete')
      streams.clear()
      ws.send('done')
      ws.close()
    }
  }
  return 3
}
