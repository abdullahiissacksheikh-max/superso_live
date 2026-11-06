# Repeatable API Key copying — verification report

Verified 4 November 2026, Africa/Nairobi. Scope: API Key encrypted secret storage and owner-initiated Copy only. This supersedes the previous hash-only copy limitation for newly created or explicitly rotated keys.

## Implemented contract

- Authentication retains the existing SHA-256 hash and permission checks.
- New creation and explicit rotation also save an AES-256-GCM encrypted original in nullable `api_keys.encrypted_secret`. A fresh 96-bit nonce is used; authenticated data binds version, project ID, key ID and hash. Decrypted plaintext must match the authentication hash.
- `POST /api/v1/projects/:projectId/api-keys/:id/copy` requires an administrator JWT and existing project-owner authorization. It returns `data.plain_key` only for this explicit operation. Successful and failed copy responses have `Cache-Control: no-store`; GET cannot retrieve the secret.
- Ordinary list/detail/authentication queries do not select ciphertext. Ordinary responses contain neither original secret nor ciphertext.
- The menu retrieves the original into a local variable, validates the complete key format, writes the clipboard, discards its local reference, and reports the actual result. It does not retain the secret in card metadata, React state or browser storage. Copy never rotates the key.
- Legacy hash-only rows remain unchanged and authenticate normally. Copy returns HTTP 409 explaining the one-time explicit rotation needed to enable future repeatable copies.
- Existing rotation still changes the secret and invalidates the old hash; hash and ciphertext now change atomically in the same SQL statement. Expiry, status, allowlists and permissions are unchanged.

## Required server setup

Provision `API_KEY_ENCRYPTION_KEY` through the server environment or deployment secret manager: standard base64 encoding of exactly 32 cryptographically random bytes. Keep it separate from the database and JWT signing secret. Use the same stable value across restarts/instances and back it up securely outside the database. Never commit the actual value or print it in application logs.

Deploy/restart the updated backend to apply `apikey_002_encrypt_api_key_secrets`, and serve the updated frontend. This work did not modify the running user server's environment or provision a production encryption key.

Without configuration the server retains hash authentication and metadata listing, but create/rotate/encrypted-copy fail closed with HTTP 503. Invalid configured values fail startup. Losing/replacing the encryption key makes affected encrypted originals uncopyable while authentication hashes remain valid. Encryption-key re-encryption/rotation tooling is outside this scope.

## Results

| Requirement | Result | Evidence |
|---|---|---|
| Creation and initial full copy | PASS | Actual Chrome Create Key submission, initial reveal and clipboard exact equality. |
| Return/reload and copy same secret repeatedly | PASS | Actual Chrome reload and menu copy twice; clipboard equals original; database hash unchanged; no rotation. |
| Existing hash authentication | PASS | Original and repeated-copy key authenticates HTTP 200. SHA-256 stored hash equals original key's hash. |
| Unauthorized copy | PASS | Anonymous/API-key-only HTTP 401; cross-owner/wrong-project/key mismatch HTTP 404; no secret returned; GET denied. |
| Rotation compatibility | PASS | Old key HTTP 401; new key HTTP 200; menu and backend copy return exact replacement secret. |
| Legacy hash-only compatibility | PASS | Copy HTTP 409; existing authentication HTTP 200; clipboard unchanged; explicit rotation enables future copying. |
| Clipboard failure feedback | PASS | Chrome Clipboard API rejection and failed fallback injected; failure toast shown, no success toast. This is not a physical permission-dialog test. |
| Prefix/masked-response rejection | PASS | UI tests prevent either from reaching the clipboard. |
| Encrypted persistence/response isolation | PASS | Real database dump contains no issued plaintext; ciphertext exists; successful list/detail omit ciphertext and originals. |
| Browser/log protection | PASS | Issued secrets absent from browser local/session storage, ordinary metadata, post-copy DOM, browser console and isolated backend log; clipboard cleared after acceptance. |
| Missing configuration | PASS | Real HTTP tests: create/rotate/copy HTTP 503; failed create persists nothing, failed rotation preserves hash authentication; list HTTP 200. |
| Tamper/wrong-key resistance | PASS | Unit/integration and independent adversarial tests reject corruption, context swaps, wrong key and malformed envelopes. |
| Independent security and QA | PASS | Separate agents performed read-only security review and independent real server/browser QA. No unresolved blocking findings. |
| Existing user server rollout | NOT VERIFIED | Server environment and running customer projects were not changed. Setup/restart described above remains necessary. |

These are automated local real-browser/server checks, not production or manual verification. JavaScript clipboard denial and corrupted ciphertext are deliberately injected test conditions. Protection claims are bounded to the tested storage/response/log paths, not a forensic process-memory audit.

## Exact commands and evidence

Independent real Chrome/server acceptance, from repository root:

```sh
UI_TOOLS=/tmp/superso-focused-tools/node_modules bash acceptance/api-key-copy/run.sh
```

Final frozen run exited 0 with:

```text
PASS real Chrome creation initial full-key copy; reload + repeat menu copy exact same key twice; no rotation/hash change; authentication
PASS real Chrome clipboard rejection reports failure without false success
PASS anonymous/API-key-only unauthorized; cross owner/project/key access denied; GET cannot retrieve
PASS rotation old-key rejection/new-key authentication and repeat menu/backend copy exact rotated secret
PASS ciphertext persisted/plaintext absent; list/detail omit ciphertext; legacy key preserved/authenticates/clipboard untouched; explicit one-time rotation enables copy
PASS plaintext absent from browser storage, ordinary metadata, post-copy DOM, browser console and backend logs; clipboard cleared
```

