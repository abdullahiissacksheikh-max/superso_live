import { ownerProjects } from '../../ownerProjects';
import { useState, useRef, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import type { Project } from '../../types/project.types';
import { COLOR_MAP, ENVIRONMENT_LABEL, REGION_LABEL, STATUS_LABEL } from '../../types/project.types';

interface ProjectCardProps {
  project: Project;
  onEdit: (project: Project) => void;
  onArchive: (project: Project) => void;
  onDelete: (project: Project) => void;
}

function formatRelativeDate(iso: string | null | undefined): string {
  if (!iso) return '—';
  const diff = Date.now() - new Date(iso).getTime();
  const days = Math.floor(diff / 86_400_000);
  if (days === 0) return 'Today';
  if (days === 1) return 'Yesterday';
  if (days < 30) return `${days}d ago`;
  const months = Math.floor(days / 30);
  if (months < 12) return `${months}mo ago`;
  return `${Math.floor(months / 12)}y ago`;
}

export default function ProjectCard({ project, onEdit, onArchive, onDelete }: ProjectCardProps) {
  const navigate = useNavigate();
  const colorHex = COLOR_MAP[project.color]?.hex ?? '#4546AF';

  const handleOpen = () => navigate(`/dashboard/projects/${project.id}/${ownerProjects ? 'settings' : 'overview'}`);

  const envVariant = project.environment === 'production' ? 'info' : 'neutral';
  const statusVariant =
    project.status === 'active'
      ? 'success'
      : project.status === 'suspended'
      ? 'warning'
      : 'neutral';

  return (
    <article
      className="ss-card ss-card--interactive"
      style={{
        position: 'relative',
        overflow: 'hidden',
        display: 'flex',
        flexDirection: 'column',
      }}
    >
      {/* Color accent bar */}
      <div style={{ height: 3, backgroundColor: colorHex }} />

      {/* Card body */}
      <div style={{ padding: '18px 18px 16px', flex: 1, display: 'flex', flexDirection: 'column', gap: 14 }}>
        {/* Header row: logo + name + three-dots */}
        <div style={{ display: 'flex', alignItems: 'flex-start', gap: 12 }}>
          {/* Logo */}
          <div
            onClick={handleOpen}
            style={{
              width: 42,
              height: 42,
              borderRadius: 'var(--radius-md)',
              flexShrink: 0,
              overflow: 'hidden',
              backgroundColor: colorHex,
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              boxShadow: 'inset 0 1px 0 rgba(255,255,255,0.22)',
              cursor: 'pointer',
            }}
          >
            {project.logo_url ? (
              <img src={project.logo_url} alt={project.name} style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
            ) : (
              <span style={{ fontSize: 'var(--text-base)', fontWeight: 'var(--font-bold)', color: '#fff', userSelect: 'none' }}>
                {project.name[0]?.toUpperCase()}
              </span>
            )}
          </div>

          {/* Name + slug */}
          <div style={{ flex: 1, minWidth: 0 }}>
            <button
              type="button"
              onClick={handleOpen}
              style={{
                background: 'none',
                border: 'none',
                padding: 0,
                textAlign: 'left',
                width: '100%',
                cursor: 'pointer',
              }}
            >
              <p
                style={{
                  fontSize: '0.9375rem',
                  fontWeight: 'var(--font-semibold)',
                  color: 'var(--text-primary)',
                  letterSpacing: '-0.02em',
                  whiteSpace: 'nowrap',
                  overflow: 'hidden',
                  textOverflow: 'ellipsis',
                }}
              >
                {project.name}
              </p>
            </button>
            <p
              className="ss-mono"
              style={{
                fontSize: '0.75rem',
                color: 'var(--text-muted)',
                marginTop: 2,
                whiteSpace: 'nowrap',
                overflow: 'hidden',
                textOverflow: 'ellipsis',
              }}
            >
              {project.slug}
            </p>
          </div>

          {/* Three-dots menu */}
          <CardMenu project={project} onOpen={handleOpen} onEdit={onEdit} onArchive={onArchive} onDelete={onDelete} />
        </div>

        {/* Description */}
        {project.description ? (
          <p
            style={{
              fontSize: 'var(--text-xs)',
              color: 'var(--text-secondary)',
              lineHeight: 1.55,
              display: '-webkit-box',
              WebkitLineClamp: 2,
              WebkitBoxOrient: 'vertical',
              overflow: 'hidden',
            }}
          >
            {project.description}
          </p>
        ) : (
          <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-muted)', fontStyle: 'italic' }}>
            No project description configured
          </p>
        )}

        {/* Badges */}
        <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
          <span className={`ss-badge ss-badge--${envVariant}`}>
            {ENVIRONMENT_LABEL[project.environment]}
          </span>
          <span className={`ss-badge ss-badge--${statusVariant}`}>
            <span className="ss-badge__dot" />
            {STATUS_LABEL[project.status]}
          </span>
        </div>

        {/* Meta Footer */}
        <div
          style={{
            display: 'flex',
            flexDirection: 'column',
            gap: 5,
            marginTop: 'auto',
            paddingTop: 12,
            borderTop: '1px solid var(--border-subtle)',
          }}
        >
          <MetaRow icon={<GlobeIcon />} label={REGION_LABEL[project.region]} />
          <MetaRow icon={<ClockIcon />} label={`Last activity ${formatRelativeDate(project.last_activity_at)}`} />
          <MetaRow icon={<CalendarIcon />} label={`Created ${formatRelativeDate(project.created_at)}`} />
        </div>
      </div>
    </article>
  );
}

