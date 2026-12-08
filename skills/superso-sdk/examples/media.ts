import {
  MediaStateControl,
  ScreenShareLifecycle,
  SerialTask,
  WebSocketModule,
  microphoneServerState,
  parseRemoteStreamId,
  type IceCandidatePayload,
  type JoinSessionRequest,
  type MediaParticipant,
  type RemoteStreamIdentity,
  type ScreenShareLifecycleDeps,
  type Superso,
  type TrackLabelSource,
} from "supersosdk";

export async function admitParticipant(
  sdk: Superso,
  sessionId: string,
  request: JoinSessionRequest,
  voiceRoom = false,
) {
  const media = sdk.media;
  return voiceRoom
    ? media.voiceRooms.join(sessionId, request)
    : media.sessions.join(sessionId, request);
}

export function readAdmission(sdk: Superso, sessionId: string, entryId: string) {
  return sdk.media.waitingRoom.status(sessionId, entryId);
}

export function bindMicrophone(
  sdk: Superso,
  sessionId: string,
  participant: MediaParticipant,
  track: MediaStreamTrack,
  onError: (error: unknown) => void,
) {
  const media = sdk.media;
  const initial = microphoneServerState(participant);
  const control = new MediaStateControl({
    initial: initial.value,
    send: async (value) => microphoneServerState(await media.participants.updateMediaState(
      sessionId, participant.id, { microphone_enabled: value },
    )),
    applyLocal: (enabled) => { track.enabled = enabled; },
    onError,
  });
  control.adopt(initial);
  const read = new SerialTask(async () => {
    const generation = control.currentGeneration;
    const fresh = await media.sessions.getParticipant(sessionId, participant.id);
    control.adopt(microphoneServerState(fresh), generation);
  });
  const unsubscribe = media.events.onAny(sessionId, [
    "participant_media_state_changed", "participant_muted", "participant_unmuted",
    "participant_force_muted", "participant_force_mute_cleared",
    "microphone_permission_granted", "microphone_permission_revoked",
  ], (event) => {
    if (event.participant_id === participant.id) void read.run().catch(onError);
  });
  return {
    control,
    refresh: () => read.run(),
    dispose() {
      unsubscribe();
      control.dispose();
    },
  };
}

export function bindScreenShare(
  sdk: Superso,
  sessionId: string,
  participantId: string,
  publisher: Pick<ScreenShareLifecycleDeps<MediaStream>, "context" | "publish" | "unpublish">,
  onError: (error: unknown) => void,
) {
  const media = sdk.media;
  const read = new SerialTask(async () => {
    const sequence = lifecycle.beforeRead();
    const participant = await media.sessions.getParticipant(sessionId, participantId);
    lifecycle.observe(participant.screen_share_active, sequence);
  });
  const refresh = () => {
    void read.run().catch((error: unknown) => {
      lifecycle.abort("Could not confirm screen state");
      onError(error);
    });
  };
  const lifecycle = new ScreenShareLifecycle<MediaStream>({
    ...publisher,
    capture: () => navigator.mediaDevices.getDisplayMedia({ video: true, audio: false }),
    onEnded: (stream, callback) => {
      for (const track of stream.getVideoTracks()) {
        track.addEventListener("ended", callback, { once: true });
      }
    },
    release: (stream) => {
      for (const track of stream.getTracks()) track.stop();
    },
    requestRead: refresh,
    onError,
  });
  const unsubscribe = media.events.onAny(sessionId, [
    "screen_share_started", "screen_share_stopped", "screen_permission_revoked",
  ], (event) => {
    if (event.participant_id === participantId) refresh();
  });
  return {
    lifecycle,
    refresh,
    dispose() {
      unsubscribe();
      lifecycle.dispose();
    },
  };
}

export function subscribeToMedia(
  sdk: Superso,
  sessionId: string,
  onTrack: (event: RTCTrackEvent, owner: RemoteStreamIdentity | null) => void,
  onError: (error: unknown) => void,
) {
  return openPeer(sdk, sessionId, { role: "subscriber", onTrack, onError });
}

export function publishMedia(
  sdk: Superso,
  sessionId: string,
  tracks: ReadonlyArray<{ track: MediaStreamTrack; stream: MediaStream; source: TrackLabelSource }>,
  onError: (error: unknown) => void,
) {
  return openPeer(sdk, sessionId, { role: "publisher", tracks, onError });
}

