# Coordinated Integration — Final Verification Receipt
# 2026-12-15

## Integration candidate
- Workspace: `~/Desktop/superso_integration/workspace`
- Branch: `feature/coordinated-integration`
- HEAD: `713358d` (fix(integration): update Flutter archive for combined SDK)
- Base: `ceae0d3` (superso_live main)
- Recovery bundle: `integration-candidate-713358d.bundle`
  SHA-256: `bdd6f4da90b34062af6061d5ec60b9d1aad09fa25426f55c84106255a8602e15`

## Workstreams
| Workstream | Source HEAD | Status |
|---|---|---|
| Programmable Backend | 1fed644 (synthetic from main dirty tree) | integrated |
| Superso Functions | 6c8f924 | integrated |
| Universal Media | b6f2b69 | integrated |
| Integration fixes | 713358d | 3 integration-only commits |

## Go backend

### Build
All 4 binaries pass clean darwin/arm64 CGO build. Linux amd64 (CGO_ENABLED=0) PASS.

```
4b0794b75a3e9433b39d6e67db31000dfa79299df20b4fabc6c77360599523ec  int-api
94af7077298a0a2c638c1f0026b7ddf3ac2a2e1f561237ee11ad7b413db0a5ef  int-guest-agent
9a140aee6ecb06ca62286a124d3f5ca0cb32eef180b2be3a050fd0c56a02518a  int-guest-builder
bf541bcc94f64a7758f75fee4aa07209fc4e323551ffd6096481c744b8be06b2  int-media-worker
```

### go vet
PASS, 0 warnings across all 225 packages.

### Full test suite (225 packages, p10 isolated DBs)
Run in two batches to avoid p10 cluster parallelism contention:
- Batch 1: all packages except functions/custody (`-p 6`): **PASS, 0 failures**
- Batch 2: functions/custody alone: **391 PASS**

Packages with disposable PostgreSQL databases (p10 cluster at port 55510, search_path isolation):
- auth/credit, auth/credit/usage, auth/identity, auth/repository, auth/service, admin/routes, media/migrations

Functions migrations: embedded PG cluster, 132 PASS.
Management/authz: in-memory / embedded, 210 PASS.

### Race detection
Packages: auth/..., authz/..., management/... — PASS, 0 races detected.

## JS SDK
`npm test` in `supersosdk/`: **298/298 PASS**

## Flutter SDK
`flutter test` in `superso_flutter_sdk/`: **PASS, exit 0**

## Dashboard
`npm run build` in `frontend/`: **PASS, exit 0** (vite production build, chunk-size advisory is non-fatal)

## Security
- No .env files tracked in git
- No hardcoded secrets in cmd/ entrypoints
- gosec: not installed on qualification host (formal scan pending owner authorization)

## Externally blocked (no fabricated completion)
- KVM host: Firecracker microVM execution (PROG-14, PROG-19)
- Neon staging connectivity
- WaafiPay Direct-only provider evidence
- Mobile device (PROG-20)
- F08–F10 Media infrastructure
- Independent security audit of combined candidate
- Owner release approval
- Functions migration 011 registration (kept unregistered pending separate review)
- Production deployment
