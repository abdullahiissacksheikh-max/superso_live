# Native enable revised source delta review

SCOPED STATIC PASS, no findings. Exact production e978ee8c and test9e02e9c7
match freeze b35f6584. Inverting the three author's declared transformations
restores exact previously reviewed3149/341c bytes. The sole production change is
the comment explaining mutable future default versus immutable active runtime;
SQL and runtime behavior are unchanged.

The fixture now directly uses the root-supplied stable NewWithLedger API with
FUNCTIONS_TEST_CLUSTER_LEDGER_DIR and recreates static synthetic native graph,
actual direct ledger charging, and legacy/unknown signed-artifact metadata. No
helper definition or generic DB API was looked up. This is source review of the
fixture declaration, not evidence that SQL/migrations/setup succeeds or that the
PG recovery/process provider is qualified. No real artifact/host qualifier is
created. The five existing top method bodies invert exactly except one additive
subcase, now22 authored named subcases. That case exercises qualified same-family
future default change, then enables using the immutable pinned active runtime.
It does not equate fake qualification with operational readiness.

The separately released root update_review_test.go binding delta c072c715 is only
the os import and NewWithLedger(t, os.Getenv(...)) replacement. Its exact inverse
restores the supplied365d5310 backup, with all test logic/assertions retained.
No root Update implementation or held update patch was read/reconstructed.

Prior static review limitations remain: the concrete active-compatible native
verifier is absent, actual caller transaction and outer Update behavior require
separate integration checks, no full M04/host/stage/runtime claim. Tests, compile,
formatter/vet, SQL, module queries, OS/process/provider checks and tool/SDK methods
were NOTRUN. Root must separately approve the owned helper/provider and exact
finite target/execution before any such checks. No held outputs were recovered.
