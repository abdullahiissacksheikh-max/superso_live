# Monitoring and observability

Status: **proposed**. Existing: structured logs, `/health`, `/ready`, per-service usage/log tables. No external monitoring or alerting is evidenced; no live metrics are reported here. Owner: project owner. Last verified: 2026-12-04 (static reading).

| Signal | Candidate measure | Existing source |
|---|---|---|
| Availability | external probe of /health, /ready | endpoints |
| Latency, error rate | per route group | none (add via proxy or app metrics) |
| Auth success | login/OTP outcomes | auth activity tables |
| Database | connections, slow queries, disk | PostgreSQL views |
| Realtime | connections | dashboard connection list |
| Storage | failures, volume | storage usage tables |
| Media | live sessions, ICE failures | media tables and logs |
| Notifications | queue depth, failures | queue and log tables |
| Cost | SMS, AI, storage, payments | usage logs; provider consoles |

Redact tokens, keys, OTPs, passwords, message bodies, personal data and credential query strings from logs, metrics and traces. Note the ingress template disables API access logs, so request-level metrics need another source. Thresholds are set after a measured baseline.
