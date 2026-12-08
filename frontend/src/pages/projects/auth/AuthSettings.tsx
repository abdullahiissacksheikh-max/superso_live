import { useState, useEffect, useCallback } from 'react';
import { useParams, useSearchParams } from 'react-router-dom';
import {
  authSettingsService,
  authSecurityPolicyService,
  authOTPPolicyService,
  authNotificationPolicyService,
  authWebhookService,
} from '../../../services/auth-module.service';
import type {
  AccessTokenExpiryMode,
  AuthSettings,
  UpdateSettingsPayload,
  SecurityPolicy,
  SessionMode,
  SessionLimitBehavior,
  TrustedDeviceLifetime,
  OTPPolicy,
  EmailOTPPolicy,
  OTPFormat,
  NotificationPolicy,
  AuthWebhook,
  WebhookDelivery,
} from '../../../types/auth-module.types';
import { NOTIFICATION_EVENT_LABELS, ALL_WEBHOOK_EVENTS as WEBHOOK_EVENTS } from '../../../types/auth-module.types';
import {
  ACCESS_TOKEN_MAX_MINUTES,
  buildAccessTokenExpiryPayload,
  modeFromServer,
  runSettingsSave,
  validateAccessTokenMinutes,
  validateDuration,
} from './accessTokenExpiry';
import PolicySettings, { type PolicyRowSpec } from '../../../components/security/PolicySettings';

// ── Types ─────────────────────────────────────────────────────────────────────

type SettingsTab =
  | 'general'
  | 'session'
  | 'password'
  | 'trusted_devices'
  | 'fingerprint'
  | 'new_device'
  | 'impossible_travel'
  | 'risk_engine'
  | 'login_alerts'
  | 'refresh_tokens'
  | 'otp_policy'
  | 'notifications'
  | 'webhooks'
  | 'user_access';

const TABS: { id: SettingsTab; label: string }[] = [
  { id: 'general',          label: 'General' },
  { id: 'session',          label: 'Session Policy' },
  { id: 'password',         label: 'Password Change' },
  { id: 'trusted_devices',  label: 'Trusted Devices' },
  { id: 'fingerprint',      label: 'Fingerprinting' },
  { id: 'new_device',       label: 'New Device' },
  { id: 'impossible_travel',label: 'Impossible Travel' },
  { id: 'risk_engine',      label: 'Risk Engine' },
  { id: 'login_alerts',     label: 'Login Alerts' },
  { id: 'refresh_tokens',   label: 'Refresh Tokens' },
  { id: 'otp_policy',       label: 'OTP Policy' },
  { id: 'notifications',    label: 'Notifications' },
  { id: 'webhooks',         label: 'Webhooks' },
  { id: 'user_access',      label: 'User management access' },
];

// users.* policies (ARCH-08): who may administer end users from an app, with
// a user token. Default: no one (trusted server key or legacy users:admin key only).
const USER_ACCESS_ROWS: PolicyRowSpec[] = [
  { name: 'users.read',    label: 'List and view users' },
  { name: 'users.update',  label: 'Update users' },
  { name: 'users.disable', label: 'Disable and enable users', hint: 'Applies to every user, including other administrators.' },
  { name: 'users.delete',  label: 'Delete users', hint: 'Applies to every user, including other administrators.' },
  { name: 'users.create',  label: 'Create users' },
];

// ── Page ──────────────────────────────────────────────────────────────────────

export default function AuthSettingsPage() {
  const { id: projectId } = useParams<{ id: string }>();
  const [searchParams, setSearchParams] = useSearchParams();
  const selected = searchParams.get('tab');
  const activeTab: SettingsTab = TABS.some(t => t.id === selected) ? selected as SettingsTab : 'general';

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 940 }}>
      <div style={{ marginBottom: 24 }}>
        <h1 style={{ margin: 0, fontSize: 'var(--text-xl)', fontWeight: 700, letterSpacing: '-0.02em', color: 'var(--text-primary)' }}>
          Settings
        </h1>
        <p style={{ margin: '6px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
          Configure authentication behaviour and security policy for this project.
        </p>
      </div>

      {/* Tab bar */}
      <div style={{
        display: 'flex', gap: 2, flexWrap: 'wrap' as const,
        marginBottom: 28, borderBottom: '1px solid var(--border-subtle)',
        paddingBottom: 0,
      }}>
        {TABS.map((t) => (
          <button
            key={t.id}
            onClick={() => setSearchParams(t.id === 'general' ? {} : { tab: t.id })}
            style={{
              padding: '8px 14px',
              fontSize: 'var(--text-xs)',
              fontWeight: activeTab === t.id ? 600 : 500,
              color: activeTab === t.id ? 'var(--accent)' : 'var(--text-secondary)',
              background: 'none', border: 'none', cursor: 'pointer',
              borderBottom: activeTab === t.id ? '2px solid var(--accent)' : '2px solid transparent',
              marginBottom: -1,
              whiteSpace: 'nowrap' as const,
            }}
          >
            {t.label}
          </button>
        ))}
      </div>

      {activeTab === 'general'           && <GeneralTab projectId={projectId!} />}
      {activeTab === 'session'           && <SecurityPolicyTab projectId={projectId!} section="session" />}
      {activeTab === 'password'          && <SecurityPolicyTab projectId={projectId!} section="password" />}
      {activeTab === 'trusted_devices'   && <SecurityPolicyTab projectId={projectId!} section="trusted_devices" />}
      {activeTab === 'fingerprint'       && <SecurityPolicyTab projectId={projectId!} section="fingerprint" />}
      {activeTab === 'new_device'        && <SecurityPolicyTab projectId={projectId!} section="new_device" />}
      {activeTab === 'impossible_travel' && <SecurityPolicyTab projectId={projectId!} section="impossible_travel" />}
      {activeTab === 'risk_engine'       && <SecurityPolicyTab projectId={projectId!} section="risk_engine" />}
      {activeTab === 'login_alerts'      && <SecurityPolicyTab projectId={projectId!} section="login_alerts" />}
      {activeTab === 'refresh_tokens'    && <SecurityPolicyTab projectId={projectId!} section="refresh_tokens" />}
      {activeTab === 'otp_policy'        && <OTPPolicyTab projectId={projectId!} />}
      {activeTab === 'notifications'     && <NotificationPolicyTab projectId={projectId!} />}
      {activeTab === 'webhooks'          && <WebhooksTab projectId={projectId!} />}
      {activeTab === 'user_access'       && (
        <PolicySettings
          projectId={projectId!}
          title="User management access"
          description="Which signed-in users of your app may manage other users through /v1/users. Trusted server keys (and legacy keys with user administration) are always allowed. Users can never update, disable or delete themselves. Roles come from a collection you choose, e.g. members/<user id> with field role."
          rows={USER_ACCESS_ROWS}
        />
      )}
    </div>
  );
}

// ── General Tab (existing settings) ──────────────────────────────────────────

