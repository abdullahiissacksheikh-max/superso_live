import { ownerProjects, ownerProjectAPI } from '../../ownerProjects';
import { storageEnabled } from '../../storageAvailability';
import { useState, useEffect, useRef, useCallback, type ReactNode } from 'react';
import { Outlet, useParams, useNavigate, useLocation } from 'react-router-dom';
import { useTheme } from '../../theme/ThemeContext';
import { projectService } from '../../services/project.service';
import type { Project } from '../../types/project.types';
import { COLOR_MAP, ENVIRONMENT_LABEL, STATUS_LABEL } from '../../types/project.types';
import AvatarDropdown from '../../components/ui/AvatarDropdown';

function detectMobileViewport(): boolean {
  if (typeof window === 'undefined') return false;
  if (typeof window.matchMedia === 'function') {
    const mql = window.matchMedia('(max-width: 900px)');
    if (typeof mql.matches === 'boolean') {
      return mql.matches || (typeof window.innerWidth === 'number' && window.innerWidth > 0 && window.innerWidth <= 900);
    }
  }
  return typeof window.innerWidth === 'number' && window.innerWidth > 0 && window.innerWidth <= 900;
}

export default function ProjectLayout() {
  const { id } = useParams<{ id: string }>();
  // A new resource visit mounts fresh state before any effect runs. Keys also
  // retire A's lifetime when visiting B, so returning to A cannot revive it.
  return <ProjectLayoutVisit key={id ?? ''} />;
}

