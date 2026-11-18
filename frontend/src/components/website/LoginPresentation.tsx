import { useState, type CSSProperties, type ReactNode } from 'react';
import Button from '../ui/Button';
import BrandIdentity from './BrandIdentity';
import { useEffect, useRef } from 'react';
import Input from '../ui/Input';
import { defaultWebsiteSettings, type WebsiteSettings } from '../../services/websiteSettings';
import { presentationDefaults } from '../../services/websitePresentation';
import { PublicHeader, PublicSections, SignInLink, hasContact } from './PublicContent';
import './login-presentation.css';

type Assets = Record<string, string>;

interface PreviewProps {
  settings: WebsiteSettings;
  assets: Assets;
}

const fonts: Record<string, string> = {
  sans: 'var(--font-sans)',
  serif: 'Georgia, Cambria, "Times New Roman", serif',
  mono: 'var(--font-mono)',
};

// Old publications can contain this copy in any of the editable text slots.
const retiredLoginSentence = /Developer access is managed by your platform administrator\./gi;
function loginCopy(text: string) {
  if (typeof text !== 'string') return '';
  const withoutRetiredSentence = text.replace(retiredLoginSentence, '');
  return (withoutRetiredSentence === text ? text : withoutRetiredSentence.trim())
    .replace(/\bSuperso\s+Core\b/gi, defaultWebsiteSettings.name);
}

const editableLoginCopy = [
  'name', 'description', 'heading', 'supporting_text', 'secondary_text', 'announcement',
  'footer', 'owner_name', 'owner_intro',
] as const;

function safeUrl(value: string | undefined, asset = false) {
  if (!value) return undefined;
  try {
    const url = new URL(value, window.location.origin);
    if (url.username || url.password) return undefined;
    if (url.protocol === 'https:' && (!asset || url.hostname === 'res.cloudinary.com')) return url.href;
  } catch {
    // Unavailable branding leaves the default presentation in place.
  }
}

function accentText(accent: string) {
  const channels = [1, 3, 5].map(start => {
    const srgb = Number.parseInt(accent.slice(start, start + 2), 16) / 255;
    return srgb <= .04045 ? srgb / 12.92 : ((srgb + .055) / 1.055) ** 2.4;
  });
  const luminance = .2126 * channels[0] + .7152 * channels[1] + .0722 * channels[2];
  return luminance > .179 ? '#000000' : '#ffffff';
}

function BrandMark() {
  return (
    <span className="website-login__brand-mark" aria-hidden="true">
      <svg width="21" height="21" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round">
        <path d="M12 5h5a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2h-5M4 12h10m-4-4 4 4-4 4" />
      </svg>
    </span>
  );
}

function LoginImage({ sources, className, fallback }: { sources: string[]; className: string; fallback?: ReactNode }) {
  const [unavailable, setUnavailable] = useState<string[]>([]);
  const source = sources.find(url => !unavailable.includes(url));
  return source ? (
    <img className={className} src={source} alt="" decoding="async" referrerPolicy="no-referrer"
      onError={() => setUnavailable(previous => [...previous, source])} />
  ) : fallback;
}

