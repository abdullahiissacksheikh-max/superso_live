import { useState, useRef, useEffect, useId, type ReactNode } from 'react';
import BrandIdentity from './BrandIdentity';
import { orderedVisible, publicHref, type PublicPresentation, type PublicLink, type ContentItem } from '../../services/websitePresentation';

type Props = { presentation: PublicPresentation; preview: boolean; asset: (id: string) => string | undefined };

export function LinkIcon({ kind = '' }: { kind?: string }) {
  switch (kind) {
    case 'github':
      return (
        <svg aria-hidden="true" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
          <path d="M15 22v-4a4.8 4.8 0 0 0-1-3.5c3 0 6-2 6-5.5.08-1.25-.27-2.48-1-3.5.28-1.15.28-2.35 0-3.5 0 0-1 0-3 1.5-2.64-.5-5.36-.5-8 0C6 2 5 2 5 2c-.3 1.15-.3 2.35 0 3.5A5.4 5.4 0 0 0 4 9c0 3.5 3 5.5 6 5.5-.39.49-.68 1.05-.85 1.65-.17.6-.22 1.23-.15 1.85v4" />
          <path d="M9 18c-4.51 2-5-2-7-2" />
        </svg>
      );
    case 'linkedin':
      return (
        <svg aria-hidden="true" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
          <path d="M16 8a6 6 0 0 1 6 6v7h-4v-7a2 2 0 0 0-2-2 2 2 0 0 0-2 2v7h-4v-7a6 6 0 0 1 6-6z" />
          <rect width="4" height="12" x="2" y="9" />
          <circle cx="4" cy="4" r="2" />
        </svg>
      );
    case 'x':
      return (
        <svg aria-hidden="true" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
          <path d="M4 4l16 16M20 4L4 20" />
        </svg>
      );
    case 'youtube':
      return (
        <svg aria-hidden="true" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
          <rect width="20" height="14" x="2" y="5" rx="4" />
          <path d="m10 9 5 3-5 3V9z" />
        </svg>
      );
    case 'instagram':
      return (
        <svg aria-hidden="true" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
          <rect width="18" height="18" x="3" y="3" rx="5" />
          <circle cx="12" cy="12" r="4" />
          <circle cx="17.5" cy="6.5" r="1" />
        </svg>
      );
    case 'facebook':
      return (
        <svg aria-hidden="true" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
          <path d="M18 2h-3a5 5 0 0 0-5 5v3H7v4h3v8h4v-8h3l1-4h-4V7a1 1 0 0 1 1-1h3z" />
        </svg>
      );
    case 'tiktok':
      return (
        <svg aria-hidden="true" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
          <path d="M9 12a4 4 0 1 0 4 4V4a5 5 0 0 0 5 5" />
        </svg>
      );
    case 'email':
      return (
        <svg aria-hidden="true" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
          <rect width="20" height="16" x="2" y="4" rx="2" />
          <path d="m22 7-8.97 5.7a1.94 1.94 0 0 1-2.06 0L2 7" />
        </svg>
      );
    case 'website':
      return (
        <svg aria-hidden="true" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
          <circle cx="12" cy="12" r="10" />
          <path d="M2 12h20M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z" />
        </svg>
      );
    default:
      return (
        <svg aria-hidden="true" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round">
          <path d="M10 13a5 5 0 0 0 7 0l3-3a5 5 0 0 0-7-7l-3 3M14 11a5 5 0 0 0-7 0l-3 3a5 5 0 0 0 7 7l3-3" />
        </svg>
      );
  }
}

