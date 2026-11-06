// Acceptance-test Flutter participant for the Superso Media Engine.
//
// Joins a session hosted from the Web participant (acceptance/media), publishes
// camera + microphone with flutter_webrtc, subscribes to everyone else, and
// labels every remote tile from the stream id with parseRemoteStreamId — the
// same identity contract the Web SDK uses. Uses only the public
// superso_flutter_sdk API. Test harness, not a product UI.

import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_webrtc/flutter_webrtc.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';


void main() => runApp(const MaterialApp(home: ParticipantPage()));

class ParticipantPage extends StatefulWidget {
  const ParticipantPage({super.key});

  @override
  State<ParticipantPage> createState() => _ParticipantPageState();
}

class _ParticipantPageState extends State<ParticipantPage> {
  final _baseUrl = TextEditingController(text: 'http://localhost:8080/v1');
  final _apiKey = TextEditingController();
  final _email = TextEditingController();
  final _password = TextEditingController();
  final _sessionId = TextEditingController();

  Superso? _sp;
  String _participantId = '';
  // The SDK's MediaStateControl (superso_flutter_sdk media_state_control.dart):
  // latest intent wins, one request in flight,
  // revert to the server value on failure.
  MediaStateControl? _mic;
  MediaStateControl? _cam;
  final List<String> _log = <String>[];
  final Map<String, String> _names = <String, String>{};
  List<MediaParticipant> _roster = const <MediaParticipant>[];
  Timer? _rosterTimer;

  RTCPeerConnection? _pubPc;
  RTCPeerConnection? _subPc;
  MediaStream? _local;
  final RTCVideoRenderer _localRenderer = RTCVideoRenderer();
  final Map<String, RTCVideoRenderer> _remote = <String, RTCVideoRenderer>{};
  final List<StreamSubscription<Object?>> _subs = <StreamSubscription<Object?>>[];

  @override
  void initState() {
    super.initState();
    _localRenderer.initialize();
  }

  void _say(String line) {
    final at = DateTime.now().toIso8601String().substring(11, 23);
    setState(() => _log.insert(0, '$at  $line'));
    debugPrint('[acceptance] $line');
  }

  Map<String, dynamic> _rtcConfig(List<IceServerConfig> servers) => <String, dynamic>{
        'iceServers': servers
            .map((s) => <String, dynamic>{
                  'urls': s.urls,
                  if (s.username != null) 'username': s.username,
                  if (s.credential != null) 'credential': s.credential,
                })
            .toList(),
        'sdpSemantics': 'unified-plan',
      };

  Future<void> _login() async {
    try {
      final sp = Superso(baseUrl: _baseUrl.text.trim(), apiKey: _apiKey.text.trim());
      final res = await sp.auth.login(email: _email.text.trim(), password: _password.text);
      _sp = sp;
      final u = res.data.user;
      _say('signed in as ${u.fullName ?? u.username ?? u.email ?? u.id}');
    } on Object catch (e) {
      _say('login failed: $e');
    }
  }

  Future<void> _join() async {
    final sp = _sp;
    if (sp == null) return _say('sign in first');
    final sid = _sessionId.text.trim();
    try {
      final join = (await sp.media.sessions.join(sid)).data;
      _participantId = join.participant.id;
      _say('joined as ${join.participant.displayName} (participant ${join.participant.id}), admission ${join.admission.name}');
      if (join.isWaiting && join.waitingEntry != null) {
        _say('in the waiting room — waiting for the host');
        while (true) {
          await Future<void>.delayed(const Duration(milliseconds: 1500));
          final entry = (await sp.media.waitingRoom.status(sid, join.waitingEntry!.id)).data;
          if (entry.isAdmitted) break;
          if (!entry.isWaiting) return _say('not admitted: ${entry.status}');
        }
        _say('admitted by the host');
      }
      _startRoster(sid);
      await _publish(sp, sid, join.iceServers);
      await _subscribe(sp, sid, join.iceServers);
    } on Object catch (e) {
      _say('join failed: $e');
    }
  }

