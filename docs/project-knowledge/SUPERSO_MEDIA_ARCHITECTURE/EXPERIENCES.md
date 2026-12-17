# U5 · Policy, application journeys and management

All workflows below are proposed. For deployable 0.7.0 primitives use the [current journeys](sdk/DEVELOPER_JOURNEYS.md) and [method matrix](sdk/DUAL_SDK_PARITY.md). New operations resolve through [U2](CONTRACTS.md). U3 owns persistence and U4 owns packet behavior.

## Policy compiler

Five profile families capture distinct admission and moderation models. Each published revision has an immutable project-scoped profileId, revision, family, enabled feature set, override allowlist, default role rules, admissionPolicyId, permitted delivery modes, encryption floor, recording/processing purposes, expiry and recovery bounds. Store canonical compiled policy, its digest, ceiling revision and provenance on creation. Disabled or incomplete profiles are unselectable. New custom revisions specialize one family, never install client logic.

| Family | Entry, waiting and rank | Sources and subscriptions after admission | Lifecycle |
|---|---|---|---|
| call | Signed caller and invited subjects only, no guests or lobby, no moderation escalation | Audio permits mic only. audioVideo adds optional camera. Direct and group share the same model. Only admitted peers receive. No screen by default. | Ring deadline then participant grace. End direct session on deliberate party exit. Group continues with eligible participants under designated transfer or closes. |
| meeting | Authorized organizer, co-hosts, invited members. Optional bound guest must pass lobby. | Members may request mic/camera, presenter grants screen, approved same-room subscriptions. | Instant or scheduled, explicit transfer, optional successor, breakouts, end by host/deadline. |
| education | Authenticated roster, teacher and trusted school delegate, students waiting by default. No implicit join for platform admin. | Teacher presents camera/screen/audio. Students initially receive teacher/stage, need scoped grants to speak or show video. Study groups use assigned breakout only. | Lesson window, revalidate enrollment on resume. End on teacher timeout unless trusted substitute selected. |
| audio | Named hosts, moderators, speakers, listeners. Project audience admission, optional guest listener only. | Mic only for current speakers. Subscribe to audible stage. Queue position cannot enable a sender. | Transfer host, expire temporary turns, keep approved background listening subject to OS limits. |
| stage | Producer, delegates, approved presenters and entitled audience. Lobby for speaker promotion. | Presenter mic/camera and authorized screen. Audience sees program or allowed stage sources only. | Interactive live is immediate. Webinar preset adds schedule, invitation or public entitlement, moderated Q&A and optional delayed audience. End output before releasing grants. |

Passive delivery is a viewer mode. AI is a scoped participant or processor. Neither bypasses admission. Private voice/video and group size are call inputs. Webinar and custom presets have their own pinned revisions. Default to restricted visibility, no guest, no processing, capture off, transport protection mandatory and no automatic host succession. Endpoint-encrypted revisions demand compatible endpoints before admission. An incompatible recording, bridge or bot configuration is rejected.

1. Load project ceiling and policy in one consistent read. Validate enabled features, region, client capabilities and all required limits. Nonnegative integer maxima cover participants, publishers, tracks by source, screens, breakouts, bitrate, job count, viewer grants, duration, reconnect grace and grant lifetime. Missing required cap fails compilation. Zero permits none. Validate relational limits such as publishers ≤ participants.
2. Apply only declared overrides to the selected defaults. Require subsets of allowed roles/sources/delivery, numeric values inside the permitted interval and no weaker identity, consent or encryption. Reject incompatible combinations and return field errors. Example: education camera grant to a student cannot override an audio-only project. Existing rooms retain snapshots on routine edits.
3. For each operation intersect snapshot, current membership, role, room, rank, source grant, device capability and actual capacity. A ban, explicit emergency denial, expired proof, lost entitlement or consent vetoes permission. A missing positive grant denies restricted actions. Temporary rights end at the earliest applicable deadline. A control-plane policy grant never starts capture.
4. Revoke by committing restriction, revision, audit and targeted enforcement together. Stop pending admissions, fence streams and artifacts, collect observed acknowledgments or expire authority. Do not show success on queueing. Lifting the denial requires fresh evaluation. Emergency restrictions survive rollback.
5. For succession under the session lock compare missing-host revision and server deadline. Return before expiry cancels election. Otherwise transfer to the first still-admitted allowlisted successor by configured order then stable ID, or execute the frozen timeout action. Late former hosts re-enter under current rank. Never promote an arbitrary audience member.

## Calling race and native boundaries

