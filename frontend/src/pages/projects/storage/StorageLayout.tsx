import { Outlet, useLocation, useNavigate, useOutletContext, useParams } from 'react-router-dom';

const STORAGE_NAV = [
  { label: 'Overview',    path: 'overview' },
  { label: 'Buckets',     path: 'buckets' },
  { label: 'Files',       path: 'files' },
  { label: 'Uploads',     path: 'uploads' },
  { label: 'Usage',       path: 'usage' },
  { label: 'Analytics',   path: 'analytics' },
  { label: 'Providers',   path: 'providers' },
  { label: 'Activity',    path: 'activity' },
  { label: 'Logs',        path: 'logs' },
  { label: 'Settings',    path: 'settings' },
];

export default function StorageLayout() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const location = useLocation();
  const context = useOutletContext();
  const basePath = `/dashboard/projects/${id}/storage`;

  return (
    <div className="ss-module-shell">
      <div className="ss-module-header">
        <div className="ss-module-header__top">
          <div className="ss-module-header__title-group">
            <span className="ss-module-header__badge" aria-hidden="true">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z" />
              </svg>
            </span>
            <div>
              <div className="ss-module-header__title">Storage Engine</div>
              <div className="ss-module-header__desc">Object buckets, file browser, upload sessions, providers, and storage quotas</div>
            </div>
          </div>
        </div>

        <nav className="ss-module-tabs-scroll" aria-label="Storage Engine sections">
          <div className="ss-module-tabs">
            {STORAGE_NAV.map((item) => {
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