  Future<void> _publish(Superso sp, String sid, List<IceServerConfig> ice) async {
    _local = await navigator.mediaDevices.getUserMedia(<String, dynamic>{'audio': true, 'video': true});
    _makeControls(sp, sid);
    _localRenderer.srcObject = _local;
    final conn = await sp.media.publishers.join(sid);
    _watch(conn, 'publisher');
    final pc = await createPeerConnection(_rtcConfig(ice));
    _pubPc = pc;
    final flush = _wireIce(pc, conn);
    for (final t in _local!.getTracks()) {
      // track_info BEFORE the offer that adds the track (msid is fixed then).
      conn.sendTrackInfo(t.id!, t.kind == 'audio' ? MediaTrackSource.microphone : MediaTrackSource.camera);
      await pc.addTrack(t, _local!);
    }
    final answered = Completer<void>();
    _subs.add(conn.onAnswer.listen((a) async {
      await pc.setRemoteDescription(RTCSessionDescription(a.sdp, 'answer'));
      await flush();
      if (!answered.isCompleted) answered.complete();
    }));
    final offer = await pc.createOffer(<String, dynamic>{});
    await pc.setLocalDescription(offer);
    conn.sendOffer(offer.sdp!);
    await answered.future.timeout(const Duration(seconds: 10));
    _say('publishing camera + microphone');
  }

  Future<void> _subscribe(Superso sp, String sid, List<IceServerConfig> ice) async {
    final conn = await sp.media.subscribers.join(sid);
    _watch(conn, 'subscriber');
    final pc = await createPeerConnection(_rtcConfig(ice));
    _subPc = pc;
    final flush = _wireIce(pc, conn);
    var chain = Future<void>.value();
    _subs.add(conn.onOffer.listen((o) {
      chain = chain.then((_) async {
        await pc.setRemoteDescription(RTCSessionDescription(o.sdp, 'offer'));
        await flush();
        final ans = await pc.createAnswer(<String, dynamic>{});
        await pc.setLocalDescription(ans);
        conn.sendAnswer(ans.sdp!);
      });
    }));
    pc.onTrack = (RTCTrackEvent e) async {
      if (e.streams.isEmpty) return;
      final stream = e.streams.first;
      final who = parseRemoteStreamId(stream.id);
      final key = who == null ? 'unknown:${stream.id}' : '${who.participantId}:${who.stream.name}';
      _say('remote ${e.track.kind} for ${who?.participantId ?? 'UNIDENTIFIED'} (${who?.stream.name ?? '?'})');
      var r = _remote[key];
      if (r == null) {
        r = RTCVideoRenderer();
        await r.initialize();
        _remote[key] = r;
      }
      r.srcObject = stream;
      setState(() {});
    };
  }

  Future<void> Function() _wireIce(RTCPeerConnection pc, MediaSignalingConnection conn) {
    final pending = <RTCIceCandidate>[];
    var haveRemote = false;
    pc.onIceCandidate = (RTCIceCandidate c) {
      if (c.candidate == null) return;
      conn.sendIceCandidate(IceCandidatePayload(candidate: c.candidate!, sdpMid: c.sdpMid, sdpMLineIndex: c.sdpMLineIndex));
    };
    _subs.add(conn.onIceCandidate.listen((c) async {
      final cand = RTCIceCandidate(c.candidate, c.sdpMid, c.sdpMLineIndex);
      if (haveRemote) {
        await pc.addCandidate(cand);
      } else {
        pending.add(cand);
      }
    }));
    return () async {
      haveRemote = true;
      for (final c in pending) {
        await pc.addCandidate(c);
      }
      pending.clear();
    };
  }

  void _watch(MediaSignalingConnection conn, String role) {
    _subs.add(conn.onDisconnect.listen((d) => _say('$role disconnect: ${d.code} ${d.reason ?? ''}')));
    _subs.add(conn.onError.listen((e) => _say('$role error: ${e.code} ${e.message}')));
  }

  // Authoritative reads are SERIALISED: one in flight, and a request made
  // meanwhile runs once more afterwards, so state is never applied out of
  // order. Realtime events that can change a control trigger a refresh.
  // Their payloads are not applied directly. The 2 s poll is a backstop.
  // Same design as the Web participant.
  Future<void>? _refreshing;
  bool _refreshAgain = false;
  MediaParticipant? _mine;

