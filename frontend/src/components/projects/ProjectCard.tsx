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
  const colorHex = COLOR_MAP[project.color]?.hex ?? '#6B7280';

  const handleOpen = () => navigate(`/dashboard/projects/${project.id}/overview`);

  return (
    <div
      style={{
        position: 'relative',
        backgroundColor: 'var(--bg-primary)',
        border: '1px solid var(--border-default)',
        borderRadius: 'var(--radius-lg)',
        overflow: 'hidden',
        display: 'flex',
        flexDirection: 'column',
        transition: 'border-color var(--transition-fast), box-shadow var(--transition-fast)',
        cursor: 'default',
      }}
      onMouseEnter={(e) => {
        e.currentTarget.style.borderColor = 'var(--border-strong)';
        e.currentTarget.style.boxShadow = 'var(--shadow-md)';
      }}
      onMouseLeave={(e) => {
        e.currentTarget.style.borderColor = 'var(--border-default)';
        e.currentTarget.style.boxShadow = 'none';
      }}
    >
      {/* Color accent bar */}
      <div style={{ height: 3, backgroundColor: colorHex }} />

      {/* Card body */}
      <div style={{ padding: '16px 16px 14px', flex: 1, display: 'flex', flexDirection: 'column', gap: 12 }}>
        {/* Header row: logo + name + three-dots */}
        <div style={{ display: 'flex', alignItems: 'flex-start', gap: 10 }}>
          {/* Logo */}
          <div
            style={{
              width: 40, height: 40, borderRadius: 'var(--radius-md)',
              flexShrink: 0, overflow: 'hidden',
              backgroundColor: colorHex,
              display: 'flex', alignItems: 'center', justifyContent: 'center',
              border: '1px solid rgba(0,0,0,0.08)',
            }}
          >
            {project.logo_url ? (
              <img src={project.logo_url} alt={project.name} style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
            ) : (
              <span style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-bold)', color: '#fff', userSelect: 'none' }}>
                {project.name[0]?.toUpperCase()}
              </span>
            )}
          </div>

          {/* Name + slug */}
          <div style={{ flex: 1, minWidth: 0 }}>
            <button
              onClick={handleOpen}
              style={{
                background: 'none', border: 'none', padding: 0, textAlign: 'left',
                width: '100%', cursor: 'pointer',
              }}
            >
              <p style={{
                fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)',
                color: 'var(--text-primary)', letterSpacing: '-0.02em',
                whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis',
              }}>
                {project.name}
              </p>
            </button>
            <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginTop: 1, fontFamily: 'var(--font-mono)' }}>
              {project.slug}
            </p>
          </div>

          {/* Three-dots menu */}
          <CardMenu project={project} onOpen={handleOpen} onEdit={onEdit} onArchive={onArchive} onDelete={onDelete} />
        </div>

        {/* Description */}
        {project.description && (
          <p style={{
            fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', lineHeight: 1.6,
            display: '-webkit-box', WebkitLineClamp: 2, WebkitBoxOrient: 'vertical', overflow: 'hidden',
          }}>
            {project.description}
          </p>
        )}

        {/* Badges */}
        <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
          <Badge variant={project.environment === 'production' ? 'green' : 'gray'}>
            {ENVIRONMENT_LABEL[project.environment]}
          </Badge>
          <Badge variant={project.status === 'active' ? 'green' : project.status === 'suspended' ? 'orange' : 'gray'}>
            {STATUS_LABEL[project.status]}
          </Badge>
        </div>

        {/* Meta */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: 4, marginTop: 'auto' }}>
          <MetaRow icon={<GlobeIcon />} label={REGION_LABEL[project.region]} />
          <MetaRow icon={<ClockIcon />} label={`Last activity ${formatRelativeDate(project.last_activity_at)}`} />
          <MetaRow icon={<CalendarIcon />} label={`Created ${formatRelativeDate(project.created_at)}`} />
        </div>
      </div>
    </div>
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
        onClick={(e) => { e.stopPropagation(); setOpen((p) => !p); }}
        aria-label="Project options"
        style={{
          width: 28, height: 28, borderRadius: 'var(--radius-md)',
          border: 'none', backgroundColor: open ? 'var(--bg-tertiary)' : 'transparent',
          color: 'var(--text-tertiary)', cursor: 'pointer',
          display: 'flex', alignItems: 'center', justifyContent: 'center',
          transition: 'background-color var(--transition-fast)',
        }}
        onMouseEnter={(e) => { e.currentTarget.style.backgroundColor = 'var(--bg-tertiary)'; }}
        onMouseLeave={(e) => { if (!open) e.currentTarget.style.backgroundColor = 'transparent'; }}
      >
        <DotsIcon />
      </button>

      {open && (
        <div style={{
          position: 'absolute', top: 'calc(100% + 4px)', right: 0,
          minWidth: 160, backgroundColor: 'var(--bg-primary)',
          border: '1px solid var(--border-default)', borderRadius: 'var(--radius-md)',
          boxShadow: 'var(--shadow-lg)', padding: '4px', zIndex: 50,
        }}>
          <DropItem label="Open" onClick={() => action(onOpen)} />
          <DropItem label="Edit" onClick={() => action(() => onEdit(project))} />
          <DropItem
            label={project.is_archived ? 'Restore' : 'Archive'}
            onClick={() => action(() => onArchive(project))}
          />
          <div style={{ height: 1, backgroundColor: 'var(--border-default)', margin: '4px 0' }} />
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
      onClick={onClick}
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      style={{
        display: 'block', width: '100%', textAlign: 'left',
        padding: '6px 10px', borderRadius: 'var(--radius-sm)',
        border: 'none',
        backgroundColor: hovered ? (danger ? 'var(--error-bg)' : 'var(--bg-overlay)') : 'transparent',
        color: danger ? 'var(--error)' : hovered ? 'var(--text-primary)' : 'var(--text-secondary)',
        fontSize: 'var(--text-xs)', cursor: 'pointer',
        transition: 'background-color var(--transition-fast), color var(--transition-fast)',
      }}
    >
      {label}
    </button>
  );
}

