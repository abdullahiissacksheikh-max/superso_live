# F12 Advanced Integration Option Matrix
**Status**: PENDING-OWNER-DECISION  
**Date**: 2026-12-14

No software development will begin on F12 until the owner selects which options to build and in what priority order.

---

## Options

| Option | Description | Complexity | Infra cost/mo | Timeline est. | Key dependencies |
|--------|-------------|------------|---------------|---------------|-----------------|
| **A: E2EE** | Client-side end-to-end encryption via SFrame standard. Server never decrypts media. Key agreement endpoint added to API. | Medium | €0 (client-side) | 2–3 weeks | F03 media tracks complete ✓ |
| **B: AI Pipeline** | Real-time transcription, content moderation, and speaker analytics via streaming audio tap from SFU. | High | ~€80+/mo (GPU node) | 4–6 weeks | F08 (node routing) + F09 (recording) — infra-gated |
| **C: RTMP Ingest** | Accept RTMP streams from OBS/hardware encoders; restream into SFU rooms as participant tracks. | Medium | ~€6/mo (CX21 ingest server) | 2–3 weeks | nginx-rtmp or mediamtx on ingest node |
| **D: SIP/PSTN Telephony** | Dial-in and dial-out via Twilio or Vonage SIP trunk. DTMF control. Audio-only participant type. | High | ~€20+/mo (SIP trunk usage) | 4–6 weeks | F08 (audio-only participant routing) — infra-gated |

---

## Option detail

### Option A: E2EE (Recommended first pick)

**What it adds**:
- Key agreement endpoint: `POST /v1/media/sessions/:sessionId/e2ee/keys`
- SFrame header extension on all media tracks
- Client SDK: `media.e2ee.enable()` / `media.e2ee.disable()`

**What it does NOT add**:
- Server-side key storage (server remains zero-knowledge)
- Performance overhead is <1% (SFrame is lightweight)

**Recommendation**: This is the highest-value, lowest-cost option. Zero infra cost. Delivers a strong enterprise differentiator. Can be delivered before F08-F10 infra is provisioned.

---

### Option B: AI Pipeline

**What it adds**:
- Streaming audio tap from SFU to AI worker
- Real-time transcription (Whisper or provider API)
- Content moderation scoring
- Speaker analytics (sentiment, talk-time ratio)
- `GET /v1/media/sessions/:sessionId/ai/transcript`

**Dependencies**: F08 must be live (node routing to send audio to AI worker). F09 (recording) is optional but enables post-session AI processing.

**Note**: Requires a GPU node or external API (OpenAI Whisper API — adds per-minute cost). Latency ~1–3 s for real-time transcription.

---

### Option C: RTMP Ingest

**What it adds**:
- RTMP ingest endpoint on a dedicated server (not the main API)
- OBS/hardware encoder streams are translated to SFU participant tracks
- `POST /v1/media/sessions/:sessionId/ingest-streams` to provision RTMP stream key

**Use case**: Broadcast events where the presenter uses OBS or a hardware switcher.

**Note**: RTMP is unencrypted — use RTMPS (RTMP over TLS) in production.

---

### Option D: SIP/PSTN Telephony

**What it adds**:
- SIP trunk integration (Twilio/Vonage) for dial-in/dial-out
- Audio-only participant type in the SFU
- DTMF commands mapped to participant actions (mute, leave)
- `POST /v1/media/sessions/:sessionId/telephony/dial-out`

**Dependencies**: F08 must be live (audio-only participant needs node placement). SIP trunk credentials required.

---

## Owner decision record

Fill in this section and update `work/tasks/MEDIA-F12.md`:

```
Selected option(s): [ ]  A   [ ]  B   [ ]  C   [ ]  D   [ ]  None for now

Priority order: _______________________________________________

Timeline commitment: ___________________________________________

Notes / constraints: ___________________________________________

Owner signature: ________________________  Date: _______________
```

---

## Impact on other features

| F12 option | Blocks F01-F11? | Blocked by? |
|-----------|-----------------|-------------|
| A: E2EE | No | Nothing |
| B: AI | No | F08 infra, F09 optional |
| C: RTMP | No | Nothing |
| D: SIP | No | F08 infra |

None of the F12 options block F01-F11 delivery. F12 is an independent extension layer.
