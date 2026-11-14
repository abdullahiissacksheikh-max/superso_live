import { Outlet, useLocation, useNavigate, useOutletContext, useParams } from 'react-router-dom';

const RT_NAV = [
  { label: 'Overview',    path: 'overview' },
  { label: 'Connections', path: 'connections' },
  { label: 'Channels',    path: 'channels' },
  { label: 'Presence',    path: 'presence' },
  { label: 'Usage',       path: 'usage' },
  { label: 'Audit Logs',  path: 'audit' },
  { label: 'Settings',    path: 'settings' },
];

export default function RealtimeLayout() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const location = useLocation();
  const context = useOutletContext();
  const basePath = `/dashboard/projects/${id}/realtime`;

  return (
    <div className="ss-module-shell">
      <div className="ss-module-header">
        <div className="ss-module-header__top">
          <div className="ss-module-header__title-group">
            <span className="ss-module-header__badge" aria-hidden="true">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <polyline points="22 12 18 12 15 21 9 3 6 12 2 12" />
              </svg>
            </span>
            <div>
              <div className="ss-module-header__title">Realtime</div>
              <div className="ss-module-header__desc">WebSocket connections, pub/sub channels, live presence, and event streams</div>
            </div>
          </div>
        </div>

        <nav className="ss-module-tabs-scroll" aria-label="Realtime sections">
          <div className="ss-module-tabs">
            {RT_NAV.map((item) => {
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
