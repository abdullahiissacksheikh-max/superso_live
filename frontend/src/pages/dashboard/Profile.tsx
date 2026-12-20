import { storageEnabled } from '../../storageAvailability';
import { useState, useRef, type ChangeEvent, type FormEvent } from 'react';
import { Link } from 'react-router-dom';
import { useAuth } from '../../store/authStore';
import { adminService } from '../../services/admin.service';
import { uploadToCloudinary } from '../../utils/cloudinary';
import AppLayout from '../../layouts/AppLayout';

function getInitials(name: string): string {
  return name
    .split(' ')
    .slice(0, 2)
    .map((n) => n[0])
    .join('')
    .toUpperCase();
}

function formatDate(iso: string | null | undefined): string {
  if (!iso) return '—';
  return new Date(iso).toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
}

export default function Profile() {
  const { admin, updateAdmin } = useAuth();

  const [fullName, setFullName] = useState(admin?.full_name ?? '');
  const [username, setUsername] = useState(admin?.username ?? '');
  const [phone, setPhone] = useState(admin?.phone ?? '');
  const [country, setCountry] = useState(admin?.country ?? '');
  const [avatarUrl, setAvatarUrl] = useState<string | null>(admin?.avatar_url ?? null);

  const [avatarUploading, setAvatarUploading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [saveError, setSaveError] = useState<string | null>(null);
  const [saveSuccess, setSaveSuccess] = useState(false);

  const fileInputRef = useRef<HTMLInputElement>(null);

  const handleAvatarChange = async (e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    e.target.value = '';
    if (!file.type.startsWith('image/')) {
      setSaveError('Please select an image file.');
      return;
    }
    if (file.size > 5 * 1024 * 1024) {
      setSaveError('Image must be smaller than 5 MB.');
      return;
    }

    setSaveError(null);
    setAvatarUploading(true);
    try {
      const url = await uploadToCloudinary(file);
      setAvatarUrl(url);
    } catch (err) {
      setSaveError(err instanceof Error ? err.message : 'Upload failed');
    } finally {
      setAvatarUploading(false);
    }
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setSaveError(null);
    setSaveSuccess(false);

    if (!fullName.trim()) {
      setSaveError('Full name is required.');
      return;
    }
    if (!username.trim()) {
      setSaveError('Username is required.');
      return;
    }

    setSaving(true);
    try {
      const updated = await adminService.updateProfile({
        full_name: fullName.trim(),
        username: username.trim(),
        phone: phone.trim(),
        country: country.trim(),
        avatar_url: avatarUrl,
      });
      updateAdmin(updated);
      setSaveSuccess(true);
      setTimeout(() => setSaveSuccess(false), 3000);
    } catch (err) {
      setSaveError(err instanceof Error ? err.message : 'Failed to save profile');
    } finally {
      setSaving(false);
    }
  };

  return (
    <AppLayout>
      <div className="ss-page" style={{ maxWidth: 760 }}>
        {/* Account Navigation Tabs */}
        <AccountTabs active="profile" />

        {/* Page heading */}
        <div style={{ marginBottom: 24 }}>
          <h1 className="ss-page-title">My Profile</h1>
          <p className="ss-page-subtitle">
            Update your personal information, contact details, and profile avatar.
          </p>
        </div>

        <form onSubmit={handleSubmit} noValidate style={{ display: 'flex', flexDirection: 'column', gap: 20 }}>
          {/* ── Avatar section ───────────────────────────── */}
          <div
            className="ss-card"
            style={{
              display: 'flex',
              alignItems: 'center',
              gap: 20,
              padding: '20px 24px',
              flexWrap: 'wrap',
            }}
          >
            <div style={{ position: 'relative', flexShrink: 0 }}>
              <div
                style={{
                  width: 72,
                  height: 72,
                  borderRadius: 'var(--radius-full)',
                  overflow: 'hidden',
                  backgroundColor: 'var(--accent-primary)',
                  border: '2px solid var(--border-subtle)',
                }}
              >
                {avatarUploading ? (
                  <div
                    style={{
                      width: '100%',
                      height: '100%',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      backgroundColor: 'var(--bg-raised)',
                    }}
                  >
                    <SpinnerIcon size={20} />
                  </div>
                ) : avatarUrl ? (
                  <img
                    src={avatarUrl}
                    alt="Avatar"
                    style={{ width: '100%', height: '100%', objectFit: 'cover' }}
                  />
                ) : (
                  <div
                    style={{
                      width: '100%',
                      height: '100%',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      fontSize: 'var(--text-xl)',
                      fontWeight: 'var(--font-semibold)',
                      color: 'var(--text-on-accent)',
                      userSelect: 'none',
                    }}
                  >
                    {getInitials(fullName || 'A')}
                  </div>
                )}
              </div>
            </div>

            <div>
              <p
                style={{
                  fontSize: 'var(--text-sm)',
                  fontWeight: 'var(--font-semibold)',
                  color: 'var(--text-primary)',
                  marginBottom: 4,
                }}
              >
                Profile photo
              </p>
              <p
                style={{
                  fontSize: 'var(--text-xs)',
                  color: 'var(--text-muted)',
                  marginBottom: 10,
                }}
              >
                JPG, PNG or WebP. Max 5 MB.
              </p>
              <button
                type="button"
                disabled={!storageEnabled || avatarUploading}
                title={storageEnabled ? undefined : 'Image uploads are unavailable in this deployment.'}
                onClick={() => fileInputRef.current?.click()}
                style={{
                  height: 32,
                  padding: '0 14px',
                  borderRadius: 'var(--radius-md)',
                  border: '1px solid var(--border-subtle)',
                  backgroundColor: 'var(--bg-raised)',
                  color: 'var(--text-primary)',
                  fontSize: 'var(--text-xs)',
                  fontWeight: 'var(--font-medium)',
                  cursor: avatarUploading ? 'not-allowed' : 'pointer',
                  opacity: avatarUploading ? 0.5 : 1,
                }}
              >
                {avatarUploading ? 'Uploading…' : avatarUrl ? 'Change photo' : 'Upload photo'}
              </button>
              <input
                ref={fileInputRef}
                type="file" disabled={!storageEnabled}
                accept="image/*"
                onChange={handleAvatarChange}
                style={{ display: 'none' }}
                aria-hidden="true"
              />
            </div>
          </div>

          {/* ── Editable fields ─────────────────────────── */}
          <div className="ss-card" style={{ padding: '24px', display: 'flex', flexDirection: 'column', gap: 18 }}>
            <FieldGroup>
              <Field label="Full Name" value={fullName} onChange={setFullName} required />
              <Field label="Username" value={username} onChange={setUsername} required />
            </FieldGroup>
            <FieldGroup>
              <Field label="Phone" value={phone} onChange={setPhone} type="tel" />
              <Field label="Country" value={country} onChange={setCountry} />
            </FieldGroup>
          </div>

          {/* ── Read-only fields ─────────────────────────── */}
          <div
            className="ss-card"
            style={{
              padding: '20px 24px',
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))',
              gap: '16px 24px',
            }}
          >
            <ReadOnlyField label="Role" value={admin?.role ?? '—'} />
            <ReadOnlyField label="Status" value={admin?.status ?? '—'} />
            <ReadOnlyField label="Member since" value={formatDate(admin?.created_at)} />
            <ReadOnlyField label="Last login" value={formatDate(admin?.last_login_at)} />
          </div>

          {/* ── Status messages ──────────────────────────── */}
          {saveError && (
            <div
              role="alert"
              style={{
                padding: '10px 14px',
                borderRadius: 'var(--radius-md)',
                backgroundColor: 'var(--status-danger-bg)',
                border: '1px solid var(--status-danger-border)',
                color: 'var(--status-danger-fg)',
                fontSize: 'var(--text-sm)',
              }}
            >
              {saveError}
            </div>
          )}
          {saveSuccess && (
            <div
              role="status"
              style={{
                padding: '10px 14px',
                borderRadius: 'var(--radius-md)',
                backgroundColor: 'var(--status-success-bg)',
                border: '1px solid var(--status-success-border)',
                color: 'var(--status-success-fg)',
                fontSize: 'var(--text-sm)',
              }}
            >
              Profile saved successfully.
            </div>
          )}

          {/* ── Save button ──────────────────────────────── */}
          <div>
            <button
              type="submit"
              disabled={saving || avatarUploading}
              style={{
                height: 40,
                padding: '0 20px',
                borderRadius: 'var(--radius-md)',
                border: 'none',
                backgroundColor: 'var(--accent-primary)',
                color: 'var(--text-on-accent)',
                fontSize: 'var(--text-sm)',
                fontWeight: 'var(--font-medium)',
                letterSpacing: '-0.01em',
                cursor: saving || avatarUploading ? 'not-allowed' : 'pointer',
                opacity: saving || avatarUploading ? 0.7 : 1,
                display: 'inline-flex',
                alignItems: 'center',
                gap: 8,
              }}
            >
              {saving ? <SpinnerIcon size={14} /> : null}
              {saving ? 'Saving…' : 'Save Changes'}
            </button>
          </div>
        </form>
      </div>
    </AppLayout>
  );
}

