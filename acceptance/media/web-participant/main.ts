// Acceptance-test participant for the Superso Media Engine.
//
// Uses ONLY the public supersosdk API (imported from this repository's source
// via the `supersosdk` alias in vite.config.mjs) plus the browser's real
// WebRTC stack and real camera / microphone / screen capture. Every action is
// logged with a timestamp and can be exported as evidence for the checklist.

import {
  cameraServerState, hostMuteServerState, MediaStateControl, microphoneServerState, parseRemoteStreamId,
  ScreenShareLifecycle, SerialTask, Superso,
} from 'supersosdk';
import type { IceServerConfig, MediaParticipant, WebSocketModule } from 'supersosdk';

// ── tiny DOM helpers ─────────────────────────────────────────────────────────
const $ = <T extends HTMLElement = HTMLElement>(id: string) => document.getElementById(id) as T;
const val = (id: string) => $<HTMLInputElement>(id).value.trim();
const logEl = $('log');
const evidence: { at: string; kind: string; message: string; data?: unknown }[] = [];
function log(kind: string, message: string, data?: unknown): void {
  const at = new Date().toISOString();
  evidence.push({ at, kind, message, data });
  logEl.textContent = `${at.slice(11, 23)}  [${kind}] ${message}${data === undefined ? '' : ' ' + JSON.stringify(data)}\n` + logEl.textContent;
}
function fail(context: string, err: unknown): void {
  const e = err as { code?: string; message?: string; status?: number };
  log('ERROR', `${context}: ${e?.code ?? ''} ${e?.message ?? String(err)}`.trim(), e?.status ? { status: e.status } : undefined);
}
function setStatus(id: string, text: string): void {
  $(id).textContent = text;
}

// ── state ────────────────────────────────────────────────────────────────────
let sp: Superso | null = null;
let me: { userId: string; name: string } | null = null;
let sessionId = '';
let participantId = '';
let iceServers: IceServerConfig[] = [];
let pub: WebSocketModule | null = null;
let sub: WebSocketModule | null = null;
let pubPc: RTCPeerConnection | null = null;
let subPc: RTCPeerConnection | null = null;
let localStream: MediaStream | null = null;
let rosterTimer: number | undefined;
let unsubscribeEvents: (() => void) | null = null;
const names = new Map<string, string>(); // participant id → display name

function client(): Superso {
  if (!sp) throw new Error('Sign in first.');
  return sp;
}
function needSession(): string {
  if (!sessionId) throw new Error('Join or create a session first.');
  return sessionId;
}
function rtcConfig(): RTCConfiguration {
  return { iceServers: iceServers.map((s) => ({ urls: s.urls, username: s.username, credential: s.credential })) };
}

// ── 1. identity ──────────────────────────────────────────────────────────────
function newClient(): Superso {
  return new Superso({ baseUrl: val('baseUrl'), apiKey: val('apiKey') });
}
async function signIn(register: boolean): Promise<void> {
  try {
    const c = newClient();
    const body = { email: val('email'), password: val('password') };
    const res = register ? await c.auth.register({ ...body, name: val('name') || undefined }) : await c.auth.login(body);
    sp = c;
    const user = res.data.user;
    me = { userId: user.id, name: user.full_name || user.username || user.email || user.id };
    setStatus('whoami', `Signed in as ${me.name} (user ${me.userId})`);
    log('auth', register ? 'registered + signed in' : 'signed in', { user_id: user.id });
  } catch (err) {
    fail(register ? 'register' : 'login', err);
  }
}
$('btnRegister').onclick = () => void signIn(true);
$('btnLogin').onclick = () => void signIn(false);

// ── 2. session lifecycle ─────────────────────────────────────────────────────
$('btnCreate').onclick = async () => {
  try {
    const c = client();
    const created = await c.media.sessions.create({ title: val('title') || 'Acceptance session', waiting_room: $<HTMLInputElement>('waitingRoom').checked });
    const started = await c.media.sessions.start(created.id);
    $<HTMLInputElement>('sessionId').value = started.id;
    log('session', 'created + started', { id: started.id, status: started.status, waiting_room: started.waiting_room });
    showShareLink(started.id);
  } catch (err) {
    fail('create session', err);
  }
};

