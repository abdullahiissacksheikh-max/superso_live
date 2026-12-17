# Permitted regression boundary review

Independent reviewer: `qa_recovery`; author: root; 2026-12-12. Verdict: **scoped helper/CLI/report delta passed**. This is not approval or execution of a broader regression. Nativeassembly source/tests, the interrupted verification and its pending hypothesis were excluded and were not read, retried or reconstructed.

Both frozen hashes in PERMITTED_REGRESSION_BOUNDARY_SOURCE.json matched before and after review: harness `cc8ba8d215b151960475d9fb41101504c42b688ad3501249c3f17e57942d9ba3`; new `local/engineering-tools/tests/test_functions_permitted_regression.py` `4a470d884efff9d41525c6443b4972b90dbc0931b12bc8cbb34fd707df42ed80`.

Any Functions regression now requires one exact `--exclude-restricted=superso.io/core/internal/modules/functions/nativeassembly`. Missing, broadened, descendant-only, duplicate or context-invalid exclusions reject before ROOT resolution, Git/fixture work or subprocess discovery. Existing separately allowed active-package exclusions remain explicit. The pure selection helper excludes only exact scopes and slash-delimited descendants; similarly prefixed sibling packages and other allowed packages remain selected. It rejects an empty selection. The selector-discovery loop skips restricted test paths and descendants before reading their contents. The report records selected packages, restricted/active exclusions, filter and restriction evidence, with `full_backend_verification: UNRESOLVED_RESTRICTED_SCOPE`. Passing allowed packages cannot become a green full-backend gate.

Independent verification was deliberately limited:

- Three new pure unittest methods passed, including early-reject CLI subprocess cases; these cases stop before fixture initialization.
- Four previously reviewed terminal-outcome helper unit methods passed, retaining only action/package/test metadata. No raw Output/process fields were added by this boundary delta.
- In-memory execution of the actual CLI AST validated five additional combinations, including exact permitted configuration and rejection of descendant/broadened combinations, without reaching ROOT or any subprocess.
- In-memory execution of the actual selector loop over fake path objects proved restricted direct/child paths never call read_text while allowed siblings do. No real backend directory discovery occurred.
- The actual report-update AST retained exact selected/excluded package lists, explicit unresolved full scope and the restriction-evidence reference. Static compilation and `--help` passed.

No Go list/test/build, backend-source read, API, database, browser, network or credential access was performed. Browser runtime behavior and its separately blocked acceptance were not approved by this review; the author-reported broader12-method helper/browser check remains separate from the seven unittest methods independently run here. Only this new report was deliberately written; no harness/test source changed.

This guard protects future direct regression target selection; it is not a retroactive raw-event record for historical1988/110 or authorization to run any later candidate. Future permitted broader runs must retain the explicit exclusion, exact candidate/selection manifests, sanitized outcome metadata and unresolved full gate. Both existing verification restrictions, shared Development/Staging, runtime qualification, complete platform acceptance and release gates remain open.
