#!/bin/bash
# R1 storage release: owner dashboard static build (ENG-048, agent 04).
# Same mechanism as .run/eng048/ui-storage2/ui-deploy.sh: copy the verified build to a new
# release directory and switch the two `root` lines of the superso-maintenance site.
# The previous directory is kept; rollback switches back. Static files only: no API,
# unit, nft or database change.
#
# Running it is a Production change: it needs the owner's R1 authorization. Root on vmi3850216.
#
# Usage: r1_ui_deploy.sh [--dry-run] <preflight|apply|verify|rollback>
#   preflight  read-only: site serves 3b1b400-ui-storage2; staged build matches manifest ecc6347b
#   apply      install the new directory, switch nginx, nginx -t, reload, watchdog check; restore on failure
#   verify     read-only: site serves the R1 directory and its files match the manifest
#   rollback   switch the site back to 3b1b400-ui-storage2 (R1 directory kept)
# --dry-run prints the plan and exits; it needs no root and touches nothing.

set -Eeuo pipefail
umask 022

readonly HOST=vmi3850216
readonly OLD_REV=3b1b40010ebc0d70bad5cfe122edcffceaae843c
readonly NEW_REV=bf98b84c5edb28744bd4ef2b308cae6fd1699f22
readonly OLD=/opt/superso/owner/$OLD_REV-ui-storage2/public
readonly DIR=/opt/superso/owner/$NEW_REV-ui-r1
readonly NEW=$DIR/public
readonly SITE=/etc/nginx/sites-available/superso-maintenance
readonly STAGE_DIST=/var/lib/superso-r1-stage/dist
readonly STAGE_MANIFEST=/var/lib/superso-r1-stage/dist.sha256
readonly MANIFEST_SHA=ecc6347b59682944f2b1c482139e3f7dc61b95a2495dd4433aa00ef56022fa67
readonly STATE=/root/superso-r1
readonly WATCH=/usr/local/libexec/superso-owner-watch
readonly WATCH_SHA=0c44053befaa3d0ea102e3ce1fc1d7ef7abf93470bccb34de6926f5a8e3df03e      # watch v2 (trust3a)
readonly REFRESH=/usr/local/libexec/superso-owner-refresh
readonly REFRESH_SHA=211d538c98cb09a3fb96c832ed0e810b372a6af5fd85b58e08f258df97f09ea0    # refresh v2 (trust3a)
readonly LOCKS=(/opt/superso/.release.lock /opt/superso-staging/.release.lock)
TS=$(date -u +%Y%m%dT%H%M%SZ)
readonly TS

