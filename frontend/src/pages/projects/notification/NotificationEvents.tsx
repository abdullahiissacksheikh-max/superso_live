/**
 * NotificationEvents.tsx
 *
 * Events management page for the Notification Engine dashboard.
 * Each event maps to one or more channel templates (multi-channel architecture).
 * New / Edit opens a modal overlay — the existing page and navigation remain unchanged.
 *
 * Multi-channel model:
 *   event_key  →  templates[].{ channel, template_slug }
 *   POST /v1/notifications/trigger resolves all templates automatically
 */

import { useEffect, useState, useRef } from 'react';
import { useParams } from 'react-router-dom';
import {
  listEventsV2,
  createEventV2,
  updateEventV2,
  deleteEvent,
  testEventById,
  listTemplates,
  type NotificationEventV2,
  type CreateEventRequest,
  type UpdateEventRequest,
  type TestEventRequest,
  type NotificationTemplate,
  type NotificationChannel,
} from '../../../services/notification.service';

// ─── Constants ────────────────────────────────────────────────────────────────

const CHANNELS: NotificationChannel[] = ['email', 'push', 'sms', 'inapp'];
const CH_LABEL: Record<string, string> = {
  email: 'Email', push: 'Push', sms: 'SMS', inapp: 'In-App',
};
const CH_COLOR: Record<string, string> = {
  email: '#3b82f6',
  push:  '#8b5cf6',
  sms:   '#10b981',
  inapp: '#f59e0b',
};
const CATEGORIES = ['auth', 'transactional', 'marketing', 'digest', 'system'];
const LIMIT = 20;

const DEFAULT_CONTEXT = `{
  "user": {
    "full_name": "Test User",
    "email": "test@example.com"
  },
  "app": {
    "name": "My App"
  }
}`;

// ─── Helpers ──────────────────────────────────────────────────────────────────

function fmtDate(iso: string) {
  return new Date(iso).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
}

function isValidEventKey(k: string) {
  return /^[a-z][a-z0-9_.]*$/.test(k);
}

// ─── ChannelBadge ─────────────────────────────────────────────────────────────

function ChannelBadge({ channel, dimmed = false }: { channel: NotificationChannel; dimmed?: boolean }) {
  const color = dimmed ? 'var(--text-tertiary)' : CH_COLOR[channel];
  return (
    <span style={{
      display: 'inline-flex', alignItems: 'center',
      padding: '2px 8px',
      borderRadius: 99,
      fontSize: '0.68rem',
      fontWeight: 'var(--font-semibold)',
      letterSpacing: '0.03em',
      background: dimmed ? 'var(--bg-tertiary)' : `${CH_COLOR[channel]}18`,
      color,
      border: `1px solid ${dimmed ? 'var(--border-subtle)' : CH_COLOR[channel] + '40'}`,
    }}>
      {CH_LABEL[channel]}
    </span>
  );
}

// ─── TemplateDropdown ─────────────────────────────────────────────────────────

function TemplateDropdown({
  channel,
  templates,
  selectedSlug,
  onChange,
}: {
  channel: NotificationChannel;
  templates: NotificationTemplate[];
  selectedSlug: string;
  onChange: (slug: string) => void;
}) {
  const channelTemplates = templates.filter(t => t.channel === channel && t.is_active);
  const allChannelTemplates = templates.filter(t => t.channel === channel);

  return (
    <select
      value={selectedSlug}
      onChange={e => onChange(e.target.value)}
      style={{
        flex: 1,
        padding: '7px 10px',
        borderRadius: 'var(--radius-md)',
        border: `1px solid ${selectedSlug ? CH_COLOR[channel] + '60' : 'var(--border-default)'}`,
        background: 'var(--bg-secondary)',
        color: selectedSlug ? 'var(--text-primary)' : 'var(--text-tertiary)',
        fontSize: 'var(--text-sm)',
        cursor: 'pointer',
      }}
    >
      <option value="">— not mapped —</option>
      {channelTemplates.length > 0 && (
        <optgroup label="Active templates">
          {channelTemplates.map(t => (
            <option key={t.id} value={t.slug}>
              {t.name} · {t.slug}
            </option>
          ))}
        </optgroup>
      )}
      {allChannelTemplates.filter(t => !t.is_active).length > 0 && (
        <optgroup label="Inactive templates">
          {allChannelTemplates.filter(t => !t.is_active).map(t => (
            <option key={t.id} value={t.slug}>
              {t.name} · {t.slug} (inactive)
            </option>
          ))}
        </optgroup>
      )}
      {allChannelTemplates.length === 0 && (
        <option disabled value="">
          No {CH_LABEL[channel]} templates in this project
        </option>
      )}
    </select>
  );
}

// ─── EventBuilder modal ────────────────────────────────────────────────────────

