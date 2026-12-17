# Current-source SDK build plan review

Scoped design pass, conditional on root's explicit execution release. This review does not approve a built candidate or record compilation/test/package success. The two decisions below are separate.

## Installed profile precondition

Task and result metadata are identical. Saved profile bytes hash to `5c358b8d847211333e7ba22df82d84f796b5f30a41a2682209a949d783adbd08`: version 1, allow default, deny network*. Saved stdout is the exact 36-byte static marker; stderr is empty; exit 0 is recorded. This supports successful trivial Node invocation with the supplied profile. No network attempt was made, so it is not an exercised network-denial test. Allow-default is not filesystem confinement, credential isolation, SDK/compiler compatibility, browser acceptance or hostile tenant isolation. No probe was rerun.

## Corrected recipe

The frozen document `ce1eea895a6ca4467e321a18cb60f8a8bb4f942aed8a3a4a4041d89d55e2f777` and JSON `06f7be69e503e2b2194778f607404cb71ab88444997376dd1fd3d9ab3560c3b1` match the author freeze. The JSON enumerates 178 unique relative source TS filenames and a finite three-file test input set. Original SB01 document/JSON hashes were checked against preserved metadata bytes; the rejected owned-HOME proposal remains historical, not an executed baseline.

SB01 now preserves actual HOME unchanged and uses a clean allowlist for other settings plus owned TMPDIR. The recipe avoids npm, all lifecycle scripts, broad tests, install/cache/registry operations and source-tree outputs. Stage-only explicit configs, automatic types disabled, fixed compiler paths, resolution-ledger audit, seven Functions mock cases and deterministic private standard-library packaging form a coherent bounded attempt. Ordinary SDK root/helper Media JavaScript loading is disclosed; no held Media fixture, addon, probe or interop qualification is inferred. No new client or SDK API is proposed.

No blocking design discrepancy found. Root may release this exact attempt after recording the following execution gates:

1. Freeze an exclusive owned source snapshot and complete approved compiler/builtin inventory with per-file identity, no-follow regular-file checks and original/staged byte equality. The planning leaf hashes are not full compiler provenance. Record actual Node identity at execution; an older observed version is not current binary qualification.
2. Apply the reviewed deny-network profile to every compiler/test/pack child. Preserve actual HOME, clean other environment and reject fallback. Explicitly authorize the disclosed ordinary SDK-library load. The marker probe is not evidence that SDK execution has occurred.
3. Stop on unexpected resolution, source/tool drift or missing dependency; do not repair/install. Audit both --listFiles ledgers. Run only the exact emitted Functions file; require seven intended cases with zero failures/skips and preserve every result.
4. Review the trusted standard-library pack implementation/command before use, with fixed safe emitted-file inclusion, bounds, deterministic encoding and unchanged package identity. No npm lifecycle or subprocess fallback; no test/config/source/log payload in the package.
5. Independently review actual compiler/test/artifact evidence afterward. In-memory validation of the resulting archive requires its own explicit release; extraction, consumer/framework work and publication are not implied.

Only task/plan/precondition metadata and preserved metadata hashes were examined. No source payload, held Media internals, compiler, SDK tests, source copy, extraction, pack, install or network operation was performed. A future success closes only a private npm current-source milestone; current Flutter, React/framework/platform/device, live services/runtime/stages, published package/skill synchronization and owner release remain separate gates.
