import { useState, useRef, type ChangeEvent, type FormEvent } from 'react';
import { useAuth } from '../../store/authStore';
import { adminService } from '../../services/admin.service';
import { uploadToCloudinary } from '../../utils/cloudinary';
import AppLayout from '../../layouts/AppLayout';

// ── Helpers ────────────────────────────────────────────────────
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

// ── Component ──────────────────────────────────────────────────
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

  // ── Avatar upload ──────────────────────────────────────────
  const handleAvatarChange = async (e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    // Reset so selecting same file works again.
    e.target.value = '';

    // Validate: images only, < 5 MB.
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

  // ── Form submit ────────────────────────────────────────────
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
      <div
        style={{
          flex: 1,
          display: 'flex',
          flexDirection: 'column',
          alignItems: 'center',
          padding: '40px 24px 80px',
        }}
      >
        <div style={{ width: '100%', maxWidth: 560 }}>
          {/* Page heading */}
          <h1
            style={{
              fontSize: 'var(--text-xl)',
              fontWeight: 'var(--font-semibold)',
              color: 'var(--text-primary)',
              letterSpacing: '-0.03em',
              marginBottom: 8,
            }}
          >
            My Profile
          </h1>
          <p
            style={{
              fontSize: 'var(--text-sm)',
              color: 'var(--text-secondary)',
              marginBottom: 32,
            }}
          >
            Update your personal information and avatar.
          </p>

          <form onSubmit={handleSubmit} noValidate>
            {/* ── Avatar section ───────────────────────────── */}
            <div
              style={{
                display: 'flex',
                alignItems: 'center',
                gap: 20,
                marginBottom: 32,
                padding: '20px 24px',
                backgroundColor: 'var(--bg-secondary)',
                border: '1px solid var(--border-default)',
                borderRadius: 'var(--radius-lg)',
              }}
            >
              {/* Avatar circle */}
              <div style={{ position: 'relative', flexShrink: 0 }}>
                <div
                  style={{
                    width: 72,
                    height: 72,
                    borderRadius: 'var(--radius-full)',
                    overflow: 'hidden',
                    backgroundColor: 'var(--accent)',
                    border: '2px solid var(--border-default)',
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
                        backgroundColor: 'var(--bg-tertiary)',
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
                        color: 'var(--text-inverse)',
                        userSelect: 'none',
                      }}
                    >
                      {getInitials(fullName || 'A')}
                    </div>
                  )}
                </div>
              </div>

              {/* Upload controls */}
              <div>
                <p
                  style={{
                    fontSize: 'var(--text-sm)',
                    fontWeight: 'var(--font-medium)',
                    color: 'var(--text-primary)',
                    marginBottom: 4,
                  }}
                >
                  Profile photo
                </p>
                <p
                  style={{
                    fontSize: 'var(--text-xs)',
                    color: 'var(--text-tertiary)',
                    marginBottom: 10,
                  }}
                >
                  JPG, PNG or WebP. Max 5 MB.
                </p>
                <button
                  type="button"
                  disabled={avatarUploading}
                  onClick={() => fileInputRef.current?.click()}
                  style={{
                    height: 30,
                    padding: '0 12px',
                    borderRadius: 'var(--radius-md)',
                    border: '1px solid var(--border-default)',
                    backgroundColor: 'var(--bg-primary)',
                    color: 'var(--text-secondary)',
                    fontSize: 'var(--text-xs)',
                    fontWeight: 'var(--font-medium)',
                    cursor: avatarUploading ? 'not-allowed' : 'pointer',
                    opacity: avatarUploading ? 0.5 : 1,
                    transition: 'all var(--transition-fast)',
                  }}
                >
                  {avatarUploading ? 'Uploading…' : avatarUrl ? 'Change photo' : 'Upload photo'}
                </button>
                <input
                  ref={fileInputRef}
                  type="file"
                  accept="image/*"
                  onChange={handleAvatarChange}
                  style={{ display: 'none' }}
                  aria-hidden="true"
                />
              </div>
            </div>

            {/* ── Editable fields ─────────────────────────── */}
            <div
              style={{
                display: 'flex',
                flexDirection: 'column',
                gap: 16,
                marginBottom: 24,
              }}
            >
              <FieldGroup>
                <Field
                  label="Full Name"
                  value={fullName}
                  onChange={setFullName}
                  required
                />
                <Field
                  label="Username"
                  value={username}
                  onChange={setUsername}
                  required
                />
              </FieldGroup>
              <FieldGroup>
                <Field
                  label="Phone"
                  value={phone}
                  onChange={setPhone}
                  type="tel"
                />
                <Field
                  label="Country"
                  value={country}
                  onChange={setCountry}
                />
              </FieldGroup>
            </div>

            {/* ── Read-only fields ─────────────────────────── */}
            <div
              style={{
                padding: '16px 20px',
                backgroundColor: 'var(--bg-secondary)',
                border: '1px solid var(--border-default)',
                borderRadius: 'var(--radius-lg)',
                display: 'grid',
                gridTemplateColumns: '1fr 1fr',
                gap: '12px 24px',
                marginBottom: 24,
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
                  backgroundColor: 'var(--error-bg)',
                  border: '1px solid var(--error)',
                  color: 'var(--error)',
                  fontSize: 'var(--text-sm)',
                  marginBottom: 16,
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
                  backgroundColor: 'var(--success-bg)',
                  border: '1px solid var(--success)',
                  color: 'var(--success)',
                  fontSize: 'var(--text-sm)',
                  marginBottom: 16,
                }}
              >
                Profile saved successfully.
              </div>
            )}

            {/* ── Save button ──────────────────────────────── */}
            <button
              type="submit"
              disabled={saving || avatarUploading}
              style={{
                height: 40,
                padding: '0 20px',
                borderRadius: 'var(--radius-md)',
                border: 'none',
                backgroundColor: 'var(--accent)',
                color: 'var(--text-inverse)',
                fontSize: 'var(--text-sm)',
                fontWeight: 'var(--font-medium)',
                letterSpacing: '-0.01em',
                cursor: saving || avatarUploading ? 'not-allowed' : 'pointer',
                opacity: saving || avatarUploading ? 0.7 : 1,
                display: 'flex',
                alignItems: 'center',
                gap: 8,
                transition: 'opacity var(--transition-fast)',
              }}
            >
              {saving ? <SpinnerIcon size={14} /> : null}
              {saving ? 'Saving…' : 'Save Changes'}
            </button>
          </form>
        </div>
      </div>
    </AppLayout>
  );
}

