# Retained Flutter archive: timestamp-only PAX compatibility proposal

2026-12-12; documentation-only after the reviewed pure preparer. No parser/README/test source changed, no extraction/staging/repack/build/SDK command ran. Only the exact authorized Flutter archive was read, bounded decompressed in memory and inspected for header types, PAX key names and byte lengths. Member source payloads and PAX values were skipped, not decoded/displayed as evidence. This is structural compatibility planning, not code trust or platform qualification.

## Exact rejection and bounded structural findings

Root's `SDK_RETAINED_ARCHIVE_COMPATIBILITY_TASK.json` records the reviewed validator SHA `4e58c95bc4d078ea5cfbf9eab3992348592a28939dc491cc31c4f50c1effcafb`: retained npm archive accepted721 files/version0.5.2; retained Flutter archive rejected `TAR_TYPE`. No acceptance rerun was performed here. Root's exact outcome is preserved, not replaced.

The only archive inspected here was `.run/functions/sdk-verification/superso-flutter-candidate.tar.gz`,184699bytes, SHA `7916f58677dc6cc8b81ce03e2784ec7435911576054b2990fc939d2d6ecbada8`. SHA/length were verified before decompression. Single-member gzip/EOF and zero tar termination were checked under the existing128MiB bound before metadata parsing. Original bytes remain unchanged.

| Observed structural metadata | Result |
|---|---|
| Expanded tar bytes |890880 |
| Raw headers |154, all USTAR magic |
| Types |77 local extended headers (`x`),17 directories (`5`),60 regular files (`0`) |
| PAX keys |Exactly `mtime`,77 occurrences; one record per local header |
| PAX payload/record lengths |25–28bytes |
| PAX value byte length only |15–18bytes; value contents/lexical validity were not inspected |
| Consecutive local headers |Maximum1, no dangling local header at end |
| Header-name bounds |Maximum45UTF-8 bytes, depth4; names not reproduced |
| Regular content |753887bytes total; largest71989bytes |

No observed global PAX, path/linkpath/size override, GNU long-name/link or sparse header is required by this inventory. This is an observation about this exact archive, not permission to accept arbitrary extensions or a claim values satisfy a not-yet-approved validator. The next smallest change is standard local **mtime-only** compatibility, not a repack or general tar feature expansion.

## Proposed parser extension — root approval before code

Limit support to the `flutter` package branch. Keep npm's already accepted ordinary USTAR behavior unchanged. The raw bounded parser should recognize a local USTAR `x` header only when all following conditions hold:

1. Existing16MiB compressed/128MiB expanded-first bounds, one complete gzip member, raw-header checksum/magic/numeric bounds and exact alignment/padding/termination remain mandatory. Extension records count toward the same10000-header ceiling. No general `TarFile.next`/automatic PAX interpretation or unchecked extract API.
2. New proposed PAX bounds: <=1024bytes per local header, <=1MiB total PAX payload, exactly **one** record with key `mtime`, value<=64ASCII bytes. Actual archive payloads fit the size bounds, but actual value syntax remains unverified pending a later authorized dry-run. These are preparer-only limits, not runtime/SDK policies.
3. Parse record structure in bounded bytes: canonical unsigned decimal byte-length prefix (no sign/leading zeros), one ASCII space, exact `mtime=`, a nonempty value, final LF. Declared byte length must exactly cover the entire payload; no second record, duplicate/unknown key, NUL, embedded newline or unconsumed trailing byte. Prefix length is bounded before numeric conversion; no unbounded scanning/allocation.
4. Validate an inert POSIX decimal timestamp subset, proposed `[-+]?[0-9]+(?:\.[0-9]+)?`, within64bytes. No exponent, spaces, non-ASCII or floating-point/date conversion. **Ignore** its value: do not apply it to filesystem timestamps, layout, file size/type/permissions, package identity, authorization or evidence clocks. It is neither trusted current time nor worker metadata.
5. Exactly one local header may immediately precede one regular-file/directory header. Reject consecutive/nested, global or dangling PAX records. The carrier header name is never an extraction path and is never materialized or used to select a member. Validate its bounded UTF-8/header-field encoding; do not route it through member path selection or grant it an override. This metadata-only handling does **not** relax the next real member's existing full path/collision/type/size checks.
6. Reject every other PAX key, including `path`, `linkpath`, `size`, `uid`, `gid`, ownership/mode keys and all sparse/security/vendor keys, even if a library could interpret it. Preserve all existing GNU/sparse/link/special-file rejections. Do not merge headers, normalize a dangerous member name, change mode policy or infer a safe effective path from an extension.
7. Consume and forget the validated timestamp-only record, then process the next raw member exactly as before. All effective member identity comes from its ordinary USTAR header. PAX metadata is not staged separately and is not added to package content; its bytes remain in the exact original archive copy. Extracted files retain sanitized modes and no archive timestamps; manifest still records exact original archive hash, so changing timestamp bytes changes artifact identity without changing extracted source content.

