import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import {
  sendNotification,
  listTemplates,
  type NotificationChannel,
  type NotificationTemplate,
  type SendNotificationRequest,
} from '../../../services/notification.service';

// ─── Constants ────────────────────────────────────────────────────────────────

const CHANNELS: NotificationChannel[] = ['inapp', 'push', 'email', 'sms'];
const CHANNEL_LABELS: Record<string, string> = {
  inapp: 'IN-APP',
  push:  'PUSH',
  email: 'EMAIL',
  sms:   'SMS',
};

type Variable = { key: string; value: string };

type DeliveryError = {
  stage?:             string;
  provider?:          string;
  message:            string;
  details?:           string;
  execution_time_ms?: number;
};

type DeliveryResult = {
  status:             string;
  log_id?:            string;
  queue_id?:          string;
  message:            string;
  provider?:          string;
  execution_time_ms?: number;
};

// ─── Component ────────────────────────────────────────────────────────────────

export default function NotificationSend() {
  const { id: projectId } = useParams<{ id: string }>();

  // Core
  const [channel, setChannel]       = useState<NotificationChannel>('inapp');
  const [templateId, setTemplateId] = useState('');
  const [templates, setTemplates]   = useState<NotificationTemplate[]>([]);

  // Recipients
  const [recipientId,  setRecipientId]  = useState('');
  const [recipientRef, setRecipientRef] = useState('');

  // Message
  const [subject,   setSubject]   = useState('');
  const [body,      setBody]      = useState('');
  const [variables, setVariables] = useState<Variable[]>([]);
  const [actionUrl, setActionUrl] = useState('');
  const [category,  setCategory]  = useState('');
  const [imageUrl,  setImageUrl]  = useState('');
  const [icon,      setIcon]      = useState('');
  const [scheduleAt, setScheduleAt] = useState('');

  // UI
  const [sending,          setSending]          = useState(false);
  const [loadingTemplates, setLoadingTemplates] = useState(false);
  const [result,           setResult]           = useState<DeliveryResult | null>(null);
  const [deliveryError,    setDeliveryError]    = useState<DeliveryError | null>(null);

  // Load ALL templates once on mount — no channel filter so every template appears
  useEffect(() => {
    if (!projectId) return;
    setLoadingTemplates(true);
    listTemplates(projectId, { limit: 200 })
      .then((r) => {
        const items = r.data.data?.items;
        setTemplates(Array.isArray(items) ? items : []);
      })
      .catch(() => {
        // Non-fatal — leave templates empty; dropdown just shows "No template"
      })
      .finally(() => setLoadingTemplates(false));
  }, [projectId]);

  // ─── Helpers ───────────────────────────────────────────────────────────────

  const buildVarsMap = (): Record<string, string> | undefined => {
    const map: Record<string, string> = {};
    variables.forEach(({ key, value }) => {
      if (key.trim()) map[key.trim()] = value;
    });
    return Object.keys(map).length > 0 ? map : undefined;
  };

  const buildRequest = (): SendNotificationRequest => ({
    channel,
    recipient_id:  recipientId,
    recipient_ref: recipientRef || undefined,
    template_id:   templateId  || undefined,
    subject:       subject     || undefined,
    body:          body        || undefined,
    variables:     buildVarsMap(),
    action_url:    actionUrl   || undefined,
    category:      category    || undefined,
    image_url:     imageUrl    || undefined,
    icon:          icon        || undefined,
    schedule_at:   scheduleAt  || undefined,
  });

  const doSend = async () => {
    if (!projectId || !recipientId) return;

    setSending(true);
    setResult(null);
    setDeliveryError(null);

    try {
      const r = await sendNotification(projectId, buildRequest());
      setResult(r.data.data ?? null);
    } catch (e: unknown) {
      const data = (e as { response?: { data?: Record<string, unknown> } }).response?.data;
      if (data && typeof data === 'object') {
        setDeliveryError({
          stage:             data.stage             as string | undefined,
          provider:          data.provider          as string | undefined,
          message:           (data.message as string) || 'Notification delivery failed.',
          details:           data.details           as string | undefined,
          execution_time_ms: data.execution_time_ms as number | undefined,
        });
      } else {
        setDeliveryError({ message: 'Notification delivery failed. Check your configuration and try again.' });
      }
    } finally {
      setSending(false);
    }
  };

  // ─── Preview helpers ────────────────────────────────────────────────────────

  const applyVars = (text: string): string => {
    let out = text;
    variables.forEach(({ key, value }) => {
      if (key.trim()) out = out.replaceAll(`{{${key.trim()}}}`, value || `{{${key.trim()}}}`);
    });
    return out;
  };

  // ─── Styles ────────────────────────────────────────────────────────────────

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
        <span style={{ marginLeft: 6, fontSize: '0.68rem', color: 'var(--text-tertiary)', fontFamily: 'monospace' }}>
          {sub}
        </span>
      )}
    </div>
  );

  const canSend = !!recipientId;

  // ─── Render ────────────────────────────────────────────────────────────────

  return (
    <div style={{ display: 'flex', height: 'calc(100vh - 56px)', overflow: 'hidden' }}>

      {/* ── Left: Form ─────────────────────────────────────────────────────── */}
      <div style={{ flex: 1, overflowY: 'auto', padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', minWidth: 0 }}>

        {/* Header */}
        <div style={{ marginBottom: 24 }}>
          <h2 style={{ margin: 0, fontSize: '1.1rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
            Send Notification
          </h2>
          <p style={{ margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
            Deliver a notification to a single recipient across any channel.
          </p>
        </div>

        {/* Channel tabs */}
        <div style={{ display: 'flex', marginBottom: 24, borderBottom: '1px solid var(--border-default)' }}>
          {CHANNELS.map((ch) => (
            <button
              key={ch}
              onClick={() => { setChannel(ch); setTemplateId(''); }}
              style={{
                padding: '8px 22px', border: 'none',
                borderBottom: channel === ch ? '2px solid var(--accent)' : '2px solid transparent',
                background: 'transparent',
                color: channel === ch ? 'var(--accent)' : 'var(--text-secondary)',
                fontSize: '0.72rem', fontWeight: channel === ch ? 'var(--font-semibold)' : 'var(--font-regular)',
                letterSpacing: '0.06em', cursor: 'pointer', marginBottom: -1,
              }}
            >
              {CHANNEL_LABELS[ch]}
            </button>
          ))}
        </div>

        {/* Recipient ID + Ref */}
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16, marginBottom: 16 }}>
          <div>
            {lbl('Recipient ID *', 'recipient_id')}
            <input
              value={recipientId}
              onChange={(e) => setRecipientId(e.target.value)}
              placeholder="User ID"
              style={fieldStyle}
            />
          </div>
          <div>
            {lbl('Recipient Ref', 'recipient_ref — channel-specific address, if needed')}
            <input
              value={recipientRef}
              onChange={(e) => setRecipientRef(e.target.value)}
              placeholder={channel === 'push' ? 'FCM device token (optional)' : 'Auto-resolved from Auth'}
              style={fieldStyle}
            />
          </div>
        </div>

        {/* Template */}
        <div style={{ marginBottom: 16 }}>
          {lbl('Template', 'optional')}
          <select
            value={templateId}
            onChange={(e) => setTemplateId(e.target.value)}
            disabled={loadingTemplates}
            style={{ ...fieldStyle, cursor: loadingTemplates ? 'wait' : 'pointer', opacity: loadingTemplates ? 0.6 : 1 }}
          >
            <option value="">
              {loadingTemplates ? 'Loading templates…' : '— No template —'}
            </option>
            {templates.map((t) => (
              <option key={t.id} value={t.id}>
                {t.name} · {t.channel.toUpperCase()}
              </option>
            ))}
          </select>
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
        <div style={{ marginBottom: 16 }}>
          {lbl('Body', 'Supports {{variable}} placeholders')}
          <textarea
            value={body}
            onChange={(e) => setBody(e.target.value)}
            placeholder="Notification body text…"
            rows={4}
            style={{ ...fieldStyle, resize: 'vertical', fontFamily: 'inherit' }}
          />
        </div>

        {/* Variables */}
        <div style={{ marginBottom: 16 }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 8 }}>
            <span style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)' }}>
              Variables
            </span>
            <button
              onClick={() => setVariables((v) => [...v, { key: '', value: '' }])}
              style={{
                padding: '4px 12px', borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)', background: 'transparent',
                color: 'var(--text-secondary)', fontSize: '0.72rem', cursor: 'pointer',
              }}
            >
              + ADD VARIABLE
            </button>
          </div>

          {variables.length === 0 ? (
            <div style={{
              padding: '10px 12px', borderRadius: 'var(--radius-md)',
              border: '1px dashed var(--border-default)',
              fontSize: '0.72rem', color: 'var(--text-tertiary)', textAlign: 'center',
            }}>
              No variables. Click "+ ADD VARIABLE" to add key-value pairs.
            </div>
          ) : (
            variables.map((v, i) => (
              <div key={i} style={{ display: 'grid', gridTemplateColumns: '1fr 1fr auto', gap: 8, marginBottom: 8 }}>
                <input
                  value={v.key}
                  onChange={(e) => setVariables((vars) => vars.map((x, j) => j === i ? { ...x, key: e.target.value } : x))}
                  placeholder="key"
                  style={{ ...fieldStyle, fontFamily: 'monospace', fontSize: '0.8rem' }}
                />
                <input
                  value={v.value}
                  onChange={(e) => setVariables((vars) => vars.map((x, j) => j === i ? { ...x, value: e.target.value } : x))}
                  placeholder="value"
                  style={{ ...fieldStyle, fontSize: '0.8rem' }}
                />
                <button
                  onClick={() => setVariables((vars) => vars.filter((_, j) => j !== i))}
                  style={{
                    padding: '0 10px', border: '1px solid var(--border-default)',
                    borderRadius: 'var(--radius-md)', background: 'transparent',
                    color: 'var(--text-tertiary)', cursor: 'pointer', fontSize: '0.9rem',
                  }}
                >
                  ×
                </button>
              </div>
            ))
          )}
        </div>

        {/* Action URL + Category */}
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16, marginBottom: 16 }}>
          <div>
            {lbl('Action URL')}
            <input
              value={actionUrl}
              onChange={(e) => setActionUrl(e.target.value)}
              placeholder="https://…"
              style={fieldStyle}
            />
          </div>
          <div>
            {lbl('Category')}
            <input
              value={category}
              onChange={(e) => setCategory(e.target.value)}
              placeholder="e.g. marketing"
              style={fieldStyle}
            />
          </div>
        </div>

        {/* Image URL + Icon */}
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16, marginBottom: 16 }}>
          <div>
            {lbl('Image URL')}
            <input
              value={imageUrl}
              onChange={(e) => setImageUrl(e.target.value)}
              placeholder="https://…"
              style={fieldStyle}
            />
          </div>
          <div>
            {lbl('Icon')}
            <input
              value={icon}
              onChange={(e) => setIcon(e.target.value)}
              placeholder="icon name or URL"
              style={fieldStyle}
            />
          </div>
        </div>

        {/* Scheduled For */}
        <div style={{ marginBottom: 28 }}>
          {lbl('Scheduled For', 'optional')}
          <input
            type="datetime-local"
            value={scheduleAt}
            onChange={(e) => setScheduleAt(e.target.value)}
            style={fieldStyle}
          />
          <div style={{ marginTop: 4, fontSize: '0.7rem', color: 'var(--text-tertiary)' }}>
            Leave blank to send immediately. For recurring notifications, use the Schedules page.
          </div>
        </div>

        {/* Error banner */}
        {deliveryError && (
          <div style={{
            marginBottom: 16, padding: '12px 14px', borderRadius: 'var(--radius-md)',
            background: 'var(--error-subtle)', color: 'var(--error)',
            fontSize: 'var(--text-sm)', lineHeight: 1.5,
          }}>
            <div style={{ fontWeight: 'var(--font-semibold)', marginBottom: 4 }}>
              ❌ {deliveryError.message}
            </div>
            {(deliveryError.stage || deliveryError.provider) && (
              <div style={{ fontSize: '0.72rem', opacity: 0.8, marginBottom: deliveryError.details ? 4 : 0 }}>
                {deliveryError.stage    && <span>Stage: <strong>{deliveryError.stage}</strong></span>}
                {deliveryError.stage    && deliveryError.provider && <span> · </span>}
                {deliveryError.provider && <span>Provider: <strong>{deliveryError.provider}</strong></span>}
                {deliveryError.execution_time_ms != null && <span> · {deliveryError.execution_time_ms}ms</span>}
              </div>
            )}
            {deliveryError.details && deliveryError.details !== deliveryError.message && (
              <details style={{ marginTop: 4 }}>
                <summary style={{ cursor: 'pointer', fontSize: '0.72rem', opacity: 0.75 }}>
                  Raw provider response
                </summary>
                <pre style={{ marginTop: 4, fontSize: '0.68rem', whiteSpace: 'pre-wrap', wordBreak: 'break-all', opacity: 0.85 }}>
                  {deliveryError.details}
                </pre>
              </details>
            )}
          </div>
        )}

        {/* Success banner */}
        {result && (
          <div style={{
            marginBottom: 16, padding: '12px 14px', borderRadius: 'var(--radius-md)',
            background: 'var(--success-subtle)', color: 'var(--success)',
            fontSize: 'var(--text-sm)', lineHeight: 1.5,
          }}>
            <div style={{ fontWeight: 'var(--font-semibold)', marginBottom: 4 }}>
              ✅ {result.message}
            </div>
            <div style={{ fontSize: '0.72rem', opacity: 0.8 }}>
              {result.log_id   && <span>Log: {result.log_id}</span>}
              {result.queue_id && <span>{result.log_id ? ' · ' : ''}Queue: {result.queue_id}</span>}
              {result.provider && <span> · Provider: {result.provider}</span>}
              {result.execution_time_ms != null && <span> · {result.execution_time_ms}ms</span>}
            </div>
          </div>
        )}

        {/* Action button */}
        <button
          onClick={doSend}
          disabled={sending || !canSend}
          style={{
            padding: '10px 28px', borderRadius: 'var(--radius-md)',
            border: 'none', background: 'var(--accent)', color: 'var(--text-on-accent)',
            fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)',
            cursor: sending || !canSend ? 'not-allowed' : 'pointer',
            opacity: sending || !canSend ? 0.6 : 1,
          }}
        >
          {sending ? 'Sending…' : 'SEND NOW'}
        </button>
      </div>

      {/* ── Right: Preview panel ───────────────────────────────────────────── */}
      <div style={{
        width: 320, flexShrink: 0,
        borderLeft: '1px solid var(--border-default)',
        background: 'var(--bg-secondary)',
        display: 'flex', flexDirection: 'column',
        overflowY: 'auto',
      }}>
        <div style={{
          padding: '16px 20px 12px',
          borderBottom: '1px solid var(--border-default)',
        }}>
          <span style={{
            fontSize: '0.65rem', fontWeight: 'var(--font-semibold)',
            letterSpacing: '0.08em', textTransform: 'uppercase',
            color: 'var(--text-tertiary)',
          }}>
            Preview
          </span>
        </div>

        <div style={{ padding: 20, flex: 1 }}>
          {channel === 'email' && (
            <EmailPreview subject={applyVars(subject)} body={applyVars(body)} />
          )}
          {channel === 'sms' && (
            <SmsPreview body={applyVars(body)} />
          )}
          {channel === 'push' && (
            <PushPreview subject={applyVars(subject)} body={applyVars(body)} imageUrl={imageUrl} icon={icon} />
          )}
          {channel === 'inapp' && (
            <InAppPreview subject={applyVars(subject)} body={applyVars(body)} actionUrl={actionUrl} />
          )}
        </div>
      </div>
    </div>
  );
}

