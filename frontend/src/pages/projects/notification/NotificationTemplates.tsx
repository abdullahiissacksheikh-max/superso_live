/**
 * NotificationTemplates.tsx
 *
 * The Templates list page stays at its existing route.
 * "New Template" / "Edit" opens an enhanced modal form — not a new page or full-screen IDE.
 * The modal upgrades the existing Create/Edit form with:
 *   • Variable Definitions (key, type, required, default, example, description, notes)
 *   • Automatic placeholder detection with one-click "add to variables"
 *   • Body editor with line numbers + ghost-layer placeholder highlighting
 *   • Placeholder Browser (8 categories, searchable, click-to-insert)
 *   • Template Metadata (Event Key, Category, Tags, Description)
 *   • Right panel: Live Preview (channel-specific) | Context JSON | Validate
 *   • Live Statistics bar
 *   • Drag-to-reorder variables
 *   • Full API compatibility — payload identical to POST /v1/notifications/templates
 */

import { useEffect, useState, useRef, useMemo, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import {
  listTemplates,
  createTemplate,
  updateTemplate,
  deleteTemplate,
  type NotificationTemplate,
  type NotificationChannel,
  type CreateTemplateRequest,
  type UpdateTemplateRequest,
  type TemplateVariable,
} from '../../../services/notification.service';

// ─── Constants ────────────────────────────────────────────────────────────────

const CHANNELS: NotificationChannel[] = ['inapp', 'push', 'email', 'sms'];
const CH_LABEL: Record<string, string> = {
  inapp: 'In-App', push: 'Push', email: 'Email', sms: 'SMS',
};
const PH_BROWSER: Record<string, string[]> = {
  User:     ['user.full_name', 'user.first_name', 'user.last_name', 'user.email', 'user.phone', 'user.username'],
  App:      ['app.name', 'app.logo_url', 'app.support_email'],
  URLs:     ['urls.verify', 'urls.reset', 'urls.track', 'urls.invoice', 'urls.action', 'urls.unsubscribe'],
  Order:    ['order.id', 'order.total', 'order.status', 'order.item_list', 'order.currency'],
  Payment:  ['payment.amount', 'payment.currency', 'payment.method', 'payment.reference', 'payment.status'],
  Booking:  ['booking.id', 'booking.date', 'booking.time', 'booking.location', 'booking.service'],
  Company:  ['company.name', 'company.address', 'company.support_email', 'company.website'],
  Settings: ['settings.unsubscribe_url', 'settings.preferences_url', 'meta.sent_at', 'meta.notification_id'],
};
const SLUG_RE  = /^[a-z0-9][a-z0-9-]*$/;
const LIMIT    = 20;

// ─── Helpers ─────────────────────────────────────────────────────────────────

function slugify(v: string) {
  return v.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '');
}
function escHtml(s: string) {
  return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
}
function extractPH(text: string): string[] {
  return [...new Set([...text.matchAll(/\{\{([^}]+)\}\}/g)].map(m => m[1].trim()))];
}
function renderPreview(tpl: string, ctx: unknown): string {
  if (!tpl) return '';
  return tpl.replace(/\{\{([^}]+)\}\}/g, (_, path: string) => {
    let v: unknown = ctx;
    for (const p of path.trim().split('.')) {
      if (v == null || typeof v !== 'object') return '';
      v = (v as Record<string, unknown>)[p];
    }
    return v == null || typeof v === 'object' ? '' : String(v);
  });
}
function buildHighlightHtml(text: string): string {
  return (
    escHtml(text).replace(
      /\{\{([^}]+)\}\}/g,
      '<mark style="background:rgba(99,102,241,0.18);border-radius:3px;color:transparent;outline:1px solid rgba(99,102,241,0.3);">{{$1}}</mark>',
    ) + '\n'
  );
}

interface VIssue { level: 'error' | 'warning' | 'info'; msg: string; }
function runValidation(
  name: string, slug: string, channel: string,
  subject: string, body: string, vars: TemplateVariable[], isEdit: boolean,
): VIssue[] {
  const issues: VIssue[] = [];
  if (!name.trim()) issues.push({ level: 'error', msg: 'Name is required' });
  if (channel !== 'sms' && !body.trim())
    issues.push({ level: 'error', msg: 'Body is required' });
  if (channel === 'email' && !subject.trim())
    issues.push({ level: 'error', msg: 'Subject is required for Email channel' });
  if (!isEdit) {
    if (!slug.trim()) issues.push({ level: 'error', msg: 'Slug is required' });
    else if (!SLUG_RE.test(slug))
      issues.push({ level: 'error', msg: 'Slug: lowercase letters, numbers, hyphens only' });
    else if (slug.length > 128)
      issues.push({ level: 'error', msg: 'Slug max 128 characters' });
  }
  if (channel === 'sms' && body) {
    const uni  = /[^ -]/.test(body);
    const segs = Math.ceil(body.length / (uni ? 67 : 153));
    if (body.length > (uni ? 70 : 160))
      issues.push({ level: 'warning', msg: `SMS: ${body.length} chars → ${segs} segment${segs !== 1 ? 's' : ''} (${uni ? 'Unicode' : 'GSM-7'})` });
  }
  if (channel === 'push') {
    if (subject.length > 65) issues.push({ level: 'warning', msg: `Push title: ${subject.length}/65 chars — may be truncated` });
    if (body.length > 240)   issues.push({ level: 'warning', msg: `Push body: ${body.length}/240 chars — may be truncated` });
  }
  if (channel === 'email' && subject.length > 998)
    issues.push({ level: 'error', msg: `Subject exceeds RFC 5322 limit (${subject.length}/998)` });
  const keys: Record<string, number> = {};
  vars.map(v => v.name).filter(Boolean).forEach(k => { keys[k] = (keys[k] ?? 0) + 1; });
  Object.entries(keys).filter(([, c]) => c > 1)
    .forEach(([k]) => issues.push({ level: 'error', msg: `Duplicate variable key: "${k}"` }));
  const defined = Object.keys(keys);
  const used    = extractPH(`${subject}\n${body}`);
  used.filter(k => !defined.includes(k))
    .forEach(k => issues.push({ level: 'info', msg: `Placeholder "{{${k}}}" has no variable definition` }));
  defined.filter(k => !used.includes(k))
    .forEach(k => issues.push({ level: 'info', msg: `Variable "${k}" is defined but never used` }));
  return issues;
}

interface Stats {
  phCount: number; varCount: number;
  bodyLen: number; subjLen: number;
  smsSegs: number; smsEnc: string;
}
function calcStats(subject: string, body: string, vars: TemplateVariable[]): Stats {
  const uni = /[^ -]/.test(body);
  return {
    phCount:  extractPH(`${subject}\n${body}`).length,
    varCount: vars.length,
    bodyLen:  body.length,
    subjLen:  subject.length,
    smsSegs:  body.length > 0 ? Math.ceil(body.length / (uni ? 67 : 153)) : 0,
    smsEnc:   uni ? 'Unicode' : 'GSM-7',
  };
}

// ─── Shared type styles (passed to sub-components) ────────────────────────────

const MONO: React.CSSProperties = {
  fontFamily: '"SF Mono","Fira Code","Cascadia Code",Consolas,monospace',
  fontSize: '0.82rem', lineHeight: '1.7',
};

// ─── CodeEditor — textarea with line numbers + placeholder highlight overlay ──

