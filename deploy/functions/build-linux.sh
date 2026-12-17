#!/bin/sh
# Offline cross-build. Never start guest executables or install services.
set -eu
umask 077
[ "$#" = 1 ] || exit 64
case "$1" in /*) ;; *) exit 64;; esac
out=$1
cd "$(dirname "$0")/../../backend"
mkdir "$out" || exit 73
export CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 GOPROXY=off GOWORK=off GOFLAGS=-mod=readonly
export GOTOOLCHAIN="$(go env GOVERSION)"
for cmd in functions-gateway functions-authority functions-fixture functions-worker functions-launcher functions-guest-agent functions-guest-builder functions-guest-unpack; do
  go build -trimpath -buildvcs=false -o "$out/$cmd" "./cmd/$cmd"
done
cd "$out"
if command -v sha256sum >/dev/null 2>&1; then
  sha256sum functions-* >SHA256SUMS
else
  shasum -a 256 functions-* >SHA256SUMS
fi
go version >TOOLCHAIN
