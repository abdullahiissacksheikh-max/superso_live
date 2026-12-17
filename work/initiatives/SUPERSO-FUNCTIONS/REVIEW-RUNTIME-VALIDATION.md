# Independent runtime manifest validation review

Reviewer: root. Author: sdk. Status: PASSED for local M08 static-validation slice only. Updated: 2026-12-11T20:33:31.330966+00:00

Reviewed exact top-level/nested schemas, fixed language profiles, current owner/environment/project-deletion fence and registry eligibility before replay, deterministic cache payload and immutable definition fingerprint, expiry/body/path binding and no source-file/runtime execution claim. Shared ValidateSource retains its actual file-presence checks. No blocking M08 source finding was reproduced.

Reviewer-owned SQL tests prove ownership transfer committed while validation waits for the real project lock revokes an old cached success; a shorter caller deadline writes no cache. Full five-package race run passed199 cases/0fail/skip; vet all five passed. That run includes unrelated root-authored activation tests, which are independently approved separately by sdk (REVIEW-NATIVE-ACTIVATION.md), not by this review. M08 author source hashes below are the reviewed scope.

Earlier four-package run recorded167passes/1failure from unrelated NA01 malformed activation replay. That failed log is retained at .run/functions/runtime-validate-independent.jsonl, not converted into a pass. Corrected five-package run: .run/functions/native-activation-and-runtime-independent-final.jsonl.

Native RegisterOwner assembly was not yet wired at review time and requires its own integration verification. Static valid means declared manifest shape/profile only, never file existence, dependency/build success, signed image qualification, public language support or shared Development/Staging acceptance.

| File | SHA256 |
| --- | --- |
| `backend/internal/modules/functions/control/runtime_validate.go` | `f38852bfffaf4f807973196d52bc77233cb71c82b6e21b82d4c14cd9ca21185c` |
| `backend/internal/modules/functions/control/runtime_validate_http.go` | `f73e2a9f93f4da0fa9501b64caa171da736c824ee57cb9523d04650530d4f9f5` |
| `backend/internal/modules/functions/control/runtime_validate_test.go` | `c3c429dc1f0e8ed176ef7f060d5a43bfe84162ee329d4344e11901807c7a6bec` |
| `backend/internal/modules/functions/runtime/profile.go` | `889d04ca531031f9f1a251f96fdb46d57f72a248f0f7275ea86914eaa7daed47` |
| `backend/internal/modules/functions/runtime/profile_test.go` | `5055884ca3a4cbb4b418855ee9015f881047d18440f10ac74f415346d3ea09d2` |
| `backend/internal/modules/functions/control/runtime_validate_review_test.go` | `a60a7f27042e78710912496c117eb5615ffb57cb29b1bf1be1d2dcb623dc95fd` |
