import { useEffect, useState } from 'react';
import { useParams, useLocation } from 'react-router-dom';
import { isAxiosError } from 'axios';
import { ApiError } from '../../../services/api';
import * as paymentSvc from '../../../services/payment.service';
import type {
  PaymentGateway,
  SaveGatewayRequest,
  StripeGateway,
  SaveStripeGatewayRequest,
  StripeGatewayHealth,
} from '../../../services/payment.service';
import PolicySettings from '../../../components/security/PolicySettings';
import { MerchantOperationsNote, StripeWebhookEndpoint, WaafiCallbackHosts } from '../../../components/security/PaymentSecurity';

type GatewayTab = 'waafipay' | 'stripe';

function gatewaySettingsError(error: unknown, fallback: string): string {
  if (error instanceof ApiError && error.status && error.status >= 400 && error.status < 500) {
    return error.message || fallback;
  }
  if (isAxiosError(error) && error.response && error.response.status >= 400 && error.response.status < 500) {
    const message = error.response.data?.error?.message ?? error.response.data?.message;
    if (typeof message === 'string' && message) return message;
  }
  return fallback;
}

const EMPTY_WAAFI: SaveGatewayRequest = {
  merchant_uid: '',
  api_user_id: '',
  api_key: '',
  api_url: '',
  environment: 'sandbox',
};

const EMPTY_STRIPE: SaveStripeGatewayRequest = {
  restricted_key: '',
  publishable_key: '',
  webhook_secret: '',
  environment: 'sandbox',
};

export default function PaymentGateways() {
  const { id: projectId } = useParams<{ id: string }>();
  return <GatewaySettings key={projectId} projectId={projectId} />;
}

