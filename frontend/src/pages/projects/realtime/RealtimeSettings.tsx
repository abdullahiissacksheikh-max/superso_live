import { useState, useEffect } from 'react';
import { useParams } from 'react-router-dom';
import { realtimeService, type RealtimeSettings, type UpdateSettingsPayload } from '../../../services/realtime.service';

export default function RealtimeSettingsPage() {
  const { id } = useParams<{ id: string }>();
  const [settings, setSettings] = useState<RealtimeSettings | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState(false);

  // Local editable state
  const [form, setForm] = useState<UpdateSettingsPayload>({});

  useEffect(() => {
    if (!id) return;
    realtimeService.getSettings(id)
      .then((s) => { setSettings(s); initForm(s); })
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load settings'))
      .finally(() => setLoading(false));
  }, [id]);

  function initForm(s: RealtimeSettings) {
    setForm({
      enabled: s.enabled,
      max_connections: s.max_connections,
      max_channels: s.max_channels,
      max_subscribers_per_channel: s.max_subscribers_per_channel,
      heartbeat_interval_sec: s.heartbeat_interval_sec,
      connection_timeout_sec: s.connection_timeout_sec,
      presence_enabled: s.presence_enabled,
      broadcast_enabled: s.broadcast_enabled,
      offline_queue_enabled: s.offline_queue_enabled,
      offline_queue_ttl_sec: s.offline_queue_ttl_sec,
      max_message_size_kb: s.max_message_size_kb,
      rate_limit_per_sec: s.rate_limit_per_sec,
      reconnect_enabled: s.reconnect_enabled,
      reconnect_max_attempts: s.reconnect_max_attempts,
      reconnect_interval_sec: s.reconnect_interval_sec,
      audit_enabled: s.audit_enabled,
    });
  }

  const handleSave = async () => {
    if (!id) return;
    setSaving(true);
    setError(null);
    setSuccess(false);
    try {
      const updated = await realtimeService.updateSettings(id, form);
      setSettings(updated);
      setSuccess(true);
      setTimeout(() => setSuccess(false), 3000);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to save settings');
    } finally {
      setSaving(false);
    }
  };

  const set = <K extends keyof UpdateSettingsPayload>(key: K, value: UpdateSettingsPayload[K]) => {
    setForm((prev) => ({ ...prev, [key]: value }));
  };

  if (loading) return <Loading />;

  return (
    <div style={{ padding: 32, maxWidth: 640 }}>
      <div style={{ marginBottom: 28 }}>
        <h2 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>
          Realtime Settings
        </h2>
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginTop: 4 }}>
          Configure the realtime engine for this project. Changes take effect immediately.
        </p>
      </div>

      {error && <Banner variant="error" message={error} onClose={() => setError(null)} />}
      {success && <Banner variant="success" message="Settings saved successfully." onClose={() => setSuccess(false)} />}

      {/* General */}
      <Section title="General">
        <Toggle label="Enable Realtime" description="Allow SDK clients to connect via WebSocket." value={form.enabled ?? true} onChange={(v) => set('enabled', v)} />
        <Toggle label="Presence" description="Track user online/offline status in channels." value={form.presence_enabled ?? true} onChange={(v) => set('presence_enabled', v)} />
        <Toggle label="Broadcast" description="Allow SDK clients to publish custom events." value={form.broadcast_enabled ?? true} onChange={(v) => set('broadcast_enabled', v)} />
        <Toggle label="Audit Logging" description="Record connection and subscription events." value={form.audit_enabled ?? true} onChange={(v) => set('audit_enabled', v)} />
      </Section>

      {/* Limits */}
      <Section title="Limits">
        <NumberField label="Max Connections" hint="0 = unlimited" value={form.max_connections ?? 0} onChange={(v) => set('max_connections', v)} min={0} />
        <NumberField label="Max Channels" hint="0 = unlimited" value={form.max_channels ?? 0} onChange={(v) => set('max_channels', v)} min={0} />
        <NumberField label="Max Subscribers Per Channel" hint="0 = unlimited" value={form.max_subscribers_per_channel ?? 0} onChange={(v) => set('max_subscribers_per_channel', v)} min={0} />
        <NumberField label="Max Message Size (KB)" hint="Maximum inbound message size" value={form.max_message_size_kb ?? 256} onChange={(v) => set('max_message_size_kb', v)} min={1} />
        <NumberField label="Rate Limit (msg/sec)" hint="0 = unlimited" value={form.rate_limit_per_sec ?? 0} onChange={(v) => set('rate_limit_per_sec', v)} min={0} />
      </Section>

      {/* Connection */}
      <Section title="Connection">
        <NumberField label="Heartbeat Interval (sec)" hint="Ping interval to detect dead connections" value={form.heartbeat_interval_sec ?? 30} onChange={(v) => set('heartbeat_interval_sec', v)} min={5} />
        <NumberField label="Connection Timeout (sec)" hint="Idle connection timeout" value={form.connection_timeout_sec ?? 300} onChange={(v) => set('connection_timeout_sec', v)} min={30} />
      </Section>

      {/* Reconnect */}
      <Section title="Reconnect">
        <Toggle label="Auto Reconnect" description="Clients automatically reconnect on disconnect." value={form.reconnect_enabled ?? true} onChange={(v) => set('reconnect_enabled', v)} />
        <NumberField label="Max Reconnect Attempts" hint="0 = unlimited" value={form.reconnect_max_attempts ?? 10} onChange={(v) => set('reconnect_max_attempts', v)} min={0} />
        <NumberField label="Reconnect Interval (sec)" hint="Base interval between reconnect attempts" value={form.reconnect_interval_sec ?? 1} onChange={(v) => set('reconnect_interval_sec', v)} min={1} />
      </Section>

      {/* Offline Queue */}
      <Section title="Offline Queue">
        <Toggle label="Offline Queue" description="Buffer missed events for reconnecting clients." value={form.offline_queue_enabled ?? false} onChange={(v) => set('offline_queue_enabled', v)} />
        <NumberField label="Queue TTL (sec)" hint="How long to retain queued events" value={form.offline_queue_ttl_sec ?? 300} onChange={(v) => set('offline_queue_ttl_sec', v)} min={30} />
      </Section>

      {/* Save */}
      <div style={{ marginTop: 24, display: 'flex', gap: 10 }}>
        <button onClick={handleSave} disabled={saving} style={{
          height: 36, padding: '0 20px', borderRadius: 'var(--radius-md)',
          border: 'none', backgroundColor: 'var(--accent)', color: 'var(--text-on-accent)',
          fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', cursor: saving ? 'default' : 'pointer',
          opacity: saving ? 0.7 : 1,
        }}>
          {saving ? 'Saving…' : 'Save Settings'}
        </button>
        {settings && (
          <button onClick={() => initForm(settings)} disabled={saving} style={{
            height: 36, padding: '0 16px', borderRadius: 'var(--radius-md)',
            border: '1px solid var(--border-default)', backgroundColor: 'transparent',
            color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer',
          }}>
            Reset
          </button>
        )}
      </div>
    </div>
  );
}

