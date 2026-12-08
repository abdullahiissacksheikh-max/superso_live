import { useEffect, useId, useState } from 'react';
import {
  MAX_CONDITIONS,
  countConditions,
  emptyNode,
  exprJson,
  kindOptions,
  parseExpr,
  parseRoleValues,
  serializeExpr,
  validateExpr,
  type ExprKind,
  type ExprMode,
  type ExprNode,
  type PolicyExpr,
} from './policyExpression';

/**
 * Structured expression picker (ARCH-09). One component for database rules
 * (mode "rule") and service policies (mode "service": ownership options are
 * not offered). Controlled by the wire value; shows a JSON preview.
 */
export interface ExpressionPickerProps {
  label: string;
  value: PolicyExpr | undefined;
  onChange: (next: PolicyExpr | undefined) => void;
  mode: ExprMode;
  /** Adds an "(inherit)" choice that maps to undefined (database rule overrides). */
  allowInherit?: boolean;
  inheritLabel?: string;
  /** Known collection names offered for role conditions. */
  collections?: string[];
  disabled?: boolean;
  /** Hide the JSON preview (e.g. compact grids). */
  hidePreview?: boolean;
}

const controlStyle: React.CSSProperties = {
  width: '100%',
  height: 34,
  padding: '0 10px',
  borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-control, var(--border-default))',
  backgroundColor: 'var(--bg-input, var(--bg-primary))',
  color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)',
  outline: 'none',
  boxSizing: 'border-box',
};

const smallLabel: React.CSSProperties = {
  display: 'block',
  fontSize: 'var(--text-xs)',
  color: 'var(--text-secondary)',
  marginBottom: 4,
  fontWeight: 'var(--font-medium)',
};

const linkBtn: React.CSSProperties = {
  border: '1px solid var(--border-subtle, var(--border-default))',
  background: 'transparent',
  color: 'var(--text-secondary)',
  borderRadius: 'var(--radius-md)',
  padding: '3px 10px',
  fontSize: 'var(--text-xs)',
  cursor: 'pointer',
};

export default function ExpressionPicker({
  label,
  value,
  onChange,
  mode,
  allowInherit,
  inheritLabel = '(inherit from read / write)',
  collections = [],
  disabled,
  hidePreview,
}: ExpressionPickerProps) {
  const baseId = useId();
  const inherited = allowInherit && value === undefined;
  const node = parseExpr(value);
  const errors = inherited ? [] : validateExpr(node, mode);
  const total = inherited ? 0 : countConditions(node);
  const datalistId = `${baseId}-collections`;

  const update = (n: ExprNode) => onChange(serializeExpr(n));

  return (
    <div style={{ marginBottom: 12 }} role="group" aria-labelledby={`${baseId}-label`}>
      <span id={`${baseId}-label`} style={smallLabel}>{label}</span>
      {collections.length > 0 && (
        <datalist id={datalistId}>
          {collections.map((c) => <option key={c} value={c} />)}
        </datalist>
      )}
      {allowInherit && (
        <label style={{ display: 'flex', alignItems: 'center', gap: 6, fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginBottom: 6 }}>
          <input
            type="checkbox"
            checked={!!inherited}
            disabled={disabled}
            onChange={(e) => onChange(e.target.checked ? undefined : false)}
          />
          {inheritLabel}
        </label>
      )}
      {!inherited && (
        <NodeEditor
          node={node}
          onChange={update}
          mode={mode}
          depth={1}
          path={label}
          canAdd={total < MAX_CONDITIONS}
          datalistId={collections.length > 0 ? datalistId : undefined}
          disabled={disabled}
        />
      )}
      {errors.length > 0 && (
        <ul role="alert" style={{ margin: '6px 0 0', paddingLeft: 18, color: 'var(--status-danger-fg, var(--error))', fontSize: 'var(--text-xs)' }}>
          {errors.map((e) => <li key={e}>{e}</li>)}
        </ul>
      )}
      {!hidePreview && (
        <details style={{ marginTop: 6 }}>
          <summary style={{ cursor: 'pointer', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary, var(--text-muted))' }}>
            JSON preview
          </summary>
          <pre
            aria-label={`${label} JSON`}
            style={{
              margin: '6px 0 0',
              padding: '8px 10px',
              borderRadius: 'var(--radius-md)',
              backgroundColor: 'var(--bg-raised, var(--bg-overlay))',
              border: '1px solid var(--border-subtle, var(--border-default))',
              fontFamily: 'var(--font-mono, monospace)',
              fontSize: '0.72rem',
              color: 'var(--text-secondary)',
              whiteSpace: 'pre-wrap',
              overflowX: 'auto',
              userSelect: 'all',
            }}
          >
            {exprJson(inherited ? undefined : value === undefined ? serializeExpr(node) : value)}
          </pre>
        </details>
      )}
    </div>
  );
}

function NodeEditor({
  node,
  onChange,
  mode,
  depth,
  path,
  canAdd,
  datalistId,
  disabled,
}: {
  node: ExprNode;
  onChange: (n: ExprNode) => void;
  mode: ExprMode;
  depth: number;
  path: string;
  canAdd: boolean;
  datalistId?: string;
  disabled?: boolean;
}) {
  const options = kindOptions(mode, depth);
  // A stored kind that is not offered here (e.g. "owner" in a service policy) stays visible so it can be replaced.
  const current = node.kind;
  const offered = options.some((o) => o.kind === current);

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
      <select
        aria-label={`${path}: condition type`}
        value={current}
        disabled={disabled}
        style={controlStyle}
        onChange={(e) => onChange(emptyNode(e.target.value as ExprKind))}
      >
        {!offered && (
          <option value={current} disabled>
            {current === 'unknown' ? 'Unsupported expression' : `${current} (not allowed here)`}
          </option>
        )}
        {options.map((o) => <option key={o.kind} value={o.kind}>{o.label}</option>)}
      </select>

      {node.kind === 'owner_field' && (
        <TextField
          label="Field holding the user id"
          ariaLabel={`${path}: owner field`}
          value={node.field}
          placeholder="e.g. user_id"
          disabled={disabled}
          onChange={(field) => onChange({ ...node, field })}
        />
      )}

      {node.kind === 'role' && (
        <RoleEditor node={node} onChange={onChange} path={path} datalistId={datalistId} disabled={disabled} />
      )}

      {(node.kind === 'any' || node.kind === 'all') && (
        <div
          style={{
            borderLeft: '2px solid var(--border-subtle, var(--border-default))',
            paddingLeft: 10,
            display: 'flex',
            flexDirection: 'column',
            gap: 8,
          }}
        >
          {node.children.map((child, i) => {
            const childPath = `${path} › ${node.kind === 'any' ? 'any' : 'all'} #${i + 1}`;
            return (
              <div key={i} style={{ display: 'flex', gap: 6, alignItems: 'flex-start' }}>
                <div style={{ flex: 1, minWidth: 0 }}>
                  <NodeEditor
                    node={child}
                    mode={mode}
                    depth={depth + 1}
                    path={childPath}
                    canAdd={canAdd}
                    datalistId={datalistId}
                    disabled={disabled}
                    onChange={(c) => onChange({ ...node, children: node.children.map((x, j) => (j === i ? c : x)) })}
                  />
                </div>
                <button
                  type="button"
                  style={linkBtn}
                  disabled={disabled || node.children.length <= 1}
                  aria-label={`Remove ${childPath}`}
                  onClick={() => onChange({ ...node, children: node.children.filter((_, j) => j !== i) })}
                >
                  Remove
                </button>
              </div>
            );
          })}
          <div>
            <button
              type="button"
              style={linkBtn}
              disabled={disabled || !canAdd}
              title={canAdd ? undefined : `At most ${MAX_CONDITIONS} conditions`}
              onClick={() => onChange({ ...node, children: [...node.children, { kind: 'auth' }] })}
            >
              + Add condition
            </button>
          </div>
        </div>
      )}

      {node.kind === 'unknown' && (
        <code style={{ fontSize: '0.72rem', color: 'var(--text-tertiary, var(--text-muted))', wordBreak: 'break-all' }}>
          {JSON.stringify(node.raw)}
        </code>
      )}
    </div>
  );
}

