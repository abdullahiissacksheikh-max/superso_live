#!/usr/bin/env bash
# Offline: supplied extracted published package and existing TypeScript installation only.
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
package="$(cd "${1:?Usage: verify.sh extracted-package typescript-package disposable-output}" && pwd)"
typescript="$(cd "${2:?Supply existing TypeScript package directory}" && pwd)"
scratch="${3:?Supply an empty disposable output directory}"
mkdir -p "$scratch"
scratch="$(cd "$scratch" && pwd)"
if [[ -e "$scratch/skill" || -e "$scratch/node_modules" ]]; then echo 'Output must be fresh' >&2; exit 1; fi
mkdir -p "$scratch/node_modules"
ln -s "$package" "$scratch/node_modules/supersosdk"
ln -s "$typescript" "$scratch/node_modules/typescript"
cp -R "$here" "$scratch/skill"
cd "$scratch"
printf '%s\n' '{"type":"module"}' > package.json
python3 - "$package" "$here/inventories/package.json" <<'PYVERIFY'
import sys,json,hashlib
from pathlib import Path
package=Path(sys.argv[1]); expected=json.loads(Path(sys.argv[2]).read_text())
actual=json.loads((package/'package.json').read_text())
assert (actual['name'],actual['version'])==('supersosdk','0.8.0')
assert len([p for p in package.rglob('*') if p.is_file()])==len(expected['files'])
for row in expected['files']:
 data=(package/row['path']).read_bytes()
 assert len(data)==row['size'] and hashlib.sha256(data).hexdigest()==row['sha256'],row['path']
print('PASS: exact published package identity and all extracted file hashes')
PYVERIFY
node skill/scripts/extract.mjs "$package" regenerated
for f in public-exports public-methods runtime-interface-callables types configuration http-candidates http-endpoints transport-call-sites declaration-diagnostics subpaths deep-only; do
 diff -q "skill/inventories/$f.json" "regenerated/$f.json"
done
node skill/scripts/render-catalogs.mjs
node skill/scripts/render-coverage.mjs
for f in coverage-manifest; do diff -q "$here/inventories/$f.json" "skill/inventories/$f.json"; done
diff -q "$here/references/callable-examples.md" skill/references/callable-examples.md
node skill/scripts/reconcile-events.mjs
node skill/scripts/coverage-audit.mjs
python3 skill/scripts/check-links.py
python3 skill/scripts/scan-fixtures.py
node skill/scripts/render-media-recipes.mjs
node skill/scripts/render-media-events.mjs
diff -q "$here/references/media-events.md" skill/references/media-events.md
find skill/examples skill/scripts -name '*.ts' -print0 | xargs -0 "$typescript/bin/tsc" --strict --noEmit --target ES2022 --module NodeNext --lib ES2022,DOM
find skill/scripts \( -name '*mock*.mjs' -o -name 'verify-media-signaling.mjs' \) -print0 | xargs -0 node --test