// ── Sub-components ────────────────────────────────────────────────────────────

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div style={{ marginBottom: 28 }}>
      <h3 style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.06em', margin: '0 0 12px' }}>
        {title}
      </h3>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
        {children}
      </div>
    </div>
  );
}

function Toggle({ label, description, value, onChange }: { label: string; description: string; value: boolean; onChange: (v: boolean) => void }) {
  return (
    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '12px 16px', borderRadius: 'var(--radius-lg)', border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-secondary)' }}>
      <div>
        <p style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)', margin: 0 }}>{label}</p>
        <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', margin: '2px 0 0' }}>{description}</p>
      </div>
      <button
        onClick={() => onChange(!value)}
        style={{
          width: 40, height: 22, borderRadius: 'var(--radius-full)', border: 'none',
          backgroundColor: value ? 'var(--accent)' : 'var(--bg-tertiary)',
          cursor: 'pointer', position: 'relative', flexShrink: 0, transition: 'background-color 0.2s',
        }}
      >
        <span style={{
          position: 'absolute', top: 2, left: value ? 20 : 2,
          width: 18, height: 18, borderRadius: '50%', backgroundColor: '#fff',
          transition: 'left 0.2s', boxShadow: '0 1px 3px rgba(0,0,0,0.2)',
        }} />
      </button>
    </div>
  );
}

function NumberField({ label, hint, value, onChange, min }: { label: string; hint: string; value: number; onChange: (v: number) => void; min?: number }) {
  return (
    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '12px 16px', borderRadius: 'var(--radius-lg)', border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-secondary)' }}>
      <div>
        <p style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)', margin: 0 }}>{label}</p>
        <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', margin: '2px 0 0' }}>{hint}</p>
      </div>
      <input
        type="number"
        value={value}
        min={min ?? 0}
        onChange={(e) => onChange(parseInt(e.target.value, 10) || 0)}
        style={{
          width: 80, height: 32, padding: '0 8px', borderRadius: 'var(--radius-md)',
          border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-primary)',
          color: 'var(--text-primary)', fontSize: 'var(--text-sm)', textAlign: 'right', outline: 'none',
        }}
      />
    </div>
  );
}

function Banner({ variant, message, onClose }: { variant: 'error' | 'success'; message: string; onClose: () => void }) {
  const colors = {
    error:   { color: '#dc2626', bg: 'rgba(220,38,38,0.08)', border: 'rgba(220,38,38,0.2)' },
    success: { color: '#16a34a', bg: 'rgba(22,163,74,0.08)', border: 'rgba(22,163,74,0.2)' },
  }[variant];
  return (
    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '10px 14px', borderRadius: 'var(--radius-md)', border: `1px solid ${colors.border}`, backgroundColor: colors.bg, marginBottom: 20 }}>
      <span style={{ fontSize: 'var(--text-sm)', color: colors.color }}>{message}</span>
      <button onClick={onClose} style={{ background: 'none', border: 'none', color: colors.color, cursor: 'pointer', fontSize: 16, lineHeight: 1 }}>×</button>
    </div>
  );
}

function Loading() {
  return (
    <div style={{ padding: 32, display: 'flex', alignItems: 'center', gap: 10 }}>
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--text-tertiary)" strokeWidth="2" style={{ animation: 'spin 0.7s linear infinite' }}>
        <style>{`@keyframes spin{to{transform:rotate(360deg)}}`}</style>
        <path d="M12 2v4M12 18v4M4.93 4.93l2.83 2.83M16.24 16.24l2.83 2.83M2 12h4M18 12h4M4.93 19.07l2.83-2.83M16.24 7.76l2.83-2.83" />
      </svg>
      <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>Loading settings…</span>
    </div>
  );
}
