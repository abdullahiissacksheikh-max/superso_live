#!/usr/bin/env bash
# Generates the macOS platform folder for the Flutter acceptance participant
# (lib/main.dart and pubspec.yaml are kept), grants camera / microphone /
# network entitlements, then analyzes and builds it.
#
#   acceptance/media/setup_flutter_participant.sh          # setup + analyze + build
#   acceptance/media/setup_flutter_participant.sh --run    # …then run it on macOS
set -u
. "$(dirname "$0")/lib.sh"
APP="$ACC_DIR/flutter_participant"
command -v flutter >/dev/null || { err "flutter not on PATH"; exit 1; }
cd "$APP" || exit 1

head1 "flutter create (macOS platform files only; existing lib/ and pubspec.yaml are kept)"
if [ ! -d macos ]; then
  flutter create --platforms=macos --project-name superso_media_participant --org io.superso.acceptance . || exit 1
else ok "macos/ already exists"; fi

head1 "Entitlements and usage descriptions"
PB=/usr/libexec/PlistBuddy
for ent in macos/Runner/DebugProfile.entitlements macos/Runner/Release.entitlements; do
  for key in com.apple.security.device.camera com.apple.security.device.audio-input com.apple.security.network.client com.apple.security.network.server; do
    "$PB" -c "Add :$key bool true" "$ent" 2>/dev/null || "$PB" -c "Set :$key true" "$ent"
  done
  ok "$ent"
done
INFO=macos/Runner/Info.plist
"$PB" -c "Add :NSCameraUsageDescription string 'Superso Media acceptance test publishes your camera.'" "$INFO" 2>/dev/null || true
"$PB" -c "Add :NSMicrophoneUsageDescription string 'Superso Media acceptance test publishes your microphone.'" "$INFO" 2>/dev/null || true
ok "$INFO"

head1 "pub get / analyze / build"
flutter pub get || exit 1
flutter analyze --no-fatal-infos || exit 1
flutter test || exit 1
flutter build macos --debug || exit 1
ok "Built: $APP/build/macos/Build/Products/Debug/superso_media_participant.app"

if [ "${1:-}" = "--run" ]; then
  head1 "flutter run -d macos"
  flutter run -d macos
fi
