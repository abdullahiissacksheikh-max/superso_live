import { useState, useEffect, useCallback, useRef, createContext, useContext, useMemo } from 'react';
import { createPortal } from 'react-dom';
import { useParams } from 'react-router-dom';
import { databaseService } from '../../../services/database.service';
import type { Collection, Document, DocumentData, DocumentHistory } from '../../../types/database.types';

// ─────────────────────────────────────────────────────────────────────────────
// FIELD TYPES
// ─────────────────────────────────────────────────────────────────────────────

type FieldType =
  | 'string' | 'number' | 'boolean' | 'null'
  | 'timestamp' | 'server_timestamp'
  | 'map' | 'array'
  | 'geopoint' | 'reference';

interface FieldNode {
  id: string;
  name: string;
  type: FieldType;
  strVal: string;
  numVal: string;
  boolVal: boolean;
  tsVal: string;
  latVal: string;
  lngVal: string;
  children: FieldNode[];
  collapsed: boolean;
  nameError: string;
}

// ─────────────────────────────────────────────────────────────────────────────
// CONSTANTS
// ─────────────────────────────────────────────────────────────────────────────

const FIELD_TYPE_META: {
  value: FieldType; emoji: string; label: string; color: string; desc: string;
}[] = [
  { value: 'string',           emoji: '📝', label: 'String',    color: '#22c55e', desc: 'UTF-8 text value' },
  { value: 'number',           emoji: '🔢', label: 'Number',    color: '#f59e0b', desc: 'Integer or decimal' },
  { value: 'boolean',          emoji: '☑',  label: 'Boolean',   color: '#8b5cf6', desc: 'true or false' },
  { value: 'null',             emoji: 'Ø',  label: 'Null',      color: '#6b7280', desc: 'Null value' },
  { value: 'timestamp',        emoji: '📅', label: 'Timestamp', color: '#06b6d4', desc: 'Date and time' },
  { value: 'server_timestamp', emoji: '⏱', label: 'Server TS', color: '#0ea5e9', desc: 'Server-set time on write' },
  { value: 'map',              emoji: '🗂',  label: 'Map',       color: '#f97316', desc: 'Nested object with fields' },
  { value: 'array',            emoji: '📚', label: 'Array',     color: '#ec4899', desc: 'Ordered list of values' },
  { value: 'geopoint',         emoji: '📍', label: 'GeoPoint',  color: '#10b981', desc: 'Latitude / Longitude' },
  { value: 'reference',        emoji: '🔗', label: 'Reference', color: '#a855f7', desc: 'Path to another document' },
];

const TYPE_COLOR = Object.fromEntries(
  FIELD_TYPE_META.map(m => [m.value, m.color])
) as Record<FieldType, string>;


const TEMPLATES: { id: string; label: string; schema: Record<string, unknown> }[] = [
  { id: 'empty',   label: 'Empty',   schema: {} },
  { id: 'user',    label: 'User',    schema: { name: 'Ahmed', email: 'ahmed@example.com', verified: false, role: 'user', createdAt: '__NOW__' } },
  { id: 'product', label: 'Product', schema: { name: 'Product Name', price: 29.99, description: '', stock: 100, active: true, createdAt: '__NOW__' } },
  { id: 'order',   label: 'Order',   schema: { userId: '', items: [], total: 0.0, status: 'pending', createdAt: '__NOW__' } },
  { id: 'profile', label: 'Profile', schema: { displayName: '', bio: '', avatarUrl: '', followers: 0, following: 0 } },
  { id: 'blog',    label: 'Blog',    schema: { title: '', content: '', author: '', tags: [], publishedAt: '__NOW__', draft: true } },
  { id: 'student', label: 'Student', schema: { name: '', grade: 'A', gpa: 4.0, courses: [], graduationYear: 2026, enrolled: true } },
  { id: 'invoice', label: 'Invoice', schema: { invoiceNo: '', clientName: '', amount: 0.0, paid: false, dueDate: '__NOW__', items: [] } },
];

// The backend is the source of truth for document identity: every create
// request that omits doc_id gets a server-generated ID back (per the
// project's Default ID Type setting), and that's what most developers
// should use. "auto" is listed first and is the default `pattern` state in
// DocIdSection so it reads as the recommended choice; everything else is a
// deliberate, supported override (docs/database.md §19.7 "Create Document
// with Custom ID") for cases like using a slug or username as the ID — the
// menu groups them under an "Advanced" divider so that intent is visible in
// the UI, not just in code.
const ID_PATTERNS: { id: string; label: string; advanced?: boolean }[] = [
  { id: 'auto',      label: 'Auto (Server Recommended)' },
  { id: 'uuid',      label: 'UUID v4', advanced: true },
  { id: 'nanoid',    label: 'NanoID (20 chars)', advanced: true },
  { id: 'firestore', label: 'Firestore style (20 chars)', advanced: true },
  { id: 'usr',       label: 'usr_xxxxxxxxx', advanced: true },
  { id: 'doc',       label: 'doc_xxxxxxxxx', advanced: true },
  { id: 'order',     label: 'order_xxxxxxxxx', advanced: true },
  { id: 'post',      label: 'post_xxxxxxxxx', advanced: true },
  { id: 'project',   label: 'project_xxxxxxxxx', advanced: true },
];

// ─────────────────────────────────────────────────────────────────────────────
// UTILITY FUNCTIONS
// ─────────────────────────────────────────────────────────────────────────────

let _seq = 0;
const genId = () => `n${++_seq}${Math.random().toString(36).slice(2, 5)}`;

const emptyNode = (name = '', type: FieldType = 'string'): FieldNode => ({
  id: genId(), name, type,
  strVal: '', numVal: '0', boolVal: false, tsVal: 'now',
  latVal: '0', lngVal: '0',
  children: [], collapsed: false, nameError: '',
});

const cloneNode = (n: FieldNode): FieldNode => ({
  ...n, id: genId(), children: n.children.map(cloneNode),
});

const valueToNode = (name: string, v: unknown): FieldNode => {
  const n = emptyNode(name);
  if (v === null || v === undefined) return { ...n, type: 'null' };
  if (typeof v === 'boolean') return { ...n, type: 'boolean', boolVal: v };
  if (typeof v === 'number') return { ...n, type: 'number', numVal: String(v) };
  if (typeof v === 'string') {
    if (v === '__NOW__') return { ...n, type: 'timestamp', tsVal: 'now' };
    if (/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}/.test(v)) return { ...n, type: 'timestamp', tsVal: v };
    return { ...n, type: 'string', strVal: v };
  }
  if (Array.isArray(v))
    return { ...n, type: 'array', children: v.map((item, i) => valueToNode(String(i), item)) };
  if (typeof v === 'object') {
    const obj = v as Record<string, unknown>;
    if ('lat' in obj && 'lng' in obj)
      return { ...n, type: 'geopoint', latVal: String(obj.lat ?? 0), lngVal: String(obj.lng ?? 0) };
    return { ...n, type: 'map', children: Object.entries(obj).map(([k, val]) => valueToNode(k, val)) };
  }
  return { ...n, strVal: String(v) };
};

const jsonToNodes = (obj: Record<string, unknown>): FieldNode[] =>
  Object.entries(obj).map(([k, v]) => valueToNode(k, v));

const nodeToValue = (n: FieldNode): unknown => {
  switch (n.type) {
    case 'string':           return n.strVal;
    case 'number':           return n.numVal.trim() === '' ? 0 : (parseFloat(n.numVal) || 0);
    case 'boolean':          return n.boolVal;
    case 'null':             return null;
    case 'timestamp':        return n.tsVal === 'now' ? new Date().toISOString() : (n.tsVal || new Date().toISOString());
    case 'server_timestamp': return new Date().toISOString();
    case 'geopoint':         return { lat: parseFloat(n.latVal) || 0, lng: parseFloat(n.lngVal) || 0 };
    case 'reference':        return n.strVal;
    case 'map': {
      const obj: Record<string, unknown> = {};
      n.children.filter(c => c.name.trim()).forEach(c => { obj[c.name.trim()] = nodeToValue(c); });
      return obj;
    }
    case 'array': return n.children.map(nodeToValue);
    default: return null;
  }
};

const nodesToJson = (nodes: FieldNode[]): Record<string, unknown> => {
  const obj: Record<string, unknown> = {};
  nodes.filter(n => n.name.trim()).forEach(n => { obj[n.name.trim()] = nodeToValue(n); });
  return obj;
};

const updateNode = (nodes: FieldNode[], id: string, up: (n: FieldNode) => FieldNode): FieldNode[] =>
  nodes.map(n => n.id === id ? up(n) : (n.children.length ? { ...n, children: updateNode(n.children, id, up) } : n));

const removeNode = (nodes: FieldNode[], id: string): FieldNode[] =>
  nodes.filter(n => n.id !== id).map(n => n.children.length ? { ...n, children: removeNode(n.children, id) } : n);

const addChild = (nodes: FieldNode[], parentId: string, child: FieldNode): FieldNode[] =>
  nodes.map(n => {
    if (n.id === parentId) return { ...n, children: [...n.children, child] };
    return n.children.length ? { ...n, children: addChild(n.children, parentId, child) } : n;
  });

const moveInArr = (nodes: FieldNode[], id: string, dir: 'up' | 'down'): FieldNode[] => {
  const idx = nodes.findIndex(n => n.id === id);
  if (idx >= 0) {
    const copy = [...nodes];
    const swap = dir === 'up' ? idx - 1 : idx + 1;
    if (swap >= 0 && swap < copy.length) [copy[idx], copy[swap]] = [copy[swap], copy[idx]];
    return copy;
  }
  return nodes.map(n => n.children.length ? { ...n, children: moveInArr(n.children, id, dir) } : n);
};

const dupeNode = (nodes: FieldNode[], id: string): FieldNode[] => {
  const idx = nodes.findIndex(n => n.id === id);
  if (idx >= 0) {
    const dupe = cloneNode(nodes[idx]);
    if (dupe.name) dupe.name = dupe.name + '_copy';
    const copy = [...nodes];
    copy.splice(idx + 1, 0, dupe);
    return copy;
  }
  return nodes.map(n => n.children.length ? { ...n, children: dupeNode(n.children, id) } : n);
};

const validateNodes = (nodes: FieldNode[], inArray = false): FieldNode[] => {
  const seen = new Set<string>();
  return nodes.map(n => {
    let nameError = '';
    if (!inArray) {
      const nm = n.name.trim();
      if (!nm) nameError = 'Required';
      else if (!/^[a-zA-Z_$][a-zA-Z0-9_.]*$/.test(nm)) nameError = 'Invalid chars';
      else if (seen.has(nm)) nameError = 'Duplicate';
      else seen.add(nm);
    }
    const children =
      n.type === 'map'   ? validateNodes(n.children, false) :
      n.type === 'array' ? validateNodes(n.children, true)  :
      n.children;
    return { ...n, nameError, children };
  });
};

const hasErrors = (nodes: FieldNode[]): boolean =>
  nodes.some(n => !!n.nameError || hasErrors(n.children));

const detectType = (raw: string): FieldType => {
  const t = raw.trim();
  if (t === 'true' || t === 'false') return 'boolean';
  if (t === 'null') return 'null';
  if (t !== '' && !isNaN(Number(t))) return 'number';
  if (/^\d{4}-\d{2}-\d{2}/.test(t)) return 'timestamp';
  return 'string';
};

const randomChars = (n: number, chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789'): string => {
  const buf = new Uint8Array(n);
  crypto.getRandomValues(buf);
  return Array.from(buf, b => chars[b % chars.length]).join('');
};

const generateDocId = (pattern: string): string => {
  const lc = 'abcdefghijklmnopqrstuvwxyz0123456789';
  switch (pattern) {
    case 'uuid':      return crypto.randomUUID();
    case 'nanoid':    return randomChars(20, lc + 'ABCDEFGHIJKLMNOPQRSTUVWXYZ-_');
    case 'firestore': return randomChars(20);
    case 'usr':       return `usr_${randomChars(9, lc)}`;
    case 'doc':       return `doc_${randomChars(9, lc)}`;
    case 'order':     return `order_${randomChars(9, lc)}`;
    case 'post':      return `post_${randomChars(9, lc)}`;
    case 'project':   return `project_${randomChars(9, lc)}`;
    default:          return '';
  }
};

function fmtBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

function fmtRelTime(dateStr: string): string {
  const diff = Date.now() - new Date(dateStr).getTime();
  const sec = Math.floor(diff / 1000);
  if (sec < 5)  return 'just now';
  if (sec < 60) return `${sec}s ago`;
  const min = Math.floor(sec / 60);
  if (min < 60) return `${min}m ago`;
  const hr = Math.floor(min / 60);
  if (hr < 24)  return `${hr}h ago`;
  const day = Math.floor(hr / 24);
  return `${day}d ago`;
}

function fmtDate(dateStr: string): string {
  return new Date(dateStr).toLocaleString(undefined, {
    month: 'short', day: 'numeric', year: 'numeric',
    hour: '2-digit', minute: '2-digit',
  });
}

function docPreview(data: DocumentData): string {
  const entries = Object.entries(data).slice(0, 2);
  if (entries.length === 0) return 'Empty document';
  return entries.map(([k, v]) => {
    let val: string;
    if (v === null) val = 'null';
    else if (typeof v === 'string') val = v.length > 18 ? `"${v.slice(0, 18)}…"` : `"${v}"`;
    else if (typeof v === 'number' || typeof v === 'boolean') val = String(v);
    else if (Array.isArray(v)) val = `[${v.length}]`;
    else val = '{…}';
    return `${k}: ${val}`;
  }).join(' · ');
}

interface DeepCount { total: number; maps: number; arrays: number; refs: number }
function deepCount(data: unknown): DeepCount {
  const r: DeepCount = { total: 0, maps: 0, arrays: 0, refs: 0 };
  function walk(v: unknown) {
    if (v === null || typeof v !== 'object') return;
    if (Array.isArray(v)) {
      r.arrays++;
      v.forEach(walk);
    } else {
      const obj = v as Record<string, unknown>;
      for (const [, child] of Object.entries(obj)) {
        r.total++;
        if (child !== null && typeof child === 'object') {
          if (Array.isArray(child)) { walk(child); }
          else { r.maps++; walk(child); }
        } else if (typeof child === 'string' && child.startsWith('/') && child.includes('/')) {
          r.refs++;
        }
      }
    }
  }
  if (data !== null && typeof data === 'object' && !Array.isArray(data)) {
    const obj = data as Record<string, unknown>;
    for (const [, v] of Object.entries(obj)) {
      r.total++;
      walk(v);
    }
  }
  return r;
}

// ─────────────────────────────────────────────────────────────────────────────
// BUILDER CONTEXT
// ─────────────────────────────────────────────────────────────────────────────

interface BuilderCtxType {
  setNodes: (fn: (prev: FieldNode[]) => FieldNode[]) => void;
}
const BuilderCtx = createContext<BuilderCtxType>({ setNodes: () => {} });

// ─────────────────────────────────────────────────────────────────────────────
// TypePicker — custom dropdown with icons, colors, descriptions
// ─────────────────────────────────────────────────────────────────────────────

