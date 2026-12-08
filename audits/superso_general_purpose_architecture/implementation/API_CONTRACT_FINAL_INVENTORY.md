# API contract — final inventory (public `/v1`)

Generated from the parity gate ([parity_gate_060.json](evidence/parity_gate_060.json)) at backend `a62c4f7`, `supersosdk` 0.6.0 and `superso_flutter_sdk` 0.6.0. Authorization per route: see [AUTHORIZATION_IMPLEMENTATION_REPORT](AUTHORIZATION_IMPLEMENTATION_REPORT.md) and the backend route files cited.

Totals: 275 backend routes; JS 252; Flutter 252; both 252.

| Service | Routes | in both SDKs | not in SDKs |
|---|---:|---:|---:|
| ai | 1 | 1 | 0 |
| auth | 33 | 31 | 2 |
| database | 25 | 17 | 8 |
| media | 106 | 106 | 0 |
| notifications | 68 | 56 | 12 |
| payment | 10 | 10 | 0 |
| realtime | 4 | 4 | 0 |
| storage | 11 | 11 | 0 |
| stripe | 10 | 9 | 1 |
| users | 7 | 7 | 0 |

## ai

| Method | Path | JS | Flutter | Note | Source |
|---|---|:-:|:-:|---|---|
| POST | `/v1/ai/chat` | ✓ | ✓ |  | backend/internal/modules/ai/sdk/routes/sdk_routes.go:38 |

## auth

| Method | Path | JS | Flutter | Note | Source |
|---|---|:-:|:-:|---|---|
| DELETE | `/v1/auth/account` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:110 |
| GET | `/v1/auth/devices` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:151 |
| DELETE | `/v1/auth/devices/:p/trust` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:153 |
| POST | `/v1/auth/devices/:p/trust` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:152 |
| POST | `/v1/auth/email/change` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:118 |
| POST | `/v1/auth/email/confirm-change` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:119 |
| POST | `/v1/auth/email/forgot-password` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:120 |
| POST | `/v1/auth/email/login` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:115 |
| POST | `/v1/auth/email/register` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:114 |
| POST | `/v1/auth/email/reset-password` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:121 |
| POST | `/v1/auth/email/send-otp` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:122 |
| POST | `/v1/auth/email/send-verification` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:116 |
| POST | `/v1/auth/email/verify` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:117 |
| POST | `/v1/auth/email/verify-otp` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:123 |
| GET | `/v1/auth/facebook` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:141 |
| GET | `/v1/auth/facebook/callback` |  |  | not called | backend/internal/modules/extauth/routes/extauth_routes.go:141 |
| POST | `/v1/auth/facebook/complete` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:138 |
| POST | `/v1/auth/facebook/start` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:137 |
| GET | `/v1/auth/google` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:141 |
| GET | `/v1/auth/google/callback` |  |  | not called | backend/internal/modules/extauth/routes/extauth_routes.go:141 |
| POST | `/v1/auth/google/complete` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:138 |
| POST | `/v1/auth/google/start` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:137 |
| POST | `/v1/auth/login` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:103 |
| POST | `/v1/auth/logout` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:104 |
| GET | `/v1/auth/me` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:108 |
| POST | `/v1/auth/phone/change` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:130 |
| POST | `/v1/auth/phone/confirm-change` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:131 |
| POST | `/v1/auth/phone/login` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:129 |
| POST | `/v1/auth/phone/send-otp` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:127 |
| POST | `/v1/auth/phone/verify-otp` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:128 |
| PATCH | `/v1/auth/profile` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:109 |
| POST | `/v1/auth/refresh` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:105 |
| POST | `/v1/auth/register` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:102 |

## database

