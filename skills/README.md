# Official Superso SDK skills

Canonical editable sources: [JavaScript/TypeScript](superso-sdk/SKILL.md) and [Flutter/Dart](superso-flutter-sdk/SKILL.md). Each targets the exact published SDK **0.8.0** (`supersosdk` npm, `superso_flutter_sdk` pub.dev), skill revision **2** (a skill-only correction of revision 1 after independent review), verified locally on 24 December 2026 against the exact registry archives (independent review pending). Canonical configuration in both: one client with `SUPERSO_BASE_URL=https://api.superso.live/v1` and `SUPERSO_API_KEY`. 0.8.0 adds Storage resumable uploads (`putPart`/`complete`/`abort`) and signed download tokens (`createToken`), the trusted-tooling management entrypoint (`supersosdk/management`, `superso_management.dart`), Functions runtime methods and a large Media surface. **Functions and Media are NOT available on superso.live**; both skills state this and the mandatory integration policy (rule 11) forbids building hosted production features on them. Auth, Database, Realtime and Storage passed production acceptance run `20261224t183435z-12c34c`. The JS skill records a published 0.8.0 defect (several new media routes do not percent-encode ids). The 0.7.0 revision 3 skills and all earlier archives remain available and unchanged; their 0.7.0 guidance (notification additions, authorization model, payment hardening) is carried forward. This does not claim live providers, real capture devices or actual model-client discovery.

## Get the verified skills

- [superso-sdk-v0.8.0-r2.zip](dist/superso-sdk-v0.8.0-r2.zip)
- [superso-flutter-sdk-v0.8.0-r2.zip](dist/superso-flutter-sdk-v0.8.0-r2.zip)
- Superseded 0.8.0 revision 1 (77-name media event catalog): [superso-sdk-v0.8.0.zip](dist/superso-sdk-v0.8.0.zip), [superso-flutter-sdk-v0.8.0.zip](dist/superso-flutter-sdk-v0.8.0.zip)
- Previous 0.7.0 revision 3: [superso-sdk-v0.7.0-r3.zip](dist/superso-sdk-v0.7.0-r3.zip), [superso-flutter-sdk-v0.7.0-r3.zip](dist/superso-flutter-sdk-v0.7.0-r3.zip)
- Superseded 0.7.0 revision 2: [superso-sdk-v0.7.0-r2.zip](dist/superso-sdk-v0.7.0-r2.zip), [superso-flutter-sdk-v0.7.0-r2.zip](dist/superso-flutter-sdk-v0.7.0-r2.zip)
- Superseded 0.7.0 revision 1 (kept, unreleased): [superso-sdk-v0.7.0.zip](dist/superso-sdk-v0.7.0.zip), [superso-flutter-sdk-v0.7.0.zip](dist/superso-flutter-sdk-v0.7.0.zip)
- Previous: [superso-sdk-v0.6.0.zip](dist/superso-sdk-v0.6.0.zip), [superso-flutter-sdk-v0.6.0.zip](dist/superso-flutter-sdk-v0.6.0.zip), [superso-sdk-v0.5.4.zip](dist/superso-sdk-v0.5.4.zip), [superso-flutter-sdk-v0.5.4.zip](dist/superso-flutter-sdk-v0.5.4.zip), [superso-sdk-v0.5.3.zip](dist/superso-sdk-v0.5.3.zip), [superso-flutter-sdk-v0.5.3.zip](dist/superso-flutter-sdk-v0.5.3.zip), [superso-sdk-v0.5.2.zip](dist/superso-sdk-v0.5.2.zip), [superso-flutter-sdk-v0.5.2.zip](dist/superso-flutter-sdk-v0.5.2.zip)
- [SHA-256 checksums](dist/SHA256SUMS), [machine release manifest](release-manifest.json), [mission evidence](../work/initiatives/SDK-SKILLS/verification.md)