function showShareLink(id: string): void {
  const url = new URL(window.location.href);
  url.search = '';
  url.searchParams.set('session', id);
  url.searchParams.set('api', val('baseUrl'));
  $('shareLink').textContent = url.toString();
}

$('btnJoin').onclick = () => void join();
async function join(): Promise<void> {
  try {
    const c = client();
    if (sessionId) teardownMedia(); // switching sessions or rejoining: close the old connections first
    sessionId = val('sessionId');
    const res = await c.media.sessions.join(needSession());
    participantId = res.participant.id;
    iceServers = res.ice_servers ?? [];
    showShareLink(sessionId);
    log('session', `joined as participant ${participantId}`, { admission: res.admission, display_name: res.participant.display_name, is_host: res.participant.is_host });
    setStatus('sessionStatus', `participant ${participantId} — ${res.admission}`);
    subscribeEvents();
    startRoster();
    if (res.admission === 'waiting' && res.waiting_entry) {
      log('waiting', 'in the waiting room — the host must admit you');
      await waitForAdmission(res.waiting_entry.id);
    }
    await openSubscriber();
  } catch (err) {
    fail('join', err);
  }
}

async function waitForAdmission(entryId: string): Promise<void> {
  for (;;) {
    await new Promise((r) => setTimeout(r, 1500));
    const entry = await client().media.waitingRoom.status(needSession(), entryId);
    if (entry.status === 'admitted') {
      log('waiting', 'admitted by the host');
      setStatus('sessionStatus', `participant ${participantId} — admitted`);
      return;
    }
    if (entry.status !== 'waiting') {
      log('waiting', `not admitted: ${entry.status}`);
      throw new Error(`waiting room entry ${entry.status}`);
    }
  }
}

$('btnLeave').onclick = async () => {
  try {
    teardownMedia();
    if (sessionId && participantId) await client().media.participants.leave(sessionId, participantId);
    log('session', 'left the session (POST …/leave)');
    setStatus('sessionStatus', 'left — press Join to rejoin');
  } catch (err) {
    fail('leave', err);
  }
};

$('btnEnd').onclick = async () => {
  try {
    const s = await client().media.sessions.end(needSession());
    log('session', 'ended', { status: s.status, ended_reason: s.ended_reason });
    teardownMedia();
  } catch (err) {
    fail('end session', err);
  }
};

// ── 3. publishing ────────────────────────────────────────────────────────────
function attachSignaling(conn: WebSocketModule, role: 'publisher' | 'subscriber'): void {
  conn.onTerminated((p) => {
    log('signal', `${role} connection terminated: ${p.code}`, p.code === 'MEDIA_SUPERSEDED' ? 'another tab/device of this user took over' : undefined);
    if (role === 'publisher') stopLocalPublishing();
  });
  conn.onDisconnect((p) => log('signal', `${role} disconnect frame: ${p.code}`, p.reason));
  conn.onReconnecting((i) => log('signal', `${role} reconnecting (attempt ${i.attempt})`));
  conn.onReconnected(() => {
    log('signal', `${role} reconnected — renegotiating a fresh PeerConnection`);
    if (role === 'publisher') rebuildPublisher().catch((err) => fail('publisher renegotiation after reconnect', err));
    else void rebuildSubscriber();
  });
  conn.onError((e) => log('signal', `${role} error: ${e.message}`));
}

function wireIce(pc: RTCPeerConnection, conn: WebSocketModule): () => Promise<void> {
  const pending: RTCIceCandidateInit[] = [];
  pc.onicecandidate = (e) => {
    if (e.candidate) conn.sendIceCandidate({ candidate: e.candidate.candidate, sdpMid: e.candidate.sdpMid, sdpMLineIndex: e.candidate.sdpMLineIndex });
  };
  conn.onIceCandidate((c) => {
    const init: RTCIceCandidateInit = { candidate: c.candidate, sdpMid: c.sdpMid ?? undefined, sdpMLineIndex: c.sdpMLineIndex ?? undefined };
    if (!pc.remoteDescription) pending.push(init);
    else void pc.addIceCandidate(init).catch((err) => fail('addIceCandidate', err));
  });
  return async () => {
    while (pending.length) await pc.addIceCandidate(pending.shift()!).catch((err) => fail('addIceCandidate', err));
  };
}

