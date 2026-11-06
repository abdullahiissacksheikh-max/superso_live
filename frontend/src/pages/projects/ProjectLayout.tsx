import { useState, useEffect } from 'react';
import { Outlet, useParams, useNavigate, useLocation } from 'react-router-dom';
import { useTheme } from '../../theme/ThemeContext';
import { projectService } from '../../services/project.service';
import type { Project } from '../../types/project.types';
import { COLOR_MAP, ENVIRONMENT_LABEL, STATUS_LABEL } from '../../types/project.types';
import AvatarDropdown from '../../components/ui/AvatarDropdown';

const SIDEBAR_WIDTH = 220;

export default function ProjectLayout() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const location = useLocation();
  const { theme, toggleTheme } = useTheme();

  const [project, setProject] = useState<Project | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!id) return;
    setIsLoading(true);
    projectService
      .getById(id)
      .then(setProject)
      .catch((err) => setError(err instanceof Error ? err.message : 'Failed to load project'))
      .finally(() => setIsLoading(false));
  }, [id]);

  if (isLoading) return <LoadingState />;
  if (error || !project) return <ErrorState message={error ?? 'Project not found'} onBack={() => navigate('/dashboard')} />;

  const colorHex = COLOR_MAP[project.color]?.hex ?? '#6B7280';
  const currentPath = location.pathname;
  const basePath = `/dashboard/projects/${id}`;

  const navItems = [
    { label: 'Overview',       path: `${basePath}/overview`,          activePrefix: `${basePath}/overview`,      enabled: true },
    { label: 'API Keys',       path: `${basePath}/api-keys`,          activePrefix: `${basePath}/api-keys`,     enabled: true },
    { label: 'Authentication', path: `${basePath}/auth/providers`,    activePrefix: `${basePath}/auth`,         enabled: true },
    { label: 'Database',       path: `${basePath}/database/overview`,  activePrefix: `${basePath}/database`,  enabled: true },
    { label: 'Realtime',       path: `${basePath}/realtime/overview`, activePrefix: `${basePath}/realtime`, enabled: true },
    { label: 'Media',          path: `${basePath}/media/overview`,    activePrefix: `${basePath}/media`,    enabled: true },
    { label: 'Storage',        path: `${basePath}/storage/overview`,       activePrefix: `${basePath}/storage`,       enabled: true },
    { label: 'Notifications',   path: `${basePath}/notifications/overview`, activePrefix: `${basePath}/notifications`, enabled: true },
    { label: 'Payment Gateways', path: `${basePath}/payment/overview`,     activePrefix: `${basePath}/payment`,       enabled: true },
    { label: 'AI Gateway',     path: `${basePath}/ai/overview`,            activePrefix: `${basePath}/ai`,            enabled: true },
    { label: 'Analytics',      path: `${basePath}/analytics`,              activePrefix: `${basePath}/analytics`,     enabled: true },
    { label: 'Settings',       path: `${basePath}/settings`,          activePrefix: `${basePath}/settings`,     enabled: true },
  ];

  return (
    <div style={{ minHeight: '100vh', backgroundColor: 'var(--bg-primary)', display: 'flex', flexDirection: 'column' }}>
      {/* ── Fixed top header ───────────────────────────────────────────── */}
      <header style={{
        position: 'fixed', top: 0, left: 0, right: 0, height: 56, zIndex: 50,
        backgroundColor: 'var(--bg-primary)', borderBottom: '1px solid var(--border-default)',
        display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        padding: '0 20px',
      }}>
        {/* Left: back + project identity */}
        <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
          {/* Back to dashboard */}
          <button
            onClick={() => navigate('/dashboard')}
            title="Back to Dashboard"
            style={{
              width: 28, height: 28, borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)', backgroundColor: 'transparent',
              color: 'var(--text-tertiary)', cursor: 'pointer',
              display: 'flex', alignItems: 'center', justifyContent: 'center',
              transition: 'all var(--transition-fast)',
            }}
            onMouseEnter={(e) => { e.currentTarget.style.color = 'var(--text-primary)'; e.currentTarget.style.borderColor = 'var(--border-strong)'; }}
            onMouseLeave={(e) => { e.currentTarget.style.color = 'var(--text-tertiary)'; e.currentTarget.style.borderColor = 'var(--border-default)'; }}
          >
            <ChevronLeftIcon />
          </button>

          <div style={{ width: 1, height: 20, backgroundColor: 'var(--border-default)' }} />

          {/* Project logo */}
          <div style={{
            width: 28, height: 28, borderRadius: 'var(--radius-sm)',
            flexShrink: 0, overflow: 'hidden',
            backgroundColor: colorHex,
            display: 'flex', alignItems: 'center', justifyContent: 'center',
          }}>
            {project.logo_url ? (
              <img src={project.logo_url} alt={project.name} style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
            ) : (
              <span style={{ fontSize: '0.7rem', fontWeight: 'var(--font-bold)', color: '#fff', userSelect: 'none' }}>
                {project.name[0]?.toUpperCase()}
              </span>
            )}
          </div>

          {/* Project name */}
          <span style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', letterSpacing: '-0.02em' }}>
            {project.name}
          </span>

          {/* Badges */}
          <StatusBadge label={ENVIRONMENT_LABEL[project.environment]} variant={project.environment === 'production' ? 'green' : 'gray'} />
          <StatusBadge label={STATUS_LABEL[project.status]} variant={project.status === 'active' ? 'green' : project.status === 'suspended' ? 'orange' : 'gray'} />
        </div>

        {/* Right: settings + theme toggle + avatar */}
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <button
            onClick={() => navigate(`${basePath}/settings`)}
            title="Project Settings"
            style={{
              width: 32, height: 32, borderRadius: 'var(--radius-md)',
              display: 'flex', alignItems: 'center', justifyContent: 'center',
              backgroundColor: currentPath === `${basePath}/settings` ? 'var(--bg-tertiary)' : 'transparent',
              border: '1px solid var(--border-default)',
              color: currentPath === `${basePath}/settings` ? 'var(--text-primary)' : 'var(--text-secondary)',
              cursor: 'pointer',
              transition: 'all var(--transition-fast)',
            }}
            onMouseEnter={(e) => { e.currentTarget.style.backgroundColor = 'var(--bg-overlay)'; e.currentTarget.style.color = 'var(--text-primary)'; }}
            onMouseLeave={(e) => {
              e.currentTarget.style.backgroundColor = currentPath === `${basePath}/settings` ? 'var(--bg-tertiary)' : 'transparent';
              e.currentTarget.style.color = currentPath === `${basePath}/settings` ? 'var(--text-primary)' : 'var(--text-secondary)';
            }}
          >
            <SettingsIcon />
          </button>
          <ThemeToggle theme={theme} onToggle={toggleTheme} />
          <AvatarDropdown />
        </div>
      </header>

      {/* ── Body (sidebar + content) ───────────────────────────────────── */}
      <div style={{ display: 'flex', paddingTop: 56, minHeight: '100vh' }}>
        {/* Left sidebar */}
        <aside style={{
          width: SIDEBAR_WIDTH,
          flexShrink: 0,
          position: 'fixed',
          top: 56,
          left: 0,
          bottom: 0,
          overflowY: 'auto',
          borderRight: '1px solid var(--border-default)',
          backgroundColor: 'var(--bg-primary)',
          padding: '16px 8px',
          display: 'flex',
          flexDirection: 'column',
          gap: 2,
        }}>
          {navItems.map((item) => {
            const isActive = item.enabled && item.activePrefix !== '' &&
              currentPath.startsWith(item.activePrefix);
            const isDisabled = !item.enabled;

            return (
              <div key={item.label} style={{ position: 'relative' }}>
                <button
                  onClick={() => { if (item.enabled && item.path) navigate(item.path); }}
                  disabled={isDisabled}
                  style={{
                    width: '100%', textAlign: 'left',
                    padding: '7px 12px',
                    borderRadius: 'var(--radius-md)',
                    border: 'none',
                    backgroundColor: isActive ? 'var(--bg-tertiary)' : 'transparent',
                    color: isDisabled ? 'var(--text-tertiary)' : isActive ? 'var(--text-primary)' : 'var(--text-secondary)',
                    fontSize: 'var(--text-sm)',
                    fontWeight: isActive ? 'var(--font-medium)' : 'var(--font-regular)',
                    cursor: isDisabled ? 'default' : 'pointer',
                    display: 'flex', alignItems: 'center', justifyContent: 'space-between',
                    transition: 'background-color var(--transition-fast), color var(--transition-fast)',
                  }}
                  onMouseEnter={(e) => { if (!isDisabled && !isActive) e.currentTarget.style.backgroundColor = 'var(--bg-overlay)'; }}
                  onMouseLeave={(e) => { if (!isActive) e.currentTarget.style.backgroundColor = 'transparent'; }}
                >
                  <span>{item.label}</span>
                  {isDisabled && (
                    <span style={{
                      fontSize: '0.6rem', fontWeight: 'var(--font-semibold)',
                      letterSpacing: '0.04em', textTransform: 'uppercase',
                      color: 'var(--text-tertiary)',
                      backgroundColor: 'var(--bg-tertiary)',
                      padding: '1px 6px', borderRadius: 'var(--radius-full)',
                      border: '1px solid var(--border-default)',
                    }}>
                      Soon
                    </span>
                  )}
                </button>
              </div>
            );
          })}
        </aside>

        {/* Content area */}
        <main style={{ flex: 1, marginLeft: SIDEBAR_WIDTH, minHeight: 'calc(100vh - 56px)' }}>
          <Outlet context={{ project, setProject }} />
        </main>
      </div>
    </div>
  );
}

