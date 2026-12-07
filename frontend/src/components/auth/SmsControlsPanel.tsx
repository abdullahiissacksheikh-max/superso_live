import { useCallback, useEffect, useId, useState } from 'react';
import { authSmsService } from '../../services/auth-module.service';
import type {
  SmsCreditAccount, SmsCreditAccountDetail, SmsCreditTariff, SmsLimits,
} from '../../types/auth-module.types';
import Button from '../ui/Button';
import {
  capText, formatMinorUnits, localInputToISO, meaningfulDate, normalizePrefix,
  parseCap, parseMoneyToMinor, parsePositiveInt, ledgerBlockedText, providerDifferenceText,
} from './smsControlsModel';

const errorText = (e: unknown, fallback: string) => (e instanceof Error && e.message ? e.message : fallback);

/** Project-level SMS dispatch limits plus the owner-managed Hormuud prepaid ledger. */
/**
 * SMS operational settings, opened from an SMS integration's Settings action.
 * The sending limits are project-wide (every SMS provider shares them); the
 * prepaid credit ledger is Hormuud-only and shown when showCredit is set.
 */
export default function SmsControlsPanel({ projectId, showCredit = true }: { projectId: string; showCredit?: boolean }) {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
      <p role="note" style={{ margin: 0, fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', lineHeight: 1.5 }}>
        SMS sending limits are project-wide: they count every SMS this project sends through any provider (Hormuud SMS and Africa's Talking).
        {showCredit ? ' Prepaid credit applies to Hormuud SMS only.' : ''}
      </p>
      <SmsLimitsCard projectId={projectId} />
      {showCredit && <HormuudCreditCard projectId={projectId} />}
    </div>
  );
}

// ── Dispatch limits ───────────────────────────────────────────────────────────

function SmsLimitsCard({ projectId }: { projectId: string }) {
  const [limits, setLimits] = useState<SmsLimits | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [form, setForm] = useState({ hour: '', day: '', month: '', hardStop: true });
  const [prefixes, setPrefixes] = useState<string[]>([]);
  const [prefixDraft, setPrefixDraft] = useState('');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [saved, setSaved] = useState(false);
  const prefixLabelId = useId();

  const apply = (l: SmsLimits) => {
    setLimits(l);
    setForm({ hour: capText(l.hour_cap), day: capText(l.day_cap), month: capText(l.month_cap), hardStop: l.hard_stop });
    setPrefixes(l.allowed_prefixes ?? []);
  };

  const load = useCallback(() => {
    setLoading(true);
    setLoadError(null);
    authSmsService.getLimits(projectId)
      .then(apply)
      .catch(e => setLoadError(errorText(e, 'Failed to load SMS limits')))
      .finally(() => setLoading(false));
  }, [projectId]);
  useEffect(load, [load]);

  const edit = (patch: Partial<typeof form>) => { setForm(f => ({ ...f, ...patch })); setSaved(false); };

  function addPrefix() {
    setError(null);
    try {
      const p = normalizePrefix(prefixDraft);
      if (prefixes.includes(p)) throw new Error(`${p} is already allowed.`);
      setPrefixes([...prefixes, p]);
      setPrefixDraft('');
      setSaved(false);
    } catch (e) { setError(errorText(e, 'Invalid prefix')); }
  }

  async function save() {
    setError(null);
    setSaved(false);
    let payload;
    try {
      payload = {
        hour_cap: parseCap(form.hour, 'Hourly cap'),
        day_cap: parseCap(form.day, 'Daily cap'),
        month_cap: parseCap(form.month, 'Monthly cap'),
        hard_stop: form.hardStop,
        allowed_prefixes: prefixes,
      };
    } catch (e) { setError(errorText(e, 'Invalid limits')); return; }
    setSaving(true);
    try {
      apply(await authSmsService.updateLimits(projectId, payload));
      setSaved(true);
    } catch (e) {
      setError(errorText(e, 'Failed to save SMS limits'));
    } finally { setSaving(false); }
  }

  return (
    <Card title="SMS sending limits" description="Caps apply to all SMS sent by this project, across providers. Leave a cap empty for no limit.">
      {loading ? <p role="status" style={muted}>Loading limits…</p>
        : loadError ? <ErrorRow message={loadError} onRetry={load} />
        : limits && (
          <div style={{ display: 'grid', gap: 14 }}>
            {!limits.configured && <Notice tone="info">No limits are saved yet: the default caps shown below apply until you save your own.</Notice>}
            <div style={grid3}>
              <TextField label="Hourly cap" value={form.hour} inputMode="numeric" onChange={v => edit({ hour: v })} hint={`Used this hour: ${limits.used_hour.toLocaleString()}`} />
              <TextField label="Daily cap" value={form.day} inputMode="numeric" onChange={v => edit({ day: v })} hint={`Used today: ${limits.used_day.toLocaleString()}`} />
              <TextField label="Monthly cap" value={form.month} inputMode="numeric" onChange={v => edit({ month: v })} hint={`Used this month: ${limits.used_month.toLocaleString()}`} />
            </div>
            <Checkbox label="Emergency stop: block ALL SMS from this project now (including sign-in codes)" checked={form.hardStop} onChange={v => edit({ hardStop: v })} />
            <div>
              <span id={prefixLabelId} style={labelStyle}>Allowed destination prefixes</span>
              {prefixes.length === 0
                ? <p style={{ ...muted, fontSize: 'var(--text-xs)', margin: '0 0 8px' }}>No prefix restriction: SMS may go to any destination. Add a prefix to limit where SMS can be sent.</p>
                : (
                  <ul aria-labelledby={prefixLabelId} style={{ listStyle: 'none', margin: '0 0 8px', padding: 0, display: 'flex', flexWrap: 'wrap', gap: 6 }}>
                    {prefixes.map(p => (
                      <li key={p} style={chip}>
                        <span style={{ fontFamily: 'var(--font-mono)' }}>{p}</span>
                        <button type="button" aria-label={`Remove prefix ${p}`} onClick={() => { setPrefixes(prefixes.filter(x => x !== p)); setSaved(false); }} style={chipRemove}>×</button>
                      </li>
                    ))}
                  </ul>
                )}
              <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
                <input aria-label="New destination prefix" placeholder="+252" value={prefixDraft}
                  onChange={e => setPrefixDraft(e.target.value)}
                  onKeyDown={e => { if (e.key === 'Enter') { e.preventDefault(); addPrefix(); } }}
                  style={{ ...inputStyle, maxWidth: 180 }} />
                <Button type="button" size="sm" variant="secondary" onClick={addPrefix}>Add prefix</Button>
              </div>
            </div>
            {error && <Notice tone="danger" role="alert">{error}</Notice>}
            <SaveRow saving={saving} saved={saved} label="Save limits" onSave={save}
              meta={limits.updated_at ? `Last saved ${new Date(limits.updated_at).toLocaleString()}` : undefined} />
          </div>
        )}
    </Card>
  );
}

// ── Hormuud credit ledger ─────────────────────────────────────────────────────

function HormuudCreditCard({ projectId }: { projectId: string }) {
  const [accounts, setAccounts] = useState<SmsCreditAccount[] | null>(null);
  const [sendReady, setSendReady] = useState(false);
  const [blockedReason, setBlockedReason] = useState<string | undefined>(undefined);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [selected, setSelected] = useState<string | null>(null);
  const [creating, setCreating] = useState(false);

  const load = useCallback(() => {
    setLoading(true);
    setLoadError(null);
    authSmsService.listCreditAccounts(projectId)
      .then(r => { setAccounts(r.accounts ?? []); setSendReady(r.send_ready === true); setBlockedReason(r.blocked_reason); })
      .catch(e => setLoadError(errorText(e, 'Failed to load credit accounts')))
      .finally(() => setLoading(false));
  }, [projectId]);
  useEffect(load, [load]);

  return (
    <Card title="Hormuud prepaid credit" description="Record purchased Hormuud credit packages, per-destination tariffs and provider balance checks.">
      {!loading && !loadError && <LedgerStatus ready={sendReady} reason={blockedReason} />}
      <div style={{ marginTop: 14 }}>
        {loading ? <p role="status" style={muted}>Loading credit accounts…</p>
          : loadError ? <ErrorRow message={loadError} onRetry={load} />
          : accounts && (
            <div style={{ display: 'grid', gap: 12 }}>
              {accounts.length === 0 && !creating && (
                <div style={emptyBox}>No Hormuud credit account is recorded for this project.</div>
              )}
              {accounts.length > 0 && (
                <ul style={{ listStyle: 'none', margin: 0, padding: 0, display: 'grid', gap: 8 }}>
                  {accounts.map(a => (
                    <li key={a.id} style={{ ...subCard, display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 12, flexWrap: 'wrap' }}>
                      <div>
                        <div style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>{a.account_ref}</div>
                        <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>
                          {a.currency} · {a.enabled ? 'Ledger enabled' : 'Ledger disabled'}
                        </div>
                      </div>
                      <Button size="sm" variant="secondary" aria-expanded={selected === a.id}
                        aria-label={`${selected === a.id ? 'Hide' : 'Manage'} credit account ${a.account_ref}`}
                        onClick={() => setSelected(selected === a.id ? null : a.id)}>
                        {selected === a.id ? 'Hide' : 'Manage'}
                      </Button>
                    </li>
                  ))}
                </ul>
              )}
              {selected && <CreditAccountDetail key={selected} projectId={projectId} accountId={selected} onChanged={load} />}
              {creating
                ? <CreateAccountForm projectId={projectId} onCancel={() => setCreating(false)}
                    onCreated={a => { setCreating(false); setSelected(a.id); load(); }} />
                : <div><Button size="sm" variant="secondary" onClick={() => setCreating(true)}>Add credit account</Button></div>}
            </div>
          )}
      </div>
    </Card>
  );
}

/** Ready: a clean status line. Blocked: one specific, actionable reason. */
function LedgerStatus({ ready, reason }: { ready: boolean; reason?: string }) {
  if (ready) {
    return (
      <p role="status" style={{ display: 'flex', alignItems: 'center', gap: 6, margin: 0, fontSize: 'var(--text-xs)', fontWeight: 'var(--font-semibold)', color: '#16a34a' }}>
        <span aria-hidden="true">●</span> Credit ledger ready
        <span style={{ fontWeight: 'var(--font-normal)', color: 'var(--text-secondary)' }}>
          · Destination tariff, message length and credit caps are checked for each send.
        </span>
      </p>
    );
  }
  const text = ledgerBlockedText(reason);
  return text ? <Notice tone="warning">{text}</Notice> : null;
}

function CreateAccountForm({ projectId, onCancel, onCreated }: { projectId: string; onCancel: () => void; onCreated: (a: SmsCreditAccount) => void }) {
  const [f, setF] = useState({ ref: '', currency: 'USD', enabled: true, hour: '', day: '', month: '' });
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function submit() {
    setError(null);
    let payload;
    try {
      const ref = f.ref.trim();
      if (!ref) throw new Error('Account reference is required.');
      const currency = f.currency.trim().toUpperCase();
      if (!/^[A-Z]{3}$/.test(currency)) throw new Error('Currency must be a 3-letter code such as USD.');
      payload = { account_ref: ref, currency, enabled: f.enabled,
        hour_cap: parseCap(f.hour, 'Hourly credit cap'), day_cap: parseCap(f.day, 'Daily credit cap'), month_cap: parseCap(f.month, 'Monthly credit cap') };
    } catch (e) { setError(errorText(e, 'Invalid account')); return; }
    setSaving(true);
    try { onCreated(await authSmsService.createCreditAccount(projectId, payload)); }
    catch (e) { setError(errorText(e, 'Failed to create credit account')); }
    finally { setSaving(false); }
  }

  return (
    <form aria-label="New credit account" onSubmit={e => { e.preventDefault(); void submit(); }} style={{ ...subCard, display: 'grid', gap: 12 }}>
      <h4 style={subHeading}>New credit account</h4>
      <div style={grid3}>
        <TextField label="Account reference" value={f.ref} onChange={v => setF({ ...f, ref: v })} hint="Your Hormuud account or contract identifier." />
        <TextField label="Currency" value={f.currency} onChange={v => setF({ ...f, currency: v })} />
      </div>
      <div style={grid3}>
        <TextField label="Hourly credit cap" value={f.hour} inputMode="numeric" onChange={v => setF({ ...f, hour: v })} />
        <TextField label="Daily credit cap" value={f.day} inputMode="numeric" onChange={v => setF({ ...f, day: v })} />
        <TextField label="Monthly credit cap" value={f.month} inputMode="numeric" onChange={v => setF({ ...f, month: v })} />
      </div>
      <Checkbox label="Enable this ledger" checked={f.enabled} onChange={v => setF({ ...f, enabled: v })} />
      {error && <Notice tone="danger" role="alert">{error}</Notice>}
      <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
        <Button type="button" size="sm" variant="ghost" onClick={onCancel}>Cancel</Button>
        <Button type="submit" size="sm" isLoading={saving}>Create account</Button>
      </div>
    </form>
  );
}

function CreditAccountDetail({ projectId, accountId, onChanged }: { projectId: string; accountId: string; onChanged: () => void }) {
  const [detail, setDetail] = useState<SmsCreditAccountDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);

  const load = useCallback(() => {
    setLoading(true);
    setLoadError(null);
    authSmsService.getCreditAccount(projectId, accountId)
      .then(setDetail)
      .catch(e => setLoadError(errorText(e, 'Failed to load credit account')))
      .finally(() => setLoading(false));
  }, [projectId, accountId]);
  useEffect(load, [load]);

  if (loading) return <p role="status" style={muted}>Loading account…</p>;
  if (loadError) return <ErrorRow message={loadError} onRetry={load} />;
  if (!detail) return null;

  const update = (d: SmsCreditAccountDetail) => { setDetail(d); onChanged(); };
  const { account, balance } = detail;
  const packages = detail.packages ?? [];
  const tariffs = detail.tariffs ?? [];
  const reconciliations = detail.reconciliations ?? [];
  const expiry = meaningfulDate(balance.next_expiry);
  const reconciledAt = meaningfulDate(balance.reconciled_at);

  return (
    <section aria-label={`Credit account ${account.account_ref}`} style={{ ...subCard, display: 'grid', gap: 18 }}>
      <LedgerStatus ready={detail.send_ready} reason={detail.blocked_reason} />
      <div>
        <h4 style={subHeading}>Balance</h4>
        <div style={grid3}>
          <Stat label="Estimated available (local ledger)" value={balance.estimated_available_credits} />
          <Stat label="Provider-confirmed balance" value={balance.provider_confirmed_balance ?? null}
            note={reconciledAt ? `Checked ${reconciledAt.toLocaleString()}` : 'Never reconciled'} />
        </div>
        <dl style={{ display: 'flex', flexWrap: 'wrap', gap: '6px 18px', margin: '10px 0 0', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>
          {([['Purchased', balance.purchased_credits], ['Consumed (confirmed)', balance.confirmed_credits], ['Reserved', balance.reserved_credits],
            ['Uncertain', balance.uncertain_credits], ['Released', balance.released_credits]] as const).map(([k, v]) => (
            <div key={k} style={{ display: 'flex', gap: 4 }}><dt>{k}:</dt><dd style={{ margin: 0, color: 'var(--text-primary)' }}>{v.toLocaleString()}</dd></div>
          ))}
          <div style={{ display: 'flex', gap: 4 }}><dt>Next package expiry:</dt><dd style={{ margin: 0, color: 'var(--text-primary)' }}>{expiry ? expiry.toLocaleDateString() : 'None'}</dd></div>
        </dl>
        {balance.provider_confirmed_balance != null && balance.provider_confirmed_balance !== balance.estimated_available_credits && (
          <p style={{ ...muted, fontSize: 'var(--text-xs)', margin: '8px 0 0' }}>
            {providerDifferenceText(balance.provider_confirmed_balance, balance.estimated_available_credits)}
          </p>
        )}
        <p style={{ ...muted, fontSize: 'var(--text-xs)', margin: '8px 0 0' }}>
          Local ledger figures are estimates from recorded packages and sends. Superso does not query Hormuud's balance API; the provider-confirmed balance is only what you record from a balance check.
        </p>
      </div>
      <AccountSettingsForm projectId={projectId} detail={detail} onSaved={update} />
      <PackagesSection projectId={projectId} detail={detail} packages={packages} onSaved={update} />
      <TariffsSection projectId={projectId} accountId={account.id} tariffs={tariffs} onSaved={update} />
      <ReconciliationsSection projectId={projectId} accountId={account.id} reconciliations={reconciliations} onSaved={update} />
    </section>
  );
}

function AccountSettingsForm({ projectId, detail, onSaved }: { projectId: string; detail: SmsCreditAccountDetail; onSaved: (d: SmsCreditAccountDetail) => void }) {
  const a = detail.account;
  const [f, setF] = useState({ enabled: a.enabled, hour: capText(a.hour_cap), day: capText(a.day_cap), month: capText(a.month_cap) });
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [saved, setSaved] = useState(false);
  const edit = (patch: Partial<typeof f>) => { setF({ ...f, ...patch }); setSaved(false); };

  async function save() {
    setError(null);
    let payload;
    try {
      payload = { enabled: f.enabled, hour_cap: parseCap(f.hour, 'Hourly credit cap'), day_cap: parseCap(f.day, 'Daily credit cap'), month_cap: parseCap(f.month, 'Monthly credit cap') };
    } catch (e) { setError(errorText(e, 'Invalid settings')); return; }
    setSaving(true);
    try { onSaved(await authSmsService.updateCreditAccount(projectId, a.id, payload)); setSaved(true); }
    catch (e) { setError(errorText(e, 'Failed to save account settings')); }
    finally { setSaving(false); }
  }

  return (
    <div style={{ display: 'grid', gap: 12 }}>
      <h4 style={subHeading}>Account settings</h4>
      <div style={grid3}>
        <TextField label="Hourly credit cap" value={f.hour} inputMode="numeric" onChange={v => edit({ hour: v })} />
        <TextField label="Daily credit cap" value={f.day} inputMode="numeric" onChange={v => edit({ day: v })} />
        <TextField label="Monthly credit cap" value={f.month} inputMode="numeric" onChange={v => edit({ month: v })} />
      </div>
      <Checkbox label="Ledger enabled" checked={f.enabled} onChange={v => edit({ enabled: v })} />
      {error && <Notice tone="danger" role="alert">{error}</Notice>}
      <SaveRow saving={saving} saved={saved} label="Save account settings" onSave={save} />
    </div>
  );
}

function PackagesSection({ projectId, detail, packages, onSaved }: { projectId: string; detail: SmsCreditAccountDetail; packages: NonNullable<SmsCreditAccountDetail['packages']>; onSaved: (d: SmsCreditAccountDetail) => void }) {
  const currency = detail.account.currency;
  const [open, setOpen] = useState(false);
  const [f, setF] = useState({ credits: '', price: '', purchasedAt: '', expiresAt: '', note: '' });
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function submit() {
    setError(null);
    let payload;
    try {
      payload = {
        purchased_credits: parsePositiveInt(f.credits, 'Credits purchased'),
        purchase_minor_units: parseMoneyToMinor(f.price, currency),
        currency,
        purchased_at: localInputToISO(f.purchasedAt, 'Purchase date'),
        expires_at: localInputToISO(f.expiresAt, 'Expiry date'),
        source_note: f.note.trim(),
      };
      if (!payload.source_note) throw new Error('Source note is required, for example the invoice number.');
      if (new Date(payload.expires_at) <= new Date(payload.purchased_at)) throw new Error('Expiry must be after the purchase date.');
    } catch (e) { setError(errorText(e, 'Invalid package')); return; }
    setSaving(true);
    try {
      onSaved(await authSmsService.addPackage(projectId, detail.account.id, payload));
      setF({ credits: '', price: '', purchasedAt: '', expiresAt: '', note: '' });
      setOpen(false);
    } catch (e) { setError(errorText(e, 'Failed to record package')); }
    finally { setSaving(false); }
  }

  return (
    <div style={{ display: 'grid', gap: 10 }}>
      <SectionTitle title="Credit packages" action={!open && <Button size="sm" variant="secondary" onClick={() => setOpen(true)}>Record package</Button>} />
      <DataTable caption="Recorded credit packages" empty="No packages recorded."
        columns={['Credits', 'Price', 'Purchased', 'Expires', 'Source']}
        rows={packages.map(p => [p.purchased_credits.toLocaleString(), formatMinorUnits(p.purchase_minor_units, p.currency),
          new Date(p.purchased_at).toLocaleDateString(), meaningfulDate(p.expires_at)?.toLocaleDateString() ?? '—', p.source_note])} />
      {open && (
        <form aria-label="Record credit package" onSubmit={e => { e.preventDefault(); void submit(); }} style={{ display: 'grid', gap: 12 }}>
          <div style={grid3}>
            <TextField label="Credits purchased" value={f.credits} inputMode="numeric" onChange={v => setF({ ...f, credits: v })} />
            <TextField label={`Price paid (${currency})`} value={f.price} inputMode="decimal" onChange={v => setF({ ...f, price: v })} />
            <TextField label="Source note" value={f.note} onChange={v => setF({ ...f, note: v })} hint="Invoice or receipt reference." />
            <TextField label="Purchase date" type="datetime-local" value={f.purchasedAt} onChange={v => setF({ ...f, purchasedAt: v })} />
            <TextField label="Expiry date" type="datetime-local" value={f.expiresAt} onChange={v => setF({ ...f, expiresAt: v })} />
          </div>
          {error && <Notice tone="danger" role="alert">{error}</Notice>}
          <FormActions saving={saving} submitLabel="Save package" onCancel={() => { setOpen(false); setError(null); }} />
        </form>
      )}
    </div>
  );
}

function TariffsSection({ projectId, accountId, tariffs, onSaved }: { projectId: string; accountId: string; tariffs: SmsCreditTariff[]; onSaved: (d: SmsCreditAccountDetail) => void }) {
  const [open, setOpen] = useState(false);
  const [f, setF] = useState({ prefix: '+252', network: '', version: '', credits: '1', enabled: true });
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function submit() {
    setError(null);
    let payload: SmsCreditTariff;
    try {
      payload = {
        destination_prefix: normalizePrefix(f.prefix),
        network_tag: f.network.trim(),
        tariff_version: f.version.trim(),
        credits_per_segment: parsePositiveInt(f.credits, 'Credits per segment'),
        enabled: f.enabled,
      };
      if (!payload.tariff_version) throw new Error('Tariff version is required.');
    } catch (e) { setError(errorText(e, 'Invalid tariff')); return; }
    setSaving(true);
    try { onSaved(await authSmsService.upsertTariff(projectId, accountId, payload)); setOpen(false); }
    catch (e) { setError(errorText(e, 'Failed to save tariff')); }
    finally { setSaving(false); }
  }

  const editTariff = (t: SmsCreditTariff) => {
    setF({ prefix: t.destination_prefix, network: t.network_tag, version: t.tariff_version, credits: String(t.credits_per_segment), enabled: t.enabled });
    setError(null);
    setOpen(true);
  };

  return (
    <div style={{ display: 'grid', gap: 10 }}>
      <SectionTitle title="Tariffs" action={!open && <Button size="sm" variant="secondary" onClick={() => { setF({ prefix: '+252', network: '', version: '', credits: '1', enabled: true }); setOpen(true); }}>Add tariff</Button>} />
      <DataTable caption="Credit tariffs" empty="No tariffs recorded. Sends cannot be priced without a tariff."
        columns={['Prefix', 'Network', 'Version', 'Credits / segment', 'State', '']}
        rows={tariffs.map(t => [t.destination_prefix, t.network_tag, t.tariff_version, t.credits_per_segment.toLocaleString(), t.enabled ? 'In use' : 'Disabled',
          <Button key="e" size="sm" variant="ghost" aria-label={`Edit tariff ${t.destination_prefix} ${t.network_tag} ${t.tariff_version}`} onClick={() => editTariff(t)}>Edit</Button>])} />
      {open && (
        <form aria-label="Save tariff" onSubmit={e => { e.preventDefault(); void submit(); }} style={{ display: 'grid', gap: 12 }}>
          <div style={grid3}>
            <TextField label="Destination prefix" value={f.prefix} onChange={v => setF({ ...f, prefix: v })} />
            <TextField label="Network tag (optional; empty applies to all networks)" value={f.network} onChange={v => setF({ ...f, network: v })} />
            <TextField label="Tariff version" value={f.version} onChange={v => setF({ ...f, version: v })} />
            <TextField label="Credits per segment" value={f.credits} inputMode="numeric" onChange={v => setF({ ...f, credits: v })} />
          </div>
          <Checkbox label="Use this tariff version (disables other versions for the same prefix and network)" checked={f.enabled} onChange={v => setF({ ...f, enabled: v })} />
          {error && <Notice tone="danger" role="alert">{error}</Notice>}
          <FormActions saving={saving} submitLabel="Save tariff" onCancel={() => { setOpen(false); setError(null); }} />
        </form>
      )}
    </div>
  );
}

function ReconciliationsSection({ projectId, accountId, reconciliations, onSaved }: { projectId: string; accountId: string; reconciliations: NonNullable<SmsCreditAccountDetail['reconciliations']>; onSaved: (d: SmsCreditAccountDetail) => void }) {
  const [open, setOpen] = useState(false);
  const [f, setF] = useState({ balance: '', observedAt: '', note: '' });
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function submit() {
    setError(null);
    let payload;
    try {
      const balance = parseCap(f.balance, 'Provider-confirmed balance');
      if (balance === null) throw new Error('Provider-confirmed balance is required.');
      payload = { provider_confirmed_balance: balance, observed_at: localInputToISO(f.observedAt, 'Observed at'), source_note: f.note.trim() };
      if (!payload.source_note) throw new Error('Source note is required, for example where the balance was read.');
    } catch (e) { setError(errorText(e, 'Invalid reconciliation')); return; }
    setSaving(true);
    try { onSaved(await authSmsService.addReconciliation(projectId, accountId, payload)); setF({ balance: '', observedAt: '', note: '' }); setOpen(false); }
    catch (e) { setError(errorText(e, 'Failed to record reconciliation')); }
    finally { setSaving(false); }
  }

  return (
    <div style={{ display: 'grid', gap: 10 }}>
      <SectionTitle title="Provider balance checks" action={!open && <Button size="sm" variant="secondary" onClick={() => setOpen(true)}>Record balance check</Button>} />
      <DataTable caption="Provider-confirmed balance checks" empty="No provider balance has been recorded."
        columns={['Provider-confirmed balance', 'Observed', 'Source']}
        rows={reconciliations.map(r => [r.provider_confirmed_balance.toLocaleString(), new Date(r.observed_at).toLocaleString(), r.source_note])} />
      {open && (
        <form aria-label="Record provider balance check" onSubmit={e => { e.preventDefault(); void submit(); }} style={{ display: 'grid', gap: 12 }}>
          <div style={grid3}>
            <TextField label="Provider-confirmed balance" value={f.balance} inputMode="numeric" onChange={v => setF({ ...f, balance: v })} hint="Credits as reported by Hormuud." />
            <TextField label="Observed at" type="datetime-local" value={f.observedAt} onChange={v => setF({ ...f, observedAt: v })} />
            <TextField label="Balance source note" value={f.note} onChange={v => setF({ ...f, note: v })} />
          </div>
          {error && <Notice tone="danger" role="alert">{error}</Notice>}
          <FormActions saving={saving} submitLabel="Save balance check" onCancel={() => { setOpen(false); setError(null); }} />
        </form>
      )}
    </div>
  );
}

// ── Primitives ────────────────────────────────────────────────────────────────

function Card({ title, description, children }: { title: string; description: string; children: React.ReactNode }) {
  const id = useId();
  return (
    <section aria-labelledby={id} style={{ backgroundColor: 'var(--bg-secondary)', border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: 20 }}>
      <h3 id={id} style={{ margin: 0, fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>{title}</h3>
      <p style={{ margin: '4px 0 14px', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>{description}</p>
      {children}
    </section>
  );
}

function TextField({ label, value, onChange, hint, type = 'text', inputMode }: {
  label: string; value: string; onChange: (v: string) => void; hint?: string; type?: string; inputMode?: React.HTMLAttributes<HTMLInputElement>['inputMode'];
}) {
  const id = useId();
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 4, minWidth: 0 }}>
      <label htmlFor={id} style={labelStyle}>{label}</label>
      <input id={id} type={type} inputMode={inputMode} value={value} onChange={e => onChange(e.target.value)}
        aria-describedby={hint ? `${id}-hint` : undefined} style={inputStyle} />
      {hint && <span id={`${id}-hint`} style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{hint}</span>}
    </div>
  );
}

function Checkbox({ label, checked, onChange }: { label: string; checked: boolean; onChange: (v: boolean) => void }) {
  return (
    <label style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 'var(--text-sm)', color: 'var(--text-primary)', cursor: 'pointer' }}>
      <input type="checkbox" checked={checked} onChange={e => onChange(e.target.checked)} style={{ width: 16, height: 16, accentColor: 'var(--accent-primary)' }} />
      {label}
    </label>
  );
}

function Notice({ tone, role, children }: { tone: 'info' | 'warning' | 'danger'; role?: 'alert' | 'status'; children: React.ReactNode }) {
  return (
    <div role={role} style={{
      padding: '10px 14px', borderRadius: 'var(--radius-md)', fontSize: 'var(--text-xs)',
      backgroundColor: `var(--status-${tone}-bg)`, border: `1px solid var(--status-${tone}-border)`, color: `var(--status-${tone}-fg)`,
    }}>{children}</div>
  );
}

function ErrorRow({ message, onRetry }: { message: string; onRetry: () => void }) {
  return (
    <div role="alert" style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 12, flexWrap: 'wrap', padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: 'var(--status-danger-bg)', border: '1px solid var(--status-danger-border)', color: 'var(--status-danger-fg)', fontSize: 'var(--text-sm)' }}>
      <span>{message}</span>
      <Button size="sm" variant="secondary" onClick={onRetry}>Retry</Button>
    </div>
  );
}