  static const Set<String> _refreshOn = <String>{
    'session_ended',
    'participant_joined', 'participant_left', 'participant_reconnected', 'participant_kicked', 'participant_banned',
    'participant_media_state_changed',
    'participant_muted', 'participant_unmuted', 'participant_force_muted', 'participant_force_mute_cleared',
    'microphone_permission_granted', 'microphone_permission_revoked',
    'camera_permission_granted', 'camera_permission_revoked',
  };

  void _startRoster(String sid) {
    _rosterTimer?.cancel();
    final sp = _sp;
    if (sp == null) return;
    _subs.add(sp.media.events(sid).listen((e) {
      if (_refreshOn.contains(e.event)) unawaited(_refresh(sid));
    }, onError: (Object e) => _say('realtime events error: $e')));
    unawaited(_refresh(sid));
    _rosterTimer = Timer.periodic(const Duration(seconds: 2), (_) => unawaited(_refresh(sid)));
  }

  Future<void> _refresh(String sid) {
    final running = _refreshing;
    if (running != null) {
      _refreshAgain = true;
      return running;
    }
    final f = () async {
      try {
        do {
          _refreshAgain = false;
          await _refreshOnce(sid);
        } while (_refreshAgain && _sp != null);
      } finally {
        _refreshing = null;
      }
    }();
    _refreshing = f;
    return f;
  }

  Future<void> _refreshOnce(String sid) async {
    final sp = _sp;
    if (sp == null) return;
    try {
      // Generations captured BEFORE the read: a read that predates a
      // settled request is stale and must not undo it.
      final gens = (_mic?.generation ?? 0, _cam?.generation ?? 0);
      final page = (await sp.media.sessions.participants(sid, limit: 100)).data;
      for (final p in page.participants) {
        _names[p.id] = p.displayName ?? '';
      }
      for (final p in page.participants.where((p) => p.id == _participantId)) {
        _mine = p;
        _mic?.adopt(_micState(p), gens.$1);
        _cam?.adopt(_camState(p), gens.$2);
      }
      if (mounted) setState(() => _roster = page.participants);
    } on Object catch (e) {
      _say('roster refresh failed: $e');
    }
  }

  /// Server-imposed microphone restriction: host mute, force mute or revoked permission.
  /// Server state per control: the SDK's mappers (host mute / force mute /
  /// revoked permission block the microphone).
  static MediaServerState _micState(MediaParticipant p) => MediaServerState.microphone(p);
  static MediaServerState _camState(MediaParticipant p) => MediaServerState.camera(p);

  String _micBlockReason() {
    final p = _mine;
    if (p == null) return 'restricted';
    if (p.forceMuted) return 'force-muted by host';
    if (p.isMuted) return 'muted by host';
    if (!p.microphonePermission) return 'microphone permission revoked';
    return 'restricted';
  }

  void _makeControls(Superso sp, String sid) {
    _mic?.dispose();
    _cam?.dispose();
    void apply(List<MediaStreamTrack>? tracks, bool v) {
      for (final t in tracks ?? const <MediaStreamTrack>[]) {
        t.enabled = v;
      }
    }

    _mic = MediaStateControl(
      initial: true,
      applyLocal: (on) => apply(_local?.getAudioTracks(), on),
      send: (v) async {
        final p = (await sp.media.sessions.updateMediaState(sid, _participantId, microphoneEnabled: v)).data;
        _mine = p;
        _say('server confirmed microphone_enabled=${p.microphoneEnabled} (requested $v, muted ${p.isMuted}, force-muted ${p.forceMuted})');
        return _micState(p);
      },
      onChange: (_) => mounted ? setState(() {}) : null,
      onError: (e, v) => _say('microphone ${v ? 'unmute' : 'mute'} failed, reverted to server state: $e'),
    );
    _cam = MediaStateControl(
      initial: true,
      applyLocal: (on) => apply(_local?.getVideoTracks(), on),
      send: (v) async {
        final p = (await sp.media.sessions.updateMediaState(sid, _participantId, cameraEnabled: v)).data;
        _mine = p;
        _say('server confirmed camera_enabled=${p.cameraEnabled} (requested $v)');
        return _camState(p);
      },
      onChange: (_) => mounted ? setState(() {}) : null,
      onError: (e, v) => _say('camera ${v ? 'on' : 'off'} failed, reverted to server state: $e'),
    );
  }