// ─── Preview sub-components ───────────────────────────────────────────────────

function EmailPreview({ subject, body }: { subject: string; body: string }) {
  return (
    <div>
      <div style={{
        background: 'var(--bg-primary)', borderRadius: 'var(--radius-md)',
        border: '1px solid var(--border-default)', overflow: 'hidden',
      }}>
        <div style={{
          padding: '10px 14px',
          background: 'var(--bg-tertiary)',
          borderBottom: '1px solid var(--border-default)',
        }}>
          <div style={{ fontSize: '0.65rem', color: 'var(--text-tertiary)', marginBottom: 3 }}>
            From: noreply@superso.io
          </div>
          <div style={{ fontSize: '0.82rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
            {subject || <span style={{ color: 'var(--text-tertiary)', fontWeight: 'normal' }}>No subject</span>}
          </div>
        </div>
        <div style={{ padding: '14px', minHeight: 72 }}>
          <div style={{ fontSize: '0.8rem', color: 'var(--text-secondary)', lineHeight: 1.6, whiteSpace: 'pre-wrap' }}>
            {body || <span style={{ color: 'var(--text-tertiary)' }}>No body text</span>}
          </div>
        </div>
      </div>
      <div style={{ marginTop: 6, fontSize: '0.65rem', color: 'var(--text-tertiary)' }}>Email preview</div>
    </div>
  );
}

function SmsPreview({ body }: { body: string }) {
  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'flex-end' }}>
        <div style={{
          maxWidth: '85%', padding: '10px 14px',
          background: 'var(--accent)', color: 'var(--text-on-accent)',
          borderRadius: '16px 16px 4px 16px',
          fontSize: '0.8rem', lineHeight: 1.5, whiteSpace: 'pre-wrap',
        }}>
          {body || <span style={{ opacity: 0.6 }}>No message body</span>}
        </div>
      </div>
      <div style={{ marginTop: 6, fontSize: '0.65rem', color: 'var(--text-tertiary)', textAlign: 'right' }}>
        SMS preview
      </div>
    </div>
  );
}