function SaveRow({ saving, saved, label, onSave, meta }: { saving: boolean; saved: boolean; label: string; onSave: () => void; meta?: string }) {
  return (
    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'flex-end', gap: 12, flexWrap: 'wrap' }}>
      {meta && !saved && <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{meta}</span>}
      <span role="status" style={{ fontSize: 'var(--text-xs)', color: 'var(--status-success-fg)' }}>{saved ? 'Saved' : ''}</span>
      <Button size="sm" isLoading={saving} onClick={onSave}>{label}</Button>
    </div>
  );
}

function FormActions({ saving, submitLabel, onCancel }: { saving: boolean; submitLabel: string; onCancel: () => void }) {
  return (
    <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
      <Button type="button" size="sm" variant="ghost" onClick={onCancel}>Cancel</Button>
      <Button type="submit" size="sm" isLoading={saving}>{submitLabel}</Button>
    </div>
  );
}

function SectionTitle({ title, action }: { title: string; action?: React.ReactNode }) {
  return (
    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, flexWrap: 'wrap' }}>
      <h4 style={subHeading}>{title}</h4>
      {action || null}
    </div>
  );
}

function Stat({ label, value, note }: { label: string; value: number | null; note?: string }) {
  return (
    <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-md)', padding: '12px 14px', backgroundColor: 'var(--bg-surface)' }}>
      <div style={{ fontSize: '1.25rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', fontVariantNumeric: 'tabular-nums' }}>
        {value === null ? 'Not recorded' : `${value.toLocaleString()} credits`}
      </div>
      <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>{label}</div>
      {note && <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginTop: 2 }}>{note}</div>}
    </div>
  );
}

