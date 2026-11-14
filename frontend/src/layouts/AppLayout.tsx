import { defaultWebsiteSettings } from '../services/websiteSettings';
import type { ReactNode } from 'react';
import { Link, useLocation } from 'react-router-dom';
import { useTheme } from '../theme/ThemeContext';
import AvatarDropdown from '../components/ui/AvatarDropdown';

interface AppLayoutProps {
  children: ReactNode;
}

export default function AppLayout({ children }: AppLayoutProps) {
  const { theme, toggleTheme } = useTheme();
  const location = useLocation();
  const isAccountSubpage = location.pathname !== '/dashboard' && location.pathname.startsWith('/dashboard/');

  return (
    <div className="ss-app-shell">
      {/* Sticky top workspace header */}
      <header className="ss-topbar">
        <div className="ss-topbar__left">
          <Link to="/dashboard" className="ss-brand">
            <span className="ss-brand__mark" aria-hidden="true">
              S
            </span>
            <span>{defaultWebsiteSettings.name}</span>
          </Link>

          <span className="ss-breadcrumb-sep" aria-hidden="true">
            /
          </span>

          <Link
            to="/dashboard"
            style={{
              fontSize: 'var(--text-xs)',
              fontWeight: isAccountSubpage ? 'var(--font-medium)' : 'var(--font-semibold)',
              color: isAccountSubpage ? 'var(--text-secondary)' : 'var(--text-primary)',
              padding: '4px 8px',
              borderRadius: 'var(--radius-sm)',
              backgroundColor: isAccountSubpage ? 'transparent' : 'var(--bg-raised)',
            }}
          >
            Workspace
          </Link>

          {isAccountSubpage && (
            <>
              <span className="ss-breadcrumb-sep" aria-hidden="true">
                /
              </span>
              <span
                style={{
                  fontSize: 'var(--text-xs)',
                  fontWeight: 'var(--font-semibold)',
                  color: 'var(--text-primary)',
                }}
              >
                Account Settings
              </span>
            </>
          )}
        </div>

        {/* Right controls */}
        <div className="ss-topbar__right">
          <ThemeToggle theme={theme} onToggle={toggleTheme} />
          <AvatarDropdown />
        </div>
      </header>

      {/* Main workspace content */}
      <main
        style={{
          flex: 1,
          display: 'flex',
          flexDirection: 'column',
          minWidth: 0,
        }}
      >
        {children}
      </main>
    </div>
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
      {theme === 'dark' ? <SunIcon /> : <MoonIcon />}
    </button>
  );
}

function SunIcon() {
  return (
    <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <circle cx="12" cy="12" r="4" />
      <path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41" />
    </svg>
  );
}

function MoonIcon() {
  return (
    <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z" />
    </svg>
  );
}
