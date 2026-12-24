#!/usr/bin/env bash
# Reproduce from pub.dev and isolated local Flutter mocks.
set -euo pipefail
skill="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
if [[ $# -ne 1 ]]; then
  echo "Usage: verify.sh NEW_SCRATCH_DIRECTORY (within your authorized workspace)" >&2
  exit 2
fi
mkdir -- "$1"
scratch="$(cd "$1" && pwd)"
cd "$scratch"
python3 "$skill/scripts/acquire.py" 0.8.0 source
python3 - "$skill" <<'COPY'
import shutil
import sys
shutil.copytree(sys.argv[1], 'skill', ignore=shutil.ignore_patterns(
    '.dart_tool', 'build', '__pycache__', '.flutter-plugins-dependencies', '.DS_Store'))
COPY
cd skill
python3 - <<'PY'
import json
from pathlib import Path
published = json.loads(Path('../source/provenance.json').read_text())
pinned = json.loads(Path('inventories/provenance.json').read_text())
for key in ('archiveUrl', 'sha256', 'pubspec', 'files'):
    assert published[key] == pinned[key], key
assert pinned['sha256'] in Path('examples/pubspec.lock').read_text()
PY
dart --version
flutter --version
cd scripts/inventory_tool
dart pub get --enforce-lockfile
dart format --output=none --set-exit-if-changed bin
dart analyze
dart run bin/extract.dart "$scratch/source/package" ../../inventories
cd ../..
python3 scripts/render.py
python3 scripts/aggregate-events.py
python3 scripts/render-media-events.py
python3 scripts/report-coverage.py
python3 scripts/bridge.py
diff -q "$skill/evaluations/coverage-report.md" evaluations/coverage-report.md


for file in inventories/*.json; do
  diff -q "$skill/$file" "$file"
done
diff -rq "$skill/references" references
python3 scripts/audit.py
cd examples
flutter pub get --enforce-lockfile
dart format lib/routes
diff -rq "$skill/examples/lib/routes" lib/routes
dart format --output=none --set-exit-if-changed lib test
flutter analyze --no-pub
flutter test --no-pub --reporter expanded
cp -R "$scratch/source/package/test" published_tests
# 0.8.0 publisher tests read fixtures relative to the working directory (test/fixtures/...).
if [[ -d published_tests/fixtures ]]; then mkdir -p test/fixtures && cp -R published_tests/fixtures/. test/fixtures/; fi
flutter test --no-pub --reporter expanded published_tests
cd "$scratch/skill/evaluations/acceptance-fixture"
flutter pub get --enforce-lockfile
dart format --output=none --set-exit-if-changed lib test
flutter analyze --no-pub
flutter test --no-pub --reporter expanded
