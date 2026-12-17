#!/usr/bin/env bash
# Run the Go toolchain for this project with default cgo flags.
#
# Superso links no system OCR or image libraries, but CGO_* variables exported
# by a shell profile or `go env -w` for other projects are applied to every cgo
# package here too, and break linking once their versioned paths go stale.
# Explicit defaults override both, without touching either.
#
# Usage: local/go.sh test ./...      (run from any directory inside backend/)
set -euo pipefail
export CGO_CFLAGS="-O2 -g" CGO_CPPFLAGS="" CGO_CXXFLAGS="-O2 -g" CGO_LDFLAGS="-O2 -g"
# Do not propagate provider credentials to normal test binaries or their
# children. An approved provider run is a single explicit package invocation.
# Go accepts a leading -C and may invoke nested test binaries.
if [[ " $* " == *" test "* ]]; then
  unset LIVE_PROVIDERS DEEPSEEK_API_KEY DEEPSEEK_MODEL CLOUD_NAME UPLOAD_PRESET
  scope=local
  if [[ "$#" == 10 && "$1" == test && "$2" == -count=1 && "$3" == -timeout && "$4" == 60s && "$5" == -v && "$7" == -run && "$9" == -args ]]; then
    if [[ "$6" == ./internal/modules/ai/client && "$8" == '^TestDeepSeek(HealthCheck|MeetingSummary)$' && "${10}" == -approved-deepseek-test ]]; then
      scope=ai
    elif [[ "$6" == ./internal/modules/media/service && "$8" == '^TestATVoiceSandboxDial$' && "${10}" == -approved-voice-test ]]; then
      scope=voice
    fi
  fi
  if [[ "$scope" != ai ]]; then unset API_KEY GPT_MODEL; fi
  if [[ "$scope" != voice ]]; then
    unset AFRICAS_TALKING_API_KEY AFRICAS_TALKING_USERNAME AFRICAS_TALKING_CALLER_ID AFRICAS_TALKING_SANDBOX
  fi
  if [[ "$scope" != local ]]; then
    unset GOFLAGS
    export GOENV=off GOPROXY=off
  fi
fi
exec go "$@"