function ProjectLayoutVisit() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const location = useLocation();
  const { theme, toggleTheme } = useTheme();

  const [project, setProject] = useState<Project | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [isMobileViewport, setIsMobileViewport] = useState<boolean>(detectMobileViewport);
  const [mobileNavOpen, setMobileNavOpen] = useState(false);

  const mobileTriggerRef = useRef<HTMLButtonElement>(null);
  const sidebarRef = useRef<HTMLElement>(null);
  const hadMobileOpenRef = useRef(false);

  const closeMobileNav = useCallback((restoreFocus = false) => {
    setMobileNavOpen(false);
    if (restoreFocus) {
      const trigger = mobileTriggerRef.current;
      if (trigger) {
        trigger.focus();
        if (typeof requestAnimationFrame === 'function') {
          requestAnimationFrame(() => trigger.focus());
        }
      }
    }
  }, []);

  useEffect(() => {
    let current = true;
    setProject(null);
    setError(null);
    if (!id) {
      setIsLoading(false);
      return () => { current = false; };
    }
    setIsLoading(true);
    projectService
      .getById(id)
      .then((value) => {
        if (!current) return;
        const uuid = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
        const matches = value?.id === id ||
          (typeof value?.id === 'string' && uuid.test(id) && value.id.toLowerCase() === id.toLowerCase());
        if (!matches) {
          setError('The project response did not match the requested project.');
          return;
        }
        setProject(value);
      })
      .catch((err) => { if (current) setError(err instanceof Error ? err.message : 'Failed to load project'); })
      .finally(() => { if (current) setIsLoading(false); });
    return () => { current = false; };
  }, [id]);

  useEffect(() => {
    setMobileNavOpen(false);
  }, [location.pathname]);

  useEffect(() => {
    if (typeof window === 'undefined') return;
    const syncViewport = () => {
      const mobile = detectMobileViewport();
      setIsMobileViewport(mobile);
      if (!mobile) {
        setMobileNavOpen(false);
      }
    };
    syncViewport();

    const mql = typeof window.matchMedia === 'function' ? window.matchMedia('(max-width: 900px)') : null;
    if (mql?.addEventListener) {
      mql.addEventListener('change', syncViewport);
    }
    window.addEventListener('resize', syncViewport);
    return () => {
      if (mql?.removeEventListener) {
        mql.removeEventListener('change', syncViewport);
      }
      window.removeEventListener('resize', syncViewport);
    };
  }, []);

  useEffect(() => {
    const sidebarEl = sidebarRef.current;
    if (!sidebarEl) return;
    const shouldHide = isMobileViewport && !mobileNavOpen;
    if (shouldHide) {
      sidebarEl.setAttribute('inert', '');
    } else {
      sidebarEl.removeAttribute('inert');
    }
  }, [isMobileViewport, mobileNavOpen, project]);

  useEffect(() => {
    if (!isMobileViewport || !mobileNavOpen) {
      hadMobileOpenRef.current = false;
      return;
    }

    hadMobileOpenRef.current = true;
    const sidebarEl = sidebarRef.current;
    if (sidebarEl) {
      const activeBtn =
        sidebarEl.querySelector<HTMLButtonElement>('button[aria-current="page"]:not(:disabled)') ??
        sidebarEl.querySelector<HTMLButtonElement>('button:not(:disabled)');
      activeBtn?.focus();
    }

    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        closeMobileNav(true);
        return;
      }

      if (e.key === 'Tab' && sidebarRef.current) {
        const focusables = Array.from(
          sidebarRef.current.querySelectorAll<HTMLElement>(
            'button:not(:disabled), [href], input:not(:disabled), select:not(:disabled), textarea:not(:disabled), [tabindex]:not([tabindex="-1"])',
          ),
        );
        if (focusables.length === 0) return;
        const first = focusables[0];
        const last = focusables[focusables.length - 1];
        const active = document.activeElement as HTMLElement | null;

        if (e.shiftKey) {
          if (!active || active === first || !sidebarRef.current.contains(active)) {
            e.preventDefault();
            last.focus();
          }
        } else {
          if (!active || active === last || !sidebarRef.current.contains(active)) {
            e.preventDefault();
            first.focus();
          }
        }
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [isMobileViewport, mobileNavOpen, closeMobileNav]);

  if (isLoading) return <LoadingState />;
  if (error || !project) return <ErrorState message={error ?? 'Project not found'} onBack={() => navigate('/dashboard')} />;

  const colorHex = COLOR_MAP[project.color]?.hex ?? '#4546AF';
  const currentPath = location.pathname;
  const basePath = `/dashboard/projects/${id}`;

  const navItems = [
    ...(import.meta.env.VITE_FUNCTIONS_ENABLED === 'true' ? [{ label: 'Functions', path: `${basePath}/functions`, activePrefix: `${basePath}/functions`, enabled: true }] : []),
    { label: 'Overview',       path: `${basePath}/overview`,          activePrefix: `${basePath}/overview`,      enabled: true },
    { label: 'API Keys',       path: `${basePath}/api-keys`,          activePrefix: `${basePath}/api-keys`,     enabled: true },
    { label: 'Authentication', path: `${basePath}/auth/providers`,    activePrefix: `${basePath}/auth`,         enabled: true },
    { label: 'Database',       path: `${basePath}/database/overview`,  activePrefix: `${basePath}/database`,  enabled: true },
    { label: 'Realtime',       path: `${basePath}/realtime/overview`, activePrefix: `${basePath}/realtime`, enabled: true },
    { label: 'Media',          path: `${basePath}/media/overview`,    activePrefix: `${basePath}/media`,    enabled: true },
    ...(storageEnabled ? [{ label: 'Storage',        path: `${basePath}/storage/overview`,       activePrefix: `${basePath}/storage`,       enabled: true }] : []),
    { label: 'Notifications',   path: `${basePath}/notifications/overview`, activePrefix: `${basePath}/notifications`, enabled: true },
    { label: 'Payment Gateways', path: `${basePath}/payment/overview`,     activePrefix: `${basePath}/payment`,       enabled: true },
    { label: 'AI Gateway',     path: `${basePath}/ai/overview`,            activePrefix: `${basePath}/ai`,            enabled: true },
    { label: 'Analytics',      path: `${basePath}/analytics`,              activePrefix: `${basePath}/analytics`,     enabled: true },
    { label: 'Settings',       path: `${basePath}/settings`,          activePrefix: `${basePath}/settings`,     enabled: true },
  ].filter(item => !ownerProjects || item.label === 'Settings' || (ownerProjectAPI && item.label === 'API Keys'));

  const activeItem = navItems.find(
    (item) => item.enabled && item.activePrefix !== '' && currentPath.startsWith(item.activePrefix),
  );

  const workspaceItems = navItems.filter((item) =>
    ['Overview', 'API Keys', 'Analytics', 'Settings'].includes(item.label),
  );
  const serviceItems = navItems.filter(
    (item) => !['Overview', 'API Keys', 'Analytics', 'Settings'].includes(item.label),
  );

  const isDrawerOpen = Boolean(isMobileViewport && mobileNavOpen);
  const isSidebarHiddenOnMobile = Boolean(isMobileViewport && !mobileNavOpen);

  return (
    <div className="ss-app-shell">
      {/* ── Sticky Workspace Header ────────────────────────────────────── */}
      <header className="ss-topbar">
        <div className="ss-topbar__left">
          {/* Mobile drawer trigger (< 900px) */}
          <button
            ref={mobileTriggerRef}
            type="button"
            className="ss-mobile-nav-btn"
            aria-label="Toggle project navigation"
            aria-controls="ss-project-sidebar"
            aria-expanded={isDrawerOpen}
            onClick={() => {
              if (mobileNavOpen) {
                closeMobileNav(true);
              } else {
                setMobileNavOpen(true);
              }
            }}
          >
            <MenuIcon />
            <span>{activeItem?.label ?? 'Overview'}</span>
          </button>

          {/* Back to dashboard */}
          <button
            type="button"
            onClick={() => navigate('/dashboard')}
            title="Back to Projects"
            aria-label="Back to Projects"
            className="ss-icon-btn"
            style={{ width: 30, height: 30 }}
          >
            <ChevronLeftIcon />
          </button>

          <span className="ss-breadcrumb-sep ss-hide-mobile" aria-hidden="true">
            /
          </span>

          {/* Project mark + name */}
          <div style={{ display: 'flex', alignItems: 'center', gap: 9, minWidth: 0 }}>
            <div
              style={{
                width: 26,
                height: 26,
                borderRadius: 'var(--radius-sm)',
                flexShrink: 0,
                overflow: 'hidden',
                backgroundColor: colorHex,
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                boxShadow: 'inset 0 1px 0 rgba(255,255,255,0.2)',
              }}
            >
              {project.logo_url ? (
                <img src={project.logo_url} alt={project.name} style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
              ) : (
                <span style={{ fontSize: '0.72rem', fontWeight: 'var(--font-bold)', color: '#fff', userSelect: 'none' }}>
                  {project.name[0]?.toUpperCase()}
                </span>
              )}
            </div>

            <span
              style={{
                fontSize: 'var(--text-sm)',
                fontWeight: 'var(--font-semibold)',
                color: 'var(--text-primary)',
                letterSpacing: '-0.02em',
                overflow: 'hidden',
                textOverflow: 'ellipsis',
                whiteSpace: 'nowrap',
              }}
            >
              {project.name}
            </span>
          </div>

          {/* Environment & Status Badges */}
          <div className="ss-hide-mobile" style={{ display: 'flex', alignItems: 'center', gap: 6, flexShrink: 0 }}>
            <StatusBadge
              text={ENVIRONMENT_LABEL[project.environment]}
              variant={project.environment === 'production' ? 'info' : 'neutral'}
            />
            <StatusBadge
              text={STATUS_LABEL[project.status]}
              variant={
                project.status === 'active'
                  ? 'success'
                  : project.status === 'suspended'
                  ? 'warning'
                  : 'neutral'
              }
            />
          </div>

          {activeItem && (
            <>
              <span className="ss-breadcrumb-sep ss-hide-mobile" aria-hidden="true">
                /
              </span>
              <span
                className="ss-hide-mobile"
                style={{
                  fontSize: 'var(--text-xs)',
                  fontWeight: 'var(--font-medium)',
                  color: 'var(--text-secondary)',
                  whiteSpace: 'nowrap',
                }}
              >
                {activeItem.label}
              </span>
            </>
          )}
        </div>

        {/* Right: settings + theme toggle + avatar */}
        <div className="ss-topbar__right">
          <button
            type="button"
            onClick={() => navigate(`${basePath}/settings`)}
            title="Project Settings"
            aria-label="Project Settings"
            className="ss-icon-btn"
            style={{
              backgroundColor: currentPath === `${basePath}/settings` ? 'var(--accent-surface)' : undefined,
              color: currentPath === `${basePath}/settings` ? 'var(--accent-primary)' : undefined,
              borderColor: currentPath === `${basePath}/settings` ? 'var(--accent-border)' : undefined,
            }}
          >
            <SettingsIcon />
          </button>
          <ThemeToggle theme={theme} onToggle={toggleTheme} />
          <AvatarDropdown />
        </div>
      </header>

      {/* ── Workspace Body (Sidebar + Main) ────────────────────────────── */}
      <div className="ss-project-body">
        {/* Mobile Backdrop */}
        <div
          className="ss-sidebar-backdrop"
          data-open={isDrawerOpen}
          onClick={() => closeMobileNav(true)}
          aria-hidden="true"
        />

        {/* Left Project Sidebar */}
        <aside
          id="ss-project-sidebar"
          ref={sidebarRef}
          className="ss-project-sidebar"
          data-open={isDrawerOpen}
          aria-label="Project navigation"
          aria-hidden={isSidebarHiddenOnMobile ? 'true' : undefined}
        >
          <div>
            {/* Workspace Core Group */}
            <div className="ss-sidebar-section">
              <div className="ss-sidebar-heading">Project Workspace</div>
              {workspaceItems.map((item) => {
                const isActive =
                  item.enabled && item.activePrefix !== '' && currentPath.startsWith(item.activePrefix);
                return (
                  <SidebarButton
                    key={item.label}
                    itemName={item.label}
                    icon={NAV_ICONS[item.label]}
                    isActive={isActive}
                    isDisabled={!item.enabled}
                    tabIndex={isSidebarHiddenOnMobile ? -1 : undefined}
                    onClick={() => {
                      if (item.enabled && item.path) navigate(item.path);
                    }}
                  />
                );
              })}
            </div>

            {/* Infrastructure Services Group */}
            <div className="ss-sidebar-section">
              <div className="ss-sidebar-heading">Platform Services</div>
              {serviceItems.map((item) => {
                const isActive =
                  item.enabled && item.activePrefix !== '' && currentPath.startsWith(item.activePrefix);
                return (
                  <SidebarButton
                    key={item.label}
                    itemName={item.label}
                    icon={NAV_ICONS[item.label]}
                    isActive={isActive}
                    isDisabled={!item.enabled}
                    tabIndex={isSidebarHiddenOnMobile ? -1 : undefined}
                    onClick={() => {
                      if (item.enabled && item.path) navigate(item.path);
                    }}
                  />
                );
              })}
            </div>
          </div>

          {/* Project Slug & Region Footer */}
          <div
            style={{
              marginTop: 'var(--space-4)',
              padding: '10px 12px',
              borderRadius: 'var(--radius-lg)',
              backgroundColor: 'var(--bg-subtle)',
              border: '1px solid var(--border-subtle)',
              display: 'flex',
              flexDirection: 'column',
              gap: 4,
            }}
          >
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
              <span style={{ fontSize: '0.6875rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '0.05em' }}>
                Slug
              </span>
              <span className="ss-mono" style={{ fontSize: '0.6875rem', color: 'var(--text-secondary)', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                {project.slug}
              </span>
            </div>
          </div>
        </aside>

        {/* Main Content Area */}
        <main className="ss-project-main">
          <Outlet context={{ project, setProject }} />
        </main>
      </div>
    </div>
  );
}

// ── Helpers ───────────────────────────────────────────────────────────────────

function SidebarButton({
  itemName,
  icon,
  isActive,
  isDisabled,
  tabIndex,
  onClick,
}: {
  itemName: string;
  icon?: ReactNode;
  isActive: boolean;
  isDisabled: boolean;
  tabIndex?: number;
  onClick: () => void;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      disabled={isDisabled}
      tabIndex={tabIndex}
      aria-current={isActive ? 'page' : undefined}
      className={`ss-sidebar-item${isActive ? ' is-active' : ''}`}
      style={{
        width: '100%',
        textAlign: 'left',
        cursor: isDisabled ? 'default' : 'pointer',
        opacity: isDisabled ? 0.5 : 1,
      }}
    >
      <span className="ss-sidebar-item__icon" aria-hidden="true">
        {icon}
      </span>
      <span style={{ flex: 1, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
        {itemName}
      </span>
    </button>
  );
}

function StatusBadge({ text, variant }: { text: string; variant: 'success' | 'warning' | 'info' | 'neutral' }) {
  return (
    <span className={`ss-badge ss-badge--${variant}`} style={{ fontSize: '0.6875rem', padding: '1px 8px' }}>
      <span className="ss-badge__dot" />
      {text}
    </span>
  );
}

function ThemeToggle({ theme, onToggle }: { theme: string; onToggle: () => void }) {
  return (
    <button
      type="button"
      onClick={onToggle}
      aria-label={`Switch to ${theme === 'dark' ? 'light' : 'dark'} mode`}
      title={`Switch to ${theme === 'dark' ? 'light' : 'dark'} mode`}
      className="ss-icon-btn"
    >
      {theme === 'dark' ? (
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
          <circle cx="12" cy="12" r="4" />
          <path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41" />
        </svg>
      ) : (
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
          <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z" />
        </svg>
      )}
    </button>
  );
}

function LoadingState() {
  return (
    <div style={{ minHeight: '100vh', backgroundColor: 'var(--bg-canvas)', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
      <svg
        width="22"
        height="22"
        viewBox="0 0 24 24"
        fill="none"
        stroke="var(--accent-primary)"
        strokeWidth="2"
        strokeLinecap="round"
        style={{ animation: 'ss-spin 0.7s linear infinite' }}
      >
        <path d="M12 2v4M12 18v4M4.93 4.93l2.83 2.83M16.24 16.24l2.83 2.83M2 12h4M18 12h4M4.93 19.07l2.83-2.83M16.24 7.76l2.83-2.83" />
      </svg>
    </div>
  );
}

function ErrorState({ message, onBack }: { message: string; onBack: () => void }) {
  return (
    <div style={{ minHeight: '100vh', backgroundColor: 'var(--bg-canvas)', display: 'flex', alignItems: 'center', justifyContent: 'center', padding: 24 }}>
      <div className="ss-card" style={{ textAlign: 'center', padding: 32, maxWidth: 420 }}>
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--status-danger-fg)', marginBottom: 16 }}>{message}</p>
        <button
          type="button"
          onClick={onBack}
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
          ← Back to Dashboard
        </button>
      </div>
    </div>
  );
}

function MenuIcon() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
      <line x1="3" y1="6" x2="21" y2="6" />
      <line x1="3" y1="12" x2="21" y2="12" />
      <line x1="3" y1="18" x2="21" y2="18" />
    </svg>
  );
}

function ChevronLeftIcon() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <path d="M15 18l-6-6 6-6" />
    </svg>
  );
}

function SettingsIcon() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <circle cx="12" cy="12" r="3" />
      <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.68 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.68a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z" />
    </svg>
  );
}

const NAV_ICONS: Record<string, ReactNode> = {
  // Gated like the nav entry so a flag-off bundle carries no Functions label.
  ...(import.meta.env.VITE_FUNCTIONS_ENABLED === 'true' ? {
    Functions: (
      <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
        <polyline points="16 18 22 12 16 6" />
        <polyline points="8 6 2 12 8 18" />
      </svg>
    ),
  } : {}),
  Overview: (
    <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
      <rect x="3" y="3" width="7" height="7" rx="1.5" />
      <rect x="14" y="3" width="7" height="7" rx="1.5" />
      <rect x="14" y="14" width="7" height="7" rx="1.5" />
      <rect x="3" y="14" width="7" height="7" rx="1.5" />
    </svg>
  ),
  'API Keys': (
    <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
      <path d="M21 2l-2 2m-7.61 7.61a5.5 5.5 0 1 1-7.778 7.778 5.5 5.5 0 0 1 7.777-7.777zm0 0L15.5 7.5m0 0l3 3L22 7l-3-3m-3.5 3.5L19 4" />
    </svg>
  ),
  Authentication: (
    <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
      <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z" />
    </svg>
  ),
  Database: (
    <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
      <ellipse cx="12" cy="5" rx="9" ry="3" />
      <path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3" />
      <path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5" />
    </svg>
  ),
  Realtime: (
    <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
      <polyline points="22 12 18 12 15 21 9 3 6 12 2 12" />
    </svg>
  ),
  Media: (
    <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
      <polygon points="23 7 16 12 23 17 23 7" />
      <rect x="1" y="5" width="15" height="14" rx="2" ry="2" />
    </svg>
  ),
  Storage: (
    <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
      <path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z" />
    </svg>
  ),
  Notifications: (
    <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
      <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9" />
      <path d="M13.73 21a2 2 0 0 1-3.46 0" />
    </svg>
  ),
  'Payment Gateways': (
    <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
      <rect x="1" y="4" width="22" height="16" rx="2" ry="2" />
      <line x1="1" y1="10" x2="23" y2="10" />
    </svg>
  ),
  'AI Gateway': (
    <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
      <path d="M12 2L2 7l10 5 10-5-10-5z" />
      <path d="M2 17l10 5 10-5" />
      <path d="M2 12l10 5 10-5" />
    </svg>
  ),
  Analytics: (
    <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
      <line x1="18" y1="20" x2="18" y2="10" />
      <line x1="12" y1="20" x2="12" y2="4" />
      <line x1="6" y1="20" x2="6" y2="14" />
    </svg>
  ),
  Settings: (
    <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
      <circle cx="12" cy="12" r="3" />
      <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.68 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.68a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z" />
    </svg>
  ),
};
