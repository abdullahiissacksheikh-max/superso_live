import { storageEnabled } from '../../storageAvailability';
import { Link, useOutletContext } from 'react-router-dom';
import type { Project } from '../../types/project.types';
import { COLOR_MAP, ENVIRONMENT_LABEL, REGION_LABEL, STATUS_LABEL } from '../../types/project.types';

interface OutletContext {
  project: Project;
}

function formatDate(iso: string | null | undefined): string {
  if (!iso) return '—';
  return new Date(iso).toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
}

export default function ProjectOverview() {
  const { project } = useOutletContext<OutletContext>();
  const colorHex = COLOR_MAP[project.color]?.hex ?? '#4546AF';
  const basePath = `/dashboard/projects/${project.id}`;

  const envVariant = project.environment === 'production' ? 'info' : 'neutral';
  const statusVariant =
    project.status === 'active'
      ? 'success'
      : project.status === 'suspended'
      ? 'warning'
      : 'neutral';

  const serviceDestinations = [
    ...(import.meta.env.VITE_FUNCTIONS_ENABLED === 'true' ? [{ name: 'Functions', description: 'Manage server functions, source revisions, deployments, and executions.', href: `${basePath}/functions` }] : []),
    {
      name: 'API Keys',
      description: 'Manage scoped client and server API keys for authenticating requests.',
      href: `${basePath}/api-keys`,
    },
    {
      name: 'Authentication',
      description: 'Configure identity providers, user directory, email templates, and token lifetimes.',
      href: `${basePath}/auth/providers`,
    },
    {
      name: 'Database',
      description: 'Explore collections, run structured queries, manage indexes, and define security rules.',
      href: `${basePath}/database/overview`,
    },
    {
      name: 'Realtime',
      description: 'Monitor active WebSocket connections, pub/sub channels, and live presence state.',
      href: `${basePath}/realtime/overview`,
    },
    {
      name: 'Media',
      description: 'Inspect WebRTC sessions, voice & breakout rooms, media tracks, and participants.',
      href: `${basePath}/media/overview`,
    },
    ...(storageEnabled ? [{
      name: 'Storage',
      description: 'Browse object buckets, uploaded files, storage providers, and bandwidth usage.',
      href: `${basePath}/storage/overview`,
    }] : []),
    {
      name: 'Notifications',
      description: 'Dispatch direct or broadcast messages, configure channels, templates, and schedules.',
      href: `${basePath}/notifications/overview`,
    },
    {
      name: 'Payment Gateways',
      description: 'Configure payment providers, inspect transactions, and review webhook logs.',
      href: `${basePath}/payment/overview`,
    },
    {
      name: 'AI Gateway',
      description: 'Manage LLM providers, model routing, token usage limits, and request logs.',
      href: `${basePath}/ai/overview`,
    },
    {
      name: 'Analytics',
      description: 'Review recorded platform events, success/failure rates, and end-user activity.',
      href: `${basePath}/analytics`,
    },
    {
      name: 'Project Settings',
      description: 'Update project profile, environment, region, timezone, or lifecycle state.',
      href: `${basePath}/settings`,
    },
  ];

  return (
    <div className="ss-page">
      <div className="ss-overview-layout">
        {/* ── Zone 1: Project Identity & Metadata Card ───────────────── */}
        <section className="ss-card" style={{ overflow: 'hidden' }} aria-label="Project overview">
          <div style={{ height: 4, backgroundColor: colorHex }} />
          <div style={{ padding: 'clamp(18px, 2.5vw, 28px)', display: 'flex', flexDirection: 'column', gap: 24 }}>
            {/* Top Identity Row */}
            <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', gap: 16, flexWrap: 'wrap' }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 16, minWidth: 0 }}>
                <div
                  style={{
                    width: 60,
                    height: 60,
                    borderRadius: 'var(--radius-xl)',
                    flexShrink: 0,
                    overflow: 'hidden',
                    backgroundColor: colorHex,
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    boxShadow: 'inset 0 1px 0 rgba(255,255,255,0.24)',
                  }}
                >
                  {project.logo_url ? (
                    <img src={project.logo_url} alt={project.name} style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
                  ) : (
                    <span style={{ fontSize: 'var(--text-2xl)', fontWeight: 'var(--font-bold)', color: '#fff', userSelect: 'none' }}>
                      {project.name[0]?.toUpperCase()}
                    </span>
                  )}
                </div>

                <div style={{ minWidth: 0 }}>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
                    <h1
                      style={{
                        fontSize: 'clamp(1.25rem, 2vw, 1.5rem)',
                        fontWeight: 'var(--font-semibold)',
                        color: 'var(--text-primary)',
                        letterSpacing: '-0.025em',
                      }}
                    >
                      {project.name}
                    </h1>
                    <span className={`ss-badge ss-badge--${envVariant}`}>
                      {ENVIRONMENT_LABEL[project.environment]}
                    </span>
                    <span className={`ss-badge ss-badge--${statusVariant}`}>
                      <span className="ss-badge__dot" />
                      {STATUS_LABEL[project.status]}
                    </span>
                  </div>
                  <p
                    className="ss-mono"
                    style={{
                      fontSize: 'var(--text-xs)',
                      color: 'var(--text-muted)',
                      marginTop: 4,
                      overflowWrap: 'anywhere',
                    }}
                  >
                    {project.slug}
                  </p>
                </div>
              </div>

              {/* Quick header links to existing routes */}
              <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
                <Link
                  to={`${basePath}/api-keys`}
                  style={{
                    height: 34,
                    padding: '0 14px',
                    borderRadius: 'var(--radius-md)',
                    border: '1px solid var(--border-subtle)',
                    backgroundColor: 'var(--bg-surface)',
                    color: 'var(--text-primary)',
                    fontSize: 'var(--text-xs)',
                    fontWeight: 'var(--font-medium)',
                    display: 'inline-flex',
                    alignItems: 'center',
                    gap: 6,
                  }}
                >
                  API Keys
                </Link>
                <Link
                  to={`${basePath}/settings`}
                  style={{
                    height: 34,
                    padding: '0 14px',
                    borderRadius: 'var(--radius-md)',
                    border: '1px solid var(--border-subtle)',
                    backgroundColor: 'var(--bg-surface)',
                    color: 'var(--text-secondary)',
                    fontSize: 'var(--text-xs)',
                    fontWeight: 'var(--font-medium)',
                    display: 'inline-flex',
                    alignItems: 'center',
                    gap: 6,
                  }}
                >
                  Settings
                </Link>
              </div>
            </div>

            {/* Description */}
            {project.description && (
              <p
                style={{
                  fontSize: 'var(--text-sm)',
                  color: 'var(--text-secondary)',
                  lineHeight: 1.65,
                  maxWidth: '72ch',
                }}
              >
                {project.description}
              </p>
            )}

            {/* Semantic <dl> Project Metadata Grid */}
            <dl className="ss-dl-grid">
              <InfoField label="Environment" value={ENVIRONMENT_LABEL[project.environment]} />
              <InfoField label="Status" value={STATUS_LABEL[project.status]} />
              <InfoField label="Region" value={REGION_LABEL[project.region]} />
              <InfoField label="Timezone" value={project.timezone} mono />
              <InfoField label="Created" value={formatDate(project.created_at)} />
              <InfoField label="Last Activity" value={formatDate(project.last_activity_at)} />
            </dl>
          </div>
        </section>

        {/* ── Zone 2: Workspace Services & Destinations ─────────────── */}
        <section aria-label="Workspace services">
          <div style={{ marginBottom: 14 }}>
            <h2
              style={{
                fontSize: 'var(--text-base)',
                fontWeight: 'var(--font-semibold)',
                color: 'var(--text-primary)',
                letterSpacing: '-0.015em',
              }}
            >
              Workspace Services
            </h2>
            <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginTop: 2 }}>
              Direct access to all infrastructure modules and configuration surfaces for this project.
            </p>
          </div>

          <div className="ss-destinations-grid">
            {serviceDestinations.map((dest) => (
              <Link key={dest.name} to={dest.href} className="ss-destination-card">
                <div style={{ minWidth: 0 }}>
                  <div
                    style={{
                      fontSize: 'var(--text-sm)',
                      fontWeight: 'var(--font-semibold)',
                      color: 'var(--text-primary)',
                      letterSpacing: '-0.01em',
                    }}
                  >
                    {dest.name}
                  </div>
                  <p
                    style={{
                      fontSize: 'var(--text-xs)',
                      color: 'var(--text-secondary)',
                      lineHeight: 1.5,
                      marginTop: 4,
                    }}
                  >
                    {dest.description}
                  </p>
                </div>
                <span
                  aria-hidden="true"
                  style={{
                    color: 'var(--text-muted)',
                    fontSize: 'var(--text-sm)',
                    flexShrink: 0,
                    marginTop: 1,
                  }}
                >
                  →
                </span>
              </Link>
            ))}
          </div>
        </section>
      </div>
    </div>
  );
}

function InfoField({ label, value, mono }: { label: string; value: string; mono?: boolean }) {
  return (
    <div className="ss-dl-cell">
      <dt className="ss-dl-term">{label}</dt>
      <dd
        className="ss-dl-desc"
        style={{
          fontFamily: mono ? 'var(--font-mono)' : 'var(--font-sans)',
        }}
      >
        {value}
      </dd>
    </div>
  );
}
