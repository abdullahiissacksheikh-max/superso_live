import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import * as aiService from '../../../services/ai.service';
import type { AIProvider, AIProviderName } from '../../../services/ai.service';

export default function AIModels() {
  const { id: projectId } = useParams<{ id: string }>();
  const [providers, setProviders] = useState<AIProvider[]>([]);
  const [modelsByProvider, setModelsByProvider] = useState<Record<string, string[]>>({});
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!projectId) return;
    aiService.listProviders(projectId).then(async r => {
      const ps = r.data?.data ?? [];
      setProviders(ps);

      // Fetch model lists for each enabled provider
      const results = await Promise.allSettled(
        ps.filter(p => p.enabled).map(p =>
          aiService.getProviderModels(projectId, p.provider_name)
            .then(mr => ({ name: p.provider_name, models: mr.data?.data ?? [] }))
        )
      );

      const map: Record<string, string[]> = {};
      results.forEach(r => {
        if (r.status === 'fulfilled') {
          map[r.value.name] = r.value.models;
        }
      });

      // Fall back to static defaults for providers without a model API
      ps.forEach(p => {
        if (!map[p.provider_name]) {
          map[p.provider_name] = aiService.DEFAULT_MODELS[p.provider_name as AIProviderName] ?? [];
        }
      });

      setModelsByProvider(map);
    }).catch(() => {}).finally(() => setLoading(false));
  }, [projectId]);

  if (loading) {
    return (
      <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)' }}>
        {[1,2,3].map(i => <div key={i} style={{ height: 100, backgroundColor: 'var(--bg-tertiary)', borderRadius: 'var(--radius-lg)', marginBottom: 16 }} />)}
      </div>
    );
  }

  if (providers.length === 0) {
    return (
      <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)' }}>
        <EmptyState message="No providers configured. Add a provider first to see its available models." />
      </div>
    );
  }

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 900 }}>
      <div style={{ marginBottom: 28 }}>
        <h1 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>Models</h1>
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', margin: '4px 0 0' }}>Available models per configured provider.</p>
      </div>

      <div style={{ display: 'flex', flexDirection: 'column', gap: 20 }}>
        {providers.map(p => {
          const models = modelsByProvider[p.provider_name] ?? [];
          const color = aiService.PROVIDER_COLORS[p.provider_name as AIProviderName];
          const label = aiService.PROVIDER_LABELS[p.provider_name as AIProviderName];

          return (
            <div key={p.provider_name} style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden' }}>
              {/* Provider header */}
              <div style={{ padding: '14px 20px', backgroundColor: 'var(--bg-secondary)', display: 'flex', alignItems: 'center', gap: 10, borderBottom: '1px solid var(--border-default)' }}>
                <div style={{ width: 28, height: 28, borderRadius: 'var(--radius-md)', backgroundColor: color + '22', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
                  <span style={{ fontSize: '0.75rem', fontWeight: 'var(--font-bold)', color }}>{label[0]}</span>
                </div>
                <div style={{ flex: 1 }}>
                  <span style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>{label}</span>
                  {p.default_model && (
                    <span style={{ marginLeft: 10, fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>default: {p.default_model}</span>
                  )}
                </div>
                <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                  <span style={{ width: 6, height: 6, borderRadius: '50%', backgroundColor: p.enabled ? '#16a34a' : 'var(--text-tertiary)', display: 'inline-block' }} />
                  <span style={{ fontSize: 'var(--text-xs)', color: p.enabled ? '#16a34a' : 'var(--text-tertiary)' }}>{p.enabled ? 'Enabled' : 'Disabled'}</span>
                </div>
              </div>

              {/* Models grid */}
              {models.length > 0 ? (
                <div style={{ padding: '16px 20px', display: 'flex', flexWrap: 'wrap', gap: 8 }}>
                  {models.map(m => (
                    <ModelChip key={m} model={m} isDefault={m === p.default_model} providerColor={color} />
                  ))}
                </div>
              ) : (
                <div style={{ padding: '16px 20px', fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>
                  {p.provider_name === 'custom'
                    ? 'Enter a custom model name when making API requests.'
                    : 'Could not fetch model list — using provider defaults.'}
                </div>
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
}

function ModelChip({ model, isDefault, providerColor }: { model: string; isDefault: boolean; providerColor: string }) {
  return (
    <div style={{
      padding: '4px 12px', borderRadius: 'var(--radius-full)',
      border: isDefault ? `1px solid ${providerColor}66` : '1px solid var(--border-default)',
      backgroundColor: isDefault ? providerColor + '11' : 'transparent',
      fontSize: 'var(--text-xs)', color: isDefault ? providerColor : 'var(--text-secondary)',
      fontFamily: 'monospace',
    }}>
      {model}{isDefault && <span style={{ marginLeft: 5, fontSize: '0.65rem', opacity: 0.7 }}>default</span>}
    </div>
  );
}

function EmptyState({ message }: { message: string }) {
  return (
    <div style={{ padding: '48px', textAlign: 'center', border: '1px dashed var(--border-default)', borderRadius: 'var(--radius-lg)' }}>
      <p style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)', margin: 0 }}>{message}</p>
    </div>
  );
}
