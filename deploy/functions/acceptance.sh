#!/bin/sh
# Offline only. Supply the independently verified SHA256SUMS digest.
set -eu
umask 077
[ "$#" -ge 3 ] || exit 64
mode=$1
bin=$2
pin=$3
shift 3
case "$bin" in /*) ;; *) exit 64;; esac
hash() {
  if command -v sha256sum >/dev/null; then sha256sum "$@"
  else shasum -a 256 "$@"
  fi
}
(
 cd "$bin"
 [ "${#pin}" = 64 ] && [ "$(hash SHA256SUMS | cut -d ' ' -f1)" = "$pin" ] || exit 65
 grep -Eq '^[0-9a-f]{64}  functions-fixture$' SHA256SUMS || exit 65
 hash -c SHA256SUMS >&2
)
case "$mode" in
 prepare)
  [ "$#" = 2 ] || exit 64
  case "$2" in /*) ;; *) exit 64;; esac
  mkdir "$2"
  "$bin/functions-fixture" source "$1" >"$2/source.zip"
  "$bin/functions-fixture" input >"$2/input.json"
  (cd "$2"; hash source.zip input.json >SHA256SUMS)
  ;;
 check)
  [ "$#" = 6 ] || exit 64
  challenge=$(python3 -I -c 'import json,sys
with open(sys.argv[1],"rb") as f:
 v=json.loads(f.read(1025))
 if f.read(1) or list(v)!=["challenge"] or not isinstance(v["challenge"],str): sys.exit(65)
 print(v["challenge"])' "$1")
  "$bin/functions-fixture" check "$challenge" "$2" "$3" "$4" "$5" <"$6"
  ;;
 *) exit 64;;
esac