// Publisher renegotiations run one at a time. The returned promise rejects on
// failure, so every caller handles its own error. The queue continues after a
// failure: `negotiating` only orders the next run; it does not hide the error.
// A run waiting for an answer is aborted when the publisher connection closes,
// fails or is terminated, so no caller (e.g. a pending screen share) can hang.
let negotiating: Promise<void> = Promise.resolve();
let abortNegotiation: ((e: Error) => void) | null = null;
function negotiate(): Promise<void> {
  const run = negotiating.then(async () => {
    if (!pubPc || !pub) return;
    const pc = pubPc;
    const conn = pub;
    const answered = new Promise<void>((resolve, reject) => {
      const done = () => {
        offAnswer();
        offError();
        abortNegotiation = null;
      };
      const offAnswer = conn.onAnswer((a) => {
        done();
        pc.setRemoteDescription({ type: 'answer', sdp: a.sdp })
          .then(() => flushPub?.())
          .then(() => resolve(), reject);
      });
      // The SFU answers a refused offer with an SDP_ERROR frame instead of an
      // answer: end this negotiation with that error rather than waiting.
      const offError = conn.onError((e) => {
        if (e.code !== 'SDP_ERROR') return;
        done();
        reject(e);
      });
      abortNegotiation = (e) => {
        done();
        reject(e);
      };
    });
    const offer = await pc.createOffer();
    await pc.setLocalDescription(offer);
    conn.sendOffer(offer.sdp ?? '');
    await answered;
  });
  negotiating = run.then(
    () => undefined,
    () => undefined, // ordering only — `run` carries the error to the caller
  );
  return run;
}
let flushPub: (() => Promise<void>) | null = null;

$('btnPublish').onclick = async () => {
  try {
    const c = client();
    if (!localStream) {
      localStream = await navigator.mediaDevices.getUserMedia({ audio: true, video: true });
      makeControls();
      $<HTMLVideoElement>('localVideo').srcObject = localStream;
      log('media', 'camera + microphone captured', localStream.getTracks().map((t) => `${t.kind}:${t.label}`));
    }
    pub = await c.media.publishers.join(needSession());
    attachSignaling(pub, 'publisher');
    await rebuildPublisher();
  } catch (err) {
    fail('publish', err);
  }
};

async function rebuildPublisher(): Promise<void> {
  if (!pub || !localStream) return;
  pubPc?.close();
  const pc = new RTCPeerConnection(rtcConfig());
  pubPc = pc;
  flushPub = wireIce(pc, pub);
  pc.onconnectionstatechange = () => {
    log('webrtc', `publisher PeerConnection ${pc.connectionState}`);
    if (pc === pubPc && (pc.connectionState === 'failed' || pc.connectionState === 'closed')) {
      abortPublisherWork(`publisher PeerConnection ${pc.connectionState}`);
    }
  };
  for (const t of localStream.getTracks()) {
    pub.sendTrackInfo(t.id, t.kind === 'audio' ? 'microphone' : 'camera'); // BEFORE the offer
    pc.addTrack(t, localStream);
  }
  const scr = screen?.active;
  if (scr) {
    const t = scr.stream.getVideoTracks()[0];
    pub.sendTrackInfo(t.id, 'screen');
    scr.sender = pc.addTrack(t, scr.stream);
    scr.pc = pc;
  }
  await negotiate();
  setStatus('mediaStatus', 'publishing');
}

function stopLocalPublishing(): void {
  abortPublisherWork('publisher connection closed');
  screen?.dispose(); // the capture cannot outlive its publisher
  screen = null;
  $('btnScreen').textContent = 'Start screen share';
  pubPc?.close();
  pubPc = null;
  setStatus('mediaStatus', 'not publishing');
}

