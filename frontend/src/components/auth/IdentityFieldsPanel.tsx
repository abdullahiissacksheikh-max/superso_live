import { useEffect, useState } from 'react';
import { authIdentityFieldService } from '../../services/auth-module.service';
import type { IdentityField } from '../../types/auth-module.types';

const blank = (): IdentityField => ({ key: '', type: 'string', required: false, visible_to_user: true, writable_by_user: true, max_length: 256 });
const reserved = new Set(['role', 'admin', 'verified', 'status', 'project_id', 'user_id', 'id', 'password', 'password_hash', 'otp', 'token', 'email', 'phone', 'username', 'full_name']);

export default function IdentityFieldsPanel({ projectId, onSaved }: { projectId: string; onSaved: (fields: IdentityField[]) => void }) {
  const [fields, setFields] = useState<IdentityField[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [loaded, setLoaded] = useState(false);
  useEffect(() => {
    let active = true;
    authIdentityFieldService.list(projectId).then(data => { if (active) { setFields(data); onSaved(data); setLoaded(true); } }).catch(e => { if (active) setError(e instanceof Error ? e.message : 'Could not load custom fields'); });
    return () => { active = false; };
  }, [projectId, onSaved]);

  function patch(index: number, change: Partial<IdentityField>) { setFields(current => current.map((field, i) => i === index ? { ...field, ...change } : field)); }
  async function save() {
    setError('');
    if (fields.some(f => !/^[a-z][a-z0-9_]{0,39}$/.test(f.key))) { setError('Field keys must start with a lowercase letter and use lowercase letters, numbers, or underscores.'); return; }
    if (fields.some(f => reserved.has(f.key) || f.key.includes('secret') || f.key.includes('credential'))) { setError('Reserved identity, credential, and authorization field names cannot be used.'); return; }
    if (new Set(fields.map(f => f.key)).size !== fields.length) { setError('Each field key must be unique.'); return; }
    if (fields.some(f => f.max_length < 1 || f.max_length > 2048)) { setError('Max length must be between 1 and 2048.'); return; }
    setBusy(true);
    try { const saved = await authIdentityFieldService.replace(projectId, fields); setFields(saved); onSaved(saved); }
    catch (e) { setError(e instanceof Error ? e.message : 'Could not save fields'); }
    finally { setBusy(false); }
  }
  return <section aria-label="Custom user fields" style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: 16, marginBottom: 20, background: 'var(--bg-secondary)' }}>
    <h2 style={{ margin: '0 0 6px', fontSize: 'var(--text-base)' }}>Custom user fields</h2>
    <p style={{ margin: '0 0 12px', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>Define profile fields accepted during registration and profile updates. Owner-only fields are hidden from end users. Role and authorization fields are reserved.</p>
    {error && <p role="alert" style={{ color: 'var(--error)' }}>{error}</p>}
    {!loaded && !error && <p>Loading fields…</p>}
    {fields.map((field, i) => <div key={i} style={{ display: 'flex', flexWrap: 'wrap', gap: 8, alignItems: 'end', marginBottom: 10 }}>
      <label>Key<input aria-label={`Field ${i + 1} key`} value={field.key} onChange={e => patch(i, { key: e.target.value })} /></label>
      <label>Type<select aria-label={`Field ${i + 1} type`} value={field.type} onChange={e => patch(i, { type: e.target.value as IdentityField['type'], default_value: undefined })}><option value="string">Text</option><option value="number">Number</option><option value="boolean">Yes/No</option></select></label>
      <label>Max length<input aria-label={`Field ${i + 1} max length`} type="number" min="1" max="2048" value={field.max_length} disabled={field.type !== 'string'} onChange={e => patch(i, { max_length: Number(e.target.value) })} /></label>
      <label>Default value{field.type === 'boolean'
        ? <select aria-label={`Field ${i + 1} default`} value={field.default_value === undefined ? '' : String(field.default_value)} onChange={e => patch(i, { default_value: e.target.value === '' ? undefined : e.target.value === 'true' })}><option value="">None</option><option value="true">Yes</option><option value="false">No</option></select>
        : <input aria-label={`Field ${i + 1} default`} type={field.type === 'number' ? 'number' : 'text'} value={field.default_value === undefined ? '' : String(field.default_value)} onChange={e => patch(i, { default_value: e.target.value === '' ? undefined : field.type === 'number' ? Number(e.target.value) : e.target.value })} />}</label>
      <label><input type="checkbox" checked={field.required} onChange={e => patch(i, { required: e.target.checked })} /> Required</label>
      <label><input type="checkbox" checked={field.visible_to_user} onChange={e => patch(i, { visible_to_user: e.target.checked })} /> Visible to user</label>
      <label><input type="checkbox" checked={field.writable_by_user} onChange={e => patch(i, { writable_by_user: e.target.checked })} /> User editable</label>
      <button type="button" onClick={() => setFields(current => current.filter((_, n) => n !== i))}>Remove</button>
    </div>)}
    <div style={{ display: 'flex', gap: 8 }}><button type="button" onClick={() => setFields(current => [...current, blank()])} disabled={!loaded || fields.length >= 32}>Add field</button><button type="button" onClick={save} disabled={!loaded || busy}>{busy ? 'Saving…' : 'Save fields'}</button></div>
  </section>;
}
