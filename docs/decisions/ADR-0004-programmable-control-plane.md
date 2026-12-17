# ADR-0004: Programmable infrastructure control plane

- Status: approved
- Date: 2026-12-11
- Approval (owner, date): project owner, 2026-12-11; explicit O1–O9 approval, conditional release gates retained

## Context

Official runtime SDKs 0.7.0 do not expose secure infrastructure management. Existing dashboard rules/index/policy services are reusable but contain verified source gaps, including catalog-only indexes and draft/live conflation. See [current-state evidence](../../work/initiatives/PROGRAMMABLE-PLATFORM/current-state.md).

## Options

Expose dashboard endpoints directly; extend runtime/trusted API keys; create a separate service/BaaS; or introduce a separate control router/client within the authoritative Superso Core. Alternatives and security/compatibility tradeoffs are recorded per decision A1…A8 in the [architecture](../../work/initiatives/PROGRAMMABLE-PLATFORM/architecture.md).

## Decision

Propose one Core with `/v1/management`, separate project-bound opaque grants, explicit owner-confirmed plans, shared hardened services, immutable configuration/rule revisions, real index jobs and separate trusted SDK entrypoints. Preserve runtime contracts and HPP. No implementation until [owner decisions](../../work/initiatives/PROGRAMMABLE-PLATFORM/owner-approval.md) are approved.

## Consequences

Additional grant/coordinator/job/audit infrastructure is required; dashboard adapters must share revision and security invariants. No public/user/trusted runtime key obtains management privilege. Compatibility/migration/rollback and full dual-SDK acceptance follow [task graph](../../work/initiatives/PROGRAMMABLE-PLATFORM/verification-roadmap.md). Direct-only provider recovery remains a mandatory qualification gate, not an invented provider API. Stage A is documentation only; separate release authority remains required.