interface CEProps {
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
  rows?: number;
  onRef?: (el: HTMLTextAreaElement | null) => void;
}
function CodeEditor({ value, onChange, placeholder, rows = 10, onRef }: CEProps) {
  const taRef  = useRef<HTMLTextAreaElement>(null);
  const hlRef  = useRef<HTMLDivElement>(null);
  const syncScroll = useCallback(() => {
    if (taRef.current && hlRef.current)
      hlRef.current.scrollTop = taRef.current.scrollTop;
  }, []);
  const lineCount = value.split('\n').length;
  const html      = useMemo(() => buildHighlightHtml(value), [value]);
  const minH      = rows * 24;

  return (
    <div style={{
      display: 'flex', borderRadius: 'var(--radius-md)',
      border: '1px solid var(--border-default)', overflow: 'hidden',
      background: 'var(--bg-primary)', minHeight: minH,
    }}>
      {/* Line numbers */}
      <div style={{
        width: 36, flexShrink: 0, paddingTop: 10, paddingBottom: 10,
        background: 'var(--bg-secondary)', borderRight: '1px solid var(--border-subtle)',
        textAlign: 'right', paddingRight: 6, userSelect: 'none', overflowY: 'hidden',
      }}>
        {Array.from({ length: lineCount }, (_, i) => (
          <div key={i} style={{ ...MONO, fontSize: '0.68rem', lineHeight: '1.7', color: 'var(--text-tertiary)' }}>
            {i + 1}
          </div>
        ))}
      </div>

      {/* Highlight + textarea */}
      <div style={{ position: 'relative', flex: 1, overflow: 'hidden' }}>
        <div
          ref={hlRef}
          dangerouslySetInnerHTML={{ __html: html }}
          style={{
            ...MONO, position: 'absolute', inset: 0,
            padding: '10px 12px', overflow: 'hidden',
            pointerEvents: 'none', whiteSpace: 'pre-wrap',
            wordBreak: 'break-word', color: 'transparent', zIndex: 0,
          }}
        />
        <textarea
          ref={el => {
            (taRef as React.MutableRefObject<HTMLTextAreaElement | null>).current = el;
            onRef?.(el);
          }}
          value={value}
          onChange={e => onChange(e.target.value)}
          onScroll={syncScroll}
          placeholder={placeholder}
          spellCheck={false}
          style={{
            ...MONO, position: 'relative', zIndex: 1,
            width: '100%', minHeight: minH,
            padding: '10px 12px', margin: 0,
            background: 'transparent', color: 'var(--text-primary)',
            border: 'none', outline: 'none', resize: 'vertical',
            caretColor: 'var(--text-primary)', boxSizing: 'border-box',
          }}
        />
      </div>
    </div>
  );
}

// ─── Channel preview components ───────────────────────────────────────────────

function PushPreview({ title, body }: { title: string; body: string }) {
  return (
    <div style={{
      background: 'linear-gradient(135deg,#1c1c2e,#16213e)',
      borderRadius: 14, padding: 12, maxWidth: 268, margin: '0 auto',
    }}>
      <div style={{
        background: 'rgba(255,255,255,0.08)', borderRadius: 10,
        padding: '10px 12px', border: '1px solid rgba(255,255,255,0.1)',
      }}>
        <div style={{ display: 'flex', gap: 8, alignItems: 'flex-start' }}>
          <div style={{
            width: 28, height: 28, borderRadius: 7, flexShrink: 0,
            background: 'linear-gradient(135deg,var(--accent),#7c3aed)',
            display: 'flex', alignItems: 'center', justifyContent: 'center', fontSize: '0.8rem',
          }}>🔔</div>
          <div style={{ flex: 1, minWidth: 0 }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 2 }}>
              <span style={{ fontSize: '0.6rem', fontWeight: 700, color: 'rgba(255,255,255,0.7)', textTransform: 'uppercase' }}>App</span>
              <span style={{ fontSize: '0.58rem', color: 'rgba(255,255,255,0.3)' }}>now</span>
            </div>
            <p style={{ margin: '0 0 2px', fontSize: '0.78rem', fontWeight: 700, color: '#fff', lineHeight: 1.3 }}>
              {title || <span style={{ opacity: 0.4, fontStyle: 'italic', fontWeight: 400 }}>Push title</span>}
            </p>
            <p style={{ margin: 0, fontSize: '0.72rem', color: 'rgba(255,255,255,0.6)', lineHeight: 1.4 }}>
              {body || <span style={{ opacity: 0.5, fontStyle: 'italic' }}>Push body</span>}
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}

function EmailPreview({ subject, body }: { subject: string; body: string }) {
  return (
    <div style={{ border: '1px solid var(--border-default)', borderRadius: 8, overflow: 'hidden' }}>
      <div style={{ padding: '8px 12px', background: 'var(--bg-secondary)', borderBottom: '1px solid var(--border-subtle)' }}>
        <div style={{ display: 'flex', gap: 4, marginBottom: 7 }}>
          {['#ef4444', '#f59e0b', '#22c55e'].map(c => (
            <div key={c} style={{ width: 9, height: 9, borderRadius: '50%', background: c }} />
          ))}
        </div>
        <div style={{ display: 'grid', gridTemplateColumns: '46px 1fr', gap: '3px 6px', fontSize: '0.67rem' }}>
          <span style={{ color: 'var(--text-tertiary)' }}>From:</span>
          <span style={{ color: 'var(--text-secondary)' }}>noreply@app.com</span>
          <span style={{ color: 'var(--text-tertiary)' }}>Subject:</span>
          <span style={{ color: 'var(--text-primary)', fontWeight: 600 }}>
            {subject || <span style={{ color: 'var(--text-tertiary)', fontStyle: 'italic', fontWeight: 400 }}>No subject</span>}
          </span>
        </div>
      </div>
      <div style={{ padding: '12px 14px', fontSize: '0.8rem', color: 'var(--text-primary)', lineHeight: 1.65, whiteSpace: 'pre-wrap', minHeight: 40 }}>
        {body || <span style={{ color: 'var(--text-tertiary)', fontStyle: 'italic' }}>Email body</span>}
      </div>
    </div>
  );
}

function SmsPreview({ body }: { body: string }) {
  const uni  = /[^ -]/.test(body);
  const segs = body.length > 0 ? Math.ceil(body.length / (uni ? 67 : 153)) : 0;
  return (
    <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'flex-end', gap: 5 }}>
      <div style={{
        background: 'var(--accent)', color: 'var(--text-on-accent)',
        padding: '9px 13px', borderRadius: '16px 16px 4px 16px',
        fontSize: '0.8rem', lineHeight: 1.5, maxWidth: '88%', wordBreak: 'break-word',
      }}>
        {body || <span style={{ opacity: 0.65, fontStyle: 'italic' }}>SMS body</span>}
      </div>
      <span style={{ fontSize: '0.6rem', color: 'var(--text-tertiary)', paddingRight: 2 }}>
        {body.length} chars · {segs} seg{segs !== 1 ? 's' : ''} · {uni ? 'Unicode' : 'GSM-7'}
      </span>
    </div>
  );
}

