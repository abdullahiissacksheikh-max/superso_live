import { useEffect, useState, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import * as aiService from '../../../services/ai.service';
import type { AIProvider, SaveProviderRequest, AIProviderName } from '../../../services/ai.service';

const PROVIDER_LIST: AIProviderName[] = [
  'openai', 'anthropic', 'gemini', 'xai', 'deepseek', 'openrouter', 'ollama', 'custom',
];

const emptyForm = (name: AIProviderName): SaveProviderRequest => ({
  provider_name: name,
  enabled: true,
  api_key: '',
  base_url: '',
  org_id: '',
  project_field: '',
  default_model: aiService.DEFAULT_MODELS[name]?.[0] ?? '',
  temperature: 0.7,
  max_tokens: 4096,
  timeout_seconds: 30,
  retry_count: 3,
  streaming_enabled: false,
});

export default function AIProviders() {
  const { id: projectId } = useParams<{ id: string }>();

  const [providers, setProviders] = useState<AIProvider[]>([]);
  const [loading, setLoading] = useState(true);
  const [panel, setPanel] = useState<{ open: boolean; name: AIProviderName | null }>({ open: false, name: null });
  const [form, setForm] = useState<SaveProviderRequest | null>(null);
  const [saving, setSaving] = useState(false);
  const [testing, setTesting] = useState<string | null>(null);
  const [testResult, setTestResult] = useState<{ name: string; ok: boolean; msg: string } | null>(null);
  const [err, setErr] = useState<string | null>(null);

  const load = useCallback(() => {
    if (!projectId) return;
    setLoading(true);
    aiService.listProviders(projectId)
      .then(r => setProviders(r.data?.data ?? []))
      .catch(() => {})
      .finally(() => setLoading(false));
  }, [projectId]);

  useEffect(() => { load(); }, [load]);

  const openPanel = (name: AIProviderName) => {
    const existing = providers.find(p => p.provider_name === name);
    if (existing) {
      setForm({
        provider_name: name,
        enabled: existing.enabled,
        api_key: '',
        base_url: existing.base_url,
        org_id: existing.org_id,
        project_field: existing.project_field,
        default_model: existing.default_model,
        temperature: existing.temperature,
        max_tokens: existing.max_tokens,
        timeout_seconds: existing.timeout_seconds,
        retry_count: existing.retry_count,
        streaming_enabled: existing.streaming_enabled,
      });
    } else {
      setForm(emptyForm(name));
    }
    setErr(null);
    setTestResult(null);
    setPanel({ open: true, name });
  };

  const closePanel = () => {
    setPanel({ open: false, name: null });
    setForm(null);
    setErr(null);
    setTestResult(null);
  };

  const save = async () => {
    if (!projectId || !form) return;
    setSaving(true);
    setErr(null);
    try {
      await aiService.saveProvider(projectId, form);
      load();
      closePanel();
    } catch (e: any) {
      setErr(e?.response?.data?.error ?? 'Save failed');
    } finally {
      setSaving(false);
    }
  };

  const toggleStatus = async (p: AIProvider) => {
    if (!projectId) return;
    try {
      await aiService.updateProviderStatus(projectId, p.provider_name, !p.enabled);
      load();
    } catch {}
  };

  const deleteProvider = async (p: AIProvider) => {
    if (!projectId || !confirm(`Delete ${aiService.PROVIDER_LABELS[p.provider_name]}? This cannot be undone.`)) return;
    try {
      await aiService.deleteProvider(projectId, p.provider_name);
      load();
    } catch {}
  };

  const testConnection = async (name: string) => {
    if (!projectId) return;
    setTesting(name);
    setTestResult(null);
    try {
      const r = await aiService.testProvider(projectId, name);
      const d = r.data?.data;
      setTestResult({ name, ok: d?.healthy ?? false, msg: d?.message ?? 'Connection tested' });
    } catch (e: any) {
      setTestResult({ name, ok: false, msg: e?.response?.data?.error ?? 'Test failed' });
    } finally {
      setTesting(null);
      load();
    }
  };

  const set = (key: keyof SaveProviderRequest, val: any) => {
    setForm(prev => prev ? { ...prev, [key]: val } : prev);
  };

  const existing = (name: AIProviderName) => providers.find(p => p.provider_name === name);

  const requiresKey = (name: AIProviderName | null) => name !== 'ollama';
  const requiresBaseURL = (name: AIProviderName | null) => name === 'ollama' || name === 'custom';

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 1100 }}>
      <div style={{ marginBottom: 28 }}>
        <h1 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>Providers</h1>
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', margin: '4px 0 0' }}>Configure AI providers. API keys are encrypted at rest and never exposed.</p>
      </div>

      {loading ? <LoadingSkeleton /> : (
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(320px, 1fr))', gap: 16 }}>
          {PROVIDER_LIST.map(name => {
            const p = existing(name);
            const color = aiService.PROVIDER_COLORS[name];
            const label = aiService.PROVIDER_LABELS[name];
            const healthColor = p?.health_status === 'healthy' ? '#16a34a' : p?.health_status === 'unhealthy' ? '#dc2626' : 'var(--text-tertiary)';

            return (
              <div key={name} style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: '20px', display: 'flex', flexDirection: 'column', gap: 12 }}>
                {/* Header */}
                <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                  <div style={{ width: 36, height: 36, borderRadius: 'var(--radius-md)', backgroundColor: color + '22', display: 'flex', alignItems: 'center', justifyContent: 'center', flexShrink: 0 }}>
                    <span style={{ fontSize: '0.9rem', fontWeight: 'var(--font-bold)', color }}>{label[0]}</span>
                  </div>
                  <div style={{ flex: 1 }}>
                    <p style={{ margin: 0, fontWeight: 'var(--font-medium)', fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>{label}</p>
                    {p && (
                      <p style={{ margin: 0, fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{p.default_model}</p>
                    )}
                  </div>
                  {p && (
                    <StatusDot enabled={p.enabled} />
                  )}
                </div>

                {/* Status row */}
                {p ? (
                  <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
                    <span>Health: <span style={{ color: healthColor }}>{p.health_status}</span></span>
                    <span>{p.has_api_key ? '🔑 Key set' : '⚠ No key'}</span>
                    {p.last_latency_ms > 0 && <span>{p.last_latency_ms}ms</span>}
                  </div>
                ) : (
                  <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', margin: 0 }}>Not configured</p>
                )}

                {/* Test result */}
                {testResult?.name === name && (
                  <div style={{ padding: '8px 12px', borderRadius: 'var(--radius-md)', backgroundColor: testResult.ok ? '#16a34a11' : '#dc262611', border: `1px solid ${testResult.ok ? '#16a34a44' : '#dc262644'}`, fontSize: 'var(--text-xs)', color: testResult.ok ? '#16a34a' : '#dc2626' }}>
                    {testResult.ok ? '✓' : '✗'} {testResult.msg}
                  </div>
                )}

                {/* Actions */}
                <div style={{ display: 'flex', gap: 8, marginTop: 'auto' }}>
                  <button onClick={() => openPanel(name)} style={outlineBtn}>{p ? 'Configure' : 'Add'}</button>
                  {p && (
                    <>
                      <button
                        onClick={() => testConnection(name)}
                        disabled={testing === name}
                        style={{ ...outlineBtn, opacity: testing === name ? 0.6 : 1 }}
                      >
                        {testing === name ? 'Testing…' : 'Test'}
                      </button>
                      <button onClick={() => toggleStatus(p)} style={outlineBtn}>
                        {p.enabled ? 'Disable' : 'Enable'}
                      </button>
                      <button onClick={() => deleteProvider(p)} style={{ ...outlineBtn, color: '#dc2626', borderColor: '#dc262644' }}>
                        Delete
                      </button>
                    </>
                  )}
                </div>
              </div>
            );
          })}
        </div>
      )}

      {/* Slide-in panel */}
      {panel.open && form && panel.name && (
        <>
          <div onClick={closePanel} style={{ position: 'fixed', inset: 0, backgroundColor: 'rgba(0,0,0,0.4)', zIndex: 40 }} />
          <div style={{
            position: 'fixed', top: 0, right: 0, bottom: 0, width: 480,
            backgroundColor: 'var(--bg-primary)', borderLeft: '1px solid var(--border-default)',
            zIndex: 50, overflowY: 'auto', padding: '28px 28px 100px',
          }}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 24 }}>
              <h2 style={{ margin: 0, fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
                {aiService.PROVIDER_LABELS[panel.name]}
              </h2>
              <button onClick={closePanel} style={{ background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-tertiary)', fontSize: '1.2rem', lineHeight: 1 }}>✕</button>
            </div>

            <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
              {requiresKey(panel.name) && (
                <Field label={`API Key${existing(panel.name) ? ' (leave blank to keep existing)' : ''}`}>
                  <input
                    type="password"
                    value={form.api_key ?? ''}
                    onChange={e => set('api_key', e.target.value)}
                    placeholder={existing(panel.name) ? '••••••••' : 'sk-...'}
                    style={inputStyle}
                  />
                </Field>
              )}

              {requiresBaseURL(panel.name) && (
                <Field label="Base URL" required>
                  <input
                    value={form.base_url ?? ''}
                    onChange={e => set('base_url', e.target.value)}
                    placeholder={panel.name === 'ollama' ? 'http://localhost:11434' : 'https://your-endpoint.com/v1'}
                    style={inputStyle}
                  />
                </Field>
              )}

              {panel.name === 'openai' && (
                <>
                  <Field label="Organization ID (optional)">
                    <input value={form.org_id ?? ''} onChange={e => set('org_id', e.target.value)} placeholder="org-..." style={inputStyle} />
                  </Field>
                  <Field label="Project ID (optional)">
                    <input value={form.project_field ?? ''} onChange={e => set('project_field', e.target.value)} placeholder="proj_..." style={inputStyle} />
                  </Field>
                </>
              )}

              <Field label="Default Model">
                {aiService.DEFAULT_MODELS[panel.name]?.length > 0 ? (
                  <select value={form.default_model} onChange={e => set('default_model', e.target.value)} style={inputStyle}>
                    {aiService.DEFAULT_MODELS[panel.name].map(m => (
                      <option key={m} value={m}>{m}</option>
                    ))}
                  </select>
                ) : (
                  <input value={form.default_model} onChange={e => set('default_model', e.target.value)} placeholder="Enter model name" style={inputStyle} />
                )}
              </Field>

              <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16 }}>
                <Field label="Temperature">
                  <input type="number" min={0} max={2} step={0.1} value={form.temperature} onChange={e => set('temperature', parseFloat(e.target.value))} style={inputStyle} />
                </Field>
                <Field label="Max Tokens">
                  <input type="number" min={1} value={form.max_tokens} onChange={e => set('max_tokens', parseInt(e.target.value, 10))} style={inputStyle} />
                </Field>
                <Field label="Timeout (s)">
                  <input type="number" min={1} value={form.timeout_seconds} onChange={e => set('timeout_seconds', parseInt(e.target.value, 10))} style={inputStyle} />
                </Field>
                <Field label="Retry Count">
                  <input type="number" min={0} max={10} value={form.retry_count} onChange={e => set('retry_count', parseInt(e.target.value, 10))} style={inputStyle} />
                </Field>
              </div>

              <div style={{ display: 'flex', gap: 16 }}>
                <label style={{ display: 'flex', alignItems: 'center', gap: 8, cursor: 'pointer', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
                  <input type="checkbox" checked={form.enabled} onChange={e => set('enabled', e.target.checked)} />
                  Enabled
                </label>
                <label style={{ display: 'flex', alignItems: 'center', gap: 8, cursor: 'pointer', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
                  <input type="checkbox" checked={form.streaming_enabled} onChange={e => set('streaming_enabled', e.target.checked)} />
                  Streaming
                </label>
              </div>

              {err && (
                <div style={{ padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: '#dc262611', border: '1px solid #dc262644', fontSize: 'var(--text-sm)', color: '#dc2626' }}>
                  {err}
                </div>
              )}

              <div style={{ display: 'flex', gap: 10, paddingTop: 8 }}>
                <button onClick={save} disabled={saving} style={{ ...primaryBtn, opacity: saving ? 0.6 : 1 }}>
                  {saving ? 'Saving…' : 'Save Provider'}
                </button>
                <button onClick={closePanel} style={outlineBtn}>Cancel</button>
              </div>
            </div>
          </div>
        </>
      )}
    </div>
  );
}

function Field({ label, required, children }: { label: string; required?: boolean; children: React.ReactNode }) {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
      <label style={{ fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)', letterSpacing: '0.02em' }}>
        {label}{required && <span style={{ color: '#dc2626', marginLeft: 2 }}>*</span>}
      </label>
      {children}
    </div>
  );
}

function StatusDot({ enabled }: { enabled: boolean }) {
  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 5 }}>
      <span style={{ width: 6, height: 6, borderRadius: '50%', backgroundColor: enabled ? '#16a34a' : 'var(--text-tertiary)', display: 'inline-block' }} />
      <span style={{ fontSize: 'var(--text-xs)', color: enabled ? '#16a34a' : 'var(--text-tertiary)' }}>{enabled ? 'On' : 'Off'}</span>
    </div>
  );
}

