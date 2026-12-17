import { useState, useEffect, useCallback, useRef } from 'react';
import { isAxiosError } from 'axios';
import { ApiError } from '../../../services/api';
import { createPortal } from 'react-dom';
import { useParams } from 'react-router-dom';
import { databaseService } from '../../../services/database.service';
import { securityService } from '../../../services/security.service';
import { policyErrorMessage } from '../../../services/securityApi';
import type { Rules, RuleExpr, RuleSet } from '../../../types/database.types';
import ExpressionPicker from '../../../components/security/ExpressionPicker';
import { describeExpr, parseExpr, roleCollections, validateExpr } from '../../../components/security/policyExpression';

function isRuleConflict(error: unknown): boolean {
  return (error instanceof ApiError && error.status === 409)
    || (isAxiosError(error) && error.response?.status === 409);
}

function ruleMutationError(error: unknown, fallback: string): string {
  return isRuleConflict(error)
    ? 'Rules changed since this view was loaded. Reload and review the latest draft before trying again.'
    : policyErrorMessage(error, fallback);
}

// ─────────────────────────────────────────────────────────────────────────────
// SHARED STYLES
// ─────────────────────────────────────────────────────────────────────────────

const inputStyle: React.CSSProperties = {
  width: '100%',
  padding: '8px 12px',
  borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-default)',
  backgroundColor: 'var(--bg-primary)',
  color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)',
  outline: 'none',
  boxSizing: 'border-box',
};

const btnStyle = (variant: 'primary' | 'ghost' | 'success' | 'danger' = 'ghost'): React.CSSProperties => ({
  padding: '6px 14px',
  borderRadius: 'var(--radius-md)',
  border: variant === 'primary' || variant === 'success' ? 'none' : '1px solid var(--border-default)',
  backgroundColor:
    variant === 'primary' ? 'var(--accent-primary)' :
    variant === 'success' ? '#22c55e' :
    'transparent',
  color:
    variant === 'primary' ? 'var(--text-on-accent)' :
    variant === 'success' ? '#fff' :
    variant === 'danger' ? 'var(--error)' : 'var(--text-secondary)',
  fontSize: 'var(--text-sm)',
  fontWeight: 'var(--font-medium)',
  cursor: 'pointer',
});

const RULE_KEYS: (keyof RuleSet)[] = ['read', 'write', 'create', 'update', 'delete', 'list'];

/** Collections referenced by role conditions in rule sets and service policies. */
function collectRoleSources(exprs: (RuleExpr | undefined)[]): string[] {
  const out: string[] = [];
  for (const e of exprs) {
    if (e === undefined) continue;
    for (const c of roleCollections(parseExpr(e))) if (!out.includes(c)) out.push(c);
  }
  return out.sort();
}

function ruleSetErrors(rs: RuleSet): string[] {
  return RULE_KEYS.flatMap((k) => (rs[k] === undefined ? [] : validateExpr(parseExpr(rs[k]), 'rule')));
}

// ─────────────────────────────────────────────────────────────────────────────
// RULE EXPRESSION HELPERS
// ─────────────────────────────────────────────────────────────────────────────

function exprMeta(expr: RuleExpr | undefined): { label: string; color: string; bg: string } {
  if (expr === undefined)
    return { label: 'inherit', color: '#9ca3af', bg: '#9ca3af18' };
  const node = parseExpr(expr);
  const label = describeExpr(node, 'rule');
  switch (node.kind) {
    case 'allow': return { label, color: '#22c55e', bg: '#22c55e18' };
    case 'deny':  return { label, color: '#ef4444', bg: '#ef444418' };
    case 'auth':  return { label, color: '#3b82f6', bg: '#3b82f618' };
    case 'unknown': return { label, color: '#f59e0b', bg: '#f59e0b18' };
    default:      return { label, color: '#8b5cf6', bg: '#8b5cf618' };
  }
}

