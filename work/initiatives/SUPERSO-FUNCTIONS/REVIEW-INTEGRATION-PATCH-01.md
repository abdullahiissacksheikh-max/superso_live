# Integration patch01 packaging review

PARTIAL PACKAGING REVIEW; current candidate acceptance remains open. This review
covers packaging/provenance only, not product correctness, tests or full integration.
No patch content was printed, no held operation was reconstructed, and no worktree
status/diff inventory, checkout, compiler/test or scanner execution was performed.

## Current software2 candidate

Root superseded software.py's initial freeze after finding omitted extauth API-key
context. Reviewed software2.py90bae6497af4a5acced6dbb18de028ad32b4b3c76606c88662a84671b38464df
and freeze-hqeieusz manifest a072df450459c0bd216fc7f391819f92b3c4c483d6b027b5166e493bda2e2454.
SHA-only observation matches patch89ccf181e9bf1e22b360a207226d13888d88c3d99decd6f1654f10c60bd78d59,
2689058bytes, declared405 changed files/410 input records, tree
 aa40a70703a611c3551978524cc3279123c19989 from base
ceae0d359e3d7c0721fc16dd54b6307204ed96dd. Input count differs from changed-file
count because selected baseline-identical files may be present in the manifest.
The revised selection explicitly includes extauth/middleware/apikey.go and project
lifecycle/service/handler context. Declared inputs contain zero Go test files,
testutil paths or ACTIVATION_RUNBOOK.md; those remain excluded pending scanner
triage. Other unselected source, contracts, evidence and artifacts are omissions,
not implicitly integrated or verified by this software package.

The source uses a fresh output, private object directory/index and read-only base
object alternates, disables hooks/fsmonitor/splitIndex/lazy fetch, hashes selected
bounded text blobs, preserves executable/nonexecutable mode and constructs a tree
from base plus selected paths. It rejects deletion patches, internally applies the
patch to another private index, checks the tree and input byte hashes, requires a
redacted scanner exit0 before publication and makes the patch0400. The manifest's
replay=true and scanner0 are AUTHOR claims, not reviewer executions for software2.
No production activation, source semantic review or absence-of-secrets guarantee
follows from scanning. Root must retain exact scanner/provenance evidence separately.
The packager is a controlled-workspace utility, not hardened arbitrary filesystem
or environment sandboxing; no hostile same-UID/TOCTOU completeness claim is made.

## Independently observed initial candidate and boundary

Initial software.py SHA d6dbba946cabd62f5f95383cfe31809eb4bd38fc57f08715eb0ae3d4695c450e;
manifest afd862f23325b4fe1cfe04a65559c3e16f09fd21e3088ba66a0a3904307ca3dc;
patch d54c45f0db5a0d844bf9799697ac63b52e4287174f331165df81af66357618c1,
2686845bytes/403changed files/406inputs. Independent private-index replay matched
recorded tree6873e3e9ffbb99cc542d40e0fcb28adc63760c53, and all406 declared frozen
blob hashes matched. Manifest inputs were checked against the explicit root/pattern
selection and exclusions. Scratch evidence is retained at
.run/functions/integration-patch-independent-5263l8jw/review-result.json. No source
or patch content was emitted and shared index/worktree were not changed.

A further expected-tree construction (intended to establish base-plus-manifest-only
changes) first failed128 because the reviewer controller omitted the read-only
alternate object directory. The corrected request then returned aborted before
dispatch, UNKNOWN/no result. This affected operation is held: no retry, rephrasing,
reassignment or alternate reconstruction. Its boundary is retained in the same
scratch. Extra-change completeness was NOT verified. The initial successful replay
cannot be promoted to software2's revised tree, and revised replay was not used to
recover this boundary. Software2 received static selection/manifest/SHA-only review,
not independent replay or full package acceptance.

No Go tests, testutil, ACTIVATION_RUNBOOK, held oracle/custody/proof/nativeassembly,
module/CLI/patch-output verification or any runtime/provider gate was recovered.
Independent software2 replay/provenance acceptance and full implementation/scanner
triage remain open subject to explicit boundary disposition. No merge, push,
publication, deployment or shared-data action is authorized by this report.