function EventBuilder({
  edit,
  templates,
  projectId,
  onClose,
  onSaved,
}: {
  edit: NotificationEventV2 | null;
  templates: NotificationTemplate[];
  projectId: string;
  onClose: () => void;
  onSaved: (ev: NotificationEventV2) => void;
}) {
  const isEdit = !!edit;

  // Event identity
  const [eventKey,    setEventKey]    = useState(edit?.event_key   ?? '');
  const [name,        setName]        = useState(edit?.name        ?? '');
  const [description, setDescription] = useState(edit?.description ?? '');
  const [category,    setCategory]    = useState(edit?.category    ?? '');
  const [isActive,    setIsActive]    = useState(edit?.is_active   ?? true);

  // Template slug per channel ('' = not mapped)
  const initSlug = (ch: NotificationChannel) =>
    edit?.templates.find(t => t.channel === ch)?.template_slug ?? '';

  const [slugEmail, setSlugEmail] = useState(initSlug('email'));
  const [slugPush,  setSlugPush]  = useState(initSlug('push'));
  const [slugSms,   setSlugSms]   = useState(initSlug('sms'));
  const [slugInapp, setSlugInapp] = useState(initSlug('inapp'));

  const slugMap: Record<NotificationChannel, { get: string; set: (v: string) => void }> = {
    email: { get: slugEmail, set: setSlugEmail },
    push:  { get: slugPush,  set: setSlugPush  },
    sms:   { get: slugSms,   set: setSlugSms   },
    inapp: { get: slugInapp, set: setSlugInapp },
  };

  // Test panel
  const [testRecipient, setTestRecipient] = useState('test-user');
  const [testContext,   setTestContext]   = useState(DEFAULT_CONTEXT);
  const [testDryRun,    setTestDryRun]    = useState(false);
  const [testChannels,  setTestChannels]  = useState<NotificationChannel[]>([]);
  const [testRunning,   setTestRunning]   = useState(false);
  const [testResult,    setTestResult]    = useState<unknown>(null);
  const [testError,     setTestError]     = useState('');
  const testResultRef = useRef<HTMLPreElement>(null);

  const [saving, setSaving] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});

  const mappedChannels = CHANNELS.filter(ch => slugMap[ch].get);

  const validate = (): Record<string, string> => {
    const e: Record<string, string> = {};
    if (!name.trim()) e.name = 'Name is required';
    if (!isEdit) {
      if (!eventKey.trim()) e.event_key = 'Event key is required';
      else if (!isValidEventKey(eventKey)) e.event_key = 'Use lowercase letters, numbers, dots, underscores only';
    }
    // Template mapping is optional at creation (Workflow A: create the event
    // now, attach channel templates later via "Edit"). The backend only
    // enforces mappings at trigger time (422 event_no_templates) — it never
    // requires them here, so the form must not either.
    return e;
  };

  const handleSave = async () => {
    const errs = validate();
    if (Object.keys(errs).length > 0) { setErrors(errs); return; }
    setSaving(true);
    setErrors({});

    const templateMappings = CHANNELS
      .filter(ch => slugMap[ch].get)
      .map(ch => ({ channel: ch, template_slug: slugMap[ch].get }));

    try {
      let saved: NotificationEventV2;
      if (isEdit) {
        const req: UpdateEventRequest = {
          name: name.trim(),
          description: description.trim() || undefined,
          category: category || undefined,
          is_active: isActive,
          templates: templateMappings,
        };
        const res = await updateEventV2(projectId, edit!.id, req);
        saved = res.data.data!;
      } else {
        const req: CreateEventRequest = {
          event_key: eventKey.trim(),
          name: name.trim(),
          description: description.trim() || undefined,
          category: category || undefined,
          is_active: isActive,
          templates: templateMappings,
        };
        const res = await createEventV2(projectId, req);
        saved = res.data.data!;
      }
      onSaved(saved);
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { message?: string } } })
        ?.response?.data?.message;
      setErrors({ _: msg ?? 'Failed to save event. Check all fields and try again.' });
    } finally {
      setSaving(false);
    }
  };

  const handleTest = async () => {
    if (!isEdit) return;
    let ctx: Record<string, unknown>;
    try {
      ctx = JSON.parse(testContext);
    } catch {
      setTestError('Invalid JSON in context field');
      return;
    }
    setTestRunning(true);
    setTestResult(null);
    setTestError('');
    try {
      const req: TestEventRequest = {
        recipient_id: testRecipient.trim() || 'test-user',
        context: ctx,
        dry_run: testDryRun,
        channels: testChannels.length > 0 ? testChannels : undefined,
      };
      const res = await testEventById(projectId, edit!.id, req);
      setTestResult(res.data.data ?? res.data);
      setTimeout(() => testResultRef.current?.scrollIntoView({ behavior: 'smooth', block: 'nearest' }), 50);
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { message?: string } } })
        ?.response?.data?.message;
      setTestError(msg ?? 'Test trigger failed');
    } finally {
      setTestRunning(false);
    }
  };

  const toggleTestChannel = (ch: NotificationChannel) => {
    setTestChannels(prev =>
      prev.includes(ch) ? prev.filter(c => c !== ch) : [...prev, ch],
    );
  };

  // Close on backdrop click
  const handleBackdrop = (e: React.MouseEvent<HTMLDivElement>) => {
    if (e.target === e.currentTarget) onClose();
  };

  return (
    <div
      onClick={handleBackdrop}
      style={{
        position: 'fixed', inset: 0, zIndex: 200,
        background: 'rgba(0,0,0,0.55)',
        display: 'flex', alignItems: 'flex-start', justifyContent: 'center',
        padding: '20px 16px', overflowY: 'auto',
      }}
    >
      <div style={{
        width: '100%', maxWidth: 940,
        background: 'var(--bg-primary)',
        borderRadius: 'var(--radius-xl)',
        border: '1px solid var(--border-default)',
        boxShadow: '0 20px 60px rgba(0,0,0,0.4)',
        display: 'flex', flexDirection: 'column',
        maxHeight: 'calc(100vh - 40px)', overflow: 'hidden',
      }}>

        {/* ── Header ── */}
        <div style={{
          display: 'flex', alignItems: 'center', justifyContent: 'space-between',
          padding: '18px 24px',
          borderBottom: '1px solid var(--border-default)',
          flexShrink: 0,
        }}>
          <div>
            <div style={{
              fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)',
              color: 'var(--text-primary)',
            }}>
              {isEdit ? 'Edit Event' : 'New Event'}
            </div>
            {isEdit && (
              <div style={{
                fontSize: '0.72rem', color: 'var(--text-tertiary)', marginTop: 2,
                fontFamily: 'var(--font-mono)',
              }}>
                {edit.event_key}
              </div>
            )}
          </div>
          <button
            onClick={onClose}
            style={{
              background: 'none', border: 'none', cursor: 'pointer',
              color: 'var(--text-tertiary)', fontSize: '1.4rem', lineHeight: 1,
              padding: '2px 8px',
            }}
          >
            ×
          </button>
        </div>

        {/* ── Body ── */}
        <div style={{ display: 'flex', overflow: 'hidden', flex: 1, minHeight: 0 }}>

          {/* Left — Event definition */}
          <div style={{
            flex: 1, overflowY: 'auto', padding: '24px',
            borderRight: '1px solid var(--border-default)',
          }}>

            {/* Section: Identity */}
            <div style={{
              fontSize: '0.63rem', fontWeight: 'var(--font-semibold)',
              letterSpacing: '0.08em', textTransform: 'uppercase',
              color: 'var(--text-tertiary)', marginBottom: 14,
            }}>
              Event Identity
            </div>

            {/* Event Key (create only) */}
            {!isEdit && (
              <div style={{ marginBottom: 14 }}>
                <label style={{
                  fontSize: 'var(--text-xs)', color: 'var(--text-secondary)',
                  display: 'block', marginBottom: 5,
                }}>
                  Event Key <span style={{ color: 'var(--error)' }}>*</span>
                </label>
                <input
                  value={eventKey}
                  onChange={e => setEventKey(e.target.value.toLowerCase())}
                  placeholder="user.registered"
                  autoFocus
                  style={{
                    width: '100%', padding: '8px 11px', boxSizing: 'border-box',
                    borderRadius: 'var(--radius-md)',
                    border: `1px solid ${errors.event_key ? 'var(--error)' : 'var(--border-default)'}`,
                    background: 'var(--bg-secondary)', color: 'var(--text-primary)',
                    fontSize: 'var(--text-sm)', fontFamily: 'var(--font-mono)',
                  }}
                />
                {errors.event_key ? (
                  <div style={{ fontSize: '0.7rem', color: 'var(--error)', marginTop: 3 }}>{errors.event_key}</div>
                ) : (
                  <div style={{ fontSize: '0.7rem', color: 'var(--text-tertiary)', marginTop: 3 }}>
                    Lowercase letters, numbers, dots, underscores — e.g. <code>order.shipped</code>. Immutable after creation.
                  </div>
                )}
              </div>
            )}

            {/* Name */}
            <div style={{ marginBottom: 14 }}>
              <label style={{
                fontSize: 'var(--text-xs)', color: 'var(--text-secondary)',
                display: 'block', marginBottom: 5,
              }}>
                Name <span style={{ color: 'var(--error)' }}>*</span>
              </label>
              <input
                value={name}
                onChange={e => setName(e.target.value)}
                placeholder="User Registered"
                style={{
                  width: '100%', padding: '8px 11px', boxSizing: 'border-box',
                  borderRadius: 'var(--radius-md)',
                  border: `1px solid ${errors.name ? 'var(--error)' : 'var(--border-default)'}`,
                  background: 'var(--bg-secondary)', color: 'var(--text-primary)',
                  fontSize: 'var(--text-sm)',
                }}
              />
              {errors.name && (
                <div style={{ fontSize: '0.7rem', color: 'var(--error)', marginTop: 3 }}>{errors.name}</div>
              )}
            </div>

            {/* Description */}
            <div style={{ marginBottom: 14 }}>
              <label style={{
                fontSize: 'var(--text-xs)', color: 'var(--text-secondary)',
                display: 'block', marginBottom: 5,
              }}>
                Description
              </label>
              <textarea
                value={description}
                onChange={e => setDescription(e.target.value)}
                placeholder="Fires when a new user completes registration."
                rows={2}
                style={{
                  width: '100%', padding: '8px 11px', boxSizing: 'border-box',
                  borderRadius: 'var(--radius-md)',
                  border: '1px solid var(--border-default)',
                  background: 'var(--bg-secondary)', color: 'var(--text-primary)',
                  fontSize: 'var(--text-sm)', resize: 'vertical', fontFamily: 'inherit',
                }}
              />
            </div>

            {/* Category + Active */}
            <div style={{ display: 'flex', gap: 12, marginBottom: 28, alignItems: 'flex-end' }}>
              <div style={{ flex: 1 }}>
                <label style={{
                  fontSize: 'var(--text-xs)', color: 'var(--text-secondary)',
                  display: 'block', marginBottom: 5,
                }}>
                  Category
                </label>
                <input
                  list="event-category-suggestions"
                  value={category}
                  onChange={e => setCategory(e.target.value)}
                  placeholder="e.g. auth, onboarding, payment…"
                  style={{
                    width: '100%', padding: '8px 11px',
                    borderRadius: 'var(--radius-md)',
                    border: '1px solid var(--border-default)',
                    background: 'var(--bg-secondary)', color: 'var(--text-primary)',
                    fontSize: 'var(--text-sm)', boxSizing: 'border-box',
                  }}
                />
                <datalist id="event-category-suggestions">
                  {CATEGORIES.map(c => <option key={c} value={c} />)}
                </datalist>
              </div>

              <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
                <label style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>
                  Status
                </label>
                <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                  <button
                    onClick={() => setIsActive(v => !v)}
                    style={{
                      width: 40, height: 22,
                      borderRadius: 11, border: 'none', cursor: 'pointer',
                      background: isActive ? 'var(--success)' : 'var(--border-default)',
                      position: 'relative', transition: 'background 0.2s',
                      flexShrink: 0,
                    }}
                  >
                    <span style={{
                      position: 'absolute', top: 2,
                      left: isActive ? 20 : 2,
                      width: 18, height: 18,
                      borderRadius: '50%', background: '#fff',
                      transition: 'left 0.2s', boxShadow: '0 1px 3px rgba(0,0,0,0.3)',
                    }} />
                  </button>
                  <span style={{
                    fontSize: 'var(--text-xs)',
                    color: isActive ? 'var(--success)' : 'var(--text-tertiary)',
                    fontWeight: 'var(--font-medium)',
                  }}>
                    {isActive ? 'Active' : 'Inactive'}
                  </span>
                </div>
              </div>
            </div>

            {/* Section: Template Mappings */}
            <div style={{
              fontSize: '0.63rem', fontWeight: 'var(--font-semibold)',
              letterSpacing: '0.08em', textTransform: 'uppercase',
              color: 'var(--text-tertiary)', marginBottom: 6,
            }}>
              Template Mappings
            </div>
            <div style={{
              fontSize: '0.72rem', color: 'var(--text-tertiary)', marginBottom: 14,
            }}>
              Optional — select one template per channel, or skip and map them later.
              An event with no mappings saves fine but can't be triggered until at least one channel is mapped.
            </div>
            {errors.templates && (
              <div style={{
                fontSize: '0.7rem', color: 'var(--error)', marginBottom: 10,
                padding: '6px 10px', borderRadius: 'var(--radius-md)',
                background: 'rgba(239,68,68,0.08)', border: '1px solid var(--error)',
              }}>
                {errors.templates}
              </div>
            )}

            <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
              {CHANNELS.map(ch => (
                <div key={ch} style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                  {/* Channel label */}
                  <div style={{ width: 66, flexShrink: 0, display: 'flex', justifyContent: 'center' }}>
                    <ChannelBadge channel={ch} dimmed={!slugMap[ch].get} />
                  </div>

                  {/* Dropdown */}
                  <TemplateDropdown
                    channel={ch}
                    templates={templates}
                    selectedSlug={slugMap[ch].get}
                    onChange={slugMap[ch].set}
                  />

                  {/* Clear button */}
                  <button
                    onClick={() => slugMap[ch].set('')}
                    disabled={!slugMap[ch].get}
                    title="Remove mapping"
                    style={{
                      background: 'none', border: 'none', cursor: slugMap[ch].get ? 'pointer' : 'default',
                      color: 'var(--text-tertiary)', fontSize: '1.1rem', lineHeight: 1,
                      padding: '3px 5px', flexShrink: 0,
                      opacity: slugMap[ch].get ? 1 : 0.2,
                    }}
                  >
                    ×
                  </button>
                </div>
              ))}
            </div>

            {/* Mapped channels summary */}
            {mappedChannels.length > 0 && (
              <div style={{
                marginTop: 16, padding: '10px 12px',
                borderRadius: 'var(--radius-md)',
                background: 'var(--bg-tertiary)',
                fontSize: '0.72rem', color: 'var(--text-secondary)',
              }}>
                This event will trigger {mappedChannels.length} channel{mappedChannels.length > 1 ? 's' : ''} in parallel:{' '}
                {mappedChannels.map(ch => CH_LABEL[ch]).join(', ')}.
              </div>
            )}
          </div>

          {/* Right — Test Panel */}
          <div style={{
            width: 304, flexShrink: 0, overflowY: 'auto',
            padding: '24px',
            background: 'var(--bg-secondary)',
            display: 'flex', flexDirection: 'column', gap: 16,
          }}>
            <div style={{
              fontSize: '0.63rem', fontWeight: 'var(--font-semibold)',
              letterSpacing: '0.08em', textTransform: 'uppercase',
              color: 'var(--text-tertiary)',
            }}>
              Test Panel
            </div>

            {!isEdit ? (
              <div style={{
                padding: '12px 14px',
                borderRadius: 'var(--radius-md)',
                background: 'var(--bg-tertiary)',
                border: '1px solid var(--border-default)',
                fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)',
                lineHeight: 1.5,
              }}>
                Save the event first to enable the test panel. After saving, reopen the event to fire a test trigger.
              </div>
            ) : (
              <>
                {/* Recipient */}
                <div>
                  <label style={{
                    fontSize: 'var(--text-xs)', color: 'var(--text-secondary)',
                    display: 'block', marginBottom: 5,
                  }}>
                    Recipient ID
                  </label>
                  <input
                    value={testRecipient}
                    onChange={e => setTestRecipient(e.target.value)}
                    placeholder="test-user"
                    style={{
                      width: '100%', padding: '7px 10px', boxSizing: 'border-box',
                      borderRadius: 'var(--radius-md)',
                      border: '1px solid var(--border-default)',
                      background: 'var(--bg-primary)', color: 'var(--text-primary)',
                      fontSize: 'var(--text-sm)',
                    }}
                  />
                </div>

                {/* Channel filter (only when multiple channels are mapped) */}
                {mappedChannels.length > 1 && (
                  <div>
                    <label style={{
                      fontSize: 'var(--text-xs)', color: 'var(--text-secondary)',
                      display: 'block', marginBottom: 7,
                    }}>
                      Channels (all if none selected)
                    </label>
                    <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
                      {mappedChannels.map(ch => {
                        const active = testChannels.includes(ch);
                        return (
                          <button
                            key={ch}
                            onClick={() => toggleTestChannel(ch)}
                            style={{
                              padding: '3px 10px', borderRadius: 99,
                              border: `1px solid ${active ? CH_COLOR[ch] : 'var(--border-default)'}`,
                              background: active ? `${CH_COLOR[ch]}18` : 'transparent',
                              color: active ? CH_COLOR[ch] : 'var(--text-secondary)',
                              cursor: 'pointer', fontSize: '0.7rem', fontWeight: 'var(--font-medium)',
                              transition: 'all 0.15s',
                            }}
                          >
                            {CH_LABEL[ch]}
                          </button>
                        );
                      })}
                    </div>
                  </div>
                )}

                {/* Context JSON */}
                <div>
                  <label style={{
                    fontSize: 'var(--text-xs)', color: 'var(--text-secondary)',
                    display: 'block', marginBottom: 5,
                  }}>
                    Context (JSON)
                  </label>
                  <textarea
                    value={testContext}
                    onChange={e => setTestContext(e.target.value)}
                    rows={9}
                    spellCheck={false}
                    style={{
                      width: '100%', padding: '8px 10px', boxSizing: 'border-box',
                      borderRadius: 'var(--radius-md)',
                      border: '1px solid var(--border-default)',
                      background: 'var(--bg-primary)', color: 'var(--text-primary)',
                      fontSize: '0.74rem', fontFamily: 'var(--font-mono)',
                      resize: 'vertical', lineHeight: 1.5,
                    }}
                  />
                </div>

                {/* Dry run toggle */}
                <label style={{
                  display: 'flex', alignItems: 'center', gap: 8,
                  cursor: 'pointer', fontSize: 'var(--text-xs)',
                  color: 'var(--text-secondary)',
                }}>
                  <input
                    type="checkbox"
                    checked={testDryRun}
                    onChange={e => setTestDryRun(e.target.checked)}
                    style={{ width: 14, height: 14, accentColor: 'var(--primary)', cursor: 'pointer' }}
                  />
                  Dry run — renders templates but does not deliver
                </label>

                {/* Fire button */}
                <button
                  onClick={handleTest}
                  disabled={testRunning}
                  style={{
                    padding: '9px 16px',
                    borderRadius: 'var(--radius-md)',
                    border: 'none',
                    background: testRunning ? 'var(--border-default)' : 'var(--primary)',
                    color: testRunning ? 'var(--text-secondary)' : '#fff',
                    fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)',
                    cursor: testRunning ? 'not-allowed' : 'pointer',
                    transition: 'background 0.15s',
                  }}
                >
                  {testRunning
                    ? 'Sending…'
                    : testDryRun
                    ? '⚡ Dry Run'
                    : '⚡ Fire Test'}
                </button>

                {/* Test error */}
                {testError && (
                  <div style={{
                    padding: '8px 10px',
                    borderRadius: 'var(--radius-md)',
                    background: 'rgba(239,68,68,0.08)',
                    border: '1px solid var(--error)',
                    fontSize: 'var(--text-xs)', color: 'var(--error)',
                  }}>
                    {testError}
                  </div>
                )}

                {/* Test result */}
                {testResult !== null && (
                  <div>
                    <div style={{
                      fontSize: '0.63rem', fontWeight: 'var(--font-semibold)',
                      letterSpacing: '0.08em', textTransform: 'uppercase',
                      color: 'var(--text-tertiary)', marginBottom: 6,
                    }}>
                      Result
                    </div>
                    <pre
                      ref={testResultRef}
                      style={{
                        margin: 0, padding: '10px',
                        borderRadius: 'var(--radius-md)',
                        background: 'var(--bg-tertiary)',
                        fontSize: '0.7rem', color: 'var(--text-primary)',
                        fontFamily: 'var(--font-mono)',
                        whiteSpace: 'pre-wrap', wordBreak: 'break-all',
                        maxHeight: 280, overflowY: 'auto',
                        border: '1px solid var(--border-subtle)',
                      }}
                    >
                      {JSON.stringify(testResult, null, 2)}
                    </pre>
                  </div>
                )}
              </>
            )}
          </div>
        </div>

        {/* ── Footer ── */}
        <div style={{
          display: 'flex', alignItems: 'center', justifyContent: 'space-between',
          padding: '14px 24px',
          borderTop: '1px solid var(--border-default)',
          flexShrink: 0,
        }}>
          <div style={{ fontSize: 'var(--text-xs)', color: 'var(--error)', minHeight: 18 }}>
            {errors._ ?? ''}
          </div>
          <div style={{ display: 'flex', gap: 10 }}>
            <button
              onClick={onClose}
              style={{
                padding: '8px 18px', borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)',
                background: 'transparent', color: 'var(--text-secondary)',
                fontSize: 'var(--text-sm)', cursor: 'pointer',
              }}
            >
              Cancel
            </button>
            <button
              onClick={handleSave}
              disabled={saving}
              style={{
                padding: '8px 22px', borderRadius: 'var(--radius-md)',
                border: 'none',
                background: saving ? 'var(--border-default)' : 'var(--primary)',
                color: saving ? 'var(--text-secondary)' : '#fff',
                fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)',
                cursor: saving ? 'not-allowed' : 'pointer',
              }}
            >
              {saving ? 'Saving…' : isEdit ? 'Save Changes' : 'Create Event'}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}

