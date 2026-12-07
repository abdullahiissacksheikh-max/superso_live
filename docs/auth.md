# SuperAuth — Authentication API Reference

> **Version:** 1.0  
> **Base URL (Development):** `http://localhost:8080/v1`  
> **Base URL (Production):** `https://api.superso.live/v1`

SuperAuth is a production-grade Authentication-as-a-Service platform. External applications authenticate with an **API Key** and call standard REST endpoints to register users, log them in, issue JWTs, send OTPs, manage sessions, and trigger email/SMS notifications — without building any auth infrastructure themselves.

---

## Table of Contents

1. [Architecture](#1-architecture)
2. [API Base URL](#2-api-base-url)
3. [Environment Variables](#3-environment-variables)
4. [API Keys](#4-api-keys)
5. [Authentication APIs](#5-authentication-apis)
6. [Email Authentication](#6-email-authentication)
7. [Google OAuth](#7-google-oauth)
8. [Facebook OAuth](#8-facebook-oauth)
9. [Phone Authentication](#9-phone-authentication)
10. [User APIs](#10-user-apis)
11. [Templates](#11-templates)
12. [Integrations](#12-integrations)
13. [Error Codes](#13-error-codes)
14. [Authentication Flows](#14-authentication-flows)
15. [cURL Quick Reference](#15-curl-quick-reference)
16. [External App Integration](#16-external-app-integration)
17. [Best Practices](#17-best-practices)

---

## 1. Architecture

SuperAuth sits between your application and your users. Your app never stores passwords, never manages sessions directly, and never talks to email or SMS providers — SuperAuth handles all of it.

```
External Application
        │
        │  x-api-key: superso_dev_xxxx
        ▼
  ┌─────────────┐
  │  API Key    │  Validates key, checks permissions, identifies project
  │  Middleware │
  └──────┬──────┘
         │
         ▼
  ┌─────────────┐
  │  Auth API   │  Business logic — register, login, OTP, password reset
  └──────┬──────┘
         │
         ▼
  ┌─────────────┐
  │  Database   │  PostgreSQL — users, sessions, OTPs, API keys
  └──────┬──────┘
         │
         ├─────────────────────────────────┐
         ▼                                 ▼
  ┌─────────────┐                  ┌──────────────┐
  │  JWT Issue  │                  │Template Engine│  Renders email/SMS body
  └──────┬──────┘                  └──────┬───────┘
         │                                │
         ▼                                ▼
  ┌─────────────┐                  ┌──────────────────┐
  │  Access +   │                  │ Integration Engine│  Routes to provider
  │  Refresh    │                  └──────┬───────────┘
  │  Tokens     │                         │
  └─────────────┘               ┌─────────┴──────────┐
                                 │                    │
                           ┌─────▼──────┐     ┌──────▼─────┐
                           │   Resend   │     │Africa'sTalk│
                           │  (Email)   │     │ Hormuud SMS│
                           └────────────┘     └────────────┘
```

### What SuperAuth Manages

| Concern | Managed By SuperAuth |
|---|---|
| Password hashing (bcrypt) | ✅ |
| JWT access tokens (per-project expiry: 5–43200 min, default 60, or Unlimited — see [Access Token Expiry](#access-token-expiry)) | ✅ |
| Refresh token rotation (per-project lifetime: 1–365 days, default 30) | ✅ |
| OTP generation and bcrypt storage | ✅ |
| Session management | ✅ |
| Email / SMS dispatch | ✅ |
| Provider credentials (Resend, Africa's Talking) | ✅ |
| Rate limiting | ✅ |

### What Your Application Manages

| Concern | Managed By Your App |
|---|---|
| Storing the access token in memory | ✅ |
| Sending `x-api-key` on every request | ✅ |
| Sending `Authorization: Bearer` when acting on behalf of a user | ✅ |
| Refreshing the access token before it expires | ✅ |
| Deciding which email/SMS options to enable per request | ✅ |

---

## 2. API Base URL

### Development

```
http://localhost:8080/v1
```

Used while developing locally. No TLS required. Mirrors production exactly.

### Production

```
https://api.superso.live/v1
```

For self-hosted deployments, substitute your configured API origin. TLS is mandatory in production. The path structure and all endpoints are identical across environments.

### URL Anatomy

```
https://api.superso.live  /v1    /auth/email/register
└── host + port ───┘  └─ version ─┘  └─── resource ───┘
```

All endpoints are versioned under `/v1`. Future breaking changes will be introduced under `/v2` while `/v1` remains active.

---

## 3. Environment Variables

Every external application connects to SuperAuth using two environment variables: the **base URL** and an **API Key**. All other configuration lives in the SuperAuth dashboard.

### Flutter / Dart

```env
# .env (using flutter_dotenv package)
API_BASE_URL=https://api.superso.live/v1
API_KEY=superso_dev_xxxxxxxxxxxxxxxxx
```

```dart
// lib/config/env.dart
import 'package:flutter_dotenv/flutter_dotenv.dart';

class Env {
  static String get baseUrl => dotenv.env['API_BASE_URL'] ?? '';
  static String get apiKey  => dotenv.env['API_KEY'] ?? '';
}

// Usage in HTTP client
final response = await http.post(
  Uri.parse('${Env.baseUrl}/auth/email/login'),
  headers: {
    'Content-Type': 'application/json',
    'x-api-key': Env.apiKey,
  },
  body: jsonEncode({'email': email, 'password': password}),
);
```

### React / Vite

```env
# .env
VITE_API_URL=https://api.superso.live/v1
VITE_API_KEY=superso_dev_xxxxxxxxxxxxx
```

```ts
// src/config/env.ts
export const env = {
  apiUrl: import.meta.env.VITE_API_URL,
  apiKey: import.meta.env.VITE_API_KEY,
};

// Usage in API service
const response = await fetch(`${env.apiUrl}/auth/email/login`, {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    'x-api-key': env.apiKey,
  },
  body: JSON.stringify({ email, password }),
});
```

### Node.js

```env
# .env
API_URL=https://api.superso.live/v1
API_KEY=superso_dev_xxxxxxxxxxxxx
```

```js
// config/env.js
require('dotenv').config();

module.exports = {
  apiUrl: process.env.API_URL,
  apiKey: process.env.API_KEY,
};

// Usage
const { apiUrl, apiKey } = require('./config/env');

const response = await fetch(`${apiUrl}/auth/email/login`, {
  method: 'POST',
  headers: { 'Content-Type': 'application/json', 'x-api-key': apiKey },
  body: JSON.stringify({ email, password }),
});
```

### Laravel / PHP

```env
# .env
SUPERAUTH_URL=https://api.superso.live/v1
SUPERAUTH_KEY=superso_dev_xxxxxxxxxxxxx
```

```php
// config/superauth.php
return [
    'url' => env('SUPERAUTH_URL'),
    'key' => env('SUPERAUTH_KEY'),
];

// Usage
$response = Http::withHeaders([
    'x-api-key' => config('superauth.key'),
])->post(config('superauth.url') . '/auth/email/login', [
    'email'    => $request->email,
    'password' => $request->password,
]);
```

### Variable Reference

| Variable | Description |
|---|---|
| `API_BASE_URL` / `VITE_API_URL` / `API_URL` / `SUPERAUTH_URL` | The SuperAuth server base URL including the `/v1` prefix |
| `API_KEY` / `VITE_API_KEY` / `SUPERAUTH_KEY` | Your project's API Key — always sent as the `x-api-key` request header |

> **Never** commit API Keys to source control. Add `.env` to `.gitignore`. Use your deployment platform's secret manager (Vercel Environment Variables, Railway secrets, AWS Secrets Manager) in production.

---

## 4. API Keys

Every request to SuperAuth must carry a valid API Key. The key identifies which project the request belongs to and what operations are permitted.

### Key Format

```
superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c
└─ prefix ─┘└──────────── 32 hex characters ──────────────┘
```

- `superso_dev_` prefix → development / test key  
- `superso_live_` prefix → production / live key  

### Creating API Keys

API Keys are created inside the SuperAuth dashboard under **Project → API Keys**:

1. Open your project
2. Navigate to **API Keys**
3. Click **Create Key**
4. Select permissions (**read**, **write**, **delete**)
5. Set an optional expiry date
6. Copy the key immediately — it is shown only once

### Permissions

SuperAuth implements a **hierarchical permission model**:

| Permission | Grants Access To |
|---|---|
| `read` | `GET` endpoints: fetch user data, verify session, list users |
| `write` | `read` + all write operations: register, login, logout, OTP, profile update |
| `delete` | `write` + delete operations: delete account, delete user |

A `write` key automatically has `read` permission. A `delete` key automatically has `write` and `read` permission. You never need to stack multiple permissions.

**Recommended assignment:**

| Key Type | Permissions | Use Case |
|---|---|---|
| Server-to-server key | `delete` | Backend admin operations, user management |
| Mobile app key | `write` | Registration, login, OTP, profile update |
| Read-only key | `read` | Dashboards, analytics, session verification |

### Development vs. Production Keys

| Property | Development Key | Production Key |
|---|---|---|
| Prefix | `superso_dev_` | `superso_live_` |
| Logs verbose errors | ✅ | ❌ |
| Rate limits | Relaxed | Enforced |
| HTTPS required | ❌ | ✅ |
| Project isolation | Separate project | Separate project |

### Project Isolation

Each SuperAuth project has its own:
- API Keys
- User database
- Templates
- Integrations
- Rate limit counters

A key from Project A **cannot** access resources in Project B. JWTs issued under Project A are cryptographically bound to Project A's signing key and will be rejected if presented to Project B.

### Sending the API Key

**Option A — `x-api-key` header (recommended)**

```http
POST https://api.superso.live/v1/auth/email/login
Content-Type: application/json
x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c

{"email": "user@example.com", "password": "secret"}
```

**Option B — `Authorization: Bearer` header**

```http
POST https://api.superso.live/v1/auth/email/login
Content-Type: application/json
Authorization: Bearer superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c

{"email": "user@example.com", "password": "secret"}
```

> The `Authorization: Bearer` header serves double duty. When a **user JWT** is present on user-authenticated endpoints, SuperAuth reads the JWT from `Authorization` and the API Key from `x-api-key`. For unauthenticated endpoints, either header may carry the API Key.

### Security Best Practices

- **Never expose keys in frontend source code** that is shipped to users. Bundle them via server-side rendering or a proxy if needed.
- **Rotate keys** immediately if they are leaked. The old key is invalidated the moment rotation is complete.
- **Use expiry dates** for keys given to CI/CD pipelines or third-party services.
- **Use the minimum required permission**. A registration endpoint only needs `write`, not `delete`.
- **Separate keys per environment**. Never use a production `superso_live_` key in local development.

---

## 5. Authentication APIs

These are the primary endpoints used for every auth flow regardless of provider.

### Standard Response Envelope

Every SuperAuth endpoint returns the same JSON structure:

```json
{
  "success": true,
  "message": "Operation description",
  "data": { },
  "meta": {
    "welcomeEmailSent": false,
    "verificationEmailSent": true,
    "loginAlertEmailSent": false,
    "welcomeSmsSent": false,
    "verificationSmsSent": false,
    "loginAlertSmsSent": false,
    "passwordResetEmailSent": false,
    "passwordResetSmsSent": false,
    "otpSent": false,
    "otpChannel": ""
  }
}
```

| Field | Type | Description |
|---|---|---|
| `success` | `boolean` | `true` on success, `false` on any error |
| `message` | `string` | Human-readable description |
| `data` | `object \| null` | The primary response payload |
| `meta` | `object` | Reports which notifications were dispatched |

Error responses follow the same shape:

```json
{
  "success": false,
  "message": "invalid email or password"
}
```

---

### 5.1 Register

Creates a new user account. Delegates to email registration by default.

**`POST /auth/register`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (write permission) |

**Request Body**

```json
{
  "email": "alice@example.com",
  "password": "Str0ng!Password",
  "name": "Alice Johnson",
  "options": {
    "sendWelcomeEmail": true,
    "sendVerificationEmail": true,
    "sendWelcomeSMS": false
  }
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `email` | string | ✅ | User's email address |
| `password` | string | ✅ | Minimum 8 characters |
| `name` | string | ❌ | User's display name |
| `options` | object | ❌ | Controls which notifications are dispatched |

**Success Response `201`**

```json
{
  "success": true,
  "message": "Registration successful",
  "data": {
    "user": {
      "id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
      "public_id": "usr_9xKpL2mN",
      "project_id": "018e8f2a-0000-7000-8000-000000000001",
      "email": "alice@example.com",
      "phone": null,
      "full_name": "Alice Johnson",
      "username": null,
      "avatar_url": null,
      "provider": "email",
      "verified": false,
      "phone_verified": false,
      "disabled": false,
      "created_at": "2024-06-15T10:30:00Z",
      "updated_at": "2024-06-15T10:30:00Z"
    },
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "7f3a1b8e2c9d4f6a0e5b3c8d1f2a4e7b...",
    "token_type": "Bearer",
    "expires_in": 900
  },
  "meta": {
    "welcomeEmailSent": true,
    "verificationEmailSent": true
  }
}
```

**Error Responses**

| Status | Message | Cause |
|---|---|---|
| `400` | `email and password are required` | Missing required fields |
| `401` | `missing API key` | No `x-api-key` header |
| `401` | `invalid or expired API key` | Bad key |
| `403` | `API key does not have the required permission` | Key lacks `write` |
| `409` | `an account with this email already exists` | Duplicate email |
| `500` | `an internal error occurred` | Server error |

**cURL**

```bash
curl -X POST https://api.superso.live/v1/auth/register \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{
    "email": "alice@example.com",
    "password": "Str0ng!Password",
    "name": "Alice Johnson",
    "options": {
      "sendWelcomeEmail": true,
      "sendVerificationEmail": true
    }
  }'
```

---

### 5.2 Login

Authenticates a user with email and password. Returns access and refresh tokens.

**`POST /auth/login`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (write permission) |

**Request Body**

```json
{
  "email": "alice@example.com",
  "password": "Str0ng!Password",
  "options": {
    "sendLoginAlertEmail": true,
    "sendLoginAlertSMS": false
  }
}
```

**Success Response `200`**

```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": {
      "id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
      "email": "alice@example.com",
      "full_name": "Alice Johnson",
      "provider": "email",
      "verified": true,
      "disabled": false,
      "last_login_at": "2024-06-15T10:30:00Z"
    },
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "7f3a1b8e2c9d4f6a0e5b3c8d1f2a4e7b...",
    "token_type": "Bearer",
    "expires_in": 900
  },
  "meta": {
    "loginAlertEmailSent": true
  }
}
```

**Error Responses**

| Status | Message | Cause |
|---|---|---|
| `400` | `email and password are required` | Missing fields |
| `401` | `invalid email or password` | Wrong credentials |
| `403` | `this account has been disabled` | Account suspended |

**cURL**

```bash
curl -X POST https://api.superso.live/v1/auth/login \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{
    "email": "alice@example.com",
    "password": "Str0ng!Password",
    "options": { "sendLoginAlertEmail": true }
  }'
```

---

### 5.3 Logout

Revokes the user's current refresh token session. The access token remains valid until its 15-minute TTL expires — store nothing after logout.

**`POST /auth/logout`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (write permission) |

**Request Body**

```json
{
  "refresh_token": "7f3a1b8e2c9d4f6a0e5b3c8d1f2a4e7b..."
}
```

**Success Response `200`**

```json
{
  "success": true,
  "message": "Logged out successfully",
  "data": null
}
```

**cURL**

```bash
curl -X POST https://api.superso.live/v1/auth/logout \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{"refresh_token": "7f3a1b8e2c9d4f6a0e5b3c8d1f2a4e7b..."}'
```

---

### 5.4 Refresh Token

Issues a new access token and rotates the refresh token. The old refresh token is invalidated immediately.

**`POST /auth/refresh`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (read permission) |

**Request Body**

```json
{
  "refresh_token": "7f3a1b8e2c9d4f6a0e5b3c8d1f2a4e7b..."
}
```

**Success Response `200`**

```json
{
  "success": true,
  "message": "Token refreshed",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6...",
    "token_type": "Bearer",
    "expires_in": 900
  }
}
```

**Error Responses**

| Status | Message | Cause |
|---|---|---|
| `401` | `session not found or expired` | Token not found |
| `401` | `refresh token has expired` | 30-day TTL exceeded |

**cURL**

```bash
curl -X POST https://api.superso.live/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{"refresh_token": "7f3a1b8e2c9d4f6a0e5b3c8d1f2a4e7b..."}'
```

---

### 5.5 Current User

Returns the authenticated user's profile. Requires both the API Key and a valid access token.

**`GET /auth/me`**

| Header | Value |
|---|---|
| `x-api-key` | `superso_dev_...` (read permission) |
| `Authorization` | `Bearer <access_token>` |

**Success Response `200`**

```json
{
  "success": true,
  "message": "User retrieved",
  "data": {
    "id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
    "public_id": "usr_9xKpL2mN",
    "project_id": "018e8f2a-0000-7000-8000-000000000001",
    "email": "alice@example.com",
    "phone": null,
    "full_name": "Alice Johnson",
    "username": "alice",
    "avatar_url": "https://cdn.example.com/avatars/alice.jpg",
    "country": "SO",
    "timezone": "Africa/Mogadishu",
    "provider": "email",
    "verified": true,
    "phone_verified": false,
    "disabled": false,
    "last_login_at": "2024-06-15T10:30:00Z",
    "created_at": "2024-06-01T08:00:00Z",
    "updated_at": "2024-06-15T10:30:00Z"
  }
}
```

**cURL**

```bash
curl -X GET https://api.superso.live/v1/auth/me \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

### 5.6 Update Profile

Patches the authenticated user's profile. Only fields included in the request body are updated. Omitted fields remain unchanged.

**`PATCH /auth/profile`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (write permission) |
| `Authorization` | `Bearer <access_token>` |

**Request Body**

```json
{
  "full_name": "Alice M. Johnson",
  "username": "alice_j",
  "avatar_url": "https://cdn.example.com/avatars/new.jpg",
  "country": "SO",
  "timezone": "Africa/Mogadishu"
}
```

All fields are optional. Include only what you want to change.

**Success Response `200`**

```json
{
  "success": true,
  "message": "Profile updated",
  "data": {
    "id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
    "full_name": "Alice M. Johnson",
    "username": "alice_j",
    "avatar_url": "https://cdn.example.com/avatars/new.jpg",
    "country": "SO",
    "timezone": "Africa/Mogadishu",
    "updated_at": "2024-06-15T11:00:00Z"
  }
}
```

**cURL**

```bash
curl -X PATCH https://api.superso.live/v1/auth/profile \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -d '{"full_name": "Alice M. Johnson", "username": "alice_j"}'
```

---

### 5.7 Delete Account

Permanently soft-deletes the authenticated user's account and revokes all active sessions. This action is irreversible.

**`DELETE /auth/account`**

| Header | Value |
|---|---|
| `x-api-key` | `superso_dev_...` (delete permission) |
| `Authorization` | `Bearer <access_token>` |

**Success Response `200`**

```json
{
  "success": true,
  "message": "Account deleted",
  "data": null
}
```

**cURL**

```bash
curl -X DELETE https://api.superso.live/v1/auth/account \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

## 6. Email Authentication

These endpoints provide granular control over the full email-based authentication lifecycle.

---

### 6.1 Email Register

**`POST /auth/email/register`**

Identical to [`POST /auth/register`](#51-register) — use whichever URL is more explicit in your codebase.

---

### 6.2 Email Login

**`POST /auth/email/login`**

Identical to [`POST /auth/login`](#52-login).

---

### 6.3 Send Verification Email

Sends an OTP code to the user's email address so they can prove ownership of the address.

**`POST /auth/email/send-verification`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (write) |

**Request Body**

```json
{
  "email": "alice@example.com"
}
```

**Success Response `200`**

```json
{
  "success": true,
  "message": "Verification code sent",
  "data": null
}
```

> Requires the **Email Verification** template to be enabled in the dashboard and a working email integration. If either is missing, this call returns an error.

**Error Responses**

| Status | Message | Cause |
|---|---|---|
| `404` | `account not found` | No user with that email |
| `503` | `no active SMS/email integration configured` | Missing integration |

**cURL**

```bash
curl -X POST https://api.superso.live/v1/auth/email/send-verification \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{"email": "alice@example.com"}'
```

---

### 6.4 Verify Email

Validates the OTP code that was sent to the user's email. Marks the email as verified in the database.

**`POST /auth/email/verify`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (write) |

**Request Body**

```json
{
  "email": "alice@example.com",
  "code": "847291"
}
```

**Success Response `200`**

```json
{
  "success": true,
  "message": "Email verified",
  "data": null
}
```

**Error Responses**

| Status | Message | Cause |
|---|---|---|
| `422` | `OTP not found or already used` | Expired or consumed OTP |
| `401` | `OTP code is invalid` | Wrong code |
| `422` | `OTP has expired` | 10-minute TTL exceeded |
| `422` | `too many incorrect attempts — request a new code` | 5 attempts reached |

**cURL**

```bash
curl -X POST https://api.superso.live/v1/auth/email/verify \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{"email": "alice@example.com", "code": "847291"}'
```

---

### 6.5 Forgot Password

Sends a password reset OTP to the user's email. Always returns success even if the email is not registered — this prevents user enumeration attacks.

**`POST /auth/email/forgot-password`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (write) |

**Request Body**

```json
{
  "email": "alice@example.com",
  "options": {
    "sendPasswordResetEmail": true,
    "sendPasswordResetSMS": false
  }
}
```

**Success Response `200`**

```json
{
  "success": true,
  "message": "If that email is registered, a reset code has been sent",
  "data": null,
  "meta": {
    "passwordResetEmailSent": true
  }
}
```

> Always returns `200` regardless of whether the email exists. This is intentional to prevent revealing which email addresses are registered.

**cURL**

```bash
curl -X POST https://api.superso.live/v1/auth/email/forgot-password \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{"email": "alice@example.com", "options": {"sendPasswordResetEmail": true}}'
```

---

### 6.6 Reset Password

Validates the reset OTP and sets the new password. Revokes all active sessions after the password is changed.

**`POST /auth/email/reset-password`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (write) |

**Request Body**

```json
{
  "email": "alice@example.com",
  "code": "384720",
  "new_password": "NewStr0ng!Password"
}
```

**Success Response `200`**

```json
{
  "success": true,
  "message": "Password reset successfully",
  "data": null
}
```

**Error Responses**

| Status | Message | Cause |
|---|---|---|
| `422` | `OTP not found or already used` | Wrong or expired code |
| `401` | `OTP code is invalid` | Incorrect code |

**cURL**

```bash
curl -X POST https://api.superso.live/v1/auth/email/reset-password \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{
    "email": "alice@example.com",
    "code": "384720",
    "new_password": "NewStr0ng!Password"
  }'
```

---

### 6.7 Change Email

Initiates an email address change. Sends a verification OTP to the **new** email address. Requires the user to confirm their current password.

**`POST /auth/email/change`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (write) |
| `Authorization` | `Bearer <access_token>` |

**Request Body**

```json
{
  "new_email": "alice.new@example.com",
  "password": "Str0ng!Password"
}
```

**Success Response `200`**

```json
{
  "success": true,
  "message": "Verification code sent to new email",
  "data": null
}
```

**cURL**

```bash
curl -X POST https://api.superso.live/v1/auth/email/change \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -d '{"new_email": "alice.new@example.com", "password": "Str0ng!Password"}'
```

---

### 6.8 Confirm Email Change

Completes the email address change by validating the OTP sent to the new email.

**`POST /auth/email/confirm-change`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (write) |
| `Authorization` | `Bearer <access_token>` |

**Request Body**

```json
{
  "new_email": "alice.new@example.com",
  "code": "192837"
}
```

**Success Response `200`**

```json
{
  "success": true,
  "message": "Email changed successfully",
  "data": null
}
```

**cURL**

```bash
curl -X POST https://api.superso.live/v1/auth/email/confirm-change \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -d '{"new_email": "alice.new@example.com", "code": "192837"}'
```

---

### 6.9 Send Email OTP

Sends a generic OTP to an email address for any purpose (custom verification flows, MFA, etc.).

**`POST /auth/email/send-otp`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (write) |

**Request Body**

```json
{
  "email": "alice@example.com",
  "purpose": "mfa_verification"
}
```

| Field | Values | Description |
|---|---|---|
| `purpose` | Any string | Used to namespace OTPs — prevent reuse across flows |

**Success Response `200`**

```json
{
  "success": true,
  "message": "OTP sent",
  "data": null
}
```

**cURL**

```bash
curl -X POST https://api.superso.live/v1/auth/email/send-otp \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{"email": "alice@example.com", "purpose": "mfa_verification"}'
```

---

### 6.10 Verify Email OTP

Validates a generic OTP for the given email and purpose.

**`POST /auth/email/verify-otp`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (write) |

**Request Body**

```json
{
  "email": "alice@example.com",
  "code": "482910",
  "purpose": "mfa_verification"
}
```

**Success Response `200`**

```json
{
  "success": true,
  "message": "OTP verified",
  "data": null
}
```

**cURL**

```bash
curl -X POST https://api.superso.live/v1/auth/email/verify-otp \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{"email": "alice@example.com", "code": "482910", "purpose": "mfa_verification"}'
```

---

## 7. Google OAuth

> The Google login and callback routes are registered, but their current handlers return HTTP 501 (Not Implemented). The flow below describes the intended integration.

Google OAuth allows users to sign in with their Google account without a password.

### Flow Overview

```
User clicks "Sign in with Google"
        │
        ▼
Your App redirects to:
  GET https://api.superso.live/v1/auth/google
  (with x-api-key header or API key as query param)
        │
        ▼
SuperAuth redirects to Google's OAuth consent screen
        │
        ▼
User grants permission on Google
        │
        ▼
Google redirects to:
  GET https://api.superso.live/v1/auth/google/callback?code=...&state=...
        │
        ▼
SuperAuth exchanges code for Google profile
Creates or finds user in database
Issues access + refresh tokens
        │
        ▼
SuperAuth redirects to your app:
  https://yourapp.com/auth/callback?access_token=...&refresh_token=...
        │
        ▼
Your app stores tokens and authenticates the user
```

---

### 7.1 Google Login Initiation

**`GET /auth/google`**

Redirects the browser to Google's OAuth consent page.

| Header / Param | Value |
|---|---|
| `x-api-key` | `superso_dev_...` (read permission) |

**Usage**

For web apps, redirect the browser directly to this URL:

```
https://api.superso.live/v1/auth/google
```

The API Key must be sent as a header (not possible from a plain `<a>` tag) or you must proxy this request through your own backend.

**Recommended pattern** — proxy through your backend:

```
Your frontend → Your backend → GET /auth/google (with x-api-key header)
```

**Success**: Redirect to Google's consent screen (HTTP 302).

---

### 7.2 Google OAuth Callback

**`GET /auth/google/callback`**

Google redirects to this endpoint after the user grants permission. SuperAuth handles the token exchange automatically. Do not call this endpoint manually.

```
GET /auth/google/callback?code=4/0AX4XfWjV...&state=abc123
```

**On Success**: SuperAuth redirects to your configured redirect URL with tokens:

```
https://yourapp.com/auth/callback
  ?access_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
  &refresh_token=7f3a1b8e2c9d4f6a0e5b3c8d1f2a4e7b...
  &expires_in=900
```

**On Error**: Redirect with error parameter:

```
https://yourapp.com/auth/callback?error=access_denied
```

### Google OAuth Prerequisites

The Google OAuth integration must be configured in the SuperAuth dashboard:

1. Create a Google Cloud OAuth 2.0 Client ID
2. Add `https://api.superso.live/v1/auth/google/callback` to **Authorized redirect URIs**
3. Enter the **Client ID** and **Client Secret** in SuperAuth dashboard under **Integrations → Google OAuth**
4. Configure your app's redirect URL in the dashboard

---

## 8. Facebook OAuth

> The Facebook login and callback routes are registered, but their current handlers return HTTP 501 (Not Implemented). The flow below describes the intended integration.

Facebook OAuth allows users to sign in with their Facebook account.

### Flow Overview

```
User clicks "Continue with Facebook"
        │
        ▼
Your App → GET https://api.superso.live/v1/auth/facebook
        │
        ▼
SuperAuth → Facebook Login Dialog
        │
        ▼
User grants permission
        │
        ▼
Facebook → GET /auth/facebook/callback?code=...
        │
        ▼
SuperAuth exchanges code, creates/finds user, issues tokens
        │
        ▼
SuperAuth → https://yourapp.com/auth/callback?access_token=...
```

### 8.1 Facebook Login Initiation

**`GET /auth/facebook`**

| Header | Value |
|---|---|
| `x-api-key` | `superso_dev_...` (read) |

Redirects to Facebook's login dialog (HTTP 302).

### 8.2 Facebook OAuth Callback

**`GET /auth/facebook/callback`**

Handled automatically by SuperAuth. Exchanges the authorization code for a Facebook access token, fetches the user profile, creates or updates the user, and redirects to your app with tokens.

**Success redirect:**

```
https://yourapp.com/auth/callback?access_token=...&refresh_token=...&expires_in=900
```

### Facebook OAuth Prerequisites

1. Create a Facebook App at [developers.facebook.com](https://developers.facebook.com)
2. Add `https://api.superso.live/v1/auth/facebook/callback` as a valid OAuth redirect URI
3. Enter **App ID** and **App Secret** in SuperAuth dashboard under **Integrations → Facebook OAuth**

---

## 9. Phone Authentication

Phone authentication is fully passwordless. Users authenticate by receiving an OTP via SMS and submitting it. No password is ever required or stored.

### OTP Lifecycle

```
1. GENERATE
   App calls POST /auth/phone/send-otp
   SuperAuth generates a 6-digit cryptographically random code
        │
        ▼
2. STORE (bcrypt hash only)
   SuperAuth stores bcrypt(code) in the database
   The plaintext code is NEVER persisted
        │
        ▼
3. DISPATCH
   SuperAuth sends plaintext code to user via SMS
   (via configured SMS integration)
        │
        ▼
4. VERIFY
   User submits code to POST /auth/phone/login (or verify-otp)
   SuperAuth runs bcrypt.Compare(submitted, stored_hash)
   Max 5 attempts — locked after that
        │
        ▼
5. CONSUME
   On success, used_at is stamped — OTP cannot be reused
   On failure, attempts counter incremented
        │
        ▼
6. EXPIRY
   OTPs expire after 10 minutes regardless of use
   Expired OTPs are automatically cleaned up
        │
        ▼
7. LOGIN SUCCESS
   User record created (first time) or found (returning user)
   Access + refresh tokens issued
   Session stored
```

---

### 9.1 Phone Send OTP

Sends a 6-digit OTP to the specified phone number.

**`POST /auth/phone/send-otp`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (write) |

**Request Body**

```json
{
  "phone": "+252612345678",
  "purpose": "phone_login"
}
```

| Field | Description |
|---|---|
| `phone` | E.164 format: `+` country code + number |
| `purpose` | `phone_login`, `verify_phone`, or any custom string |

**Success Response `200`**

```json
{
  "success": true,
  "message": "OTP sent",
  "data": null
}
```

**cURL**

```bash
curl -X POST https://api.superso.live/v1/auth/phone/send-otp \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{"phone": "+252612345678", "purpose": "phone_login"}'
```

---

### 9.2 Phone Verify OTP

Validates an OTP for a given phone number and purpose without logging the user in. Used for phone number verification flows.

**`POST /auth/phone/verify-otp`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (write) |

**Request Body**

```json
{
  "phone": "+252612345678",
  "code": "847291",
  "purpose": "verify_phone"
}
```

**Success Response `200`**

```json
{
  "success": true,
  "message": "OTP verified",
  "data": null
}
```

**cURL**

```bash
curl -X POST https://api.superso.live/v1/auth/phone/verify-otp \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{"phone": "+252612345678", "code": "847291", "purpose": "verify_phone"}'
```

---

### 9.3 Phone Login

Authenticates the user with their phone number and OTP. If no account exists for the phone number, one is created automatically (passwordless auto-registration).

**`POST /auth/phone/login`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (write) |

**Request Body**

```json
{
  "phone": "+252612345678",
  "code": "847291",
  "options": {
    "sendLoginAlertSMS": true
  }
}
```

**Success Response `200`**

```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": {
      "id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
      "phone": "+252612345678",
      "provider": "phone",
      "phone_verified": true
    },
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "7f3a1b8e2c9d4f6a0e5b3c8d1f2a4e7b...",
    "token_type": "Bearer",
    "expires_in": 900
  }
}
```

**Two-step phone login flow:**

```
Step 1: POST /auth/phone/send-otp   → User receives SMS with code
Step 2: POST /auth/phone/login      → User submits code → receives tokens
```

**cURL**

```bash
# Step 1 — send OTP
curl -X POST https://api.superso.live/v1/auth/phone/send-otp \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{"phone": "+252612345678", "purpose": "phone_login"}'

# Step 2 — login with code
curl -X POST https://api.superso.live/v1/auth/phone/login \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{"phone": "+252612345678", "code": "847291"}'
```

---

### 9.4 Change Phone

Initiates a phone number change. Sends an OTP to the **new** phone number. Requires the current password for security (if the account has a password).

**`POST /auth/phone/change`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (write) |
| `Authorization` | `Bearer <access_token>` |

**Request Body**

```json
{
  "new_phone": "+252611111111",
  "password": "Str0ng!Password"
}
```

**Success Response `200`**

```json
{
  "success": true,
  "message": "Verification code sent to new phone",
  "data": null
}
```

**cURL**

```bash
curl -X POST https://api.superso.live/v1/auth/phone/change \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -d '{"new_phone": "+252611111111", "password": "Str0ng!Password"}'
```

---

### 9.5 Confirm Phone Change

Completes a phone number change by validating the OTP sent to the new number.

**`POST /auth/phone/confirm-change`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (write) |
| `Authorization` | `Bearer <access_token>` |

**Request Body**

```json
{
  "new_phone": "+252611111111",
  "code": "374829"
}
```

**Success Response `200`**

```json
{
  "success": true,
  "message": "Phone number changed successfully",
  "data": null
}
```

**cURL**

```bash
curl -X POST https://api.superso.live/v1/auth/phone/confirm-change \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -d '{"new_phone": "+252611111111", "code": "374829"}'
```

---

## 10. User APIs

Admin-level endpoints for managing users within a project. Typically called from a backend server using a key with `write` or `delete` permission. End users should never have direct access to these endpoints.

### Permissions Required

| Endpoint | Required Permission |
|---|---|
| GET `/users` | `read` |
| GET `/users/:id` | `read` |
| PATCH `/users/:id` | `write` |
| DELETE `/users/:id` | `delete` |
| POST `/users/disable` | `write` |
| POST `/users/enable` | `write` |

---

### 10.1 List Users

Returns a paginated list of users in the project with optional filtering.

**`GET /users`**

| Header | Value |
|---|---|
| `x-api-key` | `superso_dev_...` (read) |

**Query Parameters**

| Parameter | Type | Description |
|---|---|---|
| `page` | integer | Page number (default: 1) |
| `limit` | integer | Results per page (default: 20, max: 100) |
| `search` | string | Searches email, phone, full_name, username |
| `provider` | string | Filter by `email`, `phone`, `google`, `facebook` |
| `status` | string | `active`, `disabled`, `unverified` |

**Success Response `200`**

```json
{
  "success": true,
  "message": "Users retrieved",
  "data": {
    "users": [
      {
        "id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
        "email": "alice@example.com",
        "full_name": "Alice Johnson",
        "provider": "email",
        "verified": true,
        "disabled": false,
        "created_at": "2024-06-01T08:00:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "limit": 20,
    "total_pages": 1
  }
}
```

**cURL**

```bash
# List all users
curl -X GET "https://api.superso.live/v1/users" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c"

# Search + filter
curl -X GET "https://api.superso.live/v1/users?search=alice&provider=email&status=active&page=1&limit=20" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c"
```

---

### 10.2 Get User By ID

**`GET /users/:id`**

| Header | Value |
|---|---|
| `x-api-key` | `superso_dev_...` (read) |

**Success Response `200`**

```json
{
  "success": true,
  "message": "User retrieved",
  "data": {
    "id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
    "public_id": "usr_9xKpL2mN",
    "email": "alice@example.com",
    "phone": null,
    "full_name": "Alice Johnson",
    "provider": "email",
    "verified": true,
    "disabled": false,
    "last_login_at": "2024-06-15T10:30:00Z",
    "created_at": "2024-06-01T08:00:00Z"
  }
}
```

**cURL**

```bash
curl -X GET "https://api.superso.live/v1/users/018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c"
```

---

### 10.3 Update User

**`PATCH /users/:id`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (write) |

**Request Body**

```json
{
  "full_name": "Alice M. Johnson",
  "username": "alice_j",
  "avatar_url": "https://cdn.example.com/alice.jpg",
  "country": "SO",
  "timezone": "Africa/Mogadishu"
}
```

**cURL**

```bash
curl -X PATCH "https://api.superso.live/v1/users/018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a" \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{"full_name": "Alice M. Johnson"}'
```

---

### 10.4 Delete User

Soft-deletes the user and revokes all sessions.

**`DELETE /users/:id`**

| Header | Value |
|---|---|
| `x-api-key` | `superso_dev_...` (delete) |

**cURL**

```bash
curl -X DELETE "https://api.superso.live/v1/users/018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c"
```

---

### 10.5 Disable User

Prevents the user from logging in without deleting their account.

**`POST /users/disable`**

| Header | Value |
|---|---|
| `Content-Type` | `application/json` |
| `x-api-key` | `superso_dev_...` (write) |

**Request Body**

```json
{
  "user_id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a"
}
```

**Success Response `200`**

```json
{
  "success": true,
  "message": "User disabled",
  "data": {
    "id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
    "disabled": true
  }
}
```

**cURL**

```bash
curl -X POST https://api.superso.live/v1/users/disable \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{"user_id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a"}'
```

---

### 10.6 Enable User

Re-enables a previously disabled user account.

**`POST /users/enable`**

Same structure as [Disable User](#105-disable-user).

**cURL**

```bash
curl -X POST https://api.superso.live/v1/users/enable \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{"user_id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a"}'
```

---

## 11. Templates

Templates are pre-designed email and SMS messages managed in the SuperAuth dashboard. They control what your users receive when they register, verify their email, reset their password, and more.

### Available Templates

| Template Key | Channel | Trigger |
|---|---|---|
| `welcome` | Email | Sent after successful registration |
| `email_verification` | Email | Email address verification OTP |
| `password_reset` | Email | Password reset OTP |
| `otp_email` | Email | Generic OTP via email |
| `login_alert` | Email | Login from a new device or location |
| `email_change` | Email | Email address change OTP |
| `otp_sms` | SMS | Generic OTP via SMS |
| `forgot_password_sms` | SMS | Password reset code via SMS |
| `welcome_sms` | SMS | Welcome message via SMS |
| `login_alert_sms` | SMS | Login alert via SMS |

### Template Variables

Inside any template body or subject, you can use these dynamic variables.
They are plain `{{name}}`-style placeholders (lowercase, no leading dot) —
not Go's `text/template` syntax. Any `{{placeholder}}` not in this list
renders as an empty string; it is never left in the delivered message.

| Variable | Description |
|---|---|
| `{{name}}` | User's full name |
| `{{email}}` | User's email address |
| `{{phone}}` | User's phone number |
| `{{otp}}` | The one-time password code (also available as `{{code}}` for backwards compatibility) |
| `{{expiry}}` | Human-readable expiry, e.g. `10 minutes` |
| `{{current_email}}` | Current email address (email-change flow) |
| `{{new_email}}` | Requested new email address (email-change flow) |
| `{{project_id}}` | Your project identifier |
| `{{year}}` | Current year (for footers) |

**Enterprise v0.3.1 — OTP-only templates:** `email_verification` and
`password_reset` are OTP-based exclusively; there is no verification-link or
reset-link mode, so `{{verification_link}}`, `{{reset_link}}`, and `{{link}}`
are not supported in those two templates and are rejected on save.

**Example template body (`email_verification` / `password_reset`):**

```
Hi {{name}},

Your verification code is:

{{otp}}

This code expires in {{expiry}}.

If you did not create this account, ignore this email.

— Superso
```

---

### ⚠️ Critical: Templates Are NOT Automatically Sent

This is the most important behaviour to understand. **Templates never send on their own.** Two independent conditions must both be true before any email or SMS is dispatched:

```
Condition 1: Template is ENABLED in the Dashboard
        AND
Condition 2: The API request includes the corresponding option set to true
```

**Decision logic (evaluated for every potential notification):**

```
Is the template enabled in the dashboard?
├── NO  → Skip. Nothing sent. No error.
└── YES → Is the request option set to true?
          ├── NO (false or omitted) → Skip. Nothing sent. No error.
          └── YES → Dispatch email/SMS via integration engine.
```

**This means:**

- If you **disable** the Welcome Email template in the dashboard, no welcome email will be sent — **even if** your API request sends `"sendWelcomeEmail": true`.
- If you **enable** the Welcome Email template in the dashboard but your request omits `"sendWelcomeEmail"` or sets it to `false`, **no email is sent**.
- **Only when BOTH are true** is the email or SMS dispatched.

This design gives you full control: toggle templates globally from the dashboard without touching your code, and control per-request sending from your application.

---

### Sending Options Reference

Include an `options` object in any register or login request body:

```json
{
  "email": "alice@example.com",
  "password": "Str0ng!Password",
  "name": "Alice Johnson",
  "options": {
    "sendWelcomeEmail": true,
    "sendVerificationEmail": true,
    "sendWelcomeSMS": false,
    "sendVerificationSMS": false,
    "sendLoginAlertEmail": false,
    "sendLoginAlertSMS": false,
    "sendPasswordResetEmail": false,
    "sendPasswordResetSMS": false
  }
}
```

| Option | Template | When to Use |
|---|---|---|
| `sendWelcomeEmail` | `welcome` | Registration — send a welcome email |
| `sendVerificationEmail` | `email_verification` | Registration — prompt user to verify email |
| `sendWelcomeSMS` | `welcome_sms` | Registration — send SMS welcome |
| `sendVerificationSMS` | `otp_sms` | Registration — send verification code by SMS |
| `sendLoginAlertEmail` | `login_alert` | Login — notify user of new session |
| `sendLoginAlertSMS` | `login_alert_sms` | Login — notify by SMS |
| `sendPasswordResetEmail` | `password_reset` | Forgot password — send reset code by email |
| `sendPasswordResetSMS` | `forgot_password_sms` | Forgot password — send reset code by SMS |

**Default for all options: `false`.**

Options not included in the request body are treated as `false`.

---

### Real-World Examples

**Example A — Registration with welcome email and verification only:**

```json
POST /auth/email/register
{
  "email": "alice@example.com",
  "password": "Str0ng!Password",
  "options": {
    "sendWelcomeEmail": true,
    "sendVerificationEmail": true
  }
}
```

What happens:
- If `welcome` template is enabled in dashboard → welcome email sent.
- If `email_verification` template is enabled → verification OTP email sent.
- SMS: nothing (all SMS options are false / omitted).

---

**Example B — Login with login alert:**

```json
POST /auth/email/login
{
  "email": "alice@example.com",
  "password": "Str0ng!Password",
  "options": {
    "sendLoginAlertEmail": true,
    "sendLoginAlertSMS": true
  }
}
```

What happens:
- If `login_alert` template is enabled → login alert email sent.
- If `login_alert_sms` template is enabled → login alert SMS sent.

---

**Example C — Registration with no options (nothing sent):**

```json
POST /auth/email/register
{
  "email": "alice@example.com",
  "password": "Str0ng!Password"
}
```

What happens: Zero emails or SMS messages are dispatched, regardless of dashboard configuration.

---

**Example D — All SMS, no email (for SMS-first app):**

```json
POST /auth/email/register
{
  "email": "alice@example.com",
  "password": "Str0ng!Password",
  "options": {
    "sendWelcomeEmail": false,
    "sendVerificationEmail": false,
    "sendWelcomeSMS": true,
    "sendVerificationSMS": true
  }
}
```

---

### The Meta Response

After every request, the `meta` field in the response tells you exactly what was dispatched:

```json
{
  "success": true,
  "message": "Registration successful",
  "data": { ... },
  "meta": {
    "welcomeEmailSent": true,
    "verificationEmailSent": true,
    "welcomeSmsSent": false,
    "verificationSmsSent": false,
    "loginAlertEmailSent": false,
    "loginAlertSmsSent": false,
    "passwordResetEmailSent": false,
    "passwordResetSmsSent": false
  }
}
```

If `welcomeEmailSent` is `false` despite sending `"sendWelcomeEmail": true`, it means either:
1. The `welcome` template is disabled in the dashboard, **or**
2. The email integration is not configured / not working

---

## 12. Integrations

Integrations are the infrastructure layer — they hold the credentials (API keys, client secrets) for external providers. Templates never communicate with providers directly.

### Architecture

```
Template (content: body, subject, variables)
        │
        ▼
Integration Engine
(selects the correct integration for the project)
        │
        ▼
Selected Integration (holds credentials — encrypted at rest)
        │
        ├─────────────────┬──────────────────┐
        ▼                 ▼                  ▼
  ┌──────────┐    ┌──────────────┐    ┌───────────────┐
  │  Resend  │    │Africa'sTalk  │    │  Hormuud SMS  │
  │ (Email)  │    │    (SMS)     │    │    (SMS)      │
  └──────────┘    └──────────────┘    └───────────────┘
```

Credentials (Resend API key, Africa's Talking API key/username, Hormuud password, Google Client Secret, Facebook App Secret) are **stored encrypted** in the database and **never exposed** through the API. Provider dropdowns in the dashboard only show integrations that are currently enabled.

### Available Integrations

#### Resend (Email)

Resend is the email delivery provider.

| Setting | Description |
|---|---|
| API Key | Your Resend API key (`re_...`) |
| From Address | The sender email address (e.g., `noreply@yourapp.com`) |
| From Name | The sender display name |

Configure in: **Dashboard → Project → Auth → Integrations → Email → Resend**

#### Africa's Talking (SMS)

Africa's Talking is the primary SMS provider for African markets.

| Setting | Description |
|---|---|
| API Key | Africa's Talking API key |
| Username | Your Africa's Talking username |
| Sender ID | Optional shortcode or alphanumeric sender |

#### Hormuud SMS

Hormuud is an SMS provider for the Somali market.

| Setting | Description |
|---|---|
| Username | Hormuud account username |
| Password | Hormuud account password (encrypted at rest) |
| Sender ID | Sender identifier registered with Hormuud |

#### Google OAuth

The registered login and callback handlers currently return HTTP 501. The callback URL is provided as a route reference.

| Setting | Description |
|---|---|
| Client ID | Google OAuth 2.0 Client ID |
| Client Secret | Google OAuth 2.0 Client Secret (never exposed via API) |
| Redirect URI | `https://api.superso.live/v1/auth/google/callback` |

#### Facebook OAuth

The registered login and callback handlers currently return HTTP 501. The callback URL is provided as a route reference.

| Setting | Description |
|---|---|
| App ID | Facebook App ID |
| App Secret | Facebook App Secret (never exposed via API) |
| Redirect URI | `https://api.superso.live/v1/auth/facebook/callback` |

### Integration Rules

- A template can only be assigned to an integration that is **currently enabled**.
- Disabling an integration immediately prevents all templates using it from dispatching messages.
- Credentials are **never** returned by any API endpoint. They can only be set or updated from the dashboard.
- Each project has its own set of integrations — they are never shared across projects.

---

## 13. Error Codes

All errors follow the standard envelope with `"success": false`.

### HTTP Status Reference

| Status | Name | Description |
|---|---|---|
| `400` | Bad Request | Malformed request body, missing required fields |
| `401` | Unauthorized | Missing or invalid API key / access token / OTP |
| `403` | Forbidden | Valid key but insufficient permissions, account disabled |
| `404` | Not Found | Requested resource does not exist |
| `409` | Conflict | Resource already exists (duplicate email/phone) |
| `422` | Unprocessable Entity | OTP expired, already used, max attempts, session not found |
| `429` | Too Many Requests | Rate limit exceeded |
| `500` | Internal Server Error | Unexpected server error |

### Error Response Examples

**400 Bad Request**

```json
{
  "success": false,
  "message": "email and password are required"
}
```

**401 — Missing API Key**

```json
{
  "success": false,
  "message": "missing API key"
}
```

**401 — Invalid API Key**

```json
{
  "success": false,
  "message": "invalid or expired API key"
}
```

**401 — Invalid Credentials**

```json
{
  "success": false,
  "message": "invalid email or password"
}
```

**401 — Invalid OTP Code**

```json
{
  "success": false,
  "message": "OTP code is invalid"
}
```

**401 — Expired or Invalid Access Token**

```json
{
  "success": false,
  "message": "invalid or expired access token"
}
```

**403 — Insufficient Permission**

```json
{
  "success": false,
  "message": "API key does not have the required permission"
}
```

**403 — Account Disabled**

```json
{
  "success": false,
  "message": "this account has been disabled"
}
```

**404 — User Not Found**

```json
{
  "success": false,
  "message": "user not found"
}
```

**409 — Email Already Exists**

```json
{
  "success": false,
  "message": "an account with this email already exists"
}
```

**409 — Phone Already Exists**

```json
{
  "success": false,
  "message": "an account with this phone number already exists"
}
```

**422 — OTP Expired**

```json
{
  "success": false,
  "message": "OTP has expired"
}
```

**422 — OTP Already Used**

```json
{
  "success": false,
  "message": "OTP not found or already used"
}
```

**422 — OTP Max Attempts**

```json
{
  "success": false,
  "message": "too many incorrect attempts — request a new code"
}
```

**422 — Session Not Found**

```json
{
  "success": false,
  "message": "session not found or expired"
}
```

**429 — Rate Limited**

```json
{
  "success": false,
  "message": "too many requests, please try again later"
}
```

**500 — Internal Server Error**

```json
{
  "success": false,
  "message": "an internal error occurred"
}
```

### Handling Errors in Your App

```javascript
const response = await fetch(`${API_URL}/auth/email/login`, { ... });
const body = await response.json();

if (!body.success) {
  switch (response.status) {
    case 401:
      // Show "invalid credentials" or redirect to login
      break;
    case 403:
      // Account disabled — show support message
      break;
    case 409:
      // Email already in use — prompt login instead
      break;
    case 422:
      // OTP issue — prompt to request a new code
      break;
    case 429:
      // Slow down — back off and retry
      break;
    default:
      // Generic error
  }
}
```

---

## 14. Authentication Flows

### 14.1 Register Flow

```
App                          SuperAuth                    Email Provider
 │                               │                              │
 │  POST /auth/email/register    │                              │
 │──────────────────────────────▶│                              │
 │                               │  Hash password (bcrypt)      │
 │                               │  Insert user into DB         │
 │                               │  Issue access + refresh JWT  │
 │                               │  [options.sendWelcomeEmail?] │
 │                               │──────────────────────────────▶
 │                               │  [options.sendVerification?] │
 │                               │──────────────────────────────▶
 │  201 { user, tokens, meta }   │                              │
 │◀──────────────────────────────│                              │
```

---

### 14.2 Email Verification Flow

```
App                          SuperAuth                    Email Provider
 │                               │                              │
 │  POST /auth/email/            │                              │
 │       send-verification       │                              │
 │──────────────────────────────▶│                              │
 │                               │  Generate 6-digit OTP        │
 │                               │  Store bcrypt(OTP) in DB     │
 │                               │  Send plaintext OTP via email│
 │                               │──────────────────────────────▶
 │  200 { success: true }        │                              │
 │◀──────────────────────────────│                              │
 │                               │                              │
 │  [User receives OTP in email] │                              │
 │                               │                              │
 │  POST /auth/email/verify      │                              │
 │  { email, code }              │                              │
 │──────────────────────────────▶│                              │
 │                               │  bcrypt.Compare(code, hash)  │
 │                               │  SET verified = TRUE         │
 │  200 { success: true }        │                              │
 │◀──────────────────────────────│                              │
```

---

### 14.3 Email Login Flow

```
App                          SuperAuth
 │                               │
 │  POST /auth/email/login       │
 │  { email, password }          │
 │──────────────────────────────▶│
 │                               │  FindByEmail (with password hash)
 │                               │  Check account not disabled
 │                               │  bcrypt.Compare(password, hash)
 │                               │  UpdateLastLogin
 │                               │  Create session (SHA-256 refresh token)
 │                               │  Issue JWT access token (15 min)
 │  200 { user, tokens }         │
 │◀──────────────────────────────│
```

---

### 14.4 Google Login Flow

```
Browser/App                   Your Backend           SuperAuth           Google
     │                             │                     │                  │
     │  Click "Sign in w/ Google"  │                     │                  │
     │────────────────────────────▶│                     │                  │
     │                             │  GET /auth/google   │                  │
     │                             │────────────────────▶│                  │
     │                             │  302 redirect       │                  │
     │◀────────────────────────────│─────────────────────│                  │
     │                             │                     │                  │
     │  [Browser visits Google consent screen]          │                  │
     │──────────────────────────────────────────────────────────────────────▶
     │                             │                     │                  │
     │  [User grants permission]   │                     │                  │
     │                             │                     │  GET /callback   │
     │                             │                     │◀─────────────────│
     │                             │                     │  Exchange code   │
     │                             │                     │  Fetch profile   │
     │                             │                     │  Create/find user│
     │                             │                     │  Issue tokens    │
     │  302 → yourapp.com/callback │                     │                  │
     │◀──────────────────────────────────────────────────│                  │
     │  ?access_token=...&refresh_token=...              │                  │
```

---

### 14.5 Phone Login Flow (Passwordless)

```
App                          SuperAuth                    SMS Provider
 │                               │                              │
 │  POST /auth/phone/send-otp    │                              │
 │  { phone, purpose }           │                              │
 │──────────────────────────────▶│                              │
 │                               │  Generate 6-digit OTP        │
 │                               │  Store bcrypt(OTP)           │
 │                               │  Send SMS with OTP           │
 │                               │──────────────────────────────▶
 │  200 { success: true }        │                              │
 │◀──────────────────────────────│                              │
 │                               │                              │
 │  [User receives OTP via SMS]  │                              │
 │                               │                              │
 │  POST /auth/phone/login       │                              │
 │  { phone, code }              │                              │
 │──────────────────────────────▶│                              │
 │                               │  FindLatest OTP              │
 │                               │  Check not expired           │
 │                               │  Check attempts < 5          │
 │                               │  bcrypt.Compare(code, hash)  │
 │                               │  MarkUsed                    │
 │                               │  Find or create user         │
 │                               │  Issue tokens                │
 │  200 { user, tokens }         │                              │
 │◀──────────────────────────────│                              │
```

---

### 14.6 Forgot Password Flow

```
App                          SuperAuth                    Email Provider
 │                               │                              │
 │  POST /auth/email/            │                              │
 │       forgot-password         │                              │
 │  { email }                    │                              │
 │──────────────────────────────▶│                              │
 │                               │  FindByEmail                 │
 │                               │  [If not found → still 200] │
 │                               │  Generate OTP                │
 │                               │  Store bcrypt(OTP)           │
 │                               │  Send reset email            │
 │                               │──────────────────────────────▶
 │  200 { success: true }        │                              │
 │◀──────────────────────────────│                              │
 │                               │                              │
 │  POST /auth/email/            │                              │
 │       reset-password          │                              │
 │  { email, code, new_password }│                              │
 │──────────────────────────────▶│                              │
 │                               │  FindLatest OTP              │
 │                               │  Validate + consume OTP      │
 │                               │  Hash new password           │
 │                               │  SetPassword                 │
 │                               │  RevokeAll sessions          │
 │  200 { success: true }        │                              │
 │◀──────────────────────────────│                              │
```

---

### 14.7 Refresh Token Flow

```
App                          SuperAuth
 │                               │
 │  POST /auth/refresh           │
 │  { refresh_token }            │
 │──────────────────────────────▶│
 │                               │  SHA-256 hash the token
 │                               │  FindByToken (check expiry)
 │                               │  Delete old session (rotate)
 │                               │  Issue new access token JWT
 │                               │  Create new refresh token
 │  200 { access_token,          │
 │         refresh_token }       │
 │◀──────────────────────────────│
```

---

### 14.8 Logout Flow

```
App                          SuperAuth
 │                               │
 │  POST /auth/logout            │
 │  { refresh_token }            │
 │──────────────────────────────▶│
 │                               │  SHA-256 hash the token
 │                               │  DELETE session from DB
 │  200 { success: true }        │
 │◀──────────────────────────────│
 │                               │
 │  [Clear access_token from     │
 │   memory — do NOT store]      │
```

---

## 15. cURL Quick Reference

Complete cURL examples for every endpoint.

```bash
# Variables (set once)
BASE="https://api.superso.live/v1"
KEY="superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c"
ACCESS_TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
REFRESH_TOKEN="7f3a1b8e2c9d4f6a0e5b3c8d1f2a4e7b..."
USER_ID="018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a"

# ── Core Auth ──────────────────────────────────────────────
# Register
curl -X POST $BASE/auth/register \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -d '{"email":"alice@example.com","password":"Str0ng!Pass","name":"Alice","options":{"sendWelcomeEmail":true,"sendVerificationEmail":true}}'

# Login
curl -X POST $BASE/auth/login \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -d '{"email":"alice@example.com","password":"Str0ng!Pass","options":{"sendLoginAlertEmail":true}}'

# Logout
curl -X POST $BASE/auth/logout \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -d "{\"refresh_token\":\"$REFRESH_TOKEN\"}"

# Refresh Token
curl -X POST $BASE/auth/refresh \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -d "{\"refresh_token\":\"$REFRESH_TOKEN\"}"

# Current User
curl -X GET $BASE/auth/me \
  -H "x-api-key: $KEY" -H "Authorization: Bearer $ACCESS_TOKEN"

# Update Profile
curl -X PATCH $BASE/auth/profile \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"full_name":"Alice Johnson","username":"alice_j"}'

# Delete Account
curl -X DELETE $BASE/auth/account \
  -H "x-api-key: $KEY" -H "Authorization: Bearer $ACCESS_TOKEN"

# ── Email Auth ─────────────────────────────────────────────
# Send Verification
curl -X POST $BASE/auth/email/send-verification \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -d '{"email":"alice@example.com"}'

# Verify Email
curl -X POST $BASE/auth/email/verify \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -d '{"email":"alice@example.com","code":"847291"}'

# Forgot Password
curl -X POST $BASE/auth/email/forgot-password \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -d '{"email":"alice@example.com","options":{"sendPasswordResetEmail":true}}'

# Reset Password
curl -X POST $BASE/auth/email/reset-password \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -d '{"email":"alice@example.com","code":"384720","new_password":"NewStr0ng!Pass"}'

# Change Email (Step 1)
curl -X POST $BASE/auth/email/change \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"new_email":"alice.new@example.com","password":"Str0ng!Pass"}'

# Confirm Email Change (Step 2)
curl -X POST $BASE/auth/email/confirm-change \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"new_email":"alice.new@example.com","code":"192837"}'

# Send Email OTP
curl -X POST $BASE/auth/email/send-otp \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -d '{"email":"alice@example.com","purpose":"mfa"}'

# Verify Email OTP
curl -X POST $BASE/auth/email/verify-otp \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -d '{"email":"alice@example.com","code":"482910","purpose":"mfa"}'

# ── Phone Auth ─────────────────────────────────────────────
# Send Phone OTP
curl -X POST $BASE/auth/phone/send-otp \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -d '{"phone":"+252612345678","purpose":"phone_login"}'

# Phone Login
curl -X POST $BASE/auth/phone/login \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -d '{"phone":"+252612345678","code":"847291"}'

# Verify Phone OTP
curl -X POST $BASE/auth/phone/verify-otp \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -d '{"phone":"+252612345678","code":"374829","purpose":"verify_phone"}'

# Change Phone (Step 1)
curl -X POST $BASE/auth/phone/change \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"new_phone":"+252611111111","password":"Str0ng!Pass"}'

# Confirm Phone Change (Step 2)
curl -X POST $BASE/auth/phone/confirm-change \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"new_phone":"+252611111111","code":"374829"}'

# ── Users ──────────────────────────────────────────────────
# List Users
curl -X GET "$BASE/users?page=1&limit=20&status=active" \
  -H "x-api-key: $KEY"

# Get User By ID
curl -X GET "$BASE/users/$USER_ID" -H "x-api-key: $KEY"

# Update User
curl -X PATCH "$BASE/users/$USER_ID" \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -d '{"full_name":"Alice M. Johnson"}'

# Delete User
curl -X DELETE "$BASE/users/$USER_ID" -H "x-api-key: $KEY"

# Disable User
curl -X POST $BASE/users/disable \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -d "{\"user_id\":\"$USER_ID\"}"

# Enable User
curl -X POST $BASE/users/enable \
  -H "Content-Type: application/json" -H "x-api-key: $KEY" \
  -d "{\"user_id\":\"$USER_ID\"}"
```

---

## 16. External App Integration

SuperAuth is a **pure HTTP API**. Any application that can make HTTP requests can integrate with it — no SDK required. All you need are two values: the **base URL** and your **API Key**.

### Integration Pattern

Every external application follows the same pattern:

1. **Store** `API_BASE_URL` and `API_KEY` as environment variables
2. **Send** `x-api-key: YOUR_KEY` on every request
3. **Register/Login** → receive `access_token` and `refresh_token`
4. **Store** the `access_token` in memory (not persistent storage)
5. **Store** the `refresh_token` in secure persistent storage (HttpOnly cookie, secure keychain)
6. **Attach** `Authorization: Bearer <access_token>` when calling user-authenticated endpoints (`/auth/me`, `/auth/profile`, etc.)
7. **Refresh** the access token before it expires (`expires_in` seconds, set by the project's Access Token Expiry; examples in this document show 900) using the refresh endpoint, or when a request fails with `INVALID_ACCESS_TOKEN` and `error.details.reason` = `expired` or `policy_changed`
8. **On logout**, call `POST /auth/logout` with the refresh token

### Flutter / Dart Example

```dart
// Call register
final response = await http.post(
  Uri.parse('$apiBaseUrl/auth/email/register'),
  headers: {
    'Content-Type': 'application/json',
    'x-api-key': apiKey,
  },
  body: jsonEncode({
    'email': 'alice@example.com',
    'password': 'Str0ng!Pass',
    'options': {'sendWelcomeEmail': true},
  }),
);
final data = jsonDecode(response.body);
final accessToken  = data['data']['access_token'];
final refreshToken = data['data']['refresh_token'];

// Call a protected endpoint
final meResponse = await http.get(
  Uri.parse('$apiBaseUrl/auth/me'),
  headers: {
    'x-api-key': apiKey,
    'Authorization': 'Bearer $accessToken',
  },
);
```

### React / JavaScript Example

```javascript
const API_URL = import.meta.env.VITE_API_URL;
const API_KEY = import.meta.env.VITE_API_KEY;

// Register
async function register(email, password) {
  const res = await fetch(`${API_URL}/auth/email/register`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'x-api-key': API_KEY },
    body: JSON.stringify({ email, password, options: { sendWelcomeEmail: true } }),
  });
  return res.json();
}

// Login
async function login(email, password) {
  const res = await fetch(`${API_URL}/auth/email/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'x-api-key': API_KEY },
    body: JSON.stringify({ email, password }),
  });
  const body = await res.json();
  // Store tokens
  sessionStorage.setItem('access_token', body.data.access_token);
  // Store refresh token in HttpOnly cookie via your backend, not client JS
  return body;
}

// Get current user
async function getCurrentUser(accessToken) {
  const res = await fetch(`${API_URL}/auth/me`, {
    headers: { 'x-api-key': API_KEY, 'Authorization': `Bearer ${accessToken}` },
  });
  return res.json();
}
```

### Node.js / Express Example

```javascript
const API_URL = process.env.API_URL;
const API_KEY = process.env.API_KEY;

async function superauth(method, path, body, accessToken) {
  const headers = { 'Content-Type': 'application/json', 'x-api-key': API_KEY };
  if (accessToken) headers['Authorization'] = `Bearer ${accessToken}`;
  const res = await fetch(`${API_URL}${path}`, {
    method,
    headers,
    body: body ? JSON.stringify(body) : undefined,
  });
  return res.json();
}

// Register
await superauth('POST', '/auth/email/register', { email, password });

// Login
const { data } = await superauth('POST', '/auth/email/login', { email, password });
const { access_token, refresh_token } = data;

// Get user (store access_token in session, not localStorage)
await superauth('GET', '/auth/me', null, access_token);

// Logout
await superauth('POST', '/auth/logout', { refresh_token });
```

### Laravel / PHP Example

```php
$baseUrl = config('superauth.url');
$apiKey  = config('superauth.key');

function superauth($method, $path, $body = [], $accessToken = null) {
    $headers = ['x-api-key' => config('superauth.key')];
    if ($accessToken) $headers['Authorization'] = "Bearer $accessToken";

    return Http::withHeaders($headers)->{strtolower($method)}(
        config('superauth.url') . $path,
        $body
    )->json();
}

// Register
$result = superauth('post', '/auth/email/register', [
    'email' => 'alice@example.com',
    'password' => 'Str0ng!Pass',
    'options' => ['sendWelcomeEmail' => true],
]);

// Login
$result = superauth('post', '/auth/email/login', [
    'email' => 'alice@example.com',
    'password' => 'Str0ng!Pass',
]);
$accessToken = $result['data']['access_token'];

// Get current user
$user = superauth('get', '/auth/me', [], $accessToken);
```

### Android / Kotlin Example

```kotlin
val BASE_URL = BuildConfig.API_BASE_URL
val API_KEY  = BuildConfig.API_KEY

suspend fun login(email: String, password: String): LoginResult {
    val json = JSONObject().apply {
        put("email", email)
        put("password", password)
    }
    val request = Request.Builder()
        .url("$BASE_URL/auth/email/login")
        .addHeader("Content-Type", "application/json")
        .addHeader("x-api-key", API_KEY)
        .post(json.toString().toRequestBody("application/json".toMediaType()))
        .build()
    val response = okHttpClient.newCall(request).await()
    return parseLoginResult(response.body?.string() ?: "")
}
```

### iOS / Swift Example

```swift
let baseURL = Bundle.main.infoDictionary?["API_BASE_URL"] as? String ?? ""
let apiKey  = Bundle.main.infoDictionary?["API_KEY"] as? String ?? ""

func login(email: String, password: String) async throws -> LoginResult {
    var request = URLRequest(url: URL(string: "\(baseURL)/auth/email/login")!)
    request.httpMethod = "POST"
    request.addValue("application/json", forHTTPHeaderField: "Content-Type")
    request.addValue(apiKey, forHTTPHeaderField: "x-api-key")
    request.httpBody = try JSONEncoder().encode(["email": email, "password": password])

    let (data, _) = try await URLSession.shared.data(for: request)
    return try JSONDecoder().decode(LoginResult.self, from: data)
}
```

### Python Example

```python
import os, requests

BASE_URL = os.environ["API_URL"]
API_KEY  = os.environ["API_KEY"]

def superauth(method, path, body=None, access_token=None):
    headers = {"x-api-key": API_KEY, "Content-Type": "application/json"}
    if access_token:
        headers["Authorization"] = f"Bearer {access_token}"
    resp = requests.request(method, f"{BASE_URL}{path}", json=body, headers=headers)
    return resp.json()

# Register
result = superauth("POST", "/auth/email/register", {
    "email": "alice@example.com",
    "password": "Str0ng!Pass",
    "options": {"sendWelcomeEmail": True}
})

# Login
result = superauth("POST", "/auth/email/login", {
    "email": "alice@example.com",
    "password": "Str0ng!Pass"
})
access_token = result["data"]["access_token"]

# Get current user
user = superauth("GET", "/auth/me", access_token=access_token)
```

### Go Example

```go
package superauth

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "os"
)

var (
    baseURL = os.Getenv("API_URL")
    apiKey  = os.Getenv("API_KEY")
)

func request(method, path string, body any, accessToken string) (map[string]any, error) {
    var buf *bytes.Buffer
    if body != nil {
        b, _ := json.Marshal(body)
        buf = bytes.NewBuffer(b)
    }
    req, _ := http.NewRequest(method, baseURL+path, buf)
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("x-api-key", apiKey)
    if accessToken != "" {
        req.Header.Set("Authorization", "Bearer "+accessToken)
    }
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    var result map[string]any
    json.NewDecoder(resp.Body).Decode(&result)
    return result, nil
}

// Register
func Register(email, password string) (map[string]any, error) {
    return request("POST", "/auth/email/register", map[string]any{
        "email": email, "password": password,
        "options": map[string]any{"sendWelcomeEmail": true},
    }, "")
}

// Login
func Login(email, password string) (map[string]any, error) {
    return request("POST", "/auth/email/login", map[string]any{
        "email": email, "password": password,
    }, "")
}

// GetMe
func GetMe(accessToken string) (map[string]any, error) {
    return request("GET", "/auth/me", nil, accessToken)
}

// Logout
func Logout(refreshToken string) (map[string]any, error) {
    return request("POST", "/auth/logout", map[string]any{
        "refresh_token": refreshToken,
    }, "")
}
```

---

## 17. Best Practices

### JWT Access Tokens

- **Store in memory only** — never in `localStorage` or `sessionStorage`. A JavaScript XSS attack can steal tokens from Web Storage.
- **15-minute TTL** — access tokens are short-lived by design. Build your app to silently refresh them before expiry.
- **Validate server-side** — your backend can verify the JWT signature using the known signing secret if needed. Never trust a JWT that you only verified client-side.
- **Never log tokens** — access tokens must not appear in log files, crash reporters, or analytics tools.

```javascript
// ✅ Correct — store in memory
let accessToken = null;

async function login(email, password) {
  const res = await fetch(...);
  const body = await res.json();
  accessToken = body.data.access_token; // memory only
  // refresh_token → send to your backend to store in HttpOnly cookie
}

// ❌ Wrong — never do this
localStorage.setItem('token', accessToken);
```

### Refresh Tokens

- **30-day TTL** — refresh tokens are long-lived. Store them securely.
- **Web apps** — store the refresh token in an **HttpOnly, Secure, SameSite=Strict cookie** set by your own backend server. Never expose it to JavaScript.
- **Mobile apps** — store in the OS secure keychain (iOS Keychain, Android Keystore).
- **Token rotation** — SuperAuth rotates the refresh token on every use. Your old refresh token is invalidated as soon as a new one is issued. If an attacker steals a refresh token and rotates it, the legitimate user's next refresh attempt will fail — detect this and force re-login.
- **On password change** — SuperAuth automatically revokes all active refresh token sessions when a password is reset. Users on all devices are logged out.

```javascript
// Silent token refresh pattern
async function getAccessToken() {
  if (accessToken && !isExpiringSoon(accessToken)) {
    return accessToken;
  }
  // Refresh via your backend (which holds the refresh token in cookie)
  const res = await fetch('/api/refresh', { credentials: 'include' });
  const body = await res.json();
  accessToken = body.access_token;
  return accessToken;
}
```

### API Key Security

- **Never commit keys to source control.** Add `.env` to `.gitignore`.
- **Never bundle `superso_live_` keys in mobile apps** — they can be extracted from binaries. Use a backend proxy if server-to-server calls are needed from mobile.
- **Use the minimum permission** — a read dashboard only needs `read`. A user-facing login flow only needs `write`.
- **Rotate immediately** on suspected compromise. Rotation is instant — the old key stops working the moment you rotate.
- **Set expiry dates** on keys used in CI/CD pipelines or temporary integrations.
- **Separate keys per environment** — a `superso_dev_` key belongs to a test project; a `superso_live_` key belongs to the production project. They are never interchangeable.

### HTTPS

- All production traffic **must** use HTTPS (`https://`). Plain HTTP exposes API keys and tokens to network eavesdroppers.
- Enforce HTTPS at the load balancer or reverse proxy level. Reject HTTP connections with a 301 redirect.
- Use HSTS headers to prevent SSL stripping attacks.

### Password Security

- SuperAuth uses **bcrypt** with the default cost factor for all password storage. Plaintext passwords are never stored or logged.
- Enforce a **minimum password length of 8 characters** on the client side before submission. SuperAuth does not enforce complexity rules — that is your application's responsibility.
- Use the **forgot-password flow** for resets — never allow password changes without OTP or current password verification.
- After a **password reset**, SuperAuth automatically **revokes all existing sessions**. This prevents an attacker who obtained a refresh token from staying logged in after the password is changed.

### OTP Security

- OTPs are **6 digits**, generated with a cryptographically secure random number generator.
- Only the **bcrypt hash** of the OTP is stored — the plaintext is never persisted.
- OTPs expire after **10 minutes**.
- After **5 incorrect attempts**, the OTP is locked. The user must request a new one.
- Once verified, the OTP is **marked used** and cannot be reused.
- Never display a specific "OTP already used" vs "OTP expired" error to users — use the generic `OTP not found or already used` message to prevent timing attacks.

### Rate Limiting

SuperAuth applies rate limits per project and per IP to prevent abuse. Implement exponential backoff in your application:

```javascript
async function loginWithRetry(email, password, attempt = 1) {
  try {
    return await login(email, password);
  } catch (err) {
    if (err.status === 429 && attempt < 4) {
      const delay = Math.pow(2, attempt) * 1000; // 2s, 4s, 8s
      await new Promise(r => setTimeout(r, delay));
      return loginWithRetry(email, password, attempt + 1);
    }
    throw err;
  }
}
```

Recommended client-side limits (in addition to server-side limits):

| Operation | Client-side Throttle |
|---|---|
| Login | 1 attempt per second |
| OTP Send | 1 send per 60 seconds |
| Refresh | Only when access token is within 60 seconds of expiry |

### Email Verification

- **Always send a verification email** at registration (`options.sendVerificationEmail: true`) if your application requires verified emails before granting access.
- **Gate sensitive operations** on `user.verified === true`. For example, do not allow purchases or profile changes on unverified accounts.
- Allow users to **resend** the verification email via `POST /auth/email/send-verification` — a single send may be blocked by spam filters.

### Phone Verification

- Phone numbers must be in **E.164 format** (`+252612345678`). Validate and normalize the number client-side before submission.
- Phone login creates accounts automatically on first use. Be aware that changing SIM cards could allow a new user to claim an old phone number.
- Always confirm that `user.phone_verified === true` before trusting the phone number for high-value operations.

### Replay Protection

- Finite access tokens are stateless JWTs. SuperAuth does not maintain an access token revocation list. If a finite token is compromised, it remains valid until its own expiry (the project's Access Token Expiry at the time it was issued). Unlimited tokens are checked against their session on every request instead (see [Access Token Expiry](#access-token-expiry)). Mitigate this by:
  - Keeping the access token expiry short (Authentication → Settings → General)
  - Calling `POST /auth/logout` immediately on logout to revoke the refresh token
  - Revoking all sessions on password change (`reset-password` does this automatically)
- OTPs are single-use. Once consumed, `used_at` is stamped and the OTP is permanently invalidated.
- Refresh tokens are rotated on every use — replaying an old refresh token returns `session not found or expired`.

---

## Access Token Expiry

Configured per project in **Authentication → Settings → General** (`GET/PUT /api/v1/projects/:projectId/auth/settings`):

| Field | Values | Meaning |
|---|---|---|
| `access_token_expiry_mode` | `finite` (default) \| `unlimited` | Compatibility field; minutes win when both are sent. Mode-only unlimited sets 0; mode-only finite restores a positive stored value or default 60. |
| `jwt_expiration_minutes` | 0 or 5–43200 (default 60) | 0 = no access-token time-based expiry; omitted/null keeps persisted policy. |
| `refresh_token_days` | 0 or 1–365 (default 30) | 0 = no absolute refresh/session lifetime. |
| `session_timeout_minutes` | 0 or 5–100000 (default 1440) | 0 = no inactivity expiry; positive values end sessions after that many minutes without successful access-token validation. |

Each duration accepts **0 for unlimited (no time-based expiry)** independently. Negative, fractional, non-numeric, and out-of-bound positive values are rejected. Zero does not override other security policies or durations: zero access expiry can still be bounded by positive refresh lifetime or inactivity timeout.

**Finite.** Login and refresh issue `exp` = `iat` + `jwt_expiration_minutes`; `expires_in` reports seconds. New tokens also carry `sid` and require a live unrevoked session and enabled user on every validation. A finite token without `exp` is rejected. Legacy finite tokens already issued without `sid` keep their stateless behavior until `exp`.

**Unlimited.** Tokens have no `exp`, and carry `access_mode: "unlimited"` and `sid`. Validation requires a valid signature, a session belonging to that user and project, no revocation, no absolute or inactivity expiry, an enabled user, and a project still in unlimited access mode. Tokens stop on logout, admin session revocation, account disable, refresh rotation, configured session expiry, or switching back to finite access mode. `expires_in` reports remaining absolute session lifetime or **0** when none exists; inactivity is checked server-side and can end a session earlier. Clients must treat `expires_in: 0` as no scheduled access expiry.

**Issuance and activity.** Settings apply to new logins and refresh rotations. Absolute expiry and inactivity timeout are captured at issuance. Migration leaves existing sessions' inactivity timeout at 0; existing absolute timestamps and token expiries are preserved. Refresh validates the old session first, revokes it, then issues a new session with current project settings. Successful access-token validations renew activity with a conditional update that cannot revive expired or revoked sessions. The existing unlimited-to-finite policy invalidation remains enforced. Each bound-token validation uses indexed state lookup and activity update.

**Numeric settings inventory.** These three General fields are the session/token duration fields covered by this contract. `min_password_length` (6–128) and `rate_limit_attempts` (1–100) are counts and reject 0. Other policies retain their existing contracts: device limits, OTP length/attempts/send counts, risk scores, travel speed, and webhook retries are counts or thresholds; OTP challenge expiry, lockout/resend cooldowns, travel detection windows, refresh replay grace, trusted-device lifetime, and per-user overrides belong to separate security policies. They are not converted into unlimited session duration settings. Per-user duration overrides are currently stored only, not consumed by issuance; this change does not imply otherwise.

**401 classification.** All rejected end-user tokens return `401 INVALID_ACCESS_TOKEN` (unchanged code and message) with `error.details.reason`:

| `reason` | Client action |
|---|---|
| `expired` | Call `POST /auth/refresh`. |
| `policy_changed` | Unlimited token after the project switched to finite: call `POST /auth/refresh`. |
| `session_ended` | Session logged out, revoked, expired or account disabled: sign in again. |
| `invalid` | Bad signature, malformed or wrong project: sign in again. |

Media SDK routes reject with their own `MEDIA_UNAUTHORIZED` code (no `reason`).

**Cases.**

| Situation | Result |
|---|---|
| Access expired, refresh valid | Requests → `expired`; refresh succeeds and returns a new access token. |
| Both expired | Requests → `expired`; refresh → 401 `Session not found or expired`; sign in again. |
| Positive session inactivity timeout reached | New session-bound access tokens and refresh are rejected; sign in again. |
| Logout / revoked | Refresh and new session-bound access tokens stop at once. Legacy finite access tokens without `sid` remain valid until `exp`. |
| Unlimited | Valid until the session ends (see above). |
| Policy changed with tokens already issued | Finite → finite: old tokens keep their `exp`. Unlimited → finite: old unlimited tokens are rejected (`policy_changed`). Finite → unlimited: old finite tokens keep their `exp`. |

---

*SuperAuth Documentation — v1.0*  
*Base URL (Development): `http://localhost:8080/v1`*  
*Base URL (Production): `https://api.superso.live/v1`*
