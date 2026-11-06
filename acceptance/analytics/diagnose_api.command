#!/bin/bash
# READ-ONLY diagnosis of the API process serving http://localhost:8080.
# Kills nothing, changes nothing. Writes acceptance/analytics/.run/diagnose.txt
# (no secrets: environment variables are not printed).
cd "$(dirname "$0")"
mkdir -p .run
OUT=.run/diagnose.txt
REPO="$(cd ../.. && pwd)"
{
  echo "== $(date)"
  echo "== listener on :8080"
  lsof -nP -iTCP:8080 -sTCP:LISTEN 2>&1
  for pid in $(lsof -tiTCP:8080 -sTCP:LISTEN 2>/dev/null); do
    echo "== pid $pid"
    ps -o pid,ppid,user,lstart,etime,command -p "$pid" 2>&1
    echo "-- cwd:"; lsof -a -p "$pid" -d cwd -Fn 2>/dev/null | sed -n 's/^n//p'
    echo "-- executable:"; lsof -a -p "$pid" -d txt -Fn 2>/dev/null | sed -n 's/^n//p' | head -1
    exe=$(lsof -a -p "$pid" -d txt -Fn 2>/dev/null | sed -n 's/^n//p' | head -1)
    [ -n "$exe" ] && ls -l "$exe"
    echo "-- parent:"; ps -o pid,command -p "$(ps -o ppid= -p "$pid" | tr -d ' ')" 2>&1
  done
  echo "== source timestamps"
  ls -l "$REPO/backend/cmd/api/main.go" "$REPO/backend/internal/modules/analytics/routes/routes.go"
  echo "== HTTP probes (no credentials)"
  for p in /health /api/v1/projects/00000000-0000-0000-0000-000000000000/analytics/overview /api/v1/projects/00000000-0000-0000-0000-000000000000/payment/analytics; do
    printf '%s -> ' "$p"; curl -s -o /tmp/superso_probe.txt -w '%{http_code} ' "http://localhost:8080$p"; head -c 200 /tmp/superso_probe.txt; echo
  done
  echo "== vite dev servers"
  lsof -nP -iTCP:5173 -iTCP:5174 -sTCP:LISTEN 2>&1
} > "$OUT" 2>&1
echo "Diagnosis written to $(pwd)/$OUT"
cat "$OUT"
