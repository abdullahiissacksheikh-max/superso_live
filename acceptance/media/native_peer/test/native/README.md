# Native encoded track checks

This private acceptance host uses the candidate Flutter SDK and the existing
[encoded messenger](../../lib/flutter_encoded_tracks.dart). It does not ship
with the public SDK or change the stock flutter_webrtc cryptor.

## Integration

Create one native CodecTracks instance per authenticated binding. Install both
directions before sending media. Use the main thread, one frame at a time per
track and direction. A second pending frame on a lane, an unsupported buffer,
a rejected transform or a failed sink terminates the binding. Stop and release
the associated codecs and transport in the termination callback. Call close
on transport interruption, cancellation or rekey. A new epoch needs fresh
directional keys and membership. Never reuse a closed binding.

- Android hosts pass complete Opus or VP8 MediaCodec output indices to
  [encoded](../../android/CodecTracks.java). Consume configuration and stream
  control buffers locally. The adapter copies and releases the output before
  protection. Give receive a reserved input index and complete depacketized
  frame. Only authenticated bytes reach the decoder. The host must reclaim
  the input by stopping its codec after failure.
- iOS hosts include [PeerVP8.h](../../ios/PeerVP8.h) in the bridging header
  and compile PeerVP8.c against libvpx. The [Swift adapter](../../ios/CodecTracks.swift)
  accepts fixed-size, even-dimension I420 at 30 fps up to 1920 by 1080.
  Use a dedicated codec per peer. For mono Opus use one 20 ms packet at
  48 kHz from AVAudioConverter, and retain a separate converter for playback.
  The first decoded PCM buffer may be shorter due to codec priming. Enqueue
  the returned frame length. Preserve RTP timestamps and stream identity
  in the caller, including for asynchronous Opus callbacks.

## Host build and callback wiring

Compile both android/EncryptedTracks.java and android/CodecTracks.java in the
Flutter embedding module. The example builds against Android SDK 36 with a
minimum API of 30. Construct EncryptedTracks using the same engine messenger
and instance returned by FlutterEncodedTracks.attach. Wire the encoder output
index and the decoder input reservation on the main looper. The Sink must
return false on a failed handoff. It receives protected bytes only.

```java
CodecTracks tracks = new CodecTracks(new EncryptedTracks(messenger, instance), stopBoth);
// Inside the complete frame branch of onOutputBufferAvailable.
tracks.encoded(encoder, index, info, (packet, pts) -> transport.enqueue(packet, pts));
// After depacketization, with a reserved decoder input index.
tracks.receive(decoder, input, packet, pts, requestNext);
```

Add ios/EncryptedTracks.swift, ios/CodecTracks.swift and ios/PeerVP8.c to the
iOS app target. Include PeerVP8.h in its Objective-C bridging header. Link
Flutter, AVFoundation and the target-specific libvpx static library with
the libvpx include root in HEADER_SEARCH_PATHS. Build the library separately
for iphoneos and iphonesimulator. Never link the simulator archive into a
device binary. The runner shows the exact simulator compiler arguments.
Capture the audio packet timestamp in the callback.

```swift
let tracks = CodecTracks(binding, stopped: stopBoth)
tracks.encodedOpus(opus) { packet in transport.enqueueAudio(packet, stamp) }
tracks.sendVP8(i420, timestamp: stamp, codec: vp8) { packet, pts in
    transport.enqueueVideo(packet, pts)
}
tracks.receiveOpus(audioPacket, decoder: converter, play: queuePCM)
tracks.receiveVP8(videoPacket, timestamp: stamp, codec: vp8, display: queueI420)
```

The transport and render queues belong to the host. These snippets identify
the attachment points. The loopback runners use those same adapters with
an in-process transport and synthetic source frames.

## Local checks on Apple Silicon

