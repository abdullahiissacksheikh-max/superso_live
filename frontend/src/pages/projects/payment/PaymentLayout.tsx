import { Outlet, useLocation, useNavigate, useOutletContext, useParams } from 'react-router-dom';

const PAYMENT_NAV = [
  { label: 'Overview',     path: 'overview' },
  { label: 'Gateways',     path: 'gateways' },
  { label: 'Transactions', path: 'transactions' },
  { label: 'Logs',         path: 'logs' },
  { label: 'Analytics',    path: 'analytics' },
];

export default function PaymentLayout() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const location = useLocation();
  const context = useOutletContext();
  const basePath = `/dashboard/projects/${id}/payment`;

  return (
    <div className="ss-module-shell">
      <div className="ss-module-header">
        <div className="ss-module-header__top">
          <div className="ss-module-header__title-group">
            <span className="ss-module-header__badge" aria-hidden="true">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <rect x="1" y="4" width="22" height="16" rx="2" ry="2" />
                <line x1="1" y1="10" x2="23" y2="10" />
              </svg>
            </span>
            <div>
              <div className="ss-module-header__title">Payment Gateways</div>
              <div className="ss-module-header__desc">Payment providers, transaction ledger, webhook delivery logs, and revenue metrics</div>
            </div>
          </div>
        </div>

        <nav className="ss-module-tabs-scroll" aria-label="Payment Gateways sections">
          <div className="ss-module-tabs">
            {PAYMENT_NAV.map((item) => {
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