function PublicAnchor({ url, children, preview = false, email = false, navigation = false, className, onNavigate }: {
  url: string; children: ReactNode; preview?: boolean; email?: boolean; navigation?: boolean; className?: string; onNavigate?: () => void;
}) {
  const href = publicHref(url, email, navigation);
  if (!href) return null;
  const external = href.startsWith('https:');
  return (
    <a
      className={className}
      href={href}
      target={external ? '_blank' : undefined}
      rel={external ? 'noopener noreferrer' : undefined}
      referrerPolicy="no-referrer"
      onClick={event => {
        if (preview) { event.preventDefault(); return; }
        onNavigate?.();
        if (href.startsWith('#')) {
          // Native fragment navigation owns scrolling/history. Focus now,
          // without scrolling or a delayed callback that could steal later focus.
          const target = document.getElementById(href.slice(1));
          if (target) { if (!target.hasAttribute('tabindex')) target.tabIndex = -1; target.focus({ preventScroll: true }); }
        }
      }}
    >
      {children}
      {external && <span className="website-sr-only"> (opens in a new tab)</span>}
    </a>
  );
}

function Links({ values, preview, navigation = false, onNavigate }: { values: PublicLink[]; preview: boolean; navigation?: boolean; onNavigate?: () => void }) {
  const seen = new Set<string>();
  const links = orderedVisible(values).filter(v => {
    const href = publicHref(v.url, v.kind === 'email', navigation);
    if (!v.label.trim() || !href || (navigation && seen.has(href))) return false;
    seen.add(href); return true;
  });
  if (!links.length) return null;
  return (
    <ul className={navigation ? 'website-public-links website-public-links--nav' : 'website-public-links website-public-links--cards'}>
      {links.map((v, i) => (
        <li key={i}>
          <PublicAnchor
            url={v.url}
            email={v.kind === 'email'}
            preview={preview}
            navigation={navigation}
            onNavigate={onNavigate}
            className={navigation ? 'website-public-nav-link' : 'website-public-link-pill'}
          >
            {!navigation && <span className="website-public-link-icon"><LinkIcon kind={v.kind} /></span>}
            <span>{v.label}</span>
            {!navigation && (
              <span className="website-public-link-arrow" aria-hidden="true">
                {v.kind === 'email' ? '→' : '↗'}
              </span>
            )}
          </PublicAnchor>
        </li>
      ))}
    </ul>
  );
}

export function SignInLink({ preview, label }: { preview: boolean; label: string }) {
  return (
    <a
      className="website-public-signin"
      href={preview ? '#website-preview-login' : '#developer-login'}
      aria-label={label.trim() ? `${label} — Sign In` : 'Sign In'}
      onClick={event => {
        event.preventDefault();
        if (!preview) {
          const form = document.getElementById('developer-login');
          const email = form?.querySelector<HTMLInputElement>('input[type="email"]');
          const rect = email?.getBoundingClientRect();
          if (rect && (rect.top < 0 || rect.bottom > window.innerHeight)) {
            email?.scrollIntoView({ block: 'center' });
          }
          email?.focus({ preventScroll: true });
        }
      }}
    >
      {label.trim() || 'Sign In'}
    </a>
  );
}