function PushPreview({ subject, body, imageUrl, icon }: {
  subject: string; body: string; imageUrl: string; icon: string;
}) {
  return (
    <div>
      <div style={{
        background: 'var(--bg-primary)', borderRadius: 12,
        border: '1px solid var(--border-default)', overflow: 'hidden',
        boxShadow: '0 2px 12px rgba(0,0,0,0.08)',
      }}>
        {imageUrl && (
          <img
            src={imageUrl}
            alt=""
            style={{ width: '100%', height: 100, objectFit: 'cover', display: 'block' }}
            onError={(e) => { (e.target as HTMLImageElement).style.display = 'none'; }}
          />
        )}
        <div style={{ padding: '12px 14px', display: 'flex', gap: 10, alignItems: 'flex-start' }}>
          <div style={{
            width: 34, height: 34, borderRadius: 8, flexShrink: 0,
            background: 'var(--accent-subtle)', display: 'flex',
            alignItems: 'center', justifyContent: 'center',
            fontSize: '1rem', overflow: 'hidden',
          }}>
            {icon ? (
              <img
                src={icon}
                alt=""
                style={{ width: '100%', height: '100%', objectFit: 'cover' }}
                onError={(e) => { (e.target as HTMLImageElement).style.display = 'none'; }}
              />
            ) : '🔔'}
          </div>
          <div style={{ flex: 1, minWidth: 0 }}>
            <div style={{ fontSize: '0.8rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', marginBottom: 2 }}>
              {subject || <span style={{ color: 'var(--text-tertiary)', fontWeight: 'normal' }}>No title</span>}
            </div>
            <div style={{ fontSize: '0.72rem', color: 'var(--text-secondary)', lineHeight: 1.4 }}>
              {body || <span style={{ color: 'var(--text-tertiary)' }}>No body</span>}
            </div>
          </div>
        </div>
      </div>
      <div style={{ marginTop: 6, fontSize: '0.65rem', color: 'var(--text-tertiary)' }}>Push notification preview</div>
    </div>
  );
}

