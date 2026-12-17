# Functions external candidate consumers

These existing React/Flutter consumers import the official Superso SDK interfaces. Their `verifyFunctions` helpers cover authentication and five Functions application methods; startup is static and sends no request. Build, actual browser/device behavior, authorized Development/Staging runtime acceptance and registry publication are separate gates. No trusted/owner credentials belong in either app.

## Pure preparer: plan first, explicit staging only

`prepare.py` uses only Python's standard library. Importing it does nothing. It accepts **explicit prebuilt** npm/Flutter candidate archives inside the current worktree and a **fresh direct child** output under `.run/functions/`. The output parent must already exist, be owned and safe; it is not created during planning. It never builds SDKs, invokes a subprocess, installs/resolves dependencies, starts Flutter, contacts a registry/API, retrieves credentials, signs, or publishes.

Example argument shape (not permission to run real archives or builds):

```sh
python3 acceptance/functions-external/prepare.py \
  --npm-archive .run/functions/PREBUILT/npm-candidate.tgz \
  --flutter-archive .run/functions/PREBUILT/flutter-candidate.tar.gz \
  --output .run/functions/NEW-UNUSED-RUN
```

Default mode validates archives/consumer sources and prints a deterministic manifest without creating anything. Explicit `--apply` stages the validated data in the new owned output. Existing destinations are rejected **even if previously marked**; prior captures are never reused/overwritten. A failed apply can leave an incomplete newly owned directory for diagnosis, with no accepted staging marker; it must not be reused automatically. There is no cleanup command. Inputs and all source references are no-follow regular files under the approved worktree; writable/unowned/symlink ancestors are denied. Required POSIX anchored/no-follow safeguards must exist, otherwise staging fails closed.

## Accepted archives and limits

Only a **single complete gzip member** containing UTF-8 USTAR regular files/directories is accepted, with the narrowly bounded Flutter-only timestamp extension below. Trailing compressed bytes/members, incomplete trailers, nonzero tar padding/trailing data and missing two-zero-block termination are rejected. Decompression is bounded **before** parsing any tar metadata. npm still accepts ordinary USTAR only. Global PAX, GNU long-name/long-link, sparse and other extensions remain unsupported; symlinks, hardlinks, devices and FIFOs are rejected. Real archive compatibility must be separately verified; the extension's author tests use synthetic archives only.

Flutter alone may carry one local USTAR `x` header immediately before a real file/directory, containing exactly one `mtime` record. Bounds:1024bytes/header,1MiB aggregate PAX payload,64ASCII bytes/value; all headers count toward the existing10000 cap and all metadata/padding toward expanded bytes. Require canonical decimal byte length, one space, exact `mtime=`, a nonempty signed/unsigned decimal value with optional fractional digits and final LF. Exponents, spaces, NUL/newline injection, duplicates/other keys, multiple records and consecutive/dangling carriers fail closed. The value is syntactically checked then **ignored**, never converted to a clock or applied to file attributes/identity/permissions. No `path`, `linkpath`, `size`, sparse or other override is accepted.

Carrier names are bounded valid UTF-8/NFC without control/format/surrogate/line/paragraph characters. Standard metadata naming such as `././@PaxHeader` is not an extraction path: it is never materialized or used to select/alter the next member. Every real member still passes the unchanged path/type/size/collision/layout checks. The parser processes raw bounded headers, not automatic PAX overrides. Original compressed archive bytes remain exact; extracted timestamps are not restored. This compatibility change does not broaden npm or qualify archive code as trusted.

Limits:16MiB compressed per archive;128MiB expanded tar stream per archive including headers/padding;64MiB combined regular-file content across the two packages;10000 entries per archive;8MiB per file;1024UTF-8 bytes per path;depth20. The combined-content check does not count the separately retained compressed archive copies or small generated consumer metadata. These are preparer limits, not Functions wire/runtime limits. Reject absolute/drive/UNC/backslash/traversal/empty segments, hidden control/format/line/paragraph characters, non-NFC spellings, duplicate or case-fold aliases and file/directory collisions. Filenames are checked as effective header names before writing; there is no unchecked `extractall`.

The npm archive has one `package/` root with strict bounded JSON manifest identifying `supersosdk`. Flutter has root `pubspec.yaml`, Dart files under `lib/`, and optional LICENSE/README.md/CHANGELOG.md. Its identity parser accepts unique plain top-level YAML keys and plain unquoted `name`/semantic-version scalars; tags, aliases, merges, quoted identity keys/values and unsupported forms fail closed. This is a narrow identity reader, not a general YAML validator. No declared package version is selected or rewritten. Package identity and SHA-256 are **not authentication, code trust or registry provenance**.

JSON manifests are bounded to1MiB, container depth64 and40000 nodes **before decoding**. Each container, key/value string and primitive counts as a node. Numeric tokens are bounded to1024 characters; exponent overflow/nonfinite values and lone surrogate keys/values are rejected with bounded diagnostics. Valid Unicode scalar pairs are preserved. These are preparer-only admission policies, not SDK/API JSON limits. EP01/EP02 independently identified accepted excessive nesting and exponent overflow in the initial implementation; original evidence remains preserved. No observed parser crash is claimed.

## Staged output

- Exact original archive bytes under `archives/`; no repacking.
- Existing React consumer, with official SDK dependency `file:../archives/npm-candidate.tgz`.
- Validated Flutter package files under `flutter-package/` and existing consumer source plus minimal private `flutter-app/pubspec.yaml` referencing `../flutter-package`.
- Reproducible `staging-manifest.json`: exact package identity/archive lengths/hashes, consumer-source hashes, reviewed bounds and sorted relative output paths/hashes/lengths. No absolute host paths, HOME, credentials or timestamps.
- `.functions-sdk-staged` contains that manifest's hash only after staging succeeds. It denotes staging, **not acceptance, build success or runtime qualification**. No generic ownership/activation marker or worker authority is issued.

New directories use0700; ordinary files0644; marker0600. Archive bytes retain their original internal metadata, but extracted file execute/setid/owner/mode/timestamp attributes are not applied. No platform scaffolding, dependency lock generation, cache fill or implicit `flutter create` occurs. Existing historical `.run/functions/sdk-verification` outputs and evidence remain untouched.

## Verification and next gates

Author/independent checks for this preparer use only synthetic tiny archives and owned temporary worktrees:

```sh
python3 -B acceptance/functions-external/test_prepare.py -v
```

These tests are not real archive, SDK, framework, browser, device, stage or runtime verification. Actual candidate staging needs its own exact-input review. Platform scaffolding, dependency resolution and compilation require a separately qualified offline tool/cache procedure with isolated writable outputs, no downloads, no signing/provisioning and no credentials; cache misses stop rather than fall back to network. Flutter CLI startup itself needs qualification before use. Existing historical compile reports do not become fresh evidence through this refactor.

Continue the official SDK only; no custom HTTP or competing backend. No SDK version/publication/skill installation is authorized here. See `work/initiatives/SUPERSO-FUNCTIONS/SDK_EXTERNAL_PLATFORM_READINESS.md` for platform gaps and the separate next-step proposals. All prior held verification/collection/browser/host boundaries remain unchanged.