export function PublicHeader({ presentation: p, preview, name, logo }: Props & { name: string; logo?: string }) {
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  const menuID = useId();
  const visible = orderedVisible(p.header.navigation).filter(v => v.label.trim() && publicHref(v.url, v.kind === 'email', true));
  const hasContactLink = visible.some(v => {
    if (v.url === '#contact') return true;
    try { const u = new URL(v.url, window.location.href); return u.origin === window.location.origin && u.pathname === window.location.pathname && u.hash === '#contact'; } catch { return false; }
  });
  const contactCTA = p.header.contact_visible && hasContact(p) && !hasContactLink;
  const hasMenu = visible.length > 0 || contactCTA;
  const close = (restoreFocus = false) => { setOpen(false); if (restoreFocus) trigger.current?.focus(); };
  useEffect(() => {
    if (!open) return;
    panel.current?.querySelector<HTMLAnchorElement>('a')?.focus();
    const escape = (event: KeyboardEvent) => { if (event.key === 'Escape') { event.preventDefault(); close(true); } };
    const resized = () => { if (trigger.current && window.getComputedStyle(trigger.current).display === 'none') close(); };
    const outside = (event: PointerEvent) => { if (!root.current?.contains(event.target as Node)) close(); };
    document.addEventListener('keydown', escape);
    document.addEventListener('pointerdown', outside);
    window.addEventListener('resize', resized);
    return () => { document.removeEventListener('keydown', escape); document.removeEventListener('pointerdown', outside); window.removeEventListener('resize', resized); };
  }, [open]);
  return (
    <header ref={root} data-menu-early={p.header.mobile_menu} className={p.header.visible ? 'website-public-header' : 'website-public-header website-public-header--minimal'}
      onBlur={event => { if (event.relatedTarget && !event.currentTarget.contains(event.relatedTarget as Node)) close(); }}>
      {p.header.visible && <div className="website-public-identity">
        <BrandIdentity name={name} sources={logo ? [logo] : []} imageClass="website-public-logo" />
      </div>}
      {p.header.visible && <>
        {!!visible.length && <nav className="website-public-desktop-nav" aria-label="Public navigation"><Links values={visible} preview={preview} navigation /></nav>}
        {contactCTA && <div className="website-public-desktop-contact"><PublicAnchor url="#contact" preview={preview} navigation className="website-public-nav-link website-public-nav-link--contact">Contact</PublicAnchor></div>}
        {hasMenu && <button ref={trigger} type="button" className="website-public-menu-trigger" aria-controls={menuID} aria-expanded={open} aria-label={open ? 'Close navigation' : 'Open navigation'} onClick={() => setOpen(value => !value)}>
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.7" aria-hidden="true"><path d={open ? 'm5 5 14 14M19 5 5 19' : 'M4 6h16M4 12h16M4 18h16'} /></svg><span>Menu</span>
        </button>}
      </>}
      <SignInLink preview={preview} label={p.header.sign_in_label} />
      {p.header.visible && hasMenu && <div ref={panel} id={menuID} className="website-public-menu" data-open={open} inert={!open} aria-hidden={!open}>
        <div><nav aria-label="Mobile public navigation"><Links values={visible} preview={preview} navigation onNavigate={() => close()} />
          {contactCTA && <PublicAnchor url="#contact" preview={preview} navigation onNavigate={() => close()} className="website-public-nav-link">Contact</PublicAnchor>}
        </nav></div>
      </div>}
    </header>
  );
}

export function hasContact(p: PublicPresentation) {
  return p.contact.visible && Boolean(p.contact.email || p.contact.business_email || p.contact.website || p.contact.support_url || p.contact.location || p.contact.cta);
}

function ItemIcon({ name }: { name: string }) {
  const paths: Record<string, string> = {
    code: 'm8 5-7 7 7 7m8-14 7 7-7 7',
    server: 'M3 3h18v7H3zm0 11h18v7H3z',
    database: 'M3 5c0-5 18-5 18 0s-18 5-18 0v14c0 5 18 5 18 0V5M3 12c0 5 18 5 18 0',
    cloud: 'M6 19a5 5 0 0 1-1-10 7 7 0 0 1 13-2 6 6 0 0 1 0 12Z',
    shield: 'm12 2 9 4v6c0 5-9 10-9 10S3 17 3 12V6Z',
    globe: 'M2 12h20M12 2c-8 4-8 16 0 20 8-4 8-16 0-20Z',
    layers: 'm12 2 10 5-10 5L2 7Zm-10 10 10 5 10-5M2 17l10 5 10-5',
  };
  return paths[name] ? (
    <span className="website-public-item-icon" aria-hidden="true">
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round">
        <path d={paths[name]} />
      </svg>
    </span>
  ) : null;
}