// ── Helpers ───────────────────────────────────────────────────────────────────

function StatusBadge({ label, variant }: { label: string; variant: 'green' | 'orange' | 'gray' }) {
  const colors = {
    green:  { color: '#16a34a', bg: 'rgba(22,163,74,0.1)' },
    orange: { color: '#d97706', bg: 'rgba(217,119,6,0.1)' },
    gray:   { color: 'var(--text-tertiary)', bg: 'var(--bg-tertiary)' },
  };
  const s = colors[variant];
  return (
    <span style={{
      padding: '2px 8px', borderRadius: 'var(--radius-full)',
      fontSize: '0.65rem', fontWeight: 'var(--font-semibold)',
      letterSpacing: '0.03em', textTransform: 'uppercase',
      color: s.color, backgroundColor: s.bg,
    }}>
      {label}
    </span>
  );
}

function ThemeToggle({ theme, onToggle }: { theme: string; onToggle: () => void }) {
  return (
    <button
      onClick={onToggle}
      aria-label={`Switch to ${theme === 'dark' ? 'light' : 'dark'} mode`}
      style={{
        width: 32, height: 32, borderRadius: 'var(--radius-md)',
        display: 'flex', alignItems: 'center', justifyContent: 'center',
        backgroundColor: 'transparent', border: '1px solid var(--border-default)',
        color: 'var(--text-secondary)', cursor: 'pointer',
        transition: 'all var(--transition-fast)',
      }}
      onMouseEnter={(e) => { e.currentTarget.style.backgroundColor = 'var(--bg-overlay)'; e.currentTarget.style.color = 'var(--text-primary)'; }}
      onMouseLeave={(e) => { e.currentTarget.style.backgroundColor = 'transparent'; e.currentTarget.style.color = 'var(--text-secondary)'; }}
    >
      {theme === 'dark'
        ? <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><circle cx="12" cy="12" r="4" /><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41" /></svg>
        : <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z" /></svg>
      }
    </button>
  );
}