| Method | Path | JS | Flutter | Note | Source |
|---|---|:-:|:-:|---|---|
| GET | `/v1/database/:p` |  |  | not called | backend/internal/modules/database/sdk/routes/sdk_routes.go:150 |
| POST | `/v1/database/:p` |  |  | not called | backend/internal/modules/database/sdk/routes/sdk_routes.go:151 |
| DELETE | `/v1/database/:p/:p` |  |  | not called | backend/internal/modules/database/sdk/routes/sdk_routes.go:158 |
| GET | `/v1/database/:p/:p` |  |  | not called | backend/internal/modules/database/sdk/routes/sdk_routes.go:154 |
| PATCH | `/v1/database/:p/:p` |  |  | not called | backend/internal/modules/database/sdk/routes/sdk_routes.go:157 |
| POST | `/v1/database/:p/:p` |  |  | not called | backend/internal/modules/database/sdk/routes/sdk_routes.go:155 |
| PUT | `/v1/database/:p/:p` |  |  | not called | backend/internal/modules/database/sdk/routes/sdk_routes.go:156 |
| POST | `/v1/database/:p/:p/restore` |  |  | not called | backend/internal/modules/database/sdk/routes/sdk_routes.go:161 |
| POST | `/v1/database/batch` | ✓ | ✓ |  | backend/internal/modules/database/sdk/routes/sdk_routes.go:105 |
| POST | `/v1/database/bulk` | ✓ | ✓ |  | backend/internal/modules/database/sdk/routes/sdk_routes.go:107 |
| GET | `/v1/database/collections` | ✓ | ✓ |  | backend/internal/modules/database/sdk/routes/sdk_routes.go:115 |
| POST | `/v1/database/collections` | ✓ | ✓ |  | backend/internal/modules/database/sdk/routes/sdk_routes.go:116 |
| DELETE | `/v1/database/collections/:p` | ✓ | ✓ |  | backend/internal/modules/database/sdk/routes/sdk_routes.go:137 |
| GET | `/v1/database/collections/:p` | ✓ | ✓ |  | backend/internal/modules/database/sdk/routes/sdk_routes.go:135 |
| PATCH | `/v1/database/collections/:p` | ✓ | ✓ |  | backend/internal/modules/database/sdk/routes/sdk_routes.go:136 |
| GET | `/v1/database/collections/:p/documents` | ✓ | ✓ |  | backend/internal/modules/database/sdk/routes/sdk_routes.go:125 |
| POST | `/v1/database/collections/:p/documents` | ✓ | ✓ |  | backend/internal/modules/database/sdk/routes/sdk_routes.go:126 |
| DELETE | `/v1/database/collections/:p/documents/:p` | ✓ | ✓ |  | backend/internal/modules/database/sdk/routes/sdk_routes.go:130 |
| GET | `/v1/database/collections/:p/documents/:p` | ✓ | ✓ |  | backend/internal/modules/database/sdk/routes/sdk_routes.go:127 |
| PATCH | `/v1/database/collections/:p/documents/:p` | ✓ | ✓ |  | backend/internal/modules/database/sdk/routes/sdk_routes.go:129 |
| PUT | `/v1/database/collections/:p/documents/:p` | ✓ | ✓ |  | backend/internal/modules/database/sdk/routes/sdk_routes.go:128 |
| POST | `/v1/database/collections/:p/documents/:p/restore` | ✓ | ✓ |  | backend/internal/modules/database/sdk/routes/sdk_routes.go:131 |
| POST | `/v1/database/count` | ✓ | ✓ |  | backend/internal/modules/database/sdk/routes/sdk_routes.go:101 |
| POST | `/v1/database/exists` | ✓ | ✓ |  | backend/internal/modules/database/sdk/routes/sdk_routes.go:103 |
| POST | `/v1/database/query` | ✓ | ✓ |  | backend/internal/modules/database/sdk/routes/sdk_routes.go:99 |

## media

