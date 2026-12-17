# Fresh React consumer of the current private npm artifact

Approval requested before staging or commands. This plan proposes a **manually assembled offline consumer**, not an npm installation or new registry/lockfile resolution. No copy, extraction, module/native load, compiler, build, browser or network operation was performed.

## Inputs and observed prerequisites

Use only the four existing `acceptance/functions-external/react` files, exact current private npm archive `0395ff4bf658f8cc4a696d2f9092aa63d12d4f66e4cef1e31d75aafd784e6d5f` (314,136bytes/721members), and the existing owned `.run/functions/sdk-verification/react-current` dependency metadata/tool tree after a full execution-time snapshot. The companion JSON records fixture hashes, metadata hashes and21 installed package identities matching the historical lock versions: React/DOM19.2.3, types19.2.7/19.2.3, TS5.9.3, Vite6.4.1, Rollup4.70.2 and esbuild0.25.12 among their dependencies.

The old lock has73 entries including unavailable optional platforms and the OLD installed SDK artifact. Do not copy it into the new consumer as a new resolution claim. Preserve it only under provenance. Explicitly exclude the old installed supersosdk, old dist/source/logs and .bin symlinks. The approved21 package trees contain473 regular files, no observed internal symlinks/special files. Metadata enumeration is not content authenticity or binary qualification. Freeze complete per-file hashes/modes/lengths before any future copy and compare after execution; stop on drift. No global cache/Home/npm config or other worktree is used.

## Fresh owned assembly after release

Create an exclusive `.run/functions/react-current-artifact-<unique>/` with owned tmp/cache/empty-env/provenance/archives/react directories. Copy the exact four consumer files; generate only a local package.json referencing `file:../archives/exact-current-npm.tgz` and a narrow noEmit tsconfig. The historical package/lock metadata is evidence only; no npm command or lifecycle runs.

Reuse the inert preparer's reviewed `archive(raw,'npm')` validator, with the exact0395 digest/length and reviewed721-member map, then a separately root-reviewed bounded run-owned no-follow/exclusive dirfd writer to place only package members into `react/node_modules/supersosdk`. Do not invoke whole preparer make_plan/apply, which couples Flutter; no old Flutter artifact is silently paired. Require staged SDK bytes to match every archive member. No source-tree SDK alias, symlink, stale installed SDK or ancestor resolution fallback is allowed.

Copy only the exact21 approved installed dependency trees after their full snapshot, excluding .bin and root hidden lock metadata. Proposed bounds:5000files/depth20/32MiB per file/256MiB total, regular files only. Preserve tool executable modes in the owned copy. Missing native/optional dependency stops the attempt; never run install.js, npm scripts, package manager repair or download. Standard package metadata saying hasInstallScript does not authorize execution.

## Proposed exact commands and tool constraints

All children retain actual HOME unchanged, use clean approved other environment/PATH/locale and owned TMPDIR, and run under the already reviewed installed deny-network profile. Omit NODE_OPTIONS/NODE_PATH/npm/auth/proxy variables. Explicit ESBUILD_BINARY_PATH may point only to the staged known platform binary. Hash actual Node/profile/tool identities. Bound compiler/build time180s and logs, terminate only the owned child group on failure, and stop without retry/fallback.

1. `/usr/bin/sandbox-exec -f <profile> /opt/homebrew/bin/node <run>/react/node_modules/typescript/bin/tsc -p <run>/react/tsconfig.current.json --pretty false --noEmit --listFiles`.
2. `/usr/bin/sandbox-exec -f <profile> /opt/homebrew/bin/node <run>/build-current.mjs`.

The generated TypeScript config extends the copied fixture with files:[src/main.tsx], include:[], types:[], incremental:false and noEmit:true, preserving actual strict/target/lib/module/jsx settings. Audit declaration resolution to staged consumer/SDK/dependencies only. The SDK entry must be the0395 declaration tree, never the old installed package.

The root-reviewed build wrapper imports the explicit staged Vite API and calls build with configFile:false, fresh root/outDir, owned empty envDir, publicDir:false, owned cacheDir and inline empty PostCSS plugins. Do not discover parent configs, .env files or external plugins. Keep generated output in fresh dist (emptyOutDir:false), emit manifest, disable sourcemaps, and use treeshake:false to retain the fixture's static exported method surface. A minimal trusted ledger plugin records actual module/import IDs, separates Vite virtual IDs and rejects filesystem inputs outside the fixed stage. Require supersosdk module IDs to bind to0395 bytes; typecheck alone does not establish that bundle input.

Root execution release must explicitly include the existing engineering Rollup darwin-arm64 `.node`, esbuild executable and possible fsevents native dependency. Their names/types/sizes were inspected without loading them. The .bin tsc/vite/esbuild links are not used; explicit regular tool entries are used. These engineering tools are distinct from held Media addon/probe activity. This plan does not authorize a binary load, alternate tool installation or host/runtime qualification.

## Functional scope and result acceptance

The existing helper defines real login and five Functions method calls but is never invoked at startup and constructs no configured client. The App renders static pending-acceptance text. Compiler/bundler parsing is not execution of that helper or the emitted browser app. No credentials, API/auth calls, custom client/service/HTTP adapter or SDK transport workaround is added.

After a separately released attempt, require exact input/staged/artifact byte ledgers, compiler0/allowed resolution, Vite0/allowed SDK module graph, owned output hashes and unchanged originals/tool/archive. Preserve every failure and stop. Independent actual evidence review is required. A success covers static React bundler/type compatibility of this private npm artifact only; it does not prove browser behavior, auth/service/runtime/Development/Staging, published package, live Functions workflow, current Flutter or coordinated SDK/platform readiness.

The exact generated writer/build-wrapper content and execution ownership are root's next review/release decision. No persistent automation or inert-preparer subprocess modification is proposed.
