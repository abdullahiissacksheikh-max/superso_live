# Official Superso SDK skills

Canonical editable sources: [JavaScript/TypeScript](superso-sdk/SKILL.md) and [Flutter/Dart](superso-flutter-sdk/SKILL.md). Each targets the exact published SDK **0.7.0** (`supersosdk` npm, `superso_flutter_sdk` pub.dev), skill revision **3**. Canonical configuration in both: one client with `SUPERSO_BASE_URL=https://api.superso.live/v1` and `SUPERSO_API_KEY`. The 0.7.0 revision 3 skills (revisions 1 and 2 superseded; archives kept) were verified locally against the exact published packages (independent review pending); the 0.6.0 revisions (independent review (AI): PASS-WITH-CORRECTIONS, corrections applied) and 0.5.4 likewise. 0.7.0 adds eight notification methods (`queue.retry`, `preferences.categories/languages/preview`, `getEventTemplates`, `testEvent` which really delivers unless `dry_run`/`dryRun` is true, and `notification.channels.list/get`), makes `userId` optional (token-bound) on notification preferences and devices, documents that only `preferences.listAll` is project-wide and needs a trusted server key (`preferences.list` is scoped to the signed-in user; the published 0.7.0 package README/CHANGELOG/doc comments still say otherwise, the skills are the corrected statement), and records the now-live backend behaviour (payment reads need the user's token or a trusted / `payments:server` key; owner-ruled realtime subscriptions; peer-admin protection; dashboard and end-user tokens are not interchangeable). Four backend alias routes are intentionally not SDK methods. The 0.6.0 authorization model, strict versioned base URL, `auth.users.create`, `auth.devices` and typed policy errors, and the 0.5.4 payment hardening guidance are retained. This does not claim live providers, real capture devices or actual model-client discovery. The 0.5.2, 0.5.3, 0.5.4 and 0.6.0 archives remain available and unchanged.

## Get the verified skills

- [superso-sdk-v0.7.0-r3.zip](dist/superso-sdk-v0.7.0-r3.zip)
- [superso-flutter-sdk-v0.7.0-r3.zip](dist/superso-flutter-sdk-v0.7.0-r3.zip)
- Superseded 0.7.0 revision 2: [superso-sdk-v0.7.0-r2.zip](dist/superso-sdk-v0.7.0-r2.zip), [superso-flutter-sdk-v0.7.0-r2.zip](dist/superso-flutter-sdk-v0.7.0-r2.zip)
- Superseded 0.7.0 revision 1 (kept, unreleased): [superso-sdk-v0.7.0.zip](dist/superso-sdk-v0.7.0.zip), [superso-flutter-sdk-v0.7.0.zip](dist/superso-flutter-sdk-v0.7.0.zip)
- Previous: [superso-sdk-v0.6.0.zip](dist/superso-sdk-v0.6.0.zip), [superso-flutter-sdk-v0.6.0.zip](dist/superso-flutter-sdk-v0.6.0.zip), [superso-sdk-v0.5.4.zip](dist/superso-sdk-v0.5.4.zip), [superso-flutter-sdk-v0.5.4.zip](dist/superso-flutter-sdk-v0.5.4.zip), [superso-sdk-v0.5.3.zip](dist/superso-sdk-v0.5.3.zip), [superso-flutter-sdk-v0.5.3.zip](dist/superso-flutter-sdk-v0.5.3.zip), [superso-sdk-v0.5.2.zip](dist/superso-sdk-v0.5.2.zip), [superso-flutter-sdk-v0.5.2.zip](dist/superso-flutter-sdk-v0.5.2.zip)
- [SHA-256 checksums](dist/SHA256SUMS), [machine release manifest](release-manifest.json), [mission evidence](../work/initiatives/SDK-SKILLS/verification.md)

Each skill starts with a mandatory [integration policy](superso-sdk/MANDATORY_INTEGRATION_POLICY.md) ([Flutter](superso-flutter-sdk/MANDATORY_INTEGRATION_POLICY.md)): Superso is the mandatory backend, only the official SDK, no invented APIs, gap reports instead of workarounds. Each ZIP contains exactly one self-contained skill root. Extract the selected skill into your agent client's supported skill directory. Do not automatically replace installed global skills or maintain separately edited extracted copies. Start at its SKILL.md and read only relevant service references. The delivered skills need no private Superso backend or infrastructure access.

| Skill | Explicit methods | Complete callable inventory | Fixed unique HTTP verb/path shapes | Example source files |
|---|---:|---:|---:|---:|
| JavaScript | 567 | 873 (includes 103 functions, 29 factory-backed entries, 161 constructors, 13 accessors) | 256 | 10 |
| Flutter | 576 | 1081 (includes 32 functions, 377 constructors, 91 getters, 5 operators) | 256 | 29 |

Static trace/documentation coverage is 873/873 and 1081/1081. JavaScript has 261 HTTP dispatch rows (260 concrete plus one caller-supplied path) and 4 WebSocket interfaces; Flutter has 259 fixed dispatch rows plus one dynamic CDN row. These are not percentages of runtime-tested operations. Raw dispatch rows, WebSocket interfaces, dynamic CDN paths, getters and constructors are separately classified in each inventory. See [JS coverage](superso-sdk/references/coverage.md) and [Flutter coverage](superso-flutter-sdk/evaluations/coverage-report.md).

## Validate and package

From the authoritative repository root, with existing Python3, Node/TypeScript and Flutter/Dart tools as appropriate:

```sh
python3 -B skills/scripts/manage_skills.py validate
python3 -B -m unittest discover -s skills/scripts -p 'test_manage_skills.py'
python3 -B skills/scripts/manage_skills.py pack
python3 -B skills/scripts/manage_skills.py verify-dist
```

Validation pins source/version/package/coverage fingerprints; it is not an API semantic or runtime test. Pack is deterministic and refuses to overwrite a different archive at a released name; increase the skill revision for a genuine correction. Historical release records and checksums remain append-only across new revisions. Verify-dist checks hash, CRC/content and safely extracts to disposable repository-local directories, then revalidates portable sources. No global install or publication.

On a fresh checkout, acquire pinned public SDK archives with `python3 -B skills/scripts/manage_skills.py fetch`. Existing nonempty extraction directories are deliberately refused. To reproduce without replacing accepted inputs, choose a **new** directory with `fetch --package-dir .run/sdk-skills/new-inputs`, then pass that same option to validate/pack. Downloads are limited to official registries and pinned SHA-256; no credentials/provider calls. Provenance also retains the 0.5.1, 0.5.2, 0.5.3, 0.5.4 and 0.6.0 archives for exact version comparisons.

Re-run actual example/inventory verification only when affected:

```sh
bash skills/superso-sdk/scripts/verify.sh .run/sdk-skills/packages-070/js/0.7.0/extracted/package supersosdk/node_modules/typescript .run/sdk-skills/new-js-example-check
bash skills/superso-flutter-sdk/scripts/verify.sh .run/sdk-skills/new-flutter-example-check
```

Use a fresh authorized scratch directory; the JS TypeScript argument must point to an existing installed package, and Flutter verification requires its normal toolchain/dependencies. Both scripts are self-contained within their skill; external users can use their own public package/tool locations. No package implementation is changed to make examples pass.

Maintenance authority: [living skill policy](../docs/engineering/sdk-skills.md). Assess backend, both SDKs and both skills independently. Publish a dependent SDK only after backend availability and explicit owner release authority, then synchronize skills to the exact published artifacts. Skill-only corrections increase skill revision, not SDK version. Revision2+ archives add `-rN`; preserve immutable history. Required skill synchronization unfinished means the corresponding release is not fully complete. Existing platform release/OPS gates remain separate.