function DataTable({ caption, columns, rows, empty }: { caption: string; columns: string[]; rows: React.ReactNode[][]; empty: string }) {
  if (rows.length === 0) return <p style={{ ...muted, fontSize: 'var(--text-xs)', margin: 0 }}>{empty}</p>;
  return (
    <div style={{ overflowX: 'auto', border: '1px solid var(--border-default)', borderRadius: 'var(--radius-md)' }}>
      <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 'var(--text-xs)' }}>
        <caption style={{ position: 'absolute', width: 1, height: 1, overflow: 'hidden', clip: 'rect(0 0 0 0)', whiteSpace: 'nowrap' }}>{caption}</caption>
        <thead><tr>{columns.map((c, i) => <th key={i} scope="col" style={{ ...cell, color: 'var(--text-tertiary)', fontWeight: 'var(--font-medium)', borderTop: 'none' }}>{c}</th>)}</tr></thead>
        <tbody>{rows.map((r, ri) => <tr key={ri}>{r.map((v, i) => <td key={i} style={{ ...cell, color: 'var(--text-primary)' }}>{v}</td>)}</tr>)}</tbody>
      </table>
    </div>
  );
}

const muted: React.CSSProperties = { margin: 0, fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' };
const labelStyle: React.CSSProperties = { display: 'block', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)', marginBottom: 2 };
const inputStyle: React.CSSProperties = {
  width: '100%', height: 36, padding: '0 10px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-control)',
  backgroundColor: 'var(--bg-input)', color: 'var(--text-primary)', fontSize: 'var(--text-sm)', boxSizing: 'border-box',
};
const grid3: React.CSSProperties = { display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(170px, 1fr))', gap: 12 };
const subCard: React.CSSProperties = { border: '1px solid var(--border-default)', borderRadius: 'var(--radius-md)', padding: 14, backgroundColor: 'var(--bg-primary)' };
const subHeading: React.CSSProperties = { margin: 0, fontSize: 'var(--text-xs)', fontWeight: 'var(--font-semibold)', textTransform: 'uppercase', letterSpacing: '0.05em', color: 'var(--text-tertiary)' };
const cell: React.CSSProperties = { padding: '7px 10px', textAlign: 'left', borderTop: '1px solid var(--border-default)', whiteSpace: 'nowrap' };
const chip: React.CSSProperties = { display: 'inline-flex', alignItems: 'center', gap: 4, padding: '2px 4px 2px 10px', borderRadius: 'var(--radius-full)', border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-tertiary)', fontSize: 'var(--text-xs)', color: 'var(--text-primary)' };
const chipRemove: React.CSSProperties = { border: 'none', background: 'transparent', color: 'var(--text-secondary)', cursor: 'pointer', fontSize: 14, lineHeight: 1, width: 22, height: 22, borderRadius: 'var(--radius-full)' };
const emptyBox: React.CSSProperties = { border: '1px dashed var(--border-default)', borderRadius: 'var(--radius-md)', padding: '20px 14px', textAlign: 'center', fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' };