function GatewaySettings({ projectId }: { projectId?: string }) {
  const location = useLocation();

  // Derive initial tab from navigation state (Overview "Set Up Stripe" passes { tab: 'stripe' })
  const initialTab: GatewayTab =
    (location.state as { tab?: string } | null)?.tab === 'stripe' ? 'stripe' : 'waafipay';

  const [activeTab, setActiveTab] = useState<GatewayTab>(initialTab);

  // ── WaafiPay state ─────────────────────────────────────────────────────────
  const [waafiGw, setWaafiGw] = useState<PaymentGateway | null>(null);
  const [waafiForm, setWaafiForm] = useState<SaveGatewayRequest>(EMPTY_WAAFI);
  const [waafiUnavailable, setWaafiUnavailable] = useState(false);
  const [waafiLoading, setWaafiLoading] = useState(true);
  const [waafiSaving, setWaafiSaving] = useState(false);
  const [waafiCheckingHealth, setWaafiCheckingHealth] = useState(false);
  const [waafiSuccess, setWaafiSuccess] = useState('');
  const [waafiNotice, setWaafiNotice] = useState('');
  const [waafiError, setWaafiError] = useState('');
  const [waafiHPPRequested, setWaafiHPPRequested] = useState(false);

  // ── Stripe state ───────────────────────────────────────────────────────────
  const [stripeGw, setStripeGw] = useState<StripeGateway | null>(null);
  const [stripeForm, setStripeForm] = useState<SaveStripeGatewayRequest>(EMPTY_STRIPE);
  const [stripeUnavailable, setStripeUnavailable] = useState(false);
  const [stripeLoading, setStripeLoading] = useState(true);
  const [stripeSaving, setStripeSaving] = useState(false);
  const [stripeSuccess, setStripeSuccess] = useState('');
  const [stripeError, setStripeError] = useState('');
  const [, setStripeHealth] = useState<StripeGatewayHealth | null>(null);
  const [stripeCheckingHealth, setStripeCheckingHealth] = useState(false);

  // ── Load WaafiPay ──────────────────────────────────────────────────────────
  useEffect(() => {
    if (!projectId) return;
    let current = true;
    paymentSvc.getGateway(projectId)
      .then(res => {
        if (!current) return;
        const gw = res.data?.data;
        if (res.data?.success !== true || !gw || typeof gw.id !== 'string' || !gw.id ||
            !['active', 'inactive'].includes(gw.status) ||
            !['sandbox', 'production'].includes(gw.environment) ||
            typeof gw.health_message !== 'string' || typeof gw.health_status !== 'string' ||
            gw.project_id !== projectId || typeof gw.merchant_uid !== 'string' ||
            typeof gw.api_user_id !== 'string' || typeof gw.api_url !== 'string') {
          setWaafiUnavailable(true);
        } else {
          setWaafiGw(gw);
          setWaafiForm(f => ({
            ...f,
            merchant_uid: gw.merchant_uid,
            api_user_id: gw.api_user_id,
            api_url: gw.api_url,
            environment: gw.environment,
          }));
        }
      })
      .catch((error: unknown) => {
        if (!current) return;
        if (!(error instanceof ApiError && error.status === 404 &&
              error.message === 'payment gateway not found for this project')) {
          setWaafiUnavailable(true);
        }
      })
      .finally(() => { if (current) setWaafiLoading(false); });
    return () => { current = false; };
  }, [projectId]);

  // ── Load Stripe ────────────────────────────────────────────────────────────
  useEffect(() => {
    if (!projectId) return;
    let current = true;
    paymentSvc.getStripeGateway(projectId)
      .then(res => {
        if (!current) return;
        const gw = res.data?.data;
        if (res.data?.success !== true || !gw || typeof gw.id !== 'string' || !gw.id ||
            !['active', 'inactive'].includes(gw.status) ||
            !['sandbox', 'production'].includes(gw.environment) ||
            typeof gw.api_version !== 'string' || typeof gw.publishable_key !== 'string' ||
            typeof gw.has_restricted_key !== 'boolean' ||
            typeof gw.has_webhook_secret !== 'boolean') {
          setStripeUnavailable(true);
        } else {
          setStripeGw(gw);
          setStripeForm(f => ({
            ...f,
            publishable_key: gw.publishable_key,
            environment: gw.environment,
          }));
        }
      })
      .catch((error: unknown) => {
        if (!current) return;
        if (!(error instanceof ApiError && error.status === 404 &&
              error.message === 'stripe gateway not configured for this project')) {
          setStripeUnavailable(true);
        }
      })
      .finally(() => { if (current) setStripeLoading(false); });
    return () => { current = false; };
  }, [projectId]);

  // ── WaafiPay handlers ──────────────────────────────────────────────────────
  const waafiField = (key: keyof SaveGatewayRequest) => ({
    value: waafiForm[key] as string,
    onChange: (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) =>
      setWaafiForm(f => ({ ...f, [key]: e.target.value })),
  });

  const handleWaafiSave = async () => {
    if (!projectId) return;
    if (!waafiForm.merchant_uid || !waafiForm.api_user_id) {
      setWaafiError('Merchant UID and API User ID are required.');
      return;
    }
    setWaafiSaving(true);
    setWaafiError('');
    setWaafiSuccess('');
    setWaafiNotice('');
    try {
      const res = await paymentSvc.saveGateway(projectId, waafiForm);
      setWaafiGw(res.data.data!);
      setWaafiSuccess('Configuration saved. WaafiPay gateway is active. Use Check Health to test the connection.');
      setWaafiForm(f => ({ ...f, api_key: '' }));
    } catch (e) {
      setWaafiError(gatewaySettingsError(e, 'Failed to save gateway'));
    } finally {
      setWaafiSaving(false);
    }
  };

  const handleWaafiToggleStatus = async () => {
    if (!projectId || !waafiGw) return;
    const newStatus = waafiGw.status === 'active' ? 'inactive' : 'active';
    setWaafiError('');
    try {
      await paymentSvc.updateGatewayStatus(projectId, { status: newStatus });
      setWaafiGw(g => g ? { ...g, status: newStatus } : g);
    } catch (e) {
      setWaafiError(gatewaySettingsError(e, 'Failed to update status'));
    }
  };

  // "Connected successfully" was written by the old check, which never
  // contacted WaafiPay: such a stored result counts as not checked.
  const waafiHealth: 'verified' | 'unverified' | 'failed' | 'not-checked' =
    !waafiGw || (waafiGw.health_status === 'healthy' && waafiGw.health_message === 'Connected successfully') ? 'not-checked'
      : waafiGw.health_status === 'healthy' ? 'verified'
      : waafiGw.health_status === 'unhealthy' ? 'failed'
      : waafiGw.health_message ? 'unverified' : 'not-checked';

  const handleWaafiHealthCheck = async () => {
    if (!projectId) return;
    setWaafiCheckingHealth(true);
    setWaafiError('');
    setWaafiSuccess('');
    setWaafiNotice('');
    try {
      const res = await paymentSvc.checkGatewayHealth(projectId);
      const gw = res.data.data!;
      setWaafiGw(gw);
      // healthy = WaafiPay accepted the credentials; unknown = reachable but
      // not verifiable without a transaction; unhealthy = check failed.
      if (gw.health_status === 'healthy') setWaafiSuccess(gw.health_message || 'Credentials verified with WaafiPay.');
      else if (gw.health_status === 'unknown') setWaafiNotice(gw.health_message);
      else setWaafiError(`Health check failed: ${gw.health_message}`);
    } catch (e: any) {
      setWaafiError(e?.response?.data?.error?.message || e?.response?.data?.message || 'Health check failed');
    } finally {
      setWaafiCheckingHealth(false);
    }
  };

  // ── Stripe handlers ────────────────────────────────────────────────────────
  const stripeField = (key: keyof SaveStripeGatewayRequest) => ({
    value: (stripeForm[key] as string) ?? '',
    onChange: (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) =>
      setStripeForm(f => ({ ...f, [key]: e.target.value })),
  });

  const handleStripeSave = async () => {
    if (!projectId) return;
    if (!stripeForm.publishable_key) {
      setStripeError('Publishable Key is required.');
      return;
    }
    if (!stripeGw && !stripeForm.restricted_key) {
      setStripeError('Restricted Key is required for initial setup.');
      return;
    }
    setStripeSaving(true);
    setStripeError('');
    setStripeSuccess('');
    try {
      const payload: SaveStripeGatewayRequest = {
        restricted_key: stripeForm.restricted_key,
        publishable_key: stripeForm.publishable_key,
        webhook_secret: stripeForm.webhook_secret || undefined,
        environment: stripeForm.environment,
      };
      const res = await paymentSvc.saveStripeGateway(projectId, payload);
      setStripeGw(res.data.data!);
      setStripeSuccess('Stripe gateway saved successfully.');
      // Clear secrets — server stored them encrypted.
      setStripeForm(f => ({ ...f, restricted_key: '', webhook_secret: '' }));
    } catch (e: any) {
      setStripeError(e?.response?.data?.error?.message || e?.response?.data?.message || 'Failed to save Stripe gateway');
    } finally {
      setStripeSaving(false);
    }
  };

  const handleStripeToggleStatus = async () => {
    if (!projectId || !stripeGw) return;
    const newStatus = stripeGw.status === 'active' ? 'inactive' : 'active';
    try {
      await paymentSvc.updateStripeGatewayStatus(projectId, newStatus);
      setStripeGw(g => g ? { ...g, status: newStatus } : g);
    } catch (e: any) {
      setStripeError(e?.response?.data?.error?.message || e?.response?.data?.message || 'Failed to update Stripe status');
    }
  };

  const handleStripeHealthCheck = async () => {
    if (!projectId) return;
    setStripeCheckingHealth(true);
    setStripeHealth(null);
    setStripeError('');
    setStripeSuccess('');
    try {
      const res = await paymentSvc.checkStripeGatewayHealth(projectId);
      const h = res.data.data!;
      setStripeHealth(h);
      if (h.status === 'healthy') {
        setStripeSuccess(h.message);
      } else {
        setStripeError(h.message);
      }
    } catch (e: any) {
      setStripeError(e?.response?.data?.error?.message || e?.response?.data?.message || 'Health check failed');
    } finally {
      setStripeCheckingHealth(false);
    }
  };

  // ── Shared styles ──────────────────────────────────────────────────────────
  const inputStyle: React.CSSProperties = {
    width: '100%',
    padding: '8px 11px',
    borderRadius: 'var(--radius-md)',
    border: '1px solid var(--border-default)',
    background: 'var(--bg-input)',
    color: 'var(--text-primary)',
    fontSize: 'var(--text-sm)',
    boxSizing: 'border-box',
  };

  const labelStyle: React.CSSProperties = {
    display: 'block',
    fontSize: 'var(--text-xs)',
    fontWeight: 'var(--font-medium)',
    color: 'var(--text-secondary)',
    marginBottom: 6,
  };

  const tabBtnStyle = (active: boolean): React.CSSProperties => ({
    padding: '7px 20px',
    borderRadius: 'var(--radius-md)',
    border: active ? '1px solid var(--accent)' : '1px solid var(--border-default)',
    background: active ? 'var(--accent)' : 'transparent',
    color: active ? 'var(--text-on-accent)' : 'var(--text-secondary)',
    fontSize: 'var(--text-sm)',
    fontWeight: 'var(--font-medium)',
    cursor: 'pointer',
  });

  const isLoading = activeTab === 'waafipay' ? waafiLoading : stripeLoading;
  const unavailable = activeTab === 'waafipay' ? waafiUnavailable : stripeUnavailable;
  if (waafiLoading && stripeLoading) {
    return <div style={{ padding: 32, color: 'var(--text-secondary)' }}>Loading…</div>;
  }

  return (
    <div style={{ padding: 32, maxWidth: 720 }}>
      <div style={{ marginBottom: 24 }}>
        <h1 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>
          Gateway Configuration
        </h1>
        <p style={{ color: 'var(--text-secondary)', marginTop: 6, marginBottom: 0, fontSize: 'var(--text-sm)' }}>
          Credentials are encrypted at rest and never exposed in API responses.
        </p>
      </div>

      {/* Tab switcher */}
      <div style={{ display: 'flex', gap: 8, marginBottom: 28 }}>
        <button style={tabBtnStyle(activeTab === 'waafipay')} onClick={() => setActiveTab('waafipay')}>
          WaafiPay
        </button>
        <button style={tabBtnStyle(activeTab === 'stripe')} onClick={() => setActiveTab('stripe')}>
          Stripe
        </button>
      </div>

      {isLoading && <div role="status">Loading…</div>}
      {!isLoading && unavailable && (
        <div role="alert">Gateway settings could not be loaded. Reload before editing.</div>
      )}

      {/* ── WaafiPay Tab ── */}
      {!isLoading && !unavailable && activeTab === 'waafipay' && (
        <>
          {/* Status banner */}
          {waafiGw && (
            <div style={{
              padding: '12px 16px',
              borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)',
              background: 'var(--bg-card)',
              marginBottom: 24,
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              gap: 16,
            }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 10, fontSize: 'var(--text-sm)' }}>
                <span style={{
                  width: 8, height: 8, borderRadius: '50%',
                  background: waafiGw.status === 'active' ? 'var(--success)' : 'var(--text-tertiary)',
                  display: 'inline-block',
                }} />
                <span style={{ color: 'var(--text-primary)', fontWeight: 'var(--font-medium)' }}>
                  {waafiGw.status === 'active' ? 'Active' : 'Inactive'}
                </span>
                <span style={{ color: 'var(--text-tertiary)' }}>·</span>
                <span style={{ color: 'var(--text-secondary)', textTransform: 'capitalize' }}>{waafiGw.environment}</span>
                <span style={{ color: 'var(--text-tertiary)' }}>·</span>
                <span
                  title={waafiHealth === 'not-checked' ? undefined : waafiGw.health_message || undefined}
                  style={{ color: waafiHealth === 'verified' ? 'var(--success)' : waafiHealth === 'failed' ? 'var(--error)' : 'var(--text-tertiary)', fontSize: 'var(--text-xs)' }}>
                  {waafiHealth === 'verified' ? '✓ Credentials verified'
                    : waafiHealth === 'failed' ? 'Check failed'
                    : waafiHealth === 'unverified' ? 'Reachable · credentials not verified' : 'Not checked'}
                </span>
              </div>
              <div style={{ display: 'flex', gap: 8 }}>
                <button onClick={handleWaafiHealthCheck} disabled={waafiCheckingHealth} style={{
                  padding: '5px 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)',
                  background: 'transparent', color: 'var(--text-secondary)', fontSize: 'var(--text-xs)', cursor: 'pointer',
                }}>
                  {waafiCheckingHealth ? 'Checking…' : 'Check Health'}
                </button>
                <button onClick={handleWaafiToggleStatus} style={{
                  padding: '5px 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)',
                  background: 'transparent',
                  color: waafiGw.status === 'active' ? 'var(--error)' : 'var(--success)',
                  fontSize: 'var(--text-xs)', cursor: 'pointer',
                }}>
                  {waafiGw.status === 'active' ? 'Disable' : 'Enable'}
                </button>
              </div>
            </div>
          )}

          {waafiNotice && (
            <div role="status" style={{ padding: '10px 16px', borderRadius: 'var(--radius-md)', background: 'var(--status-warning-bg)', color: 'var(--status-warning-fg)', border: '1px solid var(--status-warning-border)', marginBottom: 20, fontSize: 'var(--text-sm)' }}>
              {waafiNotice}
            </div>
          )}
          {waafiSuccess && (
            <div style={{ padding: '10px 16px', borderRadius: 'var(--radius-md)', background: 'var(--success-bg)', color: 'var(--success)', marginBottom: 20, fontSize: 'var(--text-sm)' }}>
              {waafiSuccess}
            </div>
          )}
          {waafiError && (
            <div style={{ padding: '10px 16px', borderRadius: 'var(--radius-md)', background: 'var(--error-bg)', color: 'var(--error)', marginBottom: 20, fontSize: 'var(--text-sm)' }}>
              {waafiError}
            </div>
          )}

          <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: 24, background: 'var(--bg-card)' }}>
            <div style={{ marginBottom: 20, fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
              Direct Purchase credentials
            </div>
            <p style={{ color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', margin: '0 0 20px' }}>
              Direct Purchase uses these API credentials. Hosted payment page credentials, callback hosts and redirect pages are not required to execute a Direct Purchase.
            </p>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16, marginBottom: 16 }}>
              <div>
                <label style={labelStyle}>Merchant UID *</label>
                <input style={inputStyle} placeholder="e.g. M0910291" {...waafiField('merchant_uid')} />
              </div>
              <div>
                <label style={labelStyle}>API User ID *</label>
                <input style={inputStyle} placeholder="e.g. 1000216" {...waafiField('api_user_id')} />
              </div>
            </div>
            <div style={{ marginBottom: 16 }}>
              <label style={labelStyle}>API Key {waafiGw ? '(leave blank to keep existing)' : '*'}</label>
              <input
                style={inputStyle}
                type="password"
                placeholder={waafiGw ? '•••••••• (unchanged)' : 'Enter API Key'}
                {...waafiField('api_key')}
              />
            </div>
            <div style={{ marginBottom: 20 }}>
              <label style={labelStyle}>API URL (optional)</label>
              <input style={inputStyle} placeholder="https://sandbox.waafipay.com/asm" {...waafiField('api_url')} />
            </div>

            <div style={{ marginBottom: 24 }}>
              <label style={labelStyle}>Environment</label>
              <select style={inputStyle} {...waafiField('environment')}>
                <option value="sandbox">Sandbox (testing)</option>
                <option value="production">Production</option>
              </select>
            </div>

            <button
              onClick={handleWaafiSave}
              disabled={waafiSaving}
              style={{
                padding: '9px 24px',
                borderRadius: 'var(--radius-md)',
                background: 'var(--accent)', color: 'var(--text-on-accent)',
                border: 'none',
                fontSize: 'var(--text-sm)',
                fontWeight: 'var(--font-medium)',
                cursor: waafiSaving ? 'not-allowed' : 'pointer',
                opacity: waafiSaving ? 0.7 : 1,
              }}
            >
              {waafiSaving ? 'Saving…' : waafiGw ? 'Update Configuration' : 'Connect WaafiPay'}
            </button>
          </div>
          {projectId && (
            <details
              onToggle={event => {
                if (event.currentTarget.open) setWaafiHPPRequested(true);
              }}
              style={{ marginTop: 20 }}
            >
              <summary style={{ cursor: 'pointer', color: 'var(--text-primary)', fontSize: 'var(--text-sm)' }}>
                Optional Hosted Payment Page settings
              </summary>
              <p style={{ color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
                Configure callback hosts when using Hosted Payment Pages. Existing HPP configuration is retained when saving Direct Purchase credentials.
              </p>
              {waafiHPPRequested && <WaafiCallbackHosts key={projectId} projectId={projectId} connected={!!waafiGw} />}
            </details>
          )}
        </>
      )}

      {/* ── Stripe Tab ── */}
      {!isLoading && !unavailable && activeTab === 'stripe' && (
        <>
          {/* Status banner */}
          {stripeGw && (
            <div style={{
              padding: '12px 16px',
              borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)',
              background: 'var(--bg-card)',
              marginBottom: 24,
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              gap: 16,
            }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 10, fontSize: 'var(--text-sm)' }}>
                <span style={{
                  width: 8, height: 8, borderRadius: '50%',
                  background: stripeGw.status === 'active' ? 'var(--success)' : 'var(--text-tertiary)',
                  display: 'inline-block',
                }} />
                <span style={{ color: 'var(--text-primary)', fontWeight: 'var(--font-medium)' }}>
                  {stripeGw.status === 'active' ? 'Active' : 'Inactive'}
                </span>
                <span style={{ color: 'var(--text-tertiary)' }}>·</span>
                <span style={{ color: 'var(--text-secondary)', textTransform: 'capitalize' }}>{stripeGw.environment}</span>
                <span style={{ color: 'var(--text-tertiary)' }}>·</span>
                <span style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-xs)' }}>
                  API {stripeGw.api_version}
                </span>
              </div>
              <div style={{ display: 'flex', gap: 8 }}>
                <button onClick={handleStripeHealthCheck} disabled={stripeCheckingHealth} style={{
                  padding: '5px 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)',
                  background: 'transparent', color: 'var(--text-secondary)', fontSize: 'var(--text-xs)', cursor: 'pointer',
                }}>
                  {stripeCheckingHealth ? 'Checking…' : 'Check Health'}
                </button>
                <button onClick={handleStripeToggleStatus} style={{
                  padding: '5px 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)',
                  background: 'transparent',
                  color: stripeGw.status === 'active' ? 'var(--error)' : 'var(--success)',
                  fontSize: 'var(--text-xs)', cursor: 'pointer',
                }}>
                  {stripeGw.status === 'active' ? 'Disable' : 'Enable'}
                </button>
              </div>
            </div>
          )}

          {/* Credential status badges */}
          {stripeGw && (
            <div style={{ display: 'flex', gap: 10, marginBottom: 20, flexWrap: 'wrap' }}>
              <span style={{
                fontSize: 'var(--text-xs)', padding: '3px 10px', borderRadius: 999,
                background: stripeGw.has_restricted_key ? 'var(--success-bg)' : 'var(--error-bg)',
                color: stripeGw.has_restricted_key ? 'var(--success)' : 'var(--error)',
              }}>
                {stripeGw.has_restricted_key ? '✓ Restricted Key set' : '✗ Restricted Key missing'}
              </span>
              <span style={{
                fontSize: 'var(--text-xs)', padding: '3px 10px', borderRadius: 999,
                background: stripeGw.has_webhook_secret ? 'var(--success-bg)' : 'var(--bg-tertiary)',
                color: stripeGw.has_webhook_secret ? 'var(--success)' : 'var(--text-tertiary)',
              }}>
                {stripeGw.has_webhook_secret ? '✓ Webhook Secret set' : '— Webhook Secret not set'}
              </span>
            </div>
          )}

          {stripeSuccess && (
            <div style={{ padding: '10px 16px', borderRadius: 'var(--radius-md)', background: 'var(--success-bg)', color: 'var(--success)', marginBottom: 20, fontSize: 'var(--text-sm)' }}>
              {stripeSuccess}
            </div>
          )}
          {stripeError && (
            <div style={{ padding: '10px 16px', borderRadius: 'var(--radius-md)', background: 'var(--error-bg)', color: 'var(--error)', marginBottom: 20, fontSize: 'var(--text-sm)' }}>
              {stripeError}
            </div>
          )}

          <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: 24, background: 'var(--bg-card)' }}>
            <div style={{ marginBottom: 20, fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
              Stripe API Credentials
            </div>

            <div style={{ marginBottom: 16 }}>
              <label style={labelStyle}>Publishable Key *</label>
              <input
                style={inputStyle}
                placeholder="pk_test_… or pk_live_…"
                {...stripeField('publishable_key')}
              />
            </div>

            <div style={{ marginBottom: 16 }}>
              <label style={labelStyle}>
                Restricted Key {stripeGw ? '(leave blank to keep existing)' : '*'}
              </label>
              <input
                style={inputStyle}
                type="password"
                placeholder={stripeGw ? '•••••••• (unchanged)' : 'rk_test_… or rk_live_…'}
                {...stripeField('restricted_key')}
              />
              <div style={{ marginTop: 5, fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
                Used server-side for all Stripe API calls. Must have Charges, PaymentIntents, and Customers permissions.
              </div>
            </div>

            <div style={{ borderTop: '1px solid var(--border-default)', paddingTop: 20, marginBottom: 16 }}>
              <div style={{ marginBottom: 16, fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
                Webhook Signing
              </div>
              {projectId && <StripeWebhookEndpoint projectId={projectId} hasSecret={!!stripeGw?.has_webhook_secret} />}
              <label style={labelStyle}>
                Webhook Secret (optional) {stripeGw?.has_webhook_secret ? '— leave blank to keep existing' : ''}
              </label>
              <input
                style={inputStyle}
                type="password"
                placeholder={stripeGw?.has_webhook_secret ? '•••••••• (unchanged)' : 'whsec_…'}
                {...stripeField('webhook_secret')}
              />
              <div style={{ marginTop: 5, fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
                Get this from the Stripe Dashboard → Webhooks → your endpoint. Required for webhook signature verification.
              </div>
            </div>

            <div style={{ marginBottom: 24 }}>
              <label style={labelStyle}>Environment</label>
              <select style={inputStyle} {...stripeField('environment')}>
                <option value="sandbox">Sandbox (test keys)</option>
                <option value="production">Production (live keys)</option>
              </select>
            </div>

            <button
              onClick={handleStripeSave}
              disabled={stripeSaving}
              style={{
                padding: '9px 24px',
                borderRadius: 'var(--radius-md)',
                background: 'var(--accent)', color: 'var(--text-on-accent)',
                border: 'none',
                fontSize: 'var(--text-sm)',
                fontWeight: 'var(--font-medium)',
                cursor: stripeSaving ? 'not-allowed' : 'pointer',
                opacity: stripeSaving ? 0.7 : 1,
              }}
            >
              {stripeSaving ? 'Saving…' : stripeGw ? 'Update Configuration' : 'Connect Stripe'}
            </button>
          </div>
        </>
      )}

      {/* ── Merchant access (ARCH-08 payments.merchant) ── */}
      {projectId && (
        <div style={{ marginTop: 24 }}>
          <MerchantOperationsNote />
          <PolicySettings
            projectId={projectId}
            title="Merchant operations access"
            description="Which signed-in users of your app may perform merchant operations (for example refunds) with a user token. Default: no one; trusted server keys are always allowed."
            rows={[{ name: 'payments.merchant', label: 'Merchant operations' }]}
          />
        </div>
      )}
    </div>
  );
}
