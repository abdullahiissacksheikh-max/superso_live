# Developer workspace redesign

Use the [route ledger](03-COMPLETE-PAGE-INVENTORY.md) for individual screens. Preserve all query parameters, fetched fields, action handlers, and eligible operations. Each module gets one visual hierarchy governed by its dominant task.

| Slice | Composition | Sensitive checkpoint |
|---|---|---|
| API Keys | Dense key metadata table and restrained action menu. Visually distinguish masked values, metadata and reveal surfaces. | Keep scopes, policy inputs, copy feedback, reveal eligibility, rotation, revocation and clearing. Secrets never enter baseline screenshots. |
| Authentication | User list plus detail pages for investigation. Provider/integration cards only when configuration status has a real meaning. Separate required, optional and provider-specific inputs. | User identity is project-scoped. Verify zero-valued lifetime settings, reset or other existing confirmations, and pagination. |
| Database | Keep collection/browser context, document editor and query workflow distinct. Use resizable or responsive visual regions only if editing state survives. | Keep filter semantics, structured JSON, integer/number values, exports, exact-name delete, request/error state, logs and rule text. |
| Realtime | Put connection and channel context above tables, activity and presence. Collocate timestamps and identifiers. | Preserve request/polling cadence, subscription lifecycle and encoded channel parameter. |
| Media | Group sessions, people and controls by operational intent. Condense status and telemetry rows, preserve detail routes and danger-action spacing. | Maintain SSE lifecycle, pending feedback, host/participant boundaries, and media control eligibility. Limit visual QA to existing device and capture fixtures. |
| Storage | Separate bucket context, file table, upload state and provider configuration. Preserve readable sizes and progress. | Preserve multipart/chunked flow, delete/access rules and existing provider availability. |
| Notifications | Separate composition, targeting and delivery feedback. Tables for queue, inbox, schedules and logs. | Preserve recipients, channel choice, template variables, send confirmations and provider bounds. Missing SDK endpoints remain baseline issues. |
| Payment | Transactions and logs use stable amount/currency/status columns. Provider settings separate operational actions from credentials. | Preserve duplicate-submit protections, Stripe/WaafiPay distinctions, precision, and server outcomes. Exercise only disposable/sandbox fixtures. |
| AI | Provider and model discovery separate from usage, logs, limits and settings. Emphasize active scope and token units. | Preserve provider availability, secret masking, model choices and existing limits. No invented streaming UI. |
| Project analytics/settings | Charts use consistent range controls and labels. Group settings by routine versus destructive actions. | Keep range semantics and no-data handling. Preserve environment/state meanings and all confirm prompts. |

At 320px allow horizontal scrolling within a labelled data region. Keep actionable labels and active filters visible outside that region. Long text and IDs should wrap, truncate with accessible disclosure, or be copyable through the existing control.
