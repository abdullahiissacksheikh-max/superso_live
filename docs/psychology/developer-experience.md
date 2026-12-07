# Developer mental models, cognitive load and ethical UX

Status: **proposed** principles; no user research has been conducted. Owner: project owner. Last verified: 2026-12-04 (static reading, base `c167bce` + working tree). Basis: [personas (hypotheses)](../../design-research/16-USER-PERSONAS-AND-JOURNEYS.md), [design direction](../../design-research/05-DESIGN-VISION-AND-DIRECTION.md).

## Mental model to reinforce
Owner → project → service → resource. Platform operators and application users are different people. Keys identify a project; user tokens identify a person.

## Cognitive load
- Keep project context visible; one primary action per page.
- Same word for the same thing in UI, API, SDK and docs.
- Show safe defaults; disclose advanced settings when needed.

## Actionable errors
State what failed, why (stable code), and the next step. Example shape: `AUTH_PROVIDER_DISABLED` → "Email sign-in is disabled for this project. Enable it in Auth > Providers." Never expose secrets or whether another tenant's resource exists.

## Developer experience
Copyable examples that match published SDK versions; explicit server-only warnings for privileged keys; typed errors with retry information.

## Ethical UX
No dark patterns; confirm destructive actions with their consequence; never present configured or mocked features as live; make cost-incurring actions explicit.

## Validate by
Walkthroughs of the journeys above on synthetic data. Record observations before claiming improvement.
