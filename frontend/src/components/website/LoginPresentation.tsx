import { useState, type CSSProperties, type ReactNode } from 'react';
import Button from '../ui/Button';
import Input from '../ui/Input';
import { defaultWebsiteSettings, type WebsiteSettings } from '../../services/websiteSettings';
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
  const icon = asset(config.icon);
  const background = asset(config.background_image);
  const ownerImage = config.owner_public ? asset(config.owner_avatar) : undefined;
  const email = config.owner_public && /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(config.owner_email) ? config.owner_email : '';
  const contact = config.owner_public ? safeUrl(config.contact_link) : undefined;
  const showOwner = config.owner_public && (config.owner_name || config.owner_intro || ownerImage || email || contact);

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
      <div className="website-login__frame">
        <div className="website-login__branding" data-placement={config.logo_placement}>
          <svg className="website-login__monogram" viewBox="0 0 200 180" fill="none" aria-hidden="true">
            <path d="M12 94 94 12l58 58-82 82zm66 28 82-82 28 28-82 82zm7 40 68-68 35 35-48 48" stroke="currentColor" strokeWidth="6" />
          </svg>
          <div className="website-login__identity">
            <LoginImage key={brandImages.join('|')} className="website-login__logo" sources={brandImages} fallback={<BrandMark />} />
            <span>{config.name || defaultWebsiteSettings.name}</span>
          </div>
          {(config.announcement || config.description) && (
            <div className="website-login__brand-copy">
              {config.announcement && <p className="website-login__announcement">{config.announcement}</p>}
              {config.description && <p className="website-login__tagline">{config.description}</p>}
            </div>
          )}
        </div>
        <div className="website-login__content">
          <div className="website-login__header">
            {icon && <LoginImage key={icon} sources={[icon]} className="website-login__form-icon" />}
            <Heading className="website-login__heading">{config.heading || defaultWebsiteSettings.heading}</Heading>
            {config.supporting_text && <p className="website-login__support">{config.supporting_text}</p>}
            {config.secondary_text && <p className="website-login__support">{config.secondary_text}</p>}
          </div>
          {children}
          {showOwner && (
            <div className="website-login__owner">
              {ownerImage && <LoginImage key={ownerImage} className="website-login__owner-image" sources={[ownerImage]} />}
              <div>
                {config.owner_name && <p><strong>{config.owner_name}</strong></p>}
                {config.owner_intro && <p>{config.owner_intro}</p>}
                {email && (preview ? <span>{email}</span> : <a href={`mailto:${encodeURIComponent(email).replace('%40', '@')}`}>{email}</a>)}
                {contact && (preview ? <span>Contact</span> : <a href={contact}>Contact</a>)}
              </div>
            </div>
          )}
          {config.footer && <p className="website-login__footer">{config.footer}</p>}
        </div>
      </div>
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