function TypePicker({ value, onChange }: { value: FieldType; onChange: (t: FieldType) => void }) {
  const [open, setOpen] = useState(false);
  const [pos, setPos] = useState({ top: 0, left: 0 });
  const btnRef = useRef<HTMLButtonElement>(null);
  const meta = FIELD_TYPE_META.find(m => m.value === value)!;

  const handleOpen = () => {
    if (btnRef.current) {
      const r = btnRef.current.getBoundingClientRect();
      setPos({ top: r.bottom + 4, left: r.left });
    }
    setOpen(v => !v);
  };

  useEffect(() => {
    if (!open) return;
    const handler = () => setOpen(false);
    const timer = setTimeout(() => document.addEventListener('mousedown', handler), 0);
    return () => { clearTimeout(timer); document.removeEventListener('mousedown', handler); };
  }, [open]);

  return (
    <>
      <button
        ref={btnRef}
        onClick={handleOpen}
        style={{
          display: 'flex', alignItems: 'center', gap: 5,
          padding: '4px 8px',
          borderRadius: 'var(--radius-sm)',
          border: `1px solid ${meta.color}45`,
          backgroundColor: `${meta.color}14`,
          color: meta.color,
          fontSize: '0.71rem',
          fontWeight: 600,
          cursor: 'pointer',
          flexShrink: 0,
          whiteSpace: 'nowrap',
          minWidth: 112,
          transition: 'border-color 0.12s, background-color 0.12s',
        }}
        onMouseEnter={e => { e.currentTarget.style.borderColor = meta.color; e.currentTarget.style.backgroundColor = `${meta.color}22`; }}
        onMouseLeave={e => { e.currentTarget.style.borderColor = `${meta.color}45`; e.currentTarget.style.backgroundColor = `${meta.color}14`; }}
      >
        <span style={{ fontSize: '0.75rem' }}>{meta.emoji}</span>
        <span style={{ flex: 1 }}>{meta.label}</span>
        <svg width="8" height="8" viewBox="0 0 8 8" fill={meta.color}><path d="M0 2l4 4 4-4z"/></svg>
      </button>

      {open && createPortal(
        <div
          onMouseDown={e => e.stopPropagation()}
          style={{
            position: 'fixed',
            top: pos.top,
            left: pos.left,
            zIndex: 9999,
            backgroundColor: 'var(--bg-secondary)',
            border: '1px solid var(--border-default)',
            borderRadius: 'var(--radius-lg)',
            boxShadow: '0 12px 32px rgba(0,0,0,0.25)',
            padding: 6,
            width: 230,
            animation: 'fadeIn 0.08s ease',
          }}
        >
          {FIELD_TYPE_META.map(m => (
            <button
              key={m.value}
              onClick={() => { onChange(m.value as FieldType); setOpen(false); }}
              style={{
                display: 'flex', alignItems: 'center', gap: 10,
                width: '100%', padding: '8px 10px',
                border: 'none',
                borderRadius: 'var(--radius-md)',
                backgroundColor: value === m.value ? `${m.color}18` : 'transparent',
                cursor: 'pointer',
                transition: 'background-color 0.1s',
                textAlign: 'left',
              }}
              onMouseEnter={e => { e.currentTarget.style.backgroundColor = `${m.color}14`; }}
              onMouseLeave={e => { e.currentTarget.style.backgroundColor = value === m.value ? `${m.color}18` : 'transparent'; }}
            >
              <span style={{
                width: 26, height: 26, borderRadius: 6, flexShrink: 0,
                backgroundColor: `${m.color}20`,
                display: 'flex', alignItems: 'center', justifyContent: 'center',
                fontSize: '0.85rem',
              }}>{m.emoji}</span>
              <div>
                <div style={{ fontSize: '0.75rem', fontWeight: 600, color: value === m.value ? m.color : 'var(--text-primary)', lineHeight: 1.2 }}>
                  {m.label}
                </div>
                <div style={{ fontSize: '0.63rem', color: 'var(--text-tertiary)', marginTop: 1 }}>
                  {m.desc}
                </div>
              </div>
              {value === m.value && (
                <span style={{ marginLeft: 'auto', color: m.color, fontSize: '0.75rem' }}>✓</span>
              )}
            </button>
          ))}
        </div>,
        document.body
      )}
    </>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// ValueCell
// ─────────────────────────────────────────────────────────────────────────────

function ValueCell({ node, onChange }: {
  node: FieldNode;
  onChange: (patch: Partial<FieldNode>) => void;
}) {
  const iBase: React.CSSProperties = {
    flex: 1, minWidth: 0,
    padding: '5px 9px',
    borderRadius: 'var(--radius-sm)',
    border: '1px solid var(--border-default)',
    backgroundColor: 'var(--bg-primary)',
    color: 'var(--text-primary)',
    fontSize: '0.78rem',
    outline: 'none',
    fontFamily: 'inherit',
    transition: 'border-color 0.12s',
  };

  switch (node.type) {
    case 'string':
      return (
        <input
          style={iBase}
          placeholder="string value"
          value={node.strVal}
          onChange={e => {
            const raw = e.target.value;
            const detected = detectType(raw);
            if (detected !== 'string' && raw.trim().length > 0) {
              const patch: Partial<FieldNode> = { strVal: raw };
              if (detected === 'number') patch.numVal = raw;
              if (detected === 'boolean') patch.boolVal = raw.trim() === 'true';
              onChange({ ...patch, type: detected });
            } else {
              onChange({ strVal: raw });
            }
          }}
          onFocus={e => { e.currentTarget.style.borderColor = 'var(--accent-primary)'; }}
          onBlur={e => { e.currentTarget.style.borderColor = 'var(--border-default)'; }}
        />
      );

    case 'reference':
      return (
        <input
          style={{ ...iBase, fontFamily: 'monospace', fontSize: '0.72rem', color: '#a855f7' }}
          placeholder="/collection/document_id"
          value={node.strVal}
          onChange={e => onChange({ strVal: e.target.value })}
          onFocus={e => { e.currentTarget.style.borderColor = '#a855f7'; }}
          onBlur={e => { e.currentTarget.style.borderColor = 'var(--border-default)'; }}
        />
      );

    case 'number':
      return (
        <input
          type="text"
          inputMode="numeric"
          style={{ ...iBase, fontFamily: 'monospace', color: '#f59e0b' }}
          value={node.numVal}
          placeholder="0"
          onChange={e => onChange({ numVal: e.target.value })}
          onFocus={e => { e.currentTarget.style.borderColor = '#f59e0b'; }}
          onBlur={e => { e.currentTarget.style.borderColor = 'var(--border-default)'; }}
        />
      );

    case 'boolean':
      return (
        <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
          <button
            onClick={() => onChange({ boolVal: !node.boolVal })}
            style={{
              width: 42, height: 22, borderRadius: 11, border: 'none', flexShrink: 0,
              backgroundColor: node.boolVal ? '#8b5cf6' : 'var(--bg-overlay)',
              cursor: 'pointer', position: 'relative',
              transition: 'background-color 0.2s',
            }}
          >
            <span style={{
              position: 'absolute', top: 2, width: 18, height: 18,
              left: node.boolVal ? 22 : 2,
              borderRadius: '50%', backgroundColor: '#fff',
              transition: 'left 0.2s',
              boxShadow: '0 1px 3px rgba(0,0,0,0.3)',
            }} />
          </button>
          <span style={{
            fontSize: '0.75rem', fontFamily: 'monospace',
            fontWeight: 600,
            color: node.boolVal ? '#8b5cf6' : 'var(--text-tertiary)',
            transition: 'color 0.2s',
          }}>
            {node.boolVal ? 'true' : 'false'}
          </span>
        </div>
      );

    case 'null':
      return <span style={{ fontSize: '0.75rem', color: '#6b7280', fontFamily: 'monospace', fontStyle: 'italic' }}>null</span>;

    case 'server_timestamp':
      return <span style={{ fontSize: '0.72rem', color: '#0ea5e9', fontFamily: 'monospace', fontWeight: 600 }}>SERVER_TIMESTAMP</span>;

    case 'timestamp': {
      const isNow = node.tsVal === 'now';
      return (
        <div style={{ display: 'flex', gap: 6, flex: 1, minWidth: 0, alignItems: 'center' }}>
          <button
            onClick={() => onChange({ tsVal: 'now' })}
            style={{
              padding: '4px 10px', borderRadius: 'var(--radius-sm)', flexShrink: 0,
              border: `1px solid ${isNow ? '#06b6d4' : 'var(--border-default)'}`,
              backgroundColor: isNow ? '#06b6d420' : 'transparent',
              color: isNow ? '#06b6d4' : 'var(--text-secondary)',
              fontSize: '0.72rem', cursor: 'pointer', fontWeight: isNow ? 600 : 400,
              transition: 'all 0.12s',
            }}
          >Now</button>
          <input
            type="datetime-local"
            style={{ ...iBase, fontSize: '0.72rem', flex: 1 }}
            value={isNow ? '' : node.tsVal.slice(0, 16)}
            onChange={e => onChange({ tsVal: e.target.value ? e.target.value + ':00Z' : 'now' })}
          />
        </div>
      );
    }

    case 'geopoint':
      return (
        <div style={{ display: 'flex', gap: 6, flex: 1, minWidth: 0 }}>
          <input style={{ ...iBase, flex: 1 }} placeholder="Latitude" value={node.latVal} onChange={e => onChange({ latVal: e.target.value })} />
          <input style={{ ...iBase, flex: 1 }} placeholder="Longitude" value={node.lngVal} onChange={e => onChange({ lngVal: e.target.value })} />
        </div>
      );

    case 'map':
      return (
        <span style={{ fontSize: '0.75rem', color: '#f97316', fontFamily: 'monospace', fontWeight: 600 }}>
          {`{ ${node.children.length} field${node.children.length !== 1 ? 's' : ''} }`}
        </span>
      );

    case 'array':
      return (
        <span style={{ fontSize: '0.75rem', color: '#ec4899', fontFamily: 'monospace', fontWeight: 600 }}>
          {`[ ${node.children.length} item${node.children.length !== 1 ? 's' : ''} ]`}
        </span>
      );

    default:
      return null;
  }
}

// ─────────────────────────────────────────────────────────────────────────────
// ActionBtn
// ─────────────────────────────────────────────────────────────────────────────

function ActionBtn({
  children, title, onClick, disabled = false, danger = false,
}: {
  children: React.ReactNode;
  title?: string;
  onClick: () => void;
  disabled?: boolean;
  danger?: boolean;
}) {
  return (
    <button
      title={title}
      disabled={disabled}
      onClick={onClick}
      style={{
        width: 24, height: 24, padding: 0,
        border: 'none', borderRadius: 'var(--radius-sm)',
        backgroundColor: 'transparent',
        color: disabled ? 'var(--border-strong)'
             : danger   ? 'var(--error)'
             :            'var(--text-tertiary)',
        cursor: disabled ? 'default' : 'pointer',
        fontSize: '0.72rem',
        display: 'flex', alignItems: 'center', justifyContent: 'center',
        transition: 'color 0.1s, background-color 0.1s',
        flexShrink: 0,
      }}
      onMouseEnter={e => {
        if (!disabled) {
          e.currentTarget.style.backgroundColor = danger ? '#ef44441a' : 'var(--bg-overlay)';
          e.currentTarget.style.color = danger ? 'var(--error)' : 'var(--text-primary)';
        }
      }}
      onMouseLeave={e => {
        e.currentTarget.style.backgroundColor = 'transparent';
        e.currentTarget.style.color = disabled ? 'var(--border-strong)' : danger ? 'var(--error)' : 'var(--text-tertiary)';
      }}
    >
      {children}
    </button>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// FieldRow — enterprise design with tree guides
// ─────────────────────────────────────────────────────────────────────────────

function FieldRow({
  node, isArrayItem, index, isFirst, isLast, depth,
}: {
  node: FieldNode;
  isArrayItem: boolean;
  index: number;
  isFirst: boolean;
  isLast: boolean;
  depth: number;
}) {
  const { setNodes } = useContext(BuilderCtx);
  const isContainer = node.type === 'map' || node.type === 'array';
  const [hovered, setHovered] = useState(false);

  const update = (patch: Partial<FieldNode>) =>
    setNodes(prev => updateNode(prev, node.id, n => ({ ...n, ...patch })));

  const handleTypeChange = (type: FieldType) => {
    update({ type, children: (type === 'map' || type === 'array') ? node.children : [] });
  };

  const depthColors = ['var(--border-default)', '#06b6d430', '#f9731630', '#8b5cf630', '#22c55e30'];
  const guideColor = depthColors[Math.min(depth, depthColors.length - 1)];

  return (
    <div style={{ position: 'relative' }}>
      {/* Tree guide line for nested items */}
      {depth > 0 && (
        <div style={{
          position: 'absolute', left: -13, top: 0, bottom: 0,
          width: 1, backgroundColor: guideColor,
        }} />
      )}

      <div
        className="db-field-row"
        onMouseEnter={() => setHovered(true)}
        onMouseLeave={() => setHovered(false)}
        style={{
          borderRadius: 'var(--radius-md)',
          border: `1px solid ${node.nameError ? 'var(--error)' : hovered ? 'var(--border-strong)' : 'var(--border-default)'}`,
          backgroundColor: hovered ? 'var(--bg-tertiary)' : 'var(--bg-primary)',
          marginBottom: 5,
          overflow: 'hidden',
          transition: 'border-color 0.12s, background-color 0.12s',
          position: 'relative',
        }}
      >
        {/* Type color accent strip */}
        <div style={{
          position: 'absolute', left: 0, top: 0, bottom: 0, width: 3,
          backgroundColor: node.nameError ? 'var(--error)' : TYPE_COLOR[node.type],
          borderRadius: '4px 0 0 4px',
          opacity: hovered ? 1 : 0.6,
          transition: 'opacity 0.12s',
        }} />
        {/* Main row */}
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, padding: '9px 12px 9px 15px', minHeight: 44 }}>
          {/* Expand/collapse toggle */}
          {isContainer ? (
            <button
              onClick={() => update({ collapsed: !node.collapsed })}
              style={{
                width: 18, height: 18, border: 'none', background: 'none',
                cursor: 'pointer',
                color: node.collapsed ? 'var(--text-secondary)' : 'var(--accent-primary)',
                fontSize: '0.65rem', padding: 0, flexShrink: 0,
                display: 'flex', alignItems: 'center', justifyContent: 'center',
                borderRadius: 3,
                transition: 'color 0.12s',
              }}
            >
              {node.collapsed ? '▶' : '▼'}
            </button>
          ) : (
            <span style={{ width: 18, flexShrink: 0 }} />
          )}

          {/* Field name OR array index */}
          {isArrayItem ? (
            <div style={{
              width: 28, flexShrink: 0,
              fontSize: '0.65rem', color: 'var(--text-tertiary)',
              fontFamily: 'monospace', textAlign: 'center',
              backgroundColor: 'var(--bg-overlay)',
              borderRadius: 4, padding: '2px 0',
              fontWeight: 600,
            }}>
              #{index}
            </div>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', width: 155, flexShrink: 0 }}>
              <input
                value={node.name}
                onChange={e => update({ name: e.target.value })}
                placeholder="field_name"
                style={{
                  width: '100%', padding: '4px 8px',
                  borderRadius: 'var(--radius-sm)',
                  border: `1px solid ${node.nameError ? 'var(--error)' : 'transparent'}`,
                  backgroundColor: node.nameError ? '#ef44440d' : 'var(--bg-overlay)',
                  color: 'var(--text-primary)',
                  fontSize: '0.78rem', outline: 'none',
                  fontFamily: 'monospace', fontWeight: 500,
                  transition: 'border-color 0.12s',
                }}
                onFocus={e => { e.currentTarget.style.borderColor = node.nameError ? 'var(--error)' : 'var(--accent-primary)'; e.currentTarget.style.backgroundColor = 'var(--bg-primary)'; }}
                onBlur={e => { e.currentTarget.style.borderColor = node.nameError ? 'var(--error)' : 'transparent'; e.currentTarget.style.backgroundColor = 'var(--bg-overlay)'; }}
              />
              {node.nameError && (
                <span style={{ fontSize: '0.6rem', color: 'var(--error)', marginTop: 2, paddingLeft: 2 }}>
                  {node.nameError}
                </span>
              )}
            </div>
          )}

          {/* Type picker */}
          <TypePicker value={node.type} onChange={handleTypeChange} />

          {/* Value */}
          <div style={{ flex: 1, display: 'flex', alignItems: 'center', minWidth: 0 }}>
            <ValueCell node={node} onChange={update} />
          </div>

          {/* Actions — visible on hover */}
          <div style={{
            display: 'flex', gap: 2, flexShrink: 0,
            opacity: hovered ? 1 : 0,
            transition: 'opacity 0.12s',
          }}>
            <ActionBtn title="Move up"   disabled={isFirst} onClick={() => setNodes(p => moveInArr(p, node.id, 'up'))}>↑</ActionBtn>
            <ActionBtn title="Move down" disabled={isLast}  onClick={() => setNodes(p => moveInArr(p, node.id, 'down'))}>↓</ActionBtn>
            <ActionBtn title="Duplicate" onClick={() => setNodes(p => dupeNode(p, node.id))}>⊕</ActionBtn>
            <ActionBtn title="Delete" danger onClick={() => setNodes(p => removeNode(p, node.id))}>✕</ActionBtn>
          </div>
        </div>

        {/* Children panel — Map / Array */}
        {isContainer && !node.collapsed && (
          <div style={{
            padding: '10px 12px 12px 32px',
            borderTop: `1px solid var(--border-default)`,
            backgroundColor: depth % 2 === 0 ? 'var(--bg-secondary)' : 'var(--bg-primary)',
            position: 'relative',
          }}>
            {/* Left vertical guide — colored by container type */}
            <div style={{
              position: 'absolute', left: 16, top: 0, bottom: 12,
              width: 2, borderRadius: 1,
              backgroundColor: node.type === 'array' ? '#ec489950' : '#f9731650',
            }} />

            {node.children.length === 0 ? (
              /* Beautiful empty nested state */
              <div style={{
                padding: '14px 16px',
                borderRadius: 'var(--radius-md)',
                border: '1px dashed var(--border-default)',
                color: 'var(--text-tertiary)',
                textAlign: 'center',
                backgroundColor: 'var(--bg-primary)',
              }}>
                <div style={{ fontSize: 18, marginBottom: 5, opacity: 0.5 }}>
                  {node.type === 'array' ? '📚' : '🗂'}
                </div>
                <div style={{ fontSize: '0.75rem', fontWeight: 600, color: 'var(--text-secondary)', marginBottom: 2 }}>
                  {node.type === 'array' ? 'Empty array' : 'Empty map'}
                </div>
                <div style={{ fontSize: '0.68rem' }}>
                  {node.type === 'array' ? 'Add items below' : 'Add fields below'}
                </div>
              </div>
            ) : (
              <div>
                {node.children.map((child, i) => (
                  <FieldRow
                    key={child.id}
                    node={child}
                    isArrayItem={node.type === 'array'}
                    index={i}
                    isFirst={i === 0}
                    isLast={i === node.children.length - 1}
                    depth={depth + 1}
                  />
                ))}
              </div>
            )}
            <button
              onClick={() => setNodes(p => addChild(p, node.id, emptyNode('', 'string')))}
              style={{
                marginTop: 8, padding: '5px 14px',
                borderRadius: 'var(--radius-sm)',
                border: `1px dashed ${node.type === 'array' ? '#ec489960' : '#f9731660'}`,
                backgroundColor: 'transparent',
                color: node.type === 'array' ? '#ec4899' : '#f97316',
                fontSize: '0.72rem', cursor: 'pointer',
                transition: 'all 0.12s', fontWeight: 500,
                opacity: 0.7,
              }}
              onMouseEnter={e => { e.currentTarget.style.opacity = '1'; }}
              onMouseLeave={e => { e.currentTarget.style.opacity = '0.7'; }}
            >
              + Add {node.type === 'array' ? 'Item' : 'Field'}
            </button>
          </div>
        )}
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// DocIdSection
// ─────────────────────────────────────────────────────────────────────────────

function DocIdSection({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  const [showMenu, setShowMenu] = useState(false);
  const [pattern, setPattern] = useState('auto');
  const [copied, setCopied] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const handler = (e: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) setShowMenu(false);
    };
    document.addEventListener('mousedown', handler);
    return () => document.removeEventListener('mousedown', handler);
  }, []);

  const generate = (pat = pattern) => {
    if (pat === 'auto') { onChange(''); return; }
    onChange(generateDocId(pat));
  };

  const copy = () => {
    if (!value) return;
    navigator.clipboard.writeText(value);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  };

  const iStyle: React.CSSProperties = {
    flex: 1, padding: '8px 12px',
    borderRadius: 'var(--radius-md)',
    border: '1px solid var(--border-default)',
    backgroundColor: 'var(--bg-primary)',
    color: 'var(--text-primary)',
    fontSize: '0.82rem', outline: 'none',
    fontFamily: 'monospace',
    transition: 'border-color 0.12s',
  };

  const smBtn: React.CSSProperties = {
    height: 36, flexShrink: 0,
    borderRadius: 'var(--radius-md)',
    border: '1px solid var(--border-default)',
    backgroundColor: 'transparent',
    color: 'var(--text-secondary)',
    fontSize: '0.75rem', cursor: 'pointer',
    display: 'flex', alignItems: 'center', justifyContent: 'center', gap: 4,
    padding: '0 12px',
    transition: 'all 0.12s',
  };

  return (
    <div style={{ marginBottom: 22 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 8 }}>
        <label style={{ fontSize: '0.75rem', color: 'var(--text-secondary)', fontWeight: 600, letterSpacing: '0.04em' }}>
          Document ID
        </label>
        <span style={{ fontSize: '0.65rem', color: 'var(--text-tertiary)' }}>
          Auto (Server Recommended) — leave blank
        </span>
      </div>
      <div style={{ display: 'flex', gap: 6, position: 'relative' }} ref={menuRef}>
        <input
          style={iStyle}
          placeholder="auto-generated"
          value={value}
          onChange={e => onChange(e.target.value)}
          onFocus={e => { e.currentTarget.style.borderColor = 'var(--accent-primary)'; }}
          onBlur={e => { e.currentTarget.style.borderColor = 'var(--border-default)'; }}
        />
        {value && (
          <button onClick={copy} title="Copy ID" style={smBtn}>
            {copied ? '✓' : '⎘'}
          </button>
        )}
        <button
          onClick={() => generate()}
          style={{ ...smBtn, backgroundColor: 'var(--accent-primary)', color: 'var(--text-on-accent)', border: 'none', gap: 5, padding: '0 14px' }}
          onMouseEnter={e => { e.currentTarget.style.opacity = '0.88'; }}
          onMouseLeave={e => { e.currentTarget.style.opacity = '1'; }}
        >
          ✨ Generate
        </button>
        <button
          onClick={() => setShowMenu(v => !v)}
          style={{ ...smBtn, padding: '0 10px', fontSize: '0.7rem' }}
        >▾</button>

        {showMenu && (
          <div style={{
            position: 'absolute', top: 'calc(100% + 4px)', right: 0, zIndex: 200,
            backgroundColor: 'var(--bg-secondary)',
            border: '1px solid var(--border-default)',
            borderRadius: 'var(--radius-lg)',
            padding: 6, minWidth: 230,
            boxShadow: '0 8px 24px rgba(0,0,0,0.15)',
          }}>
            <div style={{ padding: '5px 10px 8px', fontSize: '0.63rem', color: 'var(--text-tertiary)', fontWeight: 700, textTransform: 'uppercase', letterSpacing: '0.07em' }}>
              ID Pattern
            </div>
            {ID_PATTERNS.map((p, i) => (
              <div key={p.id}>
                {p.advanced && !ID_PATTERNS[i - 1]?.advanced && (
                  <div style={{
                    margin: '4px 4px 4px', padding: '6px 6px 4px',
                    borderTop: '1px solid var(--border-default)',
                    fontSize: '0.6rem', color: 'var(--text-tertiary)', fontWeight: 700,
                    textTransform: 'uppercase', letterSpacing: '0.07em',
                  }}>
                    Advanced — custom / manual ID
                  </div>
                )}
                <button
                  onClick={() => { setPattern(p.id); generate(p.id); setShowMenu(false); }}
                  style={{
                    width: '100%', textAlign: 'left', padding: '7px 10px',
                    border: 'none', borderRadius: 'var(--radius-sm)',
                    backgroundColor: pattern === p.id ? 'var(--bg-tertiary)' : 'transparent',
                    color: pattern === p.id ? 'var(--accent-primary)' : 'var(--text-secondary)',
                    fontSize: '0.75rem', cursor: 'pointer',
                    fontFamily: p.id !== 'auto' && p.id !== 'uuid' ? 'monospace' : 'inherit',
                    display: 'flex', alignItems: 'center', gap: 6,
                  }}
                >
                  {pattern === p.id && <span style={{ color: 'var(--accent-primary)', fontSize: '0.65rem' }}>✓</span>}
                  {p.label}
                </button>
              </div>
            ))}
          </div>
        )}
      </div>
      {value && (
        <div style={{ marginTop: 6, fontSize: '0.68rem', color: 'var(--text-tertiary)', fontFamily: 'monospace', wordBreak: 'break-all' }}>
          {value}
        </div>
      )}
    </div>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// ImportModal
// ─────────────────────────────────────────────────────────────────────────────

function ImportModal({ onImport, onClose }: { onImport: (text: string) => string | null; onClose: () => void }) {
  const [text, setText] = useState('');
  const [err, setErr] = useState('');

  const apply = () => {
    const e = onImport(text);
    if (e) { setErr(e); return; }
    onClose();
  };

  return (
    <div style={{
      position: 'fixed', inset: 0, zIndex: 2000,
      backgroundColor: 'rgba(0,0,0,0.6)',
      display: 'flex', alignItems: 'center', justifyContent: 'center',
    }}>
      <div style={{
        backgroundColor: 'var(--bg-secondary)', borderRadius: 'var(--radius-xl)',
        padding: 28, width: 520,
        border: '1px solid var(--border-default)',
        boxShadow: '0 20px 60px rgba(0,0,0,0.25)',
      }}>
        <h4 style={{ margin: '0 0 6px', fontSize: '0.95rem', color: 'var(--text-primary)', fontWeight: 700 }}>
          Import JSON
        </h4>
        <p style={{ margin: '0 0 14px', fontSize: '0.8rem', color: 'var(--text-secondary)' }}>
          Paste a JSON object. Nested maps and arrays convert automatically to the visual builder.
        </p>
        <textarea
          autoFocus value={text}
          onChange={e => { setText(e.target.value); setErr(''); }}
          onKeyDown={e => { if (e.key === 'Enter' && e.ctrlKey) apply(); }}
          placeholder={'{\n  "name": "Ahmed",\n  "age": 25\n}'}
          style={{
            width: '100%', height: 180, padding: 14,
            borderRadius: 'var(--radius-md)',
            border: `1px solid ${err ? 'var(--error)' : 'var(--border-default)'}`,
            backgroundColor: 'var(--bg-primary)',
            color: 'var(--text-primary)',
            fontSize: '0.82rem', fontFamily: 'monospace',
            outline: 'none', resize: 'vertical', boxSizing: 'border-box',
          }}
        />
        {err && <p style={{ margin: '4px 0 0', fontSize: '0.78rem', color: 'var(--error)' }}>{err}</p>}
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: 18 }}>
          <span style={{ fontSize: '0.65rem', color: 'var(--text-tertiary)' }}>Ctrl+Enter to apply</span>
          <div style={{ display: 'flex', gap: 8 }}>
            <button onClick={onClose} style={btnStyle('ghost')}>Cancel</button>
            <button onClick={apply} style={btnStyle('primary')}>Import</button>
          </div>
        </div>
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// VISUAL DOCUMENT BUILDER
// ─────────────────────────────────────────────────────────────────────────────

function VisualDocumentBuilder({
  initialData,
  onChange,
}: {
  initialData?: Record<string, unknown>;
  onChange: (data: Record<string, unknown>) => void;
}) {
  const [nodes, setNodesState] = useState<FieldNode[]>(() => {
    if (initialData && Object.keys(initialData).length > 0)
      return validateNodes(jsonToNodes(initialData));
    return [];
  });

  const [mode, setMode] = useState<'visual' | 'json'>('visual');
  const [jsonText, setJsonText] = useState('');
  const [jsonErr, setJsonErr] = useState('');
  const [showPreview, setShowPreview] = useState(false);
  const [showImport, setShowImport] = useState(false);
  const [previewCopied, setPreviewCopied] = useState(false);

  const setNodes = useCallback((fn: (prev: FieldNode[]) => FieldNode[]) => {
    setNodesState(prev => {
      const next = validateNodes(fn(prev));
      onChange(nodesToJson(next));
      return next;
    });
  }, [onChange]);

  const ctxValue = useMemo(() => ({ setNodes }), [setNodes]);

  const liveJson = nodesToJson(nodes);
  const pretty   = JSON.stringify(liveJson, null, 2);
  const errors   = hasErrors(nodes);

  useEffect(() => {
    if (mode === 'json') setJsonText(pretty);
  }, [mode]); // eslint-disable-line react-hooks/exhaustive-deps

  const applyTemplate = (tpl: typeof TEMPLATES[0]) => {
    setNodes(() => Object.keys(tpl.schema).length > 0 ? jsonToNodes(tpl.schema) : []);
  };

  const importJson = (text: string): string | null => {
    try {
      const parsed = JSON.parse(text) as unknown;
      if (typeof parsed !== 'object' || Array.isArray(parsed) || parsed === null)
        return 'Must be a JSON object { … }';
      setNodes(() => jsonToNodes(parsed as Record<string, unknown>));
      return null;
    } catch (e) {
      return 'Invalid JSON: ' + (e as Error).message;
    }
  };

  const applyJsonMode = () => {
    const err = importJson(jsonText);
    if (err) { setJsonErr(err); return; }
    setJsonErr('');
    setMode('visual');
  };

  const toolBtn: React.CSSProperties = {
    padding: '5px 12px',
    borderRadius: 'var(--radius-sm)',
    border: '1px solid var(--border-default)',
    backgroundColor: 'transparent',
    color: 'var(--text-secondary)',
    fontSize: '0.73rem', cursor: 'pointer',
    transition: 'all 0.1s',
  };

  return (
    <BuilderCtx.Provider value={ctxValue}>
      {/* ── Toolbar ─────────────────────────────────────────────────── */}
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 12, gap: 8 }}>
        {/* Mode toggle */}
        <div style={{
          display: 'flex',
          borderRadius: 'var(--radius-md)',
          border: '1px solid var(--border-default)',
          overflow: 'hidden',
          backgroundColor: 'var(--bg-primary)',
        }}>
          {(['visual', 'json'] as const).map(m => (
            <button
              key={m}
              onClick={() => { setMode(m); if (m === 'json') setJsonText(pretty); }}
              style={{
                padding: '6px 16px', border: 'none',
                backgroundColor: mode === m ? 'var(--accent-primary)' : 'transparent',
                color: mode === m ? 'var(--text-on-accent)' : 'var(--text-secondary)',
                fontSize: '0.75rem',
                fontWeight: mode === m ? 700 : 400,
                cursor: 'pointer', transition: 'all 0.15s',
                letterSpacing: mode === m ? '0.01em' : 0,
              }}
            >
              {m === 'visual' ? '⚡ Visual' : '{ } JSON'}
            </button>
          ))}
        </div>

        {/* Action buttons */}
        <div style={{ display: 'flex', gap: 6 }}>
          <button
            onClick={() => setShowImport(true)}
            style={toolBtn}
            onMouseEnter={e => { e.currentTarget.style.borderColor = 'var(--accent-primary)'; e.currentTarget.style.color = 'var(--accent-primary)'; }}
            onMouseLeave={e => { e.currentTarget.style.borderColor = 'var(--border-default)'; e.currentTarget.style.color = 'var(--text-secondary)'; }}
          >
            ⬇ Import
          </button>
          <button
            onClick={() => setShowPreview(v => !v)}
            style={{ ...toolBtn, backgroundColor: showPreview ? 'var(--bg-tertiary)' : 'transparent', borderColor: showPreview ? 'var(--border-strong)' : 'var(--border-default)' }}
          >
            {'{ }'} Preview
          </button>
        </div>
      </div>

      {/* ── Templates ────────────────────────────────────────────────── */}
      {mode === 'visual' && (
        <div style={{ display: 'flex', gap: 5, flexWrap: 'wrap', marginBottom: 16, alignItems: 'center' }}>
          <span style={{ fontSize: '0.63rem', color: 'var(--text-tertiary)', fontWeight: 700, textTransform: 'uppercase', letterSpacing: '0.06em', flexShrink: 0, marginRight: 2 }}>
            Templates:
          </span>
          {TEMPLATES.map(t => (
            <button
              key={t.id}
              onClick={() => applyTemplate(t)}
              style={{
                padding: '4px 11px',
                borderRadius: 'var(--radius-full)',
                border: '1px solid var(--border-default)',
                backgroundColor: 'transparent',
                color: 'var(--text-secondary)',
                fontSize: '0.72rem',
                cursor: 'pointer',
                transition: 'all 0.12s',
                fontWeight: 500,
              }}
              onMouseEnter={e => { e.currentTarget.style.borderColor = 'var(--accent-primary)'; e.currentTarget.style.color = 'var(--accent-primary)'; e.currentTarget.style.backgroundColor = 'color-mix(in srgb, var(--accent-primary) 8%, transparent)'; }}
              onMouseLeave={e => { e.currentTarget.style.borderColor = 'var(--border-default)'; e.currentTarget.style.color = 'var(--text-secondary)'; e.currentTarget.style.backgroundColor = 'transparent'; }}
            >
              {t.label}
            </button>
          ))}
        </div>
      )}

      {/* ── Visual mode ──────────────────────────────────────────────── */}
      {mode === 'visual' && (
        <>
          {nodes.length === 0 ? (
            /* Beautiful empty state */
            <div style={{
              padding: '44px 24px', textAlign: 'center',
              border: '1px dashed var(--border-default)',
              borderRadius: 'var(--radius-lg)',
              marginBottom: 12,
              backgroundColor: 'var(--bg-primary)',
              animation: 'fadeIn 0.2s ease',
            }}>
              <div style={{
                width: 52, height: 52, borderRadius: 14,
                backgroundColor: 'var(--bg-tertiary)',
                border: '1px solid var(--border-default)',
                display: 'flex', alignItems: 'center', justifyContent: 'center',
                fontSize: 24, margin: '0 auto 14px',
              }}>📄</div>
              <div style={{ fontSize: '0.9rem', fontWeight: 700, color: 'var(--text-primary)', marginBottom: 6 }}>
                No fields yet
              </div>
              <div style={{ fontSize: '0.78rem', color: 'var(--text-secondary)', marginBottom: 14, lineHeight: 1.5 }}>
                Pick a template above to get started quickly,<br />or add your first field below.
              </div>
              <button
                onClick={() => setNodes(p => [...p, emptyNode('')])}
                style={{
                  padding: '7px 18px',
                  borderRadius: 'var(--radius-md)',
                  border: '1px solid var(--border-default)',
                  backgroundColor: 'var(--bg-secondary)',
                  color: 'var(--text-secondary)',
                  fontSize: '0.78rem', cursor: 'pointer',
                  fontWeight: 500,
                  transition: 'all 0.12s',
                }}
                onMouseEnter={e => { e.currentTarget.style.borderColor = 'var(--accent-primary)'; e.currentTarget.style.color = 'var(--accent-primary)'; }}
                onMouseLeave={e => { e.currentTarget.style.borderColor = 'var(--border-default)'; e.currentTarget.style.color = 'var(--text-secondary)'; }}
              >
                + Add First Field
              </button>
            </div>
          ) : (
            <div style={{ marginBottom: 8 }}>
              {nodes.map((node, i) => (
                <FieldRow
                  key={node.id}
                  node={node}
                  isArrayItem={false}
                  index={i}
                  isFirst={i === 0}
                  isLast={i === nodes.length - 1}
                  depth={0}
                />
              ))}
            </div>
          )}

          <button
            onClick={() => setNodes(p => [...p, emptyNode('')])}
            style={{
              width: '100%', padding: '10px',
              borderRadius: 'var(--radius-md)',
              border: '1px dashed var(--border-default)',
              backgroundColor: 'transparent',
              color: 'var(--text-secondary)',
              fontSize: '0.8rem', cursor: 'pointer',
              transition: 'all 0.15s',
              fontWeight: 500,
              display: 'flex', alignItems: 'center', justifyContent: 'center', gap: 6,
              letterSpacing: '0.01em',
            }}
            onMouseEnter={e => {
              e.currentTarget.style.borderColor = 'var(--accent-primary)';
              e.currentTarget.style.color = 'var(--accent-primary)';
              e.currentTarget.style.backgroundColor = 'color-mix(in srgb, var(--accent-primary) 8%, transparent)';
            }}
            onMouseLeave={e => {
              e.currentTarget.style.borderColor = 'var(--border-default)';
              e.currentTarget.style.color = 'var(--text-secondary)';
              e.currentTarget.style.backgroundColor = 'transparent';
            }}
          >
            <svg width="14" height="14" viewBox="0 0 14 14" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round">
              <line x1="7" y1="2" x2="7" y2="12"/><line x1="2" y1="7" x2="12" y2="7"/>
            </svg>
            Add Field
          </button>

          {errors && (
            <div style={{ marginTop: 10, padding: '9px 14px', borderRadius: 'var(--radius-md)', backgroundColor: '#ef44440d', border: '1px solid #ef444430', display: 'flex', alignItems: 'center', gap: 9, animation: 'fadeIn 0.15s ease' }}>
              <span style={{ color: 'var(--error)', fontSize: '1rem', flexShrink: 0 }}>⚠</span>
              <div>
                <div style={{ fontSize: '0.78rem', color: 'var(--error)', fontWeight: 600 }}>Field errors detected</div>
                <div style={{ fontSize: '0.7rem', color: 'var(--error)', opacity: 0.75 }}>Fix the highlighted fields before saving.</div>
              </div>
            </div>
          )}
        </>
      )}

      {/* ── Raw JSON mode ────────────────────────────────────────────── */}
      {mode === 'json' && (
        <div>
          <textarea
            value={jsonText}
            onChange={e => { setJsonText(e.target.value); setJsonErr(''); }}
            style={{
              width: '100%', minHeight: 200, padding: 14,
              borderRadius: 'var(--radius-md)',
              border: `1px solid ${jsonErr ? 'var(--error)' : 'var(--border-default)'}`,
              backgroundColor: 'var(--bg-primary)',
              color: 'var(--text-primary)',
              fontSize: '0.82rem', fontFamily: 'monospace',
              outline: 'none', resize: 'vertical', boxSizing: 'border-box',
              lineHeight: 1.6,
            }}
          />
          {jsonErr && <p style={{ fontSize: '0.78rem', color: 'var(--error)', margin: '4px 0 0' }}>{jsonErr}</p>}
          <div style={{ display: 'flex', gap: 8, marginTop: 10 }}>
            <button onClick={applyJsonMode} style={btnStyle('primary')}>
              ← Apply as Visual Builder
            </button>
            <span style={{ fontSize: '0.68rem', color: 'var(--text-tertiary)', alignSelf: 'center' }}>
              Converts JSON into the visual builder
            </span>
          </div>
        </div>
      )}

      {/* ── JSON Preview panel ───────────────────────────────────────── */}
      {showPreview && mode === 'visual' && (
        <div style={{ marginTop: 14, borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', overflow: 'hidden' }}>
          <div style={{
            display: 'flex', alignItems: 'center', justifyContent: 'space-between',
            padding: '8px 14px',
            borderBottom: '1px solid var(--border-default)',
            backgroundColor: 'var(--bg-tertiary)',
          }}>
            <span style={{ fontSize: '0.75rem', color: 'var(--text-secondary)', fontWeight: 600 }}>
              JSON Preview <span style={{ fontWeight: 400, color: 'var(--text-tertiary)' }}>· auto-updates</span>
            </span>
            <button
              onClick={() => { navigator.clipboard.writeText(pretty); setPreviewCopied(true); setTimeout(() => setPreviewCopied(false), 1500); }}
              style={{ padding: '3px 10px', borderRadius: 'var(--radius-sm)', border: '1px solid var(--border-default)', backgroundColor: 'transparent', color: 'var(--text-secondary)', fontSize: '0.7rem', cursor: 'pointer' }}
            >
              {previewCopied ? '✓ Copied' : '⎘ Copy'}
            </button>
          </div>
          <pre style={{
            margin: 0, padding: '14px 16px',
            fontSize: '0.78rem', fontFamily: 'monospace',
            color: 'var(--text-secondary)',
            overflowX: 'auto', maxHeight: 220,
            userSelect: 'text', lineHeight: 1.65,
          }}>
            {pretty}
          </pre>
        </div>
      )}

      {showImport && <ImportModal onImport={importJson} onClose={() => setShowImport(false)} />}
    </BuilderCtx.Provider>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// CreateDocumentModal — Task 1 & 9: returns new doc, success animation
// ─────────────────────────────────────────────────────────────────────────────

function CreateDocumentModal({
  projectId, collection, initialData, onCreated, onClose,
}: {
  projectId: string;
  collection: string;
  initialData?: Record<string, unknown>;
  onCreated: (doc: Document) => void;
  onClose: () => void;
}) {
  const [docId, setDocId] = useState('');
  const [data, setData] = useState<Record<string, unknown>>(initialData ?? {});
  const [saving, setSaving] = useState(false);
  const [saved,  setSaved]  = useState(false);
  const [err, setErr] = useState<string | null>(null);

  const submit = async () => {
    setSaving(true);
    setErr(null);
    try {
      const doc = await databaseService.createDocument(projectId, collection, {
        doc_id: docId.trim() || undefined,
        data,
      });
      setSaved(true);
      setTimeout(() => onCreated(doc), 650);
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Failed to create document');
      setSaving(false);
    }
  };

  return (
    <div style={{
      position: 'fixed', inset: 0, zIndex: 1000,
      backgroundColor: 'rgba(0,0,0,0.6)',
      display: 'flex', alignItems: 'center', justifyContent: 'center',
      padding: 20,
    }}>
      <div className="db-modal-inner" style={{
        backgroundColor: 'var(--bg-secondary)',
        borderRadius: 'var(--radius-xl)',
        width: 720, maxWidth: '100%',
        maxHeight: 'calc(100vh - 80px)',
        display: 'flex', flexDirection: 'column',
        border: '1px solid var(--border-default)',
        boxShadow: '0 28px 72px rgba(0,0,0,0.3)',
        overflow: 'hidden',
      }}>
        {/* Header */}
        <div style={{ padding: '24px 28px 0', flexShrink: 0 }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 20 }}>
            <div>
              <div style={{ display: 'flex', alignItems: 'center', gap: 10, marginBottom: 4 }}>
                <div style={{ width: 8, height: 8, borderRadius: '50%', backgroundColor: 'var(--accent-primary)', flexShrink: 0 }} />
                <h3 style={{ margin: 0, fontSize: '1.05rem', fontWeight: 700, color: 'var(--text-primary)' }}>
                  Add Document
                </h3>
              </div>
              <p style={{ margin: '0 0 0 18px', fontSize: '0.75rem', color: 'var(--text-tertiary)', fontFamily: 'monospace' }}>
                {collection}
              </p>
            </div>
            <button
              onClick={onClose}
              style={{
                width: 30, height: 30, border: 'none', background: 'none',
                cursor: 'pointer', color: 'var(--text-tertiary)',
                fontSize: '1rem', display: 'flex', alignItems: 'center', justifyContent: 'center',
                borderRadius: 'var(--radius-sm)',
                transition: 'background-color 0.1s, color 0.1s',
              }}
              onMouseEnter={e => { e.currentTarget.style.backgroundColor = 'var(--bg-overlay)'; e.currentTarget.style.color = 'var(--text-primary)'; }}
              onMouseLeave={e => { e.currentTarget.style.backgroundColor = 'transparent'; e.currentTarget.style.color = 'var(--text-tertiary)'; }}
            >✕</button>
          </div>

          <DocIdSection value={docId} onChange={setDocId} />

          <div style={{ borderBottom: '1px solid var(--border-default)', marginBottom: 16 }}>
            <span style={{ display: 'inline-block', marginBottom: 12, fontSize: '0.75rem', fontWeight: 700, color: 'var(--text-secondary)', textTransform: 'uppercase', letterSpacing: '0.05em' }}>
              Document Fields
            </span>
          </div>
        </div>

        {/* Scrollable builder */}
        <div style={{ flex: 1, overflow: 'auto', padding: '0 28px 8px' }}>
          <VisualDocumentBuilder initialData={initialData} onChange={setData} />
        </div>

        {/* Footer */}
        <div style={{ padding: '14px 28px 22px', borderTop: '1px solid var(--border-default)', flexShrink: 0 }}>
          {err && (
            <div style={{ marginBottom: 12, padding: '8px 12px', borderRadius: 'var(--radius-md)', backgroundColor: '#ef44440d', border: '1px solid #ef444430', color: 'var(--error)', fontSize: '0.78rem' }}>
              {err}
            </div>
          )}

          {/* Success animation */}
          {saved ? (
            <div style={{
              display: 'flex', alignItems: 'center', gap: 12,
              padding: '12px 18px', borderRadius: 'var(--radius-md)',
              backgroundColor: '#22c55e12', border: '1px solid #22c55e35',
              animation: 'fadeIn 0.2s ease',
            }}>
              <div style={{
                width: 32, height: 32, borderRadius: '50%',
                backgroundColor: '#22c55e20',
                border: '2px solid #22c55e',
                display: 'flex', alignItems: 'center', justifyContent: 'center',
                flexShrink: 0,
              }}>
                <svg width="14" height="14" viewBox="0 0 14 14" fill="none" stroke="#22c55e" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round">
                  <polyline points="2 7 6 11 12 3"/>
                </svg>
              </div>
              <div>
                <div style={{ fontSize: '0.85rem', color: '#22c55e', fontWeight: 700 }}>Document created!</div>
                <div style={{ fontSize: '0.72rem', color: '#22c55e', opacity: 0.75 }}>Opening inspector…</div>
              </div>
            </div>
          ) : (
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
              <button style={btnStyle('ghost')} onClick={onClose}>Cancel</button>
              <button style={btnStyle('primary')} onClick={submit} disabled={saving}>
                {saving ? 'Creating…' : 'Add Document'}
              </button>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// EditDocumentModal — returns updated doc
// ─────────────────────────────────────────────────────────────────────────────

function EditDocumentModal({
  projectId, collection, doc, onSaved, onClose,
}: {
  projectId: string;
  collection: string;
  doc: Document;
  onSaved: (doc: Document) => void;
  onClose: () => void;
}) {
  const [data, setData] = useState<Record<string, unknown>>(doc.data as Record<string, unknown>);
  const [saving, setSaving] = useState(false);
  const [saved,  setSaved]  = useState(false);
  const [err, setErr] = useState<string | null>(null);

  const submit = async () => {
    setSaving(true);
    setErr(null);
    try {
      const updated = await databaseService.updateDocument(projectId, collection, doc.doc_id, { data });
      setSaved(true);
      setTimeout(() => onSaved(updated), 600);
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Failed to update document');
      setSaving(false);
    }
  };

  return (
    <div style={{
      position: 'fixed', inset: 0, zIndex: 1000,
      backgroundColor: 'rgba(0,0,0,0.6)',
      display: 'flex', alignItems: 'center', justifyContent: 'center',
      padding: 20,
    }}>
      <div style={{
        backgroundColor: 'var(--bg-secondary)',
        borderRadius: 'var(--radius-xl)',
        width: 720, maxWidth: '100%',
        maxHeight: 'calc(100vh - 80px)',
        display: 'flex', flexDirection: 'column',
        border: '1px solid var(--border-default)',
        boxShadow: '0 28px 72px rgba(0,0,0,0.25)',
        overflow: 'hidden',
      }}>
        <div style={{ padding: '24px 28px 0', flexShrink: 0 }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 20 }}>
            <div>
              <h3 style={{ margin: 0, fontSize: '1.05rem', fontWeight: 700, color: 'var(--text-primary)' }}>
                Edit Document
              </h3>
              <p style={{ margin: '4px 0 0', fontSize: '0.75rem', color: 'var(--text-tertiary)', fontFamily: 'monospace' }}>
                {doc.path}
              </p>
            </div>
            <button
              onClick={onClose}
              style={{ width: 30, height: 30, border: 'none', background: 'none', cursor: 'pointer', color: 'var(--text-tertiary)', fontSize: '1rem', display: 'flex', alignItems: 'center', justifyContent: 'center', borderRadius: 'var(--radius-sm)' }}
            >✕</button>
          </div>
          <div style={{ borderBottom: '1px solid var(--border-default)', marginBottom: 16 }}>
            <span style={{ display: 'inline-block', marginBottom: 12, fontSize: '0.75rem', fontWeight: 700, color: 'var(--text-secondary)', textTransform: 'uppercase', letterSpacing: '0.05em' }}>
              Document Fields
            </span>
          </div>
        </div>

        <div style={{ flex: 1, overflow: 'auto', padding: '0 28px 8px' }}>
          <VisualDocumentBuilder initialData={doc.data as Record<string, unknown>} onChange={setData} />
        </div>

        <div style={{ padding: '14px 28px 22px', borderTop: '1px solid var(--border-default)', flexShrink: 0 }}>
          {err && (
            <div style={{ marginBottom: 12, padding: '8px 12px', borderRadius: 'var(--radius-md)', backgroundColor: '#ef44440d', border: '1px solid #ef444430', color: 'var(--error)', fontSize: '0.78rem' }}>
              {err}
            </div>
          )}
          {saved ? (
            <div style={{ display: 'flex', alignItems: 'center', gap: 10, padding: '10px 16px', borderRadius: 'var(--radius-md)', backgroundColor: '#22c55e15', border: '1px solid #22c55e40' }}>
              <span style={{ fontSize: '1.1rem' }}>✓</span>
              <span style={{ fontSize: '0.85rem', color: '#22c55e', fontWeight: 600 }}>Document updated!</span>
            </div>
          ) : (
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
              <button style={btnStyle('ghost')} onClick={onClose}>Cancel</button>
              <button style={btnStyle('primary')} onClick={submit} disabled={saving}>
                {saving ? 'Saving…' : 'Save Changes'}
              </button>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// VersionHistoryModal — timeline of a document's past versions, with a
// side-by-side diff between any two snapshots (including the live current
// version) and one-click restore. Backend: GET .../documents/:docId/history
// and POST .../history/:version/restore (both already existed; the restore
// endpoint's server-side instrumentation — audit log, realtime event, and
// recording the restore itself as a new history entry — was fixed
// alongside this so the timeline stays accurate after a restore).
// ─────────────────────────────────────────────────────────────────────────────

type DiffSide =
  | { kind: 'current' }
  | { kind: 'history'; entry: DocumentHistory };

function diffSideLabel(side: DiffSide): string {
  return side.kind === 'current' ? 'Current' : `v${side.entry.version}`;
}

function diffSideData(side: DiffSide, doc: Document): DocumentData {
  return side.kind === 'current' ? doc.data : side.entry.data;
}

interface DiffRow {
  key: string;
  status: 'added' | 'removed' | 'changed' | 'unchanged';
  before?: unknown;
  after?: unknown;
}

function computeDiff(before: DocumentData, after: DocumentData): DiffRow[] {
  const keys = Array.from(new Set([...Object.keys(before), ...Object.keys(after)])).sort();
  return keys.map((key): DiffRow => {
    const hasBefore = Object.prototype.hasOwnProperty.call(before, key);
    const hasAfter = Object.prototype.hasOwnProperty.call(after, key);
    if (!hasBefore && hasAfter) return { key, status: 'added', after: after[key] };
    if (hasBefore && !hasAfter) return { key, status: 'removed', before: before[key] };
    const same = JSON.stringify(before[key]) === JSON.stringify(after[key]);
    return same
      ? { key, status: 'unchanged', before: before[key], after: after[key] }
      : { key, status: 'changed', before: before[key], after: after[key] };
  });
}

function formatDiffValue(v: unknown): string {
  if (v === undefined) return '—';
  if (typeof v === 'string') return v;
  return JSON.stringify(v, null, 2);
}

const operationBadgeColor: Record<DocumentHistory['operation'], string> = {
  create: '#22c55e',
  update: '#3b82f6',
  delete: '#ef4444',
  restore: '#f59e0b',
};

function VersionHistoryModal({
  projectId, collection, doc, onRestored, onClose,
}: {
  projectId: string;
  collection: string;
  doc: Document;
  onRestored: (doc: Document) => void;
  onClose: () => void;
}) {
  const [history, setHistory] = useState<DocumentHistory[]>([]);
  const [loading, setLoading] = useState(true);
  const [err, setErr] = useState<string | null>(null);
  const [confirmingVersion, setConfirmingVersion] = useState<number | null>(null);
  const [restoringVersion, setRestoringVersion] = useState<number | null>(null);
  const [restoreErr, setRestoreErr] = useState<string | null>(null);

  const currentSide: DiffSide = { kind: 'current' };
  const [compareLeft, setCompareLeft] = useState<DiffSide>(currentSide);
  const [compareRight, setCompareRight] = useState<DiffSide | null>(null);

  const loadHistory = useCallback(() => {
    let cancelled = false;
    setLoading(true);
    setErr(null);
    databaseService.getDocumentHistory(projectId, collection, doc.doc_id)
      .then(h => {
        if (cancelled) return;
        setHistory(h);
        // Default the comparison to "most recent snapshot vs current" so a
        // diff renders immediately without the user having to pick anything.
        if (h.length > 0) setCompareRight({ kind: 'history', entry: h[0] });
      })
      .catch(e => { if (!cancelled) setErr(e instanceof Error ? e.message : 'Failed to load version history'); })
      .finally(() => { if (!cancelled) setLoading(false); });
    return () => { cancelled = true; };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [projectId, collection, doc.doc_id]);

  useEffect(() => loadHistory(), [loadHistory]);

  const restore = async (version: number) => {
    setRestoringVersion(version);
    setRestoreErr(null);
    try {
      const updated = await databaseService.restoreDocumentVersion(projectId, collection, doc.doc_id, version);
      onRestored(updated);
      // The restore itself is now recorded as a new history entry
      // server-side (see document_service.go's RestoreVersion) — refetch so
      // the timeline shows it immediately instead of only after reopening.
      loadHistory();
    } catch (e) {
      setRestoreErr(e instanceof Error ? e.message : 'Failed to restore version');
    } finally {
      setRestoringVersion(null);
      setConfirmingVersion(null);
    }
  };

  const diffRows = compareRight ? computeDiff(diffSideData(compareLeft, doc), diffSideData(compareRight, doc)) : [];
  const changedCount = diffRows.filter(r => r.status !== 'unchanged').length;

  const allEntries: DiffSide[] = [currentSide, ...history.map((entry): DiffSide => ({ kind: 'history', entry }))];

  const sideKey = (s: DiffSide) => s.kind === 'current' ? 'current' : `v${s.entry.version}-${s.entry.created_at}`;

  return (
    <div style={{
      position: 'fixed', inset: 0, zIndex: 1000,
      backgroundColor: 'rgba(0,0,0,0.6)',
      display: 'flex', alignItems: 'center', justifyContent: 'center',
      padding: 20,
    }}>
      <div style={{
        backgroundColor: 'var(--bg-secondary)',
        borderRadius: 'var(--radius-xl)',
        width: 920, maxWidth: '100%',
        maxHeight: 'calc(100vh - 80px)',
        display: 'flex', flexDirection: 'column',
        border: '1px solid var(--border-default)',
        boxShadow: '0 28px 72px rgba(0,0,0,0.25)',
        overflow: 'hidden',
      }}>
        <div style={{ padding: '24px 28px 0', flexShrink: 0 }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 20 }}>
            <div>
              <h3 style={{ margin: 0, fontSize: '1.05rem', fontWeight: 700, color: 'var(--text-primary)' }}>
                Version History
              </h3>
              <p style={{ margin: '4px 0 0', fontSize: '0.75rem', color: 'var(--text-tertiary)', fontFamily: 'monospace' }}>
                {doc.path}
              </p>
            </div>
            <button
              onClick={onClose}
              style={{ width: 30, height: 30, border: 'none', background: 'none', cursor: 'pointer', color: 'var(--text-tertiary)', fontSize: '1rem', display: 'flex', alignItems: 'center', justifyContent: 'center', borderRadius: 'var(--radius-sm)' }}
            >✕</button>
          </div>
        </div>

        <div style={{ flex: 1, overflow: 'hidden', display: 'flex', minHeight: 0 }}>
          {/* ── Timeline ─────────────────────────────────────────────── */}
          <div style={{ width: 300, flexShrink: 0, borderRight: '1px solid var(--border-default)', overflow: 'auto', padding: '4px 12px 16px' }}>
            {loading ? (
              <div style={{ padding: 20, textAlign: 'center', color: 'var(--text-tertiary)', fontSize: '0.8rem' }}>Loading history…</div>
            ) : err ? (
              <div style={{ margin: 12, padding: '8px 12px', borderRadius: 'var(--radius-md)', backgroundColor: '#ef44440d', border: '1px solid #ef444430', color: 'var(--error)', fontSize: '0.78rem' }}>{err}</div>
            ) : history.length === 0 ? (
              <div style={{ padding: '24px 8px', textAlign: 'center', color: 'var(--text-tertiary)', fontSize: '0.78rem', lineHeight: 1.6 }}>
                No prior versions recorded yet.<br />
                This appears either because the document hasn't changed since it was created, or because Version History is turned off in Database Settings.
              </div>
            ) : (
              allEntries.map(side => {
                const isCurrent = side.kind === 'current';
                const entry = side.kind === 'history' ? side.entry : null;
                const isLeft = sideKey(side) === sideKey(compareLeft);
                const isRight = compareRight ? sideKey(side) === sideKey(compareRight) : false;
                return (
                  <div
                    key={sideKey(side)}
                    style={{
                      padding: '10px 12px', marginBottom: 6, borderRadius: 'var(--radius-md)',
                      border: `1px solid ${isLeft || isRight ? 'var(--accent-primary)' : 'var(--border-default)'}`,
                      backgroundColor: isLeft || isRight ? 'var(--bg-overlay)' : 'transparent',
                    }}
                  >
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 4 }}>
                      <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                        <span style={{
                          fontSize: '0.68rem', fontWeight: 700, padding: '2px 7px', borderRadius: 999,
                          color: isCurrent ? 'var(--accent-primary)' : operationBadgeColor[entry!.operation],
                          backgroundColor: isCurrent ? 'var(--bg-overlay)' : `${operationBadgeColor[entry!.operation]}18`,
                        }}>
                          {isCurrent ? 'CURRENT' : entry!.operation.toUpperCase()}
                        </span>
                        <span style={{ fontSize: '0.78rem', fontWeight: 600, color: 'var(--text-primary)' }}>
                          v{isCurrent ? doc.version : entry!.version}
                        </span>
                      </div>
                    </div>
                    <div style={{ fontSize: '0.7rem', color: 'var(--text-tertiary)', marginBottom: 8 }}>
                      {fmtRelTime(isCurrent ? doc.updated_at : entry!.created_at)}
                      {(isCurrent ? doc.updated_by : entry!.changed_by) && (
                        <> · {isCurrent ? doc.updated_by : entry!.changed_by}</>
                      )}
                    </div>
                    <div style={{ display: 'flex', gap: 5 }}>
                      <button
                        onClick={() => setCompareLeft(side)}
                        disabled={isLeft}
                        style={{ ...btnStyle('ghost'), fontSize: '0.66rem', padding: '3px 8px', opacity: isLeft ? 0.5 : 1 }}
                      >Set as A</button>
                      <button
                        onClick={() => setCompareRight(side)}
                        disabled={isRight}
                        style={{ ...btnStyle('ghost'), fontSize: '0.66rem', padding: '3px 8px', opacity: isRight ? 0.5 : 1 }}
                      >Set as B</button>
                      {!isCurrent && (
                        confirmingVersion === entry!.version ? (
                          <>
                            <button
                              onClick={() => restore(entry!.version)}
                              disabled={restoringVersion === entry!.version}
                              style={{ ...btnStyle('primary'), fontSize: '0.66rem', padding: '3px 8px' }}
                            >{restoringVersion === entry!.version ? 'Restoring…' : 'Confirm'}</button>
                            <button
                              onClick={() => setConfirmingVersion(null)}
                              style={{ ...btnStyle('ghost'), fontSize: '0.66rem', padding: '3px 8px' }}
                            >Cancel</button>
                          </>
                        ) : (
                          <button
                            onClick={() => setConfirmingVersion(entry!.version)}
                            style={{ ...btnStyle('ghost'), fontSize: '0.66rem', padding: '3px 8px' }}
                          >Restore</button>
                        )
                      )}
                    </div>
                  </div>
                );
              })
            )}
          </div>

          {/* ── Diff panel ───────────────────────────────────────────── */}
          <div style={{ flex: 1, overflow: 'auto', padding: '16px 24px' }}>
            {restoreErr && (
              <div style={{ marginBottom: 14, padding: '8px 12px', borderRadius: 'var(--radius-md)', backgroundColor: '#ef44440d', border: '1px solid #ef444430', color: 'var(--error)', fontSize: '0.78rem' }}>
                {restoreErr}
              </div>
            )}
            {!compareRight ? (
              <div style={{ color: 'var(--text-tertiary)', fontSize: '0.82rem', textAlign: 'center', marginTop: 40 }}>
                Select two versions from the timeline (A and B) to compare them.
              </div>
            ) : (
              <>
                <div style={{ display: 'flex', alignItems: 'center', gap: 10, marginBottom: 16 }}>
                  <span style={{ fontSize: '0.85rem', fontWeight: 700, color: 'var(--text-primary)' }}>
                    {diffSideLabel(compareLeft)} → {diffSideLabel(compareRight)}
                  </span>
                  <span style={{ fontSize: '0.72rem', color: 'var(--text-tertiary)' }}>
                    {changedCount === 0 ? 'No differences' : `${changedCount} field${changedCount === 1 ? '' : 's'} differ`}
                  </span>
                </div>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                  {diffRows.map(row => (
                    <div
                      key={row.key}
                      style={{
                        borderRadius: 'var(--radius-md)',
                        border: '1px solid var(--border-default)',
                        borderLeft: `3px solid ${
                          row.status === 'added' ? '#22c55e' :
                          row.status === 'removed' ? '#ef4444' :
                          row.status === 'changed' ? '#f59e0b' : 'var(--border-default)'
                        }`,
                        padding: '10px 14px',
                        opacity: row.status === 'unchanged' ? 0.55 : 1,
                      }}
                    >
                      <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: row.status === 'unchanged' ? 0 : 6 }}>
                        <span style={{ fontFamily: 'monospace', fontSize: '0.8rem', fontWeight: 700, color: 'var(--text-primary)' }}>{row.key}</span>
                        <span style={{ fontSize: '0.65rem', fontWeight: 700, color: 'var(--text-tertiary)', textTransform: 'uppercase' }}>{row.status}</span>
                      </div>
                      {row.status !== 'unchanged' && (
                        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10 }}>
                          <pre style={{ margin: 0, fontSize: '0.74rem', color: row.status === 'added' ? 'var(--text-tertiary)' : '#ef4444', whiteSpace: 'pre-wrap', wordBreak: 'break-word' }}>
                            {row.status === 'added' ? '(not present)' : formatDiffValue(row.before)}
                          </pre>
                          <pre style={{ margin: 0, fontSize: '0.74rem', color: row.status === 'removed' ? 'var(--text-tertiary)' : '#22c55e', whiteSpace: 'pre-wrap', wordBreak: 'break-word' }}>
                            {row.status === 'removed' ? '(removed)' : formatDiffValue(row.after)}
                          </pre>
                        </div>
                      )}
                    </div>
                  ))}
                </div>
              </>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// CreateCollectionModal
// ─────────────────────────────────────────────────────────────────────────────

function CreateCollectionModal({ projectId, onCreated, onClose }: {
  projectId: string; onCreated: () => void; onClose: () => void;
}) {
  const [name, setName] = useState('');
  const [saving, setSaving] = useState(false);
  const [err, setErr] = useState<string | null>(null);

  const submit = async () => {
    if (!name.trim()) { setErr('Name is required'); return; }
    setSaving(true); setErr(null);
    try {
      await databaseService.createCollection(projectId, { name: name.trim() });
      onCreated(); onClose();
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Failed to create collection');
    } finally { setSaving(false); }
  };

  return (
    <div style={{ position: 'fixed', inset: 0, zIndex: 1000, backgroundColor: 'rgba(0,0,0,0.6)', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
      <div style={{ backgroundColor: 'var(--bg-secondary)', borderRadius: 'var(--radius-xl)', padding: 30, width: 430, border: '1px solid var(--border-default)', boxShadow: '0 20px 60px rgba(0,0,0,0.2)' }}>
        <h3 style={{ margin: '0 0 22px', fontSize: '1rem', fontWeight: 700, color: 'var(--text-primary)' }}>New Collection</h3>
        <label style={{ display: 'block', fontSize: '0.78rem', color: 'var(--text-secondary)', fontWeight: 600, marginBottom: 6 }}>Collection Name</label>
        <input
          style={{ ...inputStyle, marginBottom: 20 }}
          placeholder="e.g. users"
          value={name}
          onChange={e => setName(e.target.value)}
          onKeyDown={e => e.key === 'Enter' && submit()}
          autoFocus
        />
        {err && <p style={{ color: 'var(--error)', fontSize: '0.78rem', marginBottom: 14 }}>{err}</p>}
        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
          <button style={btnStyle('ghost')} onClick={onClose}>Cancel</button>
          <button style={btnStyle('primary')} onClick={submit} disabled={saving}>{saving ? 'Creating…' : 'Create'}</button>
        </div>
      </div>
    </div>
  );
}

function DeleteCollectionModal({ collection, projectId, onDeleted, onClose }: {
  collection: Collection; projectId: string; onDeleted: () => void; onClose: () => void;
}) {
  const [confirmation, setConfirmation] = useState('');
  const [deleting, setDeleting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const submit = async () => {
    if (deleting || confirmation !== collection.name) return;
    setDeleting(true);
    setError(null);
    try {
      await databaseService.deleteCollection(projectId, collection.path, confirmation);
      onDeleted();
    } catch (e) {
      const responseError = (e as { response?: { data?: { error?: { message?: string } } } })?.response?.data?.error?.message;
      setError(responseError || (e instanceof Error ? e.message : 'Failed to delete collection'));
      setDeleting(false);
    }
  };
  return (
    <div style={{ position: 'fixed', inset: 0, zIndex: 1000, backgroundColor: 'rgba(0,0,0,0.6)', display: 'flex', alignItems: 'center', justifyContent: 'center', padding: 20 }}>
      <div role="dialog" aria-modal="true" aria-labelledby="delete-collection-title" style={{ backgroundColor: 'var(--bg-secondary)', borderRadius: 'var(--radius-xl)', padding: 30, width: 460, maxWidth: '100%', border: '1px solid var(--border-default)' }}>
        <h3 id="delete-collection-title" style={{ marginTop: 0 }}>Delete collection</h3>
        <p>This permanently deletes the entire collection <strong>{collection.name}</strong>, all its documents, subcollections and document history. This cannot be undone.</p>
        <p style={{ fontFamily: 'monospace', overflowWrap: 'anywhere' }}>{collection.path}</p>
        <label htmlFor="delete-collection-confirmation">Type the exact collection name: <strong>{collection.name}</strong></label>
        <input id="delete-collection-confirmation" autoFocus autoComplete="off" value={confirmation} disabled={deleting} onChange={e => setConfirmation(e.target.value)} style={{ ...inputStyle, marginTop: 8 }} />
        {error && <p role="alert" style={{ color: 'var(--error)' }}>{error} Deletion was not confirmed. Refresh before retrying if the connection was interrupted.</p>}
        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8, marginTop: 20 }}>
          <button style={btnStyle('ghost')} disabled={deleting} onClick={onClose}>Cancel</button>
          <button style={btnStyle('danger')} disabled={deleting || confirmation !== collection.name} onClick={submit}>{deleting ? 'Deleting collection…' : 'Permanently delete collection'}</button>
        </div>
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// DocViewer — Task 11: full tree with search, expand/collapse, copy
// ─────────────────────────────────────────────────────────────────────────────

function DocViewerRow({
  k, v, depth, expandAll, parentPath,
}: {
  k: string; v: unknown; depth: number; expandAll: boolean | null; parentPath: string;
}) {
  const isObj = v !== null && typeof v === 'object' && !Array.isArray(v);
  const isArr = Array.isArray(v);
  const hasChildren = isObj || isArr;
  const [expanded, setExpanded] = useState(depth < 2);
  const [copiedVal, setCopiedVal] = useState(false);
  const [copiedPath, setCopiedPath] = useState(false);
  const [hovered, setHovered] = useState(false);

  const myPath = parentPath ? `${parentPath}.${k}` : k;

  useEffect(() => {
    if (expandAll !== null) setExpanded(expandAll);
  }, [expandAll]);

  const copyValue = () => {
    navigator.clipboard.writeText(JSON.stringify(v, null, 2));
    setCopiedVal(true);
    setTimeout(() => setCopiedVal(false), 1500);
  };

  const copyPath = () => {
    navigator.clipboard.writeText(myPath);
    setCopiedPath(true);
    setTimeout(() => setCopiedPath(false), 1500);
  };

  const renderValue = (val: unknown): React.ReactNode => {
    if (val === null) return <span style={{ color: '#6b7280', fontStyle: 'italic' }}>null</span>;
    if (typeof val === 'boolean') return <span style={{ color: '#8b5cf6', fontWeight: 600 }}>{String(val)}</span>;
    if (typeof val === 'number') return <span style={{ color: '#f59e0b', fontWeight: 600 }}>{String(val)}</span>;
    if (typeof val === 'string') return <span style={{ color: '#22c55e' }}>&quot;{val}&quot;</span>;
    if (Array.isArray(val)) return <span style={{ color: '#ec4899' }}>[{val.length} items]</span>;
    if (typeof val === 'object') return <span style={{ color: '#f97316' }}>{`{${Object.keys(val as object).length} fields}`}</span>;
    return <span>{String(val)}</span>;
  };

  const iconBtn: React.CSSProperties = {
    padding: '1px 7px', border: '1px solid var(--border-default)',
    borderRadius: 3, backgroundColor: 'var(--bg-overlay)',
    color: 'var(--text-tertiary)', fontSize: '0.6rem',
    cursor: 'pointer', transition: 'all 0.1s',
  };

  return (
    <div style={{ marginLeft: depth * 18, position: 'relative' }}>
      {depth > 0 && (
        <div style={{ position: 'absolute', left: -10, top: 0, bottom: 0, width: 1, backgroundColor: 'var(--border-default)' }} />
      )}

      <div
        onMouseEnter={() => setHovered(true)}
        onMouseLeave={() => setHovered(false)}
        style={{
          display: 'flex', alignItems: 'baseline', gap: 8,
          padding: '4px 6px', borderRadius: 'var(--radius-sm)',
          cursor: hasChildren ? 'pointer' : 'default',
          backgroundColor: hovered ? 'var(--bg-overlay)' : 'transparent',
          transition: 'background-color 0.1s',
        }}
        onClick={() => hasChildren && setExpanded(e => !e)}
      >
        {hasChildren ? (
          <span style={{ fontSize: '0.6rem', color: 'var(--text-tertiary)', userSelect: 'none', flexShrink: 0 }}>
            {expanded ? '▼' : '▶'}
          </span>
        ) : (
          <span style={{ width: 10, flexShrink: 0 }} />
        )}

        <span style={{ color: '#60a5fa', fontSize: '0.82rem', fontFamily: 'monospace', fontWeight: 500, flexShrink: 0 }}>{k}</span>
        <span style={{ color: 'var(--text-tertiary)', fontSize: '0.82rem' }}>:</span>

        {(!expanded || !hasChildren) && (
          <span style={{ fontSize: '0.82rem', fontFamily: 'monospace' }}>{renderValue(v)}</span>
        )}

        {/* Hover actions */}
        {hovered && (
          <div
            style={{ display: 'flex', gap: 4, marginLeft: 'auto', alignItems: 'center' }}
            onClick={e => e.stopPropagation()}
          >
            <button
              onClick={copyValue}
              style={iconBtn}
              title="Copy value"
            >
              {copiedVal ? '✓ val' : '⎘ val'}
            </button>
            <button
              onClick={copyPath}
              style={iconBtn}
              title="Copy field path"
            >
              {copiedPath ? '✓ path' : '⎘ path'}
            </button>
          </div>
        )}
      </div>

      {expanded && isObj && (
        Object.entries(v as DocumentData).map(([ck, cv]) => (
          <DocViewerRow key={ck} k={ck} v={cv} depth={depth + 1} expandAll={expandAll} parentPath={myPath} />
        ))
      )}
      {expanded && isArr && (
        (v as unknown[]).map((item, i) => (
          <DocViewerRow key={i} k={String(i)} v={item} depth={depth + 1} expandAll={expandAll} parentPath={`${myPath}[${i}]`} />
        ))
      )}
    </div>
  );
}

function DocViewer({ data }: { data: DocumentData }) {
  const [search, setSearch] = useState('');
  const [expandAll, setExpandAll] = useState<boolean | null>(null);
  const [expandTick, setExpandTick] = useState(0);

  const entries = Object.entries(data);
  const filtered = search.trim()
    ? entries.filter(([k]) => k.toLowerCase().includes(search.toLowerCase()))
    : entries;

  const triggerExpand = (v: boolean) => {
    setExpandAll(v);
    setExpandTick(t => t + 1);
  };

  if (entries.length === 0) {
    return (
      <div style={{ padding: '24px', textAlign: 'center', color: 'var(--text-tertiary)', fontSize: '0.82rem' }}>
        {} (empty document)
      </div>
    );
  }

  return (
    <div>
      {/* Search + controls */}
      <div style={{ display: 'flex', gap: 6, alignItems: 'center', marginBottom: 12 }}>
        <div style={{ flex: 1, position: 'relative' }}>
          <svg style={{ position: 'absolute', left: 9, top: '50%', transform: 'translateY(-50%)', opacity: 0.4 }} width="13" height="13" viewBox="0 0 13 13" fill="none" stroke="currentColor" strokeWidth="1.5">
            <circle cx="5.5" cy="5.5" r="4"/><line x1="8.5" y1="8.5" x2="12" y2="12"/>
          </svg>
          <input
            value={search}
            onChange={e => setSearch(e.target.value)}
            placeholder="Search fields…"
            style={{
              width: '100%', padding: '6px 10px 6px 28px',
              borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)',
              backgroundColor: 'var(--bg-primary)',
              color: 'var(--text-primary)',
              fontSize: '0.78rem', outline: 'none',
              boxSizing: 'border-box',
              transition: 'border-color 0.12s',
            }}
            onFocus={e => { e.currentTarget.style.borderColor = 'var(--accent-primary)'; }}
            onBlur={e => { e.currentTarget.style.borderColor = 'var(--border-default)'; }}
          />
        </div>
        <button
          onClick={() => triggerExpand(false)}
          style={{ padding: '5px 10px', borderRadius: 'var(--radius-sm)', border: '1px solid var(--border-default)', backgroundColor: 'transparent', color: 'var(--text-secondary)', fontSize: '0.7rem', cursor: 'pointer', whiteSpace: 'nowrap', transition: 'all 0.1s' }}
          onMouseEnter={e => { e.currentTarget.style.borderColor = 'var(--border-strong)'; e.currentTarget.style.color = 'var(--text-primary)'; }}
          onMouseLeave={e => { e.currentTarget.style.borderColor = 'var(--border-default)'; e.currentTarget.style.color = 'var(--text-secondary)'; }}
        >
          ▾▾ Collapse
        </button>
        <button
          onClick={() => triggerExpand(true)}
          style={{ padding: '5px 10px', borderRadius: 'var(--radius-sm)', border: '1px solid var(--border-default)', backgroundColor: 'transparent', color: 'var(--text-secondary)', fontSize: '0.7rem', cursor: 'pointer', whiteSpace: 'nowrap', transition: 'all 0.1s' }}
          onMouseEnter={e => { e.currentTarget.style.borderColor = 'var(--border-strong)'; e.currentTarget.style.color = 'var(--text-primary)'; }}
          onMouseLeave={e => { e.currentTarget.style.borderColor = 'var(--border-default)'; e.currentTarget.style.color = 'var(--text-secondary)'; }}
        >
          ▴▴ Expand
        </button>
      </div>

      {/* Field tree */}
      <div style={{
        backgroundColor: 'var(--bg-secondary)',
        borderRadius: 'var(--radius-lg)',
        border: '1px solid var(--border-default)',
        padding: '14px 16px',
        fontFamily: 'monospace',
        lineHeight: 1.8,
        overflow: 'auto',
        maxHeight: 400,
      }}>
        {filtered.length === 0 ? (
          <div style={{ color: 'var(--text-tertiary)', fontSize: '0.78rem', padding: '8px 0' }}>
            No fields match &ldquo;{search}&rdquo;
          </div>
        ) : (
          filtered.map(([k, v]) => (
            <DocViewerRow key={`${k}-${expandTick}`} k={k} v={v} depth={0} expandAll={expandAll} parentPath="" />
          ))
        )}
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// DocumentInspector — Task 2: full metadata panel
// ─────────────────────────────────────────────────────────────────────────────

function DocumentInspector({
  doc,
  collectionName,
  onEdit,
  onDuplicate,
  onDelete,
  onHistory,
  deletingDocId,
}: {
  doc: Document;
  collectionName: string;
  onEdit: () => void;
  onDuplicate: () => void;
  onDelete: () => void;
  onHistory: () => void;
  deletingDocId: string | null;
}) {
  const [copiedId,   setCopiedId]   = useState(false);
  const [copiedPath, setCopiedPath] = useState(false);

  const counts = deepCount(doc.data);
  const fieldCount = Object.keys(doc.data).length;

  const copyId = () => {
    navigator.clipboard.writeText(doc.doc_id);
    setCopiedId(true); setTimeout(() => setCopiedId(false), 1500);
  };
  const copyPath = () => {
    navigator.clipboard.writeText(doc.path);
    setCopiedPath(true); setTimeout(() => setCopiedPath(false), 1500);
  };

  const metaChip = (label: string, value: string, color?: string) => (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
      <span style={{ fontSize: '0.62rem', color: 'var(--text-tertiary)', fontWeight: 700, textTransform: 'uppercase', letterSpacing: '0.06em' }}>{label}</span>
      <span style={{ fontSize: '0.78rem', color: color ?? 'var(--text-secondary)', fontWeight: 500 }}>{value}</span>
    </div>
  );

  const statChip = (emoji: string, label: string, count: number) => (
    <div style={{
      display: 'flex', alignItems: 'center', gap: 8,
      padding: '8px 12px', borderRadius: 'var(--radius-md)',
      border: '1px solid var(--border-default)',
      backgroundColor: 'var(--bg-primary)',
      flex: 1, minWidth: 80,
    }}>
      <span style={{ fontSize: '1rem' }}>{emoji}</span>
      <div>
        <div style={{ fontSize: '1rem', fontWeight: 700, color: 'var(--text-primary)', lineHeight: 1.1 }}>{count}</div>
        <div style={{ fontSize: '0.6rem', color: 'var(--text-tertiary)', whiteSpace: 'nowrap', marginTop: 1 }}>{label}</div>
      </div>
    </div>
  );

  const iBtn = (label: string, onClick: () => void, danger = false, disabled = false, loading = false) => (
    <button
      onClick={onClick}
      disabled={disabled || loading}
      style={{
        padding: '6px 13px',
        borderRadius: 'var(--radius-md)',
        border: `1px solid ${danger ? '#ef444440' : 'var(--border-default)'}`,
        backgroundColor: danger ? '#ef44440d' : 'transparent',
        color: danger ? 'var(--error)' : 'var(--text-secondary)',
        fontSize: '0.78rem', cursor: (disabled || loading) ? 'default' : 'pointer',
        fontWeight: 500,
        transition: 'all 0.12s',
        opacity: (disabled || loading) ? 0.6 : 1,
      }}
      onMouseEnter={e => { if (!disabled && !loading) { e.currentTarget.style.backgroundColor = danger ? '#ef44441a' : 'var(--bg-overlay)'; e.currentTarget.style.color = danger ? 'var(--error)' : 'var(--text-primary)'; } }}
      onMouseLeave={e => { e.currentTarget.style.backgroundColor = danger ? '#ef44440d' : 'transparent'; e.currentTarget.style.color = danger ? 'var(--error)' : 'var(--text-secondary)'; }}
    >
      {loading ? 'Deleting…' : label}
    </button>
  );

  return (
    <div style={{ padding: '24px 28px', height: '100%', overflow: 'auto', display: 'flex', flexDirection: 'column', gap: 0, animation: 'fadeIn 0.15s ease' }}>

      {/* Document ID header */}
      <div style={{
        padding: '16px 20px',
        borderRadius: 'var(--radius-lg)',
        backgroundColor: 'var(--bg-secondary)',
        border: '1px solid var(--border-default)',
        marginBottom: 16,
      }}>
        <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', gap: 12, marginBottom: 12 }}>
          <div style={{ minWidth: 0 }}>
            <div style={{ fontSize: '0.62rem', fontWeight: 700, color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.06em', marginBottom: 5 }}>
              Document ID
            </div>
            <div style={{
              fontFamily: 'monospace', fontSize: '0.95rem', fontWeight: 700,
              color: 'var(--text-primary)',
              wordBreak: 'break-all', lineHeight: 1.4,
            }}>
              {doc.doc_id}
            </div>
          </div>

          {/* Primary actions */}
          <div style={{ display: 'flex', gap: 5, flexShrink: 0 }}>
            {iBtn('✎ Edit', onEdit)}
            {iBtn('⊕ Dup', onDuplicate)}
            {iBtn('🕐 History', onHistory)}
            {iBtn('✕ Delete', onDelete, true, false, deletingDocId === doc.doc_id)}
          </div>
        </div>

        {/* Path + copy buttons */}
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
          <div style={{ fontSize: '0.7rem', color: 'var(--text-tertiary)', fontFamily: 'monospace', wordBreak: 'break-all', flex: 1, lineHeight: 1.4 }}>
            {doc.path}
          </div>
          <div style={{ display: 'flex', gap: 5, flexShrink: 0 }}>
            <button onClick={copyId} style={{ ...btnStyle('ghost'), fontSize: '0.68rem', padding: '4px 10px' }}>
              {copiedId ? '✓ Copied' : '⎘ ID'}
            </button>
            <button onClick={copyPath} style={{ ...btnStyle('ghost'), fontSize: '0.68rem', padding: '4px 10px' }}>
              {copiedPath ? '✓ Copied' : '⎘ Path'}
            </button>
          </div>
        </div>
      </div>

      {/* Divider + metadata */}
      <div style={{ borderTop: '1px solid var(--border-default)', paddingTop: 18, marginBottom: 18 }}>
        <div style={{ fontSize: '0.65rem', fontWeight: 700, color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.07em', marginBottom: 14 }}>
          Metadata
        </div>
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '14px 24px' }}>
          {metaChip('Collection', collectionName)}
          {metaChip('Version', `v${doc.version}`)}
          {metaChip('Size', fmtBytes(doc.size_bytes))}
          {metaChip('Document Path', doc.path)}
          {metaChip('Created', fmtDate(doc.created_at))}
          {metaChip('Updated', fmtDate(doc.updated_at) + ` (${fmtRelTime(doc.updated_at)})`)}
          {doc.created_by && metaChip('Created By', doc.created_by)}
          {doc.updated_by && metaChip('Updated By', doc.updated_by)}
        </div>
      </div>

      {/* Field analysis */}
      <div style={{ borderTop: '1px solid var(--border-default)', paddingTop: 18, marginBottom: 22 }}>
        <div style={{ fontSize: '0.65rem', fontWeight: 700, color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.07em', marginBottom: 14 }}>
          Field Analysis
        </div>
        <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
          {statChip('📋', 'Total Fields', counts.total || fieldCount)}
          {statChip('🗂',  'Nested Maps',  counts.maps)}
          {statChip('📚', 'Arrays',       counts.arrays)}
          {statChip('🔗', 'References',   counts.refs)}
        </div>
      </div>

      {/* Document data viewer */}
      <div style={{ borderTop: '1px solid var(--border-default)', paddingTop: 18, flex: 1 }}>
        <div style={{ fontSize: '0.65rem', fontWeight: 700, color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.07em', marginBottom: 14 }}>
          Document Data
        </div>
        <DocViewer data={doc.data as DocumentData} />
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// SHARED STYLES
// ─────────────────────────────────────────────────────────────────────────────

const inputStyle: React.CSSProperties = {
  width: '100%', padding: '8px 12px',
  borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-default)',
  backgroundColor: 'var(--bg-primary)',
  color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)', outline: 'none', boxSizing: 'border-box',
};

const btnStyle = (variant: 'primary' | 'ghost' | 'danger' = 'ghost'): React.CSSProperties => ({
  padding: '7px 16px',
  borderRadius: 'var(--radius-md)',
  border: variant === 'primary' ? 'none' : '1px solid var(--border-default)',
  backgroundColor:
    variant === 'primary' ? 'var(--accent-primary)' :
    variant === 'danger'  ? '#ef44440d' : 'transparent',
  color:
    variant === 'primary' ? 'var(--text-on-accent)' :
    variant === 'danger'  ? 'var(--error)' : 'var(--text-secondary)',
  fontSize: 'var(--text-sm)',
  fontWeight: 500,
  cursor: 'pointer',
  transition: 'all 0.12s',
});

// ─────────────────────────────────────────────────────────────────────────────
// PAGE — DatabaseData
// ─────────────────────────────────────────────────────────────────────────────

export default function DatabaseData() {
  const { id: projectId } = useParams<{ id: string }>();

  const [collections,    setCollections]   = useState<Collection[]>([]);
  const [selectedColl,   setSelectedColl]  = useState<string | null>(null);
  const [selectedDoc,    setSelectedDoc]   = useState<Document | null>(null);

  const [documents,  setDocuments]  = useState<Document[]>([]);
  const [docsTotal,  setDocsTotal]  = useState(0);
  const [docsPage,   setDocsPage]   = useState(0);

  const [collLoading,  setCollLoading]  = useState(true);
  const [docLoading,   setDocLoading]   = useState(false);
  const [collErr,      setCollErr]      = useState<string | null>(null);
  const [docErr,       setDocErr]       = useState<string | null>(null);

  const [showCreateColl, setShowCreateColl] = useState(false);
  const [showCreateDoc,  setShowCreateDoc]  = useState(false);
  const [editingDoc,     setEditingDoc]     = useState<Document | null>(null);
  const [duplicatingDoc, setDuplicatingDoc] = useState<Document | null>(null);
  const [historyDoc,     setHistoryDoc]     = useState<Document | null>(null);
  const [deletingDocId,  setDeletingDocId]  = useState<string | null>(null);
  const [deletingCollection, setDeletingCollection] = useState<Collection | null>(null);
  const collectionRequest = useRef(0);
  const documentRequest = useRef(0);

  const PAGE_SIZE = 50;

  // Selected collection name (for display)
  const selectedCollName = useMemo(() => {
    const c = collections.find(c => c.path === selectedColl);
    return c?.name ?? selectedColl ?? '';
  }, [collections, selectedColl]);

  const fetchCollections = useCallback(() => {
    if (!projectId) return;
    const request = ++collectionRequest.current;
    setCollLoading(true);
    setCollErr(null);
    databaseService.listCollections(projectId)
      .then(cs => {
        if (request !== collectionRequest.current) return;
        setCollections(cs);
        // Use functional update to avoid capturing selectedColl in the closure.
        // Keeps the existing selection if it's still in the list; otherwise
        // auto-selects the first collection. This prevents a re-fetch loop that
        // would occur if selectedColl were in the dependency array.
        setSelectedColl(prev => {
          if (prev && cs.some(c => c.path === prev)) return prev;
          return cs.length > 0 ? cs[0].path : null;
        });
      })
      .catch(e => { if (request === collectionRequest.current) setCollErr(e instanceof Error ? e.message : 'Failed to load collections'); })
      .finally(() => { if (request === collectionRequest.current) setCollLoading(false); });
  }, [projectId]);

  const fetchDocuments = useCallback(() => {
    if (!projectId || !selectedColl) return;
    const request = ++documentRequest.current;
    setDocLoading(true);
    setDocErr(null);
    databaseService.listDocuments(projectId, selectedColl, PAGE_SIZE, docsPage * PAGE_SIZE)
      .then(res => {
        if (request !== documentRequest.current) return;
        setDocuments(res.documents);
        setDocsTotal(res.total);
        // Auto-select: keep the current document if it's still in the list;
        // otherwise select the first document in the new result set.
        if (res.documents.length > 0) {
          setSelectedDoc(prev =>
            prev && res.documents.some(d => d.id === prev.id) ? prev : res.documents[0]
          );
        } else setSelectedDoc(null);
      })
      .catch(e => { if (request === documentRequest.current) setDocErr(e instanceof Error ? e.message : 'Failed to load documents'); })
      .finally(() => { if (request === documentRequest.current) setDocLoading(false); });
  }, [projectId, selectedColl, docsPage]);

  useEffect(() => { fetchCollections(); }, [fetchCollections]);
  useEffect(() => { setDocsPage(0); setSelectedDoc(null); }, [selectedColl]);
  useEffect(() => {
    if (selectedColl) fetchDocuments();
    return () => { documentRequest.current++; };
  }, [fetchDocuments]);

  const handleCollectionDeleted = () => {
    documentRequest.current++;
    setDeletingCollection(null);
    setSelectedColl(null);
    setSelectedDoc(null);
    setDocuments([]);
    setDocsTotal(0);
    setDocsPage(0);
    setDocErr(null);
    setDocLoading(false);
    setEditingDoc(null);
    setDuplicatingDoc(null);
    setHistoryDoc(null);
    setShowCreateDoc(false);
    setCollections(prev => prev.filter(c => c.path !== deletingCollection?.path));
    fetchCollections();
  };

  const handleDeleteDoc = async (docId: string) => {
    if (!projectId || !selectedColl) return;
    if (!confirm(`Delete "${docId}"? This cannot be undone.`)) return;
    setDeletingDocId(docId);
    try {
      await databaseService.deleteDocument(projectId, selectedColl, docId);
      setDocuments(prev => prev.filter(d => d.doc_id !== docId));
      setDocsTotal(prev => Math.max(0, prev - 1));
      if (selectedDoc?.doc_id === docId) setSelectedDoc(null);
    } catch (e) {
      alert(e instanceof Error ? e.message : 'Failed to delete document');
    } finally {
      setDeletingDocId(null);
    }
  };

  const totalPages = Math.ceil(docsTotal / PAGE_SIZE);

  return (
    <div className="ss-db-data-split" style={{ display: 'flex', minHeight: 'calc(100vh - 110px)', overflow: 'hidden' }}>
      <style>{`
        @keyframes fadeIn { from { opacity: 0; transform: translateY(-4px); } to { opacity: 1; transform: translateY(0); } }
        @keyframes slideUp { from { opacity: 0; transform: translateY(8px); } to { opacity: 1; transform: translateY(0); } }
        @keyframes popIn { from { opacity: 0; transform: scale(0.96); } to { opacity: 1; transform: scale(1); } }
        @keyframes successPulse { 0%,100% { opacity:1; } 50% { opacity:0.7; } }
        .db-field-row { animation: slideUp 0.12s ease; }
        .db-modal-inner { animation: popIn 0.15s ease; }
        .db-doc-card:hover .db-doc-actions { opacity: 1 !important; }
      `}</style>

      {/* ── Collections panel ─────────────────────────────────────────── */}
      <div className="ss-db-data-pane" style={{
        width: 220, flexShrink: 0,
        borderRight: '1px solid var(--border-default)',
        display: 'flex', flexDirection: 'column', overflow: 'hidden',
      }}>
        <div style={{
          padding: '14px 12px 10px',
          borderBottom: '1px solid var(--border-default)',
          display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        }}>
          <span style={{ fontSize: '0.68rem', fontWeight: 700, color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.07em' }}>
            Collections
          </span>
          <button
            style={{
              padding: '3px 9px', borderRadius: 'var(--radius-sm)',
              border: '1px solid var(--border-default)',
              backgroundColor: 'transparent', color: 'var(--text-secondary)',
              fontSize: '0.72rem', cursor: 'pointer',
              transition: 'all 0.1s',
            }}
            onClick={() => setShowCreateColl(true)}
            onMouseEnter={e => { e.currentTarget.style.borderColor = 'var(--accent-primary)'; e.currentTarget.style.color = 'var(--accent-primary)'; }}
            onMouseLeave={e => { e.currentTarget.style.borderColor = 'var(--border-default)'; e.currentTarget.style.color = 'var(--text-secondary)'; }}
          >
            + New
          </button>
        </div>

        <div style={{ flex: 1, overflow: 'auto', padding: '8px 6px' }}>
          {collLoading && <div style={{ padding: '14px 10px', color: 'var(--text-tertiary)', fontSize: '0.78rem' }}>Loading…</div>}
          {collErr    && <div style={{ padding: '10px', color: 'var(--error)', fontSize: '0.78rem' }}>{collErr}</div>}
          {!collLoading && collections.length === 0 && (
            <div style={{ padding: '20px 10px', textAlign: 'center', color: 'var(--text-tertiary)', fontSize: '0.78rem' }}>
              <div style={{ fontSize: 24, marginBottom: 8, opacity: 0.4 }}>🗄</div>
              No collections yet.
            </div>
          )}
          {collections.map(c => (
            <button
              key={c.path}
              onClick={() => setSelectedColl(c.path)}
              style={{
                width: '100%', textAlign: 'left', padding: '8px 10px',
                borderRadius: 'var(--radius-md)', border: 'none',
                backgroundColor: selectedColl === c.path ? 'var(--bg-tertiary)' : 'transparent',
                color: selectedColl === c.path ? 'var(--text-primary)' : 'var(--text-secondary)',
                fontSize: '0.82rem', cursor: 'pointer',
                display: 'flex', justifyContent: 'space-between', alignItems: 'center',
                transition: 'all 0.1s',
                marginBottom: 1,
              }}
              onMouseEnter={e => { if (selectedColl !== c.path) e.currentTarget.style.backgroundColor = 'var(--bg-overlay)'; }}
              onMouseLeave={e => { if (selectedColl !== c.path) e.currentTarget.style.backgroundColor = 'transparent'; }}
            >
              <span style={{ fontFamily: 'monospace', fontSize: '0.8rem', fontWeight: selectedColl === c.path ? 600 : 400 }}>{c.name}</span>
              <span style={{
                fontSize: '0.62rem', color: selectedColl === c.path ? 'var(--text-secondary)' : 'var(--text-tertiary)',
                backgroundColor: 'var(--bg-overlay)', padding: '1px 5px', borderRadius: 10, fontFamily: 'monospace',
              }}>
                {c.document_count}
              </span>
            </button>
          ))}
        </div>
        {selectedColl && (
          <div style={{ padding: 12, borderTop: '1px solid var(--border-default)' }}>
            <div style={{ fontSize: '0.72rem', overflowWrap: 'anywhere', marginBottom: 8 }}>{selectedCollName}</div>
            <button style={btnStyle('danger')} onClick={() => {
              const collection = collections.find(c => c.path === selectedColl);
              if (collection) setDeletingCollection(collection);
            }}>Delete collection</button>
          </div>
        )}
      </div>

      {/* ── Documents panel — Task 10: rich doc cards ─────────────────── */}
      <div className="ss-db-data-pane" style={{
        width: 310, flexShrink: 0,
        borderRight: '1px solid var(--border-default)',
        display: 'flex', flexDirection: 'column', overflow: 'hidden',
      }}>
        <div style={{
          padding: '14px 12px 10px',
          borderBottom: '1px solid var(--border-default)',
          display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        }}>
          <span style={{ fontSize: '0.68rem', fontWeight: 700, color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.07em' }}>
            Documents {docsTotal > 0 && <span style={{ color: 'var(--text-secondary)' }}>({docsTotal})</span>}
          </span>
          {selectedColl && (
            <button
              style={{
                padding: '3px 9px', borderRadius: 'var(--radius-sm)',
                border: '1px solid var(--border-default)',
                backgroundColor: 'transparent', color: 'var(--text-secondary)',
                fontSize: '0.72rem', cursor: 'pointer', transition: 'all 0.1s',
              }}
              onClick={() => setShowCreateDoc(true)}
              onMouseEnter={e => { e.currentTarget.style.borderColor = 'var(--accent-primary)'; e.currentTarget.style.color = 'var(--accent-primary)'; }}
              onMouseLeave={e => { e.currentTarget.style.borderColor = 'var(--border-default)'; e.currentTarget.style.color = 'var(--text-secondary)'; }}
            >
              + Add
            </button>
          )}
        </div>

        <div style={{ flex: 1, overflow: 'auto', padding: '8px 8px' }}>
          {!selectedColl && (
            <div style={{ padding: '20px 12px', textAlign: 'center', color: 'var(--text-tertiary)', fontSize: '0.78rem' }}>
              <div style={{ fontSize: 22, marginBottom: 8, opacity: 0.4 }}>📂</div>
              Select a collection
            </div>
          )}
          {docLoading && <div style={{ padding: '14px 10px', color: 'var(--text-tertiary)', fontSize: '0.78rem' }}>Loading…</div>}
          {docErr    && <div style={{ padding: 10, color: 'var(--error)', fontSize: '0.78rem' }}>{docErr}</div>}
          {!docLoading && selectedColl && documents.length === 0 && (
            <div style={{ padding: '32px 16px', textAlign: 'center', color: 'var(--text-tertiary)', animation: 'fadeIn 0.2s ease' }}>
              <div style={{
                width: 44, height: 44, borderRadius: 12, margin: '0 auto 12px',
                backgroundColor: 'var(--bg-tertiary)',
                border: '1px solid var(--border-default)',
                display: 'flex', alignItems: 'center', justifyContent: 'center',
                fontSize: 20,
              }}>📄</div>
              <div style={{ fontWeight: 700, marginBottom: 5, color: 'var(--text-secondary)', fontSize: '0.82rem' }}>No documents yet</div>
              <div style={{ fontSize: '0.72rem', lineHeight: 1.5 }}>Click <strong style={{ color: 'var(--text-secondary)' }}>+ Add</strong> to create<br />your first document.</div>
            </div>
          )}

          {/* Task 10: Rich doc cards */}
          {documents.map(doc => {
            const isSelected = selectedDoc?.id === doc.id;
            const fieldCount = Object.keys(doc.data).length;
            const preview = docPreview(doc.data as DocumentData);

            return (
              <button
                key={doc.id}
                className="db-doc-card"
                onClick={() => setSelectedDoc(doc)}
                style={{
                  width: '100%', textAlign: 'left',
                  padding: '10px 12px',
                  borderRadius: 'var(--radius-lg)',
                  border: `1px solid ${isSelected ? 'var(--accent-primary)' : 'var(--border-default)'}`,
                  backgroundColor: isSelected ? 'color-mix(in srgb, var(--accent-primary) 6%, var(--bg-secondary))' : 'var(--bg-primary)',
                  cursor: 'pointer',
                  display: 'flex', flexDirection: 'column', gap: 5,
                  marginBottom: 4,
                  transition: 'all 0.12s',
                  boxShadow: isSelected ? '0 0 0 1px var(--accent-primary)' : 'none',
                  position: 'relative', overflow: 'hidden',
                }}
                onMouseEnter={e => { if (!isSelected) { e.currentTarget.style.backgroundColor = 'var(--bg-overlay)'; e.currentTarget.style.borderColor = 'var(--border-strong)'; } }}
                onMouseLeave={e => { if (!isSelected) { e.currentTarget.style.backgroundColor = 'var(--bg-primary)'; e.currentTarget.style.borderColor = 'var(--border-default)'; } }}
              >
                {/* Selected accent */}
                {isSelected && (
                  <div style={{ position: 'absolute', left: 0, top: 0, bottom: 0, width: 3, backgroundColor: 'var(--accent-primary)', borderRadius: '3px 0 0 3px' }} />
                )}

                {/* Doc ID row */}
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6, paddingLeft: isSelected ? 4 : 0, transition: 'padding-left 0.12s' }}>
                  <span style={{
                    fontFamily: 'monospace', fontSize: '0.77rem',
                    fontWeight: 700,
                    color: isSelected ? 'var(--accent-primary)' : 'var(--text-primary)',
                    overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap',
                    flex: 1,
                  }}>
                    {doc.doc_id}
                  </span>
                  <span style={{
                    fontSize: '0.58rem', fontFamily: 'monospace',
                    color: isSelected ? 'var(--accent-primary)' : 'var(--text-tertiary)',
                    backgroundColor: isSelected ? 'color-mix(in srgb, var(--accent-primary) 12%, transparent)' : 'var(--bg-overlay)',
                    padding: '2px 6px', borderRadius: 8, flexShrink: 0, fontWeight: 600,
                    transition: 'all 0.12s',
                  }}>
                    {fieldCount} field{fieldCount !== 1 ? 's' : ''}
                  </span>
                </div>

                {/* Preview */}
                <div style={{
                  fontSize: '0.67rem', color: 'var(--text-tertiary)',
                  overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap',
                  fontFamily: 'monospace', lineHeight: 1.4,
                }}>
                  {preview}
                </div>

                {/* Meta row */}
                <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                  <span style={{ fontSize: '0.61rem', color: 'var(--text-tertiary)' }}>
                    {fmtRelTime(doc.updated_at)}
                  </span>
                  <span style={{ fontSize: '0.61rem', color: 'var(--border-strong)' }}>·</span>
                  <span style={{ fontSize: '0.61rem', color: 'var(--text-tertiary)' }}>
                    {fmtBytes(doc.size_bytes)}
                  </span>
                  <span style={{ fontSize: '0.61rem', color: 'var(--border-strong)' }}>·</span>
                  <span style={{ fontSize: '0.61rem', color: 'var(--text-tertiary)', fontFamily: 'monospace' }}>
                    v{doc.version}
                  </span>
                </div>
              </button>
            );
          })}
        </div>

        {totalPages > 1 && (
          <div style={{
            borderTop: '1px solid var(--border-default)', padding: '8px 12px',
            display: 'flex', alignItems: 'center', justifyContent: 'space-between',
            fontSize: '0.75rem', color: 'var(--text-secondary)',
          }}>
            <button style={btnStyle('ghost')} onClick={() => setDocsPage(p => Math.max(0, p - 1))} disabled={docsPage === 0}>‹</button>
            <span>{docsPage + 1} / {totalPages}</span>
            <button style={btnStyle('ghost')} onClick={() => setDocsPage(p => p + 1)} disabled={docsPage >= totalPages - 1}>›</button>
          </div>
        )}
      </div>

      {/* ── Document inspector panel — Task 2 ─────────────────────────── */}
      <div style={{ flex: 1, overflow: 'auto', backgroundColor: 'var(--bg-primary)' }}>
        {!selectedDoc ? (
          <div style={{
            height: '100%', display: 'flex', flexDirection: 'column',
            alignItems: 'center', justifyContent: 'center',
            color: 'var(--text-tertiary)', gap: 14,
            animation: 'fadeIn 0.2s ease',
          }}>
            <div style={{
              width: 64, height: 64, borderRadius: 18,
              backgroundColor: 'var(--bg-secondary)',
              border: '1px solid var(--border-default)',
              display: 'flex', alignItems: 'center', justifyContent: 'center',
              fontSize: 28, opacity: 0.7,
            }}>
              {selectedColl ? '📋' : '🗄'}
            </div>
            <div>
              <div style={{ fontSize: '0.92rem', fontWeight: 700, color: 'var(--text-secondary)', textAlign: 'center', marginBottom: 6 }}>
                {selectedColl ? 'Select a document' : 'Select a collection'}
              </div>
              <div style={{ fontSize: '0.78rem', textAlign: 'center', lineHeight: 1.5 }}>
                {selectedColl
                  ? 'Click any document from the list\nto view and inspect its data.'
                  : 'Choose a collection from the left\npanel to get started.'}
              </div>
            </div>
          </div>
        ) : (
          <DocumentInspector
            doc={selectedDoc}
            collectionName={selectedCollName}
            onEdit={() => setEditingDoc(selectedDoc)}
            onDuplicate={() => setDuplicatingDoc(selectedDoc)}
            onDelete={() => handleDeleteDoc(selectedDoc.doc_id)}
            onHistory={() => setHistoryDoc(selectedDoc)}
            deletingDocId={deletingDocId}
          />
        )}
      </div>

      {/* ── Modals ────────────────────────────────────────────────────── */}
      {deletingCollection && projectId && (
        <DeleteCollectionModal collection={deletingCollection} projectId={projectId} onDeleted={handleCollectionDeleted} onClose={() => setDeletingCollection(null)} />
      )}
      {showCreateColl && projectId && (
        <CreateCollectionModal
          projectId={projectId}
          onCreated={fetchCollections}
          onClose={() => setShowCreateColl(false)}
        />
      )}

      {/* Task 1 & 9: onCreated receives new doc, updates state + auto-selects */}
      {showCreateDoc && projectId && selectedColl && (
        <CreateDocumentModal
          projectId={projectId}
          collection={selectedColl}
          onCreated={(doc) => {
            setDocuments(prev => [doc, ...prev]);
            setDocsTotal(prev => prev + 1);
            setSelectedDoc(doc);
            setShowCreateDoc(false);
          }}
          onClose={() => setShowCreateDoc(false)}
        />
      )}

      {/* Duplicate: pre-populate with existing doc data */}
      {duplicatingDoc && projectId && selectedColl && (
        <CreateDocumentModal
          projectId={projectId}
          collection={selectedColl}
          initialData={duplicatingDoc.data as Record<string, unknown>}
          onCreated={(doc) => {
            setDocuments(prev => [doc, ...prev]);
            setDocsTotal(prev => prev + 1);
            setSelectedDoc(doc);
            setDuplicatingDoc(null);
          }}
          onClose={() => setDuplicatingDoc(null)}
        />
      )}

      {editingDoc && projectId && selectedColl && (
        <EditDocumentModal
          projectId={projectId}
          collection={selectedColl}
          doc={editingDoc}
          onSaved={(updatedDoc) => {
            setDocuments(prev => prev.map(d => d.id === updatedDoc.id ? updatedDoc : d));
            setSelectedDoc(updatedDoc);
            setEditingDoc(null);
          }}
          onClose={() => setEditingDoc(null)}
        />
      )}

      {historyDoc && projectId && selectedColl && (
        <VersionHistoryModal
          projectId={projectId}
          collection={selectedColl}
          doc={historyDoc}
          onRestored={(updatedDoc) => {
            setDocuments(prev => prev.map(d => d.id === updatedDoc.id ? updatedDoc : d));
            setSelectedDoc(updatedDoc);
            setHistoryDoc(updatedDoc);
          }}
          onClose={() => setHistoryDoc(null)}
        />
      )}
    </div>
  );
}
