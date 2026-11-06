#!/bin/bash
# ─────────────────────────────────────────────────────────────────────────────
# Superso Core — Flutter SDK (superso_flutter_sdk 0.5.0) verification
# Double-click in Finder. Read-only for sources: runs pub get, analyze, test.
# Does NOT format, publish, or modify lib/ or test/.
# Full log: superso_flutter_sdk/.verify_logs/flutter_verify.log
# ─────────────────────────────────────────────────────────────────────────────

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PKG="$SCRIPT_DIR/superso_flutter_sdk"
LOGDIR="$PKG/.verify_logs"
LOG="$LOGDIR/flutter_verify.log"
mkdir -p "$LOGDIR"

export PATH="\
$HOME/flutter/bin:\
$HOME/development/flutter/bin:\
$HOME/dev/flutter/bin:\
$HOME/src/flutter/bin:\
$HOME/fvm/default/bin:\
$HOME/.fvm/default/bin:\
$HOME/.pub-cache/bin:\
/opt/homebrew/bin:\
/opt/homebrew/Caskroom/flutter/latest/flutter/bin:\
/usr/local/bin:\
/usr/local/flutter/bin:\
$PATH"

{
  echo "=== superso_flutter_sdk verification — $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "host: $(uname -a)"
  if ! command -v flutter >/dev/null 2>&1; then
    echo "RESULT flutter_found=NO"
    echo "flutter not found on PATH: $PATH"
    exit 0
  fi
  echo "flutter: $(command -v flutter)"
  cd "$PKG" || exit 1

  echo; echo "### flutter --version"; flutter --version 2>&1
  echo; echo "### flutter pub get"; flutter pub get 2>&1; echo "EXIT pub_get=$?"
  echo; echo "### dart analyze lib test"; dart analyze lib test 2>&1; echo "EXIT dart_analyze=$?"
  echo; echo "### flutter analyze --no-pub"; flutter analyze --no-pub 2>&1; echo "EXIT flutter_analyze=$?"
  echo; echo "### flutter test --no-pub --reporter expanded"; flutter test --no-pub --reporter expanded 2>&1; echo "EXIT flutter_test=$?"
  echo; echo "### flutter pub publish --dry-run (no upload)"; flutter pub publish --dry-run 2>&1; echo "EXIT publish_dry_run=$?"
  echo; echo "=== done $(date -u +%Y-%m-%dT%H:%M:%SZ)"
} > "$LOG" 2>&1

grep -E '^(RESULT|EXIT|flutter:)' "$LOG"
echo
echo "Full log: $LOG"
echo "Press any key to close..."
read -n 1