| Method | Path | JS | Flutter | Note | Source |
|---|---|:-:|:-:|---|---|
| GET | `/v1/media/overview` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:71 |
| GET | `/v1/media/participants` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:80 |
| GET | `/v1/media/participants/:p` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:81 |
| PATCH | `/v1/media/participants/:p/telemetry` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:82 |
| GET | `/v1/media/sessions` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:85 |
| POST | `/v1/media/sessions` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:86 |
| DELETE | `/v1/media/sessions/:p` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:92 |
| GET | `/v1/media/sessions/:p` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:88 |
| PATCH | `/v1/media/sessions/:p` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:89 |
| GET | `/v1/media/sessions/:p/attendance` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:125 |
| GET | `/v1/media/sessions/:p/attendance/events` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:126 |
| GET | `/v1/media/sessions/:p/breakout-rooms` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:114 |
| POST | `/v1/media/sessions/:p/breakout-rooms` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:115 |
| DELETE | `/v1/media/sessions/:p/breakout-rooms/:p` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:121 |
| GET | `/v1/media/sessions/:p/breakout-rooms/:p` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:118 |
| PATCH | `/v1/media/sessions/:p/breakout-rooms/:p` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:119 |
| POST | `/v1/media/sessions/:p/breakout-rooms/:p/close` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:120 |
| POST | `/v1/media/sessions/:p/breakout-rooms/:p/participants/:p/move` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:122 |
| POST | `/v1/media/sessions/:p/breakout-rooms/close-all` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:116 |
| POST | `/v1/media/sessions/:p/breakout-rooms/participants/:p/return` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:117 |
| POST | `/v1/media/sessions/:p/end` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:91 |
| POST | `/v1/media/sessions/:p/join` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:97 |
| GET | `/v1/media/sessions/:p/participants` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:98 |
| GET | `/v1/media/sessions/:p/participants/:p` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:137 |
| POST | `/v1/media/sessions/:p/participants/:p/accept-stage-invite` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:141 |
| POST | `/v1/media/sessions/:p/participants/:p/approve-camera` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/approve-microphone` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/approve-screen` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/approve-stage` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/assign-role` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/ban` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/cancel-request` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:141 |
| POST | `/v1/media/sessions/:p/participants/:p/cancel-stage-request` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:141 |
| POST | `/v1/media/sessions/:p/participants/:p/clear-force-mute` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/decline-stage-invite` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:141 |
| POST | `/v1/media/sessions/:p/participants/:p/demote` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/force-mute` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/hide-video` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/invite-to-stage` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/kick` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/leave` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:138 |
| PATCH | `/v1/media/sessions/:p/participants/:p/media-state` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:139 |
| POST | `/v1/media/sessions/:p/participants/:p/mute` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/pin` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/promote` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/reject-camera` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/reject-microphone` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/reject-screen` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/reject-stage` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/remove-from-stage` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/request-camera` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:141 |
| POST | `/v1/media/sessions/:p/participants/:p/request-microphone` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:141 |
| POST | `/v1/media/sessions/:p/participants/:p/request-screen` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:141 |
| POST | `/v1/media/sessions/:p/participants/:p/request-stage` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:141 |
| POST | `/v1/media/sessions/:p/participants/:p/revoke-camera` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/revoke-microphone` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/revoke-screen` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/show-video` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/spotlight` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/stop-screen-share` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:141 |
| POST | `/v1/media/sessions/:p/participants/:p/unmute` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/unpin` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| POST | `/v1/media/sessions/:p/participants/:p/unspotlight` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:144 |
| GET | `/v1/media/sessions/:p/permission-audit` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:103 |
| GET | `/v1/media/sessions/:p/permission-requests` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:102 |
| GET | `/v1/media/sessions/:p/speaker-queue` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:127 |
| POST | `/v1/media/sessions/:p/speaker-queue` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:128 |
| DELETE | `/v1/media/sessions/:p/speaker-queue/:p` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:133 |
| DELETE | `/v1/media/sessions/:p/speaker-queue/entries/:p` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:131 |
| POST | `/v1/media/sessions/:p/speaker-queue/entries/:p/end` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:130 |
| PATCH | `/v1/media/sessions/:p/speaker-queue/entries/:p/priority` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:132 |
| POST | `/v1/media/sessions/:p/speaker-queue/promote` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:129 |
| GET | `/v1/media/sessions/:p/speakers` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:99 |
| POST | `/v1/media/sessions/:p/start` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:90 |
| GET | `/v1/media/sessions/:p/timeline` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:100 |
| GET | `/v1/media/sessions/:p/tracks` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:101 |
| GET | `/v1/media/sessions/:p/waiting-room/:p` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:108 |
| POST | `/v1/media/sessions/:p/waiting-room/:p/admit` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:109 |
| POST | `/v1/media/sessions/:p/waiting-room/:p/ban` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:111 |
| POST | `/v1/media/sessions/:p/waiting-room/:p/reject` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:110 |
| POST | `/v1/media/sessions/:p/waiting-room/admit-all` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:107 |
| GET | `/v1/media/sessions/:p/waiting-room/queue` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:106 |
| GET | `/v1/media/sessions/by-join-token` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:87 |
| GET | `/v1/media/settings` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:73 |
| PUT | `/v1/media/settings` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:74 |
| GET | `/v1/media/signal` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:27 |
| GET | `/v1/media/usage` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:72 |
| GET | `/v1/media/voice-rooms` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:148 |
| POST | `/v1/media/voice-rooms` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:149 |
| GET | `/v1/media/voice-rooms/:p` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:150 |
| PATCH | `/v1/media/voice-rooms/:p` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:151 |
| POST | `/v1/media/voice-rooms/:p/end` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:153 |
| POST | `/v1/media/voice-rooms/:p/join` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:155 |
| GET | `/v1/media/voice-rooms/:p/participants` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:156 |
| POST | `/v1/media/voice-rooms/:p/participants/:p/accept-hand` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:162 |
| POST | `/v1/media/voice-rooms/:p/participants/:p/add-moderator` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:162 |
| POST | `/v1/media/voice-rooms/:p/participants/:p/demote` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:162 |
| POST | `/v1/media/voice-rooms/:p/participants/:p/lower-hand` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:159 |
| POST | `/v1/media/voice-rooms/:p/participants/:p/mute` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:162 |
| POST | `/v1/media/voice-rooms/:p/participants/:p/promote` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:162 |
| POST | `/v1/media/voice-rooms/:p/participants/:p/raise-hand` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:159 |
| POST | `/v1/media/voice-rooms/:p/participants/:p/reject-hand` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:162 |
| POST | `/v1/media/voice-rooms/:p/participants/:p/remove-moderator` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:162 |
| POST | `/v1/media/voice-rooms/:p/participants/:p/unmute` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:162 |
| POST | `/v1/media/voice-rooms/:p/start` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:152 |
| POST | `/v1/media/voice-rooms/:p/transfer-host` | ✓ | ✓ |  | backend/internal/modules/media/api/routes.go:154 |

