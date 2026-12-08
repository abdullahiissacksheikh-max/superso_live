// Policy / rule expression model shared by the dashboard expression picker
// (ARCH-09, workstream D). Free of React and imports so it can be unit-tested
// (tests/security). Mirrors backend/internal/authz/expr.go; the server is the
// authority (INVALID_RULES / INVALID_POLICY), these checks give early feedback.
//
// Grammar (JSON):
//   true | false | "public" | "auth" | "owner"
//   {"owner_field": "<field>"}
//   {"role": {"collection": "<c>", "field": "<f>", "in": ["<v>", ...]}}
//   {"any": [e, ...]} | {"all": [e, ...]}

/** Wire form of an expression (database rules and service policies). */
export type PolicyExpr =
  | boolean
  | string
  | { owner_field: string }
  | { role: { collection: string; field: string; in: string[] } }
  | { any: PolicyExpr[] }
  | { all: PolicyExpr[] };

/** Limits enforced by the backend (authz.MaxDepth / MaxLeaves / maxRoleValues / maxNameLen). */
export const MAX_DEPTH = 3;
export const MAX_CONDITIONS = 8;
export const MAX_ROLE_VALUES = 32;
export const MAX_NAME_LENGTH = 128;

/** 'rule' = database rules (ownership allowed); 'service' = project policies (no resource document). */
export type ExprMode = 'rule' | 'service';

export type ExprNode =
  | { kind: 'allow' }
  | { kind: 'deny' }
  | { kind: 'auth' }
  | { kind: 'owner' }
  | { kind: 'owner_field'; field: string }
  | { kind: 'role'; collection: string; field: string; values: string[] }
  | { kind: 'any' | 'all'; children: ExprNode[] }
  | { kind: 'unknown'; raw: unknown };

export type ExprKind = ExprNode['kind'];

const isObject = (v: unknown): v is Record<string, unknown> =>
  typeof v === 'object' && v !== null && !Array.isArray(v);

/** Lenient conversion of a stored value into an editor node. Unknown forms are kept as 'unknown'. */
export function parseExpr(v: unknown): ExprNode {
  if (v === null || v === undefined) return { kind: 'deny' };
  if (typeof v === 'boolean') return v ? { kind: 'allow' } : { kind: 'deny' };
  if (typeof v === 'string') {
    switch (v) {
      case 'public':
      case 'true':
        return { kind: 'allow' };
      case 'false':
      case 'deny':
        return { kind: 'deny' };
      case 'auth':
      case 'authenticated':
        return { kind: 'auth' };
      case 'owner':
        return { kind: 'owner' };
    }
    return { kind: 'unknown', raw: v };
  }
  if (isObject(v)) {
    const keys = Object.keys(v);
    if (keys.length !== 1) return { kind: 'unknown', raw: v };
    const [key] = keys;
    const val = v[key];
    if (key === 'owner_field' && typeof val === 'string') return { kind: 'owner_field', field: val };
    if (key === 'role' && isObject(val)) {
      const { collection, field, in: values } = val;
      const extra = Object.keys(val).some((k) => k !== 'collection' && k !== 'field' && k !== 'in');
      if (
        !extra &&
        typeof collection === 'string' &&
        typeof field === 'string' &&
        Array.isArray(values) &&
        values.every((x) => typeof x === 'string')
      ) {
        return { kind: 'role', collection, field, values: [...values] };
      }
    }
    if ((key === 'any' || key === 'all') && Array.isArray(val)) {
      return { kind: key, children: val.map(parseExpr) };
    }
  }
  return { kind: 'unknown', raw: v };
}

/** Editor node → canonical wire form. */
export function serializeExpr(n: ExprNode): PolicyExpr {
  switch (n.kind) {
    case 'allow':
      return true;
    case 'deny':
      return false;
    case 'auth':
      return 'auth';
    case 'owner':
      return 'owner';
    case 'owner_field':
      return { owner_field: n.field };
    case 'role':
      return { role: { collection: n.collection, field: n.field, in: [...n.values] } };
    case 'any':
      return { any: n.children.map(serializeExpr) };
    case 'all':
      return { all: n.children.map(serializeExpr) };
    case 'unknown':
      return n.raw as PolicyExpr;
  }
}

/** Default node for a kind chosen in the picker. */
export function emptyNode(kind: ExprKind): ExprNode {
  switch (kind) {
    case 'owner_field':
      return { kind, field: '' };
    case 'role':
      return { kind, collection: '', field: '', values: [] };
    case 'any':
    case 'all':
      return { kind, children: [{ kind: 'auth' }] };
    case 'unknown':
      return { kind, raw: null };
    default:
      return { kind } as ExprNode;
  }
}

export function validName(s: string): boolean {
  return s !== '' && new TextEncoder().encode(s).length <= MAX_NAME_LENGTH && s.trim() === s && !/[/\\]/.test(s);
}

/** Number of conditions (leaves) in a node. */
export function countConditions(n: ExprNode): number {
  return n.kind === 'any' || n.kind === 'all' ? n.children.reduce((s, c) => s + countConditions(c), 0) : 1;
}