# ---------------------------------------------------------------- pure helpers (self-tested)
log(){ printf '[r1-ui %s] %s\n' "$(date -u +%H:%M:%SZ)" "$*"; }
die(){ printf '[r1-ui %s] FAIL: %s\n' "$(date -u +%H:%M:%SZ)" "$*" >&2; exit 1; }
need(){ local m=$1; shift; if "$@"; then log "ok: $m"; else die "$m"; fi; }
sha_file(){
  if command -v sha256sum >/dev/null 2>&1; then sha256sum -- "$1" | cut -c1-64
  else shasum -a 256 -- "$1" | cut -c1-64; fi
}
minute_blocked(){ case $1 in 0[4-9]|3[4-9]) return 0;; *) return 1;; esac; }
# verify_dist DIR MANIFEST EXPECTED_SHA: manifest sha matches; every listed file matches;
# the directory holds exactly the listed files (no extras, no symlinks).
verify_dist(){
  local dir=$1 man=$2 want=$3 line sum path listed have
  [ -f "$man" ] && [ ! -L "$man" ] || return 1
  [ "$(sha_file "$man")" = "$want" ] || return 1
  [ -d "$dir" ] && [ ! -L "$dir" ] || return 1
  [ -z "$(find "$dir" -type l -print)" ] || return 1
  while IFS= read -r line; do
    sum=${line%%  *}; path=${line#*  }
    [[ $sum =~ ^[0-9a-f]{64}$ && $path == ./* && $path != *..* ]] || return 1
    [ -f "$dir/$path" ] || return 1
    [ "$(sha_file "$dir/$path")" = "$sum" ] || return 1
  done < "$man"
  listed=$(sed 's/^[0-9a-f]\{64\}  //' "$man" | sort)
  have=$(cd "$dir" && find . -type f | sort)
  [ "$listed" = "$have" ]
}
# swap_root FILE FROM TO OUT: OUT = FILE with exactly two "root FROM;" lines changed to
# "root TO;", nothing else changed (reverse substitution reproduces FILE).
swap_root(){
  local file=$1 from=$2 to=$3 out=$4
  [ "$(grep -cF "root $from;" -- "$file" || true)" = 2 ] || return 1
  [ "$(grep -cF "root $to;" -- "$file" || true)" = 0 ] || return 1
  sed "s#root $from;#root $to;#g" "$file" > "$out"
  [ "$(grep -cF "root $to;" -- "$out" || true)" = 2 ] || return 1
  [ "$(sed "s#root $to;#root $from;#g" "$out")" = "$(cat -- "$file")" ]
}

# ---------------------------------------------------------------- host helpers
require_root(){ [ "$(id -u)" = 0 ] || die "run as root"; [ "$(hostname)" = "$HOST" ] || die "host is not $HOST"; }
take_locks(){
  local fd=9 l
  for l in "${LOCKS[@]}"; do
    [ -f "$l" ] || die "missing release lock $l"
    eval "exec $fd<\"\$l\""
    flock -w 30 "$fd" || die "release lock busy: $l"
    fd=$((fd-1))
  done
}
wait_window(){
  for _ in $(seq 1 40); do minute_blocked "$(date -u +%M)" || return 0; log "waiting: CRL timer window"; sleep 15 8>&- 9>&-; done
  die "still inside the CRL timer window"
}
sha_ok(){ [[ $2 =~ ^[0-9a-f]{64}$ ]] && [ -f "$1" ] && [ ! -L "$1" ] && [ "$(sha_file "$1")" = "$2" ]; }
watch_check(){
  sha_ok "$WATCH" "$WATCH_SHA" || { log "superso-owner-watch is not the pinned v2"; return 1; }
  sha_ok "$REFRESH" "$REFRESH_SHA" || { log "superso-owner-refresh is not the pinned v2"; return 1; }
  python3 -I -c "exec(open('$WATCH').read().split(\"if __name__=='__main__':\")[0]); check()"
}
www_can_read(){ runuser -u www-data -- test -r "$1/index.html"; }
serves(){ [ "$(grep -cF "root $1;" -- "$SITE" || true)" = 2 ]; }
switch_site(){  # FROM TO
  local work=$STATE/ui-$TS
  install -d -m 0700 "$STATE" "$work"
  cp -p "$SITE" "$work/site.prior"
  sha_file "$work/site.prior" > "$work/site.prior.sha256"
  need "site rewrite changes exactly the two root lines" swap_root "$work/site.prior" "$1" "$2" "$work/site.next"
  install -m 0644 "$work/site.next" "$SITE"
  if ! nginx -t 2>/dev/null; then install -m 0644 "$work/site.prior" "$SITE"; die "nginx -t failed; site restored"; fi
  if ! systemctl reload nginx; then
    install -m 0644 "$work/site.prior" "$SITE"; { nginx -t 2>/dev/null && systemctl reload nginx; } || log "WARNING: reload after restore failed"
    die "nginx reload failed; site restored to $1"
  fi
  sleep 2 8>&- 9>&-
  if ! watch_check; then
    install -m 0644 "$work/site.prior" "$SITE"; { nginx -t 2>/dev/null && systemctl reload nginx; } || log "WARNING: reload after restore failed"
    die "watchdog check failed; site restored to $1"
  fi
  log "site now serves $2 (prior copy: $work/site.prior)"
}

# ---------------------------------------------------------------- commands
do_preflight(){
  require_root
  need "site serves $OLD (2 root lines)" serves "$OLD"
  need "previous directory present" test -f "$OLD/index.html"
  need "staged build matches manifest $MANIFEST_SHA" verify_dist "$STAGE_DIST" "$STAGE_MANIFEST" "$MANIFEST_SHA"
  if [ -e "$DIR" ]; then need "existing R1 UI directory matches manifest" verify_dist "$NEW" "$STAGE_MANIFEST" "$MANIFEST_SHA"; fi
  need "nginx -t" nginx -t -q
  need "watchdog check passes" watch_check
}
do_apply(){
  require_root
  take_locks
  do_preflight
  if [ ! -e "$DIR" ]; then
    install -d -m 0755 "$DIR"
    cp -R "$STAGE_DIST" "$NEW"
    chown -R root:root "$DIR"
    find "$DIR" -type f -exec chmod 0444 {} +
    find "$DIR" -type d -exec chmod 0555 {} +
  fi
  need "installed build matches manifest" verify_dist "$NEW" "$STAGE_MANIFEST" "$MANIFEST_SHA"
  need "www-data can read the new build" www_can_read "$NEW"
  wait_window
  switch_site "$OLD" "$NEW"
  need "site serves $NEW" serves "$NEW"
  log "dashboard R1 build live; previous kept at $OLD"
}
do_verify(){
  require_root
  need "site serves $NEW" serves "$NEW"
  need "R1 build matches manifest" verify_dist "$NEW" "$STAGE_MANIFEST" "$MANIFEST_SHA"
  need "www-data can read the build" www_can_read "$NEW"
  need "watchdog check passes" watch_check
}
do_rollback(){
  require_root
  take_locks
  need "site serves $NEW" serves "$NEW"
  need "previous directory present" test -f "$OLD/index.html"
  wait_window
  switch_site "$NEW" "$OLD"
  log "dashboard rolled back to $OLD (R1 directory kept)"
}

plan(){
  case $1 in
  preflight) cat <<EOF
preflight (read-only): $SITE has exactly 2 lines "root $OLD;"; $OLD/index.html exists;
  $STAGE_MANIFEST sha = $MANIFEST_SHA; every file in $STAGE_DIST matches; no extra files, no symlinks;
  nginx -t; superso-owner-watch check()
EOF
  ;;
  apply) plan preflight; cat <<EOF
apply (root, holds ${LOCKS[*]}):
  1. install -d $DIR; cp -R $STAGE_DIST $NEW; root:root, files 0444, dirs 0555; verify against the manifest again
  2. www-data can read $NEW/index.html; wait outside :04-:09 / :34-:39
  3. copy $SITE to $STATE/ui-<ts>/site.prior; rewrite the two root lines $OLD -> $NEW (reversible check)
  4. nginx -t (restore on failure); systemctl reload nginx; watchdog check (restore + reload on failure)
EOF
  ;;
  verify) echo "verify (read-only): site serves $NEW (2 lines); files match manifest $MANIFEST_SHA; www-data readable; watchdog check";;
  rollback) echo "rollback (root, locks): rewrite the two root lines $NEW -> $OLD; nginx -t; reload; watchdog check. $DIR is kept.";;
  *) return 2;;
  esac
}
usage(){ sed -n '/^# Usage:/,/^# --dry-run/p' "$0" | sed 's/^# \{0,1\}//'; }

main(){
  local dry=0
  if [ "${1:-}" = --dry-run ]; then dry=1; shift; fi
  local cmd=${1:-}
  case $cmd in preflight|apply|verify|rollback) ;; *) usage >&2; exit 2;; esac
  if [ "$dry" = 1 ]; then echo "DRY RUN — nothing is executed."; plan "$cmd"; exit 0; fi
  export PATH=/usr/sbin:/usr/bin:/sbin:/bin LC_ALL=C
  case $cmd in
    preflight) do_preflight;;
    apply) do_apply;;
    verify) do_verify;;
    rollback) do_rollback;;
  esac
}

if [ "${R1_SOURCE_ONLY:-0}" != 1 ]; then main "$@"; fi