/** End any operation waiting on the publisher (answer, screen-share confirmation). */
function abortPublisherWork(reason: string): void {
  abortNegotiation?.(new Error(reason));
  screen?.abort(reason);
}

// ── media-state controls ─────────────────────────────────────────────────────
// Every control that changes authoritative media state uses the SDK's
// MediaStateControl (supersosdk src/media/controls.ts): one operation in flight, the last click wins, pending
// shown until the server confirms, revert plus error on failure, stale reads
// ignored. Mic and camera are confirmed by the PATCH …/media-state response.
// Screen share is confirmed by the server-reported `screen_share_active`,
// which the SFU sets when it starts or ends the screen track. The host's
// per-participant mute is confirmed by the moderation response.
let micCtl: MediaStateControl | null = null;
let camCtl: MediaStateControl | null = null;
let screen: ScreenShareLifecycle<Screen> | null = null;
let mine: MediaParticipant | null = null; // my last authoritative row

/** Server-imposed microphone restriction: host mute, force mute or revoked permission. */
/** Server state per control: the SDK's mappers (host mute / force mute / revoked permission block the microphone). */
const micState = microphoneServerState;
const camState = cameraServerState;

function micBlockReason(): string {
  if (!mine) return 'restricted';
  if (mine.force_muted) return 'force-muted by host';
  if (mine.is_muted) return 'muted by host';
  if (!mine.microphone_permission) return 'microphone permission revoked';
  return 'restricted';
}

function makeControls(): void {
  micCtl?.dispose();
  camCtl?.dispose();
  micCtl = new MediaStateControl({
    initial: true,
    applyLocal: (on) => localStream?.getAudioTracks().forEach((t) => (t.enabled = on)),
    send: async (v) => {
      const p = await client().media.participants.updateMediaState(needSession(), participantId, { microphone_enabled: v });
      mine = p;
      log('media', `server confirmed microphone_enabled=${p.microphone_enabled}`, { requested: v, is_muted: p.is_muted, force_muted: p.force_muted });
      return micState(p);
    },
    onChange: (s) => {
      const label = s.desired ? 'Mute microphone' : 'Unmute microphone';
      const note = s.blocked && !s.pending ? ` (${micBlockReason()})` : '';
      $('btnMic').textContent = `${label}${s.pending ? ' (saving…)' : note}`;
    },
    onError: (err, attempted) => fail(`microphone ${attempted ? 'unmute' : 'mute'} (reverted to server state)`, err),
  });
  camCtl = new MediaStateControl({
    initial: true,
    applyLocal: (on) => localStream?.getVideoTracks().forEach((t) => (t.enabled = on)),
    send: async (v) => {
      const p = await client().media.participants.updateMediaState(needSession(), participantId, { camera_enabled: v });
      mine = p;
      log('media', `server confirmed camera_enabled=${p.camera_enabled}`, { requested: v });
      return camState(p);
    },
    onChange: (s) => {
      const label = s.desired ? 'Turn camera off' : 'Turn camera on';
      const note = s.blocked && !s.pending ? ' (camera permission revoked)' : '';
      $('btnCam').textContent = `${label}${s.pending ? ' (saving…)' : note}`;
    },
    onError: (err, attempted) => fail(`camera ${attempted ? 'on' : 'off'} (reverted to server state)`, err),
  });
}

$('btnMic').onclick = () => {
  if (!micCtl) return log('media', 'start camera + microphone first');
  log('media', `microphone click → ${micCtl.snapshot().desired ? 'mute' : 'unmute'}`);
  void micCtl.toggle();
};

$('btnCam').onclick = () => {
  if (!camCtl) return log('media', 'start camera + microphone first');
  log('media', `camera click → ${camCtl.snapshot().desired ? 'off' : 'on'}`);
  void camCtl.toggle();
};


// Screen share: the SDK's ScreenShareLifecycle owns the lifecycle. This is
// only the browser glue: getDisplayMedia, track `ended` (the browser's own
// "Stop sharing" bar), addTrack/removeTrack on the publisher, renegotiation.
interface Screen {
  stream: MediaStream;
  sender: RTCRtpSender | null;
  pc: RTCPeerConnection | null;
}