function Items({ values, title, eyebrow, id }: { values: ContentItem[]; title: string; eyebrow: string; id: string }) {
  const items = orderedVisible(values).filter(v => v.title.trim());
  if (!items.length) return null;
  return (
    <section id={id} className="website-public-section">
      <div className="website-public-section__head">
        <span className="website-public-eyebrow">{eyebrow}</span>
        <h2>{title}</h2>
      </div>
      <ul className="website-public-grid website-public-grid--specs">
        {items.map((v, i) => (
          <li key={i} className="website-public-spec-item">
            <div className="website-public-spec-item__top">
              <ItemIcon name={v.icon} />
              <h3>{v.title}</h3>
            </div>
            {v.description && <p>{v.description}</p>}
          </li>
        ))}
      </ul>
    </section>
  );
}

export function PublicSections({ presentation: p, preview, asset }: Props) {
  const f = p.founder, t = p.trust, c = p.contact;
  const projects = orderedVisible(p.projects).filter(v => v.name.trim());
  const id = (name: string) => preview ? `website-preview-${name}` : name;
  const showFounder = f.visible && Boolean(f.name || f.title || f.bio || f.extended_bio || f.image || f.location || f.focus || f.mission || f.availability || f.years_experience !== null || f.expertise?.length);
  const showTrust = t.visible && Boolean(t.statement || t.milestones?.length || t.documentation_url || t.support_url || orderedVisible(t.sdk_links).length);
  const hasSocial = orderedVisible(p.social_links).some(v => v.label && publicHref(v.url, v.kind === 'email'));
  const founderPhoto = asset(f.image);
  const hasFounderMeta = Boolean(f.location || f.years_experience !== null || f.availability);

  return (
    <div className="website-public-sections">
      <Items id={id('capabilities')} eyebrow="Architecture & Services" title="Platform capabilities" values={p.capabilities} />

      {showFounder && (
        <section id={id('founder')} className="website-public-section website-public-founder">
          <div className="website-public-section__head">
            <span className="website-public-eyebrow">Creator & Architect</span>
            <h2>{f.name || 'Platform founder'}</h2>
            {f.title && <p className="website-public-founder__title"><strong>{f.title}</strong></p>}
          </div>

          <div className={founderPhoto ? 'website-public-founder__grid website-public-founder__grid--with-photo' : 'website-public-founder__grid'}>
            {founderPhoto && (
              <div className="website-public-founder__portrait-wrap">
                <img
                  className="website-public-founder__portrait"
                  src={founderPhoto}
                  alt={f.name ? `${f.name}, platform founder` : 'Platform founder'}
                  width="144"
                  height="144"
                  loading="lazy"
                  decoding="async"
                  referrerPolicy="no-referrer"
                />
              </div>
            )}

            <div className="website-public-founder__main">
              {f.bio && <p className="website-public-founder__bio">{f.bio}</p>}

              {hasFounderMeta && (
                <div className="website-public-founder__meta">
                  {f.location && <p className="website-public-meta-pill">{f.location}</p>}
                  {f.years_experience !== null && <p className="website-public-meta-pill">{f.years_experience} years of experience</p>}
                  {f.availability && <p className="website-public-meta-pill">{f.availability}</p>}
                </div>
              )}

              {(f.focus || f.mission) && (
                <div className="website-public-founder__statements">
                  {f.focus && <p className="website-public-founder__focus">Focus: {f.focus}</p>}
                  {f.mission && <p className="website-public-founder__mission">{f.mission}</p>}
                </div>
              )}

              {f.extended_bio && (
                <details className="website-public-founder__disclosure">
                  <summary>More about the founder</summary>
                  <p>{f.extended_bio}</p>
                </details>
              )}

              {!!f.expertise?.length && (
                <ul className="website-public-tags" aria-label="Founder expertise">
                  {f.expertise.map((v, i) => <li key={i}>{v}</li>)}
                </ul>
              )}
            </div>
          </div>
        </section>
      )}

      <Items id={id('expertise')} eyebrow="Engineering Depth" title="Expertise" values={p.expertise} />

      {!!projects.length && (
        <section id={id('projects')} className="website-public-section">
          <div className="website-public-section__head">
            <span className="website-public-eyebrow">Selected Work</span>
            <h2>Selected projects</h2>
          </div>
          <ul className="website-public-grid website-public-grid--projects">
            {projects.map((v, i) => {
              const projectImage = asset(v.image);
              return (
                <li key={i} className="website-public-project-card">
                  {projectImage && (
                    <div className="website-public-project-media">
                      <img
                        className="website-public-project-image"
                        src={projectImage}
                        alt={v.name}
                        width="640"
                        height="360"
                        loading="lazy"
                        decoding="async"
                        referrerPolicy="no-referrer"
                      />
                    </div>
                  )}
                  <div className="website-public-project-body">
                    {v.category && <p className="website-public-project-category">{v.category}</p>}
                    <h3>{v.name}</h3>
                    {v.description && <p className="website-public-project-description">{v.description}</p>}
                    {!!v.tags?.length && <p className="website-public-project-tags">{v.tags.join(' · ')}</p>}
                    <div className="website-public-project-action">
                      <PublicAnchor url={v.url} preview={preview} className="website-public-project-link">
                        Visit {v.name}
                      </PublicAnchor>
                    </div>
                  </div>
                </li>
              );
            })}
          </ul>
        </section>
      )}

      {hasSocial && (
        <section className="website-public-section">
          <div className="website-public-section__head">
            <span className="website-public-eyebrow">Verified Profiles</span>
            <h2>Connect</h2>
          </div>
          <Links values={p.social_links} preview={preview} />
        </section>
      )}

      {showTrust && (
        <section className="website-public-section website-public-trust">
          <div className="website-public-section__head">
            <span className="website-public-eyebrow">Platform Verification</span>
            <h2>About the platform</h2>
          </div>
          <div className="website-public-trust__content">
            {t.statement && <p className="website-public-trust__statement">{t.statement}</p>}
            {!!t.milestones?.length && (
              <ul className="website-public-milestones">
                {t.milestones.map((v, i) => <li key={i}>{v}</li>)}
              </ul>
            )}
            {(t.documentation_url || t.support_url || orderedVisible(t.sdk_links).length > 0) && (
              <div className="website-public-trust__resources">
                <PublicAnchor url={t.documentation_url} preview={preview} className="website-public-resource-link">
                  Documentation
                </PublicAnchor>
                <PublicAnchor url={t.support_url} preview={preview} className="website-public-resource-link">
                  Support
                </PublicAnchor>
                <Links values={t.sdk_links} preview={preview} />
              </div>
            )}
          </div>
        </section>
      )}

      {hasContact(p) && (
        <section id={id('contact')} className="website-public-section website-public-contact">
          <div className="website-public-section__head">
            <span className="website-public-eyebrow">Direct Inquiries</span>
            <h2>{c.cta || 'Contact'}</h2>
          </div>
          <div className="website-public-contact__grid">
            {[c.email, c.business_email].filter(Boolean).map((v, i) => (
              <p key={i} className="website-public-contact__item">
                <PublicAnchor url={`mailto:${v}`} email preview={preview} className="website-public-contact__link">
                  <LinkIcon kind="email" />
                  <span>{v}</span>
                </PublicAnchor>
              </p>
            ))}
            {(c.website || c.support_url) && (
              <div className="website-public-contact__links">
                <PublicAnchor url={c.website} preview={preview} className="website-public-resource-link">
                  Website
                </PublicAnchor>
                {' '}
                <PublicAnchor url={c.support_url} preview={preview} className="website-public-resource-link">
                  Support
                </PublicAnchor>
              </div>
            )}
            {c.location && <p className="website-public-contact__location">{c.location}</p>}
          </div>
        </section>
      )}
    </div>
  );
}
