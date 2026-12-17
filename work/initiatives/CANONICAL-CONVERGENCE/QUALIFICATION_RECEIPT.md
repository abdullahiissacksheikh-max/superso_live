# Local qualification receipt — 16 December 2026

**Superseded** by the [completion report](COMPLETION_REPORT.md). This is the
ENG-044 record; it did not mention that its regression made live DeepSeek calls.

macOS arm64, Go toolchain via `local/go.sh`, disposable PostgreSQL clusters and a
loopback MinIO server. Nothing was pushed, published, deployed or run against a
shared or production system.

## Results

| Check | Result |
|---|---|
| Backend regression (`local/qualify-backend.sh`) | {'skip': 122, 'pass': 103} packages (skip = no test files); tests {'skip': 3, 'pass': 4482} |
| `go vet ./...` | clean |
| Race detector: storage, media service, media worker, storage qualification | no races |
| gosec (whole backend) | {'HIGH': 3, 'LOW': 197}; see GOSEC_TRIAGE.md |
| Storage qualification, local and S3 (MinIO) | pass |
| Backup and restore into a new cluster | 8/8 checks pass |
| JavaScript SDK | 301/301; build passes |
| Flutter SDK | 351/351; analyzer has no errors (2 older test warnings) |
| Dashboard | production build passes |
| Custody: dual-SDK pipeline and recovery tests | pass |

Skipped tests, all still open: cmd/media-worker TestCloudinaryHLSUpload, internal/modules/media/service TestATVoiceSandboxDial, internal/modules/media/tests TestWebSDKInterop.

## Defects found by this qualification and fixed

Earlier rounds reported this work as passing; these were present then.

- Download tokens could not be redeemed: no route existed.
- Recording playback never worked: the worker and delivery route used different
  result keys, and manifests pointed at unsigned URLs.
- Local storage allowed path escape and any server directory, and reported 0 bytes.
- S3 keys were not scoped by project or bucket, so equal names overwrote.
- Quota was check-then-act; a refused upload fell back to a direct provider upload.
- Job sources could read any host file. Tenant S3 endpoints could reach private addresses.
- Any signed-in user could have minted a token for any file; any write key could
  lease any recording.
- Request strings and contexts recycled by Fiber reached background work
  (audit fields, document and collection events, storage calls).
- Backup retention pruned nothing, and dumps dropped all grants.

## Behaviour changes to accept

`storage.manage` to mint tokens; participant, trusted key or owner for recording
leases; `MEDIA_WORKER_SOURCE_ROOT`, `STORAGE_LOCAL_ROOT` and
`STORAGE_S3_ALLOW_PRIVATE_ENDPOINTS` (see `docs/media.md`).

One test expectation changed: the stage preflight lock test expected a message
from before relations were locked first. It failed identically on `e588f37` and
had only skipped until its database was supplied. It now also asserts the
`relation_lock` step and SQLSTATE 55P03.

## SDK candidate (not published)

- npm `7a81df0eb90fd83a9de5bdd82fc9c100465469975c17ab325b6d35d603204164`
- Flutter `79162aaca54601f01879eee44f5854e6c7811454a93b217e2e215dfe351507e8` (68 files)

The previous record pointed at an archive that had been replaced in place without
rerunning its scenarios. That directory is left as found.

## Open

[EXTERNAL_CHECKLIST.md](EXTERNAL_CHECKLIST.md).
