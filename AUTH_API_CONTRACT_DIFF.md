

## Update 2026-12-07
- `POST /api/v1/projects/:projectId/auth/integrations/hormuud/verify`: checks credentials with the Hormuud token endpoint (no SMS); integration config gains `verification` and `verified_at`.
- `PUT .../integrations/hormuud`: empty `password` keeps the stored one; `sender_id` 1-11 letters, digits or spaces; `enabled: true` requires verification (otherwise saved disabled, 422).
- Provider responses add read-only `callback_url`.
- `GET .../usage/metrics` adds `provider_balance_failed`; credit account detail adds `last_provider_balance_failure` and a computed `send_ready`.
- Contact change and OAuth start may return 429 with `Retry-After`.
