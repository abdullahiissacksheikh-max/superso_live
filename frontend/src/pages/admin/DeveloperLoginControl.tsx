import { useEffect, useRef, useState } from 'react';
import Button from '../../components/ui/Button';
import api from '../../services/api';

type Policy = { enabled: boolean; updated_at: string | null };
const path = '/admin/developer-login';

export default function DeveloperLoginControl() {
  const [policy, setPolicy] = useState<Policy | null>(null);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const [busy, setBusy] = useState(false);
  const pending = useRef(false);
  useEffect(() => {
    const abort = new AbortController();
    api.get<{ data: Policy }>(path, { signal: abort.signal })
      .then(({ data }) => setPolicy(data.data))
      .catch(() => { if (!abort.signal.aborted) setError('Developer login setting unavailable. Reload to retry.'); });
    return () => abort.abort();
  }, []);

  async function toggle() {
    if (!policy || pending.current) return;
    const enabled = !policy.enabled;
    if (!enabled && !window.confirm('Turn Developer Login Access OFF? This will end existing developer sessions. Super Admin access will stay available.')) return;
    pending.current = true;
    setBusy(true);
    setError('');
    setNotice('');
    try {
      const { data } = await api.put<{ data: Policy }>(path, { enabled });
      setPolicy(data.data);
      setNotice('Developer Login Access is ' + (data.data.enabled ? 'ON.' : 'OFF.'));
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not save the setting.');
    } finally {
      pending.current = false;
      setBusy(false);
    }
  }

  return <section className="admin-panel" aria-labelledby="developer-login-heading">
    <h2 id="developer-login-heading">Developer Access Control</h2>
    <p>Global access does not change individual developer account status or Super Admin access.</p>
    {policy && <>
      <Button type="button" role="switch" aria-label="Developer Login Access"
        aria-checked={policy.enabled} disabled={busy} onClick={() => void toggle()}>
        Developer Login Access: {policy.enabled ? 'ON' : 'OFF'}
      </Button>
      <p className="admin-muted">{policy.updated_at ? 'Last updated: ' + new Date(policy.updated_at).toLocaleString() : 'Last updated: Default setting'}</p>
    </>}
    {!policy && !error && <p role="status">Loading Developer Login Access…</p>}
    {error && <p role="alert">{error}</p>}
    {notice && <p role="status">{notice}</p>}
  </section>;
}
