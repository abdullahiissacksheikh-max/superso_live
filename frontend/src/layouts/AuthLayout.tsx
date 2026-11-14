import { defaultWebsiteSettings } from '../services/websiteSettings';
import { Outlet, useMatch } from 'react-router-dom';
import { useTheme } from '../theme/ThemeContext';

export default function AuthLayout() {
  const { theme, toggleTheme } = useTheme();
  const isLogin = useMatch('/login');

  if (isLogin) return <Outlet />;

  return (
    <div style={{
      minHeight: '100vh',
      backgroundColor: 'var(--bg-canvas)',
      display: 'flex',
      flexDirection: 'column',
    }}>
      {/* Minimal top bar */}
      <header style={{
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
        padding: '16px 24px',
        backgroundColor: 'var(--bg-surface)',
        borderBottom: '1px solid var(--border-subtle)',
      }}>
        {/* Wordmark */}
        <span style={{
          display: 'inline-flex',
          alignItems: 'center',
          gap: 10,
          fontSize: '0.9375rem',
          fontWeight: 'var(--font-semibold)',
          color: 'var(--text-primary)',
          letterSpacing: '-0.015em',
        }}>
          <span
            aria-hidden="true"
            style={{
              width: 26,
              height: 26,
              borderRadius: 7,
              backgroundColor: 'var(--accent-primary)',
              color: 'var(--text-on-accent)',
              display: 'inline-flex',
              alignItems: 'center',
              justifyContent: 'center',
              fontSize: '0.75rem',
              fontWeight: 700,
            }}
          >
            S
          </span>
          {defaultWebsiteSettings.name}
        </span>

        {/* Theme toggle */}
        <button
          onClick={toggleTheme}
          aria-label={`Switch to ${theme === 'dark' ? 'light' : 'dark'} mode`}
          style={{
            width: 34,
            height: 34,
            borderRadius: 'var(--radius-md)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            backgroundColor: 'var(--bg-raised)',
            border: '1px solid var(--border-subtle)',
            color: 'var(--text-secondary)',
            transition: 'all var(--transition-fast)',
            cursor: 'pointer',
          }}
        >
          {theme === 'dark' ? <SunIcon /> : <MoonIcon />}
        </button>
      </header>

      {/* Page content */}
      <main style={{ flex: 1, display: 'flex', alignItems: 'center', justifyContent: 'center', padding: '40px 16px' }}>
        <Outlet />
      </main>
    </div>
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
