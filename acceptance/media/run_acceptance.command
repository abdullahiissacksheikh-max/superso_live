#!/bin/bash
# ─────────────────────────────────────────────────────────────────────────────
# Superso Media — physical acceptance run (double-click in Finder).
#   1. preflight   2. all automated checks   3. start backend + admin + participant
#   4. open the participant page twice   5. print the manual steps
#   6. press any key to stop everything.
# It never publishes an SDK. See acceptance/media/README.md.
# ─────────────────────────────────────────────────────────────────────────────
cd "$(dirname "$0")" || exit 1
. ./lib.sh

head1 "1/5 Preflight"
if ! ./preflight.sh; then
  if ! (cd "$REPO/frontend" && node -e "require('rolldown')" >/dev/null 2>&1); then
    printf "frontend/node_modules does not work on this machine. Run 'npm ci' in frontend now? [y/N] "
    read -r ans
    if [ "$ans" = "y" ] || [ "$ans" = "Y" ]; then (cd "$REPO/frontend" && npm ci) || exit 1; fi
  fi
  ./preflight.sh || { err "Fix the problems above, then run this again."; read -r -n 1; exit 1; }
fi

head1 "2/5 Automated checks"
./run_automated.sh ${ACCEPTANCE_INTEROP:+--with-interop}
auto_rc=$?
[ $auto_rc -eq 0 ] || warn "Automated checks reported $auto_rc failure(s) — record them in CHECKLIST.md before continuing."

head1 "3/5 Start services"
./start.sh || { err "Services failed to start; see .run/*.log"; ./stop.sh; read -r -n 1; exit 1; }

head1 "4/5 Open two participants"
open "http://localhost:$PARTICIPANT_PORT/"
sleep 1
open "http://localhost:$PARTICIPANT_PORT/"
open "http://localhost:$ADMIN_PORT/"

head1 "5/5 Manual steps"
cat <<EOF
Follow acceptance/media/README.md §4 and record results in acceptance/media/CHECKLIST.md.
Short version (tab A = host, tab B = participant):
  A: Register/Log in (user A) → Create + start → Join → Start camera + microphone → allow camera/mic
  B: Register/Log in (user B) → paste the share link / session id → Join → Start camera + microphone
  Both: see each other's tile labelled with the other's NAME (never "UNIDENTIFIED")
  B: Mute / Unmute microphone ×3     A: hear silence / audio each time; roster Mic column follows
  B: Start screen share → Stop (button) → Start again → Stop via the browser's "Stop sharing" bar
  B: Leave → Join → Start camera + microphone   A: same name, same participant id, no duplicate row
  A: (new session with "Waiting room" ticked) B joins → A admits → B connects
  A: mute / unmute / kick B from the roster      A: End session   B: Join → error MEDIA_SESSION_ENDED
  Flutter: acceptance/media/setup_flutter_participant.sh --run, then join A's session (README §5)
Each tab has "Download evidence (JSON)" — attach both files to the checklist.
EOF
printf "\nPress any key to STOP all services... "
read -r -n 1
echo
./stop.sh
