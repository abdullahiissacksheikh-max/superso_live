# Management library · superso_flutter_sdk 0.8.0 (trusted developer tooling)

`import 'package:superso_flutter_sdk/superso_management.dart';` is a separate library for trusted Dart developer tooling. It is not exported by the application library, non-IO platforms (web) reject it with `UNSUPPORTED_PLATFORM`, and it MUST NOT be imported by a distributed Flutter, mobile, web or desktop application. End-to-end use against superso.live has not been verified for this release.

`SupersoManagement(...)` needs an explicit project and a `ManagementCredentialProvider` returning authorized, short-lived, project-bound management credentials. Application API keys, end-user tokens, application-admin roles and trusted runtime keys are not management authorization. Never persist, embed or log management credentials.

It exposes collections, rules, indexes, policies, enforcement, would-deny evidence, configuration (discover, pull, validate, prepare, apply a confirmed plan with a caller-retained UUID), operations, audit and the management authorization flow. Owner confirmation happens only in the dashboard; the SDK can read or redeem an existing confirmation but cannot create owner consent. HTTP acceptance and intermediate phases are not completion; observe operations to a terminal state. Cancellation is best effort, not rollback.

These declarations come from the separate library and are counted in the public API inventory; the [coverage report](../evaluations/coverage-report.md) gives the exact denominators.
