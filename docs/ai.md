# Superso AI Gateway

The Superso AI Gateway is an enterprise-grade, multi-provider AI proxy built into the Superso Core backend. External applications send requests to a single Superso endpoint; the backend selects the correct provider, authenticates with the stored API key, enforces usage limits, and returns the completion.

**Your application never touches a provider API key.**

---

## Architecture

```
External App
    │  POST /v1/ai/chat
    │  X-API-Key: <project api key>
    │  { model, provider, messages }
    ▼
Superso AI Gateway
    │  1. Authenticate project API key
    │  2. Enforce daily / weekly / monthly limits
    │  3. Select provider (explicit or first enabled)
    │  4. Decrypt provider key (AES-256-GCM)
    │  5. Route request to AI provider
    ▼
AI Provider (OpenAI / Anthropic / Gemini / …)
    │  Native API call
    ▼
Superso AI Gateway
    │  6. Log usage — tokens, latency, cost (no credentials)
    │  7. Return completion to caller
    ▼
External App
    { id, model, provider, choices, usage }
```

Your application knows:
- Superso API URL
- Your Project API Key

Your application **never knows**:
- OpenAI / Anthropic / Gemini keys
- Provider-internal URLs
- Database or infrastructure details

---

## Authentication

All SDK requests require a Project API Key in the `X-API-Key` header.

```http
X-API-Key: sk_live_your_project_api_key
```

Obtain your project API key from the Superso Dashboard → Project → API Keys.

---

## Supported Providers

| Provider | `provider` value | Notes |
|---|---|---|
| OpenAI | `openai` | GPT-4o, GPT-4, GPT-3.5, o1, o3 |
| Anthropic Claude | `anthropic` | Claude Sonnet, Opus, Haiku |
| Google Gemini | `gemini` | Gemini 2.0 Flash, 1.5 Pro, 1.5 Flash |
| xAI Grok | `xai` | Grok-2, Grok-beta |
| DeepSeek | `deepseek` | deepseek-chat, deepseek-reasoner |
| OpenRouter | `openrouter` | 100+ models via unified endpoint |
| Ollama (Local) | `ollama` | Self-hosted, no API key required |
| Custom Endpoint | `custom` | Any OpenAI-compatible endpoint |

Providers are configured and enabled through the Admin Dashboard (AI Gateway → Providers).

---

## API Reference

### Chat Completions

```
POST /v1/ai/chat
```

**Headers**

| Header | Required | Description |
|---|---|---|
| `X-API-Key` | Yes | Your project API key |
| `Content-Type` | Yes | `application/json` |

**Request Body**

```json
{
  "model": "gpt-4o",
  "provider": "openai",
  "messages": [
    { "role": "system",    "content": "You are a helpful assistant." },
    { "role": "user",      "content": "Explain quantum entanglement in simple terms." }
  ]
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `messages` | array | **Yes** | Ordered list of messages. Must have at least one. |
| `model` | string | No | Model to use. Falls back to the provider's configured default. |
| `provider` | string | No | Provider name (see table above). Falls back to the first enabled provider. |

**Message roles**

| Role | Description |
|---|---|
| `system` | System prompt — sets context and behaviour. |
| `user` | A message from the user / caller. |
| `assistant` | A previous response from the model (for multi-turn conversations). |

**Response**

```json
{
  "success": true,
  "data": {
    "id": "chatcmpl-abc123",
    "model": "gpt-4o",
    "provider": "openai",
    "choices": [
      {
        "index": 0,
        "message": {
          "role": "assistant",
          "content": "Quantum entanglement is..."
        },
        "finish_reason": "stop"
      }
    ],
    "usage": {
      "prompt_tokens": 28,
      "completion_tokens": 142,
      "total_tokens": 170
    }
  }
}
```

---

## Code Examples

### cURL

```bash
curl -X POST https://api.superso.live/v1/ai/chat \
  -H "X-API-Key: sk_live_your_project_key" \
  -H "Content-Type: application/json" \
  -d '{
    "messages": [
      { "role": "user", "content": "Write a haiku about the ocean." }
    ]
  }'
