# Claim/drain independent static review

CHANGES REQUIRED: CD01 (medium, one-use transfer contract). Reviewer read only the
named claim/test, guestbridge Host and LocalDrain source plus task. No tests,
compiler, module, OS/provider/guest/database or held checks ran. Three authored
methods/eight uncertainty subcases remain unrun.

CD01: CLAIM_DRAIN_TASK requires one-use slot transfer and duplicate rejection.
RunOne instead copies result.Host into a local Host value, wraps its stopper and
runs it without consuming or recording any shared one-use identity. The original
Host is unchanged. A trusted claim accidentally returning that same Host/assignment
for two sequential or concurrent RunOne calls is not rejected by this layer:
each reservation can enter Host.Run and call the physical stopper again. With
sufficient pool capacity both can run; after successful stops both can release.
The comment requiring exclusive transfer is a caller convention, not implemented
duplicate rejection. None of the current tests exercises reused transfer identity.
This is static contract reasoning, not an executed guest/reproduction or demonstrated
host/lease-authority bypass. Guestbridge's current guard remains mandatory for
actual guest I/O.

Root must either implement an explicit shared one-use transfer/receipt boundary
and add duplicate sequential/concurrent cases, or explicitly narrow this task's
guarantee to rely on a separately enforced trusted-claim contract and identify
that dependency. A Host pointer copy or local stopReceipt alone cannot establish
consumption. Reviewer does not edit implementation; await a new frozen candidate.

Other reviewed behavior is conservative: LocalDrain reserves before claim and
uses shared synchronized state/once release, closes future admission permanently
on drain, and never frees active slots on waiter cancellation. RunOne releases a
strictly empty result only when no Host or assignment bytes accompany it. Errors,
contradictory empty responses, missing/typednil stoppers and unknown identities
retain their slot. A late transferred Host runs its existing bounded cleanup path;
claim error/contradiction forces guardnil before guest I/O and never accepts output.
Physical stop errors or expired cleanup context cannot record a stopped receipt.

Guestbridge Host checks job/lease binding before cleanup registration, stops under
a detached five-second bounded context before returning, and requires ordinary
current guard/connector/logs and signed binding for guest I/O. RunOne releases only
after Host.Run returns with a confirmed stop receipt; a subsequent run error can
still return with locally drained physical work. Missing binding cannot fabricate
stop success. These checks are not native qualification, durable settlement or
reconciliation: unknown slots intentionally block local drain and no replacement
pool may be treated as proof that they disappeared.

The task's trusted physical Stopper and current authority/guest provider remain
external required dependencies. No result establishes version/execution completion,
usage, lease settlement, host restart safety or tenant/KVM/platform readiness.
All prior held expected-tree/module/patch/CLI/oracle/custody/proof/assembly checks
remain untouched. No source or test was modified by this reviewer.

## Exact reviewed hashes

- `backend/internal/modules/functions/workerpool/claim.go`: `a12b51d055944ea4f4f6f456526ee4803c07c6f2dfd33db644fdab589f5836db`
- `backend/internal/modules/functions/workerpool/claim_test.go`: `63d239186a161988844bf0f672bc56f7c88bb9f1e3adc26fcd616158217870ad`
- `backend/internal/modules/functions/guestbridge/host.go`: `d0d2d73db9fc1aa7d9ff6ede1db1e03f4afc8191b5eeba708d5025b43a9c7f8d`
- `backend/internal/modules/functions/orchestration/local_drain.go`: `125f77b9c0d6188c331dd947eafd9de898153df8fb449a62608d283f2ae73dfc`
- `work/initiatives/SUPERSO-FUNCTIONS/CLAIM_DRAIN_TASK.json`: `ecc0c716f966d7261838753ba7ac12e471542c662d7ba2cc8983fdc51da44748`
