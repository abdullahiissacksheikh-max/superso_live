import { Outlet, useNavigate, useLocation, useOutletContext, useParams } from 'react-router-dom';

const navItems = [
  { label: 'Overview',   path: 'overview'   },
  { label: 'Providers',  path: 'providers'  },
  { label: 'Models',     path: 'models'     },
  { label: 'Usage',      path: 'usage'      },
  { label: 'Analytics',  path: 'analytics'  },
  { label: 'Logs',       path: 'logs'       },
  { label: 'Limits',     path: 'limits'     },
  { label: 'Settings',   path: 'settings'   },
];

export default function AILayout() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const location = useLocation();
  const context = useOutletContext();
  const base = `/dashboard/projects/${id}/ai`;

  return (
    <div className="ss-module-shell">
      <div className="ss-module-header">
        <div className="ss-module-header__top">
          <div className="ss-module-header__title-group">
            <span className="ss-module-header__badge" aria-hidden="true">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <path d="M12 2L2 7l10 5 10-5-10-5z" />
                <path d="M2 17l10 5 10-5" />
                <path d="M2 12l10 5 10-5" />
              </svg>
            </span>
            <div>
              <div className="ss-module-header__title">AI Gateway</div>
              <div className="ss-module-header__desc">Model routing, upstream providers, token budgets, rate limits, and invocation logs</div>
            </div>
          </div>
        </div>

        <nav className="ss-module-tabs-scroll" aria-label="AI Gateway sections">
          <div className="ss-module-tabs">
            {navItems.map((item) => {
              const fullPath = `${base}/${item.path}`;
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

      <main style={{ flex: 1, minWidth: 0, overflowX: 'auto' }}>
        <Outlet context={context} />
      </main>
    </div>
  );
}
