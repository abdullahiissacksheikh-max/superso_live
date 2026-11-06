import { Outlet, useLocation, useNavigate, useParams } from 'react-router-dom';

const NOTIFICATION_NAV = [
  { label: 'Overview',    path: 'overview' },
  { label: 'Send',        path: 'send' },
  { label: 'Broadcast',   path: 'broadcast' },
  { label: 'Channels',    path: 'channels' },
  { label: 'Templates',   path: 'templates' },
  { label: 'Events',      path: 'events' },
  { label: 'Analytics',   path: 'analytics' },
  { label: 'Queue',       path: 'queue' },
  { label: 'Schedules',   path: 'schedules' },
  { label: 'Logs',        path: 'logs' },
  { label: 'Inbox',       path: 'inbox' },
  { label: 'Settings',    path: 'settings' },
  { label: 'Preferences', path: 'preferences' },
];

export default function NotificationLayout() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const location = useLocation();
  const basePath = `/dashboard/projects/${id}/notifications`;

  return (
    <div style={{ display: 'flex', minHeight: 'calc(100vh - 56px)' }}>
      {/* Notification sub-sidebar */}
      <aside style={{
        width: 180,
        flexShrink: 0,
        borderRight: '1px solid var(--border-default)',
        padding: '20px 8px',
        display: 'flex',
        flexDirection: 'column',
        gap: 2,
      }}>
        <div style={{
          padding: '0 12px 10px',
          fontSize: '0.65rem',
          fontWeight: 'var(--font-semibold)',
          letterSpacing: '0.06em',
          textTransform: 'uppercase',
          color: 'var(--text-tertiary)',
        }}>
          Notification Engine
        </div>

        {NOTIFICATION_NAV.map((item) => {
          const fullPath = `${basePath}/${item.path}`;
          const isActive =
            location.pathname === fullPath ||
            location.pathname.startsWith(fullPath + '/');

          return (
            <button
              key={item.path}
              onClick={() => navigate(fullPath)}
              style={{
                width: '100%',
                textAlign: 'left',
                padding: '7px 12px',
                borderRadius: 'var(--radius-md)',
                border: 'none',
                backgroundColor: isActive ? 'var(--bg-tertiary)' : 'transparent',
                color: isActive ? 'var(--text-primary)' : 'var(--text-secondary)',
                fontSize: 'var(--text-sm)',
                fontWeight: isActive ? 'var(--font-medium)' : 'var(--font-regular)',
                cursor: 'pointer',
                transition: 'background-color var(--transition-fast), color var(--transition-fast)',
              }}
              onMouseEnter={(e) => {
                if (!isActive) e.currentTarget.style.backgroundColor = 'var(--bg-overlay)';
              }}
              onMouseLeave={(e) => {
                if (!isActive) e.currentTarget.style.backgroundColor = 'transparent';
              }}
            >
              {item.label}
            </button>
          );
        })}
      </aside>

      {/* Notification content */}
      <div style={{ flex: 1, overflow: 'auto' }}>
        <Outlet />
      </div>
    </div>
  );
}