type PeerOptions = {
  onError: (error: unknown) => void;
} & (
  | {
      role: "publisher";
      tracks: ReadonlyArray<{ track: MediaStreamTrack; stream: MediaStream; source: TrackLabelSource }>;
    }
  | {
      role: "subscriber";
      onTrack: (event: RTCTrackEvent, owner: RemoteStreamIdentity | null) => void;
    }
);

// Call only after admission. The caller owns the supplied capture tracks.
async function openPeer(sdk: Superso, sessionId: string, options: PeerOptions) {
  const media = sdk.media;
  const signal = new WebSocketModule(media.client, media.participantTokens);
  let peer: RTCPeerConnection | undefined;
  let remoteCandidates: IceCandidatePayload[] = [];
  let localCandidates: IceCandidatePayload[] = [];
  let sdpSent = false;
  let queue = Promise.resolve();

  function disposePeer() {
    peer?.close();
    peer = undefined;
    remoteCandidates = [];
    localCandidates = [];
    sdpSent = false;
  }

  function run(task: (current: RTCPeerConnection) => Promise<void>) {
    const current = peer;
    if (!current) return;
    queue = queue.then(async () => {
      if (current === peer) await task(current);
    }).catch(options.onError);
  }

  async function setRemote(current: RTCPeerConnection, description: RTCSessionDescriptionInit) {
    await current.setRemoteDescription(description);
    if (current !== peer) return;
    const queued = remoteCandidates;
    remoteCandidates = [];
    for (const candidate of queued) {
      if (current !== peer) return;
      await current.addIceCandidate(candidate);
    }
  }

  function finishLocalDescription(current: RTCPeerConnection, kind: "offer" | "answer") {
    if (current !== peer) return;
    const sdp = current.localDescription?.sdp;
    if (!sdp) throw new Error("Media peer did not produce local SDP");
    if (kind === "offer") signal.sendOffer(sdp);
    else signal.sendAnswer(sdp);
    sdpSent = true;
    for (const candidate of localCandidates) signal.sendIceCandidate(candidate);
    localCandidates = [];
  }

  const unsubscribe = [
    signal.onError(options.onError),
    signal.onClose(disposePeer),
    signal.onReady(({ iceServers }) => {
      disposePeer();
      const current = new RTCPeerConnection({ iceServers });
      peer = current;
      current.onicecandidate = ({ candidate }) => {
        if (current !== peer || !candidate) return;
        const payload = {
          candidate: candidate.candidate,
          sdpMid: candidate.sdpMid,
          sdpMLineIndex: candidate.sdpMLineIndex,
        };
        if (!sdpSent) {
          localCandidates.push(payload);
          return;
        }
        try {
          signal.sendIceCandidate(payload);
        } catch (error) {
          options.onError(error);
        }
      };
      if (options.role === "subscriber") {
        current.ontrack = (event) => options.onTrack(event, parseRemoteStreamId(event.streams[0]?.id));
        return;
      }
      run(async (publishing) => {
        for (const { track, stream, source } of options.tracks) {
          publishing.addTrack(track, stream);
          signal.sendTrackInfo(track.id, source);
        }
        const offer = await publishing.createOffer();
        if (publishing !== peer) return;
        await publishing.setLocalDescription(offer);
        finishLocalDescription(publishing, "offer");
      });
    }),
    signal.onOffer((offer) => {
      if (options.role !== "subscriber") return;
      run(async (current) => {
        await setRemote(current, offer);
        if (current !== peer) return;
        const answer = await current.createAnswer();
        if (current !== peer) return;
        await current.setLocalDescription(answer);
        finishLocalDescription(current, "answer");
      });
    }),
    signal.onAnswer((answer) => {
      if (options.role === "publisher") run((current) => setRemote(current, answer));
    }),
    signal.onIceCandidate((candidate) => {
      run(async (current) => {
        if (current.remoteDescription) await current.addIceCandidate(candidate);
        else remoteCandidates.push(candidate);
      });
    }),
  ];
  function close() {
    for (const off of unsubscribe) off();
    signal.disconnect();
    disposePeer();
  }
  try {
    await signal.connect(sessionId, options.role);
  } catch (error) {
    close();
    throw error;
  }
  return { signal, close };
}

export async function leaveMedia(
  sdk: Superso,
  sessionId: string,
  participantId: string,
  resources: { close(): void },
  ownedCaptures: readonly MediaStream[],
) {
  resources.close();
  for (const stream of ownedCaptures) {
    for (const track of stream.getTracks()) track.stop();
  }
  await sdk.media.participants.leave(sessionId, participantId);
  sdk.media.participantTokens.clear(sessionId);
}
