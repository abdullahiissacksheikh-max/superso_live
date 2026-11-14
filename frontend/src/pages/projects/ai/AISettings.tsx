import { useState } from 'react';
import { useParams } from 'react-router-dom';
import { sdkEndpoint } from '../../../services/api';

export default function AISettings() {
  const { id: projectId } = useParams<{ id: string }>();
  const [copied, setCopied] = useState(false);

  const chatEndpoint = sdkEndpoint('ai/chat').href;

  const copyEndpoint = () => {
    navigator.clipboard.writeText(chatEndpoint).then(() => {
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    });
  };

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 700 }}>
      <div style={{ marginBottom: 28 }}>
        <h1 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>Settings</h1>
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', margin: '4px 0 0' }}>Integration details and security notes for the AI Gateway.</p>
      </div>

      {/* SDK Integration */}
      <Section title="SDK Integration">
        <InfoRow label="Chat Endpoint">
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <code style={{ fontSize: 'var(--text-xs)', fontFamily: 'monospace', backgroundColor: 'var(--bg-tertiary)', padding: '5px 10px', borderRadius: 'var(--radius-md)', flex: 1, color: 'var(--text-primary)' }}>
              POST {chatEndpoint}
            </code>
            <button onClick={copyEndpoint} style={outlineBtn}>
              {copied ? 'Copied!' : 'Copy'}
            </button>
          </div>
        </InfoRow>
        <InfoRow label="Authentication">
          <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
            Pass your Project API Key in the <code style={{ fontFamily: 'monospace', backgroundColor: 'var(--bg-tertiary)', padding: '1px 5px', borderRadius: 3, fontSize: '0.8em' }}>X-API-Key</code> header.
          </span>
        </InfoRow>
        <InfoRow label="Request Format">
          <pre style={{ margin: 0, padding: '12px 16px', backgroundColor: 'var(--bg-secondary)', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', fontSize: '0.75rem', fontFamily: 'monospace', color: 'var(--text-secondary)', overflowX: 'auto' }}>
{`{
  "model": "gpt-4o",          // optional — uses provider default
  "provider": "openai",        // optional — uses first enabled
  "messages": [
    { "role": "system",    "content": "You are a helpful assistant." },
    { "role": "user",      "content": "Hello!" }
  ]
}`}
          </pre>
        </InfoRow>
      </Section>

      {/* Security */}
      <Section title="Security">
        <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
          {[
            { icon: '🔑', text: 'Provider API keys are encrypted with AES-256-GCM and never returned in API responses.' },
            { icon: '🔒', text: 'External applications only receive completions — they never see provider credentials, internal URLs, or your database.' },
            { icon: '📋', text: 'All requests are logged for auditability, but no credentials are stored in logs.' },
            { icon: '⚡', text: 'Usage limits are enforced server-side before any provider call is made.' },
            { icon: '🛡️', text: 'API key authentication uses constant-time comparison to prevent timing attacks.' },
          ].map((item, i) => (
            <div key={i} style={{ display: 'flex', gap: 12, padding: '12px 16px', backgroundColor: 'var(--bg-secondary)', borderRadius: 'var(--radius-md)' }}>
              <span style={{ fontSize: '1rem' }}>{item.icon}</span>
              <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', lineHeight: 1.5 }}>{item.text}</span>
            </div>
          ))}
        </div>
      </Section>

      {/* Architecture diagram (text-based) */}
      <Section title="Gateway Architecture">
        <pre style={{
          margin: 0, padding: '16px 20px',
          backgroundColor: 'var(--bg-secondary)',
          border: '1px solid var(--border-default)',
          borderRadius: 'var(--radius-md)',
          fontSize: '0.72rem', fontFamily: 'monospace',
          color: 'var(--text-secondary)', lineHeight: 1.7, overflowX: 'auto',
        }}>
{`External App
    │  POST /v1/ai/chat
    │  X-API-Key: <project key>
    │  { model, messages }
    ▼
Superso AI Gateway
    │  Authenticate key
    │  Enforce usage limits
    │  Select provider
    │  Decrypt provider key (AES-256-GCM)
    │  Route request
    ▼
AI Provider (OpenAI / Anthropic / Gemini / …)
    │  Completion response
    ▼
Superso AI Gateway
    │  Log usage (no credentials)
    │  Return completion
    ▼
External App
    { id, model, choices, usage }`}
        </pre>
      </Section>

      {/* Project context */}
      <Section title="Project">
        <InfoRow label="Project ID">
          <code style={{ fontSize: 'var(--text-xs)', fontFamily: 'monospace', backgroundColor: 'var(--bg-tertiary)', padding: '4px 10px', borderRadius: 'var(--radius-md)', color: 'var(--text-primary)' }}>
            {projectId}
          </code>
        </InfoRow>
      </Section>
    </div>
  );
}

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div style={{ marginBottom: 28 }}>
      <h2 style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: '0 0 14px', paddingBottom: 8, borderBottom: '1px solid var(--border-default)' }}>{title}</h2>
      {children}
    </div>
  );
}

function InfoRow({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div style={{ display: 'grid', gridTemplateColumns: '160px 1fr', gap: 16, padding: '10px 0', borderBottom: '1px solid var(--border-default)', alignItems: 'start' }}>
      <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', paddingTop: 2 }}>{label}</span>
      <div>{children}</div>
    </div>
  );
}

const outlineBtn: React.CSSProperties = {
  height: 30, padding: '0 12px',
  backgroundColor: 'transparent', color: 'var(--text-secondary)',
  border: '1px solid var(--border-default)', borderRadius: 'var(--radius-md)',
  fontSize: 'var(--text-xs)', cursor: 'pointer', whiteSpace: 'nowrap',
};
