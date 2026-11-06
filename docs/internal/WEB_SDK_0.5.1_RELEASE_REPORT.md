# Web SDK 0.5.1 release preparation

Local patch preparation passed. Production integration is **BLOCKED**; this is not approval to publish. No publishing command was run.

## Scope and endpoint mapping

The authoritative package is `supersosdk` in `supersosdk/package.json`. Before editing, that file, the top-level lockfile version, and the lockfile root package version were all `0.5.0`. Both manifests now declare `0.5.1` consistently. The stale `@superso/sdk` install/import name in the README and class example was corrected to the actual published name.

`SupersoConfig` requires an explicit `baseUrl`, trims its trailing slash, and resolves every resource through the shared HTTP client. The patch updates hosted examples to `https://api.superso.live/v1` without introducing a default or changing any runtime request, method, signature, model, event or error. Keep `http://localhost:8080/v1` for local usage, or pass an explicit custom SDK endpoint. The hosted example is for use after deployment verification.

| Capability | Source and mapping |
|---|---|
| Auth, Database, Storage REST, Realtime REST, Media REST, Notifications, Payment, AI | `index.ts` initializes all eight modules with the same `HttpClient` and `SupersoConfig`; their relative routes resolve below the caller's `/v1` base. The hosted dashboard's `/api/v1` prefix is separate. |
| Realtime, storage realtime, media events | `src/realtime/connection.ts`, `src/storage/realtime.ts`, `src/media/events.ts` derive `/realtime` from the shared base, yielding `wss://api.superso.live/v1/realtime` for HTTPS. |
| Media signaling | `src/media/connection.ts` derives `/media/signal`, yielding `wss://api.superso.live/v1/media/signal` for HTTPS. This mapping does not verify WebRTC transport or TURN. |
| Dev and custom hosts | Existing HTTP-to-WS and HTTPS-to-WSS derivation is preserved. Localhost remains in documented dev examples; `https://api.test/v1` is a test fixture. Older URLs in historical changelog entries describe prior releases. |

## Files changed

- `supersosdk/package.json`: version and explicit changelog inclusion in package.
- `supersosdk/package-lock.json`: top-level and root package versions only; dependency graph unchanged.
- `supersosdk/README.md`: actual npm name, hosted endpoint, retained local/custom configuration and WS derivation.
- `supersosdk/index.ts`: class documentation examples only.
- `supersosdk/CHANGELOG.md`: patch notes; history preserved.
- This report.

No generated worktree files or historical tarballs were overwritten. Validation ran in a temporary copy with the matching checked-in backend Media route inventory and Go event source copied for the SDK parity assertions.

## Verification

| Check | Status | Evidence |
|---|---|---|
| Locked dependency install | PASS | `npm ci --ignore-scripts --no-audit --no-fund` installed one dev dependency in the temporary copy. |
| Type checks | PASS | `npm run typecheck` compiled library and test configurations. |
| Package tests | PASS | `npm test`: 175 passed, 0 failed, 0 skipped, including route/event parity and existing Media signaling/control tests. These are local tests, not hosted integration. |
| Build | PASS | `npm run build`: TypeScript emitted declarations and JS. Node 24.7.0, npm 11.5.1. |
| Pack contents | PASS | `npm pack --dry-run --json --ignore-scripts`: `supersosdk@0.5.1`, 703 entries, 1,456,603 bytes unpacked. Only `dist/`, README, changelog and package manifest. No archive was published or created by the dry-run. |
| Package credential screen | PASS | Checked all 703 allowlisted files for private keys, credential-bearing PostgreSQL URLs, Superso API-key-like values and JWT patterns; 0 matches. This is a bounded pattern screen, not a guarantee against all secret encodings. |
| Clean browser consumer | PASS | Materialized only the dry-run-listed files in a separate consumer's `node_modules/supersosdk`; bundled using esbuild and ran in real headless Chrome. All eight modules instantiated and Auth `me()` resolved hosted, localhost and custom prefixed URLs with intercepted fetch; no production credentials or requests used. |
| Raw Node.js entry import | FAIL, baseline behavior | A raw `require('./dist/index.js')` on Node 24.7.0 reports `ERR_UNSUPPORTED_DIR_IMPORT` on both the existing 0.5.0 output and new 0.5.1 output. The shipped ESM uses bundler-style directory imports; browser bundling passed. Fixing packaging is outside this docs/version-only migration and would need separate compatibility review if raw Node support is required. |
| Lint | NOT CONFIGURED | Package has no lint script. |
| Public registry | PASS | `npm view supersosdk@latest version --registry=https://registry.npmjs.org` returned 0.5.0; explicit 0.5.1 lookup returned E404/no version match. Read-only lookup, no publication. |
| Hosted API integration | BLOCKED | Unauthenticated `curl --max-time 8 https://api.superso.live/health` timed out (HTTP 000). No verified hosted service or approved disposable credentials in this workstream; no live feature, WSS or media assertions. |

## Operator publication steps after acceptance

1. Finish hosted API, database and TLS acceptance; verify SDK auth and service routes with an approved disposable project. Resolve the raw Node limitation if that runtime is a release requirement.
2. From `supersosdk`, rerun `npm ci --ignore-scripts`, `npm run typecheck`, `npm test`, `npm run build`, and `npm pack --dry-run --json --ignore-scripts`. Confirm the package version and file list.
3. The operator alone should use their private npm release credentials and publish the verified package with `npm publish --access public`. Then verify `npm view supersosdk@0.5.1 version` and run a clean browser-consumer smoke check. Neither package was published by this workstream.

5 November 2026 integrated rerun: `npm run typecheck`, `npm test` (175 passed, zero failed or skipped), `npm run build`, and `npm pack --dry-run --json --ignore-scripts` (703 entries, no dotenv path) passed. No new SDK runtime change was needed for dashboard endpoint derivation. Hosted integration remains blocked. No package published.
