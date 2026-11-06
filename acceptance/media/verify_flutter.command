#!/bin/bash
# Flutter-only verification (double-click in Finder): SDK analyze + tests +
# publish dry-run (no upload), then setup/analyze/build the Flutter
# acceptance participant for macOS. Log: acceptance/media/.run/flutter-<ts>.log
cd "$(dirname "$0")" || exit 1
. ./lib.sh
LOG="$RUN_DIR/flutter-$(date +%Y%m%d-%H%M%S).log"
{
  echo "=== $(date -u +%Y-%m-%dT%H:%M:%SZ) $(uname -a)"
  command -v flutter && flutter --version
  ./run_automated.sh --only flutter; echo "EXIT run_automated_flutter=$?"
  ./setup_flutter_participant.sh; echo "EXIT setup_flutter_participant=$?"
  echo "=== done $(date -u +%Y-%m-%dT%H:%M:%SZ)"
} >"$LOG" 2>&1
grep -E '^(PASS|FAIL|SKIPPED|WARN) |^EXIT|Built:' "$LOG"
echo "Full log: $LOG"
echo "Press any key to close..."
read -r -n 1
