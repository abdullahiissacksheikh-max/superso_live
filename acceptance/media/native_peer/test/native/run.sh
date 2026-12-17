#!/bin/bash
# Run from acceptance/media/native_peer. Fixtures use a freshly created simulator
# or emulator only. No provider, API server, device camera or microphone.
set -euo pipefail
umask 077
peer=$(cd "$(dirname "$0")/../.." && pwd)
cd "$peer"
out=$(cd ../../.. && pwd)/.run/finish/native
mkdir -p "$out"
job=$(mktemp -d "$out/probe.XXXXXXXX")
echo "Output: $job"
flutter_root=$(cd "$(dirname "$(command -v flutter)")/.." && pwd -P)
target_dart=probe
args=()
relay=
chrome=
pid=
cleanup() {
    if [[ -n "$pid" ]]; then kill "$pid" 2>/dev/null || true; wait "$pid" || true; fi
    if [[ -n "${sim:-}" ]]; then
        xcrun simctl shutdown "$sim" || true
        xcrun simctl delete "$sim"
    fi
    if [[ -n "$relay" ]]; then kill "$relay" 2>/dev/null || true; wait "$relay" || true; fi
    if [[ -n "$chrome" ]]; then kill "$chrome" 2>/dev/null || true; wait "$chrome" || true; fi
}
trap cleanup EXIT
if [[ "${2:-}" == network ]]; then
    target_dart=network
    export PLAYWRIGHT_CORE=${PLAYWRIGHT_CORE:-"$peer/../../../.run/core/browser/node_modules/playwright-core"}
    (cd "$job"; exec python3 -I "$peer/test/native/network.py") >"$job/relay.log" 2>&1 &
    relay=$!
    for i in {1..100}; do
        kill -0 "$relay"
        if [[ -s "$job/public.cfg" ]]; then break; fi
        sleep .1
    done
    read -r port issuer <"$job/public.cfg"
    args=("--dart-define=CODEC_PORT=$port" "--dart-define=CODEC_ISSUER=$issuer")
fi
launch_browser() {
    if [[ "$target_dart" == network ]]; then
        node "$peer/test/native/browser.mjs" "$port" "$issuer" >browser.log 2>&1 &
        chrome=$!
    fi
}
flutter build bundle --no-pub --debug --target=test/native/$target_dart.dart --asset-dir="$job/flutter_assets" "${args[@]+"${args[@]}"}"
cd "$job"
pass='PASS Opus VP8 Flutter authenticated decode and replay refusal'