function makeScreenShare(): ScreenShareLifecycle<Screen> {
  return new ScreenShareLifecycle<Screen>({
    capture: async () => ({ stream: await navigator.mediaDevices.getDisplayMedia({ video: true }), sender: null, pc: null }),
    onEnded: (c, cb) => {
      const t = c.stream.getVideoTracks()[0];
      if (t) t.onended = cb;
    },
    publish: async (c) => {
      if (!pub || !pubPc) throw new Error('publisher connection closed');
      const t = c.stream.getVideoTracks()[0];
      pub.sendTrackInfo(t.id, 'screen'); // BEFORE the offer that adds it
      c.sender = pubPc.addTrack(t, c.stream);
      c.pc = pubPc;
      await negotiate();
      log('media', 'screen track published — waiting for the server to report screen_share_active=true', { track: t.label });
    },
    unpublish: async (c) => {
      const pc = c.pc;
      const sender = c.sender;
      c.sender = c.pc = null;
      if (pc && sender && pc === pubPc && pc.signalingState !== 'closed') {
        pc.removeTrack(sender);
        await negotiate();
      }
    },
    release: (c) =>
      c.stream.getTracks().forEach((t) => {
        t.onended = null;
        t.stop();
      }),
    context: () => pubPc,
    requestRead: () => void refresh(),
    onChange: (s) => {
      $('btnScreen').textContent = s.pending
        ? s.desired
          ? 'Starting screen share…'
          : 'Stopping screen share…'
        : s.desired
          ? 'Stop screen share'
          : 'Start screen share';
    },
    onError: (err, attempted) => fail(`screen share ${attempted ? 'start' : 'stop'}`, err),
    onLog: (m) => log('media', m),
  });
}

$('btnScreen').onclick = () => {
  if (!pub || !pubPc) return log('media', 'Start camera + microphone first (screen share uses the same publisher connection).');
  screen ??= makeScreenShare();
  log('media', `screen share click → ${screen.snapshot().desired ? 'stop' : 'start'}`);
  void screen.toggle();
};

// ── 4. subscribing ───────────────────────────────────────────────────────────
async function openSubscriber(): Promise<void> {
  sub = await client().media.subscribers.join(needSession());
  attachSignaling(sub, 'subscriber');
  await rebuildSubscriber();
}

async function rebuildSubscriber(): Promise<void> {
  if (!sub) return;
  subPc?.close();
  $('remoteTiles').innerHTML = '';
  const pc = new RTCPeerConnection(rtcConfig());
  subPc = pc;
  const flush = wireIce(pc, sub);
  pc.onconnectionstatechange = () => log('webrtc', `subscriber PeerConnection ${pc.connectionState}`);
  let chain = Promise.resolve();
  sub.onOffer((o) => {
    chain = chain
      .then(async () => {
        if (pc !== subPc) return;
        await pc.setRemoteDescription({ type: 'offer', sdp: o.sdp });
        await flush();
        const ans = await pc.createAnswer();
        await pc.setLocalDescription(ans);
        sub!.sendAnswer(ans.sdp ?? '');
      })
      .catch((err) => fail('subscriber renegotiation', err));
  });
  pc.ontrack = (e) => {
    const stream = e.streams[0];
    const who = parseRemoteStreamId(stream?.id);
    const key = who ? `${who.participantId}:${who.stream}` : `unknown:${stream?.id ?? e.track.id}`;
    log('webrtc', `remote ${e.track.kind} track`, { stream_id: stream?.id, participant_id: who?.participantId, stream: who?.stream });
    let tile = document.getElementById(`tile-${key}`);
    if (!tile) {
      tile = document.createElement('div');
      tile.className = 'tile';
      tile.id = `tile-${key}`;
      const v = document.createElement('video');
      v.autoplay = true;
      v.playsInline = true;
      const label = document.createElement('div');
      label.className = 'label';
      label.dataset.pid = who?.participantId ?? '';
      label.dataset.stream = who?.stream ?? 'unknown';
      tile.append(v, label);
      $('remoteTiles').append(tile);
    }
    const video = tile.querySelector('video')!;
    if (stream && video.srcObject !== stream) video.srcObject = stream;
    stream?.addEventListener('removetrack', () => {
      if (stream.getTracks().length === 0) tile?.remove();
    });
    relabelTiles();
  };
}

