#!/bin/bash
# Only inside the private rehearsal. Temporary key tests mechanics and confers no approval.
set -euo pipefail
umask 077
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
rev=$1
archive=$2
inventory=$3
here=$(cd "$(dirname "$0")" && pwd)
openssl genrsa -out "$dir/key" 2048 >/dev/null 2>&1
openssl rsa -in "$dir/key" -pubout -out "$dir/pub" >/dev/null 2>&1
printf 'superso-protected-staging-smoke-v1\n%s\n%s\n%s\n' "$rev" "$(sha256sum "$archive"|cut -d' ' -f1)" "$(sha256sum "$inventory"|cut -d' ' -f1)" >"$dir/input"
openssl dgst -sha256 -sign "$dir/key" -out "$dir/proof" "$dir/input"
python3 -I "$here/verify.py" "$rev" "$archive" "$inventory" "$dir/pub" "$dir/proof"
forged="$dir/altered"
cp "$inventory" "$forged"
echo 'extra' >>"$forged"
if python3 -I "$here/verify.py" "$rev" "$archive" "$forged" "$dir/pub" "$dir/proof" >/dev/null 2>&1;then exit 1;fi
echo 'rehearsal only, altered manifest refused'
