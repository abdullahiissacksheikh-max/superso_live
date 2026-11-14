import { useState } from 'react';
import { useParams } from 'react-router-dom';
import {
  broadcastNotification,
  type NotificationChannel,
  type BroadcastRequest,
  type BroadcastTargetMode,
} from '../../../services/notification.service';

// ─── Constants ────────────────────────────────────────────────────────────────

const CHANNELS: NotificationChannel[] = ['inapp', 'push', 'email', 'sms'];
const CHANNEL_LABELS: Record<string, string> = {
  inapp: 'IN-APP',
  push:  'PUSH',
  email: 'EMAIL',
  sms:   'SMS',
};

interface ModeOption {
  value: BroadcastTargetMode;
  label: string;
  description: string;
}

const TARGET_MODES: ModeOption[] = [
  {
    value:       'device_users',
    label:       'All Users (Devices)',
    description: 'Broadcast to users with registered notification devices.',
  },
  {
    value:       'auth_users',
    label:       'All Users (Auth)',
    description: 'Broadcast to every authenticated user. Recipients resolved from the Auth module.',
  },
  {
    value:       'selected_users',
    label:       'Selected Users',
    description: 'Broadcast only to the recipient IDs you specify below.',
  },
];

// ─── Component ────────────────────────────────────────────────────────────────

