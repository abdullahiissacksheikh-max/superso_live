import { ownerProjects } from '../../ownerProjects';
import { useState } from 'react';
import { useOutletContext, useNavigate } from 'react-router-dom';
import type { Project, UpdateProjectPayload, ProjectColor, ProjectEnvironment, ProjectRegion } from '../../types/project.types';
import { COLOR_MAP, ENVIRONMENT_LABEL, REGION_LABEL, COMMON_TIMEZONES } from '../../types/project.types';
import { projectService } from '../../services/project.service';
import ArchiveProjectModal from '../../components/projects/ArchiveProjectModal';
import DeleteProjectModal from '../../components/projects/DeleteProjectModal';
import SecurityOverview from '../../components/security/SecurityOverview';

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

  const [archiveLoading, setArchiveLoading] = useState(false);
  const [archiveError, setArchiveError] = useState<string | null>(null);
  const [archiveOpen, setArchiveOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);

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

  const handleDelete = async (id: string, opts?: { forceExternal?: boolean }) => {
    try {
      await projectService.delete(id, opts);
    } catch (err) {
      try {
        setProject(await projectService.getById(id));
      } catch {
        /* keep error */
      }
      throw err;
    }
    navigate('/dashboard');
  };

  return (
    <div className="ss-page" style={{ maxWidth: 820 }}>
      <div className="ss-page-header">
        <div>
          <h1 className="ss-page-title">Project Settings</h1>
          <p className="ss-page-subtitle">
            Configure identity, deployment environment, regional residency, and project lifecycle state.
          </p>
        </div>
      </div>

      {/* ── General settings form ─────────────────────────────────────── */}
      <Section title="General Configuration">
        <form onSubmit={handleSave} style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
          <FieldGroup label="Project Name *" error={errors.name}>
            <input
              type="text"
              value={name}
              onChange={(e) => setName(e.target.value)}
              style={inputStyle(!!errors.name)}
            />
          </FieldGroup>

          <FieldGroup label="Description">
            <textarea
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              rows={3}
              placeholder="Describe what this project does…"
              style={{ ...inputStyle(false), resize: 'vertical', minHeight: 76, paddingTop: 9, paddingBottom: 9 }}
            />
          </FieldGroup>

          <FieldGroup label="Logo URL" hint="Paste the URL of an image hosted online (e.g. Cloudinary)">
            <input
              type="url"
              value={logoUrl ?? ''}
              onChange={(e) => setLogoUrl(e.target.value || null)}
              placeholder="https://res.cloudinary.com/…"
              style={inputStyle(false)}
            />
          </FieldGroup>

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
                      width: 28,
                      height: 28,
                      borderRadius: 'var(--radius-full)',
                      backgroundColor: hex,
                      border: selected ? '3px solid var(--bg-surface)' : '3px solid transparent',
                      boxShadow: selected ? `0 0 0 2px ${hex}` : 'none',
                      cursor: 'pointer',
                      transition: 'all var(--transition-fast)',
                    }}
                  />
                );
              })}
            </div>
          </FieldGroup>

          <FieldGroup label="Environment">
            <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
              {ENVIRONMENTS.map((env) => {
                const active = environment === env;
                return (
                  <button
                    key={env}
                    type="button"
                    onClick={() => setEnvironment(env)}
                    style={{
                      padding: '6px 16px',
                      borderRadius: 'var(--radius-md)',
                      border: `1px solid ${active ? 'var(--accent-primary)' : 'var(--border-subtle)'}`,
                      backgroundColor: active ? 'var(--accent-surface)' : 'var(--bg-raised)',
                      color: active ? 'var(--accent-primary)' : 'var(--text-secondary)',
                      fontSize: 'var(--text-sm)',
                      fontWeight: active ? 'var(--font-semibold)' : 'var(--font-medium)',
                      cursor: 'pointer',
                      transition: 'all var(--transition-fast)',
                    }}
                  >
                    {ENVIRONMENT_LABEL[env]}
                  </button>
                );
              })}
            </div>
          </FieldGroup>

          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))', gap: 16 }}>
            <FieldGroup label="Region">
              <select
                value={region}
                onChange={(e) => setRegion(e.target.value as ProjectRegion)}
                style={{ ...inputStyle(false), cursor: 'pointer' }}
              >
                {REGIONS.map((r) => (
                  <option key={r} value={r}>
                    {REGION_LABEL[r]}
                  </option>
                ))}
              </select>
            </FieldGroup>

            <FieldGroup label="Timezone">
              <select
                value={timezone}
                onChange={(e) => setTimezone(e.target.value)}
                style={{ ...inputStyle(false), cursor: 'pointer' }}
              >
                {COMMON_TIMEZONES.map((tz) => (
                  <option key={tz} value={tz}>
                    {tz}
                  </option>
                ))}
              </select>
            </FieldGroup>
          </div>

          {saveError && (
            <p role="alert" style={{ fontSize: 'var(--text-sm)', color: 'var(--status-danger-fg)' }}>
              {saveError}
            </p>
          )}
          {saveSuccess && (
            <p role="status" style={{ fontSize: 'var(--text-sm)', color: 'var(--status-success-fg)' }}>
              Settings saved successfully.
            </p>
          )}

          <div>
            <button
              type="submit"
              disabled={saveLoading}
              style={{
                height: 38,
                padding: '0 20px',
                borderRadius: 'var(--radius-md)',
                border: 'none',
                backgroundColor: 'var(--accent-primary)',
                color: 'var(--text-on-accent)',
                fontSize: 'var(--text-sm)',
                fontWeight: 'var(--font-medium)',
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

      {/* ── Security (ARCH-08/09) ──────────────────────────────────────── */}
      {!ownerProjects && <div id="security">
        <Section title="Security">
          <SecurityOverview projectId={project.id} />
        </Section>
      </div>}

      {/* ── Danger Zone ──────────────────────────────────────────────────── */}
      <Section title="Danger Zone" danger>
        <DangerRow
          title={project.is_archived ? 'Restore Project' : 'Archive Project'}
          description={
            project.is_archived
              ? 'Restore this project and make it active again.'
              : 'Archive this project. It can be restored later from your dashboard.'
          }
        >
          {archiveError && (
            <p style={{ fontSize: 'var(--text-xs)', color: 'var(--status-danger-fg)', marginBottom: 8 }}>{archiveError}</p>
          )}
          <button
            type="button"
            onClick={handleArchiveClick}
            disabled={archiveLoading}
            style={{
              height: 36,
              padding: '0 16px',
              borderRadius: 'var(--radius-md)',
              border: `1px solid ${project.is_archived ? 'var(--status-success-border)' : 'var(--status-warning-border)'}`,
              backgroundColor: project.is_archived ? 'var(--status-success-bg)' : 'var(--status-warning-bg)',
              color: project.is_archived ? 'var(--status-success-fg)' : 'var(--status-warning-fg)',
              fontSize: 'var(--text-sm)',
              fontWeight: 'var(--font-medium)',
              cursor: archiveLoading ? 'not-allowed' : 'pointer',
              opacity: archiveLoading ? 0.6 : 1,
            }}
          >
            {archiveLoading
              ? project.is_archived
                ? 'Restoring…'
                : 'Archiving…'
              : project.is_archived
              ? 'Restore Project'
              : 'Archive Project'}
          </button>
        </DangerRow>

        <div style={{ height: 1, backgroundColor: 'var(--status-danger-border)', margin: '20px 0' }} />

        <DangerRow
          title="Delete Project"
          description="Permanently delete this project and all its data including API keys. This cannot be undone."
        >
          <button
            type="button"
            onClick={() => setDeleteOpen(true)}
            style={{
              height: 36,
              padding: '0 16px',
              borderRadius: 'var(--radius-md)',
              border: '1px solid var(--status-danger-border)',
              backgroundColor: 'var(--status-danger-bg)',
              color: 'var(--status-danger-fg)',
              fontSize: 'var(--text-sm)',
              fontWeight: 'var(--font-medium)',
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

function Section({ title, danger, children }: { title: string; danger?: boolean; children: React.ReactNode }) {
  return (
    <div
      className="ss-card"
      style={{
        marginBottom: 28,
        padding: '24px',
        border: `1px solid ${danger ? 'var(--status-danger-border)' : 'var(--border-subtle)'}`,
      }}
    >
      <h2
        style={{
          fontSize: 'var(--text-base)',
          fontWeight: 'var(--font-semibold)',
          color: danger ? 'var(--status-danger-fg)' : 'var(--text-primary)',
          letterSpacing: '-0.015em',
          marginBottom: 20,
        }}
      >
        {title}
      </h2>
      {children}
    </div>
  );
}

function FieldGroup({
  label,
  error,
  hint,
  children,
}: {
  label: string;
  error?: string;
  hint?: string;
  children: React.ReactNode;
}) {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
      <label style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)' }}>
        {label}
      </label>
      {hint && <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-muted)', marginTop: -2 }}>{hint}</p>}
      {children}
      {error && <p style={{ fontSize: 'var(--text-xs)', color: 'var(--status-danger-fg)' }}>{error}</p>}
    </div>
  );
}

function DangerRow({ title, description, children }: { title: string; description: string; children: React.ReactNode }) {
  return (
    <div>
      <p style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', marginBottom: 4 }}>
        {title}
      </p>
      <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', lineHeight: 1.6, marginBottom: 14 }}>
        {description}
      </p>
      {children}
    </div>
  );
}

const inputStyle = (hasError: boolean): React.CSSProperties => ({
  width: '100%',
  height: 38,
  padding: '0 12px',
  borderRadius: 'var(--radius-md)',
  border: `1px solid ${hasError ? 'var(--status-danger-fg)' : 'var(--border-control)'}`,
  backgroundColor: 'var(--bg-input)',
  color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)',
  outline: 'none',
  boxSizing: 'border-box',
});