function GeneralTab({ projectId }: { projectId: string }) {
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState(false);

  // Access-token expiry: mode + finite minutes. The minutes field is kept as
  // the raw text the admin typed, so an empty or out-of-range entry is shown
  // as a validation error instead of being silently replaced by a default.
  const [accessMode, setAccessMode] = useState<AccessTokenExpiryMode>('finite');
  const [jwtExpText, setJwtExpText] = useState('');
  const [refreshDays, setRefreshDays] = useState('30');
  const [requireEmailVerification, setRequireEmailVerification] = useState(true);
  const [requirePhoneVerification, setRequirePhoneVerification] = useState(false);
  const [minPasswordLength, setMinPasswordLength] = useState(8);
  const [passwordPolicy, setPasswordPolicy] = useState<'standard' | 'strong'>('standard');
  const [allowPasswordReset, setAllowPasswordReset] = useState(true);
  const [sessionTimeout, setSessionTimeout] = useState('1440');
  const [rateLimitAttempts, setRateLimitAttempts] = useState(5);
  const [allowedOrigins, setAllowedOrigins] = useState<string[]>([]);
  const [originInput, setOriginInput] = useState('');

  // Applies a server-confirmed settings object to the form.
  const applySettings = useCallback((s: AuthSettings) => {
    setAccessMode(modeFromServer(s.access_token_expiry_mode));
    setJwtExpText(String(s.jwt_expiration_minutes));
    setRefreshDays(String(s.refresh_token_days));
    setRequireEmailVerification(s.require_email_verification);
    setRequirePhoneVerification(s.require_phone_verification);
    setMinPasswordLength(s.min_password_length);
    setPasswordPolicy(s.password_policy);
    setAllowPasswordReset(s.allow_password_reset);
    setSessionTimeout(String(s.session_timeout_minutes));
    setRateLimitAttempts(s.rate_limit_attempts);
    setAllowedOrigins(s.allowed_origins ?? []);
  }, []);

  const fetchSettings = useCallback(() => {
    if (!projectId) return;
    setLoading(true);
    authSettingsService.get(projectId)
      .then(applySettings)
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load settings'))
      .finally(() => setLoading(false));
  }, [projectId, applySettings]);

  useEffect(() => { fetchSettings(); }, [fetchSettings]);

  const jwtExpError = validateAccessTokenMinutes(jwtExpText);
  // Validate raw duration input before sending, preserving explicit zero.
  const refreshError = validateDuration(refreshDays, 'Refresh token lifetime', 1, 365);
  const sessionError = validateDuration(sessionTimeout, 'Session timeout', 5, 100000);
  const accessExpiryInvalid = (accessMode === 'finite' && jwtExpError !== null) || refreshError !== null || sessionError !== null;

  async function handleSave() {
    if (saving) return;
    const access = buildAccessTokenExpiryPayload(accessMode, jwtExpText);
    if ('error' in access) { setError(access.error); setSuccess(false); return; }
    if (refreshError || sessionError) { setError(refreshError || sessionError); setSuccess(false); return; }
    const payload: UpdateSettingsPayload = {
      ...access.payload,
      refresh_token_days: Number(refreshDays),
      require_email_verification: requireEmailVerification,
      require_phone_verification: requirePhoneVerification,
      min_password_length: minPasswordLength, password_policy: passwordPolicy,
      allow_password_reset: allowPasswordReset, session_timeout_minutes: Number(sessionTimeout),
      rate_limit_attempts: rateLimitAttempts, allowed_origins: allowedOrigins,
    };
    // "Saving…" until the server answers; success only after it accepted the
    // update, and the form then shows exactly what the server persisted.
    await runSettingsSave(
      () => authSettingsService.update(projectId, payload),
      applySettings,
      (st) => {
        setSaving(st.status === 'saving');
        if (st.status === 'saving') { setError(null); setSuccess(false); }
        if (st.status === 'saved') { setSuccess(true); setTimeout(() => setSuccess(false), 3000); }
        if (st.status === 'error') setError(st.message);
      },
    );
  }

  function addOrigin() {
    const v = originInput.trim();
    if (v && !allowedOrigins.includes(v)) { setAllowedOrigins([...allowedOrigins, v]); setOriginInput(''); }
  }

  if (loading) return <LoadingSkeleton />;

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 28, maxWidth: 600 }}>
      {error && <ErrorBanner message={error} />}
      {success && <SuccessBanner message="Settings saved." />}

      <Section title="JWT Configuration">
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(220px, 1fr))', gap: 16 }}>
          <FormField label="Access Token Expiry">
            <select
              aria-label="Access token expiry mode"
              value={accessMode}
              disabled={saving}
              onChange={(e) => { const mode = e.target.value === 'unlimited' ? 'unlimited' : 'finite'; setAccessMode(mode); setJwtExpText(mode === 'unlimited' ? '0' : jwtExpText === '0' ? '60' : jwtExpText); }}
              style={selectStyle}
            >
              <option value="finite">Expires after a set time</option>
              <option value="unlimited">Unlimited (never expires)</option>
            </select>
          </FormField>
          <FormField label="Refresh Token Lifetime (days)">
            <input type="number" aria-label="Refresh token lifetime in days" min={0} max={365} step={1} value={refreshDays} onChange={(e) => setRefreshDays(e.target.value)} style={inputStyle} aria-invalid={refreshError !== null} disabled={saving} />
            <p style={{ margin: '6px 0 0', fontSize: 'var(--text-xs)', color: refreshError ? 'var(--danger, #dc2626)' : 'var(--text-tertiary)' }}>{refreshError ?? 'Set to 0 for unlimited (no time-based expiry)'}</p>
          </FormField>
        </div>
        {(
          <FormField label="Access Token Expiry (minutes)">
            <input
              type="number" inputMode="numeric" min={0} max={ACCESS_TOKEN_MAX_MINUTES} step={1}
              aria-label="Access token expiry in minutes"
              aria-invalid={jwtExpError !== null}
              value={jwtExpText}
              disabled={saving}
              onChange={(e) => { setJwtExpText(e.target.value); setAccessMode('finite'); }}
              style={{ ...inputStyle, ...(jwtExpError ? { borderColor: 'var(--danger, #dc2626)' } : null) }}
            />
            <p style={{ margin: '6px 0 0', fontSize: 'var(--text-xs)', color: jwtExpError ? 'var(--danger, #dc2626)' : 'var(--text-tertiary)' }}>
              {jwtExpError ?? 'Set to 0 for unlimited (no time-based expiry)'}
            </p>
            <p style={{ margin: '6px 0 0', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
              Applies to newly issued tokens and sessions; existing sessions keep their durations. All new access tokens are checked against their session and stop working on logout, revocation, account disable or session expiry.
            </p>
          </FormField>
        )}
        <FormField label="Session Timeout (minutes)">
          <input type="number" aria-label="Session timeout in minutes" min={0} max={100000} step={1} value={sessionTimeout} onChange={(e) => setSessionTimeout(e.target.value)} style={inputStyle} aria-invalid={sessionError !== null} disabled={saving} />
          <p style={{ margin: '6px 0 0', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
            {sessionError ?? 'Set to 0 for unlimited (no time-based expiry)'}<br />
            Positive values expire new sessions after that many minutes of inactivity. Successful access-token requests renew activity; refresh rotates into a new session.
          </p>
        </FormField>
      </Section>

      <Section title="Password Policy">
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(220px, 1fr))', gap: 16 }}>
          <FormField label="Minimum Password Length">
            <NumberInput value={minPasswordLength} min={6} max={128} onChange={setMinPasswordLength} />
          </FormField>
          <FormField label="Password Strength">
            <select value={passwordPolicy} onChange={(e) => setPasswordPolicy(e.target.value as 'standard' | 'strong')} style={selectStyle}>
              <option value="standard">Standard</option>
              <option value="strong">Strong (uppercase, numbers, symbols)</option>
            </select>
          </FormField>
        </div>
        <ToggleRow label="Allow Password Reset" checked={allowPasswordReset} onChange={setAllowPasswordReset} />
      </Section>

      <Section title="Verification">
        <ToggleRow label="Require Email Verification" checked={requireEmailVerification} onChange={setRequireEmailVerification} />
        <ToggleRow label="Require Phone Verification" checked={requirePhoneVerification} onChange={setRequirePhoneVerification} />
      </Section>

      <Section title="Security">
        <FormField label="Rate Limit (max login attempts before lockout)">
          <NumberInput value={rateLimitAttempts} min={1} max={100} onChange={setRateLimitAttempts} />
        </FormField>
        <FormField label="Allowed Origins">
          <div style={{ display: 'flex', gap: 8, marginBottom: 8 }}>
            <input type="text" placeholder="https://yourapp.com" value={originInput}
              onChange={(e) => setOriginInput(e.target.value)}
              onKeyDown={(e) => { if (e.key === 'Enter') { e.preventDefault(); addOrigin(); } }}
              style={{ ...inputStyle, flex: 1 }} />
            <button onClick={addOrigin} style={addBtnStyle}>Add</button>
          </div>
          <div style={{ display: 'flex', flexWrap: 'wrap' as const, gap: 6 }}>
            {allowedOrigins.map((o) => (
              <span key={o} style={chipStyle}>
                {o}
                <button onClick={() => setAllowedOrigins(allowedOrigins.filter((x) => x !== o))} style={chipRemoveStyle}>×</button>
              </span>
            ))}
          </div>
          {!allowedOrigins.length && <p style={{ margin: 0, fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>No origins — all origins allowed by default.</p>}
        </FormField>
      </Section>

      <SaveRow saving={saving} onSave={handleSave} disabled={accessExpiryInvalid} />
    </div>
  );
}

// ── Security Policy Tab ───────────────────────────────────────────────────────

type PolicySection = 'session' | 'password' | 'trusted_devices' | 'fingerprint' | 'new_device' | 'impossible_travel' | 'risk_engine' | 'login_alerts' | 'refresh_tokens';

function SecurityPolicyTab({ projectId, section }: { projectId: string; section: PolicySection }) {
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState(false);
  const [policy, setPolicy] = useState<SecurityPolicy | null>(null);

  const load = useCallback(() => {
    setLoading(true);
    authSecurityPolicyService.get(projectId)
      .then(setPolicy)
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load security policy'))
      .finally(() => setLoading(false));
  }, [projectId]);

  useEffect(() => { load(); }, [load]);

  async function save(patch: Partial<SecurityPolicy>) {
    if (!policy) return;
    setSaving(true); setError(null); setSuccess(false);
    try {
      const updated = await authSecurityPolicyService.update(projectId, { ...policy, ...patch });
      setPolicy(updated);
      setSuccess(true); setTimeout(() => setSuccess(false), 3000);
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : 'Failed to save');
    } finally { setSaving(false); }
  }

  if (loading) return <LoadingSkeleton />;
  if (!policy) return <ErrorBanner message={error ?? 'Failed to load policy'} />;

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 28, maxWidth: 600 }}>
      {error && <ErrorBanner message={error} />}
      {success && <SuccessBanner message="Security policy saved." />}

      {section === 'session' && <SessionPolicySection policy={policy} saving={saving} onSave={save} />}
      {section === 'password' && <PasswordChangePolicySection policy={policy} saving={saving} onSave={save} />}
      {section === 'trusted_devices' && <TrustedDevicePolicySection policy={policy} saving={saving} onSave={save} />}
      {section === 'fingerprint' && <FingerprintPolicySection policy={policy} saving={saving} onSave={save} />}
      {section === 'new_device' && <NewDevicePolicySection policy={policy} saving={saving} onSave={save} />}
      {section === 'impossible_travel' && <ImpossibleTravelSection policy={policy} saving={saving} onSave={save} />}
      {section === 'risk_engine' && <RiskEngineSection policy={policy} saving={saving} onSave={save} />}
      {section === 'login_alerts' && <LoginAlertsSection policy={policy} saving={saving} onSave={save} />}
      {section === 'refresh_tokens' && <RefreshTokenSection policy={policy} saving={saving} onSave={save} />}
    </div>
  );
}

