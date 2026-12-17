# Independent private readiness/build bridge review

Status: PASSED for the frozen local private-mode transport boundary only. Reviewer: SDK/independent QA specialist; author: database specialist. Updated: 2026-12-11T21:58:51.996682+00:00.

PM01 was independently reproduced: a source stage whose Seal returned after the absolute deadline was accepted without Abort. The original failing reviewer run is preserved in `.run/functions/private-modes-source-deadline-regression.jsonl`. The author corrected receiver post-Seal context/absolute-deadline checks and native stage lifetime so its inode-bound Abort remains available until receiver success. The unchanged independent regression now passes. Source inspection confirms failed/late Seal cannot release that authority first.

Independently executed final `go test -race -count=1 -json ./internal/modules/functions/guestbridge`: 75 passed, zero failed/skipped, including the delayed-Seal reviewer case. Native `go vet ./internal/modules/functions/guestbridge ./cmd/functions-guest-agent` and Linux/amd64 cross-vet both passed. Evidence: `.run/functions/private-modes-independent-final.jsonl`. An earlier independently collected full run also passed75 because the correction landed before it executed; it is not the original failing reproduction. All17 author evidence source hashes independently matched the final frozen files.

Read review covered exact signed control/source identity and request digest, deadline/size/SHA/EOF enforcement, same anchored native endpoint/PID/SO_PEERCRED for ports5000/5001, exclusive guest-only source staging, fixed readiness adapter mode without invocation IDs, distinct build-root versus target-runtime image semantics, separately pinned builder executable, and fail-unavailable on every build success result pending real artifact/provenance verification. No fallback to the application adapter was found for build mode.

This approval does not establish executable adapters/builders, actual source custody, guest filesystem behavior, native RunGuest/handler/VM execution, Firecracker isolation, artifact acceptance, a completed build/version, Linux host qualification, five-language lifecycle, Development or Staging. Tests use byte pipes/memory staging. Linux filesystem cleanup is source-reviewed, not physically exercised. Author command cross-build evidence is separate from our independently executed cross-vet. Current guard/custody/helper/image qualification and end-to-end operational gates remain mandatory.

Frozen SHA256 scope:

```text
7c53e396a039470c5bb0408ed54db5437341d277de986f8739c3e8f024c8dcd5  backend/cmd/functions-guest-agent/main.go
654adfb2ffa1540f20bc6522b35dff7c03ecedaa520bf0a10c0b357fab8a03e6  backend/internal/modules/functions/guestbridge/agent.go
36ae9de143e89438595ee5a0b687251742eada9fc0f68b60cf5a45570d1e1245  backend/internal/modules/functions/guestbridge/agent_linux.go
18720d84f2afffd4fd2de31b184fc809b2ffc796f6784fcbf8aaaf0bba3e393c  backend/internal/modules/functions/guestbridge/agent_other.go
45f20a3cb558d13b9cf21761a344ce2557912af7cbb287880b141d51c706014b  backend/internal/modules/functions/guestbridge/artifact.go
d332d108e5ecf9d40b5e34a8976d030dcb2ba9b5af0abe6eed8d8fad26d3cdd9  backend/internal/modules/functions/guestbridge/artifact_test.go
db956adb3ff6f7268c234b966e00c2c6076149a985a32317d59cfd9dd7ccf9d9  backend/internal/modules/functions/guestbridge/boot.go
f2047865be5865a5c7d3f76a836577420a88b317a01ace1de28a09988f9a18e3  backend/internal/modules/functions/guestbridge/bridge_test.go
7271e6d4727d82f4712656c1d2770fb8c5562b731fa6305dd0dd94e1c8adf7cf  backend/internal/modules/functions/guestbridge/build_test.go
8fb57f5921a6c8c801ba0b9ef63d0420f250b09d37d088c27f9701ef3422d658  backend/internal/modules/functions/guestbridge/host.go
9470c2471446b404ae13ecd5a0416a6506997fbc77f68ea7a54b15816f8a4b51  backend/internal/modules/functions/guestbridge/host_linux.go
58249f630d70d6b6d0bde8541071fee96bfb0452fab486b3ab8923125085fb90  backend/internal/modules/functions/guestbridge/host_other.go
39df0205a5c1135fe908bbf84129f56e19bea9051b64e5fbb6c1d52f7e76a297  backend/internal/modules/functions/guestbridge/native.go
940b440621df7e027011e6c8e9f7bd83291d879446891589232e7f95bb92a0d1  backend/internal/modules/functions/guestbridge/protocol.go
ac6ee7360c8b4b9f3242e2cac6b843b447d72e89b4944e478d3e856e12cb3eeb  backend/internal/modules/functions/guestbridge/readiness_test.go
ba195491ccfd9a4af6f926ace86fb81b7ecde97a2494513ac6fccb762d5a27a6  backend/internal/modules/functions/guestbridge/source.go
61f5c404b00ac52201bf0a088609ab7949eb4a5932ebfe8200053774080a4ebe  backend/internal/modules/functions/guestbridge/source_linux.go
e394b0ca56c78eb875b5a609b4523caea29478b71c3aa55ac5fd5ee3e37de5b8  backend/internal/modules/functions/guestbridge/private_modes_review_test.go
```
