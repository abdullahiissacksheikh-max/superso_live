# 15 — Dashboard UX plan

Design system preserved (existing `FieldGroup`, modal and card components, CSS variables). No new top-level navigation.

| Place (existing) | Change | Why there |
|---|---|---|
| API Keys → Create/Edit (`CreateApiKeyModal.tsx`, `EditApiKeyModal.tsx`) | one "Trusted server key" toggle with warning; when on: Allowed IPs required, Allowed Domains disabled; card badge "Server" | keys are credentials; the toggle is a credential property, not a permission catalogue |
| API Keys → card | show "Legacy user administration" badge for keys still carrying `users:admin` | transparency during migration |
| Database → Rules (`pages/projects/database/DatabaseRules.tsx`; `EXPR_OPTIONS` at lines 40-44 holds plain strings, so the `RuleExpr` type must become a structured union) | add choices "Owner only", "Owner field…", "Role in collection…" (collection picker, field, list of free-text values), "Any of / All of"; deploy shows `ROLE_SOURCE_NOT_PROTECTED` errors inline; a "Role sources" hint lists collections used for roles | data access rules already live here |
| Authentication → existing **Settings** tab (`AuthLayout.tsx:9`), new section "User management access" | five rows (`users.read`, `.update`, `.disable`, `.delete`, `.create`) each with the same expression picker; default "No one (trusted server key only)" | user administration belongs to Authentication |
| Notifications → Settings | `notifications.send` and project-wide inbox expression; enforcement status | service-local |
| Payments → **Gateways** tab (`PaymentLayout.tsx:4-8` has Overview, Gateways, Transactions, Logs, Analytics; no Settings tab) | `payments.manage` expression; enforcement mode (report-only/enforced) with would-deny counts; webhook endpoint URL and secret status (Stripe) | service-local |
| Storage → Settings | `storage.manage` (bucket create/update/delete) expression | service-local |
| Project Settings → **new** Security section (`ProjectSettings.tsx` has none today) | enforcement overview per service: report-only/enforced, would-deny counts for the last 7 days, switch per service | one place to finish the transition |

Not added: role dropdowns, permission lists in key dialogs, application-specific presets. The expression picker shows a JSON preview so advanced users can copy policies.

Accessibility: every new control labelled; errors announced (existing pattern in `EditUserModal`); no colour-only state.
