# Worker-control coverage delta

2026-12-14 · Independent static review · pending → in-progress → passed for the two targeted coverage additions. This report is the only reviewer-owned change.

Compared .run/functions/worker-control-coverage-_qkfvzxz/lifecycle_test.before.go (SHA-256 33ea9ca2af9f73d625ec30b1e25ad7cde33a6c2a7e64f3a2cc24ecb9c562be74) with backend/internal/modules/functions/workerapi/lifecycle_test.go (7aba52e0a251bb1ccb4cc669b864c9cdbb739084172e1583f274c3c3e26ef70c).

* The TLS shape test now proves the positive baseline passes and changes one field at a time on a fresh config for both callbacks, named selection, absent chain and absent key. The placeholder identity is suitable only for structural checking. The former direct nil case remains indirectly covered by RunControl with empty options.
* The deadline case keeps Serve blocked after parent cancellation and successful shutdown, then expects ErrControlDrain. Its close callback releases Serve. One optional improvement remains. The assertion checks the returned error only, so omitting the hard close could still pass and leak the blocked goroutine. Assert a forced-close flag or check that stop was closed before returning, with cleanup on failure.

No test execution, TLS handshake or production-source change in this review. Runtime verification remains open.
