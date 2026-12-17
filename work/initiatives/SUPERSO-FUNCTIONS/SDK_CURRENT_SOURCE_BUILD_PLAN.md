# Current-source private npm candidate recipe — approval required

2026-12-12; exact implementation-preparation scope, not another platform inventory. No source copy, compiler, SDK test, build, pack, package manager, framework, registry or network command ran. Only current package/config/test-script and selected installed-tool metadata were inspected. No env/credential files, held Media interop/addon/probe, browser or other held acceptance was accessed. Existing candidate archives/evidence stay unchanged.

## Current contract and installed prerequisites

`supersosdk/package.json` remains official package `supersosdk`, version0.5.2 (unpublished candidate). main/module=`dist/index.js`, types=`dist/index.d.ts`, package files=`dist` +CHANGELOG.md; README/LICENSE/package.json belong to normal package metadata. No production dependencies are declared. The current-source private artifact keeps this metadata/version; no release number, registry availability or coordinated Flutter freshness is inferred.

Current scripts **must not be used** for this milestone:

- prebuild deletes source-tree dist; pretest deletes source-tree .test-build.
- prepack invokes npm run build and thus lifecycle commands.
- test uses a broad `.test-build/tests/**/*.test.js` wildcard, including unrelated/held Media work.
- typecheck includes the broad test tsconfig. postbuild is a Node shell snippet intended to create the dist ESM package marker; do not evaluate that script text. Write the reviewed marker as plain staged JSON instead.

The library tsconfig targets ES2020/DOM, ESNext/Bundler, strict declarations/declaration maps/source maps; rootDir `.`, output dist; includes index.ts and src/**/*.ts. Filename inventory observes178 source TS files, no source JSON files and no symlinks under src. The test config extends it but switches CommonJS/Node and includes **all** tests; narrow it in a generated stage-only config, not by editing shared source.

Installed `supersosdk/node_modules/typescript/package.json` is5.9.3, matching package-lock v3's exact TypeScript5.9.3 entry. Its bin/tsc, lib/_tsc.js, lib.es2020.d.ts and lib.dom.d.ts were observed as regular files and fingerprinted in the companion JSON. No @types/node exists there, but the current `tests/node-shims.d.ts` explicitly supplies the builtin test/assert ambient declarations. Node24.7.0 was already observed by the accepted readiness inventory; this task did not run it again. These prerequisites are sufficient to **attempt** the proposed compiler/mock test/stdlib pack without an install, not proof that compilation succeeds. No Vite/native bundler is required for this SDK-only milestone.

## Exact input allowlist and provenance

Create a new exclusive `.run/functions/sdk-current-source-<unique>/` only after execution release. All path walks must reject symlinks/nonregular files/escape and preserve a fixed source snapshot; never copy the repository recursively or reuse an accepted run.

Source copy into `sdk/`:

1. `supersosdk/package.json`, `package-lock.json`, `tsconfig.json`, `tsconfig.test.json`, `index.ts`, `README.md`, `CHANGELOG.md`, `LICENSE`.
2. Exactly the current regular `src/**/*.ts` filenames enumerated in the companion JSON (178 observed). This is the official package's complete library compile surface, including ordinary Media TypeScript library declarations/implementation as required by its public root; compilation is not Media runtime/interop acceptance.
3. For the finite test stage only: `tests/node-shims.d.ts`, `tests/helpers.ts`, `tests/functions-contract.test.ts`. No other test file, `tests/interop/**`, native addon/probe, script or diagnostic helper.

Explicitly exclude `.env*`, credential/certificate/key/passfile/config secrets, dotfiles, .git, node_modules, dist, .test-build, coverage/logs, archives, devices, ignored local files and all unrelated backend/frontend/Flutter trees. Do not follow paths mentioned inside docs or metadata. A missing/changed/extra required source file stops the snapshot; no recovery from another worktree.

Record each approved source's relative path, size, SHA-256 and exact mode before copying; require copied bytes match and original source hashes stay unchanged afterward. Record package/lock/config identity plus installed compiler package/tool hashes and Node identity. Read the installed TypeScript tooltree as **read-only tool input**, not a source dependency to install or modify. Pin/hash its complete required compiler/builtin declaration inventory at execution start; the four leaf fingerprints already captured are a planning baseline, not a claim to cover every builtin declaration transitively.