function LoadingState() {
  return (
    <div style={{ minHeight: '100vh', backgroundColor: 'var(--bg-primary)', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="var(--text-tertiary)" strokeWidth="2" strokeLinecap="round"
        style={{ animation: 'spin 0.7s linear infinite' }}>
        <style>{`@keyframes spin{to{transform:rotate(360deg)}}`}</style>
        <path d="M12 2v4M12 18v4M4.93 4.93l2.83 2.83M16.24 16.24l2.83 2.83M2 12h4M18 12h4M4.93 19.07l2.83-2.83M16.24 7.76l2.83-2.83" />
      </svg>
    </div>
  );
}

function ErrorState({ message, onBack }: { message: string; onBack: () => void }) {
  return (
    <div style={{ minHeight: '100vh', backgroundColor: 'var(--bg-primary)', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
      <div style={{ textAlign: 'center' }}>
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--error)', marginBottom: 16 }}>{message}</p>
        <button onClick={onBack} style={{
          height: 36, padding: '0 16px', borderRadius: 'var(--radius-md)',
          border: '1px solid var(--border-default)', backgroundColor: 'transparent',
          color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer',
        }}>← Back to Dashboard</button>
      </div>
    </div>
  );
}

function ChevronLeftIcon() {
  return <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M15 18l-6-6 6-6" /></svg>;
}

function SettingsIcon() {
  return <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><circle cx="12" cy="12" r="3" /><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.68 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.68a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z" /></svg>;
}
