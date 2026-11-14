import { Outlet, useLocation, useNavigate, useOutletContext, useParams } from 'react-router-dom';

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
  const context = useOutletContext();
  const basePath = `/dashboard/projects/${id}/notifications`;

  return (
    <div className="ss-module-shell">
      <div className="ss-module-header">
        <div className="ss-module-header__top">
          <div className="ss-module-header__title-group">
            <span className="ss-module-header__badge" aria-hidden="true">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9" />
                <path d="M13.73 21a2 2 0 0 1-3.46 0" />
              </svg>
            </span>
            <div>
              <div className="ss-module-header__title">Notification Engine</div>
              <div className="ss-module-header__desc">Direct & broadcast dispatch, delivery channels, templates, schedules, and inbox</div>
            </div>
          </div>
        </div>

        <nav className="ss-module-tabs-scroll" aria-label="Notification Engine sections">
          <div className="ss-module-tabs">
            {NOTIFICATION_NAV.map((item) => {
              const fullPath = `${basePath}/${item.path}`;
              const isActive =
                location.pathname === fullPath ||
                location.pathname.startsWith(fullPath + '/');

              return (
                <button
                  key={item.path}
                  type="button"
                  onClick={() => navigate(fullPath)}
                  aria-current={isActive ? 'page' : undefined}
                  className={`ss-module-tab${isActive ? ' is-active' : ''}`}
                >
                  {item.label}
                </button>
              );
            })}
          </div>
        </nav>
      </div>

      <div style={{ flex: 1, minWidth: 0, overflowX: 'auto' }}>
        <Outlet context={context} />
      </div>
    </div>
  );
}