function relabelTiles(): void {
  document.querySelectorAll<HTMLDivElement>('#remoteTiles .label').forEach((l) => {
    const pid = l.dataset.pid ?? '';
    const name = names.get(pid);
    l.textContent = `${name ?? (pid ? `(name not yet loaded) ${pid}` : 'UNIDENTIFIED STREAM')} — ${l.dataset.stream}`;
    l.classList.toggle('bad', !name);
  });
}

// ── 5. roster, waiting room, moderation ─────────────────────────────────────
// All authoritative reads go through refresh(). Reads are SERIALISED: one in
// flight, and a request made meanwhile runs once more afterwards. Each read is
// therefore issued after the previous one completed, and server state is never
// applied out of order. Realtime events that can change controls trigger a
// refresh. Event payloads are not applied directly, so a late event can never
// overwrite newer state. The 2 s poll is a backstop.
const reads = new SerialTask(() => refreshOnce());
function refresh(): Promise<void> {
  return reads.run();
}

async function refreshOnce(): Promise<void> {
  if (!sp || !sessionId) return;
  try {
    // Generations and sequence captured BEFORE the read (see MediaStateControl.adopt / ServerConfirmation).
    const gens = {
      mic: micCtl?.currentGeneration ?? 0,
      cam: camCtl?.currentGeneration ?? 0,
      mod: new Map([...modCtls].map(([id, c]) => [id, c.currentGeneration])),
    };
    const screenRead = screen?.beforeRead();
    const page = await client().media.sessions.participants(needSession(), { limit: 100 });
    const self = page.items.find((p) => p.id === participantId);
    if (self) {
      mine = self;
      micCtl?.adopt(micState(self), gens.mic);
      camCtl?.adopt(camState(self), gens.cam);
      if (screen && screenRead) screen.observe(self.screen_share_active, screenRead);
    }
    for (const p of page.items) {
      const g = gens.mod.get(p.id);
      if (g !== undefined) modCtls.get(p.id)?.adopt({ value: p.is_muted }, g);
    }
    renderRoster(page.items);
    const s = await client().media.sessions.get(needSession());
    setStatus('sessionStatus', `participant ${participantId} — session ${s.status}${s.ended_reason ? ` (${s.ended_reason})` : ''}`);
    await renderWaiting();
  } catch (err) {
    fail('refresh', err);
  }
}

function startRoster(): void {
  if (rosterTimer) clearInterval(rosterTimer);
  void refresh();
  rosterTimer = window.setInterval(() => void refresh(), 2000);
}

// Host moderation: one MediaStateControl per participant (value = server `is_muted`).
// It follows the same lifecycle as the self controls: "muting…" or
// "unmuting…" until the moderation response confirms, then revert plus error
// on failure.
const modCtls = new Map<string, MediaStateControl>();
const kicking = new Set<string>();

function modControl(p: MediaParticipant): MediaStateControl {
  let c = modCtls.get(p.id);
  if (!c) {
    const pid = p.id;
    c = new MediaStateControl({
      initial: p.is_muted,
      send: async (muted) => {
        const res = muted ? await client().media.moderation.mute(needSession(), pid) : await client().media.moderation.unmute(needSession(), pid);
        log('moderation', `server confirmed ${muted ? 'mute' : 'unmute'} → ${res.display_name || pid}`, { is_muted: res.is_muted, force_muted: res.force_muted });
        return hostMuteServerState(res);
      },
      onChange: () => renderModButton(pid),
      onError: (err, attempted) => fail(`moderation ${attempted ? 'mute' : 'unmute'} (reverted to server state)`, err),
    });
    modCtls.set(p.id, c);
  }
  return c;
}

const rosterRows = new Map<string, MediaParticipant>();