// ── CardMenu ──────────────────────────────────────────────────────────────────

interface CardMenuProps {
  project: Project;
  onOpen: () => void;
  onEdit: (p: Project) => void;
  onArchive: (p: Project) => void;
  onDelete: (p: Project) => void;
}

function CardMenu({ project, onOpen, onEdit, onArchive, onDelete }: CardMenuProps) {
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const handler = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener('mousedown', handler);
    return () => document.removeEventListener('mousedown', handler);
  }, [open]);

  const action = (fn: () => void) => {
    setOpen(false);
    fn();
  };

  return (
    <div ref={ref} style={{ position: 'relative', flexShrink: 0 }}>
      <button
        type="button"
        onClick={(e) => {
          e.stopPropagation();
          setOpen((p) => !p);
        }}
        aria-label="Project options"
        style={{
          width: 30,
          height: 30,
          borderRadius: 'var(--radius-md)',
          border: '1px solid transparent',
          backgroundColor: open ? 'var(--bg-raised)' : 'transparent',
          color: 'var(--text-secondary)',
          cursor: 'pointer',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          transition: 'background-color var(--transition-fast), color var(--transition-fast)',
        }}
        onMouseEnter={(e) => {
          e.currentTarget.style.backgroundColor = 'var(--bg-raised)';
          e.currentTarget.style.color = 'var(--text-primary)';
        }}
        onMouseLeave={(e) => {
          if (!open) {
            e.currentTarget.style.backgroundColor = 'transparent';
            e.currentTarget.style.color = 'var(--text-secondary)';
          }
        }}
      >
        <DotsIcon />
      </button>

      {open && (
        <div
          style={{
            position: 'absolute',
            top: 'calc(100% + 4px)',
            right: 0,
            minWidth: 168,
            backgroundColor: 'var(--bg-surface)',
            border: '1px solid var(--border-subtle)',
            borderRadius: 'var(--radius-lg)',
            boxShadow: 'var(--shadow-lg)',
            padding: '4px',
            zIndex: 'var(--z-dropdown)',
          }}
        >
          <DropItem label="Open" onClick={() => action(onOpen)} />
          <DropItem label="Edit" onClick={() => action(() => onEdit(project))} />
          <DropItem
            label={project.is_archived ? 'Restore' : 'Archive'}
            onClick={() => action(() => onArchive(project))}
          />
          <div style={{ height: 1, backgroundColor: 'var(--border-subtle)', margin: '4px 0' }} />
          <DropItem label="Delete" onClick={() => action(() => onDelete(project))} danger />
        </div>
      )}
    </div>
  );
}

function DropItem({ label, onClick, danger }: { label: string; onClick: () => void; danger?: boolean }) {
  const [hovered, setHovered] = useState(false);
  return (
    <button
      type="button"
      onClick={onClick}
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      style={{
        display: 'block',
        width: '100%',
        textAlign: 'left',
        padding: '7px 10px',
        borderRadius: 'var(--radius-sm)',
        border: 'none',
        backgroundColor: hovered
          ? danger
            ? 'var(--status-danger-bg)'
            : 'var(--bg-raised)'
          : 'transparent',
        color: danger
          ? 'var(--status-danger-fg)'
          : hovered
          ? 'var(--text-primary)'
          : 'var(--text-secondary)',
        fontSize: 'var(--text-xs)',
        fontWeight: 'var(--font-medium)',
        cursor: 'pointer',
        transition: 'background-color var(--transition-fast), color var(--transition-fast)',
      }}
    >
      {label}
    </button>
  );
}

function MetaRow({ icon, label }: { icon: React.ReactNode; label: string }) {
  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
      <span style={{ color: 'var(--text-muted)', display: 'flex', flexShrink: 0 }}>{icon}</span>
      <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>{label}</span>
    </div>
  );
}

function DotsIcon() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor">
      <circle cx="12" cy="5" r="1.5" />
      <circle cx="12" cy="12" r="1.5" />
      <circle cx="12" cy="19" r="1.5" />
    </svg>
  );
}
function GlobeIcon() {
  return (
    <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
      <circle cx="12" cy="12" r="10" />
      <path d="M2 12h20M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z" />
    </svg>
  );
}
function ClockIcon() {
  return (
    <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
      <circle cx="12" cy="12" r="10" />
      <path d="M12 6v6l4 2" />
    </svg>
  );
}
function CalendarIcon() {
  return (
    <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
      <rect x="3" y="4" width="18" height="18" rx="2" />
      <path d="M16 2v4M8 2v4M3 10h18" />
    </svg>
  );
}
