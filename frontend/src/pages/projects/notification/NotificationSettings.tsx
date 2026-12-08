import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import {
  getSettings,
  updateSettings,
  verifyEmailDomain,
  type NotificationSettings,
  type NotificationChannel,
} from '../../../services/notification.service';
import PolicySettings from '../../../components/security/PolicySettings';

const CHANNELS: NotificationChannel[] = ['inapp', 'push', 'email', 'sms'];
const CHANNEL_LABELS: Record<string, string> = { inapp: 'In-App', push: 'Push', email: 'Email', sms: 'SMS' };

type Tab = 'general' | 'email' | 'access';

export default function NotificationSettings() {
  const { id: projectId } = useParams<{ id: string }>();
  const [tab, setTab] = useState<Tab>('general');
  const [settings, setSettings] = useState<NotificationSettings | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const [saved, setSaved] = useState(false);

  // General settings form state
  const [fromPhone, setFromPhone] = useState('');
  const [maxPerHour, setMaxPerHour] = useState('');
  const [maxPerDay, setMaxPerDay] = useState('');
  const [maxRetries, setMaxRetries] = useState('');
  const [retryDelay, setRetryDelay] = useState('');
  const [defaultTimezone, setDefaultTimezone] = useState('UTC');

  // Email delivery form state
  const [senderName, setSenderName] = useState('');
  const [senderEmail, setSenderEmail] = useState('');
  const [replyTo, setReplyTo] = useState('');
  const [subjectPrefix, setSubjectPrefix] = useState('');
  const [domainVerifying, setDomainVerifying] = useState(false);
  const [domainStatus, setDomainStatus] = useState<{
    verified: boolean;
    message: string;
    domain: string;
  } | null>(null);

  useEffect(() => {
    if (!projectId) return;
    setLoading(true);
    getSettings(projectId)
      .then((sRes) => {
        const s = sRes.data.data as NotificationSettings;
        setSettings(s);
        // General
        setFromPhone(s.from_phone ?? '');
        setMaxPerHour(String(s.max_notifications_per_hour ?? ''));
        setMaxPerDay(String(s.max_notifications_per_day ?? ''));
        setMaxRetries(String(s.max_retries ?? ''));
        setRetryDelay(String(s.retry_delay_seconds ?? ''));
        setDefaultTimezone(s.default_timezone ?? 'UTC');
        // Email delivery
        setSenderName(s.from_name ?? '');
        setSenderEmail(s.from_email ?? '');
        setReplyTo(s.reply_to ?? '');
        setSubjectPrefix(s.subject_prefix ?? '');
      })
      .catch(() => setError('Failed to load settings'))
      .finally(() => setLoading(false));
  }, [projectId]);

  // Reset domain status when sender email changes
  useEffect(() => {
    setDomainStatus(null);
  }, [senderEmail]);

  const handleSaveGeneral = async () => {
    if (!projectId) return;
    setSaving(true);
    setSaved(false);
    setError('');
    try {
      const res = await updateSettings(projectId, {
        from_phone: fromPhone || undefined,
        max_notifications_per_hour: maxPerHour ? parseInt(maxPerHour) : undefined,
        max_notifications_per_day: maxPerDay ? parseInt(maxPerDay) : undefined,
        max_retries: maxRetries ? parseInt(maxRetries) : undefined,
        retry_delay_seconds: retryDelay ? parseInt(retryDelay) : undefined,
        default_timezone: defaultTimezone || undefined,
      });
      setSettings(res.data.data as NotificationSettings);
      setSaved(true);
      setTimeout(() => setSaved(false), 2500);
    } catch (e: unknown) {
      setError((e as { response?: { data?: { message?: string } } }).response?.data?.message ?? 'Failed to save settings');
    } finally {
      setSaving(false);
    }
  };

  const handleSaveEmail = async () => {
    if (!projectId) return;
    // Basic email format validation
    const emailRe = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    if (senderEmail && !emailRe.test(senderEmail)) {
      setError('Verified Sender Email must be a valid email address.');
      return;
    }
    if (replyTo && !emailRe.test(replyTo)) {
      setError('Reply-To Email must be a valid email address.');
      return;
    }
    setSaving(true);
    setSaved(false);
    setError('');
    try {
      const res = await updateSettings(projectId, {
        from_name: senderName || undefined,
        from_email: senderEmail || undefined,
        reply_to: replyTo || undefined,
        subject_prefix: subjectPrefix || undefined,
      });
      setSettings(res.data.data as NotificationSettings);
      setSaved(true);
      setTimeout(() => setSaved(false), 2500);
    } catch (e: unknown) {
      setError((e as { response?: { data?: { message?: string } } }).response?.data?.message ?? 'Failed to save email settings');
    } finally {
      setSaving(false);
    }
  };

  const handleVerifyDomain = async () => {
    if (!projectId || !senderEmail) return;
    setDomainVerifying(true);
    setDomainStatus(null);
    try {
      const res = await verifyEmailDomain(projectId, senderEmail);
      const d = res.data.data;
      if (d) setDomainStatus(d);
    } catch {
      setDomainStatus({ verified: false, domain: '', message: 'Domain verification request failed. Check your connection and try again.' });
    } finally {
      setDomainVerifying(false);
    }
  };

  const fieldStyle = {
    width: '100%',
    padding: '9px 12px',
    borderRadius: 'var(--radius-md)',
    border: '1px solid var(--border-default)',
    background: 'var(--bg-tertiary)',
    color: 'var(--text-primary)',
    fontSize: 'var(--text-sm)',
    boxSizing: 'border-box' as const,
  };

  const labelStyle = {
    display: 'block',
    marginBottom: 4,
    fontSize: '0.8rem',
    color: 'var(--text-secondary)',
  };

  const sectionHeadStyle = {
    margin: '0 0 14px',
    fontSize: '0.9rem',
    fontWeight: 'var(--font-semibold)' as const,
    color: 'var(--text-primary)',
  };

  if (loading) return <div style={{ padding: 32, color: 'var(--text-secondary)' }}>Loading…</div>;

  return (
    <div style={{ padding: 32, maxWidth: 720 }}>
      <div style={{ marginBottom: 24 }}>
        <h2 style={{ margin: 0, fontSize: '1.2rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>Settings</h2>
        <p style={{ margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
          Rate limits, retry configuration, and email delivery.
        </p>
      </div>

      {/* Tab bar */}
      <div style={{ display: 'flex', gap: 4, marginBottom: 28, borderBottom: '1px solid var(--border-default)' }}>
        {(['general', 'email', 'access'] as Tab[]).map((t) => (
          <button key={t} onClick={() => { setTab(t); setError(''); setSaved(false); }} style={{
            padding: '8px 18px', border: 'none', background: 'transparent', cursor: 'pointer',
            fontSize: 'var(--text-sm)', fontWeight: tab === t ? 'var(--font-semibold)' : 'var(--font-regular)',
            color: tab === t ? 'var(--text-primary)' : 'var(--text-secondary)',
            borderBottom: tab === t ? '2px solid var(--accent)' : '2px solid transparent',
            marginBottom: -1,
          }}>
            {t === 'general' ? 'General' : t === 'email' ? 'Email Delivery' : 'Access'}
          </button>
        ))}
      </div>

      {error && <div style={{ marginBottom: 16, padding: '10px 14px', borderRadius: 'var(--radius-md)', background: 'var(--error-subtle)', color: 'var(--error)', fontSize: 'var(--text-sm)' }}>{error}</div>}
      {saved && <div style={{ marginBottom: 16, padding: '10px 14px', borderRadius: 'var(--radius-md)', background: 'var(--success-subtle)', color: 'var(--success)', fontSize: 'var(--text-sm)' }}>✓ Settings saved successfully</div>}

      {/* ── Access Tab (ARCH-08 policies) ─────────────────────────────────── */}
      {tab === 'access' && projectId && (
        <PolicySettings
          projectId={projectId}
          title="Sending access"
          description="Who may send, broadcast, trigger, schedule, test and retry notifications with a user token. Trusted server keys are always allowed. Each user's inbox is read with their own token; the project-wide inbox list requires a trusted server key."
          rows={[{ name: 'notifications.send', label: 'Send notifications' }]}
          service="notifications"
        />
      )}

      {/* ── General Tab ─────────────────────────────────────────────────────── */}
      {tab === 'general' && settings && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 24 }}>
          {/* Sender Identity (SMS / Other) */}
          <section>
            <h3 style={sectionHeadStyle}>Sender Identity</h3>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 14 }}>
              <div>
                <label style={labelStyle}>From Phone (SMS)</label>
                <input value={fromPhone} onChange={(e) => setFromPhone(e.target.value)} placeholder="+12015551234" style={fieldStyle} />
              </div>
              <div>
                <label style={labelStyle}>Default Timezone</label>
                <input value={defaultTimezone} onChange={(e) => setDefaultTimezone(e.target.value)} placeholder="UTC" style={fieldStyle} />
              </div>
            </div>
            <div style={{ marginTop: 8, fontSize: '0.72rem', color: 'var(--text-tertiary)' }}>
              Email sender name and address are configured in the Email Delivery tab.
            </div>
          </section>

          {/* Rate Limits */}
          <section>
            <h3 style={sectionHeadStyle}>Rate Limits</h3>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 14 }}>
              <div>
                <label style={labelStyle}>Max Per Hour (per recipient)</label>
                <input type="number" min="0" value={maxPerHour} onChange={(e) => setMaxPerHour(e.target.value)} placeholder="100" style={fieldStyle} />
              </div>
              <div>
                <label style={labelStyle}>Max Per Day (per recipient)</label>
                <input type="number" min="0" value={maxPerDay} onChange={(e) => setMaxPerDay(e.target.value)} placeholder="500" style={fieldStyle} />
              </div>
            </div>
          </section>

          {/* Retry Config */}
          <section>
            <h3 style={sectionHeadStyle}>Retry Configuration</h3>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 14 }}>
              <div>
                <label style={labelStyle}>Max Retries</label>
                <input type="number" min="0" max="10" value={maxRetries} onChange={(e) => setMaxRetries(e.target.value)} placeholder="3" style={fieldStyle} />
              </div>
              <div>
                <label style={labelStyle}>Retry Delay (seconds)</label>
                <input type="number" min="0" value={retryDelay} onChange={(e) => setRetryDelay(e.target.value)} placeholder="60" style={fieldStyle} />
              </div>
            </div>
          </section>

          {/* Channel status summary */}
          <section>
            <h3 style={sectionHeadStyle}>Channel Status</h3>
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))', gap: 12 }}>
              {CHANNELS.map((ch) => {
                const enabled = settings[`${ch}_enabled` as keyof NotificationSettings] as boolean;
                return (
                  <div key={ch} style={{ padding: '12px 16px', borderRadius: 'var(--radius-md)', border: `1px solid ${enabled ? 'var(--success)' : 'var(--border-default)'}`, background: enabled ? 'var(--success-subtle)' : 'var(--bg-secondary)' }}>
                    <div style={{ fontSize: '0.75rem', fontWeight: 'var(--font-semibold)', color: enabled ? 'var(--success)' : 'var(--text-tertiary)' }}>{CHANNEL_LABELS[ch]}</div>
                    <div style={{ fontSize: '0.65rem', color: enabled ? 'var(--success)' : 'var(--text-tertiary)', marginTop: 2 }}>{enabled ? 'Enabled' : 'Disabled'}</div>
                  </div>
                );
              })}
            </div>
            <div style={{ marginTop: 8, fontSize: '0.72rem', color: 'var(--text-tertiary)' }}>
              Enable/disable channels from the Channels page.
            </div>
          </section>

          <div>
            <button onClick={handleSaveGeneral} disabled={saving} style={{ padding: '10px 28px', borderRadius: 'var(--radius-md)', border: 'none', background: 'var(--accent)', color: 'var(--text-on-accent)', fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', cursor: 'pointer', opacity: saving ? 0.6 : 1 }}>
              {saving ? 'Saving…' : 'Save Settings'}
            </button>
          </div>
        </div>
      )}

      {/* ── Email Delivery Tab ──────────────────────────────────────────────── */}
      {tab === 'email' && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 24 }}>
          <section>
            <h3 style={sectionHeadStyle}>Email Delivery Settings</h3>
            <p style={{ margin: '0 0 18px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', lineHeight: 1.5 }}>
              Configure the sender identity for all outgoing emails.
              The Resend API key is managed in <strong>Authentication → Integrations</strong>.
            </p>

            {/* Sender Name */}
            <div style={{ marginBottom: 16 }}>
              <label style={labelStyle}>Sender Name</label>
              <input
                value={senderName}
                onChange={(e) => setSenderName(e.target.value)}
                placeholder="Superso"
                style={fieldStyle}
              />
              <div style={{ marginTop: 4, fontSize: '0.72rem', color: 'var(--text-tertiary)' }}>
                Displayed as the "From" name in the recipient's inbox (e.g. <em>Superso &lt;noreply@superso.space&gt;</em>).
              </div>
            </div>

            {/* Verified Sender Email */}
            <div style={{ marginBottom: 8 }}>
              <label style={labelStyle}>Verified Sender Email *</label>
              <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
                <input
                  type="email"
                  value={senderEmail}
                  onChange={(e) => { setSenderEmail(e.target.value); setDomainStatus(null); }}
                  placeholder="noreply@superso.space"
                  style={{ ...fieldStyle, flex: 1 }}
                />
                <button
                  onClick={handleVerifyDomain}
                  disabled={domainVerifying || !senderEmail}
                  style={{
                    padding: '9px 14px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)',
                    background: 'var(--bg-secondary)', color: 'var(--text-secondary)',
                    fontSize: '0.75rem', cursor: domainVerifying || !senderEmail ? 'not-allowed' : 'pointer',
                    opacity: !senderEmail ? 0.5 : 1, whiteSpace: 'nowrap',
                  }}
                >
                  {domainVerifying ? 'Checking…' : 'Verify Domain'}
                </button>
              </div>
              {/* Domain verification badge */}
              {domainStatus && (
                <div style={{
                  marginTop: 8, padding: '8px 12px', borderRadius: 'var(--radius-md)',
                  background: domainStatus.verified ? 'var(--success-subtle)' : 'var(--warning-subtle, rgba(234,179,8,0.1))',
                  color: domainStatus.verified ? 'var(--success)' : 'var(--warning, #ca8a04)',
                  fontSize: '0.75rem', lineHeight: 1.4,
                }}>
                  {domainStatus.verified ? '✓ Verified' : '⚠ Not verified'} — {domainStatus.message}
                </div>
              )}
              <div style={{ marginTop: 4, fontSize: '0.72rem', color: 'var(--text-tertiary)' }}>
                Must be a domain verified in your Resend account. Examples: noreply@superso.space · support@superso.space
              </div>
            </div>

            {/* Reply-To */}
            <div style={{ marginBottom: 16 }}>
              <label style={labelStyle}>Reply-To Email <span style={{ fontWeight: 'normal', opacity: 0.7 }}>(optional)</span></label>
              <input
                type="email"
                value={replyTo}
                onChange={(e) => setReplyTo(e.target.value)}
                placeholder="support@superso.space"
                style={fieldStyle}
              />
              <div style={{ marginTop: 4, fontSize: '0.72rem', color: 'var(--text-tertiary)' }}>
                When recipients reply to your emails, replies go to this address instead of the sender address.
              </div>
            </div>

            {/* Subject Prefix */}
            <div style={{ marginBottom: 16 }}>
              <label style={labelStyle}>Default Subject Prefix <span style={{ fontWeight: 'normal', opacity: 0.7 }}>(optional)</span></label>
              <input
                value={subjectPrefix}
                onChange={(e) => setSubjectPrefix(e.target.value)}
                placeholder="[Superso]"
                style={fieldStyle}
              />
              <div style={{ marginTop: 4, fontSize: '0.72rem', color: 'var(--text-tertiary)' }}>
                Prepended to every email subject line. Example: <em>[Superso] Your verification code</em>
              </div>
            </div>

            {/* Preview */}
            {(senderName || senderEmail) && (
              <div style={{ marginBottom: 16, padding: '12px 14px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'var(--bg-secondary)', fontSize: '0.75rem', color: 'var(--text-secondary)' }}>
                <div style={{ fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', marginBottom: 6 }}>Preview</div>
                <div><strong>From:</strong> {senderName ? `${senderName} <${senderEmail || 'noreply@yourdomain.com'}>` : senderEmail || '—'}</div>
                {replyTo && <div style={{ marginTop: 2 }}><strong>Reply-To:</strong> {replyTo}</div>}
                {subjectPrefix && <div style={{ marginTop: 2 }}><strong>Subject:</strong> {subjectPrefix} Your notification subject…</div>}
              </div>
            )}
          </section>

          <div>
            <button onClick={handleSaveEmail} disabled={saving} style={{ padding: '10px 28px', borderRadius: 'var(--radius-md)', border: 'none', background: 'var(--accent)', color: 'var(--text-on-accent)', fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', cursor: 'pointer', opacity: saving ? 0.6 : 1 }}>
              {saving ? 'Saving…' : 'Save Email Settings'}
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
