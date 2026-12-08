import 'dart:async';

import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

T checkedMedia<T>(ApiResponse<T> response) {
  if (!response.success) throw StateError(response.message);
  return response.data;
}

Future<MediaJoinResult> joinMedia(
  Superso sdk,
  String sessionId, {
  bool voiceRoom = false,
  String? displayName,
  String? password,
  String? joinToken,
  bool resume = true,
}) async {
  final media = sdk.media;
  return checkedMedia(voiceRoom
      ? await media.voiceRooms.join(sessionId,
          displayName: displayName,
          password: password,
          joinToken: joinToken,
          resume: resume)
      : await media.sessions.join(sessionId,
          displayName: displayName,
          password: password,
          joinToken: joinToken,
          resume: resume));
}

/// A waiting response may precede admission. Use this from an app-owned
/// polling loop, or after the matching waiting-room event.
Future<MediaWaitingEntry> readAdmission(
  Superso sdk,
  String sessionId,
  MediaJoinResult join,
) async {
  final entry = join.waitingEntry;
  if (entry == null) throw StateError('Join response has no waiting entry');
  return checkedMedia(await sdk.media.waitingRoom.status(sessionId, entry.id));
}

/// The application's plugin owns the peer. An implementation can recreate
/// its peer in prepare() on each ready, buffering its outbound ICE until
/// the local SDP has been sent. close() releases peers and owned captures.
abstract interface class AppMediaPeer {
  Future<void> prepare(MediaSignalingReady ready);
  Future<String> makeAndSetLocalDescription(String type);
  Future<void> setRemoteDescription(SessionDescriptionPayload description);
  Future<void> addRemoteCandidate(IceCandidatePayload candidate);
  Future<void> close();
}

typedef MediaTrackLabel = ({String trackId, MediaTrackSource source});

/// Install callbacks before opening the socket. Call only after admission.
/// For a publisher, prepare() must add the labelled tracks to its peer.
Future<Future<void> Function()> connectMediaPeer(
  Superso sdk,
  String sessionId,
  MediaJoinResult join,
  SignalingRole role,
  AppMediaPeer peer, {
  MediaWaitingEntry? latestAdmission,
  Iterable<MediaTrackLabel> tracks = const <MediaTrackLabel>[],
  required void Function(Object) onError,
  required void Function(MediaSignalingConnection) onLocalDescriptionSent,
}) async {
  if (join.isWaiting &&
      !(latestAdmission?.isAdmitted == true &&
          latestAdmission?.id == join.waitingEntry?.id)) {
    throw StateError('Wait for admission before opening media signaling');
  }
  final signaling = role == SignalingRole.publisher
      ? sdk.media.publishers.connection
      : sdk.media.subscribers.connection;
  var chain = Future<void>.value();
  var closed = false;
  var generation = 0;
  var remoteDescriptionSet = false;
  final pendingIce = <IceCandidatePayload>[];

  void enqueue(Future<void> Function() task) {
    chain = chain.then((_) async {
      if (!closed) await task();
    }).catchError((Object error) {
      if (!closed) onError(error);
    });
  }

  Future<void> setRemote(SessionDescriptionPayload description) async {
    await peer.setRemoteDescription(description);
    remoteDescriptionSet = true;
    for (final candidate in pendingIce) {
      await peer.addRemoteCandidate(candidate);
    }
    pendingIce.clear();
  }

  final subscriptions = <StreamSubscription<Object?>>[
    signaling.connectionState.listen((state) {
      if (state == RealtimeConnectionState.disconnected) generation++;
    }),
    signaling.onReady.listen((ready) {
      final current = ++generation;
      enqueue(() async {
        if (current != generation) return;
        remoteDescriptionSet = false;
        pendingIce.clear();
        await peer.prepare(ready);
        if (role == SignalingRole.publisher &&
            !closed &&
            current == generation) {
          for (final track in tracks) {
            signaling.sendTrackInfo(track.trackId, track.source);
          }
          final sdp = await peer.makeAndSetLocalDescription('offer');
          if (!closed && current == generation && signaling.isConnected) {
            signaling.sendOffer(sdp);
            onLocalDescriptionSent(signaling);
          }
        }
      });
    }),
    signaling.onOffer.listen((offer) {
      if (role != SignalingRole.subscriber) return;
      final current = generation;
      enqueue(() async {
        if (current != generation) return;
        await setRemote(offer);
        final sdp = await peer.makeAndSetLocalDescription('answer');
        if (!closed && current == generation && signaling.isConnected) {
          signaling.sendAnswer(sdp);
          onLocalDescriptionSent(signaling);
        }
      });
    }),
    signaling.onAnswer.listen((answer) {
      if (role == SignalingRole.publisher) enqueue(() => setRemote(answer));
    }),
    signaling.onIceCandidate.listen((candidate) {
      enqueue(() async {
        if (remoteDescriptionSet) {
          await peer.addRemoteCandidate(candidate);
        } else {
          pendingIce.add(candidate);
        }
      });
    }),
    signaling.onError.listen(onError),
  ];

  Future<void> close() async {
    if (closed) return;
    closed = true;
    for (final sub in subscriptions) {
      await sub.cancel();
    }
    await signaling.disconnect();
    await chain;
    await peer.close();
  }

  try {
    await signaling.connect(sessionId, role,
        breakoutRoomId: join.breakoutRoomId);
  } on Object {
    await close();
    rethrow;
  }
  return close;
}

