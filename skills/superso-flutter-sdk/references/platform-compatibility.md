# Platform compatibility

The manifest requires Flutter and uses `package:http` and `web_socket_channel` for portable HTTP and socket transports. No source under the shipped `lib/` imports `dart:io` or platform plugins directly. Use bytes and a filename for storage upload across native and web targets. Browser CORS, secure origins and network policies still apply to the application's configured services.

The SDK provides WebRTC signaling and state helpers. The host app supplies its own WebRTC plugin, peer connection, capture sources, device permissions, audio routing and track disposal. Configure platform permissions for the selected plugin. The [media guides](media.md) describe where capture and signaling meet. No real browser, device permissions or native media exchange were exercised in this skill audit.

Current toolchain evidence is recorded in [0.7.0 verification](../evaluations/verification-0.7.0.md); older platform reports are historical. Native loopback fixtures use `dart:io` in tests only. The declared minimum toolchain and other targets require their own build and integration verification. See [audit scope](../evaluations/limitations.md).
