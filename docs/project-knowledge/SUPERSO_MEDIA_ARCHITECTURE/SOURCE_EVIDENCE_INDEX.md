# Source evidence index

Snapshot is `main` at `ceae0d359e3d7c0721fc16dd54b6307204ed96dd` plus the pre-existing dirty tree. Research does not turn that whole candidate into a release. All source evidence below is read-only. The [current audit](current/CURRENT_STATE.md) records five source SHA-256 receipts; [SDK audit](sdk/SDK_AUDIT.md) records exact retained package and candidate comparison receipts.

## Implementation and contract crosswalk

| Evidence | Exact source or canonical reference | What was inspected |
|---|---|---|
| Bootstrap and service boundary | [main.go](../../../backend/cmd/api/main.go), [services.go](../../../backend/internal/modules/media/service/services.go) | `NewMediaServices`, mounts, identity wiring, lifecycle sweeper and shutdown |
| Exact HTTP registration | [routes.go](../../../backend/internal/modules/media/api/routes.go), [golden216](../../internal/media-routes.txt), [route test](../../../backend/internal/modules/media/tests/routes_dump_test.go) | Both prefixes, literal and action-loop registration, admin-only and signal exceptions; [111-section inventory](current/HTTP_INVENTORY.md) |
| Actor and target enforcement | [middleware.go](../../../backend/internal/modules/media/api/middleware.go), [policy.go](../../../backend/internal/modules/media/service/policy.go) | Project/session lookup, SDK scope, participant/host actor and rank checks; current semantics separately from proposed private read policy |
| Request and response schema | [requests.go](../../../backend/internal/modules/media/dto/requests.go), [responses.go](../../../backend/internal/modules/media/dto/responses.go), [models](../../../backend/internal/modules/media/model) | Field names, types, optionality and shape bindings, linked by operation appendix |
| Error behavior | [errors.go](../../../backend/internal/modules/media/errors/errors.go), [handler context](../../../backend/internal/modules/media/api/context.go) | 32 Media code/status mappings, platform-auth envelope boundary and safe failure handling |
| Sessions and host lifecycle | [sessions.go](../../../backend/internal/modules/media/service/sessions.go), [session model](../../../backend/internal/modules/media/model/live_session.go), [project lifecycle](../../../backend/internal/modules/media/service/project_lifecycle.go) | Start/terminal state/rank behavior, unowned-session start exception, reconcile and shutdown |
| Participant lifecycle and proof | [participants.go](../../../backend/internal/modules/media/service/participants.go), [token.go](../../../backend/internal/modules/media/service/token.go), [identity.go](../../../backend/internal/modules/media/service/identity.go) | Reuse/admission, user/guest identity enrichment, mpt2 audience/type/TTL and legacy compatibility |
| Pending permissions and moderation | [permissions.go](../../../backend/internal/modules/media/service/permissions.go), [moderation.go](../../../backend/internal/modules/media/service/moderation.go) | 9 self/28 moderator operations, stage/media source grants, rank guard and targeting |
| Waiting/breakouts/queue | [rooms.go](../../../backend/internal/modules/media/service/rooms.go), [rooms handler](../../../backend/internal/modules/media/api/handlers_rooms.go) | Durable parent-scoped decisions and room moves, speaker queue, waiting admission |
| Voice rooms | [voice.go](../../../backend/internal/modules/media/service/voice.go) | Shared session model, two voice-self/eight voice-host actions and host transfer |
| Settings and relay disclosure | [settings.go](../../../backend/internal/modules/media/service/settings.go), [settings model](../../../backend/internal/modules/media/model/media_settings.go), [session handlers](../../../backend/internal/modules/media/api/handlers_sessions.go) | First-use persistence, validated limits, configured relay fields and current read projection |
| Signaling preflight and upgrade | [api/signaling.go](../../../backend/internal/modules/media/api/signaling.go), [sfu_hooks.go](../../../backend/internal/modules/media/service/sfu_hooks.go) | Project/identity/admission/role/capacity before WebSocket, reservation and connect/close effects |
| Wire messages | [engine/signaling.go](../../../backend/internal/modules/media/engine/signaling.go) | `SignalMessage`, nested/top-level normalization, ready/offer/answer/ICE/track_info, disconnect |
| SFU transport and packets | [go.mod](../../../backend/go.mod), [sfu.go](../../../backend/internal/modules/media/engine/sfu.go), [room.go](../../../backend/internal/modules/media/engine/room.go), [keyframe.go](../../../backend/internal/modules/media/engine/keyframe.go) | Pion3.2.40, ICE options, role connections, forwarding policy, counters, keyframes and RTCP |
| SDP direction compatibility | [sdpdir.go](../../../backend/internal/modules/media/engine/sdpdir.go) | Answer-direction adjustment relevant to stopped publisher tracks |
| Event catalog and delivery | [events.go](../../../backend/internal/modules/media/service/events.go), [bus.go](../../../backend/internal/modules/media/service/bus.go), [stream.go](../../../backend/internal/modules/media/api/stream.go) | 77 event names/emitters, transient bus/SSE and session validation; [wire inventory](current/SIGNALING_AND_EVENTS.md) |
| Realtime subscribe boundary | [dispatcher.go](../../../backend/internal/modules/realtime/engine/dispatcher.go), [server-origin test](../../../backend/internal/modules/realtime/engine/dispatcher_media_test.go) | Server-only publication claim vs separate private-room subscriber authorization |
| Schema and ownership | [Media migrations](../../../backend/internal/modules/media/migrations), [repository](../../../backend/internal/modules/media/repository) | Fourteen migrations and durable tables, parent scopes, unused legacy features removed by014 |
| Frontend mapping | [Media pages](../../../frontend/src/pages/projects/media), [Media service](../../../frontend/src/services/media.service.ts) | Fourteen tabs and detail actions, field producers and metric limits; [dashboard mapping](current/DASHBOARD.md) |
| JS SDK | [Media source](../../../supersosdk/src/media), [canonical skill](../../../skills/superso-sdk/SKILL.md), [version receipt](../../../skills/superso-sdk/VERSION.json) | 0.7.0 retained package, working/candidate distinctions and331 Media-classified callable rows |
| Flutter SDK | [Media source](../../../superso_flutter_sdk/lib/src/media), [canonical skill](../../../skills/superso-flutter-sdk/SKILL.md), [version receipt](../../../skills/superso-flutter-sdk/VERSION.json) | 0.7.0 retained package, eight Media library comparisons and301 callable rows |
| Method/event parity | [method matrix](sdk/DUAL_SDK_PARITY.md), [SDK audit](sdk/SDK_AUDIT.md) | 105 normalized HTTP pairs in each SDK,77 room events and explicit platform-helper differences |
| Historical Media tests | [test source](../../../backend/internal/modules/media/tests), [physical gate record](../../../acceptance/media/FINAL_ACCEPTANCE_AUDIT.md), [old canonical architecture](../../../src/media/MEDIA_ENGINE_CURRENT_STATE.md) | Prior fixture/assertion scope, physical failures/fixes and unfinished follow-up. Older version statements remain historical. |
| Latest candidate limits | [implementation checkpoint](../../../work/initiatives/PROGRAMMABLE-PLATFORM/implementation-checkpoint.md), [project status](../../../PROJECT_STATUS.md) | Read-only evidence of candidates and restricted/failed native qualification. Initiative work was not resumed. |
| Operations context | [Master Runbook](../../operations/SUPERSO_PRODUCTION_INFRASTRUCTURE_MASTER_RUNBOOK.md) | Historical resource inventory and unverified Media traversal statement. No server access or credential retrieval. |

