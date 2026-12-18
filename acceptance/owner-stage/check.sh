#!/bin/bash
# Run in a clean private candidate clone, never in a deployed application.
set -euo pipefail
umask 077
cd "$(dirname "$0")/../.."
test "$(uname -s)" = Darwin
rev=$(git rev-parse HEAD)
test -z "$(git status --porcelain)"
work="$PWD/.run/owner"
test ! -e "$work"
mkdir -p "$work"
env -i HOME="$HOME" PATH="$PATH" npm install --prefix "$work" --offline --ignore-scripts --no-audit --no-fund playwright@1.65.1
bash deploy/staging/dashboard.sh "$rev" "$work/dashboard"
bash deploy/production/owner/build-ui.sh "$rev" "$work/limited"
for target in api migrate media-worker; do
  (cd backend && env -i HOME="$HOME" PATH="$PATH" GOPROXY=off go build -mod=readonly -trimpath -o "$work/$target" "./cmd/$target")
done
if env -i PATH="$PATH" SUPERSO_LIMITED_SERVICE=owner-access "$work/media-worker" --check 2>"$work/worker-denial.log"; then
  exit 1
fi
grep -q 'limited service mode excludes Media workers' "$work/worker-denial.log"
test "$rev" = "$(git rev-parse HEAD)"
test -z "$(git status --porcelain)"
printf 'Candidate %s\n' "$rev"
shasum -a 256 "$work"/{api,migrate,dashboard/index.html}
env -i PATH="$PATH" HOME="$HOME" python3 -I acceptance/owner-stage/run.py