/** Levels including leaves: a leaf is 1, any[leaf] is 2. */
export function exprDepth(n: ExprNode): number {
  return n.kind === 'any' || n.kind === 'all' ? 1 + Math.max(0, ...n.children.map(exprDepth)) : 1;
}

export function usesOwnership(n: ExprNode): boolean {
  if (n.kind === 'owner' || n.kind === 'owner_field') return true;
  return (n.kind === 'any' || n.kind === 'all') && n.children.some(usesOwnership);
}

/** Collections an expression reads roles from (role sources). */
export function roleCollections(n: ExprNode): string[] {
  const out: string[] = [];
  const walk = (x: ExprNode) => {
    if (x.kind === 'role' && x.collection && !out.includes(x.collection)) out.push(x.collection);
    if (x.kind === 'any' || x.kind === 'all') x.children.forEach(walk);
  };
  walk(n);
  return out;
}

/**
 * Validation messages for a node (empty = valid). Mirrors authz.Parse plus
 * the service-policy rule that ownership forms are rejected.
 */
export function validateExpr(n: ExprNode, mode: ExprMode): string[] {
  const errors: string[] = [];
  const add = (m: string) => {
    if (!errors.includes(m)) errors.push(m);
  };
  const walk = (x: ExprNode, depth: number) => {
    switch (x.kind) {
      case 'owner':
      case 'owner_field':
        if (mode === 'service') add('Owner conditions have no meaning here: there is no resource document. Use a role or "Any signed-in user".');
        if (x.kind === 'owner_field' && !validName(x.field)) add('Owner field needs a field name (no spaces at the ends, no "/" or "\\").');
        break;
      case 'role':
        if (!validName(x.collection)) add('Role condition needs a collection name.');
        if (!validName(x.field)) add('Role condition needs a field name.');
        if (x.values.length === 0) add('Role condition needs at least one value.');
        else if (x.values.length > MAX_ROLE_VALUES) add(`A role condition accepts at most ${MAX_ROLE_VALUES} values.`);
        if (x.values.some((v) => !validName(v))) add('Role values must be non-empty names without "/" or "\\".');
        break;
      case 'any':
      case 'all':
        if (depth >= MAX_DEPTH) add(`Conditions can be nested at most ${MAX_DEPTH} levels deep.`);
        if (x.children.length === 0) add(`"${x.kind === 'any' ? 'Any of' : 'All of'}" needs at least one condition.`);
        x.children.forEach((c) => walk(c, depth + 1));
        break;
      case 'unknown':
        add('This expression is not supported. Choose one of the listed options.');
        break;
    }
  };
  walk(n, 1);
  if (countConditions(n) > MAX_CONDITIONS) add(`At most ${MAX_CONDITIONS} conditions are allowed.`);
  return errors;
}

/** Short label for badges and summaries. */
export function describeExpr(n: ExprNode, mode: ExprMode = 'rule'): string {
  switch (n.kind) {
    case 'allow':
      return 'Allow All';
    case 'deny':
      return mode === 'service' ? 'No one (trusted server key only)' : 'Deny All';
    case 'auth':
      return mode === 'service' ? 'Any signed-in user' : 'Auth Only';
    case 'owner':
      return 'Owner only';
    case 'owner_field':
      return `Owner field: ${n.field || '…'}`;
    case 'role':
      return `Role ${n.collection || '…'}.${n.field || '…'} in [${n.values.join(', ')}]`;
    case 'any':
    case 'all':
      return `${n.kind === 'any' ? 'Any of' : 'All of'}: ${n.children.map((c) => describeExpr(c, mode)).join(n.kind === 'any' ? ' OR ' : ' AND ')}`;
    case 'unknown':
      return 'Unsupported expression';
  }
}

/** Kinds offered in the picker at a given depth (1 = top level). */
export function kindOptions(mode: ExprMode, depth: number): { kind: ExprKind; label: string }[] {
  const opts: { kind: ExprKind; label: string }[] = [
    { kind: 'deny', label: mode === 'service' ? 'No one (trusted server key only)' : 'Deny All — no one' },
    { kind: 'auth', label: mode === 'service' ? 'Any signed-in user' : 'Auth Only — signed-in users' },
    { kind: 'allow', label: mode === 'service' ? 'Anyone (public)' : 'Allow All — public' },
  ];
  if (mode === 'rule') {
    opts.push({ kind: 'owner', label: 'Owner only — the user who created the document' });
    opts.push({ kind: 'owner_field', label: 'Owner field… — document field holds the user id' });
  }
  opts.push({ kind: 'role', label: 'Role in collection…' });
  if (depth < MAX_DEPTH) {
    opts.push({ kind: 'any', label: 'Any of… (OR)' });
    opts.push({ kind: 'all', label: 'All of… (AND)' });
  }
  return opts;
}

/** Splits a comma-separated list of role values (trimmed, empty entries dropped, de-duplicated). */
export function parseRoleValues(text: string): string[] {
  const out: string[] = [];
  for (const part of text.split(',')) {
    const v = part.trim();
    if (v && !out.includes(v)) out.push(v);
  }
  return out;
}

/** Stable JSON preview. */
export function exprJson(v: PolicyExpr | undefined): string {
  return v === undefined ? '(inherit)' : JSON.stringify(v, null, 2);
}