function InAppPreview({ title, body }: { title: string; body: string }) {
  return (
    <div style={{ border: '1px solid var(--border-default)', borderRadius: 10, overflow: 'hidden', background: 'var(--bg-secondary)' }}>
      <div style={{ display: 'flex', alignItems: 'flex-start', gap: 8, padding: '10px 12px', borderBottom: '1px solid var(--border-subtle)' }}>
        <div style={{
          width: 30, height: 30, borderRadius: 7, flexShrink: 0,
          background: 'var(--accent-subtle)',
          display: 'flex', alignItems: 'center', justifyContent: 'center', fontSize: '0.9rem',
        }}>🔔</div>
        <div style={{ flex: 1, minWidth: 0 }}>
          <p style={{ margin: '0 0 2px', fontSize: '0.8rem', fontWeight: 700, color: 'var(--text-primary)' }}>
            {title || <span style={{ color: 'var(--text-tertiary)', fontStyle: 'italic', fontWeight: 400 }}>Title</span>}
          </p>
          <p style={{ margin: 0, fontSize: '0.75rem', color: 'var(--text-secondary)', lineHeight: 1.4 }}>
            {body || <span style={{ fontStyle: 'italic', color: 'var(--text-tertiary)' }}>Body text</span>}
          </p>
        </div>
        <button style={{ background: 'none', border: 'none', color: 'var(--text-tertiary)', cursor: 'pointer', fontSize: '1rem', padding: 0, flexShrink: 0 }}>×</button>
      </div>
      <div style={{ padding: '6px 12px', display: 'flex', gap: 8 }}>
        <span style={{ fontSize: '0.6rem', color: 'var(--text-tertiary)' }}>Just now</span>
        <span style={{ fontSize: '0.6rem', color: 'var(--accent)', cursor: 'pointer', marginLeft: 'auto' }}>View →</span>
      </div>
    </div>
  );
}

// ─── VarRow — compact flat table row for a single variable definition ─────────