```

### JavaScript / TypeScript

```typescript
const response = await fetch('https://api.superso.live/v1/ai/chat', {
  method: 'POST',
  headers: {
    'X-API-Key': 'sk_live_your_project_key',
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({
    provider: 'anthropic',
    model: 'claude-sonnet-4-6',
    messages: [
      { role: 'system', content: 'You are a concise writing assistant.' },
      { role: 'user', content: 'Summarize the key benefits of TypeScript.' },
    ],
  }),
});

const { data } = await response.json();
console.log(data.choices[0].message.content);
```

### Python

```python
import httpx

response = httpx.post(
    "https://api.superso.live/v1/ai/chat",
    headers={
        "X-API-Key": "sk_live_your_project_key",
        "Content-Type": "application/json",
    },
    json={
        "provider": "gemini",
        "model": "gemini-2.0-flash",
        "messages": [
            {"role": "user", "content": "What is the capital of France?"},
        ],
    },
)
result = response.json()
print(result["data"]["choices"][0]["message"]["content"])
```

### Go

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
)

type Message struct {
    Role    string `json:"role"`
    Content string `json:"content"`
}

type ChatRequest struct {
    Provider string    `json:"provider,omitempty"`
    Model    string    `json:"model,omitempty"`
    Messages []Message `json:"messages"`
}

func main() {
    payload := ChatRequest{
        Messages: []Message{
            {Role: "user", Content: "Explain REST vs GraphQL briefly."},
        },
    }

    body, _ := json.Marshal(payload)
    req, _ := http.NewRequest("POST", "https://api.superso.live/v1/ai/chat", bytes.NewReader(body))
    req.Header.Set("X-API-Key", "sk_live_your_project_key")
    req.Header.Set("Content-Type", "application/json")

    resp, _ := http.DefaultClient.Do(req)
    defer resp.Body.Close()
    // decode resp.Body...
    fmt.Println(resp.Status)
}
```

### Multi-turn Conversation

```typescript
const history: { role: string; content: string }[] = [];

async function chat(userMessage: string): Promise<string> {
  history.push({ role: 'user', content: userMessage });

  const response = await fetch('https://api.superso.live/v1/ai/chat', {
    method: 'POST',
    headers: {
      'X-API-Key': process.env.SUPERSO_API_KEY!,
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      messages: [
        { role: 'system', content: 'You are a helpful coding assistant.' },
        ...history,
      ],
    }),
  });

  const { data } = await response.json();
  const reply = data.choices[0].message.content;
  history.push({ role: 'assistant', content: reply });
  return reply;
}

// Usage
const answer = await chat('What does Array.reduce do?');
const followUp = await chat('Can you show me an example?');
```

---

## Provider Selection Logic

When `provider` is omitted from the request:

1. The gateway selects the **first enabled provider** configured for the project.
2. If no provider is enabled, the request fails with `503 Service Unavailable`.

When `provider` is specified:

1. The gateway looks up that specific provider for the project.
2. If it is not configured or not enabled, the request fails with `400 Bad Request`.

---

## Usage Limits

Usage limits are enforced **server-side before any provider call**. If a limit is exceeded, the request is rejected without touching the provider.

| Period | Token Limit | Request Limit |
|---|---|---|
| Daily | `daily_token_limit` | `request_limit` |
| Weekly | `weekly_token_limit` | — |
| Monthly | `monthly_token_limit` | — |

A limit of `0` means unlimited.

Limits are configured per-project via the Admin Dashboard (AI Gateway → Limits) or the Admin API.

---

## Error Responses

All errors follow the standard Superso error envelope:

```json
{
  "success": false,
  "error": "human-readable message"
}
```

| HTTP Status | Cause |
|---|---|
| `400 Bad Request` | Missing or invalid `messages`, invalid role, provider not enabled. |
| `401 Unauthorized` | Missing or invalid `X-API-Key`. |
| `429 Too Many Requests` | Daily / weekly / monthly limit exceeded, or provider rate-limited. |
| `500 Internal Server Error` | Unexpected backend error. |
| `502 Bad Gateway` | Provider API error, authentication failure, rate limit from provider, or provider timeout. |

---

## Security Guarantees

- Provider API keys are encrypted with **AES-256-GCM** derived from your instance's JWT secret. They are never returned in any API response.
- Keys are never logged, never included in error messages, and never sent to the caller.
- The `has_api_key` boolean field on provider objects indicates whether a key is configured — without revealing the key itself.
- Usage logs record tokens, latency, model, and outcome — never credentials.
- All SDK requests pass through `X-API-Key` authentication before reaching the AI layer.

---

## Admin Dashboard Pages

The AI Gateway dashboard (Project → AI Gateway) provides:

| Page | Purpose |
|---|---|
| **Overview** | Live provider status, daily/monthly stats, recent analytics. |
| **Providers** | Configure, test, enable/disable, and delete AI providers. |
| **Models** | View available models per provider. |
| **Usage** | Token and request consumption vs. configured limits. |
| **Analytics** | Breakdown by provider and model over 24h / 7d / 30d / 90d. |
| **Logs** | Paginated log of every AI request (no credentials stored). |
| **Limits** | Set per-project usage caps for tokens and requests. |
| **Settings** | SDK endpoint details, architecture diagram, security notes. |