function InAppPreview({ subject, body, actionUrl }: {
  subject: string; body: string; actionUrl: string;
}) {
  return (
    <div>
      <div style={{
        background: 'var(--bg-primary)', borderRadius: 'var(--radius-md)',
        border: '1px solid var(--border-default)', padding: '12px 14px',
      }}>
        <div style={{ display: 'flex', gap: 10, alignItems: 'flex-start' }}>
          <div style={{
            width: 8, height: 8, borderRadius: '50%',
            background: 'var(--accent)', flexShrink: 0, marginTop: 5,
          }} />
          <div style={{ flex: 1 }}>
            {subject ? (
              <div style={{ fontSize: '0.8rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', marginBottom: 4 }}>
                {subject}
              </div>
            ) : null}
            <div style={{ fontSize: '0.76rem', color: 'var(--text-secondary)', lineHeight: 1.5 }}>
              {body || <span style={{ color: 'var(--text-tertiary)' }}>No body text</span>}
            </div>
            {actionUrl && (
              <div style={{ marginTop: 8, fontSize: '0.7rem', color: 'var(--accent)', wordBreak: 'break-all' }}>
                → {actionUrl}
              </div>
            )}
          </div>
        </div>
      </div>
      <div style={{ marginTop: 6, fontSize: '0.65rem', color: 'var(--text-tertiary)' }}>In-app notification preview</div>
    </div>
  );
}
