import { useEffect, useState, useMemo, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import {
  listSchedules,
  createSchedule,
  updateSchedule,
  deleteSchedule,
  listTemplates,
  type NotificationSchedule,
  type NotificationTemplate,
  type NotificationChannel,
  type ScheduleRecipientType,
  type ScheduleType,
  type ScheduleStatus,
} from '../../../services/notification.service';

// ─── Constants ────────────────────────────────────────────────────────────────

const CHANNELS: NotificationChannel[] = ['inapp', 'push', 'email', 'sms'];
const CHANNEL_LABELS: Record<string, string> = {
  inapp: 'In-App', push: 'Push', email: 'Email', sms: 'SMS',
};
const STATUS_COLORS: Record<string, string> = {
  active:    'var(--success)',
  paused:    '#b45309',
  completed: 'var(--text-tertiary)',
  cancelled: 'var(--error)',
};

const RECIPIENT_TYPES: Array<{
  value: ScheduleRecipientType;
  label: string;
  description: string;
}> = [
  {
    value: 'user',
    label: 'Selected User',
    description: 'Schedule for a single user ID you specify.',
  },
  {
    value: 'device_users',
    label: 'All Users (Devices)',
    description: 'Schedule for every user with a registered notification device.',
  },
  {
    value: 'auth_users',
    label: 'All Users (Auth)',
    description: 'Schedule for every active user in the Auth module.',
  },
];

const LIMIT = 20;

// ─── Helpers ─────────────────────────────────────────────────────────────────

/** Extract all {{urls.*}} placeholder keys from a string. */
function extractUrlKeys(text: string): string[] {
  return [...new Set(
    [...(text ?? '').matchAll(/\{\{(urls\.[^}]+)\}\}/g)].map(m => m[1].trim()),
  )];
}

// ─── Default form state ───────────────────────────────────────────────────────

interface UrlEntry { key: string; value: string }

interface FormState {
  name: string;
  channel: NotificationChannel;
  recipientType: ScheduleRecipientType;
  recipientRef: string;
  scheduleType: ScheduleType;
  cronExpression: string;
  runAt: string;
  timezone: string;
  maxRuns: string;
  templateId: string;
  urlContext: UrlEntry[];
}

const DEFAULT_FORM: FormState = {
  name:           '',
  channel:        'inapp',
  recipientType:  'user',
  recipientRef:   '',
  scheduleType:   'once',
  cronExpression: '',
  runAt:          '',
  timezone:       '',
  maxRuns:        '',
  templateId:     '',
  urlContext:     [],
};

// ─── Shared micro-styles ──────────────────────────────────────────────────────

const inp: React.CSSProperties = {
  width: '100%', boxSizing: 'border-box',
  padding: '9px 12px',
  borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-default)',
  background: 'var(--bg-primary)',
  color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)',
  outline: 'none',
};

const lbl: React.CSSProperties = {
  display: 'block', marginBottom: 5,
  fontSize: '0.65rem', fontWeight: 700,
  color: 'var(--text-tertiary)',
  textTransform: 'uppercase', letterSpacing: '0.06em',
};

// ─── ScheduleFormModal ────────────────────────────────────────────────────────

interface ModalProps {
  templates: NotificationTemplate[];
  projectId: string;
  onClose: () => void;
  onSaved: () => void;
}

