import { useState } from 'react';
import { useOutletContext, useNavigate } from 'react-router-dom';
import type { Project, UpdateProjectPayload, ProjectColor, ProjectEnvironment, ProjectRegion } from '../../types/project.types';
import { COLOR_MAP, ENVIRONMENT_LABEL, REGION_LABEL, COMMON_TIMEZONES } from '../../types/project.types';
import { projectService } from '../../services/project.service';
import ArchiveProjectModal from '../../components/projects/ArchiveProjectModal';
import DeleteProjectModal from '../../components/projects/DeleteProjectModal';

interface OutletContext {
  project: Project;
  setProject: (p: Project) => void;
}

const COLORS = Object.keys(COLOR_MAP) as ProjectColor[];
const ENVIRONMENTS: ProjectEnvironment[] = ['development', 'production'];
const REGIONS: ProjectRegion[] = ['us', 'europe', 'asia', 'africa'];

export default function ProjectSettings() {
  const { project, setProject } = useOutletContext<OutletContext>();
  const navigate = useNavigate();

  // ── Edit form state ──────────────────────────────────────────────────────
  const [name, setName] = useState(project.name);
  const [description, setDescription] = useState(project.description);
  const [environment, setEnvironment] = useState<ProjectEnvironment>(project.environment);
  const [region, setRegion] = useState<ProjectRegion>(project.region);
  const [timezone, setTimezone] = useState(project.timezone);
  const [color, setColor] = useState<ProjectColor>(project.color);
  const [logoUrl, setLogoUrl] = useState<string | null>(project.logo_url);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [saveLoading, setSaveLoading] = useState(false);
  const [saveSuccess, setSaveSuccess] = useState(false);
  const [saveError, setSaveError] = useState<string | null>(null);

  // ── Archive state ────────────────────────────────────────────────────────
  const [archiveLoading, setArchiveLoading] = useState(false);
  const [archiveError, setArchiveError] = useState<string | null>(null);

  const [archiveOpen, setArchiveOpen] = useState(false);

  // ── Delete state ─────────────────────────────────────────────────────────
  const [deleteOpen, setDeleteOpen] = useState(false);

  // ── Save handler ─────────────────────────────────────────────────────────
  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    const errs: Record<string, string> = {};
    if (!name.trim()) errs.name = 'Name is required';
    else if (name.length > 100) errs.name = 'Max 100 characters';
    setErrors(errs);
    if (Object.keys(errs).length > 0) return;

    setSaveLoading(true);
    setSaveError(null);
    setSaveSuccess(false);
    try {
      const payload: UpdateProjectPayload = {
        name: name.trim(),
        description: description.trim(),
        environment,
        region,
        timezone,
        color,
        logo_url: logoUrl,
        status: project.status,
      };
      const updated = await projectService.update(project.id, payload);
      setProject(updated);
      setSaveSuccess(true);
      setTimeout(() => setSaveSuccess(false), 3000);
    } catch (err) {
      setSaveError(err instanceof Error ? err.message : 'Failed to save settings');
    } finally {
      setSaveLoading(false);
    }
  };

  // ── Archive / restore handlers ───────────────────────────────────────────
  // Archive is confirmed in ArchiveProjectModal; restore is immediate.
  const handleArchiveConfirmed = async () => {
    const updated = await projectService.archive(project.id);
    setProject(updated);
    navigate('/dashboard');
  };

  const handleArchiveClick = async () => {
    setArchiveError(null);
    if (!project.is_archived) {
      setArchiveOpen(true);
      return;
    }
    setArchiveLoading(true);
    try {
      setProject(await projectService.restore(project.id));
    } catch (err) {
      setArchiveError(err instanceof Error ? err.message : 'Failed to restore project');
    } finally {
      setArchiveLoading(false);
    }
  };

  // ── Delete handler (confirmation + cleanup reporting in DeleteProjectModal)
  const handleDelete = async (id: string, opts?: { forceExternal?: boolean }) => {
    try {
      await projectService.delete(id, opts);
    } catch (err) {
      // A failed deletion leaves the project archived on the server; reload it
      // so this page (and a later Save) never sends the stale active status.
      try { setProject(await projectService.getById(id)); } catch { /* keep error */ }
      throw err;
    }
    navigate('/dashboard');
  };

  return (
    <div style={{ padding: '32px 32px 80px', maxWidth: 600 }}>
      <h1 style={{ fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', letterSpacing: '-0.03em', marginBottom: 28 }}>
        Project Settings
      </h1>

      {/* ── General settings form ─────────────────────────────────────── */}
      <Section title="General">
        <form onSubmit={handleSave} style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
          {/* Name */}
          <FieldGroup label="Project Name *" error={errors.name}>
            <input
              type="text"
              value={name}
              onChange={(e) => setName(e.target.value)}
              style={inputStyle(!!errors.name)}
            />
          </FieldGroup>

          {/* Description */}
          <FieldGroup label="Description">
            <textarea
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              rows={3}
              placeholder="Describe what this project does…"
              style={{ ...inputStyle(false), resize: 'vertical', minHeight: 72, paddingTop: 8, paddingBottom: 8 }}
            />
          </FieldGroup>

          {/* Logo URL */}
          <FieldGroup label="Logo URL" hint="Paste the URL of an image hosted online (e.g. Cloudinary)">
            <input
              type="url"
              value={logoUrl ?? ''}
              onChange={(e) => setLogoUrl(e.target.value || null)}
              placeholder="https://res.cloudinary.com/…"
              style={inputStyle(false)}
            />
          </FieldGroup>

          {/* Color */}
          <FieldGroup label="Project Color">
            <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap', marginTop: 4 }}>
              {COLORS.map((c) => {
                const hex = COLOR_MAP[c].hex;
                const selected = color === c;
                return (
                  <button
                    key={c}
                    type="button"
                    onClick={() => setColor(c)}
                    title={COLOR_MAP[c].label}
                    style={{
                      width: 28, height: 28, borderRadius: 'var(--radius-full)',
                      backgroundColor: hex,
                      border: selected ? `3px solid var(--bg-primary)` : '3px solid transparent',
                      boxShadow: selected ? `0 0 0 2px ${hex}` : 'none',
                      cursor: 'pointer', transition: 'all var(--transition-fast)',
                    }}
                  />
                );
              })}
            </div>
          </FieldGroup>

          {/* Environment */}
          <FieldGroup label="Environment">
            <div style={{ display: 'flex', gap: 8 }}>
              {ENVIRONMENTS.map((env) => {
                const active = environment === env;
                return (
                  <button
                    key={env}
                    type="button"
                    onClick={() => setEnvironment(env)}
                    style={{
                      padding: '6px 16px', borderRadius: 'var(--radius-md)',
                      border: `1px solid ${active ? 'var(--accent)' : 'var(--border-default)'}`,
                      backgroundColor: active ? 'rgba(99,102,241,0.1)' : 'var(--bg-secondary)',
                      color: active ? 'var(--accent)' : 'var(--text-secondary)',
                      fontSize: 'var(--text-sm)', cursor: 'pointer',
                      transition: 'all var(--transition-fast)',
                    }}
                  >
                    {ENVIRONMENT_LABEL[env]}
                  </button>
                );
              })}
            </div>
          </FieldGroup>

          {/* Region */}
          <FieldGroup label="Region">
            <select
              value={region}
              onChange={(e) => setRegion(e.target.value as ProjectRegion)}
              style={{ ...inputStyle(false), cursor: 'pointer' }}
            >
              {REGIONS.map((r) => (
                <option key={r} value={r}>{REGION_LABEL[r]}</option>
              ))}
            </select>
          </FieldGroup>

          {/* Timezone */}
          <FieldGroup label="Timezone">
            <select
              value={timezone}
              onChange={(e) => setTimezone(e.target.value)}
              style={{ ...inputStyle(false), cursor: 'pointer' }}
            >
              {COMMON_TIMEZONES.map((tz) => (
                <option key={tz} value={tz}>{tz}</option>
              ))}
            </select>
          </FieldGroup>

          {saveError && (
            <p style={{ fontSize: 'var(--text-sm)', color: 'var(--error)' }}>{saveError}</p>
          )}
          {saveSuccess && (
            <p style={{ fontSize: 'var(--text-sm)', color: '#16a34a' }}>Settings saved successfully.</p>
          )}

          <div>
            <button
              type="submit"
              disabled={saveLoading}
              style={{
                height: 36, padding: '0 20px',
                borderRadius: 'var(--radius-md)', border: 'none',
                backgroundColor: 'var(--accent)', color: 'var(--text-inverse)',
                fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)',
                cursor: saveLoading ? 'not-allowed' : 'pointer',
                opacity: saveLoading ? 0.6 : 1,
                transition: 'opacity var(--transition-fast)',
              }}
            >
              {saveLoading ? 'Saving…' : 'Save Changes'}
            </button>
          </div>
        </form>
      </Section>

      {/* ── Danger Zone ──────────────────────────────────────────────────── */}
      <Section title="Danger Zone" danger>
        {/* Archive */}
        <DangerRow
          title={project.is_archived ? 'Restore Project' : 'Archive Project'}
          description={
            project.is_archived
              ? 'Restore this project and make it active again.'
              : 'Archive this project. It can be restored later from your dashboard.'
          }
        >
          {archiveError && (
            <p style={{ fontSize: 'var(--text-xs)', color: 'var(--error)', marginBottom: 8 }}>{archiveError}</p>
          )}
          <button
            onClick={handleArchiveClick}
            disabled={archiveLoading}
            style={{
              height: 34, padding: '0 16px',
              borderRadius: 'var(--radius-md)',
              border: `1px solid ${project.is_archived ? '#16a34a' : '#d97706'}`,
              backgroundColor: 'transparent',
              color: project.is_archived ? '#16a34a' : '#d97706',
              fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)',
              cursor: archiveLoading ? 'not-allowed' : 'pointer',
              opacity: archiveLoading ? 0.6 : 1,
            }}
          >
            {archiveLoading
              ? (project.is_archived ? 'Restoring…' : 'Archiving…')
              : (project.is_archived ? 'Restore Project' : 'Archive Project')}
          </button>
        </DangerRow>

        <div style={{ height: 1, backgroundColor: 'rgba(220,38,38,0.15)', margin: '20px 0' }} />

        {/* Delete */}
        <DangerRow
          title="Delete Project"
          description="Permanently delete this project and all its data including API keys. This cannot be undone."
        >
          <button
            onClick={() => setDeleteOpen(true)}
            style={{
              height: 34, padding: '0 16px',
              borderRadius: 'var(--radius-md)',
              border: '1px solid var(--error)',
              backgroundColor: 'transparent',
              color: 'var(--error)',
              fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)',
              cursor: 'pointer',
            }}
          >
            Delete Project
          </button>
        </DangerRow>
      </Section>

      <ArchiveProjectModal
        project={project}
        isOpen={archiveOpen}
        onClose={() => setArchiveOpen(false)}
        onArchive={handleArchiveConfirmed}
      />
      <DeleteProjectModal
        project={project}
        isOpen={deleteOpen}
        onClose={() => setDeleteOpen(false)}
        onDelete={handleDelete}
      />
    </div>
  );
}