~~~mermaid
sequenceDiagram
  participant C as Caller
  participant A as Core
  participant N as Notifications
  participant D as Recipient devices
  participant M as Media node
  C->>A: Create attempt with authorized conversation
  A->>A: Commit recipients and wake intents
  A-->>N: Deliver expiring hints
  N-->>D: Incoming call
  D->>A: Competing decisions on recipient revision
  A->>A: Lock attempt then recipient and bind winner
  A-->>D: Winner reference or canonical lost decision
  A-->>C: Reconcile attempt and session
  D->>A: Winner joins and reserves role
  D->>M: Redeem ticket and negotiate
  M-->>D: First remote samples
~~~

Outgoing pending → ringing once invitations commit, independent of delivery. Incoming invited → accepted, declined, busy, cancelled or missed. A local dismiss on one device may silence that device only. Explicit decline is recipient-wide. Server time at or past deadline resolves an undecided recipient as missed before considering a new decision. Simultaneous cancel settles outstanding invites only. Once someone accepts, ending an active conversation requires session authority. Group members decide independently, share one bound session and never see other device handles. No accepts and no remaining invites closes the attempt with retained individual outcomes.

Accepted → joined after participation or failed after the bounded connection window. Show connecting until media is observed. A listener alone can be connected with no remote source. Do not count silence as a decoded track. Interrupted transport retains participation only within grace. Recheck rights, use one reconnect loop and fresh generation. Terminal exit releases grants, dismisses system UI, reconciles history and leaves no capture. A device transfer requires explicit authenticated handoff, fences the prior generation and renegotiates. Failed transfer cannot revive an old ticket. Delayed notices never recreate an ended call.