function RoleEditor({
  node,
  onChange,
  path,
  datalistId,
  disabled,
}: {
  node: Extract<ExprNode, { kind: 'role' }>;
  onChange: (n: ExprNode) => void;
  path: string;
  datalistId?: string;
  disabled?: boolean;
}) {
  // Keep the raw text while typing; resync when the values change elsewhere.
  const [text, setText] = useState(node.values.join(', '));
  const joined = node.values.join('\u0000');
  useEffect(() => {
    setText((t) => (parseRoleValues(t).join('\u0000') === joined ? t : joined.split('\u0000').filter(Boolean).join(', ')));
  }, [joined]);

  return (
    <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(120px, 1fr))', gap: 6 }}>
      <TextField
        label="Collection"
        ariaLabel={`${path}: role collection`}
        value={node.collection}
        placeholder="e.g. members"
        list={datalistId}
        disabled={disabled}
        onChange={(collection) => onChange({ ...node, collection })}
      />
      <TextField
        label="Field"
        ariaLabel={`${path}: role field`}
        value={node.field}
        placeholder="e.g. role"
        disabled={disabled}
        onChange={(field) => onChange({ ...node, field })}
      />
      <TextField
        label="Values (comma-separated)"
        ariaLabel={`${path}: role values`}
        value={text}
        placeholder="e.g. admin, teacher"
        disabled={disabled}
        onChange={(t) => {
          setText(t);
          onChange({ ...node, values: parseRoleValues(t) });
        }}
      />
    </div>
  );
}

function TextField({
  label,
  ariaLabel,
  value,
  placeholder,
  list,
  disabled,
  onChange,
}: {
  label: string;
  ariaLabel: string;
  value: string;
  placeholder?: string;
  list?: string;
  disabled?: boolean;
  onChange: (v: string) => void;
}) {
  return (
    <label style={{ display: 'block', minWidth: 0 }}>
      <span style={{ ...smallLabel, marginBottom: 2 }}>{label}</span>
      <input
        type="text"
        aria-label={ariaLabel}
        value={value}
        placeholder={placeholder}
        list={list}
        disabled={disabled}
        onChange={(e) => onChange(e.target.value)}
        style={controlStyle}
      />
    </label>
  );
}
