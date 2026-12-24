# REL-SDK-080 — supersosdk 0.8.0 and superso_flutter_sdk 0.8.0 release preparation

Status: done

Pending → in-progress → approval, 24 December 2026. This is the parallel SDK preparation workstream of [ENG-048](ENG-048.md) milestones M7, M8 and M9, done under the owner's parallel-execution instruction. Branch `prep/sdk-0.8.0-release`, created from `integration/final-completion` 7c45551. Nothing was published, pushed, tagged or deployed. No production host, registry write or secret was touched. Decisions needed: the owner (Functions handling, publication) and the ENG-048 master (custody regeneration, release-branch resync). An independent reviewer is not yet assigned.

## Scope and file ownership

- Owned: `supersosdk/CHANGELOG.md`, `supersosdk/README.md`, `superso_flutter_sdk/CHANGELOG.md`, `superso_flutter_sdk/README.md`, this record, [release manifest](../../releases/reports/SDK-0.8.0-candidate.md), one registry row each in the [task registry](../TASK_REGISTRY.md) and the [release registry](../../releases/RELEASE_REGISTRY.md).
- Synced, not edited: the exact candidate SDK bytes and custody manifests from `integration/functions-production` 4ec8bcb (commit c16566f). This is the source that the dedicated `release/0.8.0` branches and the 23 December custody record match. It was nine files ahead of `integration/final-completion`.
- Not touched: SDK source code, tests, canonical skill sources (`skills/superso-sdk`, `skills/superso-flutter-sdk`), ENG-048, backend.

## Measured results (24 December 2026, macOS arm64, this worktree)

