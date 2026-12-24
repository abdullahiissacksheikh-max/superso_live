# Flutter SDK 0.8.0 references

Functions and Media are NOT available on superso.live in 0.8.0. New: [functions](functions.md) (not available), [management library](management.md) (trusted tooling only), resumable uploads and download tokens in [storage](storage.md).

**Read first:** [MANDATORY_INTEGRATION_POLICY.md](../MANDATORY_INTEGRATION_POLICY.md) (mandatory rules, decision checklist, gap report). Use only the matching published version. No backend checkout is required.

| Need | Entry |
|---|---|
| Setup and lifetime | [Installation](installation.md), [initialization](initialization.md), [configuration](configuration.md) |
| Authentication, identity, metadata, users | [Auth](authentication.md), [0.8.0 migration](migration-0.8.0.md), [0.7.0 migration](migration-0.7.0.md), [0.6.0 migration](migration-0.6.0.md), [authorization model](authorization.md), [0.5.4 migration](migration-0.5.4.md), [0.5.3 migration](migration-0.5.3.md), [0.5.2 migration](migration-0.5.2.md) |
| Database | [Database](database.md), [private notes boundaries](private-notes.md) |
| Realtime and presence | [Realtime](realtime.md), [socket event catalog](websocket-events.md) |
| Media/signaling/WebRTC ownership | [Media](media.md), [platform constraints](platform-compatibility.md) |
| Storage | [Storage](storage.md) |
| Notifications | [Notifications](notifications.md) |
| Payments | [Payments](payments.md) (server-only operations, order amounts, idempotency, error codes) |
| AI | [AI](ai-gateways.md) |
| Exact signatures/defaults | [Public API](api/index.md) |
| Wire bodies, routes, responses | [HTTP](http/index.md), [transport/errors](transport-and-errors.md) |
| Complete callable mapping | [Coverage manifest](../inventories/coverage-manifest.json) |
| Verification | [Current evidence](../evaluations/verification-0.8.0.md), [0.7.0 evidence](../evaluations/verification-0.7.0.md), [0.6.0 evidence](../evaluations/verification-0.6.0.md), [0.5.4 evidence](../evaluations/verification-0.5.4.md), [0.5.3 evidence](../evaluations/verification-0.5.3.md), [0.5.2 evidence](../evaluations/verification-0.5.2.md), [coverage](../evaluations/coverage-report.md) |

Machine-readable catalogs include exports, public members, models, serializers, transport sites, HTTP dispatches, expanded routes, socket events and archived-resource disposition. Source locations are relative to the verified pub.dev archive, not private infrastructure. Generated callable examples give all explicit public callable shapes; practical examples and offline tests exercise selected flows. These are distinct coverage denominators.
