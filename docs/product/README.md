# Product: vision, requirements, prioritization

Status: **proposed** wording derived from source and existing research; not yet owner-approved. Owner: project owner. Last verified: 2026-12-04 (static reading, base `c167bce` + working tree).
Evidence: [product understanding](../../design-research/01-PRODUCT-UNDERSTANDING.md), [master guide](../project-knowledge/01-PROJECT-MASTER-GUIDE.md), [personas (hypotheses)](../../design-research/16-USER-PERSONAS-AND-JOURNEYS.md).

## Vision (proposed)
A developer platform that gives each application project authentication, data, files, realtime, media, notifications, payments and AI access behind one API and two official SDKs.

## Users
Platform owner, developers who operate projects, and application end users (who belong to a project).

## Real problems observed in repository evidence
| Problem | Evidence |
|---|---|
| Client-held keys could administer users | [Auth security audit](../../AUTH_VNEXT_SECURITY_AUDIT.md) |
| OAuth advertised by SDK builders but not operational at baseline | [provider matrix](../../AUTH_PROVIDER_POLICY_MATRIX.md) |
| Paid SMS cost protection unproven | [cost policy](../../AUTH_OTP_COST_POLICY.md) |
| SDK/server route mismatches | [route inventory](../internal/SDK_ROUTE_COMPATIBILITY.md) |
| Configured state can look like working provider | [product understanding](../../design-research/01-PRODUCT-UNDERSTANDING.md) |

No usage, revenue or satisfaction metrics are available; none are assumed.

## Standing requirements (proposed)
1. Tenant isolation on every request.
2. Existing SDK calls keep working, or a documented migration ships first.
3. The UI states only what is actually configured and verified.
4. Errors say what happened and what to do next.
5. No secret reaches a browser or mobile bundle.

## Requirement template
Problem, user, evidence, behaviour, non-goals, acceptance criteria, compatibility impact, owner approval (name/date).

## Prioritization (proposed)
1. Active security incidents and data-loss risks override all scoring.
2. Then release blockers for approved work.
3. Then score = (user impact + evidence strength + risk reduced) / effort, each 1-5. Record the evidence for every score.

Priorities become "owner-approved" only when [roadmap](roadmap.md) records the approval.