Future<void> leaveMedia(
  Superso sdk,
  String sessionId,
  String participantId, {
  required Future<void> Function() closePeers,
}) async {
  await closePeers();
  await sdk.media.disconnect(sessionId);
  checkedMedia(await sdk.media.sessions.leave(sessionId, participantId));
  sdk.media.tokens.clearParticipant(participantId);
}

MediaStateControl microphoneControl(
  Superso sdk,
  String sessionId,
  MediaParticipant participant, {
  required void Function(bool enabled) applyTrack,
  required void Function(Object error, bool attempted) onError,
}) {
  final initial = MediaServerState.microphone(participant);
  final control = MediaStateControl(
    initial: initial.value,
    applyLocal: applyTrack,
    onError: onError,
    send: (value) async {
      final response = await sdk.media.sessions.updateMediaState(
        sessionId,
        participant.id,
        microphoneEnabled: value,
      );
      return MediaServerState.microphone(checkedMedia(response));
    },
  );
  applyTrack(initial.value && !initial.blocked);
  control.adopt(initial, control.generation);
  return control;
}

Future<void> refreshMicrophoneState(
  Superso sdk,
  String sessionId,
  String participantId,
  MediaStateControl control,
) async {
  final generation = control.generation;
  final response =
      await sdk.media.sessions.getParticipant(sessionId, participantId);
  control.adopt(
      MediaServerState.microphone(checkedMedia(response)), generation);
}

/// Wires the SDK screen-share controller to app capture and publisher glue.
/// Call lifecycle.toggle() from a user gesture and dispose this binding on leave.
({ScreenShareLifecycle<T> lifecycle, Future<void> Function() dispose})
    bindScreenShare<T extends Object>(
  Superso sdk,
  String sessionId,
  String participantId, {
  required Future<T> Function() capture,
  required void Function(T, void Function()) onEnded,
  required Future<void> Function(T) publish,
  required Future<void> Function(T) unpublish,
  required void Function(T) release,
  required Object? Function() publisherContext,
  required void Function(Object error, bool attempted) onError,
}) {
  late final ScreenShareLifecycle<T> lifecycle;
  final read = SerialTask(() async {
    final ticket = lifecycle.beforeRead();
    final response =
        await sdk.media.sessions.getParticipant(sessionId, participantId);
    lifecycle.observe(checkedMedia(response).screenShareActive, ticket);
  });
  void refresh() {
    unawaited(read.run().catchError((Object error) {
      lifecycle.abort('Screen state could not be confirmed');
      onError(error, false);
    }));
  }

  lifecycle = ScreenShareLifecycle<T>(ScreenShareLifecycleDeps<T>(
    capture: capture,
    onEnded: onEnded,
    publish: publish,
    unpublish: unpublish,
    release: release,
    context: publisherContext,
    requestRead: refresh,
    onError: onError,
  ));
  final events = sdk.media
      .events(sessionId)
      .where((event) =>
          event.participantId == participantId &&
          const <String>{
            MediaPermissionEvents.screenShareStarted,
            MediaPermissionEvents.screenShareStopped,
            MediaPermissionEvents.screenRevoked,
          }.contains(event.event))
      .listen((_) => refresh());

  Future<void> dispose() async {
    lifecycle.dispose();
    await events.cancel();
  }

  return (lifecycle: lifecycle, dispose: dispose);
}