function AccountTabs({ active }: { active: 'profile' | 'password' | 'delete' }) {
  const tabs = [
    { id: 'profile', label: 'My Profile', to: '/dashboard/profile' },
    { id: 'password', label: 'Change Password', to: '/dashboard/change-password' },
    { id: 'delete', label: 'Delete Account', to: '/dashboard/delete-account' },
  ] as const;

  return (
    <nav aria-label="Account settings" style={{ marginBottom: 24, borderBottom: '1px solid var(--border-subtle)' }}>
      <div className="ss-module-tabs-scroll">
        <div className="ss-module-tabs">
          {tabs.map((tab) => (
            <Link
              key={tab.id}
              to={tab.to}
              aria-current={active === tab.id ? 'page' : undefined}
              className={`ss-module-tab${active === tab.id ? ' is-active' : ''}`}
            >
              {tab.label}
            </Link>
          ))}
        </div>
      </div>
    </nav>
  );
}

function FieldGroup({ children }: { children: React.ReactNode }) {
  return (
    <div
      style={{
        display: 'grid',
        gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))',
        gap: 16,
      }}
    >
      {children}
    </div>
  );
}

interface FieldProps {
  label: string;
  value: string;
  onChange: (v: string) => void;
  required?: boolean;
  type?: string;
}