// ── Sub-components ─────────────────────────────────────────────

function FieldGroup({ children }: { children: React.ReactNode }) {
  return (
    <div
      style={{
        display: 'grid',
        gridTemplateColumns: '1fr 1fr',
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
          textTransform: 'uppercase',
        }}
      >
        {label}
        {required && (
          <span style={{ color: 'var(--error)', marginLeft: 2 }}>*</span>
        )}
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
          border: '1px solid var(--border-default)',
          backgroundColor: 'var(--bg-primary)',
          color: 'var(--text-primary)',
          fontSize: 'var(--text-sm)',
          outline: 'none',
          transition: 'border-color var(--transition-fast)',
          width: '100%',
        }}
        onFocus={(e) => {
          e.currentTarget.style.borderColor = 'var(--border-strong)';
        }}
        onBlur={(e) => {
          e.currentTarget.style.borderColor = 'var(--border-default)';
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
          fontSize: 'var(--text-xs)',
          fontWeight: 'var(--font-medium)',
          color: 'var(--text-tertiary)',
          letterSpacing: '0.01em',
          textTransform: 'uppercase',
          marginBottom: 2,
        }}
      >
        {label}
      </p>
      <p
        style={{
          fontSize: 'var(--text-sm)',
          color: 'var(--text-secondary)',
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
      style={{ animation: 'spin 0.7s linear infinite', flexShrink: 0 }}
    >
      <style>{`@keyframes spin{to{transform:rotate(360deg)}}`}</style>
      <path d="M12 2v4M12 18v4M4.93 4.93l2.83 2.83M16.24 16.24l2.83 2.83M2 12h4M18 12h4M4.93 19.07l2.83-2.83M16.24 7.76l2.83-2.83" />
    </svg>
  );
}
