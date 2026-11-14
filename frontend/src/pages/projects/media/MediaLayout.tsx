import { Outlet, useLocation, useNavigate, useOutletContext, useParams } from 'react-router-dom';

const MEDIA_NAV = [
  { label: 'Overview',       path: 'overview' },
  { label: 'Sessions',       path: 'sessions' },
  { label: 'Participants',   path: 'participants' },
  { label: 'Publishers',     path: 'publishers' },
  { label: 'Subscribers',    path: 'subscribers' },
  { label: 'Voice Rooms',    path: 'voice-rooms' },
  { label: 'Breakout Rooms', path: 'breakout-rooms' },
  { label: 'Waiting Queue',  path: 'waiting-queue' },
  { label: 'Tracks',         path: 'tracks' },
  { label: 'Devices',        path: 'devices' },
  { label: 'Analytics',      path: 'analytics' },
  { label: 'Usage',          path: 'usage' },
  { label: 'Audit Logs',     path: 'audit' },
  { label: 'Settings',       path: 'settings' },
];

export default function MediaLayout() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const location = useLocation();
  const context = useOutletContext();
  const basePath = `/dashboard/projects/${id}/media`;

  return (
    <div className="ss-module-shell">
      <div className="ss-module-header">
        <div className="ss-module-header__top">
          <div className="ss-module-header__title-group">
            <span className="ss-module-header__badge" aria-hidden="true">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <polygon points="23 7 16 12 23 17 23 7" />
                <rect x="1" y="5" width="15" height="14" rx="2" ry="2" />
              </svg>
            </span>
            <div>
              <div className="ss-module-header__title">Media Engine</div>
              <div className="ss-module-header__desc">WebRTC sessions, voice & breakout rooms, tracks, and participant moderation</div>
            </div>
          </div>
        </div>

        <nav className="ss-module-tabs-scroll" aria-label="Media Engine sections">
          <div className="ss-module-tabs">
            {MEDIA_NAV.map((item) => {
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