function ScheduleFormModal({ templates, projectId, onClose, onSaved }: ModalProps) {
  const [form, setForm] = useState<FormState>(DEFAULT_FORM);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  const setF = <K extends keyof FormState>(key: K, value: FormState[K]) =>
    setForm(f => ({ ...f, [key]: value }));

  // ── Filtered templates by current channel ─────────────────────────────────
  const channelTemplates = useMemo(
    () => templates.filter(t => t.channel === form.channel && t.is_active),
    [templates, form.channel],
  );

  // ── Selected template ─────────────────────────────────────────────────────
  const selectedTemplate = useMemo(
    () => templates.find(t => t.id === form.templateId) ?? null,
    [templates, form.templateId],
  );

  // ── Detected URL context keys from selected template ──────────────────────
  const detectedUrlKeys = useMemo(() => {
    if (!selectedTemplate) return [];
    const text = `${selectedTemplate.subject ?? ''}\n${selectedTemplate.body ?? ''}`;
    return extractUrlKeys(text);
  }, [selectedTemplate]);

  // When template changes, merge detected keys into urlContext (preserve existing values)
  useEffect(() => {
    if (detectedUrlKeys.length === 0) return;
    setForm(f => {
      const existingKeys = new Set(f.urlContext.map(e => e.key));
      const toAdd: UrlEntry[] = detectedUrlKeys
        .filter(k => !existingKeys.has(k))
        .map(k => ({ key: k, value: '' }));
      if (toAdd.length === 0) return f;
      return { ...f, urlContext: [...f.urlContext, ...toAdd] };
    });
  }, [detectedUrlKeys]);

  // When channel changes, reset template and url context
  const handleChannelChange = (ch: NotificationChannel) => {
    setForm(f => ({ ...f, channel: ch, templateId: '', urlContext: [] }));
  };

  // URL context CRUD
  const setUrlEntry = (i: number, field: 'key' | 'value', val: string) =>
    setForm(f => ({
      ...f,
      urlContext: f.urlContext.map((e, idx) => idx === i ? { ...e, [field]: val } : e),
    }));
  const addUrlEntry = () =>
    setForm(f => ({ ...f, urlContext: [...f.urlContext, { key: 'urls.', value: '' }] }));
  const removeUrlEntry = (i: number) =>
    setForm(f => ({ ...f, urlContext: f.urlContext.filter((_, idx) => idx !== i) }));

  // ── Validation ────────────────────────────────────────────────────────────
  const validationError = useMemo(() => {
    if (!form.name.trim()) return 'Name is required';
    if (form.recipientType === 'user' && !form.recipientRef.trim())
      return 'Recipient ID is required for Selected User mode';
    if (form.scheduleType === 'once' && !form.runAt)
      return 'Run At is required for one-time schedules';
    if (form.scheduleType === 'recurring' && !form.cronExpression.trim())
      return 'Cron expression is required for recurring schedules';
    return null;
  }, [form]);

  // ── Save ─────────────────────────────────────────────────────────────────
  const handleSave = async () => {
    if (validationError) { setError(validationError); return; }
    setSaving(true); setError('');

    // Build flat url context object
    const context: Record<string, unknown> = {};
    for (const { key, value } of form.urlContext) {
      if (key.trim() && value.trim()) context[key.trim()] = value.trim();
    }

    const maxRuns = form.maxRuns.trim() ? parseInt(form.maxRuns, 10) : undefined;

    // Convert the datetime-local value (browser local wall-clock time) to a
    // UTC ISO string so the backend receives an unambiguous timestamp.
    // datetime-local always stores "YYYY-MM-DDThh:mm" in the browser's local
    // timezone. new Date(yr, mo-1, dy, hr, mn) constructs a Date in local
    // time; .toISOString() converts it to UTC RFC3339. This means "20:06"
    // entered by a UTC+3 user becomes "17:06:00.000Z" — and the backend
    // parser matches on RFC3339 without any naive-UTC assumption.
    const toUTCISO = (dt: string): string => {
      const [datePart, timePart = '00:00'] = dt.split('T');
      const [yr, mo, dy] = datePart.split('-').map(Number);
      const [hr, mn] = timePart.split(':').map(Number);
      return new Date(yr, mo - 1, dy, hr, mn).toISOString();
    };

    try {
      await createSchedule(projectId, {
        name:            form.name.trim(),
        channel:         form.channel,
        template_id:     form.templateId || undefined,
        recipient_type:  form.recipientType,
        recipient_ref:   form.recipientType === 'user' ? (form.recipientRef.trim() || undefined) : undefined,
        schedule_type:   form.scheduleType,
        cron_expression: form.scheduleType === 'recurring' ? form.cronExpression.trim() : undefined,
        run_at:          form.scheduleType === 'once' && form.runAt ? toUTCISO(form.runAt) : undefined,
        timezone:        form.timezone.trim() || undefined,
        max_runs:        maxRuns,
        context:         Object.keys(context).length > 0 ? context : undefined,
      });
      onSaved();
      onClose();
    } catch (e: unknown) {
      setError(
        (e as { response?: { data?: { message?: string } } }).response?.data?.message
        ?? 'Failed to create schedule',
      );
    } finally {
      setSaving(false);
    }
  };

  const selectedRecipient = RECIPIENT_TYPES.find(r => r.value === form.recipientType)!;

  return (
    // ── Backdrop
    <div style={{
      position: 'fixed', inset: 0, zIndex: 200,
      background: 'rgba(0,0,0,0.55)',
      display: 'flex', alignItems: 'flex-start', justifyContent: 'center',
      padding: '24px 16px', overflowY: 'auto',
    }}>
      {/* ── Modal box */}
      <div style={{
        width: '100%', maxWidth: 740,
        background: 'var(--bg-primary)',
        borderRadius: 'var(--radius-xl)',
        border: '1px solid var(--border-default)',
        boxShadow: '0 20px 60px rgba(0,0,0,0.4)',
        display: 'flex', flexDirection: 'column',
        maxHeight: 'calc(100vh - 48px)', overflow: 'hidden',
      }}>

        {/* Header */}
        <div style={{
          padding: '14px 20px', flexShrink: 0,
          borderBottom: '1px solid var(--border-default)',
          background: 'var(--bg-secondary)',
          display: 'flex', alignItems: 'center', gap: 12,
        }}>
          <div style={{ flex: 1 }}>
            <h3 style={{ margin: 0, fontSize: '0.95rem', fontWeight: 700, color: 'var(--text-primary)' }}>
              New Schedule
            </h3>
            <p style={{ margin: '2px 0 0', fontSize: '0.7rem', color: 'var(--text-tertiary)' }}>
              One-time or recurring scheduled notification
            </p>
          </div>
          <button
            onClick={onClose}
            style={{ padding: '5px 14px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', color: 'var(--text-secondary)', fontSize: '0.78rem', cursor: 'pointer' }}
          >Cancel</button>
          <button
            onClick={handleSave}
            disabled={saving}
            style={{ padding: '5px 20px', borderRadius: 'var(--radius-md)', border: 'none', background: 'var(--accent)', color: 'var(--text-on-accent)', fontSize: '0.78rem', fontWeight: 700, cursor: saving ? 'wait' : 'pointer', opacity: saving ? 0.7 : 1 }}
          >{saving ? 'Creating…' : 'Create Schedule'}</button>
        </div>

        {/* Body */}
        <div style={{ overflowY: 'auto', padding: '22px 24px', display: 'flex', flexDirection: 'column', gap: 24 }}>

          {error && (
            <div style={{ padding: '10px 14px', borderRadius: 'var(--radius-md)', background: 'var(--error-subtle)', color: 'var(--error)', fontSize: '0.8rem' }}>
              {error}
            </div>
          )}

          {/* ── Core fields: 2-column grid ────────────────────────────────── */}
          <section>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 14 }}>

              {/* Name */}
              <div>
                <label style={lbl}>Name *</label>
                <input
                  value={form.name}
                  onChange={e => setF('name', e.target.value)}
                  placeholder="Morning digest"
                  style={inp}
                />
              </div>

              {/* Channel */}
              <div>
                <label style={lbl}>Channel</label>
                <select
                  value={form.channel}
                  onChange={e => handleChannelChange(e.target.value as NotificationChannel)}
                  style={{ ...inp, cursor: 'pointer' }}
                >
                  {CHANNELS.map(ch => <option key={ch} value={ch}>{CHANNEL_LABELS[ch]}</option>)}
                </select>
              </div>

              {/* Recipient Type */}
              <div>
                <label style={lbl}>Recipient Type</label>
                <select
                  value={form.recipientType}
                  onChange={e => setF('recipientType', e.target.value as ScheduleRecipientType)}
                  style={{ ...inp, cursor: 'pointer' }}
                >
                  {RECIPIENT_TYPES.map(r => (
                    <option key={r.value} value={r.value}>{r.label}</option>
                  ))}
                </select>
                <p style={{ margin: '4px 0 0', fontSize: '0.62rem', color: 'var(--text-tertiary)', lineHeight: 1.45 }}>
                  {selectedRecipient.description}
                </p>
              </div>

              {/* Recipient Ref — only for 'user' mode */}
              <div>
                <label style={lbl}>
                  Recipient Ref
                  {form.recipientType !== 'user' && (
                    <span style={{ fontWeight: 400, textTransform: 'none', letterSpacing: 0, marginLeft: 4 }}>
                      (not used)
                    </span>
                  )}
                </label>
                <input
                  value={form.recipientRef}
                  onChange={e => setF('recipientRef', e.target.value)}
                  placeholder={form.recipientType === 'user' ? 'User ID' : 'N/A — recipients resolved automatically'}
                  disabled={form.recipientType !== 'user'}
                  style={{ ...inp, opacity: form.recipientType !== 'user' ? 0.4 : 1, cursor: form.recipientType !== 'user' ? 'not-allowed' : undefined }}
                />
                {form.recipientType === 'user' && (
                  <p style={{ margin: '4px 0 0', fontSize: '0.62rem', color: 'var(--text-tertiary)' }}>
                    User ID, segment key, or left blank for broadcast
                  </p>
                )}
              </div>

              {/* Schedule Type */}
              <div>
                <label style={lbl}>Schedule Type</label>
                <select
                  value={form.scheduleType}
                  onChange={e => setF('scheduleType', e.target.value as ScheduleType)}
                  style={{ ...inp, cursor: 'pointer' }}
                >
                  <option value="once">Once</option>
                  <option value="recurring">Recurring (Cron)</option>
                </select>
              </div>

              {/* Run At / Cron Expression */}
              <div>
                {form.scheduleType === 'once' ? (
                  <>
                    <label style={lbl}>Run At *</label>
                    <input
                      type="datetime-local"
                      value={form.runAt}
                      onChange={e => setF('runAt', e.target.value)}
                      style={inp}
                    />
                    <p style={{ margin: '4px 0 0', fontSize: '0.62rem', color: 'var(--text-tertiary)' }}>
                      run_at — when this one-time schedule fires
                    </p>
                  </>
                ) : (
                  <>
                    <label style={lbl}>Cron Expression *</label>
                    <input
                      value={form.cronExpression}
                      onChange={e => setF('cronExpression', e.target.value)}
                      placeholder="0 9 * * 1-5"
                      style={{ ...inp, fontFamily: 'monospace', fontSize: '0.8rem' }}
                    />
                    <p style={{ margin: '4px 0 0', fontSize: '0.62rem', color: 'var(--text-tertiary)' }}>
                      Standard 5-field cron — e.g. <code style={{ fontFamily: 'monospace' }}>0 9 * * 1-5</code> = weekdays at 9am
                    </p>
                  </>
                )}
              </div>

              {/* Max Runs */}
              <div>
                <label style={lbl}>Max Runs</label>
                <input
                  value={form.maxRuns}
                  onChange={e => setF('maxRuns', e.target.value.replace(/\D/g, ''))}
                  placeholder="∞"
                  style={inp}
                />
                <p style={{ margin: '4px 0 0', fontSize: '0.62rem', color: 'var(--text-tertiary)' }}>
                  Leave blank for unlimited
                </p>
              </div>

              {/* Template */}
              <div>
                <label style={lbl}>Template</label>
                <select
                  value={form.templateId}
                  onChange={e => setF('templateId', e.target.value)}
                  style={{ ...inp, cursor: 'pointer' }}
                >
                  <option value="">— No template —</option>
                  {channelTemplates.map(t => (
                    <option key={t.id} value={t.id}>{t.name}</option>
                  ))}
                </select>
                {channelTemplates.length === 0 && (
                  <p style={{ margin: '4px 0 0', fontSize: '0.62rem', color: 'var(--text-tertiary)' }}>
                    No active {CHANNEL_LABELS[form.channel]} templates — create one in Templates first
                  </p>
                )}
              </div>

            </div>
          </section>

          {/* ── Timezone (optional) ──────────────────────────────────────── */}
          <section>
            <div>
              <label style={lbl}>Timezone</label>
              <input
                value={form.timezone}
                onChange={e => setF('timezone', e.target.value)}
                placeholder="Africa/Nairobi"
                style={inp}
              />
              <p style={{ margin: '4px 0 0', fontSize: '0.62rem', color: 'var(--text-tertiary)' }}>
                {form.scheduleType === 'once'
                  ? 'Optional. The UI picker already uses your browser timezone. Set this only when calling the API directly.'
                  : 'IANA timezone for cron evaluation, e.g. Africa/Nairobi. Defaults to UTC.'}
              </p>
            </div>
          </section>

          {/* ── Dynamic URL Context ───────────────────────────────────────── */}
          {(form.urlContext.length > 0 || form.templateId) && (
            <section>
              <div style={{
                padding: '14px 16px',
                borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)',
                background: 'var(--bg-secondary)',
              }}>
                <div style={{ display: 'flex', alignItems: 'baseline', gap: 8, marginBottom: 12 }}>
                  <p style={{ margin: 0, fontSize: '0.7rem', fontWeight: 700, color: 'var(--text-secondary)', textTransform: 'uppercase', letterSpacing: '0.08em' }}>
                    URL Context
                  </p>
                  {detectedUrlKeys.length > 0 && (
                    <span style={{ fontSize: '0.62rem', color: 'var(--text-tertiary)' }}>
                      — {detectedUrlKeys.length} placeholder{detectedUrlKeys.length !== 1 ? 's' : ''} detected in selected template
                    </span>
                  )}
                </div>

                {form.urlContext.length === 0 ? (
                  <p style={{ margin: '0 0 12px', fontSize: '0.8rem', color: 'var(--text-tertiary)' }}>
                    No URL context entries yet. Select a template that uses <code style={{ fontFamily: 'monospace', fontSize: '0.75rem' }}>{'{{urls.*}}'}</code> placeholders — they'll appear here automatically.
                  </p>
                ) : (
                  <div style={{ marginBottom: 12 }}>
                    {/* Table header */}
                    <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 32px', gap: 8, marginBottom: 6 }}>
                      <span style={{ fontSize: '0.6rem', fontWeight: 700, color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.05em' }}>Key</span>
                      <span style={{ fontSize: '0.6rem', fontWeight: 700, color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.05em' }}>Value</span>
                      <span />
                    </div>
                    {form.urlContext.map((entry, i) => (
                      <div key={i} style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 32px', gap: 8, marginBottom: 7, alignItems: 'center' }}>
                        <input
                          value={entry.key}
                          onChange={e => setUrlEntry(i, 'key', e.target.value)}
                          placeholder="urls.verify"
                          style={{ ...inp, padding: '6px 10px', fontSize: '0.75rem', fontFamily: 'monospace' }}
                        />
                        <input
                          value={entry.value}
                          onChange={e => setUrlEntry(i, 'value', e.target.value)}
                          placeholder="https://…"
                          style={{ ...inp, padding: '6px 10px', fontSize: '0.75rem' }}
                        />
                        <button
                          onClick={() => removeUrlEntry(i)}
                          style={{ background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-tertiary)', fontSize: '1rem', padding: 0, textAlign: 'center' }}
                        >×</button>
                      </div>
                    ))}
                  </div>
                )}

                <button
                  onClick={addUrlEntry}
                  style={{
                    padding: '5px 14px', borderRadius: 'var(--radius-md)',
                    border: '1px dashed var(--border-default)',
                    background: 'transparent', color: 'var(--text-secondary)',
                    fontSize: '0.75rem', cursor: 'pointer',
                  }}
                >+ Add URL Context</button>
              </div>
            </section>
          )}

        </div>
      </div>
    </div>
  );
}

// ─── NotificationSchedules — list page ───────────────────────────────────────

export default function NotificationSchedules() {
  const { id: projectId } = useParams<{ id: string }>();
  const [schedules, setSchedules]   = useState<NotificationSchedule[]>([]);
  const [templates, setTemplates]   = useState<NotificationTemplate[]>([]);
  const [total, setTotal]           = useState(0);
  const [offset, setOffset]         = useState(0);
  const [loading, setLoading]       = useState(true);
  const [showModal, setShowModal]   = useState(false);
  const [error, setError]           = useState('');

  const load = useCallback(() => {
    if (!projectId) return;
    setLoading(true);
    Promise.all([
      listSchedules(projectId, { limit: LIMIT, offset }),
      listTemplates(projectId, { limit: 100 }),
    ])
      .then(([sRes, tRes]) => {
        setSchedules(sRes.data.data?.items ?? []);
        setTotal(sRes.data.data?.total ?? 0);
        setTemplates(tRes.data.data?.items ?? []);
        setError('');
      })
      .catch(() => setError('Failed to load schedules'))
      .finally(() => setLoading(false));
  }, [projectId, offset]);

  useEffect(load, [load]);

  const handleTogglePause = async (s: NotificationSchedule) => {
    if (!projectId) return;
    const newStatus: ScheduleStatus = s.status === 'active' ? 'paused' : 'active';
    try {
      await updateSchedule(projectId, s.id, { status: newStatus });
      load();
    } catch { setError('Failed to update schedule'); }
  };

  const handleDelete = async (id: string) => {
    if (!projectId || !confirm('Delete this schedule? This cannot be undone.')) return;
    try { await deleteSchedule(projectId, id); load(); }
    catch { setError('Failed to delete schedule'); }
  };

  const recipientLabel = (rt: string) =>
    RECIPIENT_TYPES.find(r => r.value === rt)?.label ?? rt;

  return (
    <>
      {showModal && projectId && (
        <ScheduleFormModal
          templates={templates}
          projectId={projectId}
          onClose={() => setShowModal(false)}
          onSaved={load}
        />
      )}

      <div style={{ padding: 32 }}>
        {/* Page header */}
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: 24 }}>
          <div>
            <h2 style={{ margin: 0, fontSize: '1.1rem', fontWeight: 700, color: 'var(--text-primary)' }}>Schedules</h2>
            <p style={{ margin: '4px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
              One-time and recurring scheduled notifications.
            </p>
          </div>
          <button
            onClick={() => setShowModal(true)}
            style={{ padding: '9px 20px', borderRadius: 'var(--radius-md)', border: 'none', background: 'var(--accent)', color: 'var(--text-on-accent)', fontSize: 'var(--text-sm)', fontWeight: 700, cursor: 'pointer' }}
          >
            + New Schedule
          </button>
        </div>

        {/* Error banner */}
        {error && (
          <div style={{ marginBottom: 16, padding: '10px 14px', borderRadius: 'var(--radius-md)', background: 'var(--error-subtle)', color: 'var(--error)', fontSize: 'var(--text-sm)' }}>
            {error}
          </div>
        )}

        {/* Loading */}
        {loading ? (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            {[1, 2, 3].map(i => (
              <div key={i} style={{ height: 52, borderRadius: 'var(--radius-lg)', background: 'var(--bg-secondary)', animation: 'pulse 1.5s ease-in-out infinite' }} />
            ))}
          </div>
        ) : schedules.length === 0 ? (
          /* Empty state */
          <div style={{ padding: '60px 0', textAlign: 'center', border: '1px dashed var(--border-default)', borderRadius: 'var(--radius-lg)' }}>
            <p style={{ margin: '0 0 4px', fontSize: '0.9rem', fontWeight: 700, color: 'var(--text-secondary)' }}>No schedules yet</p>
            <p style={{ margin: '0 0 18px', fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>
              Create your first schedule to send recurring or one-time notifications.
            </p>
            <button
              onClick={() => setShowModal(true)}
              style={{ padding: '8px 22px', borderRadius: 'var(--radius-md)', border: 'none', background: 'var(--accent)', color: 'var(--text-on-accent)', fontSize: 'var(--text-sm)', cursor: 'pointer' }}
            >+ New Schedule</button>
          </div>
        ) : (
          /* Table */
          <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden' }}>
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr style={{ background: 'var(--bg-secondary)', borderBottom: '1px solid var(--border-default)' }}>
                  {['Name', 'Channel', 'Recipients', 'Type', 'Cron / Run At', 'Runs', 'Status', ''].map((h, i) => (
                    <th
                      key={i}
                      style={{ padding: '10px 16px', textAlign: 'left', fontSize: '0.65rem', fontWeight: 700, color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.05em', whiteSpace: 'nowrap' }}
                    >{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {schedules.map((sc, i) => (
                  <tr key={sc.id} style={{ borderBottom: i < schedules.length - 1 ? '1px solid var(--border-subtle)' : 'none' }}>

                    {/* Name */}
                    <td style={{ padding: '11px 16px', fontSize: 'var(--text-sm)', fontWeight: 600, color: 'var(--text-primary)', minWidth: 140 }}>
                      {sc.name}
                    </td>

                    {/* Channel */}
                    <td style={{ padding: '11px 16px' }}>
                      <span style={{ fontSize: '0.68rem', padding: '2px 8px', borderRadius: 'var(--radius-full)', background: 'var(--bg-tertiary)', color: 'var(--text-secondary)', fontWeight: 600 }}>
                        {CHANNEL_LABELS[sc.channel] ?? sc.channel}
                      </span>
                    </td>

                    {/* Recipient Type */}
                    <td style={{ padding: '11px 16px', fontSize: '0.75rem', color: 'var(--text-secondary)' }}>
                      {recipientLabel(sc.recipient_type)}
                    </td>

                    {/* Schedule Type */}
                    <td style={{ padding: '11px 16px', fontSize: '0.75rem', color: 'var(--text-secondary)' }}>
                      {sc.schedule_type === 'once' ? 'Once' : 'Recurring'}
                    </td>

                    {/* Cron / Run At */}
                    <td style={{ padding: '11px 16px', fontSize: '0.7rem', fontFamily: 'monospace', color: 'var(--text-secondary)', maxWidth: 180 }}>
                      {sc.cron_expression
                        ? sc.cron_expression
                        : sc.next_run_at
                          ? new Date(sc.next_run_at).toLocaleString()
                          : '—'}
                    </td>

                    {/* Runs */}
                    <td style={{ padding: '11px 16px', fontSize: '0.75rem', color: 'var(--text-secondary)' }}>
                      {sc.run_count}{sc.max_runs ? `/${sc.max_runs}` : ''}
                    </td>

                    {/* Status */}
                    <td style={{ padding: '11px 16px' }}>
                      <span style={{
                        fontSize: '0.68rem', fontWeight: 700,
                        padding: '2px 8px', borderRadius: 'var(--radius-full)',
                        background: sc.status === 'active'
                          ? 'rgba(16,185,129,0.08)'
                          : sc.status === 'paused'
                            ? 'rgba(180,83,9,0.06)'
                            : 'var(--bg-tertiary)',
                        color: STATUS_COLORS[sc.status] ?? 'var(--text-tertiary)',
                        border: `1px solid ${sc.status === 'active' ? 'rgba(16,185,129,0.2)' : sc.status === 'paused' ? 'rgba(180,83,9,0.15)' : 'var(--border-subtle)'}`,
                      }}>
                        {sc.status}
                      </span>
                    </td>

                    {/* Actions */}
                    <td style={{ padding: '11px 16px', textAlign: 'right', whiteSpace: 'nowrap' }}>
                      {(sc.status === 'active' || sc.status === 'paused') && (
                        <button
                          onClick={() => handleTogglePause(sc)}
                          style={{ marginRight: 6, padding: '4px 10px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', color: 'var(--text-secondary)', fontSize: '0.7rem', cursor: 'pointer' }}
                        >
                          {sc.status === 'active' ? 'Pause' : 'Resume'}
                        </button>
                      )}
                      <button
                        onClick={() => handleDelete(sc.id)}
                        style={{ padding: '4px 10px', borderRadius: 'var(--radius-md)', border: '1px solid rgba(239,68,68,0.3)', background: 'transparent', color: 'var(--error)', fontSize: '0.7rem', cursor: 'pointer' }}
                      >Delete</button>
                    </td>

                  </tr>
                ))}
              </tbody>
            </table>

            {/* Pagination */}
            {total > LIMIT && (
              <div style={{ padding: '10px 16px', borderTop: '1px solid var(--border-default)', display: 'flex', gap: 10, justifyContent: 'flex-end', alignItems: 'center', background: 'var(--bg-secondary)' }}>
                <button
                  onClick={() => setOffset(Math.max(0, offset - LIMIT))}
                  disabled={offset === 0}
                  style={{ padding: '4px 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', color: 'var(--text-secondary)', fontSize: '0.72rem', cursor: 'pointer', opacity: offset === 0 ? 0.4 : 1 }}
                >← Prev</button>
                <span style={{ fontSize: '0.72rem', color: 'var(--text-tertiary)' }}>
                  {offset + 1}–{Math.min(offset + LIMIT, total)} of {total}
                </span>
                <button
                  onClick={() => setOffset(offset + LIMIT)}
                  disabled={offset + LIMIT >= total}
                  style={{ padding: '4px 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', color: 'var(--text-secondary)', fontSize: '0.72rem', cursor: 'pointer', opacity: offset + LIMIT >= total ? 0.4 : 1 }}
                >Next →</button>
              </div>
            )}
          </div>
        )}

        <style>{`@keyframes pulse { 0%,100%{opacity:1} 50%{opacity:0.5} }`}</style>
      </div>
    </>
  );
}
