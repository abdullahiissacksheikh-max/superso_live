import { storageEnabled } from '../../storageAvailability';
import { useState, useRef, useEffect, type ChangeEvent, type FormEvent } from 'react';
import type {
  Project,
  ProjectColor,
  ProjectEnvironment,
  ProjectRegion,
  ProjectStatus,
  UpdateProjectPayload,
} from '../../types/project.types';
import { COLOR_MAP, COMMON_TIMEZONES } from '../../types/project.types';
import { uploadToCloudinary } from '../../utils/cloudinary';
import { useDialogAccessibility } from '../ui/useDialogAccessibility';

interface EditProjectModalProps {
  project: Project | null;
  isOpen: boolean;
  onClose: () => void;
  onUpdate: (id: string, payload: UpdateProjectPayload) => Promise<void>;
}

export default function EditProjectModal({ project, isOpen, onClose, onUpdate }: EditProjectModalProps) {
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [environment, setEnvironment] = useState<ProjectEnvironment>('development');
  const [region, setRegion] = useState<ProjectRegion>('us');
  const [timezone, setTimezone] = useState('UTC');
  const [color, setColor] = useState<ProjectColor>('blue');
  const [status, setStatus] = useState<ProjectStatus>('active');
  const [logoUrl, setLogoUrl] = useState<string | null>(null);
  const [logoUploading, setLogoUploading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const fileRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (project) {
      setName(project.name);
      setDescription(project.description);
      setEnvironment(project.environment);
      setRegion(project.region);
      setTimezone(project.timezone);
      setColor(project.color);
      setStatus(project.status);
      setLogoUrl(project.logo_url);
      setError(null);
    }
  }, [project]);

  const handleClose = () => {
    if (saving || logoUploading) return;
    setError(null);
    onClose();
  };

  const handleLogoChange = async (e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    e.target.value = '';
    if (!file.type.startsWith('image/')) {
      setError('Please select an image file.');
      return;
    }
    if (file.size > 5 * 1024 * 1024) {
      setError('Logo must be smaller than 5 MB.');
      return;
    }
    setError(null);
    setLogoUploading(true);
    try {
      const url = await uploadToCloudinary(file);
      setLogoUrl(url);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Upload failed');
    } finally {
      setLogoUploading(false);
    }
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (!project) return;
    setError(null);
    if (!name.trim()) {
      setError('Project name is required.');
      return;
    }
    setSaving(true);
    try {
      await onUpdate(project.id, {
        name: name.trim(),
        description: description.trim(),
        environment,
        region,
        timezone,
        color,
        logo_url: logoUrl,
        status,
      });
      handleClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to update project');
    } finally {
      setSaving(false);
    }
  };

  const dialogRef = useDialogAccessibility<HTMLDivElement>({
    isOpen: Boolean(isOpen && project),
    onClose: handleClose,
    isDismissDisabled: saving || logoUploading,
  });

  if (!isOpen || !project) return null;

  return (
    <div
      ref={dialogRef}
      role="dialog"
      aria-modal="true"
      aria-labelledby="edit-project-title"
      tabIndex={-1}
      style={{
        position: 'fixed',
        inset: 0,
        zIndex: 'var(--z-modal)',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        padding: '20px 14px',
        outline: 'none',
      }}
    >
      <div
        onClick={handleClose}
        style={{
          position: 'absolute',
          inset: 0,
          backgroundColor: 'var(--bg-backdrop)',
          backdropFilter: 'blur(4px)',
        }}
      />

      <div
        style={{
          position: 'relative',
          width: '100%',
          maxWidth: 560,
          maxHeight: 'calc(100vh - 40px)',
          overflowY: 'auto',
          backgroundColor: 'var(--bg-surface)',
          border: '1px solid var(--border-subtle)',
          borderRadius: 'var(--radius-xl)',
          boxShadow: 'var(--shadow-xl)',
          padding: '24px',
        }}
      >
        <div style={{ marginBottom: 20 }}>
          <h2
            id="edit-project-title"
            style={{
              fontSize: 'var(--text-lg)',
              fontWeight: 'var(--font-semibold)',
              color: 'var(--text-primary)',
              letterSpacing: '-0.025em',
            }}
          >
            Edit Project
          </h2>
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginTop: 4 }}>
            Slug <code className="ss-mono" style={{ fontSize: '0.8em', color: 'var(--text-muted)' }}>{project.slug}</code> is permanent and cannot be changed.
          </p>
        </div>

        <form onSubmit={handleSubmit} noValidate>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 16, marginBottom: 24 }}>
            <FormField label="Project Name" required>
              <TextInput value={name} onChange={setName} placeholder="My Project" />
            </FormField>

            <FormField label="Description">
              <textarea
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                placeholder="What does this project do?"
                rows={3}
                style={{
                  width: '100%',
                  padding: '9px 12px',
                  borderRadius: 'var(--radius-md)',
                  border: '1px solid var(--border-control)',
                  backgroundColor: 'var(--bg-input)',
                  color: 'var(--text-primary)',
                  fontSize: 'var(--text-sm)',
                  resize: 'vertical',
                  outline: 'none',
                  fontFamily: 'var(--font-sans)',
                  transition: 'border-color var(--transition-fast), box-shadow var(--transition-fast)',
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
            </FormField>

            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))', gap: 14 }}>
              <FormField label="Environment" required>
                <SelectInput
                  value={environment}
                  onChange={(v) => setEnvironment(v as ProjectEnvironment)}
                  options={[
                    { value: 'development', label: 'Development' },
                    { value: 'production', label: 'Production' },
                  ]}
                />
              </FormField>
              <FormField label="Status" required>
                <SelectInput
                  value={status}
                  onChange={(v) => setStatus(v as ProjectStatus)}
                  options={[
                    { value: 'active', label: 'Active' },
                    { value: 'suspended', label: 'Suspended' },
                    { value: 'archived', label: 'Archived' },
                  ]}
                />
              </FormField>
            </div>

            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))', gap: 14 }}>
              <FormField label="Region" required>
                <SelectInput
                  value={region}
                  onChange={(v) => setRegion(v as ProjectRegion)}
                  options={[
                    { value: 'us', label: 'United States' },
                    { value: 'europe', label: 'Europe' },
                    { value: 'asia', label: 'Asia' },
                    { value: 'africa', label: 'Africa' },
                  ]}
                />
              </FormField>
              <FormField label="Timezone" required>
                <SelectInput
                  value={timezone}
                  onChange={setTimezone}
                  options={COMMON_TIMEZONES.map((tz) => ({ value: tz, label: tz }))}
                />
              </FormField>
            </div>

            <FormField label="Project Color" required>
              <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
                {(Object.entries(COLOR_MAP) as [ProjectColor, { hex: string; label: string }][]).map(
                  ([key, { hex, label }]) => (
                    <button
                      key={key}
                      type="button"
                      title={label}
                      aria-label={label}
                      onClick={() => setColor(key)}
                      style={{
                        width: 28,
                        height: 28,
                        borderRadius: 'var(--radius-full)',
                        backgroundColor: hex,
                        border: color === key ? '3px solid var(--text-primary)' : '3px solid transparent',
                        cursor: 'pointer',
                        transform: color === key ? 'scale(1.12)' : 'scale(1)',
                        transition: 'border-color var(--transition-fast), transform var(--transition-fast)',
                        outline: 'none',
                      }}
                    />
                  ),
                )}
              </div>
            </FormField>

            <FormField label="Project Logo (optional)">
              <div style={{ display: 'flex', alignItems: 'center', gap: 12, flexWrap: 'wrap' }}>
                <div
                  style={{
                    width: 48,
                    height: 48,
                    borderRadius: 'var(--radius-md)',
                    overflow: 'hidden',
                    border: '1px solid var(--border-subtle)',
                    backgroundColor: COLOR_MAP[color].hex,
                    flexShrink: 0,
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                  }}
                >
                  {logoUploading ? (
                    <SpinnerIcon size={16} color="#fff" />
                  ) : logoUrl ? (
                    <img src={logoUrl} alt="Logo" style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
                  ) : (
                    <span style={{ fontSize: 'var(--text-lg)', fontWeight: 'var(--font-bold)', color: '#fff', userSelect: 'none' }}>
                      {name.trim()[0]?.toUpperCase() ?? '?'}
                    </span>
                  )}
                </div>
                <button
                  type="button"
                  disabled={!storageEnabled || logoUploading}
                  title={storageEnabled ? undefined : 'Image uploads are unavailable in this deployment.'}
                  onClick={() => fileRef.current?.click()}
                  style={{
                    height: 34,
                    padding: '0 12px',
                    borderRadius: 'var(--radius-md)',
                    border: '1px solid var(--border-subtle)',
                    backgroundColor: 'var(--bg-raised)',
                    color: 'var(--text-primary)',
                    fontSize: 'var(--text-xs)',
                    fontWeight: 'var(--font-medium)',
                    cursor: logoUploading ? 'not-allowed' : 'pointer',
                    opacity: logoUploading ? 0.5 : 1,
                  }}
                >
                  {logoUploading ? 'Uploading…' : logoUrl ? 'Change' : 'Upload'}
                </button>
                {logoUrl && (
                  <button
                    type="button"
                    onClick={() => setLogoUrl(null)}
                    style={{
                      height: 34,
                      padding: '0 10px',
                      borderRadius: 'var(--radius-md)',
                      border: '1px solid var(--border-subtle)',
                      backgroundColor: 'transparent',
                      color: 'var(--text-secondary)',
                      fontSize: 'var(--text-xs)',
                      cursor: 'pointer',
                    }}
                  >
                    Remove
                  </button>
                )}
                <input ref={fileRef} type="file" disabled={!storageEnabled} accept="image/*" onChange={handleLogoChange} style={{ display: 'none' }} />
              </div>
            </FormField>
          </div>

          {error && (
            <div
              role="alert"
              style={{
                padding: '10px 14px',
                borderRadius: 'var(--radius-md)',
                backgroundColor: 'var(--status-danger-bg)',
                border: '1px solid var(--status-danger-border)',
                color: 'var(--status-danger-fg)',
                fontSize: 'var(--text-sm)',
                marginBottom: 16,
              }}
            >
              {error}
            </div>
          )}

          <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end', flexWrap: 'wrap' }}>
            <button
              type="button"
              onClick={handleClose}
              disabled={saving}
              style={{
                height: 38,
                padding: '0 16px',
                borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-subtle)',
                backgroundColor: 'var(--bg-surface)',
                color: 'var(--text-secondary)',
                fontSize: 'var(--text-sm)',
                fontWeight: 'var(--font-medium)',
                cursor: 'pointer',
              }}
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={saving || logoUploading}
              style={{
                height: 38,
                padding: '0 20px',
                borderRadius: 'var(--radius-md)',
                border: 'none',
                backgroundColor: 'var(--accent-primary)',
                color: 'var(--text-on-accent)',
                fontSize: 'var(--text-sm)',
                fontWeight: 'var(--font-medium)',
                cursor: saving || logoUploading ? 'not-allowed' : 'pointer',
                opacity: saving ? 0.7 : 1,
                display: 'inline-flex',
                alignItems: 'center',
                gap: 8,
              }}
            >
              {saving && <SpinnerIcon size={14} color="currentColor" />}
              {saving ? 'Saving…' : 'Save Changes'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

function FormField({ label, required, children }: { label: string; required?: boolean; children: React.ReactNode }) {
  return (
    <label style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
      <span style={{ fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)', letterSpacing: '0.01em' }}>
        {label}
        {required && <span style={{ color: 'var(--status-danger-fg)', marginLeft: 3 }}>*</span>}
      </span>
      {children}
    </label>
  );
}

function TextInput({ value, onChange, placeholder }: { value: string; onChange: (v: string) => void; placeholder?: string }) {
  return (
    <input
      type="text"
      value={value}
      onChange={(e) => onChange(e.target.value)}
      placeholder={placeholder}
      style={{
        height: 38,
        width: '100%',
        padding: '0 12px',
        borderRadius: 'var(--radius-md)',
        border: '1px solid var(--border-control)',
        backgroundColor: 'var(--bg-input)',
        color: 'var(--text-primary)',
        fontSize: 'var(--text-sm)',
        outline: 'none',
        transition: 'border-color var(--transition-fast), box-shadow var(--transition-fast)',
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
  );
}

function SelectInput({ value, onChange, options }: { value: string; onChange: (v: string) => void; options: { value: string; label: string }[] }) {
  return (
    <select
      value={value}
      onChange={(e) => onChange(e.target.value)}
      style={{
        height: 38,
        width: '100%',
        padding: '0 12px',
        borderRadius: 'var(--radius-md)',
        border: '1px solid var(--border-control)',
        backgroundColor: 'var(--bg-input)',
        color: 'var(--text-primary)',
        fontSize: 'var(--text-sm)',
        outline: 'none',
        cursor: 'pointer',
        appearance: 'none',
        backgroundImage: `url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='12' viewBox='0 0 24 24' fill='none' stroke='%23888' stroke-width='2'%3E%3Cpath d='M6 9l6 6 6-6'/%3E%3C/svg%3E")`,
        backgroundRepeat: 'no-repeat',
        backgroundPosition: 'right 10px center',
        paddingRight: 30,
      }}
      onFocus={(e) => {
        e.currentTarget.style.borderColor = 'var(--border-focus)';
        e.currentTarget.style.boxShadow = '0 0 0 3px var(--accent-subtle)';
      }}
      onBlur={(e) => {
        e.currentTarget.style.borderColor = 'var(--border-control)';
        e.currentTarget.style.boxShadow = 'none';
      }}
    >
      {options.map((opt) => (
        <option key={opt.value} value={opt.value}>
          {opt.label}
        </option>
      ))}
    </select>
  );
}

function SpinnerIcon({ size = 16, color = 'currentColor' }: { size?: number; color?: string }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke={color}
      strokeWidth="2"
      strokeLinecap="round"
      style={{ animation: 'ss-spin 0.7s linear infinite', flexShrink: 0 }}
    >
      <path d="M12 2v4M12 18v4M4.93 4.93l2.83 2.83M16.24 16.24l2.83 2.83M2 12h4M18 12h4M4.93 19.07l2.83-2.83M16.24 7.76l2.83-2.83" />
    </svg>
  );
}
