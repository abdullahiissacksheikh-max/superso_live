#!/bin/bash

# ── Resolve the real path of this script, even when opened from Finder ─────────
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
BACKEND="$SCRIPT_DIR/backend"

# ── Augment PATH with every known Go installation location on macOS ─────────────
export PATH="\
/usr/local/go/bin:\
/opt/homebrew/bin:\
/opt/homebrew/opt/go/bin:\
/usr/local/bin:\
$HOME/go/bin:\
$HOME/.local/bin:\
$PATH"

echo "══════════════════════════════════════════════════════"
echo "  Superso Core — Media Engine Dependency Resolution"
echo "══════════════════════════════════════════════════════"
echo ""

# ── 1. Verify Go is installed ───────────────────────────────────────────────────
if ! command -v go &>/dev/null; then
  echo "ERROR: 'go' not found in PATH."
  echo ""
  echo "Searched:"
  echo "  /usr/local/go/bin/go"
  echo "  /opt/homebrew/bin/go"
  echo "  /opt/homebrew/opt/go/bin/go"
  echo "  $HOME/go/bin/go"
  echo ""
  echo "Install Go from https://go.dev/dl/ and re-run this script."
  echo ""
  read -rp "Press Enter to close..." _
  exit 1
fi

GO_VERSION=$(go version)
GO_BIN=$(which go)
echo "✓ Go found: $GO_VERSION"
echo "  Binary:  $GO_BIN"
echo ""

# ── 2. Change into backend directory ───────────────────────────────────────────
if [ ! -d "$BACKEND" ]; then
  echo "ERROR: backend directory not found at: $BACKEND"
  read -rp "Press Enter to close..." _
  exit 1
fi

cd "$BACKEND"
echo "Working in: $(pwd)"
echo ""

# ── 3. Verify go.mod exists ─────────────────────────────────────────────────────
if [ ! -f "go.mod" ]; then
  echo "ERROR: go.mod not found in backend directory."
  read -rp "Press Enter to close..." _
  exit 1
fi

echo "── go.mod found ──────────────────────────────────────────────────────────"
grep "^module" go.mod
echo ""

# ── 4. Download pion/webrtc and all transitive dependencies ────────────────────
echo "── go get github.com/pion/webrtc/v3@v3.2.40 ─────────────────────────────"
if GONOSUMDB="*" go get github.com/pion/webrtc/v3@v3.2.40 2>&1; then
  echo "✓ pion/webrtc/v3@v3.2.40 resolved"
else
  GET_EXIT=$?
  echo "✗ go get failed (exit $GET_EXIT)"
  echo ""
  echo "Trying without GONOSUMDB override..."
  if go get github.com/pion/webrtc/v3@v3.2.40 2>&1; then
    echo "✓ pion/webrtc/v3@v3.2.40 resolved (second attempt)"
  else
    echo "✗ go get failed on both attempts."
    echo "  Check your internet connection and try again."
    read -rp "Press Enter to close..." _
    exit 1
  fi
fi
echo ""

# ── 5. Tidy — resolves all indirect deps and populates go.sum ──────────────────
echo "── go mod tidy ───────────────────────────────────────────────────────────"
if GONOSUMDB="*" go mod tidy -v 2>&1; then
  echo "✓ go mod tidy succeeded"
else
  TIDY_EXIT=$?
  echo "✗ go mod tidy failed (exit $TIDY_EXIT)"
  echo ""
  echo "Retrying without GONOSUMDB override..."
  if go mod tidy -v 2>&1; then
    echo "✓ go mod tidy succeeded (second attempt)"
  else
    echo "✗ go mod tidy failed on both attempts."
    read -rp "Press Enter to close..." _
    exit $TIDY_EXIT
  fi
fi
echo ""

# ── 6. Build the entire backend ─────────────────────────────────────────────────
echo "── go build ./... ────────────────────────────────────────────────────────"
BUILD_OUTPUT=$(go build ./... 2>&1)
BUILD_EXIT=$?
if [ $BUILD_EXIT -eq 0 ]; then
  echo "✓ go build ./... — SUCCEEDED"
else
  echo "✗ go build ./... — FAILED (exit $BUILD_EXIT)"
  echo ""
  echo "$BUILD_OUTPUT"
  echo ""
  read -rp "Press Enter to close..." _
  exit $BUILD_EXIT
fi
echo ""

# ── 7. Verify binary entry point compiles ──────────────────────────────────────
echo "── go vet ./... ──────────────────────────────────────────────────────────"
VET_OUTPUT=$(go vet ./... 2>&1)
VET_EXIT=$?
if [ $VET_EXIT -eq 0 ]; then
  echo "✓ go vet ./... — PASSED"
else
  echo "⚠  go vet reported issues (non-fatal):"
  echo "$VET_OUTPUT"
fi
echo ""

# ── 8. Summary ──────────────────────────────────────────────────────────────────
echo "══════════════════════════════════════════════════════"
echo "  ALL STEPS COMPLETE"
echo "  ✓ pion/webrtc/v3 and all transitive deps resolved"
echo "  ✓ go.mod and go.sum updated"
echo "  ✓ Backend compiles with zero errors"
echo "══════════════════════════════════════════════════════"
echo ""
echo "Start the backend with:"
echo "  cd backend && go run cmd/api/main.go"
echo ""
read -rp "Press Enter to close..." _