## notifications

| Method | Path | JS | Flutter | Note | Source |
|---|---|:-:|:-:|---|---|
| GET | `/v1/notifications/analytics` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:230 |
| POST | `/v1/notifications/broadcast` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:132 |
| GET | `/v1/notifications/channels` |  |  | not called | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:222 |
| GET | `/v1/notifications/channels/:p` |  |  | not called | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:223 |
| GET | `/v1/notifications/devices` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:184 |
| POST | `/v1/notifications/devices` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:183 |
| DELETE | `/v1/notifications/devices/:p` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:186 |
| PATCH | `/v1/notifications/devices/:p` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:185 |
| GET | `/v1/notifications/events` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:208 |
| POST | `/v1/notifications/events` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:209 |
| DELETE | `/v1/notifications/events/:p` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:213 |
| GET | `/v1/notifications/events/:p` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:210 |
| PATCH | `/v1/notifications/events/:p` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:211 |
| PUT | `/v1/notifications/events/:p` |  |  | not called | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:212 |
| GET | `/v1/notifications/events/:p/history` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:218 |
| PATCH | `/v1/notifications/events/:p/status` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:217 |
| GET | `/v1/notifications/events/:p/templates` |  |  | not called | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:214 |
| PATCH | `/v1/notifications/events/:p/templates` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:216 |
| PUT | `/v1/notifications/events/:p/templates` |  |  | not called | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:215 |
| POST | `/v1/notifications/events/:p/test` |  |  | not called | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:219 |
| GET | `/v1/notifications/inbox` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:149 |
| DELETE | `/v1/notifications/inbox/:p` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:161 |
| GET | `/v1/notifications/inbox/:p` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:150 |
| PATCH | `/v1/notifications/inbox/:p/archive` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:156 |
| POST | `/v1/notifications/inbox/:p/click` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:158 |
| DELETE | `/v1/notifications/inbox/:p/permanent` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:160 |
| PATCH | `/v1/notifications/inbox/:p/read` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:152 |
| PATCH | `/v1/notifications/inbox/:p/restore` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:157 |
| PATCH | `/v1/notifications/inbox/:p/star` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:154 |
| PATCH | `/v1/notifications/inbox/:p/unread` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:153 |
| PATCH | `/v1/notifications/inbox/:p/unstar` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:155 |
| GET | `/v1/notifications/inbox/all` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:137 |
| PATCH | `/v1/notifications/inbox/archive-all` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:144 |
| GET | `/v1/notifications/inbox/categories` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:140 |
| GET | `/v1/notifications/inbox/count` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:139 |
| DELETE | `/v1/notifications/inbox/delete-all` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:145 |
| GET | `/v1/notifications/inbox/history` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:141 |
| PATCH | `/v1/notifications/inbox/read-all` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:143 |
| GET | `/v1/notifications/inbox/search` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:142 |
| GET | `/v1/notifications/inbox/users/:p` |  |  | not called | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:147 |
| GET | `/v1/notifications/preferences` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:201 |
| PATCH | `/v1/notifications/preferences` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:202 |
| GET | `/v1/notifications/preferences/all` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:190 |
| GET | `/v1/notifications/preferences/categories` |  |  | not called | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:192 |
| GET | `/v1/notifications/preferences/defaults` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:191 |
| GET | `/v1/notifications/preferences/frequencies` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:195 |
| GET | `/v1/notifications/preferences/languages` |  |  | not called | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:194 |
| POST | `/v1/notifications/preferences/preview` |  |  | not called | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:197 |
| POST | `/v1/notifications/preferences/reset` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:196 |
| GET | `/v1/notifications/preferences/timezones` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:193 |
| GET | `/v1/notifications/preferences/users/:p` |  |  | not called | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:199 |
| GET | `/v1/notifications/providers` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:227 |
| GET | `/v1/notifications/providers/status` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:226 |
| GET | `/v1/notifications/queue` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:178 |
| DELETE | `/v1/notifications/queue/:p` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:180 |
| POST | `/v1/notifications/queue/:p/retry` |  |  | not called | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:179 |
| GET | `/v1/notifications/schedules` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:171 |
| POST | `/v1/notifications/schedules` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:172 |
| DELETE | `/v1/notifications/schedules/:p` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:175 |
| GET | `/v1/notifications/schedules/:p` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:173 |
| PATCH | `/v1/notifications/schedules/:p` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:174 |
| POST | `/v1/notifications/send` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:131 |
| GET | `/v1/notifications/templates` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:164 |
| POST | `/v1/notifications/templates` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:165 |
| DELETE | `/v1/notifications/templates/:p` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:168 |
| GET | `/v1/notifications/templates/:p` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:166 |
| PUT | `/v1/notifications/templates/:p` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:167 |
| POST | `/v1/notifications/trigger` | ✓ | ✓ |  | backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:133 |