Keep EP01/EP02 JSON byte/depth/node/finite-number/surrogate guards, strict package identity, no-follow regular inputs, exclusive fresh output, fixed consumer allowlist, relative SDK dependencies, deterministic manifest and success-only marker unchanged. Default validation creates nothing; explicit apply remains a separate action. Package identity/hash is not authentication or source trust.

## Exact proposed implementation/test scope

If root approves: existing `acceptance/functions-external/prepare.py`, README and author `test_prepare.py` only, plus task/evidence. Preserve the reviewed30-method snapshot/hashes and current original archives before changes. Another reviewer owns new independent regression fixtures; do not edit root's existing fixtures. No generic compatibility library, SDK changes, archive regeneration or framework scaffolding.

New synthetic tests should cover:

- One inert `mtime` local header before each file or directory; repeated independent pairs; extracted bytes/modes and relative dependency unchanged; archive bytes retained exactly.
- Per-header/aggregate PAX and global compressed/expanded/header limits, including expansion rejection **before** any extension parsing and timestamp-only extension overhead counted in entry budget.
- Every unsupported key/type; unknown/duplicate/multiple records; global/consecutive/dangling headers; GNU/sparse/link overrides; malicious carrier/member names; effective member collisions unchanged.
- Canonical record-length grammar, byte-count mismatch, truncation, non-ASCII, empty/oversize/embedded LF/NUL value, invalid decimal/exponent/space; no value echoed in diagnostics or manifest.
- Strict existing EOF/padding/checksum/layout/no-follow/no-overwrite/failed-marker behavior; all original author/reviewer tests unchanged and passing. Preserve failures and scope, not just a total count.

These tests use tiny synthetic data only, no real archive extraction or SDK execution. `mtime` record construction must be deliberate/byte-exact so a library cannot quietly change effective member paths behind the fixture.

## Later actual dry-run compatibility proposal — not authorized/executed here

After independent source/synthetic review and root release: verify original exact npm/Flutter lengths/SHA again; invoke only the reviewed preparer's **default** validation/plan against those explicit artifacts and an unused output name under the worktree. No `--apply`, extract-to-disk, repack, install, build or SDK command. The program will necessarily inspect bounded package manifest identity/content bytes internally for the plan; that future scope needs root authorization beyond this header-only inventory. Output/report must contain only bounded manifest/hashes/identity, not source or PAX values. Verify the proposed output does not exist and originals remain byte-identical afterward.

Expect the npm721-file identity to remain unchanged and Flutter timestamp-only format to advance to the next real validation step; do not assert success before it runs. If a different unsupported format/identity/resource issue appears, retain the exact ordinary rejection and return it to review—no blind retry, general format relaxation or archive rewriting. Successful dry-run would establish structural candidate compatibility only, not latest-source, executable safety, platform build, registry publication, live stage or host/runtime qualification. Actual staging/build remains a distinct future gate.