if [[ "$target_dart" == network ]]; then pass='PASS mobile network rotation revocation and reconnect'; fi
case "${1:-}" in
ios)
    archive=${VPX_ARCHIVE:-$out/vpx.tar.gz}
    echo "1020f184046187baa2985dbde38e0691f49c44088bca7a1842b0236c6081dc0a  $archive" | shasum -a 256 -c -
    tar -xzf "$archive"
    vpx="$job/libvpx-1.17.0"
    sdk=$(xcrun --sdk iphonesimulator --show-sdk-path)
    target=arm64-apple-ios16.0-simulator
    (
        cd "$vpx"
        export CC="$(xcrun --sdk iphonesimulator --find clang)"
        export CFLAGS="-target $target -isysroot $sdk"
        export LDFLAGS="$CFLAGS"
        ./configure --target=generic-gnu --disable-vp9 --disable-examples --disable-tools \
          --disable-unit-tests --disable-docs --disable-webm-io --disable-libyuv \
          --disable-runtime-cpu-detect --enable-pic
        make -j4
    ) >vpx-build.log 2>&1
    flutter="$flutter_root/bin/cache/artifacts/engine/ios/Flutter.xcframework/ios-arm64_x86_64-simulator"
    mkdir -p Codec.app/Frameworks
    xcrun --sdk iphonesimulator clang -isysroot "$sdk" -target "$target" -Wall -Werror \
      -I "$vpx" -c "$peer/ios/PeerVP8.c" -o PeerVP8.o
    xcrun --sdk iphonesimulator swiftc -sdk "$sdk" -target "$target" -F "$flutter" \
      -import-objc-header "$peer/ios/PeerVP8.h" "$peer"/ios/*.swift PeerVP8.o "$vpx/libvpx.a" \
      "$peer/test/native/ios/Probe.swift" -Xlinker -rpath -Xlinker @executable_path/Frameworks -o Codec.app/Codec
    cp -R "$flutter/Flutter.framework" Codec.app/Frameworks/
    cp -R flutter_assets Codec.app/
    cp "$peer/test/native/ios/Info.plist" Codec.app/
    codesign --force --deep -s - Codec.app
    sim=$(xcrun simctl create "SupersoCodec-$$" com.apple.CoreSimulator.SimDeviceType.iPhone-16-Pro \
          com.apple.CoreSimulator.SimRuntime.iOS-18-5)
    xcrun simctl boot "$sim"
    xcrun simctl bootstatus "$sim" >boot.log
    xcrun simctl install "$sim" Codec.app
    launch_browser
    xcrun simctl launch --stdout="$job/stdout" --stderr="$job/stderr" "$sim" io.superso.media.codecprobe
    for i in {1..45}; do
        if grep -Fqx "$pass" stdout 2>/dev/null; then break; fi
        sleep 1
    done
    grep -E "^(Opus decoded|VP8 decoded|$pass)$" stdout >receipt
    ;;
android)
    export ANDROID_HOME=${ANDROID_HOME:-$HOME/Library/Android/sdk}
    export ANDROID_AVD_HOME="$job/avd"
    export PROBE_PEER="$peer"
    export PROBE_ENGINE="$(cat "$flutter_root/bin/cache/engine.stamp")"
    mkdir -p avd src/main/assets
    cp -R flutter_assets src/main/assets/
    cp "$peer"/test/native/android/{build.gradle,settings.gradle,gradle.properties} .
    cp "$peer/test/native/android/AndroidManifest.xml" src/main/
    if [[ "$target_dart" == network ]]; then
        mkdir -p src/main/res/xml
        cp "$peer/test/native/android/network_security_config.xml" src/main/res/xml/
        sed -i '' 's|<application |<uses-permission android:name="android.permission.INTERNET"/><application android:networkSecurityConfig="@xml/network_security_config" |' src/main/AndroidManifest.xml
    fi
    "${GRADLE_BIN:-gradle}" --max-workers=2 --offline assembleDebug >gradle.log 2>&1
    name="SupersoCodec$$"
    echo no | "$ANDROID_HOME/cmdline-tools/latest/bin/avdmanager" create avd -n "$name" \
      -k 'system-images;android-36;google_apis_playstore;arm64-v8a' >avd.log 2>&1
    emulatorPort=5652
    serial="emulator-$emulatorPort"
    adb="$ANDROID_HOME/platform-tools/adb"
    if "$adb" devices | grep -q "^$serial[[:space:]]"; then echo "Emulator port occupied"; exit 1; fi
    "$ANDROID_HOME/emulator/emulator" -avd "$name" -port "$emulatorPort" -no-snapshot -no-audio -no-window \
      -no-boot-anim -gpu swiftshader_indirect -camera-front none -camera-back none -dns-server 127.0.0.1 \
      -memory 2048 >emulator.log 2>&1 &
    pid=$!
    device() { "$adb" -s "$serial" "$@"; }
    for i in {1..180}; do
        kill -0 "$pid"
        if test "$(device shell getprop sys.boot_completed 2>/dev/null)" = 1; then break; fi
        sleep 1
    done
    test "$(device shell getprop sys.boot_completed)" = 1
    test "$(device emu avd name | head -1 | tr -d '\r')" = "$name"
    device install build/outputs/apk/debug/CodecProbe-debug.apk
    if [[ "$target_dart" == network ]]; then
        device reverse --no-rebind "tcp:$port" "tcp:$port"
    fi
    launch_browser
    device shell am start -n io.superso.media.codecprobe/io.superso.media.example.ProbeActivity
    for i in {1..45}; do
        device logcat -d -v raw -s CodecProbe:I | grep -E "^(Opus decoded|VP8 decoded|$pass)$" >receipt || true
        if grep -Fqx "$pass" receipt; then break; fi
        sleep 1
    done
    ;;
*) echo 'Expected ios or android'; exit 2 ;;
esac
if [[ "$target_dart" == network ]]; then
    grep -Fqx "$pass" receipt
    wait "$relay"
    relay=
    wait "$chrome"
    chrome=
    grep -Fqx 'PASS network rotation revocation and reconnect' relay.log
    grep -Fqx 'PASS browser WebCodecs Opus VP8, stale and revoked rejection, fresh reconnect' browser.log
    printf 'Opus decoded\nVP8 decoded\n%.0s' {1..3} >expected
    echo "$pass" >>expected
    cmp expected receipt
    cat relay.log browser.log
else
    printf 'Opus decoded\nVP8 decoded\n%s\n' "$pass" | cmp - receipt
fi
cat receipt
