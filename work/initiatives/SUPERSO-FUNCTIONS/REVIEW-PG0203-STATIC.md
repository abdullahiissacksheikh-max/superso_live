# PG02/PG03 independent static review

Verdict: PASSED within the saved source-change scope; no blocking static finding. All seven current Go files, the saved proposal/diff and six preserved PG01 inputs match their frozen byte counts and SHA-256 declarations. This verdict does not authorize execution or supersede any held verification.

PG02 adds Linux-specific exact-PID inspection without an unconditional Linux skip. The source reads bounded status identity before executable identity and requests arguments only after both match the expected owner/executable. It rechecks owner, executable and kernel birth ticks after arguments. Missing, malformed, mixed UID, changed birth and deleted/mismatched executable observations deny. Reads are nofollow/nonblocking, bounded and regular-file checked. No environment or process-inventory lookup was introduced. Unsupported platforms and Darwin without cgo deny startup before PostgreSQL launch. Strict fixture tool selection is explicit per-platform; legacy PATH selection remains confined to the existing non-strict behavior.

PG03 correctly distinguishes the PostgreSQL PIDfile initialization epoch from OS process birth. Darwin obtains kernel BSD start seconds/microseconds rather than treating ps seconds as PG initialization time. Linux retains opaque kernel start ticks without inventing a clock conversion. A first receipt requires two matching complete owned observations and a final unchanged PIDfile identity/content check. Once retained, PID, PG epoch, PIDfile identity, OS birth and ancillary OS start remain independently pinned before a stop callback. No equality/tolerance between OS and PG clocks is inferred.

The PG01 ownership checks remain in the cleanup path: owned private directories/marker, exact bounded owned single-link PIDfile, complete ready/no-TCP/data/socket binding, exact expected executable and fixed argument vector, identity rechecks, durable stop validation before bounded pg_ctl, and preservation on unknown stop/PID state. The change does not claim atomic observation-and-signal against hostile same-UID mutation. No raw arguments or provider errors are added to persisted ledger receipts.

The original twenty authored methods remain present. The changed foreign-process fixture now first pins a valid receipt, making its changed-start assertion meaningful under the separate-clock contract; its assertions remain. Five additive methods cover Linux parser denial/privacy order/birth stability, independent OS-versus-PG timestamps, unstable first receipts and changed PG epoch denial before inspection. These twenty-five methods were inspected, not run. No actual /proc, ps, libproc, PostgreSQL, signaling, compiler, C headers, linking or test compatibility was exercised.

Remaining gates: module isolation, compiler/link/CGo header compatibility, real platform provider qualification, the authored synthetic cases and actual owned PostgreSQL lifecycle are NOT RUN or remain held. This source review provides no test/DB/provider acceptance or authorization to retry those gates.

Frozen current source SHA-256:

- `backend/internal/modules/functions/migrations/testutil/cluster.go`: `9d7884c8ad30d50cb83e5a6f957a653872d322b4309946f03dacafe3e4be93c7`
- `backend/internal/modules/functions/migrations/testutil/ownership_ledger_test.go`: `be3ba6eafdeeea64e5d2a3a10c2ed4245e646603c5dc7f1dcd79238c7e92fe83`
- `backend/internal/modules/functions/migrations/testutil/process_darwin_cgo.go`: `923480e5003eb37e25679e132c263376e3326350503a1805161a1ab01ec78443`
- `backend/internal/modules/functions/migrations/testutil/process_unsupported.go`: `68294a15bb2a7e7811ada32957a51628bfeb22c5047685505623361bcb0e0a9f`
- `backend/internal/modules/functions/migrations/testutil/process_linux.go`: `b732381669981a3f4bb5bec1b69d96184afa5bae3246c87c23e93e454ebcfb29`
- `backend/internal/modules/functions/migrations/testutil/process_proc.go`: `9a55b7ca2f8fef4a5011bbb12b96554a7079f5d195865d9d179f6ef4badbbff3`
- `backend/internal/modules/functions/migrations/testutil/process_identity_test.go`: `0d1586462720ae8defedb06ac97558caf42f915dc2434f08f0d87df0eff89eb0`

Saved freeze: `.run/functions/pg0203-author-y0362iur/frozen-source.json`, SHA-256 `8b3b09fcfffb007dab18038adf8674abacb36e7229eb592a0bbeeb92f3cc50cc`.
