import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import {
  listBuckets, listFiles, deleteFile, uploadFile,
  type StorageBucket, type StorageFile,
} from '../../../services/storage.service';

export default function StorageFiles() {
  const { id: projectId } = useParams<{ id: string }>();
  const [buckets, setBuckets] = useState<StorageBucket[]>([]);
  const [selectedBucket, setSelectedBucket] = useState('');
  const [files, setFiles] = useState<StorageFile[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(false);
  const [uploading, setUploading] = useState(false);
  const [error, setError] = useState('');
  const [offset, setOffset] = useState(0);
  const limit = 20;

  useEffect(() => {
    if (!projectId) return;
    listBuckets(projectId)
      .then((r) => {
        setBuckets(r.data.data);
        if (r.data.data.length > 0) setSelectedBucket(r.data.data[0].id);
      })
      .catch(() => setError('Failed to load buckets'));
  }, [projectId]);

  useEffect(() => {
    if (!projectId || !selectedBucket) return;
    setLoading(true);
    listFiles(projectId, selectedBucket, { limit, offset })
      .then((r) => { setFiles(r.data.data.files); setTotal(r.data.data.total); })
      .catch(() => setError('Failed to load files'))
      .finally(() => setLoading(false));
  }, [projectId, selectedBucket, offset]);

  const handleUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    if (!projectId || !selectedBucket || !e.target.files?.[0]) return;
    const file = e.target.files[0];
    setUploading(true);
    const fd = new FormData();
    fd.append('file', file);
    fd.append('bucket_id', selectedBucket);
    fd.append('path', '/');
    try {
      await uploadFile(projectId, fd);
      setOffset(0);
      // Reload files
      const r = await listFiles(projectId, selectedBucket, { limit, offset: 0 });
      setFiles(r.data.data.files);
      setTotal(r.data.data.total);
    } catch (err) {
      // Surface the backend's precise error (e.g. "cloudinary: provider not
      // configured") instead of a generic message — this is the exact detail
      // needed to diagnose provider configuration problems.
      const msg = err instanceof Error ? err.message : 'Upload failed';
      setError(
        msg.toLowerCase().includes('provider not configured')
          ? `${msg}. Go to Storage → Providers and save your Cloudinary Cloud Name and Upload Preset first.`
          : msg,
      );
    } finally {
      setUploading(false);
      e.target.value = '';
    }
  };

  const handleDelete = async (f: StorageFile) => {
    if (!projectId || !confirm(`Delete "${f.name}"?`)) return;
    try {
      await deleteFile(projectId, f.id);
      setFiles((prev) => prev.filter((x) => x.id !== f.id));
      setTotal((t) => t - 1);
    } catch {
      setError('Failed to delete file');
    }
  };

  const mimeIcon = (mime: string) => {
    if (mime.startsWith('image/')) return '🖼';
    if (mime.startsWith('video/')) return '🎥';
    if (mime.startsWith('audio/')) return '🎵';
    if (mime.includes('pdf')) return '📄';
    if (mime.includes('zip') || mime.includes('gzip') || mime.includes('tar')) return '🗜';
    return '📁';
  };

  return (
    <div style={{ padding: 32 }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24 }}>
        <div>
          <h2 style={{ margin: 0, fontSize: '1.2rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>Files</h2>
          <p style={{ margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
            {total} file{total !== 1 ? 's' : ''} in selected bucket
          </p>
        </div>
        <div style={{ display: 'flex', gap: 12, alignItems: 'center' }}>
          <select
            value={selectedBucket}
            onChange={(e) => { setSelectedBucket(e.target.value); setOffset(0); }}
            style={{
              padding: '7px 12px', borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)', background: 'var(--bg-secondary)',
              color: 'var(--text-primary)', fontSize: 'var(--text-sm)',
            }}
          >
            {buckets.map((b) => <option key={b.id} value={b.id}>{b.name}</option>)}
          </select>
          <label style={{
            padding: '8px 16px', borderRadius: 'var(--radius-md)', border: 'none',
            background: 'var(--accent)', color: 'var(--text-on-accent)', fontSize: 'var(--text-sm)',
            fontWeight: 'var(--font-medium)', cursor: 'pointer', whiteSpace: 'nowrap',
            opacity: uploading ? 0.6 : 1,
          }}>
            {uploading ? 'Uploading…' : 'Upload File'}
            <input type="file" onChange={handleUpload} style={{ display: 'none' }} disabled={uploading} />
          </label>
        </div>
      </div>

      {error && <div style={{ marginBottom: 16, color: 'var(--error)', fontSize: 'var(--text-sm)' }}>{error}</div>}

      {!selectedBucket ? (
        <div style={{ textAlign: 'center', padding: '60px 0', color: 'var(--text-secondary)' }}>Create a bucket first to upload files.</div>
      ) : loading ? (
        <div style={{ padding: 32, color: 'var(--text-secondary)' }}>Loading…</div>
      ) : files.length === 0 ? (
        <div style={{ textAlign: 'center', padding: '60px 0', color: 'var(--text-secondary)' }}>No files in this bucket yet.</div>
      ) : (
        <>
          <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden' }}>
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr style={{ borderBottom: '1px solid var(--border-default)', background: 'var(--bg-secondary)' }}>
                  {['', 'Name', 'Type', 'Size', 'Provider', 'Public', 'Uploaded', ''].map((h, i) => (
                    <th key={i} style={{ padding: '10px 16px', textAlign: 'left', fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)' }}>{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {files.map((f) => (
                  <tr key={f.id} style={{ borderBottom: '1px solid var(--border-subtle)' }}>
                    <td style={{ padding: '10px 16px', fontSize: '1.2rem' }}>{mimeIcon(f.mime_type)}</td>
                    <td style={{ padding: '10px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-primary)', maxWidth: 200 }}>
                      <div style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{f.name}</div>
                      {f.cdn_url && (
                        <a href={f.cdn_url} target="_blank" rel="noopener noreferrer"
                          style={{ fontSize: '0.7rem', color: 'var(--accent)', display: 'block', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap', maxWidth: 180 }}>
                          View →
                        </a>
                      )}
                    </td>
                    <td style={{ padding: '10px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>{f.mime_type}</td>
                    <td style={{ padding: '10px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>{f.size_human}</td>
                    <td style={{ padding: '10px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>{f.provider}</td>
                    <td style={{ padding: '10px 16px', fontSize: 'var(--text-sm)' }}>
                      <span style={{ color: f.is_public ? 'var(--success)' : 'var(--text-tertiary)' }}>
                        {f.is_public ? '✓' : '—'}
                      </span>
                    </td>
                    <td style={{ padding: '10px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
                      {new Date(f.created_at).toLocaleDateString()}
                    </td>
                    <td style={{ padding: '10px 16px' }}>
                      <button
                        onClick={() => handleDelete(f)}
                        style={{ padding: '4px 10px', borderRadius: 'var(--radius-sm)', border: 'none', background: 'rgba(239,68,68,0.1)', color: 'var(--error)', fontSize: 'var(--text-sm)', cursor: 'pointer' }}
                      >Delete</button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {/* Pagination */}
          {total > limit && (
            <div style={{ display: 'flex', gap: 12, justifyContent: 'center', marginTop: 20 }}>
              <button
                disabled={offset === 0}
                onClick={() => setOffset((o) => Math.max(0, o - limit))}
                style={{ padding: '7px 16px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', color: 'var(--text-secondary)', cursor: 'pointer', opacity: offset === 0 ? 0.4 : 1 }}
              >← Prev</button>
              <span style={{ padding: '7px 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
                {offset + 1}–{Math.min(offset + limit, total)} of {total}
              </span>
              <button
                disabled={offset + limit >= total}
                onClick={() => setOffset((o) => o + limit)}
                style={{ padding: '7px 16px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', color: 'var(--text-secondary)', cursor: 'pointer', opacity: offset + limit >= total ? 0.4 : 1 }}
              >Next →</button>
            </div>
          )}
        </>
      )}
    </div>
  );
}
