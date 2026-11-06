import { useOutletContext } from 'react-router-dom';
import type { Project } from '../../types/project.types';
import { COLOR_MAP, ENVIRONMENT_LABEL, REGION_LABEL, STATUS_LABEL } from '../../types/project.types';

interface OutletContext {
  project: Project;
}

function formatDate(iso: string | null | undefined): string {
  if (!iso) return '—';
  return new Date(iso).toLocaleDateString('en-US', {
    year: 'numeric', month: 'long', day: 'numeric',
    hour: '2-digit', minute: '2-digit',
  });
}

export default function ProjectOverview() {
  const { project } = useOutletContext<OutletContext>();
  const colorHex = COLOR_MAP[project.color]?.hex ?? '#6B7280';

  return (
    <div style={{ padding: '40px 40px 80px', maxWidth: 640 }}>
      {/* Logo + name */}
      <div style={{ display: 'flex', alignItems: 'center', gap: 16, marginBottom: 32 }}>
        <div style={{
          width: 64, height: 64, borderRadius: 'var(--radius-lg)',
          flexShrink: 0, overflow: 'hidden',
          backgroundColor: colorHex,
          display: 'flex', alignItems: 'center', justifyContent: 'center',
          border: '1px solid var(--border-default)',
        }}>
          {project.logo_url ? (
            <img src={project.logo_url} alt={project.name} style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
          ) : (
            <span style={{ fontSize: 'var(--text-2xl)', fontWeight: 'var(--font-bold)', color: '#fff', userSelect: 'none' }}>
              {project.name[0]?.toUpperCase()}
            </span>
          )}
        </div>
        <div>
          <h1 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', letterSpacing: '-0.03em', marginBottom: 2 }}>
            {project.name}
          </h1>
          <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', fontFamily: 'var(--font-mono)' }}>
            {project.slug}
          </p>
        </div>
      </div>

      {/* Description */}
      {project.description && (
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', lineHeight: 1.7, marginBottom: 32 }}>
          {project.description}
        </p>
      )}

      {/* Info grid */}
      <div style={{
        display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '20px 32px',
        padding: '20px 24px',
        backgroundColor: 'var(--bg-secondary)',
        border: '1px solid var(--border-default)',
        borderRadius: 'var(--radius-lg)',
      }}>
        <InfoField label="Environment" value={ENVIRONMENT_LABEL[project.environment]} />
        <InfoField label="Status" value={STATUS_LABEL[project.status]} />
        <InfoField label="Region" value={REGION_LABEL[project.region]} />
        <InfoField label="Timezone" value={project.timezone} mono />
        <InfoField label="Created" value={formatDate(project.created_at)} />
        <InfoField label="Last Activity" value={formatDate(project.last_activity_at)} />
      </div>
    </div>
  );
}

function InfoField({ label, value, mono }: { label: string; value: string; mono?: boolean }) {
  return (
    <div>
      <p style={{
        fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)',
        color: 'var(--text-tertiary)', textTransform: 'uppercase',
        letterSpacing: '0.04em', marginBottom: 4,
      }}>
        {label}
      </p>
      <p style={{
        fontSize: 'var(--text-sm)', color: 'var(--text-secondary)',
        fontFamily: mono ? 'var(--font-mono)' : 'var(--font-sans)',
      }}>
        {value}
      </p>
    </div>
  );
}
