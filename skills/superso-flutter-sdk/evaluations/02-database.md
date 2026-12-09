> Historical 0.5.1 evaluation, preserved 2026-12-07. These results do not verify 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0. See [current verification](verification-0.7.0.md).

# Specialist 2 · Database

Scope was the published pub.dev package `superso_flutter_sdk@0.5.1`. Evidence comes from `lib/src/database/database_module.dart`, `database_types.dart`, `database_filters.dart`, `database_errors.dart`, and the shared Dart transport.

| Check | Status | Evidence |
|---|---|---|
| Public database routes and signatures | PASS | The reference covers 19 HTTP call sites and 17 distinct verb/path templates. The document PATCH alias and both existence modes are distinguished. |
| Dart example and test analysis | PASS | `dart analyze --fatal-infos lib/database.dart test/database_test.dart` reported no issues. |
| Mock integration | PASS | `flutter test --no-pub --reporter expanded test/database_test.dart` passed all four tests and verified 24 mocked requests across every route template. It checks encoded nested paths, auth headers, envelopes, request bodies, normalized pagination and explain output, typed decoding, partial batch results, batch validation, and nested and flat error codes. |
| Live integration | NOT RUN | The tests used an injected `MockClient`. No API credentials or service requests were needed. |

The Dart interface has no fluent batch builder. The direct batch call rejects over 500 operations and forwards an empty list. Bulk upsert forwards its list without validating its size. Count and query-mode existence are available on the query builder. These distinctions are covered in the reference and fixtures.
