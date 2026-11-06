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

  // Archive asks for confirmation; restore is immediate (nothing is lost).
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
      // The server archives a project whose deletion failed; refresh the list.
      void refetch();
      throw err;
    }
    setDeleteTarget(null);
  };

  const visibleProjects = filterProjects(projects, filter);
  const archivedCount = projects.filter((p) => p.is_archived).length;

  const hasProjects = projects.length > 0;

  return (
    <AppLayout>
      <div style={{ flex: 1, display: 'flex', flexDirection: 'column', minHeight: 'calc(100vh - 56px)' }}>
        {/* ── Loading skeleton ─────────────────────────────────────────── */}
        {isLoading && (
          <div style={{ padding: '32px 32px' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24 }}>
              <Skeleton width={140} height={22} />
              <Skeleton width={110} height={36} borderRadius="var(--radius-md)" />
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(280px, 1fr))', gap: 16 }}>
              {[1, 2, 3].map((i) => (
                <div key={i} style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden' }}>
                  <div style={{ height: 3, backgroundColor: 'var(--bg-tertiary)' }} />
                  <div style={{ padding: 16, display: 'flex', flexDirection: 'column', gap: 12 }}>
                    <div style={{ display: 'flex', gap: 10 }}>
                      <Skeleton width={40} height={40} borderRadius="var(--radius-md)" />
                      <div style={{ flex: 1, display: 'flex', flexDirection: 'column', gap: 6 }}>
                        <Skeleton width="70%" height={14} />
                        <Skeleton width="50%" height={11} />
                      </div>
                    </div>
                    <Skeleton width="90%" height={11} />
                    <Skeleton width="60%" height={11} />
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}

        {/* ── Error ───────────────────────────────────────────────────── */}
        {!isLoading && error && (
          <div style={{ flex: 1, display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
            <div style={{ textAlign: 'center' }}>
              <p style={{ fontSize: 'var(--text-sm)', color: 'var(--error)', marginBottom: 12 }}>{error}</p>
              <button onClick={() => window.location.reload()} style={{
                height: 34, padding: '0 16px', borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)', backgroundColor: 'transparent',
                color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer',
              }}>Retry</button>
            </div>
          </div>
        )}

        {/* ── Populated state ──────────────────────────────────────────── */}
        {!isLoading && !error && hasProjects && (
          <div style={{ padding: '32px 32px' }}>
            {/* Header row */}
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 20 }}>
              <h1 style={{ fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', letterSpacing: '-0.03em' }}>
                My Projects
              </h1>
              <div style={{ display: 'flex', gap: 10, alignItems: 'center' }}>
                {/* Search */}
                <div style={{ position: 'relative' }}>
                  <SearchIcon style={{ position: 'absolute', left: 10, top: '50%', transform: 'translateY(-50%)', color: 'var(--text-tertiary)', pointerEvents: 'none' }} />
                  <input
                    type="text"
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                    placeholder="Search projects…"
                    style={{
                      height: 34, paddingLeft: 32, paddingRight: 12,
                      borderRadius: 'var(--radius-md)',
                      border: '1px solid var(--border-default)',
                      backgroundColor: 'var(--bg-secondary)',
                      color: 'var(--text-primary)',
                      fontSize: 'var(--text-sm)', outline: 'none',
                      width: 220,
                      transition: 'border-color var(--transition-fast)',
                    }}
                    onFocus={(e) => { e.currentTarget.style.borderColor = 'var(--border-strong)'; }}
                    onBlur={(e) => { e.currentTarget.style.borderColor = 'var(--border-default)'; }}
                  />
                </div>
                {/* Active / Archived / All */}
                <div role="group" aria-label="Project status" style={{ display: 'flex', background: 'var(--bg-secondary)', borderRadius: 'var(--radius-md)', padding: 3, gap: 2 }}>
                  {(['active', 'archived', 'all'] as ProjectFilter[]).map((f) => (
                    <button key={f} type="button" aria-pressed={filter === f} onClick={() => setFilter(f)} style={{
                      height: 28, padding: '0 10px', borderRadius: 'calc(var(--radius-md) - 2px)', fontSize: 'var(--text-xs)', cursor: 'pointer',
                      border: filter === f ? '1px solid var(--border-default)' : '1px solid transparent',
                      background: filter === f ? 'var(--bg-primary)' : 'transparent',
                      color: filter === f ? 'var(--text-primary)' : 'var(--text-secondary)',
                    }}>
                      {f === 'active' ? 'Active' : f === 'archived' ? `Archived${archivedCount ? ` (${archivedCount})` : ''}` : 'All'}
                    </button>
                  ))}
                </div>
                {/* New project */}
                <NewProjectButton onClick={() => setCreateOpen(true)} />
              </div>
            </div>

            {/* Archive error banner */}
            {archiveError && (
              <div role="alert" style={{
                padding: '10px 14px', borderRadius: 'var(--radius-md)',
                backgroundColor: 'var(--error-bg)', border: '1px solid var(--error)',
                color: 'var(--error)', fontSize: 'var(--text-sm)', marginBottom: 16,
              }}>
                {archiveError}
                <button onClick={() => setArchiveError(null)} style={{ marginLeft: 12, background: 'none', border: 'none', color: 'inherit', cursor: 'pointer', fontSize: 'inherit', textDecoration: 'underline' }}>Dismiss</button>
              </div>
            )}

            {/* Search: no results */}
            {!search && projects.length > 0 && visibleProjects.length === 0 ? (
              <div style={{ textAlign: 'center', paddingTop: 60 }}>
                <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>
                  {filter === 'archived' ? 'No archived projects.' : 'No active projects. Archived projects are under the Archived filter.'}
                </p>
              </div>
            ) : search && visibleProjects.length === 0 ? (
              <div style={{ textAlign: 'center', paddingTop: 60 }}>
                <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>
                  No projects match <strong style={{ color: 'var(--text-secondary)' }}>"{search}"</strong>
                </p>
              </div>
            ) : (
              <div style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fill, minmax(280px, 1fr))',
                gap: 16,
              }}>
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

        {/* ── Empty state ──────────────────────────────────────────────── */}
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
        onArchive={async (p) => { await archive(p.id, true); }}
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
  const [isHovered, setIsHovered] = useState(false);
  const [isPressed, setIsPressed] = useState(false);

  return (
    <div style={{ flex: 1, display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', minHeight: 'calc(100vh - 56px)' }}>
      <button
        onMouseEnter={() => setIsHovered(true)}
        onMouseLeave={() => { setIsHovered(false); setIsPressed(false); }}
        onMouseDown={() => setIsPressed(true)}
        onMouseUp={() => setIsPressed(false)}
        onClick={onCreateClick}
        aria-label="Create Project"
        style={{
          width: 80, height: 80,
          borderRadius: 'var(--radius-full)',
          backgroundColor: isPressed ? 'var(--bg-tertiary)' : isHovered ? 'var(--bg-secondary)' : 'var(--bg-primary)',
          border: `1.5px solid ${isHovered ? 'var(--border-strong)' : 'var(--border-default)'}`,
          display: 'flex', alignItems: 'center', justifyContent: 'center',
          cursor: 'pointer',
          transition: 'all 200ms cubic-bezier(0.16, 1, 0.3, 1)',
          transform: isPressed ? 'scale(0.95)' : isHovered ? 'scale(1.04)' : 'scale(1)',
          boxShadow: isHovered ? 'var(--shadow-lg)' : 'var(--shadow-sm)',
        }}
      >
        <svg width="24" height="24" viewBox="0 0 24 24" fill="none"
          stroke={isHovered ? 'var(--text-primary)' : 'var(--text-tertiary)'}
          strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round"
          style={{ transition: 'stroke var(--transition-base)' }}>
          <path d="M12 5v14M5 12h14" />
        </svg>
      </button>
      <p style={{
        marginTop: 16,
        fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)',
        color: isHovered ? 'var(--text-primary)' : 'var(--text-tertiary)',
        letterSpacing: '-0.01em',
        transition: 'color var(--transition-base)',
        userSelect: 'none',
      }}>
        Create Project
      </p>
    </div>
  );
}

function NewProjectButton({ onClick }: { onClick: () => void }) {
  return (
    <button
      onClick={onClick}
      style={{
        height: 34, padding: '0 14px',
        borderRadius: 'var(--radius-md)',
        border: 'none',
        backgroundColor: 'var(--accent)',
        color: 'var(--text-inverse)',
        fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)',
        cursor: 'pointer',
        display: 'flex', alignItems: 'center', gap: 6,
        transition: 'opacity var(--transition-fast)',
        letterSpacing: '-0.01em',
      }}
      onMouseEnter={(e) => { e.currentTarget.style.opacity = '0.85'; }}
      onMouseLeave={(e) => { e.currentTarget.style.opacity = '1'; }}
    >
      <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round">
        <path d="M12 5v14M5 12h14" />
      </svg>
      New Project
    </button>
  );
}

function SearchIcon({ style }: { style?: React.CSSProperties }) {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" style={style}>
      <circle cx="11" cy="11" r="8" /><path d="m21 21-4.35-4.35" />
    </svg>
  );
}
