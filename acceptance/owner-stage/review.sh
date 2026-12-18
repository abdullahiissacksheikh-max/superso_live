#!/bin/bash
# Offline, local review only. No installation, networking, signing or service start.
set -euo pipefail
umask 077
cd "$(dirname "$0")/../.."
rev=$(git rev-parse --verify HEAD)
[[ $rev =~ ^[a-f0-9]{40}$ ]]
test -z "$(git status --porcelain)"
work="$PWD/.run/owner-review-$rev"
test ! -e "$work"
mkdir -p .run
mkdir -m 0700 "$work"
clean() { env -i HOME="$HOME" PATH="$PATH" GOENV=off GOPROXY=off GOTOOLCHAIN=go1.25.0 "$@"; }
clean python3 -IB acceptance/owner-stage/test_profile.py
mkdir "$work/payload"
(cd backend; clean env CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=true -mod=readonly -o "$work/payload/api" ./cmd/api)
clean go version -m "$work/payload/api" >"$work/build-info"
for value in "vcs.revision=$rev" vcs.modified=false GOOS=linux GOARCH=amd64 CGO_ENABLED=0; do
  grep -Fqx $'\tbuild\t'"$value" "$work/build-info"
done
clean bash deploy/staging/dashboard.sh "$rev" "$work/payload/dashboard"
test "$rev" = "$(git rev-parse HEAD)"
test -z "$(git status --porcelain)"
clean python3 -IB acceptance/owner-stage/render_profile.py "$rev" "$work/payload" "$work/draft"
clean python3 -IB acceptance/owner-stage/render_profile.py "$rev" "$work/payload" "$work/repeat"
diff -r "$work/draft" "$work/repeat"
clean env OWNER_REVIEW_CONF="$work/draft/owner.conf.review" python3 -IB acceptance/owner-stage/test_profile.py Profile.test_nginx_syntax
(cd "$work"; shasum -a 256 draft/* payload/api payload/dashboard/index.html >SHA256SUMS
 shasum -a 256 -c SHA256SUMS)
echo "Review only $rev"