Run from acceptance/media/native_peer with the Flutter debug engines cached.
The script creates disposable devices and writes results in .run/finish/native.
It uses local builds only. The iOS dependency comes from the
[upstream libvpx 1.17.0 archive](https://codeload.github.com/webmproject/libvpx/tar.gz/refs/tags/v1.17.0).
Provide that file through VPX_ARCHIVE. The runner verifies SHA-256 before
extraction and builds a static simulator library. Respect the upstream license
and notices if redistributing libvpx. The simulator uses Xcode 16.4 and
iOS 18.5. Android uses JDK 21, an offline Gradle 8.14 cache, AGP 8.11.1,
compile SDK 36, Google Play arm64 API 36 image, adb and emulator port 5652.
Set GRADLE_BIN to a local Gradle executable when it is outside PATH.

```sh
flutter pub get --offline
dart analyze
flutter test --no-pub
VPX_ARCHIVE=/absolute/path/vpx.tar.gz test/native/run.sh ios
test/native/run.sh android
```

Both probes require actual native encode and decode through separate Flutter
channel instances with an ephemeral test issuer and random directional keys.
They require a terminal refusal on replay and fail if the expected receipt
is absent. This is synthetic local codec loopback. It does not establish
networked cross-device calls, camera or microphone behavior, production
membership provisioning, sustained frame rates or background recovery.

### Browser and mobile network probe

Use only disposable local devices with synthetic data. Run one probe at a
time. The network variant additionally needs Chrome, the installed frontend
Vite dependencies, Python 3 with websockets 12 and cryptography, and a
Playwright Core installation. Set PLAYWRIGHT_CORE to the absolute directory
containing its index.mjs. The existing local dashboard qualification cache
is the default. All tools and build artifacts must already be available
offline. Run from acceptance/media/native_peer.

```sh
env -i HOME="$HOME" PATH="$PATH" TMPDIR=/tmp GOPROXY=off CI=true \
  GRADLE_BIN="$GRADLE_BIN" JAVA_HOME="$JAVA_HOME" PLAYWRIGHT_CORE="$PLAYWRIGHT_CORE" \
  bash test/native/run.sh android network
env -i HOME="$HOME" PATH="$PATH" TMPDIR=/tmp GOPROXY=off CI=true \
  VPX_ARCHIVE="$VPX_ARCHIVE" PLAYWRIGHT_CORE="$PLAYWRIGHT_CORE" \
  bash test/native/run.sh ios network
```

The relay listens on an ephemeral IPv4 loopback port. Chrome loads an
actual page there and opens a WebSocket. The iOS simulator uses localhost.
Android uses an adb reverse mapping scoped to the new emulator, with a
loopback cleartext exception only in the generated network probe APK.
The test relay acts as its own ephemeral Ed25519 issuer. Only its public
verification key and port enter the Flutter build. Enrollment is synthetic
and accepts local test clients. Do not use real media or credentials.

The browser and mobile host negotiate fresh X25519 keys, check SDK membership
statements, and derive four HKDF lanes per epoch. The relay sees public
announcements, control messages and encrypted samples. Chrome WebCodecs
decodes the device's Opus and VP8 frames and encodes fresh return samples
for the mobile hardware or software decoder. A passing run requires all of
the following in one attempt.

1. Both endpoints decode both tracks in each of three epochs.
2. Rotation on the same sockets advances the cipher epoch. Both peers reject
   the prior encrypted frame. Duplicate video submission also terminates the
   mobile binding in epochs one and three.
3. While the second binding is live, the mobile peer seals a pending sample.
   Revocation closes both directions. The relay refuses the pending ciphertext
   and closes both sockets with code 4003. Chrome must see no additional data.
4. Both peers reconnect on fresh sockets with new keys. Both reject stale
   ciphertext before accepting the new media. The host, relay and browser
   must all produce the expected success receipts.

This exercises application-level encrypted WebSocket transport, simulated
membership and native codec callbacks. The Pion/SFU browser test is separate.
This probe does not qualify native WebRTC encoded streams, the private WRTC
fixture, real service membership withdrawal, device identity provisioning,
physical capture and playback, or long-running calls.