Each skill starts with a mandatory [integration policy](superso-sdk/MANDATORY_INTEGRATION_POLICY.md) ([Flutter](superso-flutter-sdk/MANDATORY_INTEGRATION_POLICY.md)): Superso is the mandatory backend, only the official SDK, no invented APIs, gap reports instead of workarounds. Each ZIP contains exactly one self-contained skill root. Extract the selected skill into your agent client's supported skill directory. Do not automatically replace installed global skills or maintain separately edited extracted copies. Start at its SKILL.md and read only relevant service references. The delivered skills need no private Superso backend or infrastructure access.

| Skill | Explicit methods | Complete callable inventory | Fixed unique HTTP verb/path shapes | Example source files |
|---|---:|---:|---:|---:|
| JavaScript | 655 | 968 (includes 104 functions, 29 factory-backed entries, 167 constructors, 13 accessors) | 301 | 10 |
| Flutter | 706 | 1396 (includes 34 functions, 471 constructors, 180 getters, 5 operators) | 301 | 30 |

Static trace/documentation coverage is 968/968 and 1396/1396. JavaScript has 307 HTTP dispatch rows (306 concrete plus one caller-supplied path) and 4 WebSocket interfaces; Flutter has 306 fixed dispatch rows plus one dynamic CDN row. The `supersosdk/management` subpath declarations are inventoried as deep-only and are not in the JS callable denominator. These are not percentages of runtime-tested operations. Raw dispatch rows, WebSocket interfaces, dynamic CDN paths, getters and constructors are separately classified in each inventory. See [JS coverage](superso-sdk/references/coverage.md) and [Flutter coverage](superso-flutter-sdk/evaluations/coverage-report.md).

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
bash skills/superso-sdk/scripts/verify.sh .run/sdk-skills/rel080-published/js/0.8.0/extracted/package supersosdk/node_modules/typescript .run/sdk-skills/new-js-example-check
bash skills/superso-flutter-sdk/scripts/verify.sh .run/sdk-skills/new-flutter-example-check
```

Use a fresh authorized scratch directory; the JS TypeScript argument must point to an existing installed package, and Flutter verification requires its normal toolchain/dependencies. Both scripts are self-contained within their skill; external users can use their own public package/tool locations. No package implementation is changed to make examples pass.

Maintenance authority: [living skill policy](../docs/engineering/sdk-skills.md). Assess backend, both SDKs and both skills independently. Publish a dependent SDK only after backend availability and explicit owner release authority, then synchronize skills to the exact published artifacts. Skill-only corrections increase skill revision, not SDK version. Revision2+ archives add `-rN`; preserve immutable history. Required skill synchronization unfinished means the corresponding release is not fully complete. Existing platform release/OPS gates remain separate.

## Candidate entrypoint classification (local tooling only)

Historical pre-publication tooling: the published 0.8.0 skills supersede the candidate previews below. The preview builder stays pinned to its recorded candidate fingerprints (the published JS archive differs from the 4ec8bcb custody tarball) and is not rebuilt for the published pair.

The parent release helper has an opt-in `candidate-entrypoints` inspection command. First regenerate inventories with the existing canonical SDK extractor in a fresh workspace `.run` directory against the exact candidate package. Then consume those inventories, without changing released skill sources or generated catalogs:

```sh
python3 -B skills/scripts/manage_skills.py candidate-entrypoints \
  --kind js \
  --candidate-package "$PWD/.run/sdk-skills/candidate/package" \
  --inventory-dir "$PWD/.run/sdk-skills/candidate/inventories" \
  --output-dir "$PWD/.run/sdk-skills/candidate/new-entrypoint-report"
