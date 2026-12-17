# Superso Functions verification prerequisites

## Go module isolation

The exact held operation is recorded in [M04_MODULE_ISOLATION_LOOKUP_BOUNDARY.json](M04_MODULE_ISOLATION_LOOKUP_BOUNDARY.json). On December 12, 2026 at 20:03:40 UTC, the root agent attempted a targeted search of backend/go.mod for replace directives and references to other workspaces. The tool recorded an abort before dispatch with reason UNKNOWN. No module data or compiler result was returned. This record does not identify an approval rejection, confirm a module replacement, or establish a link to the owner's earlier “This content can't be shown” incident.

The intended safety property was to ensure module resolution would stay within the candidate worktree and approved dependency paths before invoking Go. The unresolved prerequisite affects the current M04 update and native enable tests, retention planner and scan suites, local drain and worker claim suites, the PostgreSQL ownership, portability and version-preflight fixtures, and any fresh combined candidate Go regression. PostgreSQL fixture checks require the Go test entry point plus an isolated, disposable test cluster. Earlier verified tool versions and archived test results remain evidence for their respective tool or source snapshots.

To resume, obtain an authoritative disposition for the aborted tool action from the runtime or security owner. If the cause cannot be identified, obtain an explicitly approved verification procedure for this exact isolation property that respects the hold. That procedure needs evidence of the candidate's effective module and workspace boundaries, permitted dependency roots and resolved toolchain before compilation. It must also establish the exact PostgreSQL 16.13 tool set, disposable owned cluster and isolated connection target before database tests. Do not request the held output through another command, file copy, agent or substitute compilation.

## Dart and Flutter

The nine SP01 tests are present in superso_flutter_sdk/test/functions_test.dart and the source freeze is independently reviewed. The separate [Flutter execution boundary](FLUTTER_PHASE_A_INITIAL_FAILURE.json) applies to first-party tooling. The only released true phase exited with SIGABRT and empty output. It prohibits retries, later qualification phases, alternate local startup qualification and execution of the copied tool.

The resource needed is a separately authorized and qualified first-party Flutter test environment and an approved verification route that respects the existing hold. It needs the exact SDK source freeze, a pinned Flutter/Dart toolchain, approved dependency provenance, and isolated fixture execution with no live services. Approval of a new scope must come through the applicable review process. A successful archive verification cannot substitute for running the tests.

## Integration candidate review

The 405-file patch's additional independent expected-tree verification remains held. An incomplete alternate-object configuration first returned exit 128. The corrected request aborted before dispatch with no result and reason UNKNOWN. See [integration review](REVIEW-INTEGRATION-PATCH-01.md). The coordinated bundle is a base patch and an explicit named successor overlay. It is suitable for inventory and contract review. Accepting the composed result requires an approved disposition of the held check, an authorized checkpoint from the Programmable Backend initiative and an independently reviewed reconciliation of shared boundaries. Continue through Development and Staging before seeking coordinated release approval.
