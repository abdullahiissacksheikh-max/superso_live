# JavaScript SDK skill evidence — 7 December 2026

Scope: skills/superso-sdk only, plus this evidence. JS and Flutter product SDK impact independently **No change required**: this mission changes skill knowledge/testing resources only. No backend/API startup, shared data migration, providers, publishing, push, Production or global skill installation.

## Published inputs and delta

Exact supersosdk 0.5.1 and 0.5.2 distribution directories supplied by lead under .run/sdk-skills/packages/js; registry/archive provenance is in the shared provenance.json. Version 0.5.2 has 709 files; 39 changed paths (4 added,35 modified), all scoped to auth/error contracts, barrels, manifest/readme/changelog. All other service runtime/declarations byte-identical. See skill inventories/version-diff.json and references/version-delta.md. Bundled 0.5.2 README/CHANGELOG stale unpublished-candidate language is explicitly corrected using registry identity.

## Archive review and disposition

Inspected the entire 252-file prior archive tree and its inventories, extraction/render/reconciliation scripts, all domain guides/examples/mock structure, historical audit/evaluation reports. Reused all 252 paths: current contracts/inventories regenerated or reconciled; unchanged service guidance and examples retained; 12 historical Markdown reports labeled historical with current coverage links. No useful archived knowledge was deleted. The original archive stays untouched. No old code was blindly promoted as new runtime proof. OAuth initiation guidance was replaced with real published start/complete/PKCE; auth metadata, role, passwordless-email policy, users:admin and error fields reconciled manually.

## Exact coverage units

776 package-root declaration names,280 runtime root names,497 type exports,5 deep-only exports. 853 public callable declarations:724 own class entries (559 methods,155 constructors,10 accessors),100 exported functions,29 runtime factory-backed AI/realtime/socket interface callables. Type-only/interface declarations not proven as runtime objects are excluded. Inherited declarations are counted once at base; constants are not methods. Every public callable entry links exact signature/parameters/request-response types/auth/permissions/errors/platform/usage recipe/source/reference/verification and endpoint IDs when directly or explicitly mapped. Generated usage recipes are not claimed as 853 separately executed tests.

206 direct HTTP sites expand to254 dispatch rows (253 concrete +1 caller-supplied),248 normalized concrete verb/path templates,4 WebSocket transport lifecycles/2 upgrade templates. The bridge separates local/delegated entries rather than inventing HTTP endpoints. Event counts:8 realtime named,7 database callbacks,77 media room,13 media signaling,2 storage.

## Local verification

Reproducible command from repository root:

```sh
bash skills/superso-sdk/scripts/verify.sh .run/sdk-skills/packages/js/0.5.2/extracted/package supersosdk/node_modules/typescript .run/sdk-skills/js-verification-fresh
python3 /path/to/skill-creator/scripts/quick_validate.py skills/superso-sdk
```

The output directory must be fresh. Verifier uses only supplied exact extracted distribution and existing TypeScript; no package fetch/install or live requests. Recorded full successful run .run/sdk-skills/js-verify-7.log:709 package hashes; exact declaration/HTTP inventories regenerated with0 diagnostics; event reconciliation; generated catalogs;2244 links; credential/path scan; all10 example files +typed media fixture strict typecheck;20/20 local mock tests. Prior initial runs exposed catalog-relative-link and shell-edit defects; both fixed and complete run passed. Supplied exact package symlink used exclusively in disposable fixtures; no global modifications. Skill Creator validator passed.

Auth mock adds all4 OAuth start/complete endpoints, PKCE challenge digest consistency, OAuth token capture, metadata passthrough, phone-only email payload, backendCode/retryAfterSeconds validation and single-use completion no-retry assertion. Other mocks exercise representative auth→CRUD integration, all service transport contracts and realtime/media/storage frames. No live SDK/provider/browser/device/Production proof is claimed. Independent review remains pending lead/cross-review.

## Packaging

Self-contained sources, no vendor dependency/cache or absolute developer path. scripts/verify.sh accepts caller-supplied extracted package and TypeScript directories and a fresh output path. Machine bridge schema version1 at inventories/coverage-manifest.json; package hashes at inventories/package.json; 0.5.2 exact declarations at references/api; per-callable recipes at references/callable-examples.md. VERSION.json records SDK/skill revision/date/status/checksum and coverage inventory version. Parent packaging process may update review status and recompute checksum after review.