The runner creates a fresh unique database on local `/tmp:5432`, refuses occupied test ports, starts backend 18082 and frontend 5176 with temporary encryption/JWT keys, then removes its database, processes and temporary files. Requires local PostgreSQL tools, Go, Node, OpenSSL, installed Google Chrome, and external `UI_TOOLS` containing Playwright. React tests also require jsdom/esbuild there; no package manifest/lockfile was changed.

Backend implementer ran against its own newly created disposable database, then removed it:

```sh
# backend working directory
MEDIA_TEST_DATABASE_URL='postgres://abdullahi@/superso_apikey_copy_backend_20261104?host=/tmp&port=5432&sslmode=disable' \
  go test -p 1 ./internal/modules/apikey/... ./cmd/api -count=1 -v
go vet ./internal/modules/apikey/... ./cmd/api
go test -p 1 ./...
```

22 API-key/CORS top-level tests passed. Complete backend suite passed; unrelated opt-in integration suites skip without their disposable DSNs. Independent QA additionally ran `TestRepeatableCopySecretProtectionAndRotation` and `TestMissingEncryptionConfigurationFailsClosed` on another fresh disposable PostgreSQL database: both passed, zero skips.

Independent security used a temporary Go test overlay (no production edits):

```sh
go test -overlay=/tmp/superso-security-review-overlay.json ./internal/modules/apikey/service \
  -run '^TestIndependentSecurityEnvelopeAdversarial$' -count=1 -v
```

Passed every envelope byte tampered individually, every truncation, swapped key/project/hash authenticated data, plaintext/hash mismatch, wrong key, 1,000 unique nonces, absent cipher and invalid configuration. Persistent repository crypto tests cover round-trip, nonce variation, malformed/tampered envelope, wrong context/key and unavailable configuration.

Frontend checks, from `frontend`:

```sh
UI_TOOLS=/tmp/superso-focused-tools/node_modules node tests/api-keys/ui/run_ui_tests.mjs
node node_modules/typescript/bin/tsc -b --pretty false
npm run build -- --outDir /tmp/superso-repeatable-dist
```

17 UI tests passed, covering repeated copy, clipboard denial, legacy/unavailable retrieval, prefix/masked response, initial reveal, and existing rotate behavior. TypeScript and production build passed. Vite emitted its existing large-bundle warning and expected external-output-directory warning. Changed Go files are formatted; Go vet passed. No npm lint script is configured.

## Changed files

Only these 26 source/test/documentation files were changed or added for this request:

| File | Purpose |
|---|---|
| `backend/cmd/api/main.go` | Wire the dedicated cipher into API-key services. |
| `backend/internal/config/config.go` | Read the external encryption-key setting. |
| `backend/internal/modules/apikey/dto/api_key_dto.go` | Correct response contract comments. |
| `backend/internal/modules/apikey/errors/api_key_errors.go` | Safe legacy/unavailable errors. |
| `backend/internal/modules/apikey/handler/api_key_handler.go` | Explicit authorized copy handler and safe responses. |
| `backend/internal/modules/apikey/migrations/migrations.go` | Register encrypted-storage migration. |
| `backend/internal/modules/apikey/migrations/002_encrypt_api_key_secrets.sql` | Add nullable ciphertext for new keys without changing legacy hashes. |
| `backend/internal/modules/apikey/model/api_key.go` | Internal ciphertext input excluded from JSON. |
| `backend/internal/modules/apikey/repository/api_key_repository.go` | Persist cipher, atomic rotation, separate secret lookup. |
| `backend/internal/modules/apikey/routes/api_key_routes.go` | JWT-protected POST copy and pre-auth cache protection. |
| `backend/internal/modules/apikey/service/api_key_service.go` | Encrypt issuance and owner-authorized decrypt. |
| `backend/internal/modules/apikey/service/secret_cipher.go` | AES-GCM envelope/configuration implementation. |
| `backend/internal/modules/apikey/service/secret_cipher_test.go` | Crypto/configuration unit coverage. |
| `backend/internal/modules/apikey/tests/lifecycle_test.go` | Inject a disposable test cipher into existing integration setup. |
| `backend/internal/modules/apikey/tests/repeatable_copy_test.go` | Real HTTP/PostgreSQL copy/security/rotation/legacy/configuration coverage. |
| `frontend/src/services/api-key.service.ts` | Explicit transient copy request. |
| `frontend/src/components/api-keys/ApiKeyCard.tsx` | Retrieve/copy action, concurrent-click guard, actual-result toast. |
| `frontend/src/components/api-keys/ApiKeyRevealModal.tsx` | Correct obsolete unrecoverability wording. |
| `frontend/src/components/api-keys/RotateApiKeyModal.tsx` | Correct obsolete unrecoverability wording without changing rotation. |
| `frontend/src/types/api-key.types.ts` | Describe transient issuance response and later copy operation. |
| `frontend/tests/api-keys/ui/ui.test.tsx` | Menu repeat/failure/no-persistence regression coverage. |
| `acceptance/api-key-copy/run.sh` | Independent isolated real acceptance startup/cleanup. |
| `acceptance/api-key-copy/browser.cjs` | Independent real Chrome/API/database evidence. |
| `acceptance/focused-tasks/run.sh` | Supply a temporary encryption key to the existing acceptance server, keeping its creation fixture working. |
| `docs/internal/API_KEYS_AND_PROJECT_LIFECYCLE.md` | Update only API-key secret lifecycle/configuration contract. |
| `docs/internal/API_KEY_REPEATABLE_COPY_REPORT.md` | This evidence report. |

The repository still has no commits/all existing trees untracked. Relevant pre-edit originals were preserved in temporary snapshots for comparison; nothing was staged or committed. No authentication policy, database feature, other service, SDK, permission model, application project, project-memory file, real deployment configuration or customer data was modified.
