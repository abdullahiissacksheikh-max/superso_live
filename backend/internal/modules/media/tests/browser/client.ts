import { Superso, verifyMediaMembership } from '../../../../../../supersosdk/index.ts';
import { E2EECrypto, MediaFrameCipher } from '../../../../../../supersosdk/src/media/e2ee-crypto.ts';
let step = 1;
const decrypted = { audio: 0, video: 0 }, nativeFrames = { audio: 0, video: 0 };
class Receiver extends MediaFrameCipher {
    constructor(key: CryptoKey, private kind: 'audio' | 'video', private counts = decrypted) { super(key, 1); }
    async open(packet: Uint8Array) {
        const result = await super.open(packet);
        this.counts[this.kind]++;
        return result;
    }
}
const report = (n: number) => fetch('/done/' + n, { method: 'POST' });
window.onunhandledrejection = () => report(step);
setTimeout(() => report(step), 30000);
async function main() {
    const cfg = await fetch('/fixture', { method: 'POST' }).then(r => r.json());
    const client = (accessToken: string) => new Superso({ apiKey: cfg.key, baseUrl: location.origin + '/v1', accessToken });
    const a = client(cfg.alice), b = client(cfg.bob);
    step = 2;
    const ja = await a.media.sessions.join(cfg.session);
    const jb = await b.media.sessions.join(cfg.session);
    if (!a.media.participantTokens.tokenFor(cfg.session, ja.participant.id))
        throw Error();

    // Exercise both sides of the application SDK public key relay. This isolated
    // fixture knows each peer's public key independently and pins the exact pair.
    const left = await a.media.e2ee.generateAndAnnounce(cfg.session, 1);
    const right = await b.media.e2ee.generateAndAnnounce(cfg.session, 1);
    async function shared(sp: Superso, own: CryptoKey, remoteID: string, pin: string) {
        const keys = await sp.media.e2ee.listKeys(cfg.session);
        const peer = keys.find(row => row.session_id === cfg.session && row.participant_id === remoteID &&
            row.algorithm === 'p-256' && row.public_key === pin && row.epoch === 1);
        if (!peer) throw Error();
        const decode = (s: string) => Uint8Array.from(atob(s.replaceAll('-', '+').replaceAll('_', '/')), c => c.charCodeAt(0));
        const issuer = decode(cfg.issuer);
        const expected = { project: cfg.project, session: cfg.session, participant: remoteID, epoch: 1 };
        if (!await verifyMediaMembership(peer, issuer, expected) ||
            await verifyMediaMembership(peer, issuer, { ...expected, epoch: 2 }) ||
            await verifyMediaMembership(peer, issuer, { ...expected, project: cfg.session })) throw Error();
        const imported = await E2EECrypto.importRemotePublicKey(peer.public_key, peer.algorithm);
        return E2EECrypto.deriveSharedKey(own, imported);
    }
    const outbound = await shared(a, left._private, jb.participant.id, right.publicKeyBase64);
    const inbound = await shared(b, right._private, ja.participant.id, left.publicKeyBase64);

    // Simulate application distribution of one ephemeral sender key per track.
    // The two peers never share a CryptoKey object, even inside the fixture.
    async function pair(kind: 'audio' | 'video') {
        const raw = cfg[kind] ? Uint8Array.from(atob(cfg[kind]), c => c.charCodeAt(0)) :
            crypto.getRandomValues(new Uint8Array(32));
        const key = await crypto.subtle.importKey('raw', raw, 'AES-GCM', false, ['encrypt']);
        const wrapped = await E2EECrypto.encryptFrame(outbound, raw, 1);
        raw.fill(0);
        const restored = await E2EECrypto.decryptFrame(inbound, wrapped);
        const remote = await crypto.subtle.importKey('raw', restored, 'AES-GCM', false, ['decrypt']);
        restored.fill(0);
        return { send: new MediaFrameCipher(key, 1), receive: new Receiver(remote, kind) };
    }
    const keys = { audio: await pair('audio'), video: await pair('video') };
    let nativeID = '';
    const responses = new Map<string, Receiver>();
    if (cfg.audio) {
        const res = await fetch('/native', { method: 'POST',
            body: JSON.stringify({ sender: ja.participant.id, pin: left.publicKeyBase64 }) });
        if (!res.ok) throw Error();
        const {participant, pin} = await res.json();
        nativeID = participant;
        const peer = (await b.media.e2ee.listKeys(cfg.session)).find(row => row.participant_id === nativeID && row.public_key === pin);
        const issuer = Uint8Array.from(atob(cfg.issuer.replaceAll('-', '+').replaceAll('_', '/')), c => c.charCodeAt(0));
        if (!peer || !await verifyMediaMembership(peer,issuer,{project:cfg.project, session:cfg.session, participant:nativeID,epoch:1})) throw Error();
        for (const kind of ['audio','video'] as const) {
            const raw = Uint8Array.from(atob(cfg['back-'+kind]), c => c.charCodeAt(0));
            const key = await crypto.subtle.importKey('raw', raw, 'AES-GCM', false, ['decrypt']);
            raw.fill(0);
            responses.set(kind, new Receiver(key, kind, nativeFrames));
        }
    }
    function bind(peer: RTCRtpSender | RTCRtpReceiver, direction: 'send' | 'receive') {
        const kind = peer.track?.kind;
        if (kind !== 'audio' && kind !== 'video')
            throw Error();
        keys[kind][direction].attach(peer, direction).catch(() => report(8));
    }
    async function connect(sp: Superso, role: 'publisher' | 'subscriber') {
        const ws = sp.media.websocket;
        const pc = new RTCPeerConnection({ iceServers: [], encodedInsertableStreams: true });
        pc.ontrack = e => {
            const id = e.streams[0]?.id;
            if (nativeID && id === nativeID) {
                responses.get(e.track.kind)!.attach(e.receiver, "receive").catch(() => report(9));
            } else if (id === ja.participant.id) bind(e.receiver, "receive");
            else throw Error();
        };
        const pending: RTCIceCandidateInit[] = [];
        const flush = async () => { while (pending.length)
            await pc.addIceCandidate(pending.shift()); };
        pc.onicecandidate = ({ candidate: c }) => { if (c && c.address === '127.0.0.1')
            ws.sendIceCandidate(c.toJSON()); };
        ws.onIceCandidate(async (c) => {
            if (!/^candidate:\S+ \d+ udp \d+ (127\.0\.0\.1|::1) /i.test(c.candidate))
                return;
            if (pc.remoteDescription)
                await pc.addIceCandidate(c);
            else
                pending.push(c);
        });
        let queue = Promise.resolve();
        ws.onOffer(o => {
            queue = queue.then(async () => {
                await pc.setRemoteDescription({ type: 'offer', sdp: o.sdp });
                await flush();
                const answer = await pc.createAnswer();
                await pc.setLocalDescription(answer);
                ws.sendAnswer(answer.sdp!);
            });
        });
        ws.onAnswer(async (o) => { await pc.setRemoteDescription({ type: 'answer', sdp: o.sdp }); await flush(); });
        const ready = new Promise(res => ws.onReady(res));
        await ws.connect(cfg.session, { role });
        await ready;
        return { pc, ws };
    }
    step = 3;
    const sub = await connect(b, 'subscriber');
    step = 4;
    const pub = await connect(a, 'publisher');
    step = 5;
    const audio = new AudioContext();
    const tone = audio.createOscillator();
    const destination = audio.createMediaStreamDestination();
    tone.connect(destination);
    tone.start();
    await audio.resume();
    const canvas = document.createElement('canvas');
    const context = canvas.getContext('2d')!;
    setInterval(() => { context.fillStyle = Date.now() % 2 ? 'navy' : 'red'; context.fillRect(0, 0, 300, 150); }, 45);
    const stream = canvas.captureStream(20);
    stream.addTrack(destination.stream.getAudioTracks()[0]);
    for (const track of stream.getTracks()) {
        bind(pub.pc.addTrack(track, stream), "send");
        pub.ws.sendTrackInfo(track.id, track.kind === 'audio' ? 'microphone' : 'camera');
    }
    step = 6;
    const offer = await pub.pc.createOffer();
    await pub.pc.setLocalDescription(offer);
    pub.ws.sendOffer(offer.sdp!);
    step = 7;
    for (let i = 0; i < 100; i++) {
        const kinds = new Set();
        (await sub.pc.getStats()).forEach(r => { if (r.type === 'inbound-rtp' && r.packetsReceived > 5 && (r.kind !== 'video' || r.framesDecoded > 1))
            kinds.add(r.kind); });
        if (kinds.has('video') && kinds.has('audio') && decrypted.audio > 5 && decrypted.video > 5 && (!nativeID || (nativeFrames.audio >= 8 && nativeFrames.video >= 8))) {
            await report(0);
            return;
        }
        await new Promise(r => setTimeout(r, 160));
    }
    step = decrypted.audio < 6 ? 71 : decrypted.video < 6 ? 72 :
        nativeFrames.audio < 8 ? 73 : nativeFrames.video < 8 ? 74 : 75;
    throw Error();
}
main().catch(() => report(step));