// ── Sub-components ─────────────────────────────────────────────────────────────

function Section({ title, danger, children }: { title: string; danger?: boolean; children: React.ReactNode }) {
  return (
    <div style={{
      marginBottom: 32,
      padding: '24px',
      border: `1px solid ${danger ? 'rgba(220,38,38,0.3)' : 'var(--border-default)'}`,
      borderRadius: 'var(--radius-lg)',
      backgroundColor: 'var(--bg-primary)',
    }}>
      <h2 style={{
        fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)',
        color: danger ? 'var(--error)' : 'var(--text-primary)',
        letterSpacing: '-0.01em', marginBottom: 20,
      }}>
        {title}
      </h2>
      {children}
    </div>
  );
}

function FieldGroup({ label, error, hint, children }: {
  label: string; error?: string; hint?: string; children: React.ReactNode;
}) {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
      <label style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)' }}>{label}</label>
      {hint && <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginTop: -2 }}>{hint}</p>}
      {children}
      {error && <p style={{ fontSize: 'var(--text-xs)', color: 'var(--error)' }}>{error}</p>}
    </div>
  );
}

function DangerRow({ title, description, children }: { title: string; description: string; children: React.ReactNode }) {
  return (
    <div>
      <p style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)', marginBottom: 4 }}>{title}</p>
      <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', lineHeight: 1.6, marginBottom: 14 }}>{description}</p>
      {children}
    </div>
  );
}

const inputStyle = (hasError: boolean): React.CSSProperties => ({
  width: '100%', height: 36, padding: '0 12px',
  borderRadius: 'var(--radius-md)',
  border: `1px solid ${hasError ? 'var(--error)' : 'var(--border-default)'}`,
  backgroundColor: 'var(--bg-secondary)', color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)', outline: 'none', boxSizing: 'border-box',
});