## Preservation receipt

The interrupted session and resumed session produced the same content digest for **2,584 pre-existing non-research files**: `20513688791dd475ad8c54827d2cfd28a49a04bcc90b4333fbc6da67648f192f`. The calculation sorts Git tracked/modified/deleted/untracked nonignored file names, excludes this research folder, `.env`-named files, symlinks and non-files, then hashes each path plus SHA-256 content digest. It reads no runtime environment. The final validation repeats the same calculation.

Original four root research files were present at resume with SHA-256 values:

| File | Resume hash | Preservation approach |
|---|---|---|
| RESEARCH_STATUS.md | b2e1df341f6482a1dd6980da8a7612a8b9fff6db1d9a7b13b0663201033944d0 | Preserve initial registration/table and append lifecycle checkpoints. |
| TARGET_ARCHITECTURE.md | da0122d0c4e005d0ea249f6aa4143cc33238dfc2ad431a7e1c01b1d9634aa735 | Preserve initial content and append current SFrame reference. |
| INTEGRATIONS_AND_SECURITY.md | 2541f075789a1f5a884530371f27003258bd71ab63a506654c2f6d63444b03bd | Preserve initial content and append current SFrame reference. |
| PROPOSED_CONTRACTS.md | 69933add885977c2406d02554b132884f9e670f7fbb996add312451f55ff0d06 | Preserve original draft; further specification can be appended with explicit proposal status. |

All ten earlier specialist documents were retained. Source and SDK corrections were made within their existing Markdown files and explained in the reconciled audits. Earlier test reports, failed attempts, immutable skill archives, source code, configuration and parallel worktrees were not rewritten. The aggregate receipt covers nonignored regular files in this checkout; sibling/ignored trees were neither searched nor claimed as hash-qualified. No mutation command targeted them.