function LoadingSkeleton() {
  return (
    <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(320px, 1fr))', gap: 16 }}>
      {Array.from({ length: 6 }).map((_, i) => (
        <div key={i} style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: 20, height: 160 }}>
          <div style={{ height: 14, width: '60%', backgroundColor: 'var(--bg-tertiary)', borderRadius: 4, marginBottom: 12 }} />
          <div style={{ height: 10, width: '40%', backgroundColor: 'var(--bg-tertiary)', borderRadius: 4 }} />
        </div>
      ))}
    </div>
  );
}

const inputStyle: React.CSSProperties = {
  height: 36, padding: '0 12px', width: '100%',
  border: '1px solid var(--border-default)', borderRadius: 'var(--radius-md)',
  backgroundColor: 'var(--bg-primary)', color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)', outline: 'none', boxSizing: 'border-box',
};

const primaryBtn: React.CSSProperties = {
  height: 36, padding: '0 18px',
  backgroundColor: 'var(--text-primary)', color: 'var(--bg-primary)',
  border: 'none', borderRadius: 'var(--radius-md)',
  fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', cursor: 'pointer',
};

const outlineBtn: React.CSSProperties = {
  height: 36, padding: '0 14px',
  backgroundColor: 'transparent', color: 'var(--text-secondary)',
  border: '1px solid var(--border-default)', borderRadius: 'var(--radius-md)',
  fontSize: 'var(--text-sm)', cursor: 'pointer',
};
