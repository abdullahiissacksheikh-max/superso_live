import { useEffect, useState } from 'react';
import { authIdentityFieldService, authUserService } from '../../services/auth-module.service';
import type { AuthUser, IdentityField } from '../../types/auth-module.types';

export default function UserMetadataPanel({ projectId, user, onSaved }: { projectId: string; user: AuthUser; onSaved: (user: AuthUser) => void }) {
  const [fields, setFields] = useState<IdentityField[]>([]);
  const [draft, setDraft] = useState<Record<string, string>>({});
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    let active = true;
    authIdentityFieldService.list(projectId).then(data => { if (active) setFields(data); }).catch(e => { if (active) setError(e instanceof Error ? e.message : 'Could not load fields'); });
    return () => { active = false; };
  }, [projectId]);
  useEffect(() => {
    setDraft(Object.fromEntries(Object.entries(user.metadata ?? {}).map(([key, value]) => [key, String(value)])));
  }, [user.id, user.metadata]);
  async function save() {
    const metadata: Record<string, string | number | boolean> = {};
    for (const field of fields) {
      const raw = draft[field.key]?.trim() ?? '';
      if (!raw) continue;
      if (field.type === 'number') {
        const n = Number(raw);
        if (!Number.isFinite(n)) { setError(`${field.key} must be a number`); return; }
        metadata[field.key] = n;
      } else metadata[field.key] = field.type === 'boolean' ? raw === 'true' : raw;
    }
    setBusy(true); setError('');
    try { onSaved(await authUserService.updateMetadata(projectId, user.id, metadata)); }
    catch (e) { setError(e instanceof Error ? e.message : 'Could not save metadata'); }
    finally { setBusy(false); }
  }
  if (fields.length === 0 && !error) return null;
  return <section aria-label="User custom fields" style={{ background: 'var(--bg-secondary)', border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: 16, marginBottom: 24 }}>
    <h2 style={{ margin: '0 0 8px', fontSize: 'var(--text-base)' }}>Custom profile fields</h2>
    {error && <p role="alert" style={{ color: 'var(--error)' }}>{error}</p>}
    <div style={{ display: 'flex', flexWrap: 'wrap', gap: 12 }}>
      {fields.map(field => <label key={field.key} style={{ display: 'grid', gap: 4, minWidth: 170 }}>{field.key}{!field.visible_to_user && ' (owner only)'}
        {field.type === 'boolean' ? <select value={draft[field.key] ?? ''} onChange={e => setDraft(d => ({ ...d, [field.key]: e.target.value }))}><option value="">Unset</option><option value="true">Yes</option><option value="false">No</option></select>
          : <input type={field.type === 'number' ? 'number' : 'text'} maxLength={field.type === 'string' ? field.max_length : undefined} value={draft[field.key] ?? ''} onChange={e => setDraft(d => ({ ...d, [field.key]: e.target.value }))} />}
      </label>)}
    </div>
    <button type="button" disabled={busy} onClick={save} style={{ marginTop: 12 }}>{busy ? 'Saving…' : 'Save custom fields'}</button>
  </section>;
}
