# Flutter SP01 private source package provenance

2026-12-14 · pending → in-progress → passed for the requested static artifact comparison. Independent SDK reviewer owns this report only.

Compared .run/functions/flutter-sp01-source-jx93954w against flutter-current-source-90w95cth and flutter-sp01-author/frozen-source.json under the same evidence root.

* Writer SHA-256 is unchanged. The writer configurations contain the same 60 paths. Only lib/src/client/superso_http_client.dart, lib/src/functions/functions_module.dart and lib/src/functions/functions_types.dart changed content. All three prior and updated sizes and hashes match the corresponding before and reviewed SP01 records. The updated entries additionally record mode 0o644. The only other config change is approved_plan_sha256, which matches REVIEW-FLUTTER-SP01.md.
* Current writer and config hashes agree with source-archive-ledger.json. Its before, copied and after records agree. Projecting to names, sizes and SHA-256, the input and member maps agree on all 60 entries totaling 758786 bytes.
* The private 0.7.0 archive measures 182376 bytes, SHA-256 6fcb4711b4caea8dcc16255e3329183816882d7c13bf78d14bf37cac134c936a. The ledger, writer output and archive-member-verification.json agree on this digest and 60 members.

Readback is saved author evidence. No independent extraction, archive qualification, Dart, Flutter, package execution or tests. This review establishes source provenance only.