// ── Section components ────────────────────────────────────────────────────────

type SectionProps = { policy: SecurityPolicy; saving: boolean; onSave: (patch: Partial<SecurityPolicy>) => void };

function SessionPolicySection({ policy: p, saving, onSave }: SectionProps) {
  const [mode, setMode] = useState<SessionMode>(p.session_mode);
  const [maxDevices, setMaxDevices] = useState(p.session_max_devices ?? 5);
  const [behavior, setBehavior] = useState<SessionLimitBehavior>(p.session_limit_behavior);
  const [message, setMessage] = useState(p.session_limit_message);

  return (
    <>
      <Section title="Session Policy" description="Control how many concurrent sessions a user may hold and what happens when the limit is reached.">
        <FormField label="Session Mode">
          <select value={mode} onChange={(e) => setMode(e.target.value as SessionMode)} style={selectStyle}>
            <option value="unlimited">Unlimited Devices (default)</option>
            <option value="single">Single Device</option>
            <option value="max_2">Maximum 2 Devices</option>
            <option value="max_3">Maximum 3 Devices</option>
            <option value="custom">Custom Maximum</option>
          </select>
        </FormField>

        {mode === 'custom' && (
          <FormField label="Maximum Devices">
            <NumberInput value={maxDevices} min={1} max={100} onChange={setMaxDevices} />
          </FormField>
        )}

        <FormField label="When Limit Is Reached">
          <div style={{ display: 'flex', flexDirection: 'column' as const, gap: 8 }}>
            {([
              ['reject',        'Reject new login with message'],
              ['logout_oldest', 'Automatically logout oldest session'],
              ['ask_user',      'Ask user which device to revoke before continuing'],
            ] as [SessionLimitBehavior, string][]).map(([val, label]) => (
              <label key={val} style={{ display: 'flex', alignItems: 'center', gap: 8, cursor: 'pointer', fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>
                <input type="radio" name="behavior" value={val} checked={behavior === val} onChange={() => setBehavior(val)}
                  style={{ accentColor: 'var(--accent)' }} />
                {label}
              </label>
            ))}
          </div>
        </FormField>

        {behavior === 'reject' && (
          <FormField label="Rejection Message">
            <input type="text" value={message} onChange={(e) => setMessage(e.target.value)} style={inputStyle} />
          </FormField>
        )}
      </Section>

      <SaveRow saving={saving} onSave={() => onSave({
        session_mode: mode,
        session_max_devices: mode === 'custom' ? maxDevices : null,
        session_limit_behavior: behavior,
        session_limit_message: message,
      })} />
    </>
  );
}

function PasswordChangePolicySection({ policy: p, saving, onSave }: SectionProps) {
  const [s, setS] = useState({ ...p });
  const toggle = (k: keyof SecurityPolicy) => setS((prev) => ({ ...prev, [k]: !prev[k] }));

  return (
    <>
      <Section title="Password Change Policy" description="Actions taken automatically when a user changes their password.">
        <ToggleRow label="Logout every other device" checked={s.pwd_change_logout_others} onChange={() => toggle('pwd_change_logout_others')} />
        <ToggleRow label="Logout every device including current" checked={s.pwd_change_logout_all} onChange={() => toggle('pwd_change_logout_all')} />
        <ToggleRow label="Revoke all refresh tokens" checked={s.pwd_change_revoke_tokens} onChange={() => toggle('pwd_change_revoke_tokens')} />
        <ToggleRow label="Remove trusted devices" checked={s.pwd_change_remove_trusted} onChange={() => toggle('pwd_change_remove_trusted')} />
        <ToggleRow label="Require login again" checked={s.pwd_change_require_login} onChange={() => toggle('pwd_change_require_login')} />
        <ToggleRow label="Send security email" checked={s.pwd_change_send_email} onChange={() => toggle('pwd_change_send_email')} />
        <ToggleRow label="Send SMS notification" checked={s.pwd_change_send_sms} onChange={() => toggle('pwd_change_send_sms')} />
        <ToggleRow label="Log security event" checked={s.pwd_change_log_event} onChange={() => toggle('pwd_change_log_event')} />
      </Section>
      <SaveRow saving={saving} onSave={() => onSave(s)} />
    </>
  );
}

function TrustedDevicePolicySection({ policy: p, saving, onSave }: SectionProps) {
  const [s, setS] = useState({ ...p });
  const [maxVal, setMaxVal] = useState(p.trusted_devices_max ?? 5);
  const toggle = (k: keyof SecurityPolicy) => setS((prev) => ({ ...prev, [k]: !prev[k] }));

  return (
    <>
      <Section title="Trusted Device Policy" description="Configure how device trust is granted, maintained, and revoked.">
        <ToggleRow label="Enable Trusted Devices" checked={s.trusted_devices_enabled} onChange={() => toggle('trusted_devices_enabled')} />

        <FormField label="Maximum Trusted Devices (leave empty for unlimited)">
          <div style={{ display: 'flex', gap: 10, alignItems: 'center' }}>
            <input type="number" min={1} max={50} value={maxVal}
              onChange={(e) => setMaxVal(parseInt(e.target.value, 10) || 1)}
              style={{ ...inputStyle, width: 100 }} />
            <label style={{ display: 'flex', alignItems: 'center', gap: 6, fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', cursor: 'pointer' }}>
              <input type="checkbox" checked={s.trusted_devices_max === null}
                onChange={(e) => setS((prev) => ({ ...prev, trusted_devices_max: e.target.checked ? null : maxVal }))}
                style={{ accentColor: 'var(--accent)' }} />
              Unlimited
            </label>
          </div>
        </FormField>

        <FormField label="Device Trust Lifetime">
          <select value={s.trusted_device_lifetime}
            onChange={(e) => setS((prev) => ({ ...prev, trusted_device_lifetime: e.target.value as TrustedDeviceLifetime }))}
            style={selectStyle}>
            <option value="30_days">30 Days</option>
            <option value="60_days">60 Days</option>
            <option value="90_days">90 Days</option>
            <option value="forever">Forever</option>
          </select>
        </FormField>

        <ToggleRow label="Require OTP for new device" checked={s.trusted_device_require_otp_new} onChange={() => toggle('trusted_device_require_otp_new')} />
        <ToggleRow label="Skip OTP for trusted device" checked={s.trusted_device_skip_otp_trusted} onChange={() => toggle('trusted_device_skip_otp_trusted')} />
        <ToggleRow label="Require password before trusting device" checked={s.trusted_device_require_password} onChange={() => toggle('trusted_device_require_password')} />
        <ToggleRow label="Allow removing trusted devices" checked={s.trusted_device_allow_remove} onChange={() => toggle('trusted_device_allow_remove')} />
        <ToggleRow label="Allow user to rename trusted devices" checked={s.trusted_device_allow_rename} onChange={() => toggle('trusted_device_allow_rename')} />
        <ToggleRow label="Allow administrator to revoke trust" checked={s.trusted_device_admin_revoke} onChange={() => toggle('trusted_device_admin_revoke')} />
      </Section>
      <SaveRow saving={saving} onSave={() => onSave({
        ...s,
        trusted_devices_max: s.trusted_devices_max === null ? null : maxVal,
      })} />
    </>
  );
}

function FingerprintPolicySection({ policy: p, saving, onSave }: SectionProps) {
  const [s, setS] = useState({ ...p });
  const toggle = (k: keyof SecurityPolicy) => setS((prev) => ({ ...prev, [k]: !prev[k] }));

  return (
    <>
      <Section title="Device Fingerprinting" description="Control what device attributes are stored to identify and track devices across sessions.">
        <ToggleRow label="Enable Device Fingerprinting" checked={s.fingerprint_enabled} onChange={() => toggle('fingerprint_enabled')} />
        <ToggleRow label="Store IP Address" checked={s.fingerprint_store_ip} onChange={() => toggle('fingerprint_store_ip')} />
        <ToggleRow label="Store Location (country, city)" checked={s.fingerprint_store_location} onChange={() => toggle('fingerprint_store_location')} />
        <ToggleRow label="Store SDK / App Version" checked={s.fingerprint_store_sdk} onChange={() => toggle('fingerprint_store_sdk')} />
        <ToggleRow label="Fingerprint survives refresh token rotation" checked={s.fingerprint_survives_refresh} onChange={() => toggle('fingerprint_survives_refresh')} />
      </Section>
      <SaveRow saving={saving} onSave={() => onSave(s)} />
    </>
  );
}

function NewDevicePolicySection({ policy: p, saving, onSave }: SectionProps) {
  const [s, setS] = useState({ ...p });
  const toggle = (k: keyof SecurityPolicy) => setS((prev) => ({ ...prev, [k]: !prev[k] }));

  return (
    <>
      <Section title="New Device Login" description="Actions triggered when a login is detected from a device fingerprint that has never been seen before.">
        <ToggleRow label="Send email alert" checked={s.new_device_send_email} onChange={() => toggle('new_device_send_email')} />
        <ToggleRow label="Send SMS alert (optional)" checked={s.new_device_send_sms} onChange={() => toggle('new_device_send_sms')} />
        <ToggleRow label="Log security event" checked={s.new_device_log_event} onChange={() => toggle('new_device_log_event')} />
        <ToggleRow label="Mark new device as untrusted" checked={s.new_device_mark_untrusted} onChange={() => toggle('new_device_mark_untrusted')} />
      </Section>
      <SaveRow saving={saving} onSave={() => onSave(s)} />
    </>
  );
}

function ImpossibleTravelSection({ policy: p, saving, onSave }: SectionProps) {
  const [s, setS] = useState({ ...p });
  const [window_, setWindow] = useState(p.impossible_travel_window_minutes);
  const toggle = (k: keyof SecurityPolicy) => setS((prev) => ({ ...prev, [k]: !prev[k] }));

  return (
    <>
      <Section title="Impossible Travel Detection" description="Detect geographically impossible logins — e.g. Kenya then Germany within 5 minutes — and take automated security action.">
        <ToggleRow label="Enable Impossible Travel Detection" checked={s.impossible_travel_enabled} onChange={() => toggle('impossible_travel_enabled')} />
        <FormField label="Detection Window (minutes)">
          <NumberInput value={window_} min={10} max={480} onChange={setWindow} />
        </FormField>
        <ToggleRow label="Send email alert" checked={s.impossible_travel_send_email} onChange={() => toggle('impossible_travel_send_email')} />
        <ToggleRow label="Send SMS alert (optional)" checked={s.impossible_travel_send_sms} onChange={() => toggle('impossible_travel_send_sms')} />
        <ToggleRow label="Require OTP after detection" checked={s.impossible_travel_require_otp} onChange={() => toggle('impossible_travel_require_otp')} />
        <ToggleRow label="Require full reauthentication" checked={s.impossible_travel_require_reauth} onChange={() => toggle('impossible_travel_require_reauth')} />
      </Section>
      <SaveRow saving={saving} onSave={() => onSave({ ...s, impossible_travel_window_minutes: window_ })} />
    </>
  );
}

function RiskEngineSection({ policy: p, saving, onSave }: SectionProps) {
  const [s, setS] = useState({ ...p });
  const toggle = (k: keyof SecurityPolicy) => setS((prev) => ({ ...prev, [k]: !prev[k] }));

  return (
    <>
      <Section title="Risk Engine" description="Automatically classify each login with a risk level (Low / Medium / High / Critical) and enforce actions on high-risk events.">
        <ToggleRow label="Enable Risk Engine" checked={s.risk_engine_enabled} onChange={() => toggle('risk_engine_enabled')} />

        <div style={{ marginTop: 8, paddingTop: 16, borderTop: '1px solid var(--border-default)' }}>
          <p style={{ margin: '0 0 12px', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', textTransform: 'uppercase' as const, letterSpacing: '0.05em', fontWeight: 'var(--font-semibold)' }}>
            High Risk Actions
          </p>
          <ToggleRow label="Require OTP" checked={s.risk_high_require_otp} onChange={() => toggle('risk_high_require_otp')} />
          <ToggleRow label="Notify user" checked={s.risk_high_notify_user} onChange={() => toggle('risk_high_notify_user')} />
          <ToggleRow label="Log security event" checked={s.risk_high_log_event} onChange={() => toggle('risk_high_log_event')} />
        </div>

        <div style={{ marginTop: 16, padding: '12px 14px', borderRadius: 'var(--radius-md)', backgroundColor: 'var(--bg-secondary)', border: '1px solid var(--border-default)', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>
          <strong style={{ color: 'var(--text-primary)' }}>Risk Factors:</strong> New Country · New Device · Unknown Browser · VPN · Tor · Impossible Travel · Too Many Logins · Blocked IP · Failed OTP
        </div>
      </Section>
      <SaveRow saving={saving} onSave={() => onSave(s)} />
    </>
  );
}

function LoginAlertsSection({ policy: p, saving, onSave }: SectionProps) {
  const [s, setS] = useState({ ...p });
  const toggle = (k: keyof SecurityPolicy) => setS((prev) => ({ ...prev, [k]: !prev[k] }));

  return (
    <>
      <Section title="Login Alerts" description="Send notifications to users when they sign in. Suppressed for trusted devices unless overridden.">
        <ToggleRow label="Send email on every login" checked={s.login_alert_email} onChange={() => toggle('login_alert_email')} />
        <ToggleRow label="Send SMS on every login" checked={s.login_alert_sms} onChange={() => toggle('login_alert_sms')} />
        <ToggleRow label="Only send alerts for trusted devices" checked={s.login_alert_trusted_only} onChange={() => toggle('login_alert_trusted_only')} />
      </Section>
      <SaveRow saving={saving} onSave={() => onSave(s)} />
    </>
  );
}

function RefreshTokenSection({ policy: p, saving, onSave }: SectionProps) {
  const [s, setS] = useState({ ...p });
  const [reuseInterval, setReuseInterval] = useState(p.refresh_token_reuse_interval_seconds);
  const toggle = (k: keyof SecurityPolicy) => setS((prev) => ({ ...prev, [k]: !prev[k] }));

  return (
    <>
      <Section title="Refresh Token Policy" description="Control how refresh tokens are rotated and reused.">
        <ToggleRow label="Enable refresh token rotation" checked={s.refresh_token_rotation} onChange={() => toggle('refresh_token_rotation')} />
        <FormField label="Reuse Interval (seconds) — allow reuse within this window after rotation">
          <NumberInput value={reuseInterval} min={0} max={300} onChange={setReuseInterval} />
        </FormField>
      </Section>
      <SaveRow saving={saving} onSave={() => onSave({ ...s, refresh_token_reuse_interval_seconds: reuseInterval })} />
    </>
  );
}

// ── Shared UI primitives ──────────────────────────────────────────────────────

function Section({ title, description, children }: { title: string; description?: string; children: React.ReactNode }) {
  return (
    <div>
      <div style={{
        fontSize: '0.65rem', fontWeight: 'var(--font-semibold)', letterSpacing: '0.06em',
        textTransform: 'uppercase' as const, color: 'var(--text-tertiary)',
        marginBottom: description ? 4 : 14,
        paddingBottom: description ? 0 : 10,
        borderBottom: description ? 'none' : '1px solid var(--border-default)',
      }}>
        {title}
      </div>
      {description && (
        <p style={{ margin: '0 0 14px', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', paddingBottom: 10, borderBottom: '1px solid var(--border-default)' }}>
          {description}
        </p>
      )}
      <div style={{ display: 'flex', flexDirection: 'column' as const, gap: 14 }}>
        {children}
      </div>
    </div>
  );
}

function FormField({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div>
      <label style={{ display: 'block', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)', marginBottom: 6, textTransform: 'uppercase' as const, letterSpacing: '0.04em' }}>
        {label}
      </label>
      {children}
    </div>
  );
}

function NumberInput({ value, min, max, onChange }: { value: number; min: number; max: number; onChange: (v: number) => void }) {
  return (
    <input type="number" min={min} max={max} value={value}
      onChange={(e) => onChange(parseInt(e.target.value, 10) || min)}
      style={inputStyle} />
  );
}

function ToggleRow({ label, description, checked, onChange }: { label: string; description?: string; checked: boolean; onChange: (v: boolean) => void }) {
  return (
    <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', gap: 12 }}>
      <div>
        <div style={{ fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>{label}</div>
        {description && <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginTop: 2 }}>{description}</div>}
      </div>
      <button role="switch" aria-checked={checked} onClick={() => onChange(!checked)} style={{
        flexShrink: 0, width: 40, height: 22, borderRadius: 'var(--radius-full)',
        backgroundColor: checked ? 'var(--accent)' : 'var(--bg-tertiary)',
        border: '1px solid var(--border-default)', cursor: 'pointer', padding: 2,
        transition: 'background-color var(--transition-fast)', display: 'flex', alignItems: 'center',
      }}>
        <div style={{
          width: 16, height: 16, borderRadius: '50%',
          backgroundColor: checked ? 'var(--text-on-accent)' : 'var(--text-tertiary)',
          transform: checked ? 'translateX(18px)' : 'translateX(0)',
          transition: 'transform var(--transition-fast)',
        }} />
      </button>
    </div>
  );
}

function SaveRow({ saving, onSave, disabled = false }: { saving: boolean; onSave: () => void; disabled?: boolean }) {
  const inactive = saving || disabled;
  return (
    <div style={{ display: 'flex', justifyContent: 'flex-end' }}>
      <button onClick={onSave} disabled={inactive} aria-busy={saving} style={{
        height: 38, padding: '0 20px', borderRadius: 'var(--radius-md)', border: 'none',
        backgroundColor: 'var(--accent)', color: 'var(--text-on-accent)', fontSize: 'var(--text-sm)',
        fontWeight: 'var(--font-medium)', cursor: inactive ? 'default' : 'pointer', opacity: inactive ? 0.7 : 1,
      }}>
        {saving ? 'Saving…' : 'Save Changes'}
      </button>
    </div>
  );
}

function LoadingSkeleton() {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
      {[1, 2, 3].map((i) => (
        <div key={i} style={{ height: 100, borderRadius: 'var(--radius-lg)', backgroundColor: 'var(--bg-secondary)', border: '1px solid var(--border-default)', animation: 'pulse 1.5s ease-in-out infinite' }} />
      ))}
      <style>{`@keyframes pulse{0%,100%{opacity:1}50%{opacity:.5}}`}</style>
    </div>
  );
}

function ErrorBanner({ message }: { message: string }) {
  return (
    <div style={{ padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: 'rgba(220,38,38,0.08)', border: '1px solid rgba(220,38,38,0.2)', fontSize: 'var(--text-sm)', color: 'var(--error)', marginBottom: 4 }}>
      {message}
    </div>
  );
}

function SuccessBanner({ message }: { message: string }) {
  return (
    <div style={{ padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: 'rgba(22,163,74,0.08)', border: '1px solid rgba(22,163,74,0.2)', fontSize: 'var(--text-sm)', color: '#16a34a', marginBottom: 4 }}>
      {message}
    </div>
  );
}

// ── Styles ────────────────────────────────────────────────────────────────────

const inputStyle: React.CSSProperties = {
  width: '100%', height: 38, padding: '0 12px',
  borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)',
  backgroundColor: 'var(--bg-tertiary)', color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)', outline: 'none', boxSizing: 'border-box',
};

const selectStyle: React.CSSProperties = {
  width: '100%', height: 38, padding: '0 12px',
  borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)',
  backgroundColor: 'var(--bg-tertiary)', color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)', outline: 'none', cursor: 'pointer',
};

const addBtnStyle: React.CSSProperties = {
  height: 38, padding: '0 14px', borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-tertiary)',
  color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer',
};

const chipStyle: React.CSSProperties = {
  display: 'inline-flex', alignItems: 'center', gap: 6, padding: '3px 10px',
  borderRadius: 'var(--radius-full)', border: '1px solid var(--border-default)',
  backgroundColor: 'var(--bg-tertiary)', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)',
};

const chipRemoveStyle: React.CSSProperties = {
  background: 'none', border: 'none', cursor: 'pointer',
  color: 'var(--text-tertiary)', padding: 0, fontSize: 12, lineHeight: '1',
};

// ── OTP Policy Tab ────────────────────────────────────────────────────────────

function OTPPolicyTab({ projectId }: { projectId: string }) {
  const [policy, setPolicy] = useState<OTPPolicy | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState(false);

  useEffect(() => {
    authOTPPolicyService.get(projectId)
      .then(setPolicy)
      .catch(() => setError('Failed to load OTP policy'))
      .finally(() => setLoading(false));
  }, [projectId]);

  const handleSave = async () => {
    if (!policy) return;
    setSaving(true); setError(''); setSuccess(false);
    try {
      const updated = await authOTPPolicyService.update(projectId, policy);
      setPolicy(updated);
      setSuccess(true);
      setTimeout(() => setSuccess(false), 2000);
    } catch {
      setError('Failed to save OTP policy');
    } finally {
      setSaving(false);
    }
  };

  if (loading) return <p style={{ color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>Loading…</p>;
  if (!policy) return null;

  const emailDefaults: EmailOTPPolicy = { expiry_minutes: 10, max_verification_attempts: 5, lock_duration_minutes: 60,
    min_resend_interval_seconds: 30, max_per_minute: 6, max_per_hour: 30, max_per_day: 100,
    max_per_ip_per_hour: 30, max_per_email_per_hour: 6, max_per_device_per_hour: 30 };
  const emailField = (label: string, key: keyof EmailOTPPolicy) => policy.email_policy && <div style={{ marginBottom: 16 }} key={key}>
    <label style={labelStyle}>{label}</label>
    <input type="number" min={key.startsWith('project_') ? 0 : 1} value={policy.email_policy[key] ?? 0} onChange={e => setPolicy({ ...policy, email_policy: { ...policy.email_policy!, [key]: Number(e.target.value) } })} style={inputStyle} />
  </div>;

  const field = (label: string, key: keyof OTPPolicy, type: 'number' | 'text' = 'number') => (
    <div style={{ marginBottom: 16 }}>
      <label style={labelStyle}>{label}</label>
      <input
        type={type}
        value={String(policy[key] ?? '')}
        onChange={(e) => setPolicy({ ...policy, [key]: type === 'number' ? Number(e.target.value) : e.target.value })}
        style={inputStyle}
      />
    </div>
  );

  return (
    <div>
      <SectionHeader title="OTP Policy" desc="Configure code generation, rate limiting, and lockout behaviour." />

      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '0 24px' }}>
        <div>
          <FieldLabel>OTP Format</FieldLabel>
          <select
            value={policy.otp_format}
            onChange={(e) => setPolicy({ ...policy, otp_format: e.target.value as OTPFormat })}
            style={inputStyle}
          >
            <option value="numeric">Numeric (0–9)</option>
            <option value="alphanumeric">Alphanumeric (A–Z, 0–9)</option>
            <option value="alpha">Alphabetic (A–Z)</option>
          </select>
        </div>
        {field('OTP Length', 'otp_length')}
        {field('Expiry (minutes)', 'otp_expiry_minutes')}
        {field('Max Verification Attempts', 'max_verification_attempts')}
        {field('Lock Duration (minutes)', 'lock_duration_minutes')}
        {field('Permanent Lock Threshold', 'permanent_lock_threshold')}
        {field('Min Resend Interval (seconds)', 'min_resend_interval_seconds')}
        {field('Max Per Hour (per target)', 'max_per_hour')}
        {field('Max Per Day (per target)', 'max_per_day')}
        {field('Max Per IP Per Hour', 'max_per_ip_per_hour')}
      </div>

      <div style={{ marginTop: 8 }}>
        {field('Rate Limit Message', 'rate_limit_message', 'text')}
        {field('Cooldown Message', 'cooldown_message', 'text')}
        {field('Lock Message', 'lock_message', 'text')}
      </div>

      <section aria-label="Email OTP policy" style={{ borderTop: '1px solid var(--border-default)', paddingTop: 20, marginTop: 20 }}>
        <h3>Independent email OTP policy</h3>
        <p style={{ color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>Existing projects keep their shared limits until this is enabled. Email limits do not change SMS credits or SMS OTP limits.</p>
        <label><input type="checkbox" checked={Boolean(policy.email_policy)} onChange={e => setPolicy({ ...policy, email_policy: e.target.checked ? emailDefaults : null })} /> Use separate email limits</label>
        {policy.email_policy && <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))', gap: '0 18px', marginTop: 16 }}>
          {emailField('Email expiry (minutes)', 'expiry_minutes')}
          {emailField('Email resend cooldown (seconds)', 'min_resend_interval_seconds')}
          {emailField('Email per minute', 'max_per_minute')}
          {emailField('Email per hour', 'max_per_hour')}
          {emailField('Email per target hour', 'max_per_email_per_hour')}
          {emailField('Email per target day', 'max_per_day')}
          {emailField('Email per IP hour', 'max_per_ip_per_hour')}
          {emailField('Email per device hour', 'max_per_device_per_hour')}
          {emailField('Email verification attempts', 'max_verification_attempts')}
          {emailField('Email block (minutes)', 'lock_duration_minutes')}
          <p>Project quotas use rolling windows; 0 keeps the existing unlimited aggregate quota.</p>
          {emailField('Project email per rolling hour (0 = unlimited)', 'project_hour_cap')}
          {emailField('Project email per rolling day (0 = unlimited)', 'project_day_cap')}
          {emailField('Project email per rolling 30 days (0 = unlimited)', 'project_month_cap')}
        </div>}
      </section>

      {error && <p style={errorStyle}>{error}</p>}
      {success && <p style={successStyle}>OTP policy saved.</p>}

      <button onClick={handleSave} disabled={saving} style={primaryBtn}>
        {saving ? 'Saving…' : 'Save OTP Policy'}
      </button>
    </div>
  );
}

// ── Notification Policy Tab ───────────────────────────────────────────────────

function NotificationPolicyTab({ projectId }: { projectId: string }) {
  const [policies, setPolicies] = useState<NotificationPolicy[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState<string | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    authNotificationPolicyService.listAll(projectId)
      .then(setPolicies)
      .catch(() => setError('Failed to load notification policies'))
      .finally(() => setLoading(false));
  }, [projectId]);

  const toggle = async (p: NotificationPolicy, channel: 'send_email' | 'send_sms' | 'send_push' | 'send_webhook') => {
    setSaving(p.event_type); setError('');
    const updated = { ...p, [channel]: !p[channel] };
    try {
      const result = await authNotificationPolicyService.update(projectId, p.event_type, updated);
      setPolicies((prev) => prev.map((x) => x.event_type === p.event_type ? result : x));
    } catch {
      setError(`Failed to update policy for ${p.event_type}`);
    } finally {
      setSaving(null);
    }
  };

  if (loading) return <p style={{ color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>Loading…</p>;

  return (
    <div>
      <SectionHeader title="Notification Policy" desc="Control which channels are triggered for each auth event. Changes take effect immediately — no SDK changes required." />
      {error && <p style={errorStyle}>{error}</p>}

      <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 'var(--text-sm)' }}>
        <thead>
          <tr style={{ borderBottom: '1px solid var(--border-default)' }}>
            <th style={{ textAlign: 'left', padding: '8px 0', color: 'var(--text-secondary)', fontWeight: 'var(--font-medium)', fontSize: 'var(--text-xs)', textTransform: 'uppercase' }}>Event</th>
            {(['Email', 'SMS', 'Push', 'Webhook'] as const).map((ch) => (
              <th key={ch} style={{ textAlign: 'center', padding: '8px 12px', color: 'var(--text-secondary)', fontWeight: 'var(--font-medium)', fontSize: 'var(--text-xs)', textTransform: 'uppercase' }}>{ch}</th>
            ))}
          </tr>
        </thead>
        <tbody>
          {policies.map((p) => (
            <tr key={p.event_type} style={{ borderBottom: '1px solid var(--border-muted)', opacity: saving === p.event_type ? 0.6 : 1 }}>
              <td style={{ padding: '10px 0', color: 'var(--text-primary)', fontSize: 'var(--text-sm)' }}>
                {NOTIFICATION_EVENT_LABELS[p.event_type] ?? p.event_type}
                <span style={{ display: 'block', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginTop: 2 }}>{p.event_type}</span>
              </td>
              {(['send_email', 'send_sms', 'send_push', 'send_webhook'] as const).map((ch) => (
                <td key={ch} style={{ textAlign: 'center', padding: '10px 12px' }}>
                  <input
                    type="checkbox"
                    checked={!!p[ch]}
                    onChange={() => toggle(p, ch)}
                    disabled={saving === p.event_type}
                    style={{ width: 16, height: 16, cursor: 'pointer', accentColor: 'var(--accent)' }}
                  />
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

// ── Webhooks Tab ──────────────────────────────────────────────────────────────

function WebhooksTab({ projectId }: { projectId: string }) {
  const [webhooks, setWebhooks] = useState<AuthWebhook[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [showCreate, setShowCreate] = useState(false);
  const [selected, setSelected] = useState<AuthWebhook | null>(null);
  const [deliveries, setDeliveries] = useState<WebhookDelivery[] | null>(null);

  const load = useCallback(() => {
    authWebhookService.list(projectId)
      .then(setWebhooks)
      .catch(() => setError('Failed to load webhooks'))
      .finally(() => setLoading(false));
  }, [projectId]);

  useEffect(() => { load(); }, [load]);

  const handleDelete = async (id: string) => {
    if (!confirm('Delete this webhook?')) return;
    try {
      await authWebhookService.remove(projectId, id);
      setWebhooks((prev) => prev.filter((w) => w.id !== id));
    } catch {
      setError('Failed to delete webhook');
    }
  };

  const handleViewDeliveries = async (w: AuthWebhook) => {
    setSelected(w);
    const d = await authWebhookService.listDeliveries(projectId, w.id);
    setDeliveries(d);
  };

  if (loading) return <p style={{ color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>Loading…</p>;

  return (
    <div>
      <SectionHeader title="Webhooks" desc="Register HTTP endpoints to receive auth events signed with HMAC-SHA256." />
      {error && <p style={errorStyle}>{error}</p>}

      <button onClick={() => setShowCreate(true)} style={{ ...primaryBtn, marginBottom: 20 }}>+ Add Webhook</button>

      {webhooks.length === 0 ? (
        <p style={{ color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>No webhooks configured.</p>
      ) : (
        webhooks.map((w) => (
          <div key={w.id} style={{ border: '1px solid var(--border-default)', borderRadius: 8, padding: '14px 16px', marginBottom: 12, background: 'var(--bg-elevated)' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
              <div>
                <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 4 }}>
                  <span style={{ fontWeight: 'var(--font-semibold)', fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>{w.url}</span>
                  <span style={{ fontSize: 11, padding: '2px 7px', borderRadius: 99, background: w.enabled ? '#16a34a22' : 'var(--bg-hover)', color: w.enabled ? '#16a34a' : 'var(--text-tertiary)', fontWeight: 'var(--font-medium)' }}>
                    {w.enabled ? 'ACTIVE' : 'DISABLED'}
                  </span>
                </div>
                {w.description && <p style={{ margin: 0, fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>{w.description}</p>}
                <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4, marginTop: 8 }}>
                  {w.events.map((ev) => (
                    <span key={ev} style={{ fontSize: 11, padding: '2px 6px', borderRadius: 4, background: 'var(--bg-hover)', color: 'var(--text-secondary)' }}>{ev}</span>
                  ))}
                </div>
              </div>
              <div style={{ display: 'flex', gap: 8 }}>
                <button onClick={() => handleViewDeliveries(w)} style={ghostBtn}>Deliveries</button>
                <button onClick={() => handleDelete(w.id)} style={{ ...ghostBtn, color: '#ef4444' }}>Delete</button>
              </div>
            </div>
          </div>
        ))
      )}

      {showCreate && (
        <WebhookCreateModal
          projectId={projectId}
          onClose={() => setShowCreate(false)}
          onCreated={(w) => { setWebhooks((prev) => [w, ...prev]); setShowCreate(false); }}
        />
      )}

      {selected && deliveries !== null && (
        <WebhookDeliveriesModal
          webhook={selected}
          deliveries={deliveries}
          onClose={() => { setSelected(null); setDeliveries(null); }}
        />
      )}
    </div>
  );
}

function WebhookCreateModal({ projectId, onClose, onCreated }: {
  projectId: string;
  onClose: () => void;
  onCreated: (w: AuthWebhook) => void;
}) {
  const [url, setUrl] = useState('');
  const [secret, setSecret] = useState('');
  const [description, setDescription] = useState('');
  const [events, setEvents] = useState<string[]>([]);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  const toggleEvent = (ev: string) => {
    setEvents((prev) => prev.includes(ev) ? prev.filter((e) => e !== ev) : [...prev, ev]);
  };

  const handleCreate = async () => {
    if (!url || !secret || events.length === 0) {
      setError('URL, secret, and at least one event are required');
      return;
    }
    setSaving(true); setError('');
    try {
      const created = await authWebhookService.create(projectId, { url, secret, description, events });
      onCreated(created);
    } catch {
      setError('Failed to create webhook');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div style={overlayStyle}>
      <div style={modalStyle}>
        <h3 style={{ margin: '0 0 16px', fontSize: 'var(--text-base)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>Create Webhook</h3>

        <FieldLabel>Endpoint URL</FieldLabel>
        <input type="url" value={url} onChange={(e) => setUrl(e.target.value)} placeholder="https://yourapp.com/webhooks/auth" style={{ ...inputStyle, marginBottom: 12 }} />

        <FieldLabel>Signing Secret</FieldLabel>
        <input type="text" value={secret} onChange={(e) => setSecret(e.target.value)} placeholder="Minimum 16 characters" style={{ ...inputStyle, marginBottom: 12 }} />

        <FieldLabel>Description (optional)</FieldLabel>
        <input type="text" value={description} onChange={(e) => setDescription(e.target.value)} style={{ ...inputStyle, marginBottom: 16 }} />

        <FieldLabel>Subscribe to Events</FieldLabel>
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6, marginBottom: 16, maxHeight: 200, overflowY: 'auto' }}>
          {WEBHOOK_EVENTS.map((ev) => (
            <label key={ev} style={{ display: 'flex', alignItems: 'center', gap: 8, cursor: 'pointer', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>
              <input type="checkbox" checked={events.includes(ev)} onChange={() => toggleEvent(ev)} style={{ accentColor: 'var(--accent)' }} />
              {ev}
            </label>
          ))}
        </div>

        {error && <p style={errorStyle}>{error}</p>}
        <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
          <button onClick={onClose} style={ghostBtn}>Cancel</button>
          <button onClick={handleCreate} disabled={saving} style={primaryBtn}>{saving ? 'Creating…' : 'Create'}</button>
        </div>
      </div>
    </div>
  );
}

function WebhookDeliveriesModal({ webhook, deliveries, onClose }: {
  webhook: AuthWebhook;
  deliveries: WebhookDelivery[];
  onClose: () => void;
}) {
  const statusColor = (s: string) => s === 'delivered' ? '#16a34a' : s === 'failed' ? '#ef4444' : '#d97706';

  return (
    <div style={overlayStyle}>
      <div style={{ ...modalStyle, maxWidth: 680, maxHeight: '80vh', display: 'flex', flexDirection: 'column' }}>
        <h3 style={{ margin: '0 0 4px', fontSize: 'var(--text-base)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>Delivery Log</h3>
        <p style={{ margin: '0 0 16px', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>{webhook.url}</p>

        <div style={{ overflowY: 'auto', flex: 1 }}>
          {deliveries.length === 0 ? (
            <p style={{ color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>No deliveries yet.</p>
          ) : (
            deliveries.map((d) => (
              <div key={d.id} style={{ borderBottom: '1px solid var(--border-muted)', padding: '10px 0' }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 4 }}>
                  <span style={{ fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)' }}>{d.event_type}</span>
                  <span style={{ fontSize: 11, fontWeight: 'var(--font-semibold)', color: statusColor(d.status), textTransform: 'uppercase' }}>{d.status}</span>
                </div>
                <div style={{ display: 'flex', gap: 16, fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
                  <span>Attempts: {d.attempt_count}</span>
                  {d.response_status && <span>HTTP {d.response_status}</span>}
                  <span>{new Date(d.created_at).toLocaleString()}</span>
                </div>
              </div>
            ))
          )}
        </div>

        <div style={{ marginTop: 16, textAlign: 'right' }}>
          <button onClick={onClose} style={ghostBtn}>Close</button>
        </div>
      </div>
    </div>
  );
}

// ── Shared helper components ──────────────────────────────────────────────────

function SectionHeader({ title, desc }: { title: string; desc: string }) {
  return (
    <div style={{ marginBottom: 24 }}>
      <h2 style={{ margin: '0 0 6px', fontSize: 'var(--text-base)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>{title}</h2>
      <p style={{ margin: 0, fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>{desc}</p>
    </div>
  );
}

function FieldLabel({ children }: { children: React.ReactNode }) {
  return (
    <label style={{ display: 'block', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)', marginBottom: 6, textTransform: 'uppercase', letterSpacing: '0.04em' }}>
      {children}
    </label>
  );
}

const overlayStyle: React.CSSProperties = {
  position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.5)', display: 'flex',
  alignItems: 'center', justifyContent: 'center', zIndex: 1000,
};

const modalStyle: React.CSSProperties = {
  background: 'var(--bg-elevated)', border: '1px solid var(--border-default)',
  borderRadius: 12, padding: 24, width: '90%', maxWidth: 480,
};

const primaryBtn: React.CSSProperties = {
  padding: '9px 18px', background: 'var(--accent)', color: 'var(--text-on-accent)',
  border: 'none', borderRadius: 6, cursor: 'pointer',
  fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)',
};

const ghostBtn: React.CSSProperties = {
  padding: '7px 14px', background: 'none', border: '1px solid var(--border-default)',
  borderRadius: 6, cursor: 'pointer', color: 'var(--text-secondary)',
  fontSize: 'var(--text-sm)',
};

const labelStyle: React.CSSProperties = {
  display: 'block', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)',
  color: 'var(--text-secondary)', marginBottom: 6, textTransform: 'uppercase', letterSpacing: '0.04em',
};

const errorStyle: React.CSSProperties = {
  color: '#ef4444', fontSize: 'var(--text-xs)', margin: '8px 0',
};

const successStyle: React.CSSProperties = {
  color: '#16a34a', fontSize: 'var(--text-xs)', margin: '8px 0',
};
