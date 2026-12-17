# Local execution receipts

Use Python 3, Node, Dart, Flutter and Chrome Headless Shell (tested mac-arm64 159.0.8154.107 with its distribution directory on PATH). Put Go 1.25.13, PostgreSQL 16 client/server tools, MinIO, nginx, ffmpeg, ffprobe and mediamtx on PATH. Run from the worktree root with preloaded Go modules, JS dependencies and Flutter packages. Use a dedicated unprivileged machine. No application environment files are needed.

```sh
(cd supersosdk && npm run typecheck && npm test)
(cd frontend && VITE_API_URL=/api/v1 npm run build && node node_modules/typescript/bin/tsc -p tests/media && node node_modules/.tmp/media-tests/tests/media/actionRunner.test.js)
python3 local/qualify-final-media.py
(cd backend && go test -count=1 -race -json -run 'TestWorkerPolicy|TestDatabaseReadiness' ./cmd/api)
(cd backend && go test -count=1 -race -json ./internal/modules/realtime/engine)
(cd backend && go vet -mod=readonly ./internal/modules/media/... ./cmd/media-worker ./cmd/api ./internal/modules/realtime/engine)
(cd backend && go build -mod=readonly -buildvcs=false ./cmd/api ./cmd/media-worker)
(cd superso_flutter_sdk && flutter --no-version-check test --no-pub --concurrency=1 -r expanded && dart analyze lib/src/media)
node supersosdk/tests/interop/media-frame.cjs
```

The qualification script owns a new temporary Unix-socket database and private loopback MinIO instance on every run. A Go test overlay relocates the fixed migration socket in both validation and fixtures. The connection identity, database name, socket, port, user and rejection tests still execute. The API binary was built but never started. The test harness owns loopback HTTP, SIP, SFU, MediaMTX and edge processes. Go package entries with no Test field and action skip indicate packages without test files.

- media.jsonl records the complete race run at 7736240. retention.jsonl is an earlier focused run. The final full run includes retention, both SDK processes, the browser, worker checks and local relay. readiness.jsonl records the four API policy and readiness checks. dashboard.txt records the frontend build and action tests. The dashboard harness builds its own isolated test bundle and exercises the session tab with no real sign-in.
- realtime.jsonl records the race suite including the Media queue pressure test. gateway.jsonl records the extra Gateway fixture capture. A test-only overlay saved only the completed POST and failed-job GET data fields from synthetic responses. Both SDKs replay the same data. No real provider was called.
- javascript.txt and flutter.txt preserve individual test results at be73b8c. No SDK source changed subsequently. The Flutter file removes absolute workstation paths. analysis.txt preserves the analyzer findings. build.txt includes checks and local binary hashes. The binaries used separate go build output paths and were never published.
- Tool versions include macOS arm64, PostgreSQL 16.13, Node 24.7.0, Dart 3.10.6, FFmpeg 9.1, nginx 1.31.8, MediaMTX v1.22.1-dirty and a local MinIO DEVELOPMENT.GOGET build. These are local evidence only. A release needs pinned artifacts.
- Earlier failed runs are superseded. PostgreSQL needed LC_ALL=C. The first full run found a carrier quota status regression. The first F12 proof revision passed options in the DELETE body. One concurrent Flutter run timed out in the Functions cancellation test. The ordinary retry and final serial run passed with no Functions changes. An initial retention fixture tried to age an existing row but the production update trigger correctly reset its timestamp. The final test inserts historical rows. No acceptance check was disabled.