// ── Badge ─────────────────────────────────────────────────────────────────────

type BadgeVariant = 'green' | 'orange' | 'gray';

const BADGE_STYLES: Record<BadgeVariant, { color: string; bg: string }> = {
  green:  { color: '#16a34a', bg: 'rgba(22,163,74,0.1)' },
  orange: { color: '#d97706', bg: 'rgba(217,119,6,0.1)' },
  gray:   { color: 'var(--text-tertiary)', bg: 'var(--bg-tertiary)' },
};

function Badge({ variant, children }: { variant: BadgeVariant; children: React.ReactNode }) {
  const s = BADGE_STYLES[variant];
  return (
    <span style={{
      display: 'inline-flex', alignItems: 'center',
      padding: '2px 8px', borderRadius: 'var(--radius-full)',
      fontSize: '0.65rem', fontWeight: 'var(--font-semibold)',
      letterSpacing: '0.03em', textTransform: 'uppercase',
      color: s.color, backgroundColor: s.bg,
    }}>
      {children}
    </span>
  );
}

// ── MetaRow ───────────────────────────────────────────────────────────────────

function MetaRow({ icon, label }: { icon: React.ReactNode; label: string }) {
  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
      <span style={{ color: 'var(--text-tertiary)', display: 'flex', flexShrink: 0 }}>{icon}</span>
      <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{label}</span>
    </div>
  );
}

// ── Icons ─────────────────────────────────────────────────────────────────────
function DotsIcon() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor">
      <circle cx="12" cy="5" r="1.5" /><circle cx="12" cy="12" r="1.5" /><circle cx="12" cy="19" r="1.5" />
    </svg>
  );
}
function GlobeIcon() {
  return <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><circle cx="12" cy="12" r="10" /><path d="M2 12h20M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z" /></svg>;
}
function ClockIcon() {
  return <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><circle cx="12" cy="12" r="10" /><path d="M12 6v6l4 2" /></svg>;
}
function CalendarIcon() {
  return <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><rect x="3" y="4" width="18" height="18" rx="2" /><path d="M16 2v4M8 2v4M3 10h18" /></svg>;
}