function RuleBadge({ expr, label: overrideLabel }: { expr: RuleExpr | undefined; label?: string }) {
  const { label, color, bg } = exprMeta(expr);
  return (
    <span style={{
      display: 'inline-flex', alignItems: 'center',
      padding: '2px 8px',
      borderRadius: 4,
      fontSize: '0.69rem', fontWeight: 600,
      backgroundColor: bg,
      color,
      border: `1px solid ${color}30`,
      maxWidth: '100%',
      overflow: 'hidden',
      textOverflow: 'ellipsis',
      whiteSpace: 'nowrap',
    }} title={overrideLabel ?? label}>
      {overrideLabel ?? label}
    </span>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// RULE VIEW — compact summary shown in view mode
// ─────────────────────────────────────────────────────────────────────────────

function RulesSummary({ ruleSet }: { ruleSet: RuleSet }) {
  const row = (groupLabel: string, items: { op: string; expr: RuleExpr | undefined }[]) => (
    <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap' }}>
      <span style={{
        fontSize: '0.65rem', fontWeight: 700,
        color: 'var(--text-tertiary)',
        textTransform: 'uppercase',
        letterSpacing: '0.06em',
        width: 36,
        flexShrink: 0,
      }}>
        {groupLabel}
      </span>
      <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap', alignItems: 'center' }}>
        {items.filter(i => i.expr !== undefined || i.op === 'default').map(({ op, expr }) => (
          <div key={op} style={{ display: 'flex', alignItems: 'center', gap: 3 }}>
            <span style={{ fontSize: '0.65rem', color: 'var(--text-tertiary)' }}>{op}</span>
            <RuleBadge expr={expr} />
          </div>
        ))}
      </div>
    </div>
  );

  return (
    <div style={{ padding: '12px 18px', display: 'flex', flexDirection: 'column', gap: 8 }}>
      {row('Read', [
        { op: 'default', expr: ruleSet.read },
        { op: 'list',    expr: ruleSet.list },
      ])}
      {row('Write', [
        { op: 'default', expr: ruleSet.write },
        { op: 'create',  expr: ruleSet.create },
        { op: 'update',  expr: ruleSet.update },
        { op: 'delete',  expr: ruleSet.delete },
      ])}
    </div>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// RULE EXPR SELECT — used in edit mode
// ─────────────────────────────────────────────────────────────────────────────

function RuleExprSelect({
  label,
  value,
  onChange,
  inherit,
  collections,
}: {
  label: string;
  value: RuleExpr | undefined;
  onChange: (v: RuleExpr | undefined) => void;
  inherit?: boolean;
  collections: string[];
}) {
  return (
    <ExpressionPicker
      label={label}
      value={value}
      onChange={onChange}
      mode="rule"
      allowInherit={inherit}
      collections={collections}
    />
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// ACTIONS MENU (⋮)
// ─────────────────────────────────────────────────────────────────────────────

interface MenuAction {
  label: string;
  icon: string;
  danger?: boolean;
  onClick: () => void;
}

function ActionsMenu({ actions }: { actions: MenuAction[] }) {
  const [open, setOpen] = useState(false);
  const [pos, setPos]   = useState({ top: 0, left: 0 });
  const btnRef          = useRef<HTMLButtonElement>(null);

  const toggle = () => {
    if (!open && btnRef.current) {
      const r = btnRef.current.getBoundingClientRect();
      setPos({ top: r.bottom + 4, left: r.right - 168 });
    }
    setOpen(v => !v);
  };

  useEffect(() => {
    if (!open) return;
    const close = () => setOpen(false);
    const t = setTimeout(() => document.addEventListener('mousedown', close), 0);
    return () => { clearTimeout(t); document.removeEventListener('mousedown', close); };
  }, [open]);

  return (
    <>
      <button
        ref={btnRef}
        onClick={toggle}
        title="Actions"
        style={{
          display: 'flex', alignItems: 'center', justifyContent: 'center',
          width: 30, height: 30,
          borderRadius: 'var(--radius-sm)',
          border: '1px solid var(--border-default)',
          backgroundColor: 'transparent',
          color: 'var(--text-secondary)',
          fontSize: '1rem', fontWeight: 700,
          cursor: 'pointer',
          lineHeight: 1,
          letterSpacing: '0.05em',
          transition: 'background-color 0.12s',
        }}
        onMouseEnter={e => { e.currentTarget.style.backgroundColor = 'var(--bg-overlay)'; }}
        onMouseLeave={e => { e.currentTarget.style.backgroundColor = 'transparent'; }}
      >
        ⋮
      </button>

      {open && createPortal(
        <div
          onMouseDown={e => e.stopPropagation()}
          style={{
            position: 'fixed',
            top: pos.top,
            left: pos.left,
            zIndex: 9999,
            width: 168,
            backgroundColor: 'var(--bg-secondary)',
            border: '1px solid var(--border-default)',
            borderRadius: 'var(--radius-lg)',
            boxShadow: '0 12px 32px rgba(0,0,0,0.22)',
            padding: 5,
            animation: 'rulesMenuFadeIn 0.1s ease',
          }}
        >
          <style>{`
            @keyframes rulesMenuFadeIn {
              from { opacity: 0; transform: translateY(-4px); }
              to   { opacity: 1; transform: translateY(0); }
            }
          `}</style>
          {actions.map(a => (
            <button
              key={a.label}
              onClick={() => { setOpen(false); a.onClick(); }}
              style={{
                display: 'flex', alignItems: 'center', gap: 9,
                width: '100%', padding: '8px 10px',
                border: 'none',
                borderRadius: 'var(--radius-md)',
                backgroundColor: 'transparent',
                color: a.danger ? 'var(--error)' : 'var(--text-primary)',
                fontSize: 'var(--text-sm)',
                cursor: 'pointer',
                textAlign: 'left',
                transition: 'background-color 0.1s',
              }}
              onMouseEnter={e => { e.currentTarget.style.backgroundColor = a.danger ? '#ef444412' : 'var(--bg-overlay)'; }}
              onMouseLeave={e => { e.currentTarget.style.backgroundColor = 'transparent'; }}
            >
              <span style={{ fontSize: '0.85rem', width: 18, textAlign: 'center' }}>{a.icon}</span>
              {a.label}
            </button>
          ))}
        </div>,
        document.body
      )}
    </>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// CONFIRM DELETE MODAL
// ─────────────────────────────────────────────────────────────────────────────

function ConfirmDeleteModal({
  collection,
  onConfirm,
  onClose,
  deleting,
}: {
  collection: string;
  onConfirm: () => void;
  onClose: () => void;
  deleting: boolean;
}) {
  return (
    <div style={{
      position: 'fixed', inset: 0, zIndex: 2000,
      backgroundColor: 'rgba(0,0,0,0.55)',
      display: 'flex', alignItems: 'center', justifyContent: 'center',
    }}>
      <div style={{
        backgroundColor: 'var(--bg-secondary)',
        borderRadius: 'var(--radius-xl)',
        padding: 28,
        width: 440,
        border: '1px solid var(--border-default)',
        boxShadow: '0 24px 60px rgba(0,0,0,0.28)',
      }}>
        {/* Icon */}
        <div style={{
          width: 44, height: 44, borderRadius: 12,
          backgroundColor: '#ef444418',
          display: 'flex', alignItems: 'center', justifyContent: 'center',
          fontSize: '1.3rem', marginBottom: 16,
        }}>
          🗑
        </div>

        <h3 style={{ margin: '0 0 8px', fontSize: 'var(--text-base)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
          Delete Collection Rules
        </h3>
        <p style={{ margin: '0 0 20px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', lineHeight: 1.5 }}>
          Are you sure you want to delete the security rules for{' '}
          <code style={{ fontFamily: 'monospace', backgroundColor: 'var(--bg-overlay)', padding: '1px 6px', borderRadius: 4 }}>
            {collection}
          </code>
          ? This action cannot be undone. Access will fall back to the default rule set.
        </p>

        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
          <button style={btnStyle('ghost')} onClick={onClose} disabled={deleting}>Cancel</button>
          <button
            onClick={onConfirm}
            disabled={deleting}
            style={{
              ...btnStyle('danger'),
              padding: '6px 16px',
              border: 'none',
              backgroundColor: '#ef4444',
              color: '#fff',
              opacity: deleting ? 0.6 : 1,
            }}
          >
            {deleting ? 'Deleting…' : 'Delete Rules'}
          </button>
        </div>
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// DUPLICATE RULE MODAL
// ─────────────────────────────────────────────────────────────────────────────

function DuplicateRuleModal({
  sourceRules,
  projectId,
  onCreated,
  onClose,
}: {
  sourceRules: Rules;
  projectId: string;
  onCreated: () => void;
  onClose: () => void;
}) {
  const [collection, setCollection] = useState('');
  const [saving, setSaving]         = useState(false);
  const [err, setErr]               = useState<string | null>(null);

  const submit = async () => {
    const col = collection.trim();
    if (!col) { setErr('Collection name is required'); return; }
    if (col === (sourceRules.collection ?? '')) { setErr('Choose a different collection'); return; }

    setSaving(true);
    setErr(null);
    try {
      await databaseService.upsertRules(projectId, {
        collection: col,
        rules: sourceRules.rules,
      }, '0');
      onCreated();
      onClose();
    } catch (e) {
      setErr(ruleMutationError(e, 'Failed to duplicate rules'));
    } finally {
      setSaving(false);
    }
  };

  return (
    <div style={{
      position: 'fixed', inset: 0, zIndex: 2000,
      backgroundColor: 'rgba(0,0,0,0.55)',
      display: 'flex', alignItems: 'center', justifyContent: 'center',
    }}>
      <div style={{
        backgroundColor: 'var(--bg-secondary)',
        borderRadius: 'var(--radius-xl)',
        padding: 28,
        width: 440,
        border: '1px solid var(--border-default)',
        boxShadow: '0 24px 60px rgba(0,0,0,0.28)',
      }}>
        <h3 style={{ margin: '0 0 6px', fontSize: 'var(--text-base)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
          Duplicate Rules
        </h3>
        <p style={{ margin: '0 0 20px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
          Copy rules from{' '}
          <code style={{ fontFamily: 'monospace', backgroundColor: 'var(--bg-overlay)', padding: '1px 6px', borderRadius: 4 }}>
            {sourceRules.collection ?? '(default)'}
          </code>{' '}
          to a new collection.
        </p>

        <label style={{ display: 'block', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginBottom: 4, fontWeight: 'var(--font-medium)' }}>
          Target Collection
        </label>
        <input
          style={{ ...inputStyle, marginBottom: 20 }}
          placeholder="e.g. users_v2"
          value={collection}
          onChange={(e) => setCollection(e.target.value)}
          onKeyDown={(e) => e.key === 'Enter' && submit()}
          autoFocus
        />

        {/* Preview of rules being copied */}
        <div style={{
          padding: '10px 14px',
          borderRadius: 'var(--radius-md)',
          backgroundColor: 'var(--bg-primary)',
          border: '1px solid var(--border-default)',
          marginBottom: 20,
        }}>
          <div style={{ fontSize: '0.65rem', fontWeight: 700, color: 'var(--text-tertiary)', textTransform: 'uppercase', marginBottom: 8 }}>
            Rules being copied
          </div>
          <RulesSummary ruleSet={sourceRules.rules} />
        </div>

        {err && <p style={{ color: 'var(--error)', fontSize: 'var(--text-xs)', marginBottom: 12 }}>{err}</p>}

        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
          <button style={btnStyle('ghost')} onClick={onClose}>Cancel</button>
          <button style={btnStyle('primary')} onClick={submit} disabled={saving}>
            {saving ? 'Duplicating…' : 'Duplicate'}
          </button>
        </div>
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// ADD COLLECTION RULES MODAL
// ─────────────────────────────────────────────────────────────────────────────

function AddCollectionRulesModal({
  projectId,
  onCreated,
  onClose,
}: {
  projectId: string;
  onCreated: () => void;
  onClose: () => void;
}) {
  const [collection, setCollection] = useState('');
  const [saving, setSaving]         = useState(false);
  const [err, setErr]               = useState<string | null>(null);

  const submit = async () => {
    if (!collection.trim()) { setErr('Collection name is required'); return; }
    setSaving(true);
    try {
      await databaseService.upsertRules(projectId, {
        collection: collection.trim(),
        rules: { read: false, write: false },
      }, '0');
      onCreated();
      onClose();
    } catch (e) {
      setErr(ruleMutationError(e, 'Failed to create rules'));
    } finally {
      setSaving(false);
    }
  };

  return (
    <div style={{
      position: 'fixed', inset: 0, zIndex: 2000,
      backgroundColor: 'rgba(0,0,0,0.55)',
      display: 'flex', alignItems: 'center', justifyContent: 'center',
    }}>
      <div style={{
        backgroundColor: 'var(--bg-secondary)',
        borderRadius: 'var(--radius-xl)',
        padding: 28,
        width: 420,
        border: '1px solid var(--border-default)',
        boxShadow: '0 24px 60px rgba(0,0,0,0.28)',
      }}>
        <h3 style={{ margin: '0 0 20px', fontSize: 'var(--text-base)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
          Add Collection Rules
        </h3>
        <label style={{ display: 'block', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginBottom: 4 }}>
          Collection Path
        </label>
        <input
          style={{ ...inputStyle, marginBottom: 20 }}
          placeholder="e.g. users"
          value={collection}
          onChange={(e) => setCollection(e.target.value)}
          onKeyDown={(e) => e.key === 'Enter' && submit()}
          autoFocus
        />
        {err && <p style={{ color: 'var(--error)', fontSize: 'var(--text-xs)', marginBottom: 12 }}>{err}</p>}
        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
          <button style={btnStyle('ghost')} onClick={onClose}>Cancel</button>
          <button style={btnStyle('primary')} onClick={submit} disabled={saving}>
            {saving ? 'Creating…' : 'Create'}
          </button>
        </div>
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// RULES CARD — view + edit modes with ⋮ actions
// ─────────────────────────────────────────────────────────────────────────────

function RulesCard({
  rules,
  projectId,
  onUpdated,
  onDelete,
  onDuplicate,
  collections,
  roleSources,
  snapshotStale = false,
}: {
  rules: Rules;
  projectId: string;
  onUpdated: () => void;
  onDelete: (r: Rules) => void;
  onDuplicate: (r: Rules) => void;
  collections: string[];
  roleSources: string[];
  snapshotStale?: boolean;
}) {
  const [savedRules, setSavedRules] = useState(rules);
  const [mode,      setMode]      = useState<'view' | 'edit'>('view');
  const [ruleSet,   setRuleSet]   = useState<RuleSet>({ ...rules.rules });
  const [saving,    setSaving]    = useState(false);
  const [deploying, setDeploying] = useState(false);
  const [err,       setErr]       = useState<string | null>(null);
  const [savedMsg,  setSavedMsg]  = useState(false);
  const [conflict, setConflict] = useState(false);

  // An open editor keeps its captured baseline so remote changes conflict
  // instead of silently replacing local edits or changing the deployed target.
  useEffect(() => {
    if (mode === 'view') {
      setSavedRules(rules);
      setRuleSet({ ...rules.rules });
    }
  }, [rules, mode]);
  const dirty = JSON.stringify(ruleSet) !== JSON.stringify(savedRules.rules);
  const liveRevision = savedRules.live_revision !== undefined
    ? savedRules.live_revision
    : (savedRules.is_deployed ? String(savedRules.version) : null);
  const draftRevision = savedRules.draft_revision ?? String(savedRules.version);

  const setExpr = (key: keyof RuleSet) => (v: RuleExpr | undefined) =>
    setRuleSet(r => {
      const next = { ...r, [key]: v };
      if (v === undefined) delete next[key];
      return next;
    });
  const invalid = ruleSetErrors(ruleSet).length > 0;
  const isRoleSource = !!rules.collection && roleSources.includes(rules.collection);

  const save = async () => {
    setSaving(true);
    setErr(null);
    setConflict(false);
    try {
      const updated = await databaseService.upsertRules(projectId, { collection: savedRules.collection, rules: ruleSet }, savedRules.head_revision);
      setSavedRules(updated);
      setRuleSet({ ...updated.rules });
      setSavedMsg(true);
      setTimeout(() => setSavedMsg(false), 2500);
      onUpdated();
    } catch (e) {
      setConflict(isRuleConflict(e));
      setErr(ruleMutationError(e, 'Failed to save rules'));
    } finally {
      setSaving(false);
    }
  };

  const deploy = async () => {
    if (dirty || snapshotStale) { setErr(dirty ? 'Save the edited draft before deploying it.' : 'Reload the latest rules before deployment.'); return; }
    setDeploying(true);
    setErr(null);
    setConflict(false);
    try {
      await databaseService.deployRules(projectId, savedRules.collection, savedRules.head_revision);
      setMode('view');
      onUpdated();
    } catch (e) {
      setConflict(isRuleConflict(e));
      setErr(ruleMutationError(e, 'Failed to deploy rules'));
    } finally {
      setDeploying(false);
    }
  };

  const cancelEdit = () => {
    setRuleSet({ ...rules.rules });
    setErr(null);
    setMode('view');
  };

  const isDefault = !rules.collection;

  const menuActions: MenuAction[] = [
    { label: 'Edit',       icon: '✏️', onClick: () => setMode('edit') },
    { label: 'Duplicate',  icon: '📋', onClick: () => onDuplicate(rules) },
    ...(!isDefault
      ? [{ label: 'Delete', icon: '🗑', danger: true, onClick: () => onDelete(rules) }]
      : []
    ),
  ];

  return (
    <div style={{
      border: `1px solid ${mode === 'edit' ? 'var(--accent-primary)' : 'var(--border-default)'}`,
      borderRadius: 'var(--radius-lg)',
      backgroundColor: 'var(--bg-secondary)',
      marginBottom: 14,
      overflow: 'hidden',
      transition: 'border-color 0.2s',
    }}>

      {/* ── Header ──────────────────────────────────────────────────────── */}
      <div style={{
        padding: '13px 16px',
        borderBottom: '1px solid var(--border-default)',
        display: 'flex',
        alignItems: 'center',
        gap: 12,
      }}>
        {/* Collection identity */}
        <div style={{ flex: 1, display: 'flex', alignItems: 'center', gap: 10, minWidth: 0 }}>
          <span style={{
            display: 'inline-flex', alignItems: 'center', justifyContent: 'center',
            width: 28, height: 28, borderRadius: 8,
            backgroundColor: isDefault ? '#f59e0b18' : 'var(--accent-primary-faint, color-mix(in srgb, var(--accent-primary) 12%, transparent))',
            fontSize: '0.8rem', flexShrink: 0,
          }}>
            {isDefault ? '🔒' : '📁'}
          </span>
          <div style={{ minWidth: 0 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
              <span style={{ fontFamily: 'monospace', fontSize: 'var(--text-sm)', fontWeight: 700, color: 'var(--text-primary)' }}>
                {rules.collection ?? '(default)'}
              </span>
              {isDefault && (
                <span style={{
                  fontSize: '0.62rem', fontWeight: 600,
                  padding: '1px 6px', borderRadius: 4,
                  backgroundColor: '#f59e0b18', color: '#f59e0b',
                  border: '1px solid #f59e0b30',
                }}>
                  FALLBACK
                </span>
              )}
              {isRoleSource && (
                <span
                  title="Roles are read from this collection. Its create, update and delete rules must be Deny All or role-only."
                  style={{
                    fontSize: '0.62rem', fontWeight: 600,
                    padding: '1px 6px', borderRadius: 4,
                    backgroundColor: '#8b5cf618', color: '#8b5cf6',
                    border: '1px solid #8b5cf630',
                  }}
                >
                  ROLE SOURCE
                </span>
              )}
              {liveRevision !== null ? (
                <span style={{
                  fontSize: '0.62rem', fontWeight: 600,
                  padding: '1px 6px', borderRadius: 4,
                  backgroundColor: '#22c55e18', color: '#22c55e',
                  border: '1px solid #22c55e30',
                }}>
                  {snapshotStale ? 'LAST LOADED LIVE' : '✓ LIVE'} v{liveRevision}
                </span>
              ) : (
                <span style={{
                  fontSize: '0.62rem', fontWeight: 600,
                  padding: '1px 6px', borderRadius: 4,
                  backgroundColor: '#f59e0b18', color: '#f59e0b',
                  border: '1px solid #f59e0b30',
                }}>
                  {snapshotStale ? 'LAST LOADED: NO LIVE VERSION' : 'NO LIVE VERSION'}
                </span>
              )}
              <span style={{ fontSize: '0.65rem', color: 'var(--text-tertiary)' }}>Draft v{draftRevision}{dirty ? ' · unsaved edits' : ''}</span>
            </div>
            {rules.deployed_at && (
              <div style={{ fontSize: '0.65rem', color: 'var(--text-tertiary)', marginTop: 2 }}>
                Deployed {new Date(rules.deployed_at).toLocaleString()}
              </div>
            )}
          </div>
        </div>

        {/* Actions */}
        <div style={{ display: 'flex', alignItems: 'center', gap: 6, flexShrink: 0 }}>
          {mode === 'view' ? (
            <>
              <button
                style={{
                  ...btnStyle('ghost'),
                  padding: '5px 12px',
                  fontSize: '0.78rem',
                }}
                onClick={() => setMode('edit')}
              >
                Edit
              </button>
              <ActionsMenu actions={menuActions} />
            </>
          ) : (
            <>
              {savedMsg && (
                <span style={{ fontSize: '0.75rem', color: '#22c55e', fontWeight: 600 }}>
                  ✓ Saved
                </span>
              )}
              <button style={{ ...btnStyle('ghost'), padding: '5px 12px', fontSize: '0.78rem' }}
                onClick={cancelEdit} disabled={saving || deploying}>
                Cancel
              </button>
              <button style={{ ...btnStyle('ghost'), padding: '5px 12px', fontSize: '0.78rem' }}
                onClick={save} disabled={saving || deploying || invalid}>
                {saving ? 'Saving…' : 'Save Draft'}
              </button>
              <button
                onClick={deploy}
                disabled={saving || deploying || invalid || dirty || snapshotStale}
                title={dirty ? 'Save the draft before deployment' : snapshotStale ? 'Reload the latest rules before deployment' : `Deploy saved draft v${draftRevision}`}
                style={{
                  padding: '5px 14px',
                  borderRadius: 'var(--radius-md)',
                  border: 'none',
                  backgroundColor: '#22c55e',
                  color: '#fff',
                  fontSize: '0.78rem',
                  fontWeight: 600,
                  cursor: saving || deploying || dirty || snapshotStale ? 'default' : 'pointer',
                  opacity: saving || deploying || dirty || snapshotStale ? 0.6 : 1,
                }}
              >
                {deploying ? 'Deploying…' : `▶ Deploy v${draftRevision}`}
              </button>
            </>
          )}
        </div>
      </div>

      {/* ── View mode: rule summary ──────────────────────────────────────── */}
      {mode === 'view' && <RulesSummary ruleSet={ruleSet} />}

      {/* ── Edit mode: form ──────────────────────────────────────────────── */}
      {mode === 'edit' && (
        <div style={{ padding: '16px 18px', display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(260px, 1fr))', gap: 16 }}>
          {/* Read */}
          <div>
            <div style={{
              fontSize: 'var(--text-xs)', fontWeight: 'var(--font-semibold)',
              color: 'var(--text-tertiary)', textTransform: 'uppercase',
              letterSpacing: '0.05em', marginBottom: 10,
            }}>
              Read
            </div>
            <RuleExprSelect label="Read (default)" value={ruleSet.read}   onChange={(v) => setExpr('read')(v ?? false)} collections={collections} />
            <RuleExprSelect label="List override"  value={ruleSet.list}   onChange={setExpr('list')} inherit collections={collections} />
          </div>

          {/* Write */}
          <div>
            <div style={{
              fontSize: 'var(--text-xs)', fontWeight: 'var(--font-semibold)',
              color: 'var(--text-tertiary)', textTransform: 'uppercase',
              letterSpacing: '0.05em', marginBottom: 10,
            }}>
              Write
            </div>
            {isRoleSource && (
              <p role="note" style={{ margin: '0 0 10px', fontSize: 'var(--text-xs)', color: 'var(--status-warning-fg, #b45309)' }}>
                Role source: create, update and delete must be Deny All or role-only (no Auth, Allow, Owner).
                Any role listed here can grant any role in this collection.
              </p>
            )}
            <RuleExprSelect label="Write (default)"  value={ruleSet.write}  onChange={(v) => setExpr('write')(v ?? false)} collections={collections} />
            <RuleExprSelect label="Create override"  value={ruleSet.create} onChange={setExpr('create')} inherit collections={collections} />
            <RuleExprSelect label="Update override"  value={ruleSet.update} onChange={setExpr('update')} inherit collections={collections} />
            <RuleExprSelect label="Delete override"  value={ruleSet.delete} onChange={setExpr('delete')} inherit collections={collections} />
          </div>

          {/* Reference */}
          <div style={{ paddingLeft: 12, borderLeft: '1px solid var(--border-default)' }}>
            <div style={{
              fontSize: 'var(--text-xs)', fontWeight: 'var(--font-semibold)',
              color: 'var(--text-tertiary)', textTransform: 'uppercase',
              letterSpacing: '0.05em', marginBottom: 10,
            }}>
              Reference
            </div>
            <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', lineHeight: 1.65 }}>
              <p style={{ margin: '0 0 6px' }}>
                <strong>Deny-all by default.</strong> Rules must be explicitly opened.
              </p>
              <div style={{ display: 'flex', flexDirection: 'column', gap: 5, marginTop: 10 }}>
                {[
                  { label: 'Allow All',    color: '#22c55e', desc: 'Public access' },
                  { label: 'Auth Only',    color: '#3b82f6', desc: 'Requires valid session' },
                  { label: 'Deny All',     color: '#ef4444', desc: 'Blocked completely' },
                  { label: 'Owner only',   color: '#8b5cf6', desc: 'Document creator (created_by)' },
                  { label: 'Owner field',  color: '#8b5cf6', desc: 'A document field holds the user id' },
                  { label: 'Role',         color: '#8b5cf6', desc: 'Value in <collection>/<user id>' },
                  { label: 'Any / All of', color: '#8b5cf6', desc: 'OR / AND of up to 8 conditions' },
                  { label: 'inherit',      color: '#9ca3af', desc: 'Falls back to Read/Write' },
                ].map(r => (
                  <div key={r.label} style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
                    <RuleBadge expr={undefined} label={r.label} />
                    <span style={{ fontSize: '0.67rem', color: 'var(--text-tertiary)' }}>{r.desc}</span>
                  </div>
                ))}
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Error */}
      {liveRevision !== null && savedRules.live_rules && liveRevision !== draftRevision && (
        <details style={{ margin: '10px 0', fontSize: '0.78rem', color: 'var(--text-secondary)' }}>
          <summary>Active rules v{liveRevision} remain unchanged until deployment</summary>
          <pre style={{ overflowX: 'auto', whiteSpace: 'pre-wrap' }}>{JSON.stringify(savedRules.live_rules, null, 2)}</pre>
        </details>
      )}
      {err && (
        <div role="alert" style={{ padding: '0 18px 12px', color: 'var(--error)', fontSize: 'var(--text-xs)' }}>
          {err}
          {conflict && <button style={{ ...btnStyle('ghost'), marginLeft: 8 }} onClick={() => { setErr(null); setConflict(false); setMode('view'); onUpdated(); }}>Reload and discard local edits</button>}
        </div>
      )}
    </div>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// PAGE — DatabaseRules
// ─────────────────────────────────────────────────────────────────────────────

export default function DatabaseRules() {
  const { id: projectId } = useParams<{ id: string }>();
  return <ProjectRules key={projectId ?? ''} projectId={projectId} />;
}

function ProjectRules({ projectId }: { projectId?: string }) {

  const [rules,   setRules]   = useState<Rules[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadFailed, setLoadFailed] = useState(false);
  const [err,     setErr]     = useState<string | null>(null);
  const [showAdd, setShowAdd] = useState(false);

  // Delete state
  const [deletingRule, setDeletingRule] = useState<Rules | null>(null);
  const [deleting,     setDeleting]     = useState(false);

  // Duplicate state
  const [duplicatingRule, setDuplicatingRule] = useState<Rules | null>(null);

  // Collections (role-picker suggestions) and service-policy role references.
  const [collections, setCollections] = useState<string[]>([]);
  const [policyExprs, setPolicyExprs] = useState<RuleExpr[]>([]);
  useEffect(() => {
    if (!projectId) return;
    databaseService.listCollections(projectId)
      .then((cs) => setCollections(cs.map((c) => c.path || c.name).filter((c) => !!c && !c.includes('/'))))
      .catch(() => setCollections([]));
    securityService.listPolicies(projectId)
      .then((ps) => setPolicyExprs(ps.map((p) => p.expression as RuleExpr)))
      .catch(() => setPolicyExprs([]));
  }, [projectId]);
  const roleSources = collectRoleSources([
    ...rules.flatMap((r) => RULE_KEYS.flatMap((k) => [r.rules[k], r.live_rules?.[k]])),
    ...policyExprs,
  ]);

  const requestGeneration = useRef(0);
  const fetchRules = useCallback(() => {
    if (!projectId) return;
    const generation = ++requestGeneration.current;
    setLoading(true);
    setErr(null);
    setLoadFailed(false);
    databaseService.listRules(projectId)
      .then((items) => { if (generation === requestGeneration.current) setRules(items); })
      .catch((e) => { if (generation === requestGeneration.current) { setLoadFailed(true); setErr(e instanceof Error ? e.message : 'Failed to load rules'); } })
      .finally(() => { if (generation === requestGeneration.current) setLoading(false); });
  }, [projectId]);

  useEffect(() => { fetchRules(); }, [fetchRules]);

  const handleConfirmDelete = async () => {
    if (!projectId || !deletingRule?.collection) return;
    setDeleting(true);
    try {
      await databaseService.deleteRules(projectId, deletingRule.collection, deletingRule.head_revision);
      setDeletingRule(null);
      // Optimistically remove from state, then re-fetch for consistency.
      setRules(prev => prev.filter(r => r.id !== deletingRule.id));
      fetchRules();
    } catch (e) {
      setErr(ruleMutationError(e, 'Failed to delete rules'));
      setDeletingRule(null);
    } finally {
      setDeleting(false);
    }
  };

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 1000 }}>
      {/* Page header */}
      <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', marginBottom: 24 }}>
        <div>
          <h1 style={{ margin: 0, fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
            Security Rules
          </h1>
          <p style={{ margin: '6px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
            Control who can read and write each collection. Default is deny-all.
          </p>
        </div>
        <button style={btnStyle('primary')} onClick={() => setShowAdd(true)}>
          + Add Collection Rules
        </button>
      </div>

      {loading && rules.length === 0 && <div style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)' }}>Loading rules…</div>}
      {err && <p role="alert" style={{ color: 'var(--error)', fontSize: 'var(--text-sm)' }}>{err}{loadFailed && rules.length > 0 ? ' Showing the last loaded rules; local edits are preserved.' : ''} <button style={btnStyle('ghost')} onClick={fetchRules}>Retry refresh</button></p>}

      {roleSources.length > 0 && (
        <div role="note" style={{
          padding: '10px 14px', marginBottom: 14,
          borderRadius: 'var(--radius-md)',
          border: '1px solid var(--border-default)',
          backgroundColor: 'var(--bg-secondary)',
          fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', lineHeight: 1.6,
        }}>
          <strong>Role sources:</strong>{' '}
          {roleSources.map((c, i) => (
            <span key={c}>{i > 0 && ', '}<code style={{ fontFamily: 'monospace' }}>{c}</code></span>
          ))}
          . Roles are read from <code>&lt;collection&gt;/&lt;user id&gt;</code>. Their create, update and delete rules must be
          Deny All or role-only; deploys that break this fail with “Role source not protected”. Create the first
          administrator's role document in Database → Data or with a trusted server key. Documents to review are listed
          in Project Settings → Security.
        </div>
      )}

      {(rules.length > 0 || !loading) && projectId && (
        <>
          {/* Default rules first */}
          {rules.filter(r => !r.collection).map(r => (
            <RulesCard
              key={r.id}
              rules={r}
              projectId={projectId}
              onUpdated={fetchRules}
              onDelete={setDeletingRule}
              onDuplicate={setDuplicatingRule}
              collections={collections}
              roleSources={roleSources}
              snapshotStale={loadFailed || loading}
            />
          ))}

          {/* Collection-specific rules */}
          {rules.filter(r => !!r.collection).map(r => (
            <RulesCard
              key={r.id}
              rules={r}
              projectId={projectId}
              onUpdated={fetchRules}
              onDelete={setDeletingRule}
              onDuplicate={setDuplicatingRule}
              collections={collections}
              roleSources={roleSources}
              snapshotStale={loadFailed || loading}
            />
          ))}

          {rules.length === 0 && (
            <div style={{
              textAlign: 'center',
              padding: '60px 20px',
              border: '1px dashed var(--border-default)',
              borderRadius: 'var(--radius-lg)',
              color: 'var(--text-tertiary)',
              fontSize: 'var(--text-sm)',
            }}>
              No rules configured. All access is denied by default.
            </div>
          )}
        </>
      )}

      {/* Modals */}
      {showAdd && projectId && (
        <AddCollectionRulesModal
          projectId={projectId}
          onCreated={fetchRules}
          onClose={() => setShowAdd(false)}
        />
      )}

      {duplicatingRule && projectId && (
        <DuplicateRuleModal
          sourceRules={duplicatingRule}
          projectId={projectId}
          onCreated={fetchRules}
          onClose={() => setDuplicatingRule(null)}
        />
      )}

      {deletingRule && deletingRule.collection && (
        <ConfirmDeleteModal
          collection={deletingRule.collection}
          onConfirm={handleConfirmDelete}
          onClose={() => setDeletingRule(null)}
          deleting={deleting}
        />
      )}
    </div>
  );
}