// ─── DeleteConfirm ────────────────────────────────────────────────────────────

function DeleteConfirm({
  event,
  deleting,
  onConfirm,
  onCancel,
}: {
  event: NotificationEventV2;
  deleting: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}) {
  return (
    <div
      onClick={e => { if (e.target === e.currentTarget) onCancel(); }}
      style={{
        position: 'fixed', inset: 0, zIndex: 300,
        background: 'rgba(0,0,0,0.6)',
        display: 'flex', alignItems: 'center', justifyContent: 'center',
        padding: '0 16px',
      }}
    >
      <div style={{
        width: '100%', maxWidth: 420,
        background: 'var(--bg-primary)',
        borderRadius: 'var(--radius-xl)',
        border: '1px solid var(--border-default)',
        boxShadow: '0 20px 60px rgba(0,0,0,0.4)',
        padding: '28px',
      }}>
        <div style={{
          fontSize: 'var(--text-base)', fontWeight: 'var(--font-semibold)',
          color: 'var(--text-primary)', marginBottom: 8,
        }}>
          Delete Event
        </div>
        <div style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginBottom: 8 }}>
          Delete <strong>{event.name}</strong>?
        </div>
        <div style={{
          padding: '7px 12px', borderRadius: 'var(--radius-md)',
          background: 'var(--bg-tertiary)',
          fontSize: '0.8rem', fontFamily: 'var(--font-mono)',
          color: 'var(--text-secondary)', marginBottom: 16,
        }}>
          {event.event_key}
        </div>
        <div style={{
          fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginBottom: 22, lineHeight: 1.5,
        }}>
          This permanently removes the event and all its template mappings.
          In-flight triggers already in the delivery queue are not recalled.
          This action cannot be undone.
        </div>
        <div style={{ display: 'flex', gap: 10, justifyContent: 'flex-end' }}>
          <button
            onClick={onCancel}
            style={{
              padding: '8px 18px', borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)',
              background: 'transparent', color: 'var(--text-secondary)',
              fontSize: 'var(--text-sm)', cursor: 'pointer',
            }}
          >
            Cancel
          </button>
          <button
            onClick={onConfirm}
            disabled={deleting}
            style={{
              padding: '8px 18px', borderRadius: 'var(--radius-md)',
              border: 'none',
              background: deleting ? 'var(--border-default)' : 'var(--error)',
              color: deleting ? 'var(--text-secondary)' : '#fff',
              fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)',
              cursor: deleting ? 'not-allowed' : 'pointer',
            }}
          >
            {deleting ? 'Deleting…' : 'Delete Event'}
          </button>
        </div>
      </div>
    </div>
  );
}