export default function LoginPresentation({
  settings, assets, children, preview = false,
}: PreviewProps & { children: ReactNode; preview?: boolean }) {
  const config = { ...defaultWebsiteSettings, ...settings };
  for (const key of editableLoginCopy) config[key] = loginCopy(config[key]);
  if (/^superso$/i.test(config.name.trim())) config.name = defaultWebsiteSettings.name;
  const Heading = preview ? 'h2' : 'h1';
  const Surface = preview ? 'section' : 'main';
  const accent = /^#[\da-f]{6}$/i.test(config.accent) ? config.accent : defaultWebsiteSettings.accent;
  const style = {
    '--login-accent': accent,
    '--login-accent-ink': accentText(accent),
    '--login-radius': `${config.radius}px`,
    '--login-logo-size': `${config.logo_size}px`,
    '--header-logo-width': `${config.logo_dimensions?.header_width ?? 30}px`,
    '--header-logo-height': `${config.logo_dimensions?.header_height ?? 30}px`,
    '--presentation-logo-width': `${config.logo_dimensions?.login_width ?? config.logo_size}px`,
    '--presentation-logo-height': `${config.logo_dimensions?.login_height ?? config.logo_size}px`,
    '--login-heading-font': fonts[config.heading_font] ?? fonts.sans,
    '--login-body-font': fonts[config.body_font] ?? fonts.sans,
    '--login-form-font': fonts[config.form_font] ?? fonts.sans,
    '--login-heading-weight': config.heading_weight,
    '--login-body-weight': config.body_weight,
    '--login-form-weight': config.form_weight,
    '--login-heading-size': `${config.heading_size / 16}rem`,
    '--login-support-size': `${config.text_size / 16}rem`,
    '--login-letter-spacing': `${config.letter_spacing}px`,
  } as CSSProperties;
  const asset = (id: string) => safeUrl(Object.hasOwn(assets, id) ? assets[id] : undefined, true);
  const brandImages = [
    config.theme === 'light' ? asset(config.alternate_logo) : undefined,
    asset(config.logo),
    asset(config.alternate_logo),
    asset(config.icon),
  ].filter((url): url is string => !!url);
  const presentation = presentationDefaults(config.presentation);
  const hero = presentation.hero;
  const icon = asset(config.icon);
  const background = asset(config.background_image);
  const ownerImage = config.owner_public ? asset(config.owner_avatar) : undefined;
  const email = config.owner_public && /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(config.owner_email) ? config.owner_email : '';
  const contact = config.owner_public ? safeUrl(config.contact_link) : undefined;
  const showOwner = config.owner_public && (config.owner_name || config.owner_intro || ownerImage || email || contact);
  const initialHashHandled = useRef(false);
  useEffect(() => {
    if (preview || initialHashHandled.current || !window.location.hash) return;
    let id: string;
    try { id = decodeURIComponent(window.location.hash.slice(1)); } catch { return; }
    const target = document.getElementById(id);
    if (target) { initialHashHandled.current = true; target.scrollIntoView({ block: 'start' }); }
  }, [preview, settings]);
  const hasSecondaryHeroCta = Boolean(hero.secondary_cta && hasContact(presentation));
  const hasHeroCopy = Boolean(
    hero.headline || hero.eyebrow || hero.description || hero.value_proposition ||
    hero.highlights?.length || hero.trust_statement || hero.primary_cta ||
    hasSecondaryHeroCta || config.announcement || config.description,
  );

  return (
    <Surface
      className={preview ? 'website-login website-login--preview' : 'website-login'}
      style={style}
      data-theme={config.theme}
      data-layout={config.layout}
      data-background={config.background}
      data-surface={config.surface}
      data-input={config.input_style}
      data-border={config.border_style}
      data-animation={config.animation}
      data-logo-animation={config.logo_animation}
      data-decorative-animation={config.decorative_animation}
    >
      {background && (
        <div className="website-login__backdrop" aria-hidden="true">
          <LoginImage key={background} sources={[background]} className="website-login__background-image" />
        </div>
      )}
      <PublicHeader presentation={presentation} preview={preview} asset={asset} name={config.name} logo={brandImages[0]} />
      <div className="website-login__frame">
        <div id={preview ? 'website-preview-platform' : 'platform'} className="website-login__branding" data-placement={config.logo_placement}>
          <svg className="website-login__monogram" viewBox="0 0 200 180" fill="none" aria-hidden="true">
            <path d="M12 94 94 12l58 58-82 82zm66 28 82-82 28 28-82 82zm7 40 68-68 35 35-48 48" stroke="currentColor" strokeWidth="5" />
          </svg>
          <div className="website-login__identity-bar">
            <div className="website-login__identity">
              <BrandIdentity name={config.name} sources={brandImages} imageClass="website-login__logo" fallback={<BrandMark />} />
            </div>
            {config.announcement && <p className="website-login__announcement">{config.announcement}</p>}
          </div>
          {hasHeroCopy && (
            <div className="website-login__brand-copy">
              {hero.eyebrow && <p className="website-login__eyebrow">{hero.eyebrow}</p>}
              {hero.headline && <h2 className="website-login__hero-headline">{hero.headline}</h2>}
              {hero.description && <p className="website-login__hero-description">{hero.description}</p>}
              {hero.value_proposition && <p className="website-login__value-prop">{hero.value_proposition}</p>}
              {!!hero.highlights?.length && (
                <ul className="website-login__highlights">
                  {hero.highlights.map((v, i) => <li key={i}>{v}</li>)}
                </ul>
              )}
              {hero.trust_statement && <p className="website-login__trust-note">{hero.trust_statement}</p>}
              {(hero.primary_cta || hasSecondaryHeroCta) && (
                <div className="website-login__hero-actions">
                  {hero.primary_cta && <SignInLink preview={preview} label={hero.primary_cta} />}
                  {hasSecondaryHeroCta && (
                    <a className="website-login__secondary-cta" href={preview ? '#website-preview-contact' : '#contact'}>{hero.secondary_cta}</a>
                  )}
                </div>
              )}
              {config.description && <p className="website-login__tagline">{config.description}</p>}
            </div>
          )}
        </div>
        <div id={preview ? 'website-preview-login' : 'developer-login'} className="website-login__content" tabIndex={-1}>
          <div className="website-login__header">
            {icon && <LoginImage key={icon} sources={[icon]} className="website-login__form-icon" />}
            <Heading className="website-login__heading">{config.heading || defaultWebsiteSettings.heading}</Heading>
            {config.supporting_text && <p className="website-login__support">{config.supporting_text}</p>}
            {config.secondary_text && <p className="website-login__support website-login__support--secondary">{config.secondary_text}</p>}
          </div>
          {children}
          {showOwner && (
            <div className="website-login__owner">
              {ownerImage && <LoginImage key={ownerImage} className="website-login__owner-image" sources={[ownerImage]} />}
              <div className="website-login__owner-body">
                {config.owner_name && <p><strong>{config.owner_name}</strong></p>}
                {config.owner_intro && <p>{config.owner_intro}</p>}
                <div className="website-login__owner-links">
                  {email && (preview ? <span>{email}</span> : <a href={`mailto:${encodeURIComponent(email).replace('%40', '@')}`}>{email}</a>)}
                  {contact && (preview ? <span>Contact</span> : <a href={contact}>Contact</a>)}
                </div>
              </div>
            </div>
          )}
          {config.footer && <p className="website-login__footer">{config.footer}</p>}
        </div>
      </div>
      <PublicSections presentation={presentation} preview={preview} asset={asset} />
    </Surface>
  );
}

export function LoginPreview({ settings, assets }: PreviewProps) {
  return (
    <LoginPresentation settings={settings} assets={assets} preview>
      <div className="website-login__form" aria-label="Login form preview">
        <Input id="website-preview-email" label="Email" type="email" placeholder="jane@example.com" disabled />
        <Input id="website-preview-password" label="Password" type="password" placeholder="Your password" disabled />
        <Button type="button" fullWidth disabled>Sign in</Button>
      </div>
    </LoginPresentation>
  );
}
