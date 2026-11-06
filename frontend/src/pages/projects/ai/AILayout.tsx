import { Outlet, useNavigate, useLocation, useParams } from 'react-router-dom';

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
  const base = `/dashboard/projects/${id}/ai`;

  return (
    <div style={{ display: 'flex', minHeight: 'calc(100vh - 56px)' }}>
      {/* Sub-sidebar */}
      <aside style={{
        width: 200, flexShrink: 0,
        borderRight: '1px solid var(--border-default)',
        backgroundColor: 'var(--bg-primary)',
        padding: '20px 8px',
        display: 'flex', flexDirection: 'column', gap: 2,
      }}>
        <p style={{
          fontSize: '0.65rem', fontWeight: 'var(--font-semibold)', letterSpacing: '0.06em',
          textTransform: 'uppercase', color: 'var(--text-tertiary)',
          padding: '0 12px', marginBottom: 8,
        }}>AI Gateway</p>
        {navItems.map((item) => {
          const isActive = location.pathname === `${base}/${item.path}`;
          return (
            <button
              key={item.path}
              onClick={() => navigate(`${base}/${item.path}`)}
              style={{
                width: '100%', textAlign: 'left', padding: '7px 12px',
                borderRadius: 'var(--radius-md)', border: 'none',
                backgroundColor: isActive ? 'var(--bg-tertiary)' : 'transparent',
                color: isActive ? 'var(--text-primary)' : 'var(--text-secondary)',
                fontSize: 'var(--text-sm)',
                fontWeight: isActive ? 'var(--font-medium)' : 'var(--font-regular)',
                cursor: 'pointer',
                transition: 'background-color var(--transition-fast), color var(--transition-fast)',
              }}
              onMouseEnter={(e) => { if (!isActive) e.currentTarget.style.backgroundColor = 'var(--bg-overlay)'; }}
              onMouseLeave={(e) => { if (!isActive) e.currentTarget.style.backgroundColor = 'transparent'; }}
            >
              {item.label}
            </button>
          );
        })}
      </aside>

      {/* Content */}
      <main style={{ flex: 1, overflowY: 'auto' }}>
        <Outlet />
      </main>
    </div>
  );
}
