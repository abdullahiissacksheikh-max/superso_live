import 'dart:math';
import 'package:flutter/services.dart';
import 'native_tracks.dart';

/// Dedicated messenger channel for an app's native encoded-frame callbacks.
/// Host must discard frames on errors and never substitute the original input.
final class FlutterEncodedTracks {
  FlutterEncodedTracks._(this._tracks, this._channel);
  final NativeTracks _tracks;
  final MethodChannel _channel;
  bool _closed = false;
  int _pending = 0;
  String get instance => _channel.name.split('/').last;
  static FlutterEncodedTracks attach(NativeTracks tracks,
      {BinaryMessenger? messenger}) {
    final random = Random.secure();
    final instance = List.generate(
            16, (_) => random.nextInt(256).toRadixString(16).padLeft(2, '0'))
        .join();
    final channel = MethodChannel('superso.media.encoded.v1/$instance',
        const StandardMethodCodec(), messenger);
    final endpoint = FlutterEncodedTracks._(tracks, channel);
    try {
      channel.setMethodCallHandler(endpoint._handle);
      return endpoint;
    } on Object {
      endpoint.close();
      rethrow;
    }
  }

  Future<Object?> _handle(MethodCall call) async {
    if (call.method == 'cancel') {
      close();
      return null;
    }
    if (_closed || _pending >= 8) {
      close();
      throw PlatformException(code: 'closed');
    }
    _pending++;
    try {
      final args = call.arguments as Map;
      if (args.length != 2) throw FormatException();
      final kind = args['kind'] as String;
      final data = args['data'] as Uint8List;
      final output = switch (call.method) {
        'protect' => await _tracks.protect(kind, data),
        'unprotect' => await _tracks.unprotect(kind, data),
        _ => throw FormatException()
      };
      if (_closed) throw StateError('closed');
      return output;
    } on Object {
      close();
      throw PlatformException(code: 'frame_rejected');
    } finally {
      _pending--;
    }
  }

  void close() {
    if (_closed) return;
    _closed = true;
    _tracks.close();
    _channel.setMethodCallHandler(null);
  }
}