| Platform | Required integration and acceptance |
|---|---|
| iOS native and Flutter bridge | For genuine incoming VoIP, configured APNs/PushKit and CallKit. Report the incoming call promptly through CXProvider while connecting to authority, use stable UUID and minimal safe presentation, finish push handling, update or end stale calls through the connection. Do not wait for Dart startup or a history fetch before required system reporting. Fulfill answer only after service connection and authorized decision. Bind audio to system activation, interruptions and route changes. Test cold start, locked screen, competing answer, cancellation and failed connection. [Apple guidance](https://developer.apple.com/documentation/pushkit/responding-to-voip-notifications-from-pushkit) |
| Android native and Flutter bridge | Register eligible self-managed calling through Core-Telecom with MANAGE_OWN_CALLS, handle answer/disconnect/active/inactive and endpoint changes, show timely call notification. Qualify notification/full-screen eligibility, declared foreground service types and permission prerequisites by target OS. Never assume background camera or mic access. Test denied permission, killed process, audio focus, Bluetooth and concurrent system call. [Telecom](https://developer.android.com/develop/connectivity/telecom/voip-app/telecom) · [service restrictions](https://developer.android.com/develop/background-work/services/fgs/service-types) |
| JS browsers and Flutter web | Secure capture context, permission prompts and user gesture for blocked playback/display selection. Handle device disappearance, tab suspension, multiple tabs competing as devices and closed browser. Web notifications are opportunistic. No native background guarantee. |
| Flutter desktop and other hosts | Advertise only tested plugin, codec, screen and route combinations. App owns OS packaging and permissions. Unsupported means no advertised action. Test focus, suspend, output changes and plugin disposal on each selected OS. |

Native code owns time-critical callbacks and buffers minimal action IDs for a single Dart reconciliation. Persist no ticket in a push. Without approved push credentials or OS support, expose foreground-only behavior. Resolve any generic fetch-before-ring guidance in favor of immediate required OS reporting followed by reconciliation. No push guarantees connection.

## Reference clients and future acceptance

Use the existing JS new Superso or Dart Superso constructor with stage-scoped baseUrl and apiKey, then Auth. Keep privileged keys server-side. SDK transport owns version routing, replacing the terminal v1 segment for advertised v2 operations while preserving the configured origin and path prefix. Never append v2 to v1 or follow a credential-bearing redirect. Both clients discover capabilities and fetch the exact profile revision, register listeners before connecting, read the authorized snapshot and reconcile missed revisions. Typed errors distinguish denial, stale state, transient loss and device refusal. Use [current language conventions](sdk/SDK_AUDIT.md) for existing methods.

Each row is an independent reference app test on both supported clients. Use U2 operation names and shapes. Join after approval or wait for authoritative admission, connect subscriber first, publish only after grant and device permission. For every row interrupt connectivity, reconcile, then leave and dispose listeners, timers, peers and app-owned tracks even on failed HTTP. Compare server state, actual media and resource counts.

| App | Ordered application-specific steps | Independent proof |
|---|---|---|
| Messaging call | Verify contact relationship, create call, decide on two devices, obtain winner session, join, enable optional video, switch device, hang up, fetch history | One winner per recipient, correct missed/declined histories and decoded bidirectional audio. Repeat with group and one refusal. |
| Meeting | Schedule or create instant session, invite and remind through Notifications, start, admit guest, delegate presentation, share screen, move/return breakout, transfer, end | Denied lobby media, no cross-room samples, matching attendance and playback only after consent and finalization. |
| Education | Trusted app maps lesson and roster, starts teacher screen, admits listen-only class, approves question, withdraws mic, conducts breakout, ends and reconciles lesson | Exam explanation stays inside roster, late removal stops receipt, repeat joins do not inflate intervals. Replay separately entitled. |
| Audio | Open audio session, request hand, enqueue, approve timed turn, route headset, transfer and demote | No video, no post-expiry speech, recover background audio only where supported. |
| Live | Start stage, admit co-host, authorize comments/reactions through Realtime and gifts through verified commerce. Start broadcast, obtain playback, promote viewer then demote | One audible path, delayed reactions aligned, no stage privileges from payment, origin failure isolated. |
| Webinar | Schedule stage preset, verify paid or public policy, restrict audience to playback, moderate app-owned Q&A, elevate one presenter, close, publish approved replay | Reject refunded entitlement and stale URL, separate watch time from attendance. |
| AI | Grant notice-specific consent, start bounded processor, attach labeled assistant, interrupt generated speech, consume revised captions/translation, review summary, stop and delete | No access before consent, suppress cancelled output, measure language error and latency by language, prove budget cutoff, revoke mid-turn and remove derivatives. |

## Dashboard contract

Keep the [fourteen entry points and exact v1 API bindings](current/DASHBOARD.md). Group related detail panels below. Project owners retain existing authorized controls. Delegated reads or moderation require explicit action rights. Operator scope is separate. All new projections use U2 management reads scoped to the selected project unless operator-only.

| Group and purpose | Actor, dependencies and actions | Specific failure or confirmation |
|---|---|---|
| Overview, quality, usage | Owner reads overview, usage and measured health by window. Compare reservations, measured ingress/egress, relay and jobs. | Suppress unsupported totals and billing estimates on incomplete intervals. |
| Sessions, voice, waiting, queues and breakouts | Authorized host or owner uses session detail, attendance, timeline and moderation APIs to admit, move, grant, transfer or end. | Confirm target and scope on bans, bulk actions and termination. Show move pending until observed. |
| Participants, publishers, subscribers, tracks and devices | Authorized project directory and scoped peer/track observations. Inspect sources, revoke within rank. | Label stored non-publishers separately from measured subscriber peers. Device hints cannot remotely enable devices. |
| Calls | Owner sees aggregate outcomes only. Caller history belongs to the app. | Suppress identifying small cohorts and never expose device destinations. |
| Profiles, capabilities, settings and TURN | Owner compares revisions and submits validated policy edits. Only authorized secret administration can rotate relay references. | Preview affected future sessions, confirm emergency restriction separately. Redact secrets even on error. |
| Recordings, broadcasts and processing | Entitled operator sees job state, progress, consent and retention. Issue permitted stop, playback or deletion requests. | Confirm cost, distribution scope, stop and purge. Show partial, blocked hold or pending deletion until reconciled. |
| Infrastructure and security | Platform operator inspects nodes, relay, worker leases and drain. Owner reads scoped audit and denials only. | Confirm drain capacity and epoch. Audit privileged reads, never expose other tenants or raw credentials. |

Dashboard identity alone authorizes only the U2 management projections and explicitly listed management commands. For v2 moderation, job start, playback, deletion, attendance and host actions outside that list require a separate verified application identity with the relevant room or artifact rights through the application route. Without that binding hide the action. Never convert an owner cookie into a participant, read full media via incident rights or embed server credentials in the browser. Preserve authorized v1 dashboard controls subject to the privacy gate. Test owner-only denial and independently bound host success.

Every panel loads with an explicit pending indicator. Empty successful collections show no results and active filters. Measured zero requires a reporting producer and complete interval. Missing producer shows unavailable. Past freshness deadline shows timestamp and stale label. Failed retrieval shows safe reason and bounded retry. Hide cached sensitive data on identity change or denial. Disable mutations until current rights and revision reload. Record privileged read or action, actor, target, correlation ID, result and applied revision. Test keyboard, mobile layout, concurrent action conflict, reconnect snapshot, loading, empty, zero, stale, error and denial for every group.
