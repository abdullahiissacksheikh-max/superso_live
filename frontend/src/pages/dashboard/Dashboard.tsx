import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import { useProjects } from '../../hooks/useProjects';
import ProjectCard from '../../components/projects/ProjectCard';
import CreateProjectModal from '../../components/projects/CreateProjectModal';
import EditProjectModal from '../../components/projects/EditProjectModal';
import DeleteProjectModal from '../../components/projects/DeleteProjectModal';
import ArchiveProjectModal from '../../components/projects/ArchiveProjectModal';
import { filterProjects, type ProjectFilter } from '../../components/projects/projectLifecycle';
import Skeleton from '../../components/ui/Skeleton';
import type { Project, CreateProjectPayload, UpdateProjectPayload } from '../../types/project.types';

export default function Dashboard() {
  const { projects, isLoading, error, search, setSearch, refetch, create, update, archive, remove } = useProjects();

  const [createOpen, setCreateOpen] = useState(false);
  const [editTarget, setEditTarget] = useState<Project | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<Project | null>(null);
  const [archiveError, setArchiveError] = useState<string | null>(null);

  const handleCreate = async (payload: CreateProjectPayload) => {
    await create(payload);
  };

  const handleUpdate = async (id: string, payload: UpdateProjectPayload) => {
    await update(id, payload);
    setEditTarget(null);
  };

  const [archiveTarget, setArchiveTarget] = useState<Project | null>(null);
  const [filter, setFilter] = useState<ProjectFilter>('active');

  const handleArchive = async (project: Project) => {
    setArchiveError(null);
    if (!project.is_archived) {
      setArchiveTarget(project);
      return;
    }
    try {
      await archive(project.id, false);
    } catch (err) {
      setArchiveError(err instanceof Error ? err.message : 'Failed to restore project');
    }
  };

  const handleDelete = async (id: string, opts?: { forceExternal?: boolean }) => {
    try {
      await remove(id, opts);
    } catch (err) {
      void refetch();
      throw err;
    }
    setDeleteTarget(null);
  };

  const visibleProjects = filterProjects(projects, filter);
  const archivedCount = projects.filter((p) => p.is_archived).length;
  const activeCount = projects.length - archivedCount;
  const hasProjects = projects.length > 0;

  return (
    <AppLayout>
      <div style={{ flex: 1, display: 'flex', flexDirection: 'column', minHeight: 'calc(100vh - 56px)' }}>
        {/* ── Loading skeleton ─────────────────────────────────────────── */}
        {isLoading && (
          <div className="ss-page">
            <div className="ss-page-header">
              <div>
                <Skeleton width={160} height={26} />
                <Skeleton width={280} height={14} style={{ marginTop: 8 }} />
              </div>
              <Skeleton width={128} height={38} borderRadius="var(--radius-md)" />
            </div>
            <div className="ss-project-grid">
              {[1, 2, 3].map((i) => (
                <div key={i} className="ss-card" style={{ overflow: 'hidden' }}>
                  <div style={{ height: 3, backgroundColor: 'var(--bg-raised)' }} />
                  <div style={{ padding: 20, display: 'flex', flexDirection: 'column', gap: 14 }}>
                    <div style={{ display: 'flex', gap: 12 }}>
                      <Skeleton width={42} height={42} borderRadius="var(--radius-md)" />
                      <div style={{ flex: 1, display: 'flex', flexDirection: 'column', gap: 6 }}>
                        <Skeleton width="68%" height={15} />
                        <Skeleton width="46%" height={12} />
                      </div>
                    </div>
                    <Skeleton width="92%" height={12} />
                    <Skeleton width="64%" height={12} />
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}

        {/* ── Error ───────────────────────────────────────────────────── */}
        {!isLoading && error && (
          <div style={{ flex: 1, display: 'flex', alignItems: 'center', justifyContent: 'center', padding: 24 }}>
            <div className="ss-card" style={{ textAlign: 'center', padding: 32, maxWidth: 420 }}>
              <p style={{ fontSize: 'var(--text-sm)', color: 'var(--status-danger-fg)', marginBottom: 16 }}>{error}</p>
              <button
                type="button"
                onClick={() => window.location.reload()}
                style={{
                  height: 36,
                  padding: '0 16px',
                  borderRadius: 'var(--radius-md)',
                  border: '1px solid var(--border-subtle)',
                  backgroundColor: 'var(--bg-surface)',
                  color: 'var(--text-primary)',
                  fontSize: 'var(--text-sm)',
                  fontWeight: 'var(--font-medium)',
                  cursor: 'pointer',
                }}
              >
                Retry
              </button>
            </div>
          </div>
        )}

        {/* ── Populated state ──────────────────────────────────────────── */}
        {!isLoading && !error && hasProjects && (
          <div className="ss-page">
            {/* Page Header */}
            <div className="ss-page-header">
              <div>
                <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap' }}>
                  <h1 className="ss-page-title">My Projects</h1>
                  <span className="ss-badge ss-badge--neutral ss-tabular">
                    {activeCount} active{archivedCount > 0 ? ` · ${archivedCount} archived` : ''}
                  </span>
                </div>
                <p className="ss-page-subtitle">
                  Manage your backend environments, infrastructure services, API keys, and realtime telemetry.
                </p>
              </div>
              <NewProjectButton onClick={() => setCreateOpen(true)} />
            </div>

            {/* Filter & Search Toolbar */}
            <div className="ss-toolbar">
              {/* Search box */}
              <div className="ss-search-box">
                <SearchIcon
                  style={{
                    position: 'absolute',
                    left: 11,
                    top: '50%',
                    transform: 'translateY(-50%)',
                    color: 'var(--text-muted)',
                    pointerEvents: 'none',
                  }}
                />
                <input
                  type="text"
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                  placeholder="Search projects…"
                  aria-label="Search projects"
                  style={{
                    height: 36,
                    width: '100%',
                    paddingLeft: 34,
                    paddingRight: search ? 32 : 12,
                    borderRadius: 'var(--radius-md)',
                    border: '1px solid var(--border-control)',
                    backgroundColor: 'var(--bg-surface)',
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
                {search && (
                  <button
                    type="button"
                    aria-label="Clear search"
                    onClick={() => setSearch('')}
                    style={{
                      position: 'absolute',
                      right: 8,
                      top: '50%',
                      transform: 'translateY(-50%)',
                      width: 20,
                      height: 20,
                      borderRadius: 'var(--radius-full)',
                      display: 'inline-flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      color: 'var(--text-muted)',
                      fontSize: 'var(--text-xs)',
                    }}
                  >
                    ✕
                  </button>
                )}
              </div>

              {/* Active / Archived / All Segmented Filter */}
              <div role="group" aria-label="Project status" className="ss-segmented">
                {(['active', 'archived', 'all'] as ProjectFilter[]).map((f) => (
                  <button
                    key={f}
                    type="button"
                    aria-pressed={filter === f}
                    onClick={() => setFilter(f)}
                    className={`ss-segmented__btn${filter === f ? ' is-active' : ''}`}
                  >
                    {f === 'active'
                      ? 'Active'
                      : f === 'archived'
                      ? `Archived${archivedCount ? ` (${archivedCount})` : ''}`
                      : 'All'}
                  </button>
                ))}
              </div>
            </div>

            {/* Archive error banner */}
            {archiveError && (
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
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  gap: 12,
                }}
              >
                <span>{archiveError}</span>
                <button
                  type="button"
                  onClick={() => setArchiveError(null)}
                  style={{
                    background: 'none',
                    border: 'none',
                    color: 'inherit',
                    cursor: 'pointer',
                    fontSize: 'var(--text-xs)',
                    fontWeight: 'var(--font-semibold)',
                    textDecoration: 'underline',
                  }}
                >
                  Dismiss
                </button>
              </div>
            )}

            {/* Empty filter or search state vs Project Grid */}
            {!search && projects.length > 0 && visibleProjects.length === 0 ? (
              <div
                className="ss-card"
                style={{
                  textAlign: 'center',
                  padding: '48px 24px',
                  display: 'flex',
                  flexDirection: 'column',
                  alignItems: 'center',
                  gap: 8,
                }}
              >
                <p style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)' }}>
                  {filter === 'archived'
                    ? 'No archived projects.'
                    : 'No active projects. Archived projects are under the Archived filter.'}
                </p>
              </div>
            ) : search && visibleProjects.length === 0 ? (
              <div
                className="ss-card"
                style={{
                  textAlign: 'center',
                  padding: '48px 24px',
                  display: 'flex',
                  flexDirection: 'column',
                  alignItems: 'center',
                  gap: 12,
                }}
              >
                <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
                  No projects match <strong style={{ color: 'var(--text-primary)' }}>"{search}"</strong>
                </p>
                <button
                  type="button"
                  onClick={() => setSearch('')}
                  style={{
                    height: 32,
                    padding: '0 12px',
                    borderRadius: 'var(--radius-md)',
                    border: '1px solid var(--border-subtle)',
                    backgroundColor: 'var(--bg-raised)',
                    color: 'var(--text-primary)',
                    fontSize: 'var(--text-xs)',
                    fontWeight: 'var(--font-medium)',
                  }}
                >
                  Clear search
                </button>
              </div>
            ) : (
              <div className="ss-project-grid">
                {visibleProjects.map((project) => (
                  <ProjectCard
                    key={project.id}
                    project={project}
                    onEdit={setEditTarget}
                    onArchive={handleArchive}
                    onDelete={setDeleteTarget}
                  />
                ))}
              </div>
            )}
          </div>
        )}

        {/* ── First-project empty state ────────────────────────────────── */}
        {!isLoading && !error && !hasProjects && (
          <EmptyState onCreateClick={() => setCreateOpen(true)} />
        )}
      </div>

      {/* ── Modals ──────────────────────────────────────────────────────── */}
      <CreateProjectModal
        isOpen={createOpen}
        onClose={() => setCreateOpen(false)}
        onCreate={handleCreate}
      />
      <EditProjectModal
        project={editTarget}
        isOpen={editTarget !== null}
        onClose={() => setEditTarget(null)}
        onUpdate={handleUpdate}
      />
      <ArchiveProjectModal
        project={archiveTarget}
        isOpen={archiveTarget !== null}
        onClose={() => setArchiveTarget(null)}
        onArchive={async (p) => {
          await archive(p.id, true);
        }}
      />
      <DeleteProjectModal
        project={deleteTarget}
        isOpen={deleteTarget !== null}
        onClose={() => setDeleteTarget(null)}
        onDelete={handleDelete}
      />
    </AppLayout>
  );
}

// ── Sub-components ─────────────────────────────────────────────────────────────

function EmptyState({ onCreateClick }: { onCreateClick: () => void }) {
  return (
    <div
      style={{
        flex: 1,
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        justifyContent: 'center',
        padding: '32px 16px',
        minHeight: 'calc(100vh - 56px)',
      }}
    >
      <div
        className="ss-card"
        style={{
          maxWidth: 460,
          width: '100%',
          padding: '36px 28px',
          textAlign: 'center',
          display: 'flex',
          flexDirection: 'column',
          alignItems: 'center',
          gap: 16,
        }}
      >
        <button
          type="button"
          onClick={onCreateClick}
          aria-label="Create Project"
          style={{
            width: 64,
            height: 64,
            borderRadius: 'var(--radius-xl)',
            backgroundColor: 'var(--accent-surface)',
            border: '1px solid var(--accent-border)',
            color: 'var(--accent-primary)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            cursor: 'pointer',
            transition: 'transform var(--transition-fast), box-shadow var(--transition-fast)',
            boxShadow: 'var(--shadow-sm)',
          }}
        >
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <path d="M12 5v14M5 12h14" />
          </svg>
        </button>

        <div>
          <h2 style={{ fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', letterSpacing: '-0.02em' }}>
            Create your first project
          </h2>
          <p style={{ marginTop: 6, fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', lineHeight: 1.55 }}>
            Provision an isolated workspace with Authentication, Database, Realtime, Media, Storage, Notifications, Payments, and AI Gateway.
          </p>
        </div>

        <NewProjectButton onClick={onCreateClick} />
      </div>
    </div>
  );
}

function NewProjectButton({ onClick }: { onClick: () => void }) {
  return (
    <button
      type="button"
      onClick={onClick}
      style={{
        height: 38,
        padding: '0 16px',
        borderRadius: 'var(--radius-md)',
        border: '1px solid transparent',
        backgroundColor: 'var(--accent-primary)',
        color: 'var(--text-on-accent)',
        fontSize: 'var(--text-sm)',
        fontWeight: 'var(--font-medium)',
        cursor: 'pointer',
        display: 'inline-flex',
        alignItems: 'center',
        gap: 8,
        transition: 'background-color var(--transition-fast), box-shadow var(--transition-fast)',
        letterSpacing: '-0.01em',
        boxShadow: 'var(--shadow-xs)',
        flexShrink: 0,
      }}
      onMouseEnter={(e) => {
        e.currentTarget.style.backgroundColor = 'var(--accent-primary-hover)';
      }}
      onMouseLeave={(e) => {
        e.currentTarget.style.backgroundColor = 'var(--accent-primary)';
      }}
    >
      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round">
        <path d="M12 5v14M5 12h14" />
      </svg>
      New Project
    </button>
  );
}

function SearchIcon({ style }: { style?: React.CSSProperties }) {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" style={style}>
      <circle cx="11" cy="11" r="8" />
      <path d="m21 21-4.35-4.35" />
    </svg>
  );
}
