# Independent architecture and security review

Reviewer is the source-reconciliation specialist, separate from the author of the four documents below. Date 13 December 2026. This review covers the architecture, integration, draft-contract and future-acceptance slice. The reviewer authored the current-state reconciliation and does not self-approve that separate slice here.

**Verdict — passed for the reviewed research slice.** No blocking documentation defect remains in this slice. Owner architecture approval, implementation and all future runtime acceptance remain pending. Proposed performance thresholds are candidates for owner workload/UX approval.

| Reviewed document | SHA-256 |
|---|---|
| [TARGET_ARCHITECTURE.md](../TARGET_ARCHITECTURE.md) | `27fc0af36bbf347587bfc09aee2a65f6578396e806913ee96065e42ef09deb84` |
| [INTEGRATIONS_AND_SECURITY.md](../INTEGRATIONS_AND_SECURITY.md) | `b741f55d7faabdcc2eca1600eb81b08384dd270529fb9bb6dc8caaae00497e69` |
| [PROPOSED_CONTRACTS.md](../PROPOSED_CONTRACTS.md) | `69933add885977c2406d02554b132884f9e670f7fbb996add312451f55ff0d06` |
| [verification/FUTURE_ACCEPTANCE_SPECIFICATIONS.md](../verification/FUTURE_ACCEPTANCE_SPECIFICATIONS.md) | `7c68379ec4585b71117b120dd482341be939170df845b1c39b596a97eea9e7ad` |

## Independent checks

| Question | Evidence examined and result |
|---|---|
| Does the selected architecture preserve actual Superso components? | Read `backend/internal/modules/media/api/routes.go`, `api/signaling.go`, `engine/room.go`, `engine/signaling.go` and `service/events.go`. Existing project-scoped HTTP mounts, publisher/subscriber negotiation, Pion forwarding and Realtime event emission support retaining the engine. Node leases, directed subscriptions, processing jobs and passive delivery are proposed additions. |
| Are existing lifecycle statements accurate? | Compared `model/live_session.go` allowedTransitions with the existing-state row. Scheduled/waiting/live/ended/cancelled/archived and same-state retry match. Reviewed `participants.go`, `permissions.go` and `moderation.go` for replacement, actor, stage and forwarding-policy context. Future call/worker/coordinator state names are design states, with no claim that source enums implement them. |
| Are the privacy gates grounded in source? | `GetSettings` returns `model.MediaSettings`, which serializes configured TURN fields. Realtime `Dispatcher.onSubscribe` has dedicated database/presence handling but no Media membership check. Client publication prohibition in `onPublish` is a different control. The docs correctly require room metadata, delivery and signal authorization together. No exploit, credential retrieval or security traffic was performed. |
| Are token and revocation requirements separated from current proof? | Read `service/token.go` and `api/signaling.go`. Current claims bind project/session/participant/type/audience/expiry. Fresh admission, active-policy invalidation and future role/room tickets remain explicit acceptance requirements. The documents avoid claiming uniform current logout/revocation enforcement across all transports. |
| Are E2EE implications stated honestly? | Ordinary Pion forwarding terminates hop encryption. The proposal requires endpoint identity, key distribution, rekey, sender identity and client compatibility before a privacy claim. Recording/AI trust is explicit. Public RFC 9605 and RFC 10079 HTML were independently opened. The November 2026 update adds registry fields and AES-256-CTR/HMAC-SHA512 suite registrations; application key management remains a separate concern. |
| Are network/device success claims bounded? | Future acceptance distinguishes ready/admitted/ICE-connected/decoded media, low-level SDK transport vs app-owned capture, browser vs native/physical device evidence, direct vs relay paths, and optional codec/transform qualification. Interrupted and failed native work stays in its original initiative. |
| Is this an implementation authorization? | All proposed API interfaces are marked PROPOSED — NOT IMPLEMENTED. Acceptance begins with separate fixture/target authorization. Functions/Management candidate work is referenced for interface context. No source, migration, provider or Production work was requested by these documents. |
| Do the artifact links resolve? | Read-only path check found 20 local links across these four documents and zero missing targets. This count does not claim that external links or every future implementation link was executed. |

A precision suggestion was reported to the lead for the future fault matrix. A scoped media permission revocation should stop the affected publication/capture/subscription intent and preserve any still-authorized receive-only connection. Ending the session closes all room-owned transports and retry intents. Existing per-role connection ownership supports this interpretation; it is not a blocker to the current research recommendation.

## Scope and limits

The reviewer performed source reading, static comparisons and local documentation-path checks only. No API, database, browser, media, provider, load or Production runtime test occurred. Source conformance is documentation evidence and does not qualify private calling, relay enforcement, background mobile behavior, packet confidentiality or capacity. The final independent reviewer must separately check the source-author slice, full deliverable inventory, traceability, decisions, models and no-change evidence.

Primary public sources for the reviewed encryption statement are [RFC 9605](https://www.rfc-editor.org/rfc/rfc9605.html) and [RFC 10079](https://www.rfc-editor.org/rfc/rfc10079.html).
