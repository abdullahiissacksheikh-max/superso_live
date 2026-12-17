# Retained SDK archive default plan review

Scoped pass for historical archive compatibility metadata/provenance. No extraction, staging, execution or build was performed by this review.

The captured plan hash is `d98ce5915ada3478dae82a5df87d0f4532fed17e29b508c0719981eeece9d09e`. Its 68 unique safe relative file paths, modes, byte counts and SHA-256 fields reconcile with the summary; total planned bytes are 1,290,124. Recorded package identities are supersosdk 0.5.2 and superso_flutter_sdk 0.7.0. The manifest carries explicit compressed/content/expanded/file/entry/path/depth and PAX/JSON bounds. This review checks their metadata consistency, not a second archive validation.

Independent byte hashing matches both retained originals: npm 347,112 bytes, `f250d97212df5818ceace58beec6a21afd331a048a01905cd606d0656d304704`; Flutter 184,699 bytes, `7916f58677dc6cc8b81ce03e2784ec7435911576054b2990fc939d2d6ecbada8`. The current validator digest matches the recorded before/after digest `d5df694cc31b29e34d770cfe67d38ada1e618525aac0e7dd4effc3ede35f1348`. Archive payloads were not inspected.

The recorded command omits --apply, reports dry-run and exit 0, and names an output directory which remains nonexistent. Captured stderr is empty. No subprocess, preparer rerun, extraction, install, build or network operation was launched in this review. The historical no-subprocess claim remains executor scope evidence rather than independently reconstructed process telemetry.

The task preserves the initial old-validator Flutter TAR_TYPE rejection and initial npm acceptance. The final compatible plan follows the separately reviewed/released bounded PAX extension; it does not rewrite the initial failure. Root's separate validator source/synthetic review is a dependency, not duplicated here.

No blocking discrepancy found. Approval is limited to this captured default plan against these exact historical artifacts. It establishes neither latest SDK source fidelity, publication/registry trust, framework/platform/browser compatibility, runtime execution nor complete SDK/stage acceptance. Originals, author evidence and task registers were unchanged.