export default function NotificationBroadcast() {
  const { id: projectId } = useParams<{ id: string }>();

  const [targetMode,   setTargetMode]   = useState<BroadcastTargetMode>('device_users');
  const [channel,      setChannel]      = useState<NotificationChannel>('inapp');
  const [templateId,   setTemplateId]   = useState('');
  const [subject,      setSubject]      = useState('');
  const [body,         setBody]         = useState('');
  const [recipientIds, setRecipientIds] = useState('');

  const [sending, setSending] = useState(false);
  const [result,  setResult]  = useState<{ batch_id?: string; message: string } | null>(null);
  const [error,   setError]   = useState<string | null>(null);

  // ─── Handle broadcast ───────────────────────────────────────────────────────

  const handleBroadcast = async () => {
    if (!projectId) return;
    if (targetMode === 'selected_users' && !recipientIds.trim()) return;

    setSending(true);
    setResult(null);
    setError(null);

    try {
      const ids =
        targetMode === 'selected_users'
          ? recipientIds
              .split(/[\n,]+/)
              .map((s) => s.trim())
              .filter(Boolean)
          : [];

      const req: BroadcastRequest = {
        target_mode:   targetMode,
        channel,
        template_id:   templateId || undefined,
        subject:       subject    || undefined,
        body:          body       || undefined,
        recipient_ids: ids.length > 0 ? ids : undefined,
      };

      const r = await broadcastNotification(projectId, req);
      const modeLabel = TARGET_MODES.find((m) => m.value === targetMode)?.label ?? targetMode;
      setResult({
        batch_id: r.data.data?.id,
        message:
          targetMode === 'selected_users'
            ? `Broadcast queued for ${ids.length} recipient${ids.length !== 1 ? 's' : ''}.`
            : `Broadcast queued for ${modeLabel}.`,
      });
    } catch (e: unknown) {
      const msg =
        (e as { response?: { data?: { message?: string } } }).response?.data?.message;
      setError(msg || 'Broadcast failed. Check your configuration and try again.');
    } finally {
      setSending(false);
    }
  };

  // ─── Styles ─────────────────────────────────────────────────────────────────

  const fieldStyle: React.CSSProperties = {
    width: '100%', padding: '9px 12px', borderRadius: 'var(--radius-md)',
    border: '1px solid var(--border-default)', background: 'var(--bg-secondary)',
    color: 'var(--text-primary)', fontSize: 'var(--text-sm)', boxSizing: 'border-box',
    outline: 'none',
  };

  const lbl = (text: string, sub?: string) => (
    <div style={{ marginBottom: 6 }}>
      <span style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)' }}>
        {text}
      </span>
      {sub && (
        <span style={{ marginLeft: 6, fontSize: '0.68rem', color: 'var(--text-tertiary)' }}>
          {sub}
        </span>
      )}
    </div>
  );

  const canBroadcast =
    targetMode !== 'selected_users' || recipientIds.trim().length > 0;

  const selectedMode = TARGET_MODES.find((m) => m.value === targetMode)!;

  // ─── Render ─────────────────────────────────────────────────────────────────

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 680 }}>

      {/* Header */}
      <div style={{ marginBottom: 24 }}>
        <h2 style={{ margin: 0, fontSize: '1.1rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
          Broadcast
        </h2>
        <p style={{ margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
          Send a notification to all users or a selected group simultaneously.
        </p>
      </div>

      {/* Broadcast Target — three radio-style cards */}
      <div style={{ marginBottom: 24 }}>
        {lbl('Broadcast Target')}
        <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
          {TARGET_MODES.map((mode) => {
            const active = targetMode === mode.value;
            return (
              <button
                key={mode.value}
                onClick={() => setTargetMode(mode.value)}
                style={{
                  display: 'flex', alignItems: 'flex-start', gap: 12,
                  padding: '12px 14px',
                  borderRadius: 'var(--radius-md)',
                  border: `1px solid ${active ? 'var(--accent)' : 'var(--border-default)'}`,
                  background: active ? 'color-mix(in srgb, var(--accent) 8%, transparent)' : 'var(--bg-secondary)',
                  cursor: 'pointer',
                  textAlign: 'left',
                  transition: 'border-color 0.15s, background 0.15s',
                }}
              >
                {/* Radio dot */}
                <span style={{
                  marginTop: 2, flexShrink: 0,
                  width: 14, height: 14,
                  borderRadius: '50%',
                  border: `2px solid ${active ? 'var(--accent)' : 'var(--border-default)'}`,
                  background: active ? 'var(--accent)' : 'transparent',
                  display: 'flex', alignItems: 'center', justifyContent: 'center',
                }}>
                  {active && (
                    <span style={{
                      width: 5, height: 5, borderRadius: '50%', background: '#fff',
                    }} />
                  )}
                </span>
                <span>
                  <span style={{
                    display: 'block',
                    fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)',
                    color: active ? 'var(--accent)' : 'var(--text-primary)',
                  }}>
                    {mode.label}
                  </span>
                  <span style={{
                    display: 'block', marginTop: 2,
                    fontSize: '0.7rem', color: 'var(--text-tertiary)', lineHeight: 1.4,
                  }}>
                    {mode.description}
                  </span>
                </span>
              </button>
            );
          })}
        </div>
      </div>

      {/* Channel tabs */}
      <div style={{ display: 'flex', marginBottom: 24, borderBottom: '1px solid var(--border-default)' }}>
        {CHANNELS.map((ch) => (
          <button
            key={ch}
            onClick={() => setChannel(ch)}
            style={{
              padding: '8px 22px', border: 'none',
              borderBottom: channel === ch ? '2px solid var(--accent)' : '2px solid transparent',
              background: 'transparent',
              color: channel === ch ? 'var(--accent)' : 'var(--text-secondary)',
              fontSize: '0.72rem',
              fontWeight: channel === ch ? 'var(--font-semibold)' : 'var(--font-regular)',
              letterSpacing: '0.06em',
              cursor: 'pointer', marginBottom: -1,
            }}
          >
            {CHANNEL_LABELS[ch]}
          </button>
        ))}
      </div>

      {/* Template ID */}
      <div style={{ marginBottom: 16 }}>
        {lbl('Template ID', 'optional')}
        <input
          value={templateId}
          onChange={(e) => setTemplateId(e.target.value)}
          placeholder="Template ID or slug"
          style={fieldStyle}
        />
      </div>

      {/* Subject */}
      <div style={{ marginBottom: 16 }}>
        {lbl('Subject')}
        <input
          value={subject}
          onChange={(e) => setSubject(e.target.value)}
          placeholder="Notification subject"
          style={fieldStyle}
        />
      </div>

      {/* Body */}
      <div style={{ marginBottom: 24 }}>
        {lbl('Body')}
        <textarea
          value={body}
          onChange={(e) => setBody(e.target.value)}
          placeholder="Notification body text…"
          rows={5}
          style={{ ...fieldStyle, resize: 'vertical', fontFamily: 'inherit' }}
        />
      </div>

      {/* Recipient IDs — selected_users mode only */}
      {targetMode === 'selected_users' && (
        <div style={{ marginBottom: 24 }}>
          {lbl('Recipient IDs', 'one per line or comma-separated')}
          <textarea
            value={recipientIds}
            onChange={(e) => setRecipientIds(e.target.value)}
            placeholder={'user-id-1\nuser-id-2\nuser-id-3'}
            rows={5}
            style={{ ...fieldStyle, resize: 'vertical', fontFamily: 'monospace', fontSize: '0.8rem' }}
          />
        </div>
      )}

      {/* Error */}
      {error && (
        <div style={{
          marginBottom: 16, padding: '12px 14px', borderRadius: 'var(--radius-md)',
          background: 'var(--error-subtle)', color: 'var(--error)', fontSize: 'var(--text-sm)',
        }}>
          ❌ {error}
        </div>
      )}

      {/* Success */}
      {result && (
        <div style={{
          marginBottom: 16, padding: '12px 14px', borderRadius: 'var(--radius-md)',
          background: 'var(--success-subtle)', color: 'var(--success)',
          fontSize: 'var(--text-sm)', lineHeight: 1.5,
        }}>
          <div style={{ fontWeight: 'var(--font-semibold)', marginBottom: 4 }}>
            ✅ {result.message}
          </div>
          {result.batch_id && (
            <div style={{ fontSize: '0.72rem', opacity: 0.8 }}>Batch ID: {result.batch_id}</div>
          )}
        </div>
      )}

      {/* Broadcast button — full width */}
      <button
        onClick={handleBroadcast}
        disabled={sending || !canBroadcast}
        style={{
          display: 'block', width: '100%',
          padding: '12px', borderRadius: 'var(--radius-md)',
          border: 'none', background: 'var(--accent)', color: 'var(--text-on-accent)',
          fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)',
          letterSpacing: '0.04em',
          cursor: sending || !canBroadcast ? 'not-allowed' : 'pointer',
          opacity: sending || !canBroadcast ? 0.6 : 1,
          transition: 'opacity 0.15s',
        }}
      >
        {sending
          ? 'Broadcasting…'
          : `BROADCAST — ${selectedMode.label.toUpperCase()}`}
      </button>
    </div>
  );
}