| Check | Candidate | Result |
|---|---|---|
| JS `npm ci`, `npm run typecheck` | c16566f | pass |
| JS `npm test` | c16566f | 316 tests, 316 pass, 0 fail, 0 skipped |
| JS `npm run build`, `npm pack --dry-run` | c16566f | pass, 773 files, 419.2 kB |
| JS `npm pack` (local file only) | f9c0e53 | `supersosdk-0.8.0.tgz` sha256 `eaec1d90c4523e65cd59886682029e4d69ab2be4af632b027e65f53373db85da`. No tests or env files in the tarball. |
| Flutter 3.38.5 `flutter pub get`, `flutter analyze` | c16566f | no issues |
| Flutter `flutter test` | c16566f | 367 pass, all passed |
| Flutter `flutter pub publish --dry-run` (no upload) | c16566f and f9c0e53 | 0 warnings, 257 KB |
| `dart format --set-exit-if-changed lib test` | c16566f | **14 files would be reformatted** (pre-existing: functions, management models, media, four tests). Not changed, because these are pinned custody files. |
| Custody source pins (`ci/candidate-check.py` manifest step) | c16566f | matched (6 pipeline and 70 Flutter files) |
| Custody source pins | f9c0e53 | **mismatch, as expected.** The Flutter README and CHANGELOG are pinned, and the JS artifact digest covers README and CHANGELOG. |
| `manage_skills.py validate` with freshly fetched pinned 0.7.0 inputs | branch | 6 findings. 4 are expected SDK drift (source changed, version 0.8.0 differs from skill 0.7.0). 2 are pre-existing Flutter skill defects: VERSION checksum mismatch, and `evaluations/fresh-acceptance.md:22` links the git-ignored `acceptance-fixture/pubspec.lock` |
| `test_manage_skills.py` | branch | 35 tests OK |
| `check-docs.py` | branch | see [documentation check](#documentation-check) |

The registry-side 0.7.0 archives were downloaded read-only for comparison: npm `supersosdk-0.7.0.tgz` sha256 `e3b6ab33…843e`, pub.dev `superso_flutter_sdk-0.7.0.tar.gz` sha256 `0bacc4c4…52ae`.

## Contract delta against the published 0.7.0 packages

I compared the published 0.7.0 declarations with the candidate's built declarations (JS) and the published `lib/` with the candidate `lib/` (Dart).

- New: the Functions runtime module (5 methods). The management entrypoint (`supersosdk/management`, `superso_management.dart`). The Media AI, E2EE/frame cipher, membership, RTMP, SIP and recording surface. Storage resumable parts (`putPart`, `complete`, `abort`) and `files.createToken`.
- Changed: storage types. JS `StorageActionResult` and optional `cdn_url`. Dart upload `tags` fix and the Dart realtime connect-failure redaction (`REALTIME_CONNECT_FAILED`). JS `package.json` gains an `exports` map that keeps root, `./management` and `dist/*` deep paths resolvable.
- TypeScript-breaking, Media only: `CreateJobRequest` and `IssueViewerLeaseRequest` narrowing. Media AI, SIP and RTMP event IDs move to `ai_job_id`, `sip_leg_id` and `rtmp_source_id`. Migration notes are in the changelog. Media is not available on superso.live.

## What production verification exists

The only production evidence for this SDK line is the ENG-048 acceptance run `20261224t011155z-da222e` against `https://api.superso.live`. For each SDK it recorded 27 pass, 8 fail and 1 skip:

- Passed: auth key validation, the end-user session, database CRUD, query and batch, realtime connect, round trip and disconnect, and wrong-key isolation.
- Failed: all 8 storage checks, with "storage provider not configured" or "upload destination unavailable".
- Skipped: the foreign-key isolation check.
- Not covered: Functions, Media, management, notifications, payments and AI.

**Finding:** that run vendored an earlier candidate, not the current release candidate. The vendored JS tarball sha256 is `fbee49e8…` and the custody artifact is `6c0e4f08…`. The vendored storage `.d.ts` files and Flutter `realtime_socket.dart` differ from 4ec8bcb. The final acceptance must therefore be rerun on the exact release candidate, or with `./run.sh --published` after publication.

| Capability in 0.8.0 | Production status | 0.8.0 treatment |
|---|---|---|
| Auth, Database, Realtime (unchanged surface, plus Dart realtime redaction fix) | exercised on production with an earlier candidate | included |
| Storage resumable and `createToken` | **not verified**: project storage provider not configured | included; production acceptance is a publication gate |
| Management entrypoint | API live on production; SDK flow not exercised there | included, documented as trusted tooling only, not yet verified end to end |
| Functions | **not deployed on production** (M2/M4 open) | included as code, documented as NOT available on superso.live; owner decision below |
| Media | not deployed on production | included, documented as NOT available (owner decision, 23 December) |
| Notifications, Payments, AI | unchanged from 0.7.0 | included |

## Changes made (commit f9c0e53)

- Both changelogs. The 0.8.0 section was restructured into "Core changes", "Trusted developer tooling" and "Included but NOT available on superso.live" (Functions, Media). Media and Storage items were removed from the misfiled `### Functions` heading. The stale "Keep package versions unchanged pending the coordinated platform release" line was removed. The missing management-entrypoint entry was added. The notice no longer claims that Storage and Management are live.
- Both READMEs. The same availability notice. "Functions candidate (unreleased)" becomes an explicit not-available-on-superso.live section. The management sections are no longer labelled "UNRELEASED … no next release version is assigned".

These are documentation corrections only. They change pinned custody inputs.

## Impact assessment (release.md, sdk-skills.md)

| Component | Decision | Evidence |
|---|---|---|
| Backend | No change required by this task | documentation only |
| JS SDK `supersosdk` | **Minor release required** (0.7.0 → 0.8.0) | additive Functions, management, Media and Storage APIs. Breaking TypeScript narrowing is limited to Media request types, with migration notes; under 0.x this is acceptable as a minor release. |
| Flutter SDK `superso_flutter_sdk` | **Minor release required** (0.7.0 → 0.8.0) | additive Functions, management, Media and Storage APIs, plus a security fix (credential redaction) |
| JS skill | **New supported-version synchronization**, after publication | the canonical r3 targets 0.7.0. See the draft below. |
| Flutter skill | **New supported-version synchronization**, after publication; also fix the 2 pre-existing defects | see the draft below |

## Skill synchronization draft (pre-publication, not applied)

The canonical skill sources stay at 0.7.0 revision 3 until the exact 0.8.0 artifacts are published and verified (policy). The 23 December candidate previews (`superso-sdk-0.8.0-preview.zip`, `superso-flutter-sdk-0.8.0-preview.zip`) are bound to custody 4ec8bcb. After custody regeneration they must be rebuilt with `prepare_management_preview.py`. After publication, both skills need:

1. `sdkVersion` 0.8.0 and `skillRevision` 1. Archives `superso-sdk-v0.8.0.zip` and `superso-flutter-sdk-v0.8.0.zip`. Keep all older archives.
2. Inventories regenerated against the published tarballs: `fetch` pins plus a fresh extractor run, then the `candidate-entrypoints` report for `./management` and `superso_management.dart`.
3. Storage reference: resumable `putPart`, `complete` and `abort`, resume via status, server-selected chunk size, `files.createToken`. Direct uploads over about 4 MB return 413 (use resumable upload). Dart `file.download()` needs an anonymous CDN URL (use `createToken`). A storage provider must be configured for the project.
4. Management reference: classify it as trusted developer tooling with no application use. Explain credential-provider authority, and that owner confirmation is separate and cannot be created by the SDK.
5. Functions and Media: list the methods with the classification "included, not available on superso.live". The mandatory integration policy must tell agents not to build hosted production features on them, and to file a gap report instead of a workaround.
6. Flutter realtime: `REALTIME_CONNECT_FAILED`, and errors no longer contain credentials.
7. Flutter skill defects: replace the `acceptance-fixture/pubspec.lock` link, or make it portable, and refresh the VERSION checksum.
8. Run `validate`, the unit tests, `pack`, `verify-dist` and both example `verify.sh` scripts. Record an independent review.

## Publication blockers (in order)

1. **Storage production acceptance.** The owner saves the storage provider (S3 form, both key fields) for `eng048-acceptance`. Then `./run.sh` must pass all 36 checks on the exact release candidate (see the finding above).
2. **Functions handling (owner decision).** The owner rule says to publish SDK capabilities only after verifying the corresponding production functionality, and Functions is not verified. Option (a): publish 0.8.0 with the Functions code present and documented as NOT available, matching the 23 December Media decision. Option (b): exclude the Functions module from 0.8.0. This needs a source removal, test changes, custody regeneration, CI and review, and makes Functions a later minor release. This preparation implements (a)'s documentation and does not decide.
3. **Management treatment (owner decision).** Publish as documented trusted tooling that is not yet verified end to end, or verify one management read on production first.
4. **Custody regeneration and CI (master).** Accept f9c0e53. Regenerate `DUAL_SDK_NATIVE_PIPELINE.json` and the Flutter source manifest through `TestOfficialCandidateDualSDKNativeCipherPipeline`, not by editing hashes. Rebuild both skill previews. Rerun hosted CI. Resync the dedicated `release/0.8.0` branches (an owner-authorized push).
5. Independent review of this record and the changelog/README diff.
6. Backend ordering: Storage must be live before publication (release.md). Functions and Media are documented as unavailable.

## Owner actions for publication (not performed here)

- JS (npm, OIDC; no token, no npm login): authorize a fast-forward push of the `superso_sdk` `release/0.8.0` branch to `main`. Then dispatch `gh workflow run publish-npm.yml -f release_version=0.8.0` on `main` (environment `npm-release`, which has no required reviewers). Verify the run's `head_sha` and `npm view supersosdk@0.8.0`.
- Flutter (pub.dev, owner-confirmed method): authorize a fast-forward push of the `superso_flutter_sdk` `release/0.8.0` branch. From that checkout, run `flutter pub publish`. The existing pub.dev credentials file on this Mac is unproven until it is used. If it is expired, the owner completes the pub.dev Google sign-in in the browser. Confirm the prompt.
- Each push and each publish needs explicit owner approval; authentication does not grant it. Any GitHub or hardware confirmation (Touch ID) is entered by the owner.
- After publication: run `./run.sh --published`, do fresh installs of both packages, do the skill synchronization above, then update the release registry and handover.

## Documentation check

`python3 local/engineering-tools/check-docs.py`: the baseline on 7c45551 had 1 pre-existing error (the broken anchor `ENG-048.md:5` → `ENG-047.md#claude-takeover-reconciliation-23-december-2026`). With this record added: 725 documents and 136 registry tasks, the same single pre-existing error, and no new errors or warnings. Synthetic checker tests `test_check_docs.py`: 18 OK.

## Review nits (b9fafd6)

An independent review of f9c0e53 returned APPROVED WITH NITS (documentation only). b9fafd6 makes three Markdown changes:

- The banner now says Auth, Database and Realtime were exercised with a pre-release candidate. Final acceptance on this candidate will be recorded in the manifest.
- The text no longer implies that Functions or Media work on self-hosted deployments.
- The JS "fully wired" and Flutter "ported" status text now matches the Media/Functions not-available notice.

The new local `npm pack` sha256 is `bed59d145603649921470e260fca5a8b389507a10185aa8a01c05183dcd8c4b8`. Tests were not rerun because only Markdown changed. The doc checker still shows only the one error that was already there.

## Publication and synchronization — 24 December 2026

Approval → passed. Packages are **published**; publication is tracked as a release event, not a task state. The release master published both packages under owner authorization. REL-SDK-080 published nothing. `done` waits for an independent review of the skill synchronization and custody regeneration below.

- **Docs review:** the master's reviewer reviewed f9c0e53 and b9fafd6: APPROVE WITH NITS, nits applied.
- **Published packages, verified read-only by this task:**
  - npm `supersosdk@0.8.0`: SHA-256 `14d76620…8e9d`, SHA-1 equal to the registry shasum, gitHead `9f61733`, run 51645584843. The registry tarball contents are identical (`diff -r`) to the local pack of be6c66f.
  - pub.dev `superso_flutter_sdk` 0.8.0: `archive_sha256` `9bdb3f09…a81f3`. All 94 files are byte-identical to `superso_flutter_sdk/` at be6c66f.
- **Production acceptance (release master):** run `20261224t183435z-12c34c`, JS 35/0/1 and Dart 35/0/1. The skip is the optional foreign-key check.
- **Clean installs (this task):**
  - npm: the fresh project resolved 0.8.0. The root and `supersosdk/management` imports expose `functions`, `uploads.putPart`, `file.createToken` and `SupersoManagement`.
  - Flutter: the fresh app resolved archive `9bdb3f09…`. `flutter analyze` is clean for code using the new APIs and `superso_management.dart`.
- **JS skill, 0.8.0 r1:**
  - Inventories were regenerated from the published tarball with the canonical `extract.mjs` (TypeScript 5.9.3).
  - Catalogs, coverage, websocket aggregate and media recipes were regenerated. 968/968 callables, 301 unique verb/path templates.
  - New references: functions, management and migration-0.8.0. Updated references: storage, media, core and coverage.
  - Policy rule 11 says Functions and Media are not available on superso.live.
  - `verify.sh` against the published package: exit 0, 2566 links, 22/22 mocks.
  - **Published defect found and recorded, not hidden:** several new JS media routes do not percent-encode ids. The media mock now expects the shipped path expression, and media.md warns about it. A 0.8.1 JS patch is recommended before Media goes live.
- **Flutter skill, 0.8.0 r1:**
  - Inventories were regenerated with the canonical Dart `extract.dart`.
  - `render.py` was extended for the Functions local-path variables, the `_id()` and `index.toString()` encoders, and generic adapters.
  - The 105 media room events were regenerated from the published source.
  - `verify.sh` from pub.dev: exit 0. Fixture 44/44, acceptance 8/8, published tests 367/367, analyze clean.
  - Tests now expect three published 0.8.0 behaviours across four test files: comma-joined tags (`storage_test.dart` and the acceptance fixture's `acceptance_test.dart`), pre-cancelled requests not sent (`core_test.dart`), and 105 event names (`media_test.dart`). The verifier copies the publisher's test fixtures.
- **Pre-existing Flutter skill defects fixed:**
  - Problem: the 3 pinned `pubspec.lock` files (examples, acceptance fixture, inventory tool) were git-ignored. That left the fresh-acceptance link broken, made `--enforce-lockfile` fail on a clean checkout, and made the VERSION checksum non-reproducible.
  - Fix: `.gitignore` exceptions now track them, and the checksum was recomputed.
- **Skill tooling:** `manage_skills.py` validate passed with 0 errors after a fresh pinned fetch, which now includes the 0.8.0 inputs. Unit tests 35/35. `pack` produced the 0.8.0 r1 ZIPs (JS `eba72484…`, Flutter `2d67d1ec…`). `verify-dist` passed with 0 errors.
- **Skill archives:** the ZIPs are under the git-ignored `skills/dist/` of this worktree. The release manifest and checksums record them, but they are not committed. The master must copy them into the canonical `skills/dist/` next to the older archives.
- **Previews:** the 0.8.0 candidate preview builder is superseded by the published r1 skills and was not rebuilt. Its pins bind the 4ec8bcb custody tarball, which differs from the published JS archive.
- **Custody:** regenerated by running `TestOfficialCandidateDualSDKNativeCipherPipeline` locally. It passed in 15.5 s against a disposable owned PostgreSQL. The shell's stale CGO tesseract flags were unset for the run only.
  - New Flutter artifact `47b0e2b7…`. The npm pipeline artifact `6c0e4f08…` is unchanged.
  - The new manifest is `DUAL_SDK_FLUTTER_SOURCE_MANIFEST_PUBLISHED_080.json`. The previous record is preserved as `DUAL_SDK_NATIVE_PIPELINE_REALTIME_080.json`.
  - The `ci/candidate-check.py` pin step matches, and `TestDualSDKRecovery*` passes.
  - The evidence report is in this worktree's ignored `.run/functions/external-npm-native-1622381422/`.
- **Open:**
  - Independent review of the skill synchronization and custody regeneration.
  - Copy the skill ZIPs to the canonical dist.
  - A JS media id-encoding patch, before Media launches.
  - A management end-to-end check on superso.live.

## Review nits — skill revision 2 (24 December 2026)

The independent review of b136246 (APPROVE WITH NITS), c0834c9 (APPROVE) and 33d3261 (APPROVE WITH NITS) found no blockers. Both skills are bumped to 0.8.0 **revision 2**. This is a skill-only correction; the SDK version is unchanged.

- **N1:** the media room event catalogs are now generated from the inventories (105 names).
  - New renderers: `render-media-events.mjs` (JS) and `render-media-events.py` (Flutter). Both `verify.sh` scripts run them and compare the output.
  - JS: every event's declaration and helper source line was refreshed to the 0.8.0 files. Revision 1 had kept 0.7.0 line numbers for the 77 older events.
  - JS: the media WebSocket mock always dispatched all 105 names; only its log said 77. The coverage wording is corrected.
- **N2:** SKILL.md now qualifies the statement that ids are percent-encoded.
- **N3:** the Flutter `bridge.py` example evidence now points at verification-0.8.0, and the coverage manifest was regenerated.
- **Records:**
  - The release manifest now lists the published CHANGELOG heading "(unpublished release candidate)" as a documentation fix for the next patch release. The JS media id-encoding defect was already listed.
  - The custody record gains a `published_note`.
  - The test-change wording in this record is corrected.
- **Results:**
  - JS `verify.sh`: exit 0, 2571 links, 22/22 mocks, all 105 typed room events.
  - Flutter `verify.sh`: exit 0. Fixture 44/44, acceptance 8/8, published tests 367/367, 1911 links.
  - Skill tooling: validate 0 errors, unit tests 35/35, verify-dist 0 errors. `ci/candidate-check.py` pins still match.
- **Archives:** `superso-sdk-v0.8.0-r2.zip` `c146296d…0dea` and `superso-flutter-sdk-v0.8.0-r2.zip` `58465fdd…4891`. Both are in the ignored `skills/dist/` of this worktree. The revision 1 ZIPs are preserved.
- **Open:** review of revision 2, and copying the r2 ZIPs (plus the r1 ZIPs for history) to the canonical `skills/dist/`.

## Passed → done (24 December 2026, master)

- Independent review of skills revision 2 (9548cf9) and records (66c3a5c): **APPROVE** both; N1–N3 and the record nits closed; validate 0 errors, unit tests 35/35; r2 archives `superso-sdk-v0.8.0-r2.zip` c146296d… and `superso-flutter-sdk-v0.8.0-r2.zip` 58465fdd… match SHA256SUMS and the release manifest.
- All four 0.8.0 skill archives (r1, r2) copied into the canonical `skills/dist/`.
- Integrated into `integration/final-completion` (merge 8db54e1).
- Known follow-ups (not mandatory for this release): JS media route id encoding (0.8.1 patch before Media launch); published CHANGELOG heading wording (next patch); management end-to-end check on superso.live (management documented as not yet verified).