/** Live moderation applies to joined participants only. */
function moderationBlockReason(p: MediaParticipant): string | null {
  if (p.status === 'kicked' || p.status === 'banned') return `participant was ${p.status}`;
  if (p.status === 'left') return 'participant has left — not connected';
  if (p.status !== 'joined') return `participant is ${p.status}`;
  if (p.force_muted) return 'force-muted — clear the force mute in the admin console first';
  return null;
}

function renderModButton(pid: string): void {
  const b = document.getElementById(`mod-mute-${pid}`) as HTMLButtonElement | null;
  const p = rosterRows.get(pid);
  const c = modCtls.get(pid);
  if (!b || !p || !c) return;
  const s = c.snapshot();
  const blocked = moderationBlockReason(p);
  b.textContent = s.pending ? (s.desired ? 'muting…' : 'unmuting…') : s.desired ? 'unmute' : 'mute';
  b.disabled = !s.pending && blocked !== null;
  b.title = blocked ?? '';
}

function renderRoster(items: MediaParticipant[]): void {
  const body = $('roster');
  body.innerHTML = '';
  rosterRows.clear();
  for (const p of items) {
    names.set(p.id, p.display_name || '');
    rosterRows.set(p.id, p);
    const tr = document.createElement('tr');
    const cell = (t: string) => {
      const td = document.createElement('td');
      td.textContent = t;
      tr.append(td);
      return td;
    };
    cell(`${p.display_name || '— (no name)'}${p.is_host ? ' ★host' : ''}${p.id === participantId ? ' (me)' : ''}`);
    cell(p.id);
    cell(`${p.status}/${p.connection_state}`);
    cell(p.microphone_enabled && !p.is_muted && !p.force_muted ? 'on' : 'off');
    cell(p.camera_enabled ? 'on' : 'off');
    cell(p.screen_share_active ? 'sharing' : '—');
    cell(p.force_muted ? 'force-muted' : p.is_muted ? 'muted' : '—');
    const actions = cell('');
    const removed = p.status === 'kicked' || p.status === 'banned';
    if (p.id !== participantId && removed) {
      actions.textContent = `${p.status} — no moderation possible`;
      modCtls.get(p.id)?.dispose();
      modCtls.delete(p.id);
    } else if (p.id !== participantId) {
      const mute = document.createElement('button');
      mute.id = `mod-mute-${p.id}`;
      const ctl = modControl(p);
      mute.onclick = () => {
        log('moderation', `click → ${ctl.snapshot().desired ? 'unmute' : 'mute'} ${p.display_name || p.id}`);
        void ctl.toggle();
      };
      actions.append(mute);
      const kick = document.createElement('button');
      kick.textContent = kicking.has(p.id) ? 'kicking…' : 'kick';
      kick.disabled = kicking.has(p.id);
      kick.title = p.status === 'left' ? 'has left — kicking prevents rejoining' : '';
      kick.onclick = async () => {
        if (kicking.has(p.id)) return;
        kicking.add(p.id);
        kick.textContent = 'kicking…';
        kick.disabled = true;
        try {
          const res = await client().media.moderation.kick(needSession(), p.id, { reason: 'acceptance test' });
          log('moderation', `server confirmed kick → ${res.display_name || p.id}`, { status: res.status });
        } catch (err) {
          fail('moderation kick', err);
        } finally {
          kicking.delete(p.id);
          void refresh();
        }
      };
      actions.append(kick);
    }
    body.append(tr);
    renderModButton(p.id);
  }
  relabelTiles();
}