No `.npmrc`, npm cache, HOME package configuration or registry token is read. Package-lock integrity/registry strings are provenance metadata only, not permission to fetch. SDK has no production dependency install step. Compiler builtin lib resolution uses its explicit approved tooltree; no broad node_modules copy/symlink into staging. If resolution escapes the staged source +approved TypeScript libs or needs undeclared packages, stop and report rather than install/fall back.

## Stage-only configuration and exact command sequence proposed

All commands below are **unexecuted templates requiring root release**, in a controlled child retaining the actual HOME **unchanged**, with an explicit clean allowlist for other environment settings/PATH/locale and an owned TMPDIR. Never substitute, unset or repurpose HOME, home or CODEX_HOME; no credential/env-config reads are authorized. Omit inherited NODE_OPTIONS/NODE_PATH, package/auth/proxy variables and env-file loading. No credential values in command/logs. A real approved outbound-network denial is an execution gate; environment “offline” labels alone are not enforcement. Do not install a sandbox or recreate a held test to claim that gate.

1. Materialize the allowed bytes and create stage-only `sdk/tsconfig.build-isolated.json`, extending the copied `./tsconfig.json`, with compilerOptions `outDir:"./dist"`, `rootDir:"."`, `types:[]`, `incremental:false`, `noEmitOnError:true`. Preserve the actual target/module/lib/strict/declaration/map settings. The explicit empty automatic-type list prevents ancestor ambient-package discovery; any newly exposed missing dependency is a real gap, not a reason for implicit global resolution. No plugins or source scripts are evaluated.
2. From the staged sdk directory, run the existing pinned compiler explicitly, bypassing npm/lifecycles:

   ```text
   /opt/homebrew/bin/node <worktree>/supersosdk/node_modules/typescript/bin/tsc \
     -p <run>/sdk/tsconfig.build-isolated.json --pretty false --listFiles
   ```

   All compiler outputs stay inside the new sdk/dist; no source-tree deletion or output reuse. Capture exit and the resolved file ledger, requiring every input within the reviewed staged library or pinned compiler libs. A nonzero exit forbids candidate acceptance/packing. TypeScript source compilation does not execute tenant Functions, SDK scripts or native addons.
3. Write `sdk/dist/package.json` as valid UTF-8 JSON `{"type":"module"}` plus an **actual newline** using a structured file write, not a shell/JS lifecycle snippet. Verify parse and package-root main/module/types exist. It declares the emitted ESNext context; it does not rewrite the source package's version or global module configuration.
4. Create `sdk/tsconfig.functions-test-isolated.json` extending copied `./tsconfig.test.json`, overriding `include:[]`, `files:["index.ts","tests/node-shims.d.ts","tests/helpers.ts","tests/functions-contract.test.ts"]` and compilerOptions `outDir:"./.functions-test-build"`, `types:[]`, `incremental:false`, `noEmitOnError:true`. CommonJS/Node/declarations-off settings remain inherited. This explicitly avoids inherited all-test inclusion. Use the same pinned node/compiler with this exact project and `--pretty false --listFiles`. Write only an owned test-output `package.json` with `type:commonjs` if needed for unambiguous execution context; never put it into the package artifact.
5. After successful compilation/resolution audit, run **one exact emitted file**:

   ```text
   /opt/homebrew/bin/node --test <run>/sdk/.functions-test-build/tests/functions-contract.test.js
   ```

   The existing seven cases cover five methods/four routes and mutation headers, terminal failure +409/410, unsafe serialization/path rejection, shared timeout/caller abort, malformed outcomes, uncertain-transport same-key replay and accessor/toJSON rejection. HTTP is replaced by the existing mocks; keys/tokens are synthetic. No real API/runtime/provider is invoked. No npm test, glob, all-module suite, Media interop, native-addon probe or browser command. Preserve all failures/skips rather than reducing the list after a failure.