function Field({ label, value, onChange, required = false, type = 'text' }: FieldProps) {
  return (
    <label style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
      <span
        style={{
          fontSize: 'var(--text-xs)',
          fontWeight: 'var(--font-medium)',
          color: 'var(--text-secondary)',
          letterSpacing: '0.01em',
        }}
      >
        {label}
        {required && <span style={{ color: 'var(--status-danger-fg)', marginLeft: 2 }}>*</span>}
      </span>
      <input
        type={type}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        required={required}
        style={{
          height: 38,
          padding: '0 12px',
          borderRadius: 'var(--radius-md)',
          border: '1px solid var(--border-control)',
          backgroundColor: 'var(--bg-input)',
          color: 'var(--text-primary)',
          fontSize: 'var(--text-sm)',
          outline: 'none',
          transition: 'border-color var(--transition-fast), box-shadow var(--transition-fast)',
          width: '100%',
        }}
        onFocus={(e) => {
          e.currentTarget.style.borderColor = 'var(--border-focus)';
          e.currentTarget.style.boxShadow = '0 0 0 3px var(--accent-subtle)';
        }}
        onBlur={(e) => {
          e.currentTarget.style.borderColor = 'var(--border-control)';
          e.currentTarget.style.boxShadow = 'none';
        }}
      />
    </label>
  );
}

function ReadOnlyField({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <p
        style={{
          fontSize: '0.6875rem',
          fontWeight: 'var(--font-semibold)',
          color: 'var(--text-muted)',
          letterSpacing: '0.05em',
          textTransform: 'uppercase',
          marginBottom: 4,
        }}
      >
        {label}
      </p>
      <p
        style={{
          fontSize: 'var(--text-sm)',
          fontWeight: 'var(--font-medium)',
          color: 'var(--text-primary)',
        }}
      >
        {value}
      </p>
    </div>
  );
}

function SpinnerIcon({ size = 16 }: { size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      style={{ animation: 'ss-spin 0.7s linear infinite', flexShrink: 0 }}
    >
      <path d="M12 2v4M12 18v4M4.93 4.93l2.83 2.83M16.24 16.24l2.83 2.83M2 12h4M18 12h4M4.93 19.07l2.83-2.83M16.24 7.76l2.83-2.83" />
    </svg>
  );
}