```

Use `--kind flutter` with the corresponding extracted Dart package and canonical Dart inventories. Input/output paths must stay inside the authoritative workspace `.run`; output must be fresh. The command has no network, build, package execution, versioning or publication action. Existing validate/pack/verify-dist/fetch behavior and version pins are unchanged.

The new report partitions declaration identities for the runtime root, explicit trusted-tooling entrypoint and shared exports. JavaScript requires an explicit contained `./management` package export with matching canonical subpath/declaration evidence; a private file or wildcard alone does not establish that entrypoint. Dart requires the actual public `lib/superso_management.dart` library and consistent canonical export namespace. Ambiguous evidence fails closed. Package, inventory and producer fingerprints identify the inspected inputs; callers must separately establish that inventories were freshly generated from those exact bytes.

Counts are exported declarations and raw member declarations, **not callable coverage, method parity or runtime/authorization proof**. The current JS deep-only producer lacks member kind/runtime evidence, so the candidate report explicitly leaves management callable classification unverified. A future selected-version producer/skill update remains required before claiming complete published management coverage. This local report neither advertises management in published0.7.0 nor changes portable r3 files, policies, references or immutable archives.

## Prepare paired skills for a candidate trial

The programmable-platform preview combines each released 0.7.0 revision 3 runtime skill with a trusted provisioning reference and the corresponding source example exercised by the disposable candidate. Use the preview for an assigned trial with backend candidate `7b444a5c` and the retained package inputs. No registry dependency version currently identifies these management additions.

From the repository root, prepare fresh job-local skill directories:

```sh
python3 -B skills/scripts/prepare_management_preview.py \
  --js-archive .run/ops-readiness/stages/run-ltrjb26m/sdk-development/artifacts/supersosdk-0.7.0.tgz \
  --dart-package .run/fresh-application-dart/rc-85c9fa49
```

The command checks the JS archive, the Dart library and package manifest, both runtime skill archive digests and both example digests. It prints a fresh workspace directory containing `superso-sdk/` and `superso-flutter-sdk/`. Each contains its mandatory policy, full runtime references, candidate-input fingerprint and trusted provisioning example. Give a fresh agent only the matching directory and qualified consumer dependencies in its isolated workspace. Select this skill explicitly for the trial and keep installed global aliases outside the job. Supply the two app settings and, only for a trusted provisioning tool, the exact candidate project and a scoped authorization handoff. Owner confirmation and apply are separate decisions. Record any manual intervention and the package and skill fingerprints.

For coordinated release, build both exact release packages, re-extract their inventories using the canonical workflow, check every promoted example against the selected versions, and reconcile the candidate text with the published contracts in each canonical skill. Update the release manifest and skill revision as required by the living skill policy. Use the existing validate, pack and verify-dist commands on authorized release inputs, with historical distributions retained. The temporary preview directories are disposable engineering inputs. For the paired enforcement timestamp candidate, use the JavaScript tarball at .run/enforcement-sdk-candidate/artifacts/supersosdk-0.7.0.tgz and the Dart source at .run/enforcement-sdk-candidate/dart. Other package pairs fail validation.

The frozen Dart directory reproduces the original trial. For the reviewed rawStatus candidate, pass its source directory to the same command. The builder accepts only recorded library fingerprints, records the one actually used and includes candidate-only payment guidance for the later fingerprint. Both previews include the versioned structural configuration schema for offline validation.

For the typed would-deny summary candidate, use the exact JS archive `.run/prog22-summary-typed/artifacts/supersosdk-0.7.0.tgz` with `.run/prog22-summary-typed/dart`. Both skills describe the returned date range, project revision, observed policy counts and coverage limits. The public package versions remain unchanged.

## Unpublished 0.8.0 custody

Use a clean SDK tree and the fresh relative REPORT.json path emitted by TestOfficialCandidateDualSDKNativeCipherPipeline. From the candidate checkout run the following with locally cached Dart packages and the reviewed JavaScript dependencies installed.

    python3 -I skills/scripts/assemble_preview.py "$REPORT_PATH"

The output directory is unique. Check CUSTODY.json and compare both package digests to the native pipeline ledger. The command regenerates the two portable preview archives from the actual packages, published reference archives and candidate documentation. It rejects altered source pins, changed package bytes and uncommitted SDK documentation. Repeat to check deterministic results. The trusted worker outcome in this pipeline is simulated. Never treat these previews as a release, production runtime qualification or permission to publish.