The existing shared helper imports ordinary `MediaModule`, and the package-root import brings in the full normal SDK library. `newMedia` is not used by this Functions file. This is an explicit dependency of the proposed **Functions-only mock test**, not hidden Media-test execution or a native-addon workaround. The stage contains no Media test/interop/probe fixture and no addon dependency is declared. Root must include this ordinary-library load in the exact execution decision; do not inspect/reconstruct held Media internals to qualify it. No no-addons trick is proposed to rerun a held test.

## Private pack without lifecycle execution

After successful source/config/output review, use a root-approved trusted standard-library pack step, **not npm pack/prepack**. It must implement the existing package.json inclusion contract explicitly rather than create a new SDK/client:

- Single `package/` root; regular generated `dist/**` JS/declarations/maps +the valid dist/package.json marker, and exact copied root package.json/README.md/LICENSE/CHANGELOG.md. No src/tests/node_modules/.run/config/env/build logs, compiler/test output or hidden file. Current file contract predicts the same class of payload as the retained721-file archive, but do not force a count or claim equality before actual compilation/list comparison.
- Validate every entry as a regular no-follow file inside reviewed staged output, with bounded canonical paths/no collisions. Use USTAR only; fail on unsupported names/size rather than silently emit PAX. Fixed sorted entry order, mtime0, uid/gid0, empty owner names, sanitized0644 files and optional0755 directory headers; deterministic single-member gzip with mtime0/empty filename. These are private artifact encoding choices, not source-file permission changes.
- Archive name can include its private run/digest, but embedded package name/version remain actual `supersosdk`/0.5.2. Record complete file allowlist, lengths/SHA, source/config/compiler manifest hash, archive length/SHA and every command outcome. A private local file is not a registry release/signature/SRI trust result. Never invoke install/publish or mutate package-lock/version/skill inventories.
- Validate the new private npm archive in memory with the independently reviewed preparer's **npm ordinary-USTAR** validator only after separate explicit scope; no actual consumer staging/extraction unless released. It cannot claim current Flutter freshness or coordinated cross-SDK/platform acceptance by pairing with an old archive. Keep previous archives/captures untouched.

No persistent builder is required merely to run this reviewed recipe. If root wants reusable automation, propose a separate NEW `acceptance/functions-external/build_npm_candidate.py` plus narrow pure tests/README, with explicit execution decision and constrained process inputs/outputs; do not add subprocess/build behavior back into the reviewed inert preparer. No such source is created by this task.

## Stop conditions and evidence boundaries

Stop before commands if outbound network denial, immutable source snapshot, safe owned output or pinned compiler resolution cannot be established. Stop on missing dependency/library, source/tool drift, unexpected source/test file, extra resolution, emitted file outside allowlist, compile/mock failure, archive mismatch or unsafe packaging. No source/global-cache repair, network fallback, broader SDK/Media test or held acceptance retry. Exact current source and standalone tooltree can be reviewed without entering private worker/oracle/Auth/sourceguard/assembly scopes.

A successful future compile/mock/pack would close only the explicitly reviewed private npm candidate milestone. External React bundling, Flutter current-source artifact, actual web/native platforms/devices, live Development/Staging runtimes and services, published package verification, skill release synchronization and owner release remain independent. Existing historical reports remain historical. Root/independent plan review and exact execution ownership release are the next action; this document performs none of the recipe.

## SB01 metadata correction and preserved history

The initial plan incorrectly proposed a fresh owned HOME. Developer policy forbids repurposing HOME; the corrected recipe preserves the actual HOME unchanged, cleans only explicitly approved other environment settings and uses owned TMPDIR. No command was executed under the initial proposal. Exact initial document/JSON bytes and hashes are preserved at `.run/functions/sdk-source-plan-SB01-before-_wbngifa`; initial document SHA `b779feeaa759f7afa1ee5fd5d38663f94077665da45dbe44b5776d64d54a2450`, JSON SHA `a2bb11190aaac6e6217961343987d40ef2a591819de0533e8c8284cf17a3488f`. This is historical proposal evidence, not an execution baseline. Root separately recorded a trivial first-party Node OS-profile precondition result; it is not SDK compilation/mock/package or tenant/browser qualification. Exact SDK execution release and independent plan review remain required.
