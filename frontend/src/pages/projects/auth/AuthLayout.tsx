import { Outlet, useLocation, useNavigate, useOutletContext, useParams } from 'react-router-dom';

const AUTH_NAV = [
  { label: 'Users',        path: 'users' },
  { label: 'Providers',    path: 'providers' },
  { label: 'Integrations', path: 'integrations' },
  { label: 'Templates',    path: 'templates' },
  { label: 'Usage',        path: 'usage' },
  { label: 'Settings',     path: 'settings' },
];

export default function AuthLayout() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const location = useLocation();
  const context = useOutletContext();

  const basePath = `/dashboard/projects/${id}/auth`;

  return (
    <div className="ss-module-shell">
      <div className="ss-module-header">
        <div className="ss-module-header__top">
          <div className="ss-module-header__title-group">
            <span className="ss-module-header__badge" aria-hidden="true">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z" />
              </svg>
            </span>
            <div>
              <div className="ss-module-header__title">Authentication</div>
              <div className="ss-module-header__desc">Identity providers, end-user directory, templates, and token policies</div>
            </div>
          </div>
        </div>

        <nav className="ss-module-tabs-scroll" aria-label="Authentication sections">
          <div className="ss-module-tabs">
            {AUTH_NAV.map((item) => {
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
