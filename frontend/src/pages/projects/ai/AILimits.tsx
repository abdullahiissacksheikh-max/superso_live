import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import * as aiService from '../../../services/ai.service';
import type { SaveLimitsRequest } from '../../../services/ai.service';

const ZERO_LIMITS: SaveLimitsRequest = {
  daily_token_limit: 0,
  weekly_token_limit: 0,
  monthly_token_limit: 0,
  request_limit: 0,
  streaming_limit: 0,
  image_limit: 0,
  audio_limit: 0,
  embedding_limit: 0,
};

const LIMIT_FIELDS: { key: keyof SaveLimitsRequest; label: string; description: string }[] = [
  { key: 'daily_token_limit',    label: 'Daily Token Limit',    description: 'Max tokens per day (0 = unlimited)' },
  { key: 'weekly_token_limit',   label: 'Weekly Token Limit',   description: 'Max tokens per week (0 = unlimited)' },
  { key: 'monthly_token_limit',  label: 'Monthly Token Limit',  description: 'Max tokens per month (0 = unlimited)' },
  { key: 'request_limit',        label: 'Daily Request Limit',  description: 'Max requests per day (0 = unlimited)' },
  { key: 'streaming_limit',      label: 'Streaming Limit',      description: 'Max streaming requests per day (0 = unlimited)' },
  { key: 'image_limit',          label: 'Image Limit',          description: 'Max image generation requests per day (0 = unlimited)' },
  { key: 'audio_limit',          label: 'Audio Limit',          description: 'Max audio requests per day (0 = unlimited)' },
  { key: 'embedding_limit',      label: 'Embedding Limit',      description: 'Max embedding requests per day (0 = unlimited)' },
];

export default function AILimits() {
  const { id: projectId } = useParams<{ id: string }>();

  const [form, setForm] = useState<SaveLimitsRequest>(ZERO_LIMITS);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [success, setSuccess] = useState(false);
  const [err, setErr] = useState<string | null>(null);

  useEffect(() => {
    if (!projectId) return;
    aiService.getLimits(projectId)
      .then(r => {
        const d = r.data?.data;
        if (d) {
          setForm({
            daily_token_limit:   d.daily_token_limit,
            weekly_token_limit:  d.weekly_token_limit,
            monthly_token_limit: d.monthly_token_limit,
            request_limit:       d.request_limit,
            streaming_limit:     d.streaming_limit,
            image_limit:         d.image_limit,
            audio_limit:         d.audio_limit,
            embedding_limit:     d.embedding_limit,
          });
        }
      })
      .catch(() => {})
      .finally(() => setLoading(false));
  }, [projectId]);

  const set = (key: keyof SaveLimitsRequest, val: string) => {
    const n = parseInt(val, 10);
    setForm(prev => ({ ...prev, [key]: isNaN(n) ? 0 : Math.max(0, n) }));
    setSuccess(false);
    setErr(null);
  };

  const save = async () => {
    if (!projectId) return;
    setSaving(true);
    setErr(null);
    setSuccess(false);
    try {
      await aiService.saveLimits(projectId, form);
      setSuccess(true);
    } catch (e: any) {
      setErr(e?.response?.data?.error ?? 'Save failed');
    } finally {
      setSaving(false);
    }
  };

  const resetAll = () => {
    setForm(ZERO_LIMITS);
    setSuccess(false);
    setErr(null);
  };

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 700 }}>
      <div style={{ marginBottom: 28 }}>
        <h1 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>Usage Limits</h1>
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', margin: '4px 0 0' }}>
          Set per-project AI usage caps. Limits are enforced server-side before calling any provider. Set to 0 for unlimited.
        </p>
      </div>

      {loading ? (
        <LoadingSkeleton />
      ) : (
        <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden' }}>
          {LIMIT_FIELDS.map((f, i) => (
            <div key={f.key} style={{
              display: 'grid', gridTemplateColumns: '1fr 180px',
              alignItems: 'center', gap: 20,
              padding: '16px 20px',
              borderBottom: i < LIMIT_FIELDS.length - 1 ? '1px solid var(--border-default)' : 'none',
            }}>
              <div>
                <p style={{ margin: 0, fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)' }}>{f.label}</p>
                <p style={{ margin: '2px 0 0', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{f.description}</p>
              </div>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                <input
                  type="number"
                  min={0}
                  value={form[f.key]}
                  onChange={e => set(f.key, e.target.value)}
                  style={{
                    height: 34, padding: '0 10px', flex: 1,
                    border: '1px solid var(--border-default)', borderRadius: 'var(--radius-md)',
                    backgroundColor: 'var(--bg-primary)', color: 'var(--text-primary)',
                    fontSize: 'var(--text-sm)', outline: 'none', textAlign: 'right', boxSizing: 'border-box',
                  }}
                />
                {form[f.key] === 0 && (
                  <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', whiteSpace: 'nowrap' }}>∞ unlimited</span>
                )}
              </div>
            </div>
          ))}
        </div>
      )}

      {/* Feedback */}
      {success && (
        <div style={{ marginTop: 16, padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: '#16a34a11', border: '1px solid #16a34a44', fontSize: 'var(--text-sm)', color: '#16a34a' }}>
          ✓ Limits saved successfully.
        </div>
      )}
      {err && (
        <div style={{ marginTop: 16, padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: '#dc262611', border: '1px solid #dc262644', fontSize: 'var(--text-sm)', color: '#dc2626' }}>
          {err}
        </div>
      )}

      {/* Actions */}
      <div style={{ display: 'flex', gap: 10, marginTop: 20 }}>
        <button onClick={save} disabled={saving || loading} style={{ ...primaryBtn, opacity: saving || loading ? 0.6 : 1 }}>
          {saving ? 'Saving…' : 'Save Limits'}
        </button>
        <button onClick={resetAll} style={outlineBtn}>
          Reset to Unlimited
        </button>
      </div>
    </div>
  );
}

function LoadingSkeleton() {
  return (
    <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden' }}>
      {Array.from({ length: 8 }).map((_, i) => (
        <div key={i} style={{ padding: '16px 20px', borderBottom: i < 7 ? '1px solid var(--border-default)' : 'none', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <div>
            <div style={{ height: 12, width: 140, backgroundColor: 'var(--bg-tertiary)', borderRadius: 4, marginBottom: 6 }} />
            <div style={{ height: 10, width: 200, backgroundColor: 'var(--bg-tertiary)', borderRadius: 4 }} />
          </div>
          <div style={{ height: 34, width: 110, backgroundColor: 'var(--bg-tertiary)', borderRadius: 'var(--radius-md)' }} />
        </div>
      ))}
    </div>
  );
}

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