async function renderWaiting(): Promise<void> {
  const list = $('waiting');
  let entries: Awaited<ReturnType<Superso['media']['waitingRoom']['queue']>>['entries'] = [];
  try {
    entries = (await client().media.waitingRoom.queue(needSession())).entries;
  } catch {
    list.innerHTML = '<li class="note">(only the host can see the waiting room)</li>';
    return;
  }
  list.innerHTML = entries.length ? '' : '<li class="note">nobody waiting</li>';
  for (const e of entries.filter((x) => x.status === 'waiting')) {
    const li = document.createElement('li');
    li.textContent = `${e.participant?.display_name || e.participant_id} `;
    for (const [label, fn] of [
      ['admit', () => client().media.waitingRoom.admit(sessionId, e.id)],
      ['reject', () => client().media.waitingRoom.reject(sessionId, e.id)],
    ] as const) {
      const b = document.createElement('button');
      b.textContent = label;
      b.onclick = async () => {
        try {
          await fn();
          log('waiting', `${label} → ${e.participant?.display_name || e.participant_id}`);
        } catch (err) {
          fail(`waiting ${label}`, err);
        }
      };
      li.append(b);
    }
    list.append(li);
  }
}

// ── 6. realtime events ──────────────────────────────────────────────────────
// Canonical events (supersosdk MEDIA_CANONICAL_EVENTS) that can change what a
// control or roster row must show. Each one triggers a serialised refresh().
const REFRESH_ON = new Set<string>([
  'session_ended',
  'participant_joined', 'participant_left', 'participant_reconnected', 'participant_kicked', 'participant_banned',
  'participant_media_state_changed',
  'participant_muted', 'participant_unmuted', 'participant_force_muted', 'participant_force_mute_cleared',
  'microphone_permission_granted', 'microphone_permission_revoked',
  'camera_permission_granted', 'camera_permission_revoked',
  'screen_permission_revoked', 'screen_share_started', 'screen_share_stopped',
  'waiting.participant_joined', 'waiting.admitted', 'waiting.rejected', 'waiting.banned',
]);

function subscribeEvents(): void {
  unsubscribeEvents?.();
  unsubscribeEvents = client().media.events.subscribe(needSession(), (m) => {
    const d = (m.data ?? {}) as { participant_id?: string; participant?: { display_name?: string } };
    log('event', m.event, { participant_id: d.participant_id, display_name: d.participant?.display_name });
    if (REFRESH_ON.has(m.event)) void refresh();
  });
}

// ── teardown / evidence ──────────────────────────────────────────────────────
function teardownMedia(): void {
  // Pending operations end here: controls stop sending, and waits are aborted.
  micCtl?.dispose();
  camCtl?.dispose();
  screen?.dispose(); // releases the capture; a pending start/stop ends
  micCtl = camCtl = screen = null;
  abortPublisherWork('left the session');
  for (const c of modCtls.values()) c.dispose();
  modCtls.clear();
  mine = null;
  $('btnScreen').textContent = 'Start screen share';
  // Release the camera / microphone devices (the indicator light goes off);
  // the next "Start camera + microphone" captures again.
  localStream?.getTracks().forEach((t) => t.stop());
  localStream = null;
  $<HTMLVideoElement>('localVideo').srcObject = null;
  $('btnMic').textContent = 'Mute microphone';
  $('btnCam').textContent = 'Turn camera off';
  try {
    client().media.publishers.leave();
    client().media.subscribers.leave();
  } catch {
    // not signed in — nothing to close
  }
  pubPc?.close();
  subPc?.close();
  pubPc = subPc = null;
  pub = sub = null;
  $('remoteTiles').innerHTML = '';
  setStatus('mediaStatus', 'not publishing');
}

$('btnExport').onclick = () => {
  const blob = new Blob(
    [JSON.stringify({ exported_at: new Date().toISOString(), user_agent: navigator.userAgent, me, session_id: sessionId, participant_id: participantId, log: evidence }, null, 2)],
    { type: 'application/json' },
  );
  const a = document.createElement('a');
  a.href = URL.createObjectURL(blob);
  a.download = `media-acceptance-${me?.name ?? 'participant'}-${Date.now()}.json`.replace(/\s+/g, '_');
  a.click();
};

window.addEventListener('beforeunload', () => teardownMedia());

// Prefill from a share link: ?session=<id>&api=<base>
const q = new URLSearchParams(window.location.search);
if (q.get('session')) $<HTMLInputElement>('sessionId').value = q.get('session')!;
if (q.get('api')) $<HTMLInputElement>('baseUrl').value = q.get('api')!;
log('init', 'acceptance participant loaded', { user_agent: navigator.userAgent });
