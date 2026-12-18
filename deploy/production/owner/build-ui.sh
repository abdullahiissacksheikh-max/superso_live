#!/bin/bash
# Explicit clean owner entry only. No production access.
set -euo pipefail
umask 077
[[ $1 =~ ^[0-9a-f]{40}$ && ! -e "$2" && ! -L "$2" && $2 = /* ]]
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git archive "$1" frontend | tar xf - -C "$work"
cd "$work/frontend"
test -z "$(find . -name '.env*' ! -name '*.example' -print)"
clean(){ env -i HOME="$HOME" PATH="$PATH" npm_config_userconfig=/dev/null npm_config_globalconfig="$work/empty" npm_config_offline=true "$@"; }
clean npm ci --offline --ignore-scripts --no-audit --no-fund
clean npm run build:limited
test -s dist-limited/index.html
test -z "$(find dist-limited -type l -print)"
# React Router's URL parser uses a non-network base when window is absent.
# Match only its exact guarded expression. Keep rejecting configured local endpoints.
python3 -IB - <<'CHECK'
from pathlib import Path
import re
for path in Path('dist-limited').rglob('*'):
    if not path.is_file():continue
    data=path.read_text()
    if path.suffix=='.js':
        data=data.replace('let r=`http://localhost`;e&&(r=e.location.origin===`null`?e.location.href:e.location.origin),w(r,`No window.location.(origin|href) available to create URL`)', '',1)
    if re.search(r'https?://(api[.]superso[.]live|localhost|127[.]0[.]0[.]1)|/api/v1/(functions|storage)',data):
        raise SystemExit('Refusing unexpected endpoint')
CHECK
mv dist-limited "$2"