  String _ctlLabel(MediaStateControl? c, String on, String off, {String? blockedNote}) {
    if (c == null) return on;
    final s = c.snapshot;
    final note = s.blocked && !s.pending && blockedNote != null ? ' ($blockedNote)' : '';
    return '${s.desired ? on : off}${s.pending ? ' (saving…)' : note}';
  }

  Future<void> _leave() async {
    final sp = _sp;
    if (sp == null || _participantId.isEmpty) return;
    try {
      await sp.media.sessions.leave(_sessionId.text.trim(), _participantId);
      _say('left the session');
    } on Object catch (e) {
      _say('leave failed: $e');
    }
    await _teardown();
  }

  Future<void> _teardown() async {
    _rosterTimer?.cancel();
    _mic?.dispose();
    _cam?.dispose();
    _mic = _cam = null;
    _mine = null;
    for (final s in _subs) {
      await s.cancel();
    }
    _subs.clear();
    await _sp?.media.publishers.leave();
    await _sp?.media.subscribers.leave();
    await _pubPc?.close();
    await _subPc?.close();
    _pubPc = _subPc = null;
    for (final t in _local?.getTracks() ?? const <MediaStreamTrack>[]) {
      await t.stop();
    }
    _local = null;
    for (final r in _remote.values) {
      r.srcObject = null;
      await r.dispose();
    }
    _remote.clear();
    if (mounted) setState(() {});
  }

  @override
  void dispose() {
    _teardown();
    _localRenderer.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    Widget field(TextEditingController c, String label, {bool obscure = false}) => SizedBox(
          width: 260,
          child: TextField(controller: c, obscureText: obscure, decoration: InputDecoration(labelText: label)),
        );
    return Scaffold(
      appBar: AppBar(title: const Text('Superso Media — Flutter acceptance participant')),
      body: ListView(padding: const EdgeInsets.all(16), children: <Widget>[
        Wrap(spacing: 12, children: <Widget>[
          field(_baseUrl, 'API base URL'),
          field(_apiKey, 'Project API key'),
          field(_email, 'Email'),
          field(_password, 'Password', obscure: true),
          field(_sessionId, 'Session id'),
        ]),
        const SizedBox(height: 8),
        Wrap(spacing: 8, children: <Widget>[
          ElevatedButton(onPressed: _login, child: const Text('Log in')),
          ElevatedButton(onPressed: _join, child: const Text('Join + publish')),
          ElevatedButton(onPressed: () => _mic?.toggle(), child: Text(_ctlLabel(_mic, 'Mute mic', 'Unmute mic', blockedNote: _micBlockReason()))),
          ElevatedButton(onPressed: () => _cam?.toggle(), child: Text(_ctlLabel(_cam, 'Camera off', 'Camera on', blockedNote: 'camera permission revoked'))),
          ElevatedButton(onPressed: _leave, child: const Text('Leave')),
        ]),
        const SizedBox(height: 12),
        Wrap(spacing: 8, runSpacing: 8, children: <Widget>[
          _tile(_localRenderer, 'Me (local)'),
          for (final e in _remote.entries) _tile(e.value, _label(e.key)),
        ]),
        const Divider(),
        for (final p in _roster)
          Text('${p.displayName ?? '— (no name)'}${p.isHost ? ' ★host' : ''} · ${p.status} · mic ${p.microphoneEnabled && !p.isMuted && !p.forceMuted ? 'on' : 'off'} · cam ${p.cameraEnabled ? 'on' : 'off'} · screen ${p.screenShareActive ? 'sharing' : '—'}${p.forceMuted ? ' · force-muted' : p.isMuted ? ' · muted by host' : ''}'),
        const Divider(),
        for (final l in _log.take(200)) Text(l, style: const TextStyle(fontFamily: 'monospace', fontSize: 11)),
      ]),
    );
  }

  String _label(String key) {
    final parts = key.split(':');
    final name = _names[parts.first];
    return '${(name == null || name.isEmpty) ? 'UNLABELED ${parts.first}' : name} — ${parts.length > 1 ? parts[1] : ''}';
  }

  Widget _tile(RTCVideoRenderer r, String label) => SizedBox(
        width: 240,
        child: Column(children: <Widget>[
          SizedBox(height: 180, child: RTCVideoView(r, mirror: label.startsWith('Me'))),
          Text(label, style: const TextStyle(fontSize: 11)),
        ]),
      );
}
