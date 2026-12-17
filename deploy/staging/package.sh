#!/bin/bash
# Assemble immutable input in an unprivileged workspace. Never install it here.
set -euo pipefail
umask 077
rev=$1
[[ "$rev" =~ ^[0-9a-f]{40}$ && "$(basename "$PWD")" = "$rev" ]]
test "$(git -C source rev-parse HEAD)" = "$rev"
test -z "$(git -C source status --porcelain)"
test "$(cat bin/REVISION)" = "$rev"
(cd bin; sha256sum --quiet -c SHA256SUMS)
test -z "$(find inputs5 bin -type l -print)"
d=$(mktemp -d "$PWD/out.XXXXXXXX")
mkdir -p "$d/payload/units" "$d/check"
for f in api index-worker media-worker migrate functions-worker functions-authority functions-guest-agent functions-guest-builder functions-guest-unpack functions-gateway functions-launcher;do
  go version -m "bin/$f" |grep -F "vcs.revision=$rev" >/dev/null
  go version -m "bin/$f" |grep -F 'vcs.modified=false' >/dev/null
  install -m 0755 "bin/$f" "$d/payload/$f"
done
install -m 0644 bin/REVISION inputs5/{health.py,stage.conf} "$d/payload/"
install -m 0644 inputs5/*.service inputs5/*.timer "$d/payload/units/"
test -z "$(find inputs5/dashboard ! -type d ! -type f -print)"
cp -R inputs5/dashboard "$d/payload/"
find "$d/payload" -type d -exec chmod 0755 {} +
find "$d/payload/dashboard" -type f -exec chmod 0644 {} +
test -s "$d/payload/dashboard/index.html"
test -z "$(find "$d/payload" -name '.*' -print)"
test -z "$(find "$d/payload" -type f ! -links 1 -print)"
if grep -rqF 'https://api.superso.live' "$d/payload/dashboard";then exit 1;fi
# Verify candidate binaries before privileged installation using a temporary path.
for f in "$d/payload/units/"*;do
  sed "s@/opt/superso-staging/releases/$rev@$d/payload@g" "$f" >"$d/check/$(basename "$f")"
done
SYSTEMD_UNIT_PATH="$d/check:" systemd-analyze verify --man=no "$d/check/"*
(cd "$d/payload"
 find . -type f -print0 |LC_ALL=C sort -z|xargs -0 sha256sum >../inventory
 tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -cf - . | gzip -n >../candidate.tar.gz
 sha256sum --quiet -c ../inventory)
(cd "$d";sha256sum candidate.tar.gz inventory >SHA256SUMS;cat SHA256SUMS)
basename "$d"