## payment

| Method | Path | JS | Flutter | Note | Source |
|---|---|:-:|:-:|---|---|
| POST | `/v1/payment/cancel` | ✓ | ✓ |  | backend/internal/modules/payment/sdk/routes/sdk_payment_routes.go:63 |
| POST | `/v1/payment/commit` | ✓ | ✓ |  | backend/internal/modules/payment/sdk/routes/sdk_payment_routes.go:62 |
| GET | `/v1/payment/gateway` | ✓ | ✓ |  | backend/internal/modules/payment/sdk/routes/sdk_payment_routes.go:55 |
| POST | `/v1/payment/hpp/purchase` | ✓ | ✓ |  | backend/internal/modules/payment/sdk/routes/sdk_payment_routes.go:66 |
| POST | `/v1/payment/preauthorize` | ✓ | ✓ |  | backend/internal/modules/payment/sdk/routes/sdk_payment_routes.go:61 |
| POST | `/v1/payment/purchase` | ✓ | ✓ |  | backend/internal/modules/payment/sdk/routes/sdk_payment_routes.go:58 |
| POST | `/v1/payment/refund` | ✓ | ✓ |  | backend/internal/modules/payment/sdk/routes/sdk_payment_routes.go:60 |
| POST | `/v1/payment/reversal` | ✓ | ✓ |  | backend/internal/modules/payment/sdk/routes/sdk_payment_routes.go:59 |
| GET | `/v1/payment/status` | ✓ | ✓ |  | backend/internal/modules/payment/sdk/routes/sdk_payment_routes.go:70 |
| GET | `/v1/payment/transaction/:p` | ✓ | ✓ |  | backend/internal/modules/payment/sdk/routes/sdk_payment_routes.go:69 |

## realtime

| Method | Path | JS | Flutter | Note | Source |
|---|---|:-:|:-:|---|---|
| GET | `/v1/realtime` | ✓ | ✓ |  | backend/internal/modules/realtime/sdk/routes/sdk_realtime_routes.go:50 |
| POST | `/v1/realtime/broadcast` | ✓ | ✓ |  | backend/internal/modules/realtime/sdk/routes/sdk_realtime_routes.go:55 |
| GET | `/v1/realtime/presence/:p` | ✓ | ✓ |  | backend/internal/modules/realtime/sdk/routes/sdk_realtime_routes.go:56 |
| POST | `/v1/realtime/publish` | ✓ | ✓ |  | backend/internal/modules/realtime/sdk/routes/sdk_realtime_routes.go:54 |

