#!/bin/bash
# ─────────────────────────────────────────────────────────────────────────────
# Superso Core — Notification Engine Build Verification
# Double-click this file in Finder to run, or: chmod +x build_notification.command && ./build_notification.command
# ─────────────────────────────────────────────────────────────────────────────

set -e

BACKEND_DIR="$(dirname "$0")/backend"

echo "──────────────────────────────────────────"
echo "  Superso Core — Build Verification"
echo "  Notification Engine + Full Backend"
echo "──────────────────────────────────────────"
echo ""

cd "$BACKEND_DIR"

echo "→ Running: go build ./..."
if go build ./...; then
  echo ""
  echo "✅  Build PASSED — zero errors"
else
  echo ""
  echo "❌  Build FAILED — see errors above"
  exit 1
fi

echo ""
echo "→ Running: go vet ./..."
if go vet ./...; then
  echo "✅  Vet PASSED"
else
  echo "⚠️   Vet produced warnings (non-fatal)"
fi

echo ""
echo "──────────────────────────────────────────"
echo "  All checks complete."
echo "──────────────────────────────────────────"
read -p "Press Enter to close..."
