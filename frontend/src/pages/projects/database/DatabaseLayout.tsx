import { Outlet, useLocation, useNavigate, useOutletContext, useParams } from 'react-router-dom';

const DB_NAV = [
  { label: 'Overview',      path: 'overview' },
  { label: 'Data Explorer', path: 'data' },
  { label: 'Query',         path: 'query' },
  { label: 'Indexes',       path: 'indexes' },
  { label: 'Rules',         path: 'rules' },
  { label: 'Usage',         path: 'usage' },
  { label: 'Audit Logs',    path: 'logs' },
  { label: 'Settings',      path: 'settings' },
];

export default function DatabaseLayout() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const location = useLocation();
  const context = useOutletContext();

  const basePath = `/dashboard/projects/${id}/database`;

  return (
    <div className="ss-module-shell">
      <div className="ss-module-header">
        <div className="ss-module-header__top">
          <div className="ss-module-header__title-group">
            <span className="ss-module-header__badge" aria-hidden="true">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <ellipse cx="12" cy="5" rx="9" ry="3" />
                <path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3" />
                <path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5" />
              </svg>
            </span>
            <div>
              <div className="ss-module-header__title">Database</div>
              <div className="ss-module-header__desc">Collections, structured queries, indexes, access rules, and audit trails</div>
            </div>
          </div>
        </div>

        <nav className="ss-module-tabs-scroll" aria-label="Database sections">
          <div className="ss-module-tabs">
            {DB_NAV.map((item) => {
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