## storage

| Method | Path | JS | Flutter | Note | Source |
|---|---|:-:|:-:|---|---|
| GET | `/v1/storage/buckets` | ✓ | ✓ |  | backend/internal/modules/storage/sdk/routes/sdk_storage_routes.go:54 |
| POST | `/v1/storage/buckets` | ✓ | ✓ |  | backend/internal/modules/storage/sdk/routes/sdk_storage_routes.go:53 |
| DELETE | `/v1/storage/buckets/:p` | ✓ | ✓ |  | backend/internal/modules/storage/sdk/routes/sdk_storage_routes.go:57 |
| GET | `/v1/storage/buckets/:p` | ✓ | ✓ |  | backend/internal/modules/storage/sdk/routes/sdk_storage_routes.go:55 |
| PATCH | `/v1/storage/buckets/:p` | ✓ | ✓ |  | backend/internal/modules/storage/sdk/routes/sdk_storage_routes.go:56 |
| GET | `/v1/storage/buckets/:p/files` | ✓ | ✓ |  | backend/internal/modules/storage/sdk/routes/sdk_storage_routes.go:58 |
| DELETE | `/v1/storage/files/:p` | ✓ | ✓ |  | backend/internal/modules/storage/sdk/routes/sdk_storage_routes.go:63 |
| GET | `/v1/storage/files/:p` | ✓ | ✓ |  | backend/internal/modules/storage/sdk/routes/sdk_storage_routes.go:62 |
| POST | `/v1/storage/files/upload` | ✓ | ✓ |  | backend/internal/modules/storage/sdk/routes/sdk_storage_routes.go:61 |
| POST | `/v1/storage/uploads` | ✓ | ✓ |  | backend/internal/modules/storage/sdk/routes/sdk_storage_routes.go:66 |
| GET | `/v1/storage/uploads/:p` | ✓ | ✓ |  | backend/internal/modules/storage/sdk/routes/sdk_storage_routes.go:67 |

## stripe

| Method | Path | JS | Flutter | Note | Source |
|---|---|:-:|:-:|---|---|
| POST | `/v1/stripe/checkout-sessions` | ✓ | ✓ |  | backend/internal/modules/stripe/sdk/routes/sdk_routes.go:68 |
| POST | `/v1/stripe/customers` | ✓ | ✓ |  | backend/internal/modules/stripe/sdk/routes/sdk_routes.go:61 |
| GET | `/v1/stripe/customers/:p` | ✓ | ✓ |  | backend/internal/modules/stripe/sdk/routes/sdk_routes.go:62 |
| POST | `/v1/stripe/payment-intents` | ✓ | ✓ |  | backend/internal/modules/stripe/sdk/routes/sdk_routes.go:55 |
| GET | `/v1/stripe/payment-intents/:p` | ✓ | ✓ |  | backend/internal/modules/stripe/sdk/routes/sdk_routes.go:56 |
| POST | `/v1/stripe/payment-intents/:p/cancel` | ✓ | ✓ |  | backend/internal/modules/stripe/sdk/routes/sdk_routes.go:58 |
| POST | `/v1/stripe/payment-intents/:p/capture` | ✓ | ✓ |  | backend/internal/modules/stripe/sdk/routes/sdk_routes.go:57 |
| POST | `/v1/stripe/refund` | ✓ | ✓ |  | backend/internal/modules/stripe/sdk/routes/sdk_routes.go:71 |
| POST | `/v1/stripe/setup-intents` | ✓ | ✓ |  | backend/internal/modules/stripe/sdk/routes/sdk_routes.go:65 |
| POST | `/v1/stripe/webhook/:p` |  |  | not called | backend/internal/modules/stripe/sdk/routes/sdk_routes.go:50 |

## users

| Method | Path | JS | Flutter | Note | Source |
|---|---|:-:|:-:|---|---|
| GET | `/v1/users` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:166 |
| POST | `/v1/users` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:167 |
| DELETE | `/v1/users/:p` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:172 |
| GET | `/v1/users/:p` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:170 |
| PATCH | `/v1/users/:p` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:171 |
| POST | `/v1/users/disable` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:168 |
| POST | `/v1/users/enable` | ✓ | ✓ |  | backend/internal/modules/extauth/routes/extauth_routes.go:169 |