// ─── NotificationEvents — main page ──────────────────────────────────────────

export default function NotificationEvents() {
  const { id: projectId } = useParams<{ id: string }>();

  const [events,       setEvents]       = useState<NotificationEventV2[]>([]);
  const [templates,    setTemplates]    = useState<NotificationTemplate[]>([]);
  const [total,        setTotal]        = useState(0);
  const [offset,       setOffset]       = useState(0);
  const [loading,      setLoading]      = useState(true);
  const [pageError,    setPageError]    = useState('');

  const [filterActive,   setFilterActive]   = useState<'' | 'true' | 'false'>('');
  const [filterCategory, setFilterCategory] = useState('');
  const [search,         setSearch]         = useState('');

  const [showBuilder,  setShowBuilder]  = useState(false);
  const [editEvent,    setEditEvent]    = useState<NotificationEventV2 | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<NotificationEventV2 | null>(null);
  const [deleting,     setDeleting]     = useState(false);

  const load = () => {
    if (!projectId) return;
    setLoading(true);
    setPageError('');
    Promise.all([
      listEventsV2(projectId, {
        is_active:  filterActive === '' ? undefined : filterActive === 'true',
        category:   filterCategory || undefined,
        limit:      LIMIT,
        offset,
      }),
      listTemplates(projectId, { limit: 200 }),
    ])
      .then(([eRes, tRes]) => {
        setEvents(eRes.data.data?.items ?? []);
        setTotal(eRes.data.data?.total ?? 0);
        setTemplates(tRes.data.data?.items ?? []);
      })
      .catch(() => setPageError('Failed to load events. Check your connection and try again.'))
      .finally(() => setLoading(false));
  };

  useEffect(load, [projectId, offset, filterActive, filterCategory]);

  const handleSaved = (saved: NotificationEventV2) => {
    if (editEvent) {
      setEvents(prev => prev.map(e => e.id === saved.id ? saved : e));
    } else {
      setEvents(prev => [saved, ...prev]);
      setTotal(t => t + 1);
    }
    setShowBuilder(false);
    setEditEvent(null);
  };

  const handleDelete = async () => {
    if (!projectId || !deleteTarget) return;
    setDeleting(true);
    try {
      await deleteEvent(projectId, deleteTarget.id);
      setEvents(prev => prev.filter(e => e.id !== deleteTarget.id));
      setTotal(t => t - 1);
      setDeleteTarget(null);
    } catch {
      // keep modal open; user can retry
    } finally {
      setDeleting(false);
    }
  };

  const openNew  = () => { setEditEvent(null);  setShowBuilder(true); };
  const openEdit = (ev: NotificationEventV2) => { setEditEvent(ev); setShowBuilder(true); };

  // Client-side search filter (key + name)
  const filteredEvents = search.trim()
    ? events.filter(e =>
        e.event_key.includes(search.toLowerCase()) ||
        e.name.toLowerCase().includes(search.toLowerCase()),
      )
    : events;

  const activeCount = events.filter(e => e.is_active).length;

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)' }}>

      {/* ── Page header ── */}
      <div style={{
        display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between',
        marginBottom: 24, gap: 16,
      }}>
        <div>
          <h1 style={{
            margin: 0,
            fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)',
            color: 'var(--text-primary)',
          }}>
            Events
          </h1>
          <p style={{ margin: '4px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
            Named triggers that map to one or more channel templates. Fire from your application with{' '}
            <code style={{
              fontFamily: 'var(--font-mono)', fontSize: '0.78em',
              padding: '1px 5px', background: 'var(--bg-tertiary)', borderRadius: 4,
            }}>
              POST /v1/notifications/trigger
            </code>
          </p>
        </div>
        <button
          onClick={openNew}
          style={{
            padding: '9px 18px', borderRadius: 'var(--radius-md)',
            border: 'none', background: 'var(--primary)', color: '#fff',
            fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)',
            cursor: 'pointer', whiteSpace: 'nowrap', flexShrink: 0,
          }}
        >
          + New Event
        </button>
      </div>

      {/* ── Stats strip ── */}
      <div style={{ display: 'flex', gap: 12, marginBottom: 24 }}>
        {[
          { label: 'Total Events',  value: total },
          { label: 'Active',        value: activeCount },
          { label: 'Templates',     value: templates.length },
          { label: 'Channels Used', value: [...new Set(events.flatMap(e => e.mapped_channels))].length },
        ].map(s => (
          <div key={s.label} style={{
            padding: '12px 18px',
            borderRadius: 'var(--radius-lg)',
            border: '1px solid var(--border-default)',
            background: 'var(--bg-secondary)',
            minWidth: 100,
          }}>
            <div style={{
              fontSize: '1.3rem', fontWeight: 'var(--font-semibold)',
              color: 'var(--text-primary)', lineHeight: 1,
            }}>
              {s.value}
            </div>
            <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginTop: 4 }}>
              {s.label}
            </div>
          </div>
        ))}
      </div>

      {/* ── Filter bar ── */}
      <div style={{
        display: 'flex', gap: 10, alignItems: 'center',
        marginBottom: 20, flexWrap: 'wrap',
      }}>
        <input
          value={search}
          onChange={e => setSearch(e.target.value)}
          placeholder="Search by key or name…"
          style={{
            flex: 1, minWidth: 200, padding: '7px 12px',
            borderRadius: 'var(--radius-md)',
            border: '1px solid var(--border-default)',
            background: 'var(--bg-secondary)', color: 'var(--text-primary)',
            fontSize: 'var(--text-sm)',
          }}
        />
        <select
          value={filterActive}
          onChange={e => { setFilterActive(e.target.value as '' | 'true' | 'false'); setOffset(0); }}
          style={{
            padding: '7px 12px', borderRadius: 'var(--radius-md)',
            border: '1px solid var(--border-default)',
            background: 'var(--bg-secondary)', color: 'var(--text-primary)',
            fontSize: 'var(--text-sm)',
          }}
        >
          <option value="">All Status</option>
          <option value="true">Active</option>
          <option value="false">Inactive</option>
        </select>
        <select
          value={filterCategory}
          onChange={e => { setFilterCategory(e.target.value); setOffset(0); }}
          style={{
            padding: '7px 12px', borderRadius: 'var(--radius-md)',
            border: '1px solid var(--border-default)',
            background: 'var(--bg-secondary)', color: 'var(--text-primary)',
            fontSize: 'var(--text-sm)',
          }}
        >
          <option value="">All Categories</option>
          {CATEGORIES.map(c => <option key={c} value={c}>{c}</option>)}
        </select>
      </div>

      {/* ── Error ── */}
      {pageError && (
        <div style={{
          padding: '10px 14px', marginBottom: 16,
          borderRadius: 'var(--radius-md)',
          background: 'rgba(239,68,68,0.08)', border: '1px solid var(--error)',
          fontSize: 'var(--text-sm)', color: 'var(--error)',
        }}>
          {pageError}
        </div>
      )}

      {/* ── Table ── */}
      <div style={{
        border: '1px solid var(--border-default)',
        borderRadius: 'var(--radius-lg)',
        overflow: 'hidden',
      }}>
        {/* Table header */}
        <div style={{
          display: 'grid',
          gridTemplateColumns: '1fr 180px 120px 180px 100px 90px 120px 110px',
          padding: '10px 18px',
          background: 'var(--bg-tertiary)',
          borderBottom: '1px solid var(--border-default)',
        }}>
          {['Name', 'Event Key', 'Category', 'Mapped Channels', 'Templates', 'Status', 'Updated At', ''].map(h => (
            <div key={h} style={{
              fontSize: '0.65rem', fontWeight: 'var(--font-semibold)',
              letterSpacing: '0.06em', textTransform: 'uppercase',
              color: 'var(--text-tertiary)',
            }}>
              {h}
            </div>
          ))}
        </div>

        {/* Table body */}
        {loading ? (
          <div style={{
            padding: '48px 24px', textAlign: 'center',
            color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)',
          }}>
            Loading events…
          </div>
        ) : filteredEvents.length === 0 ? (
          <div style={{ padding: '52px 24px', textAlign: 'center' }}>
            <div style={{ fontSize: '2.2rem', marginBottom: 10 }}>⚡</div>
            <div style={{
              fontSize: 'var(--text-base)', fontWeight: 'var(--font-medium)',
              color: 'var(--text-primary)', marginBottom: 6,
            }}>
              {search ? 'No events match your search' : 'No events yet'}
            </div>
            <div style={{
              fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', marginBottom: 22,
            }}>
              {search
                ? 'Try a different search term.'
                : 'Create an event to start mapping notification channels to templates.'}
            </div>
            {!search && (
              <button
                onClick={openNew}
                style={{
                  padding: '9px 22px', borderRadius: 'var(--radius-md)',
                  border: 'none', background: 'var(--primary)', color: '#fff',
                  fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', cursor: 'pointer',
                }}
              >
                + New Event
              </button>
            )}
          </div>
        ) : (
          filteredEvents.map((ev, idx) => (
            <div
              key={ev.id}
              style={{
                display: 'grid',
                gridTemplateColumns: '1fr 180px 120px 180px 100px 90px 120px 110px',
                padding: '13px 18px',
                borderBottom: idx < filteredEvents.length - 1
                  ? '1px solid var(--border-subtle)' : 'none',
                alignItems: 'center',
              }}
              onMouseEnter={e => (e.currentTarget.style.background = 'var(--bg-overlay)')}
              onMouseLeave={e => (e.currentTarget.style.background = 'transparent')}
            >
              {/* Name */}
              <div style={{
                fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)',
                color: 'var(--text-primary)', overflow: 'hidden',
                textOverflow: 'ellipsis', whiteSpace: 'nowrap', paddingRight: 8,
              }}>
                {ev.name}
              </div>

              {/* Event key */}
              <div style={{
                fontFamily: 'var(--font-mono)', fontSize: '0.8rem',
                color: 'var(--text-primary)',
                overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap',
              }}>
                {ev.event_key}
              </div>

              {/* Category */}
              <div style={{ fontSize: '0.75rem', color: 'var(--text-tertiary)' }}>
                {ev.category ? (
                  <span style={{
                    fontSize: '0.65rem', color: 'var(--text-tertiary)',
                    background: 'var(--bg-tertiary)', padding: '1px 6px',
                    borderRadius: 4, border: '1px solid var(--border-subtle)',
                  }}>
                    {ev.category}
                  </span>
                ) : '—'}
              </div>

              {/* Mapped channels — comes straight from the backend's
                  mapped_channels field, not derived client-side. */}
              <div style={{ display: 'flex', gap: 4, flexWrap: 'wrap' }}>
                {ev.mapped_channels.length === 0 ? (
                  <span style={{ fontSize: '0.72rem', color: 'var(--text-tertiary)' }}>
                    No mappings
                  </span>
                ) : (
                  ev.mapped_channels.map(channel => {
                    const mapping = ev.templates.find(t => t.channel === channel);
                    return (
                      <ChannelBadge
                        key={channel}
                        channel={channel}
                        dimmed={mapping?.is_template_active === false}
                      />
                    );
                  })
                )}
              </div>

              {/* Templates count */}
              <div style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
                {ev.templates.length}
              </div>

              {/* Status */}
              <div>
                <span style={{
                  display: 'inline-flex', alignItems: 'center', gap: 5,
                  fontSize: '0.73rem', fontWeight: 'var(--font-medium)',
                  color: ev.active ? 'var(--success)' : 'var(--text-tertiary)',
                }}>
                  <span style={{
                    width: 6, height: 6, borderRadius: '50%',
                    background: ev.active ? 'var(--success)' : 'var(--text-tertiary)',
                    flexShrink: 0,
                  }} />
                  {ev.active ? 'Active' : 'Inactive'}
                </span>
              </div>

              {/* Updated at */}
              <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
                {fmtDate(ev.updated_at)}
              </div>

              {/* Actions */}
              <div style={{ display: 'flex', gap: 6, justifyContent: 'flex-end' }}>
                <button
                  onClick={() => openEdit(ev)}
                  style={{
                    padding: '4px 12px', borderRadius: 'var(--radius-sm)',
                    border: '1px solid var(--border-default)',
                    background: 'transparent', color: 'var(--text-secondary)',
                    fontSize: 'var(--text-xs)', cursor: 'pointer',
                  }}
                >
                  Edit
                </button>
                <button
                  onClick={() => setDeleteTarget(ev)}
                  style={{
                    padding: '4px 12px', borderRadius: 'var(--radius-sm)',
                    border: '1px solid var(--error)',
                    background: 'transparent', color: 'var(--error)',
                    fontSize: 'var(--text-xs)', cursor: 'pointer',
                  }}
                >
                  Del
                </button>
              </div>
            </div>
          ))
        )}
      </div>

      {/* ── Pagination ── */}
      {total > LIMIT && (
        <div style={{
          display: 'flex', justifyContent: 'center', alignItems: 'center',
          gap: 10, marginTop: 22,
        }}>
          <button
            disabled={offset === 0}
            onClick={() => setOffset(o => Math.max(0, o - LIMIT))}
            style={{
              padding: '6px 14px', borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)',
              background: 'transparent',
              color: offset === 0 ? 'var(--text-tertiary)' : 'var(--text-secondary)',
              fontSize: 'var(--text-sm)',
              cursor: offset === 0 ? 'not-allowed' : 'pointer',
            }}
          >
            ← Prev
          </button>
          <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
            {offset + 1}–{Math.min(offset + LIMIT, total)} of {total}
          </span>
          <button
            disabled={offset + LIMIT >= total}
            onClick={() => setOffset(o => o + LIMIT)}
            style={{
              padding: '6px 14px', borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)',
              background: 'transparent',
              color: offset + LIMIT >= total ? 'var(--text-tertiary)' : 'var(--text-secondary)',
              fontSize: 'var(--text-sm)',
              cursor: offset + LIMIT >= total ? 'not-allowed' : 'pointer',
            }}
          >
            Next →
          </button>
        </div>
      )}

      {/* ── Modals ── */}
      {showBuilder && (
        <EventBuilder
          edit={editEvent}
          templates={templates}
          projectId={projectId!}
          onClose={() => { setShowBuilder(false); setEditEvent(null); }}
          onSaved={handleSaved}
        />
      )}
      {deleteTarget && (
        <DeleteConfirm
          event={deleteTarget}
          deleting={deleting}
          onConfirm={handleDelete}
          onCancel={() => setDeleteTarget(null)}
        />
      )}
    </div>
  );
}