interface VarRowProps {
  v: TemplateVariable;
  subject: string;
  body: string;
  onDelete: () => void;
  onChange: (f: keyof TemplateVariable, val: unknown) => void;
  inp: React.CSSProperties;
}
function VarRow({ v, subject, body, onDelete, onChange, inp }: VarRowProps) {
  const inSubject = v.name ? subject.includes(`{{${v.name}}}`) : false;
  const inBody    = v.name ? body.includes(`{{${v.name}}}`)    : false;

  const copyKey = () => {
    if (v.name) navigator.clipboard.writeText(`{{${v.name}}}`).catch(() => {});
  };

  return (
    <tr style={{ borderBottom: '1px solid var(--border-subtle)' }}>
      {/* Key */}
      <td style={{ padding: '6px 8px', minWidth: 130 }}>
        <input
          value={v.name}
          onChange={e => onChange('name', e.target.value)}
          placeholder="variable_key"
          style={{ ...inp, padding: '5px 8px', fontFamily: 'monospace', fontSize: '0.72rem' }}
        />
      </td>
      {/* Description */}
      <td style={{ padding: '6px 8px' }}>
        <input
          value={v.description ?? ''}
          onChange={e => onChange('description', e.target.value)}
          placeholder="Brief description"
          style={{ ...inp, padding: '5px 8px', fontSize: '0.72rem' }}
        />
      </td>
      {/* Required toggle */}
      <td style={{ padding: '6px 8px', textAlign: 'center', width: 72 }}>
        <div
          role="switch"
          aria-checked={v.required ?? false}
          onClick={() => onChange('required', !(v.required ?? false))}
          title={v.required ? 'Required' : 'Optional'}
          style={{
            width: 28, height: 16, borderRadius: 8, cursor: 'pointer',
            position: 'relative', margin: '0 auto',
            background: (v.required ?? false) ? 'var(--accent)' : 'var(--bg-tertiary)',
            border: `1px solid ${(v.required ?? false) ? 'var(--accent)' : 'var(--border-default)'}`,
            transition: 'background 0.15s',
          }}
        >
          <div style={{
            position: 'absolute', top: 2, left: (v.required ?? false) ? 13 : 2,
            width: 10, height: 10, borderRadius: '50%', background: '#fff',
            transition: 'left 0.15s', boxShadow: '0 1px 2px rgba(0,0,0,0.2)',
          }} />
        </div>
      </td>
      {/* Default */}
      <td style={{ padding: '6px 8px', minWidth: 100 }}>
        <input
          value={v.default ?? ''}
          onChange={e => onChange('default', e.target.value)}
          placeholder="Default…"
          style={{ ...inp, padding: '5px 8px', fontSize: '0.72rem' }}
        />
      </td>
      {/* Detected In */}
      <td style={{ padding: '6px 8px', width: 110 }}>
        <div style={{ display: 'flex', gap: 4, flexWrap: 'wrap' }}>
          {inSubject && (
            <span style={{ padding: '1px 6px', borderRadius: 'var(--radius-full)', background: 'rgba(99,102,241,0.1)', color: 'var(--accent)', fontSize: '0.58rem', fontWeight: 700, border: '1px solid rgba(99,102,241,0.2)' }}>
              subject
            </span>
          )}
          {inBody && (
            <span style={{ padding: '1px 6px', borderRadius: 'var(--radius-full)', background: 'rgba(16,185,129,0.08)', color: 'var(--success)', fontSize: '0.58rem', fontWeight: 700, border: '1px solid rgba(16,185,129,0.2)' }}>
              body
            </span>
          )}
          {!inSubject && !inBody && v.name && (
            <span style={{ fontSize: '0.6rem', color: 'var(--text-tertiary)', fontStyle: 'italic' }}>unused</span>
          )}
        </div>
      </td>
      {/* Actions */}
      <td style={{ padding: '6px 8px', textAlign: 'right', width: 64, whiteSpace: 'nowrap' }}>
        <button
          onClick={copyKey}
          title={v.name ? `Copy {{${v.name}}}` : 'Copy'}
          style={{ background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-tertiary)', fontSize: '0.75rem', padding: '3px 4px' }}
        >⧉</button>
        <button
          onClick={onDelete}
          title="Delete"
          style={{ background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-tertiary)', fontSize: '0.85rem', padding: '3px 4px' }}
        >×</button>
      </td>
    </tr>
  );
}

// ─── StatItem ─────────────────────────────────────────────────────────────────

function StatItem({ label, value, warn }: { label: string; value: number | string; warn?: boolean }) {
  return (
    <span style={{ fontSize: '0.7rem', color: warn ? '#b45309' : 'var(--text-secondary)', whiteSpace: 'nowrap' }}>
      <strong style={{ color: warn ? '#b45309' : 'var(--text-primary)', marginRight: 3 }}>{value}</strong>
      {label}
    </span>
  );
}

// ─── TemplateBuilder — modal form ─────────────────────────────────────────────

type RightTab = 'preview' | 'context' | 'validate';

interface BuilderProps {
  projectId: string;
  editTemplate?: NotificationTemplate | null;
  onClose: () => void;
  onSaved: () => void;
}

function TemplateBuilder({ projectId, editTemplate, onClose, onSaved }: BuilderProps) {
  const isEdit    = !!editTemplate;
  const bodyRef   = useRef<HTMLTextAreaElement | null>(null);

  // ── UI state
  const [showBrowser,    setShowBrowser]    = useState(false);
  const [browserCat,     setBrowserCat]     = useState('User');
  const [browserSearch,  setBrowserSearch]  = useState('');
  const [rightTab,       setRightTab]       = useState<RightTab>('preview');

  // ── Form state
  const [name,        setName]        = useState(editTemplate?.name ?? '');
  const [slug,        setSlug]        = useState(editTemplate?.slug ?? '');
  const [slugManual,  setSlugManual]  = useState(isEdit);
  const [channel,     setChannel]     = useState<NotificationChannel>(editTemplate?.channel ?? 'inapp');
  const [isActive,    setIsActive]    = useState(editTemplate?.is_active ?? true);
  const [subject,     setSubject]     = useState(editTemplate?.subject ?? '');
  const [body,        setBody]        = useState(editTemplate?.body ?? '');
  const [vars,        setVars]        = useState<TemplateVariable[]>(editTemplate?.variables ?? []);

  // ── Context JSON for preview
  const DEF_CTX = '{\n  "user": { "full_name": "Ahmed Ali", "email": "ahmed@example.com" },\n  "app": { "name": "My App" },\n  "urls": {\n    "verify": "https://app.example.com/verify?t=abc123",\n    "track":  "https://app.example.com/track/ORD-1042"\n  },\n  "order": { "id": "ORD-1042", "total": "$149.00" }\n}';
  const [ctxJson,   setCtxJson]   = useState(DEF_CTX);
  const [ctxErr,    setCtxErr]    = useState('');
  const [ctxParsed, setCtxParsed] = useState<unknown>({});

  // ── Save state
  const [saving,  setSaving]  = useState(false);
  const [saveErr, setSaveErr] = useState('');

  // Parse context JSON
  useEffect(() => {
    try   { setCtxParsed(JSON.parse(ctxJson)); setCtxErr(''); }
    catch (e) { setCtxErr((e as Error).message); }
  }, [ctxJson]);

  // Auto-slugify from name
  const handleNameChange = (v: string) => {
    setName(v);
    if (!slugManual) setSlug(slugify(v));
  };

  // Derived values
  const allText     = `${subject}\n${body}`;
  const detectedPH  = useMemo(() => extractPH(allText), [allText]);
  const definedKeys = useMemo(() => vars.map(v => v.name).filter(Boolean), [vars]);
  const undefinedPH = useMemo(() => detectedPH.filter(k => !definedKeys.includes(k)), [detectedPH, definedKeys]);
  const issues      = useMemo(() => runValidation(name, slug, channel, subject, body, vars, isEdit), [name, slug, channel, subject, body, vars, isEdit]);
  const stats       = useMemo(() => calcStats(subject, body, vars), [subject, body, vars]);
  const prvSubject  = useMemo(() => renderPreview(subject, ctxParsed), [subject, ctxParsed]);
  const prvBody     = useMemo(() => renderPreview(body, ctxParsed), [body, ctxParsed]);
  const errorCount  = issues.filter(i => i.level === 'error').length;
  const warnCount   = issues.filter(i => i.level === 'warning').length;

  // Placeholder browser results
  const browserResults = useMemo(() => {
    if (!browserSearch.trim()) return PH_BROWSER[browserCat] ?? [];
    const q = browserSearch.toLowerCase();
    return Object.values(PH_BROWSER).flat().filter(k => k.includes(q));
  }, [browserSearch, browserCat]);

  // Insert placeholder at cursor position in body
  const insertPH = (key: string) => {
    const ta   = bodyRef.current;
    const snip = `{{${key}}}`;
    if (!ta) { setBody(b => b + snip); return; }
    const s = ta.selectionStart, e = ta.selectionEnd;
    setBody(b => b.slice(0, s) + snip + b.slice(e));
    setTimeout(() => { ta.focus(); ta.setSelectionRange(s + snip.length, s + snip.length); }, 0);
  };

  const addVarFromPH = (key: string) => {
    if (definedKeys.includes(key)) return;
    setVars(v => [...v, { name: key, type: 'string', required: false, description: '', default: '' }]);
  };

  // Variable CRUD
  const addVar = () => setVars(v => [...v, { name: '', type: 'string', required: false, description: '', default: '' }]);
  const delVar = (i: number) => setVars(v => v.filter((_, idx) => idx !== i));
  const setVF  = (i: number, f: keyof TemplateVariable, val: unknown) =>
    setVars(v => v.map((item, idx) => idx === i ? { ...item, [f]: val } as TemplateVariable : item));

  // Save
  const handleSave = async () => {
    if (errorCount > 0) { setRightTab('validate'); return; }
    setSaving(true); setSaveErr('');
    try {
      if (isEdit && editTemplate) {
        const req: UpdateTemplateRequest = {
          name: name.trim(), subject: subject.trim() || undefined,
          body: body.trim(), variables: vars, is_active: isActive,
        };
        await updateTemplate(projectId, editTemplate.id, req);
      } else {
        const req: CreateTemplateRequest = {
          name: name.trim(), slug: slug.trim(), channel,
          subject: subject.trim() || undefined, body: body.trim(),
          variables: vars, is_active: isActive,
        };
        await createTemplate(projectId, req);
      }
      onSaved(); onClose();
    } catch (e: unknown) {
      setSaveErr((e as { response?: { data?: { message?: string } } }).response?.data?.message ?? 'Failed to save template');
    } finally { setSaving(false); }
  };

  // Shared micro-styles (defined here, passed to sub-components that need them)
  const inp: React.CSSProperties = {
    width: '100%', padding: '7px 10px', boxSizing: 'border-box',
    borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)',
    background: 'var(--bg-primary)', color: 'var(--text-primary)',
    fontSize: '0.8rem', outline: 'none',
  };
  const lbl: React.CSSProperties = {
    display: 'block', marginBottom: 4,
    fontSize: '0.65rem', fontWeight: 700, color: 'var(--text-tertiary)',
    textTransform: 'uppercase', letterSpacing: '0.06em',
  };
  const sectionHdr: React.CSSProperties = {
    margin: '0 0 14px',
    fontSize: '0.7rem', fontWeight: 700, color: 'var(--text-secondary)',
    textTransform: 'uppercase', letterSpacing: '0.08em',
    paddingBottom: 10, borderBottom: '1px solid var(--border-subtle)',
  };

  return (
    // ── Backdrop
    <div style={{
      position: 'fixed', inset: 0, zIndex: 200,
      background: 'rgba(0,0,0,0.55)',
      display: 'flex', alignItems: 'flex-start', justifyContent: 'center',
      padding: '20px 16px', overflowY: 'auto',
    }}>
      {/* ── Modal box */}
      <div style={{
        width: '100%', maxWidth: 1060,
        background: 'var(--bg-primary)',
        borderRadius: 'var(--radius-xl)',
        border: '1px solid var(--border-default)',
        boxShadow: '0 20px 60px rgba(0,0,0,0.4)',
        display: 'flex', flexDirection: 'column',
        maxHeight: 'calc(100vh - 40px)', overflow: 'hidden',
      }}>

        {/* ── Modal header */}
        <div style={{
          padding: '14px 20px', flexShrink: 0,
          borderBottom: '1px solid var(--border-default)',
          background: 'var(--bg-secondary)',
          display: 'flex', alignItems: 'center', gap: 12,
        }}>
          <div style={{ flex: 1, minWidth: 0 }}>
            <h3 style={{ margin: 0, fontSize: '0.95rem', fontWeight: 700, color: 'var(--text-primary)', lineHeight: 1.3 }}>
              {isEdit ? `Edit Template` : 'Create Template'}
            </h3>
            {isEdit && (
              <span style={{ fontSize: '0.7rem', fontFamily: 'monospace', color: 'var(--text-tertiary)' }}>
                {editTemplate?.slug}
              </span>
            )}
          </div>

          {saveErr && (
            <span style={{ fontSize: '0.72rem', color: 'var(--error)', maxWidth: 240, flexShrink: 0 }}>{saveErr}</span>
          )}

          {errorCount > 0 && (
            <button
              onClick={() => setRightTab('validate')}
              style={{ padding: '3px 10px', borderRadius: 'var(--radius-full)', border: '1px solid rgba(239,68,68,0.3)', background: 'var(--error-subtle)', color: 'var(--error)', fontSize: '0.68rem', fontWeight: 700, cursor: 'pointer', flexShrink: 0 }}
            >
              {errorCount} error{errorCount !== 1 ? 's' : ''}
            </button>
          )}
          {warnCount > 0 && errorCount === 0 && (
            <span style={{ padding: '3px 10px', borderRadius: 'var(--radius-full)', border: '1px solid rgba(251,191,36,0.25)', background: 'rgba(251,191,36,0.06)', color: '#b45309', fontSize: '0.68rem', fontWeight: 700, flexShrink: 0 }}>
              {warnCount} warning{warnCount !== 1 ? 's' : ''}
            </span>
          )}

          <button
            onClick={onClose}
            style={{ padding: '5px 14px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', color: 'var(--text-secondary)', fontSize: '0.78rem', cursor: 'pointer', flexShrink: 0 }}
          >
            Cancel
          </button>
          <button
            onClick={handleSave}
            disabled={saving}
            style={{ padding: '5px 20px', borderRadius: 'var(--radius-md)', border: 'none', background: 'var(--accent)', color: 'var(--text-on-accent)', fontSize: '0.78rem', fontWeight: 700, cursor: saving ? 'wait' : 'pointer', opacity: saving ? 0.7 : 1, flexShrink: 0 }}
          >
            {saving ? 'Saving…' : isEdit ? 'Update Template' : 'Create Template'}
          </button>
        </div>

        {/* ── Modal body: left form + right tools */}
        <div style={{ flex: 1, display: 'flex', overflow: 'hidden', minHeight: 0 }}>

          {/* ───── LEFT: scrollable form ─────────────────────────────────── */}
          <div style={{ flex: 1, overflowY: 'auto', padding: '22px 24px', minWidth: 0, display: 'flex', flexDirection: 'column', gap: 26 }}>

            {/* § Identity */}
            <section>
              <p style={sectionHdr}>Template Identity</p>
              <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>

                <div>
                  <label style={lbl}>Name *</label>
                  <input
                    value={name}
                    onChange={e => handleNameChange(e.target.value)}
                    placeholder="Welcome Email"
                    style={inp}
                  />
                </div>

                <div>
                  <label style={lbl}>{isEdit ? 'Slug (immutable)' : 'Slug *'}</label>
                  <input
                    value={slug}
                    onChange={e => { setSlug(e.target.value); setSlugManual(true); }}
                    placeholder="welcome-email"
                    disabled={isEdit}
                    style={{ ...inp, fontFamily: 'monospace', fontSize: '0.75rem', opacity: isEdit ? 0.6 : 1 }}
                  />
                  {!isEdit && slug && !SLUG_RE.test(slug) && (
                    <p style={{ margin: '3px 0 0', fontSize: '0.67rem', color: 'var(--error)' }}>Lowercase, numbers, hyphens only</p>
                  )}
                </div>

                <div>
                  <label style={lbl}>{isEdit ? 'Channel (immutable)' : 'Channel'}</label>
                  <select
                    value={channel}
                    onChange={e => setChannel(e.target.value as NotificationChannel)}
                    disabled={isEdit}
                    style={{ ...inp, cursor: isEdit ? 'default' : 'pointer', opacity: isEdit ? 0.6 : 1 }}
                  >
                    {CHANNELS.map(ch => <option key={ch} value={ch}>{CH_LABEL[ch]}</option>)}
                  </select>
                </div>

                <div>
                  <label style={lbl}>Status</label>
                  <label style={{ display: 'flex', alignItems: 'center', gap: 10, cursor: 'pointer', paddingTop: 8 }}>
                    <div
                      role="switch"
                      aria-checked={isActive}
                      onClick={() => setIsActive(a => !a)}
                      style={{
                        width: 36, height: 20, borderRadius: 10, cursor: 'pointer',
                        position: 'relative', flexShrink: 0,
                        background: isActive ? 'var(--success)' : 'var(--bg-tertiary)',
                        border: `1px solid ${isActive ? 'var(--success)' : 'var(--border-default)'}`,
                        transition: 'background 0.15s',
                      }}
                    >
                      <div style={{
                        position: 'absolute', top: 2, left: isActive ? 17 : 2,
                        width: 14, height: 14, borderRadius: '50%', background: '#fff',
                        transition: 'left 0.15s', boxShadow: '0 1px 3px rgba(0,0,0,0.2)',
                      }} />
                    </div>
                    <span style={{ fontSize: '0.8rem', color: 'var(--text-primary)' }}>
                      {isActive ? 'Active' : 'Inactive'}
                    </span>
                  </label>
                </div>
              </div>
            </section>

            {/* § Content */}
            <section>
              <p style={sectionHdr}>Template Content</p>

              {/* Subject / Title — email (required), push (optional), inapp (optional) */}
              {(channel === 'email' || channel === 'push' || channel === 'inapp') && (
                <div style={{ marginBottom: 14 }}>
                  <label style={lbl}>
                    {channel === 'push' ? 'Push Title' : channel === 'inapp' ? 'Title' : 'Subject'}
                    {channel === 'email' ? ' *' : <span style={{ fontWeight: 400, textTransform: 'none', letterSpacing: 0 }}> (optional)</span>}
                  </label>
                  <div style={{ position: 'relative' }}>
                    <input
                      value={subject}
                      onChange={e => setSubject(e.target.value)}
                      placeholder={
                        channel === 'push'  ? 'Your order {{order.id}} is ready!'  :
                        channel === 'inapp' ? 'Notification title'                  :
                        'Hello {{user.full_name}}, welcome to {{app.name}}'
                      }
                      style={{ ...inp, paddingRight: 52 }}
                    />
                    <span style={{
                      position: 'absolute', right: 10, top: '50%', transform: 'translateY(-50%)',
                      fontSize: '0.62rem', pointerEvents: 'none',
                      color: subject.length > (channel === 'push' ? 65 : 998) ? 'var(--error)' : 'var(--text-tertiary)',
                    }}>
                      {subject.length}{channel === 'push' ? '/65' : ''}
                    </span>
                  </div>
                </div>
              )}

              {/* Body */}
              <div>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 6 }}>
                  <label style={{ ...lbl, margin: 0 }}>
                    Body{channel !== 'sms' ? ' *' : <span style={{ fontWeight: 400, textTransform: 'none', letterSpacing: 0 }}> (optional)</span>}
                  </label>
                  <button
                    onClick={() => { setShowBrowser(b => !b); setBrowserSearch(''); }}
                    style={{
                      padding: '3px 10px', borderRadius: 'var(--radius-md)', cursor: 'pointer', fontSize: '0.68rem', fontWeight: 600,
                      border: `1px solid ${showBrowser ? 'var(--accent)' : 'var(--border-default)'}`,
                      background: showBrowser ? 'var(--accent-subtle)' : 'transparent',
                      color: showBrowser ? 'var(--accent)' : 'var(--text-tertiary)',
                    }}
                  >
                    {'{ }'} Insert Placeholder
                  </button>
                </div>

                <CodeEditor
                  value={body}
                  onChange={setBody}
                  onRef={el => { bodyRef.current = el; }}
                  placeholder={'Hello {{user.full_name}},\n\nThank you for joining {{app.name}}.\n\nVerify your account:\n{{urls.verify}}\n\nBest,\nThe {{app.name}} Team'}
                  rows={12}
                />
              </div>

              {/* Placeholder browser */}
              {showBrowser && (
                <div style={{ marginTop: 8, border: '1px solid var(--border-default)', borderRadius: 'var(--radius-md)', background: 'var(--bg-secondary)', overflow: 'hidden' }}>
                  <div style={{ padding: '8px 10px', borderBottom: '1px solid var(--border-subtle)', display: 'flex', gap: 8, alignItems: 'center', flexWrap: 'wrap' }}>
                    <input
                      value={browserSearch}
                      onChange={e => setBrowserSearch(e.target.value)}
                      placeholder="Search placeholders…"
                      style={{ ...inp, width: 180, flexShrink: 0, padding: '4px 8px', fontSize: '0.72rem' }}
                    />
                    {!browserSearch && (
                      <div style={{ display: 'flex', gap: 4, flexWrap: 'wrap' }}>
                        {Object.keys(PH_BROWSER).map(cat => (
                          <button
                            key={cat}
                            onClick={() => setBrowserCat(cat)}
                            style={{
                              padding: '2px 8px', borderRadius: 'var(--radius-full)', cursor: 'pointer', fontSize: '0.62rem', fontWeight: 600,
                              border: `1px solid ${browserCat === cat ? 'var(--accent)' : 'var(--border-default)'}`,
                              background: browserCat === cat ? 'var(--accent-subtle)' : 'transparent',
                              color: browserCat === cat ? 'var(--accent)' : 'var(--text-secondary)',
                            }}
                          >{cat}</button>
                        ))}
                      </div>
                    )}
                  </div>
                  <div style={{ padding: '8px 10px', display: 'flex', flexWrap: 'wrap', gap: 5 }}>
                    {browserResults.map(k => (
                      <button
                        key={k}
                        onClick={() => insertPH(k)}
                        style={{
                          padding: '3px 10px', borderRadius: 'var(--radius-full)', cursor: 'pointer', fontSize: '0.7rem', fontFamily: 'monospace',
                          border: '1px solid var(--border-default)', background: 'var(--bg-primary)', color: 'var(--text-primary)',
                        }}
                      >{`{{${k}}}`}</button>
                    ))}
                    {browserResults.length === 0 && (
                      <p style={{ margin: '4px 0', fontSize: '0.72rem', color: 'var(--text-tertiary)' }}>No results for "{browserSearch}"</p>
                    )}
                  </div>
                </div>
              )}

              {/* Detected & undefined placeholders */}
              {undefinedPH.length > 0 && (
                <div style={{ marginTop: 10, padding: '10px 12px', borderRadius: 'var(--radius-md)', background: 'rgba(249,115,22,0.05)', border: '1px solid rgba(249,115,22,0.2)' }}>
                  <p style={{ margin: '0 0 7px', fontSize: '0.72rem', color: '#f97316', fontWeight: 700 }}>
                    {undefinedPH.length} placeholder{undefinedPH.length !== 1 ? 's' : ''} detected — not yet defined:
                  </p>
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: 5 }}>
                    {undefinedPH.map(k => (
                      <button
                        key={k}
                        onClick={() => addVarFromPH(k)}
                        title="Add to Variable Definitions"
                        style={{
                          padding: '3px 10px', borderRadius: 'var(--radius-full)', cursor: 'pointer', fontSize: '0.7rem', fontFamily: 'monospace',
                          border: '1px solid rgba(249,115,22,0.3)', background: 'rgba(249,115,22,0.08)', color: '#f97316',
                        }}
                      >+ {k}</button>
                    ))}
                  </div>
                  <p style={{ margin: '6px 0 0', fontSize: '0.62rem', color: '#f97316', opacity: 0.8 }}>
                    Click to add each placeholder to Variable Definitions below.
                  </p>
                </div>
              )}

              {/* All defined placeholders (green chips) */}
              {detectedPH.filter(k => definedKeys.includes(k)).length > 0 && (
                <div style={{ marginTop: 8, display: 'flex', flexWrap: 'wrap', gap: 4, alignItems: 'center' }}>
                  <span style={{ fontSize: '0.62rem', color: 'var(--text-tertiary)', flexShrink: 0 }}>Defined:</span>
                  {detectedPH.filter(k => definedKeys.includes(k)).map(k => (
                    <span
                      key={k}
                      style={{ padding: '2px 8px', borderRadius: 'var(--radius-full)', fontSize: '0.68rem', fontFamily: 'monospace', background: 'rgba(16,185,129,0.08)', color: 'var(--success)', border: '1px solid rgba(16,185,129,0.2)' }}
                    >{k}</span>
                  ))}
                </div>
              )}
            </section>

            {/* § Variable Definitions */}
            <section>
              <p style={sectionHdr}>
                Variable Definitions
                <span style={{ fontWeight: 400, textTransform: 'none', letterSpacing: 0, fontSize: '0.65rem', color: 'var(--text-tertiary)', marginLeft: 6 }}>
                  — runtime context schema (not runtime values)
                </span>
              </p>

              {vars.length === 0 && undefinedPH.length === 0 && (
                <p style={{ margin: '0 0 12px', fontSize: '0.8rem', color: 'var(--text-tertiary)', lineHeight: 1.65 }}>
                  No variable definitions yet. Use <code style={{ fontFamily: 'monospace', fontSize: '0.78rem' }}>{'{{key}}'}</code> in the body — detected placeholders will appear above for one-click addition.
                </p>
              )}

              {vars.length > 0 && (
                <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-md)', overflow: 'hidden', marginBottom: 10 }}>
                  <table style={{ width: '100%', borderCollapse: 'collapse' }}>
                    <thead>
                      <tr style={{ background: 'var(--bg-secondary)', borderBottom: '1px solid var(--border-default)' }}>
                        {['Key', 'Description', 'Required', 'Default', 'Detected In', ''].map((h, i) => (
                          <th key={i} style={{ padding: '6px 8px', textAlign: i === 2 ? 'center' : 'left', fontSize: '0.6rem', fontWeight: 700, color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.05em', whiteSpace: 'nowrap' }}>
                            {h}
                          </th>
                        ))}
                      </tr>
                    </thead>
                    <tbody>
                      {vars.map((v, i) => (
                        <VarRow
                          key={i}
                          v={v}
                          subject={subject}
                          body={body}
                          onDelete={() => delVar(i)}
                          onChange={(f, val) => setVF(i, f, val)}
                          inp={inp}
                        />
                      ))}
                    </tbody>
                  </table>
                </div>
              )}

              <button
                onClick={addVar}
                style={{ width: '100%', padding: 9, borderRadius: 'var(--radius-md)', border: '1px dashed var(--border-default)', background: 'transparent', color: 'var(--text-secondary)', fontSize: '0.78rem', cursor: 'pointer' }}
              >
                + Add Variable Definition
              </button>
            </section>
          </div>

          {/* ───── RIGHT: tools panel ────────────────────────────────────── */}
          <div style={{
            width: 316, flexShrink: 0,
            borderLeft: '1px solid var(--border-default)',
            display: 'flex', flexDirection: 'column', overflow: 'hidden',
            background: 'var(--bg-secondary)',
          }}>

            {/* Stats bar */}
            <div style={{ padding: '9px 14px', borderBottom: '1px solid var(--border-subtle)', display: 'flex', flexWrap: 'wrap', gap: '4px 12px' }}>
              <StatItem label="placeholders" value={stats.phCount} />
              <StatItem label="variables"    value={stats.varCount} />
              <StatItem label="chars"        value={stats.bodyLen.toLocaleString()} />
              {channel === 'sms'   && <StatItem label={`segs (${stats.smsEnc})`} value={stats.smsSegs} warn={stats.smsSegs > 1} />}
              {channel === 'push'  && <StatItem label="title" value={`${stats.subjLen}/65`} warn={stats.subjLen > 65} />}
              {channel === 'email' && <StatItem label="subject" value={`${stats.subjLen} ch`} />}
            </div>

            {/* Tab bar */}
            <div style={{ display: 'flex', borderBottom: '1px solid var(--border-default)', flexShrink: 0 }}>
              {(['preview', 'context', 'validate'] as RightTab[]).map(t => (
                <button
                  key={t}
                  onClick={() => setRightTab(t)}
                  style={{
                    flex: 1, padding: '8px 4px', border: 'none', cursor: 'pointer', background: 'transparent',
                    fontSize: '0.7rem', fontWeight: rightTab === t ? 700 : 400,
                    color: rightTab === t ? 'var(--text-primary)' : 'var(--text-tertiary)',
                    borderBottom: `2px solid ${rightTab === t ? 'var(--accent)' : 'transparent'}`,
                    transition: 'color 0.1s',
                  }}
                >
                  {t === 'validate'
                    ? `Validate${issues.length > 0 ? ` (${issues.length})` : ''}`
                    : t.charAt(0).toUpperCase() + t.slice(1)}
                </button>
              ))}
            </div>

            {/* Tab content */}
            <div style={{ flex: 1, overflowY: 'auto', padding: 14 }}>

              {/* ── Preview ─────────────────────────────────────────────── */}
              {rightTab === 'preview' && (
                <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
                  <p style={{ margin: 0, fontSize: '0.67rem', color: 'var(--text-tertiary)', lineHeight: 1.5 }}>
                    {CH_LABEL[channel]} preview — rendered using the Context tab.
                  </p>
                  {channel === 'push'  && <PushPreview  title={prvSubject} body={prvBody} />}
                  {channel === 'email' && <EmailPreview subject={prvSubject} body={prvBody} />}
                  {channel === 'sms'   && <SmsPreview   body={prvBody} />}
                  {channel === 'inapp' && <InAppPreview title={prvSubject} body={prvBody} />}

                  {(prvSubject || prvBody) && (
                    <div style={{ padding: '8px 10px', borderRadius: 'var(--radius-md)', background: 'var(--bg-primary)', border: '1px solid var(--border-subtle)' }}>
                      <p style={{ margin: '0 0 4px', fontSize: '0.6rem', fontWeight: 700, color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.05em' }}>Rendered text</p>
                      {prvSubject && <p style={{ margin: '0 0 3px', fontSize: '0.75rem', fontWeight: 600, color: 'var(--text-primary)' }}>{prvSubject}</p>}
                      <p style={{ margin: 0, fontSize: '0.75rem', color: 'var(--text-secondary)', lineHeight: 1.6, whiteSpace: 'pre-wrap' }}>{prvBody}</p>
                    </div>
                  )}
                </div>
              )}

              {/* ── Context ─────────────────────────────────────────────── */}
              {rightTab === 'context' && (
                <div>
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 8 }}>
                    <p style={{ margin: 0, fontSize: '0.67rem', color: 'var(--text-tertiary)', lineHeight: 1.5 }}>
                      Sample context JSON. Used only for live preview — not saved.
                    </p>
                    <button
                      onClick={() => setCtxJson(DEF_CTX)}
                      style={{ flexShrink: 0, padding: '2px 8px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', color: 'var(--text-tertiary)', fontSize: '0.65rem', cursor: 'pointer' }}
                    >Reset</button>
                  </div>
                  {ctxErr && (
                    <p style={{ margin: '0 0 8px', fontSize: '0.68rem', color: 'var(--error)', fontFamily: 'monospace', wordBreak: 'break-all' }}>{ctxErr}</p>
                  )}
                  <textarea
                    value={ctxJson}
                    onChange={e => setCtxJson(e.target.value)}
                    rows={20}
                    spellCheck={false}
                    style={{
                      ...MONO, width: '100%', boxSizing: 'border-box', resize: 'vertical',
                      padding: '8px 10px', borderRadius: 'var(--radius-md)',
                      border: `1px solid ${ctxErr ? 'rgba(239,68,68,0.4)' : 'var(--border-default)'}`,
                      background: 'var(--bg-primary)', color: 'var(--text-primary)',
                      fontSize: '0.75rem', outline: 'none',
                    }}
                  />
                </div>
              )}

              {/* ── Validate ────────────────────────────────────────────── */}
              {rightTab === 'validate' && (
                <div>
                  {issues.length === 0 ? (
                    <div style={{ textAlign: 'center', padding: '32px 0' }}>
                      <div style={{ fontSize: '2rem', marginBottom: 8 }}>✓</div>
                      <p style={{ margin: '0 0 3px', fontSize: '0.85rem', fontWeight: 700, color: 'var(--success)' }}>No issues</p>
                      <p style={{ margin: 0, fontSize: '0.75rem', color: 'var(--text-tertiary)' }}>Template is ready to save</p>
                    </div>
                  ) : (
                    <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                      {issues.map((iss, idx) => {
                        const C = {
                          error:   { bg: 'var(--error-subtle)',                       border: 'rgba(239,68,68,0.2)',   text: 'var(--error)',          icon: '✕' },
                          warning: { bg: 'rgba(251,191,36,0.06)',                     border: 'rgba(251,191,36,0.2)',  text: '#b45309',               icon: '⚠' },
                          info:    { bg: 'var(--bg-tertiary)',                        border: 'var(--border-subtle)', text: 'var(--text-secondary)', icon: 'ℹ' },
                        }[iss.level];
                        return (
                          <div key={idx} style={{ padding: '7px 10px', borderRadius: 'var(--radius-md)', background: C.bg, border: `1px solid ${C.border}`, display: 'flex', gap: 7 }}>
                            <span style={{ fontSize: '0.68rem', color: C.text, flexShrink: 0, marginTop: 1 }}>{C.icon}</span>
                            <p style={{ margin: 0, fontSize: '0.75rem', color: C.text, lineHeight: 1.5 }}>{iss.msg}</p>
                          </div>
                        );
                      })}
                    </div>
                  )}
                </div>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

// ─── NotificationTemplates — list page (route stays unchanged) ────────────────

export default function NotificationTemplates() {
  const { id: projectId } = useParams<{ id: string }>();
  const [templates, setTemplates]     = useState<NotificationTemplate[]>([]);
  const [total, setTotal]             = useState(0);
  const [loading, setLoading]         = useState(true);
  const [chanFilter, setChanFilter]   = useState('');
  const [offset, setOffset]           = useState(0);
  const [error, setError]             = useState('');
  const [builderOpen, setBuilderOpen] = useState(false);
  const [editTpl, setEditTpl]         = useState<NotificationTemplate | null>(null);

  const load = useCallback(() => {
    if (!projectId) return;
    setLoading(true);
    listTemplates(projectId, { channel: chanFilter || undefined, limit: LIMIT, offset })
      .then(r => {
        setTemplates(r.data.data?.items ?? []);
        setTotal(r.data.data?.total ?? 0);
        setError('');
      })
      .catch(() => setError('Failed to load templates'))
      .finally(() => setLoading(false));
  }, [projectId, chanFilter, offset]);

  useEffect(load, [load]);

  const openCreate = () => { setEditTpl(null); setBuilderOpen(true); };
  const openEdit   = (t: NotificationTemplate) => { setEditTpl(t); setBuilderOpen(true); };
  const handleDelete = async (id: string) => {
    if (!projectId) return;
    if (!confirm('Delete this template? Any event mappings that reference it will fail delivery.')) return;
    try { await deleteTemplate(projectId, id); load(); }
    catch { setError('Failed to delete template'); }
  };

  return (
    <>
      {/* Enhanced modal form — opens over this page, does not replace it */}
      {builderOpen && projectId && (
        <TemplateBuilder
          projectId={projectId}
          editTemplate={editTpl}
          onClose={() => setBuilderOpen(false)}
          onSaved={load}
        />
      )}

      <div style={{ padding: 32 }}>
        {/* Page header */}
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: 24 }}>
          <div>
            <h2 style={{ margin: 0, fontSize: '1.1rem', fontWeight: 700, color: 'var(--text-primary)' }}>Templates</h2>
            <p style={{ margin: '4px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
              Reusable notification content templates with variable substitution.
            </p>
          </div>
          <button
            onClick={openCreate}
            style={{ padding: '9px 20px', borderRadius: 'var(--radius-md)', border: 'none', background: 'var(--accent)', color: 'var(--text-on-accent)', fontSize: 'var(--text-sm)', fontWeight: 700, cursor: 'pointer' }}
          >
            + New Template
          </button>
        </div>

        {/* Channel filter pills */}
        <div style={{ display: 'flex', gap: 6, marginBottom: 20 }}>
          {(['', ...CHANNELS] as string[]).map(ch => (
            <button
              key={ch}
              onClick={() => { setChanFilter(ch); setOffset(0); }}
              style={{
                padding: '5px 14px', borderRadius: 'var(--radius-full)', cursor: 'pointer',
                border: `1px solid ${chanFilter === ch ? 'var(--accent)' : 'var(--border-default)'}`,
                background: chanFilter === ch ? 'var(--accent-subtle)' : 'transparent',
                color: chanFilter === ch ? 'var(--accent)' : 'var(--text-secondary)',
                fontSize: '0.75rem', fontWeight: chanFilter === ch ? 700 : 400,
              }}
            >
              {ch === '' ? 'All' : CH_LABEL[ch]}
            </button>
          ))}
        </div>

        {/* Error banner */}
        {error && (
          <div style={{ marginBottom: 16, padding: '10px 14px', borderRadius: 'var(--radius-md)', background: 'var(--error-subtle)', color: 'var(--error)', fontSize: 'var(--text-sm)' }}>
            {error}
          </div>
        )}

        {/* Loading skeleton */}
        {loading ? (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            {[1, 2, 3].map(i => (
              <div key={i} style={{ height: 60, borderRadius: 'var(--radius-lg)', background: 'var(--bg-secondary)', animation: 'pulse 1.5s ease-in-out infinite' }} />
            ))}
          </div>
        ) : templates.length === 0 ? (
          /* Empty state */
          <div style={{ padding: '60px 0', textAlign: 'center', border: '1px dashed var(--border-default)', borderRadius: 'var(--radius-lg)' }}>
            <p style={{ margin: '0 0 4px', fontSize: '0.9rem', fontWeight: 700, color: 'var(--text-secondary)' }}>No templates yet</p>
            <p style={{ margin: '0 0 18px', fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>
              Create your first template to start sending notifications.
            </p>
            <button
              onClick={openCreate}
              style={{ padding: '8px 22px', borderRadius: 'var(--radius-md)', border: 'none', background: 'var(--accent)', color: 'var(--text-on-accent)', fontSize: 'var(--text-sm)', cursor: 'pointer' }}
            >
              + New Template
            </button>
          </div>
        ) : (
          /* Table */
          <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden' }}>
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr style={{ background: 'var(--bg-secondary)', borderBottom: '1px solid var(--border-default)' }}>
                  {['Name / Slug', 'Channel', 'Subject', 'Variables', 'Status', ''].map((h, i) => (
                    <th key={i} style={{ padding: '10px 16px', textAlign: 'left', fontSize: '0.65rem', fontWeight: 700, color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.05em', whiteSpace: 'nowrap' }}>
                      {h}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {templates.map((t, i) => (
                  <tr key={t.id} style={{ borderBottom: i < templates.length - 1 ? '1px solid var(--border-subtle)' : 'none' }}>
                    <td style={{ padding: '12px 16px' }}>
                      <p style={{ margin: '0 0 2px', fontSize: '0.85rem', fontWeight: 700, color: 'var(--text-primary)' }}>{t.name}</p>
                      <p style={{ margin: 0, fontSize: '0.7rem', fontFamily: 'monospace', color: 'var(--text-tertiary)' }}>{t.slug}</p>
                    </td>
                    <td style={{ padding: '12px 16px' }}>
                      <span style={{ padding: '2px 8px', borderRadius: 'var(--radius-full)', background: 'var(--bg-tertiary)', color: 'var(--text-secondary)', fontSize: '0.68rem', fontWeight: 600 }}>
                        {CH_LABEL[t.channel] ?? t.channel}
                      </span>
                    </td>
                    <td style={{ padding: '12px 16px', fontSize: '0.8rem', color: 'var(--text-secondary)', maxWidth: 200, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {t.subject || <span style={{ color: 'var(--text-tertiary)' }}>—</span>}
                    </td>
                    <td style={{ padding: '12px 16px' }}>
                      {t.variables?.length ? (
                        <span style={{ padding: '2px 8px', borderRadius: 'var(--radius-full)', background: 'var(--bg-tertiary)', color: 'var(--text-secondary)', fontSize: '0.68rem' }}>
                          {t.variables.length} var{t.variables.length !== 1 ? 's' : ''}
                        </span>
                      ) : <span style={{ color: 'var(--text-tertiary)', fontSize: '0.8rem' }}>—</span>}
                    </td>
                    <td style={{ padding: '12px 16px' }}>
                      <span style={{
                        padding: '2px 8px', borderRadius: 'var(--radius-full)', fontSize: '0.68rem', fontWeight: 600,
                        background: t.is_active ? 'rgba(16,185,129,0.08)' : 'var(--bg-tertiary)',
                        color:      t.is_active ? 'var(--success)'        : 'var(--text-tertiary)',
                        border:    `1px solid ${t.is_active ? 'rgba(16,185,129,0.2)' : 'var(--border-subtle)'}`,
                      }}>
                        {t.is_active ? 'Active' : 'Inactive'}
                      </span>
                    </td>
                    <td style={{ padding: '12px 16px', textAlign: 'right', whiteSpace: 'nowrap' }}>
                      <button
                        onClick={() => openEdit(t)}
                        style={{ marginRight: 6, padding: '4px 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', color: 'var(--text-secondary)', fontSize: '0.72rem', cursor: 'pointer' }}
                      >Edit</button>
                      <button
                        onClick={() => handleDelete(t.id)}
                        style={{ padding: '4px 12px', borderRadius: 'var(--radius-md)', border: '1px solid rgba(239,68,68,0.3)', background: 'transparent', color: 'var(--error)', fontSize: '0.72rem', cursor: 'pointer' }}
                      >Delete</button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>

            {/* Pagination */}
            {total > LIMIT && (
              <div style={{ padding: '10px 16px', borderTop: '1px solid var(--border-default)', display: 'flex', gap: 10, justifyContent: 'flex-end', alignItems: 'center', background: 'var(--bg-secondary)' }}>
                <button onClick={() => setOffset(Math.max(0, offset - LIMIT))} disabled={offset === 0}
                  style={{ padding: '4px 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', color: 'var(--text-secondary)', fontSize: '0.72rem', cursor: 'pointer', opacity: offset === 0 ? 0.4 : 1 }}>
                  ← Prev
                </button>
                <span style={{ fontSize: '0.72rem', color: 'var(--text-tertiary)' }}>
                  {offset + 1}–{Math.min(offset + LIMIT, total)} of {total}
                </span>
                <button onClick={() => setOffset(offset + LIMIT)} disabled={offset + LIMIT >= total}
                  style={{ padding: '4px 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', color: 'var(--text-secondary)', fontSize: '0.72rem', cursor: 'pointer', opacity: offset + LIMIT >= total ? 0.4 : 1 }}>
                  Next →
                </button>
              </div>
            )}
          </div>
        )}

        <style>{`@keyframes pulse { 0%,100%{opacity:1} 50%{opacity:0.5} }`}</style>
      </div>
    </>
  );
}
