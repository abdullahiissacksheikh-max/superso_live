import type { ReactNode } from 'react';
import Input from '../ui/Input';
import Button from '../ui/Button';
import { presentationDefaults, type PublicPresentation, type ContentItem, type PublicLink, type FeaturedProject } from '../../services/websitePresentation';

type ImageEditor = (label: string, id: string, onChange: (id: string) => void) => ReactNode;

function Field({ label, value, change, max = 320, area = false, type = 'text' }: {
  label: string; value: string; change: (v: string) => void; max?: number; area?: boolean; type?: string;
}) {
  return area ? (
    <label className="website-field">
      <span>{label}</span>
      <textarea rows={3} maxLength={max} value={value} onChange={e => change(e.target.value)} />
    </label>
  ) : (
    <Input
      label={label}
      value={value}
      maxLength={max}
      type={type}
      pattern={type === 'url' ? 'https://.+' : undefined}
      onChange={e => change(e.target.value)}
    />
  );
}

function Check({ label, checked, change }: { label: string; checked: boolean; change: (v: boolean) => void }) {
  return (
    <label className="website-toggle">
      <span><strong>{label}</strong></span>
      <input type="checkbox" checked={checked} onChange={e => change(e.target.checked)} />
    </label>
  );
}

function ListField({ label, values, maxItems, maxLength, change }: {
  label: string; values: string[]; maxItems: number; maxLength: number; change: (v: string[]) => void;
}) {
  // A separate input per item permits spaces and commas without delimiter ambiguity.
  return (
    <fieldset className="website-list">
      <legend>{label} (up to {maxItems})</legend>
      {values.map((v, i) => (
        <div className="website-list-line" key={i}>
          <Field
            label={`${label} ${i + 1}`}
            value={v}
            max={maxLength}
            change={next => change(values.map((old, n) => n === i ? next : old))}
          />
          <Button
            type="button"
            variant="ghost"
            aria-label={`Remove ${label} ${i + 1}`}
            onClick={() => change(values.filter((_, n) => n !== i))}
          >
            Remove
          </Button>
        </div>
      ))}
      <Button
        type="button"
        variant="ghost"
        disabled={values.length >= maxItems}
        onClick={() => change([...values, ''])}
      >
        Add {label}
      </Button>
    </fieldset>
  );
}

function Collection<T>({ label, values, max, create, change, children }: {
  label: string; values: T[]; max: number; create: () => T; change: (values: T[]) => void;
  children: (v: T, update: (v: T) => void, index: number) => ReactNode;
}) {
  return (
    <div className="website-collection">
      {!values.length && (
        <p className="website-settings-hint website-collection-empty">
          No {label.toLowerCase()} configured. Nothing will appear publicly until you add, show, and publish it.
        </p>
      )}
      {values.map((v, i) => (
        <fieldset className="website-list website-list--item" key={i}>
          <legend>{label} {i + 1}</legend>
          {children(v, next => change(values.map((old, n) => n === i ? next : old)), i)}
          <div className="website-list-footer">
            <Button
              type="button"
              variant="ghost"
              aria-label={`Remove ${label} ${i + 1}`}
              onClick={() => change(values.filter((_, n) => n !== i))}
            >
              Remove {label}
            </Button>
          </div>
        </fieldset>
      ))}
      <Button
        type="button"
        variant="ghost"
        disabled={values.length >= max}
        onClick={() => change([...values, create()])}
      >
        Add {label}
      </Button>
    </div>
  );
}

function Order({ label, value, change }: { label: string; value: number; change: (n: number) => void }) {
  return (
    <Input
      label={`${label} display order`}
      type="number"
      min={0}
      max={100}
      value={value}
      onChange={e => change(Number(e.target.value))}
      hint="Lower numbers appear first."
    />
  );
}

const icons = ['', 'code', 'server', 'database', 'cloud', 'shield', 'globe', 'layers'];
const kinds = ['website', 'github', 'linkedin', 'x', 'youtube', 'instagram', 'facebook', 'tiktok', 'email'];

function Links({ label, values, max, change, navigation = false }: {
  label: string; values: PublicLink[]; max: number; change: (v: PublicLink[]) => void; navigation?: boolean;
}) {
  return (
    <Collection
      label={label}
      values={values}
      max={max}
      create={() => ({ kind: 'website', label: '', url: '', order: values.length, visible: false })}
      change={change}
    >
      {(v, set, i) => (
        <div className="website-fields">
          <div className="website-fields website-fields-pair">
            <Field label={`${label} ${i + 1} label`} value={v.label} max={80} change={label => set({ ...v, label })} />
            <label className="website-field">
              <span>{label} {i + 1} destination type</span>
              <select value={v.kind || 'website'} onChange={e => set({ ...v, kind: e.target.value })}>
                {kinds.map(k => <option key={k}>{k}</option>)}
              </select>
            </label>
          </div>
          <Field label={`${label} ${i + 1} URL`} value={v.url} max={512} change={url => set({ ...v, url })} />
          <small className="website-settings-hint">
            Use HTTPS{v.kind === 'email' ? ' or mailto:name@example.com for email' : ''}
            {navigation ? ', or #platform, #founder, #expertise, #projects, #capabilities, #contact' : ''}. No profile is filled automatically.
          </small>
          <div className="website-fields website-fields-pair website-fields-pair--align-center">
            <Order label={`${label} ${i + 1}`} value={v.order} change={order => set({ ...v, order })} />
            <Check label={`Show ${label} ${i + 1}`} checked={v.visible} change={visible => set({ ...v, visible })} />
          </div>
        </div>
      )}
    </Collection>
  );
}

function Items({ label, values, change }: { label: string; values: ContentItem[]; change: (v: ContentItem[]) => void }) {
  return (
    <Collection
      label={label}
      values={values}
      max={8}
      change={change}
      create={() => ({ title: '', description: '', icon: '', order: values.length, visible: false })}
    >
      {(v, set, i) => (
        <div className="website-fields">
          <div className="website-fields website-fields-pair">
            <Field label={`${label} ${i + 1} title`} value={v.title} max={80} change={title => set({ ...v, title })} />
            <label className="website-field">
              <span>{label} {i + 1} icon</span>
              <select value={v.icon} onChange={e => set({ ...v, icon: e.target.value })}>
                {icons.map(k => <option key={k} value={k}>{k || 'None'}</option>)}
              </select>
            </label>
          </div>
          <Field label={`${label} ${i + 1} description`} value={v.description} area change={description => set({ ...v, description })} />
          <div className="website-fields website-fields-pair website-fields-pair--align-center">
            <Order label={`${label} ${i + 1}`} value={v.order} change={order => set({ ...v, order })} />
            <Check label={`Show ${label} ${i + 1}`} checked={v.visible} change={visible => set({ ...v, visible })} />
          </div>
        </div>
      )}
    </Collection>
  );
}

function Disclosure({ title, subtitle, children }: { title: string; subtitle: string; children: ReactNode }) {
  return (
    <details className="website-settings-section website-disclosure">
      <summary>{title}</summary>
      <div className="website-fields">
        <p className="website-disclosure-lead">{subtitle}</p>
        {children}
      </div>
    </details>
  );
}

export default function PresentationEditor({ value, onChange, image }: {
  value?: PublicPresentation; onChange: (v: PublicPresentation) => void; image: ImageEditor;
}) {
  const p = presentationDefaults(value);
  const set = <K extends keyof PublicPresentation,>(key: K, v: PublicPresentation[K]) => onChange({ ...p, [key]: v });
  const hero = <K extends keyof typeof p.hero,>(key: K, v: typeof p.hero[K]) => set('hero', { ...p.hero, [key]: v });
  const founder = <K extends keyof typeof p.founder,>(key: K, v: typeof p.founder[K]) => set('founder', { ...p.founder, [key]: v });
  const contact = <K extends keyof typeof p.contact,>(key: K, v: typeof p.contact[K]) => set('contact', { ...p.contact, [key]: v });
  const trust = <K extends keyof typeof p.trust,>(key: K, v: typeof p.trust[K]) => set('trust', { ...p.trust, [key]: v });
  const header = <K extends keyof typeof p.header,>(key: K, v: typeof p.header[K]) => set('header', { ...p.header, [key]: v });

  return (
    <div id="website-public-experience" className="website-presentation-group">
      <Disclosure
        title="Platform presentation"
        subtitle="Frame the above-the-fold product proposition alongside the developer login workspace."
      >
        <div className="website-fields website-fields-pair">
          <Field label="Hero eyebrow" value={p.hero.eyebrow} max={100} change={v => hero('eyebrow', v)} />
          <Field label="Primary headline" value={p.hero.headline} max={160} change={v => hero('headline', v)} />
        </div>
        <Field label="Platform supporting description" value={p.hero.description} max={500} area change={v => hero('description', v)} />
        <Field label="Short value proposition" value={p.hero.value_proposition} max={240} change={v => hero('value_proposition', v)} />
        <ListField label="Platform highlights" values={p.hero.highlights ?? []} maxItems={6} maxLength={120} change={v => hero('highlights', v)} />
        <Field label="Platform trust statement" value={p.hero.trust_statement} max={240} change={v => hero('trust_statement', v)} />
        <div className="website-fields website-fields-pair">
          <Field label="Primary public CTA label" value={p.hero.primary_cta} max={40} change={v => hero('primary_cta', v)} />
          <Field label="Secondary CTA label" value={p.hero.secondary_cta} max={40} change={v => hero('secondary_cta', v)} />
        </div>
        <p className="website-settings-hint">
          Primary CTA focuses the login form. Secondary CTA goes to configured public contact information. Blank presentation fields leave the existing branding and login copy intact.
        </p>
      </Disclosure>

      <Disclosure
        title="Founder profile"
        subtitle="Introduce the platform creator with verified biography, focus, and portrait photography."
      >
        <p className="website-settings-hint">
          Enter only factual information you intend to publish. The founder profile is separate from legacy owner/contact information.
        </p>
        <Check label="Show founder profile" checked={p.founder.visible} change={v => founder('visible', v)} />
        <div className="website-fields website-fields-pair">
          <Field label="Founder display name" value={p.founder.name} max={80} change={v => founder('name', v)} />
          <Field label="Professional title" value={p.founder.title} max={120} change={v => founder('title', v)} />
        </div>
        <Field label="Short professional biography" value={p.founder.bio} max={500} area change={v => founder('bio', v)} />
        <Field label="Extended biography" value={p.founder.extended_bio} max={2000} area change={v => founder('extended_bio', v)} />
        <div className="website-fields website-fields-pair">
          <Field label="Founder location" value={p.founder.location} max={120} change={v => founder('location', v)} />
          <Input
            label="Years of experience (optional)"
            type="number"
            min={0}
            max={80}
            value={p.founder.years_experience ?? ''}
            onChange={e => founder('years_experience', e.target.value === '' ? null : Number(e.target.value))}
          />
        </div>
        <div className="website-fields website-fields-pair">
          <Field label="Professional focus" value={p.founder.focus} max={320} change={v => founder('focus', v)} />
          <Field label="Availability or contact preference" value={p.founder.availability} max={160} change={v => founder('availability', v)} />
        </div>
        <Field label="Founder mission statement" value={p.founder.mission} max={500} area change={v => founder('mission', v)} />
        <ListField label="Founder expertise areas" values={p.founder.expertise ?? []} maxItems={8} maxLength={80} change={v => founder('expertise', v)} />
        {image('Founder profile photo', p.founder.image, v => founder('image', v))}
        <p className="website-settings-hint">
          Uploaded images have public CDN URLs before publication. Do not upload confidential images.
        </p>
      </Disclosure>

      <Disclosure
        title="Expertise"
        subtitle="Highlight core engineering disciplines and architectural specializations (up to 8)."
      >
        <Items label="Expertise" values={p.expertise} change={v => set('expertise', v)} />
      </Disclosure>

      <Disclosure
        title="Featured projects"
        subtitle="Showcase selected public systems, reference implementations, or portfolio work (up to 6)."
      >
        <Collection<FeaturedProject>
          label="Project"
          values={p.projects}
          max={6}
          change={v => set('projects', v)}
          create={() => ({ name: '', description: '', image: '', url: '', tags: [], category: '', order: p.projects.length, visible: false })}
        >
          {(v, update, i) => (
            <div className="website-fields">
              <div className="website-fields website-fields-pair">
                <Field label={`Project ${i + 1} name`} value={v.name} max={100} change={name => update({ ...v, name })} />
                <Field label={`Project ${i + 1} category`} value={v.category} max={80} change={category => update({ ...v, category })} />
              </div>
              <Field label={`Project ${i + 1} public URL`} value={v.url} max={512} type="url" change={url => update({ ...v, url })} />
              <Field label={`Project ${i + 1} description`} value={v.description} max={500} area change={description => update({ ...v, description })} />
              <ListField label={`Project ${i + 1} technology tags`} values={v.tags ?? []} maxItems={6} maxLength={40} change={tags => update({ ...v, tags })} />
              {image(`Project ${i + 1} image`, v.image, image => update({ ...v, image }))}
              <div className="website-fields website-fields-pair website-fields-pair--align-center">
                <Order label={`Project ${i + 1}`} value={v.order} change={order => update({ ...v, order })} />
                <Check label={`Show Project ${i + 1}`} checked={v.visible} change={visible => update({ ...v, visible })} />
              </div>
            </div>
          )}
        </Collection>
      </Disclosure>

      <Disclosure
        title="Social links"
        subtitle="Connect verified developer profiles, repositories, and communication channels (up to 12)."
      >
        <Links label="Social link" values={p.social_links} max={12} change={v => set('social_links', v)} />
      </Disclosure>

      <Disclosure
        title="Platform capabilities"
        subtitle="Describe owner-verified platform modules and infrastructure services (up to 8)."
      >
        <p className="website-settings-hint">
          Source modules exist for Authentication, Database, Realtime, Storage, Media, Notifications, Payment Gateways and AI Gateway. Implementation does not establish production availability. Only publish descriptions you have verified for your deployment.
        </p>
        <Items label="Capability" values={p.capabilities} change={v => set('capabilities', v)} />
      </Disclosure>

      <Disclosure
        title="Contact and trust"
        subtitle="Configure public inquiry channels, verified milestones, documentation, and SDK links."
      >
        <Check label="Show public contact" checked={p.contact.visible} change={v => contact('visible', v)} />
        <div className="website-fields website-fields-pair">
          <Field label="Public contact email" value={p.contact.email} max={254} type="email" change={v => contact('email', v)} />
          <Field label="Public business email" value={p.contact.business_email} max={254} type="email" change={v => contact('business_email', v)} />
        </div>
        <div className="website-fields website-fields-pair">
          <Field label="Public website" value={p.contact.website} max={512} type="url" change={v => contact('website', v)} />
          <Field label="Public support URL" value={p.contact.support_url} max={512} type="url" change={v => contact('support_url', v)} />
        </div>
        <div className="website-fields website-fields-pair">
          <Field label="Public contact region" value={p.contact.location} max={120} type="text" change={v => contact('location', v)} />
          <Field label="Contact CTA" value={p.contact.cta} max={120} type="text" change={v => contact('cta', v)} />
        </div>

        <Check label="Show trust content" checked={p.trust.visible} change={v => trust('visible', v)} />
        <Field label="Credibility statement" value={p.trust.statement} max={500} area change={v => trust('statement', v)} />
        <ListField label="Verified milestones" values={p.trust.milestones ?? []} maxItems={6} maxLength={160} change={v => trust('milestones', v)} />
        <div className="website-fields website-fields-pair">
          <Field label="Public documentation URL" value={p.trust.documentation_url} max={512} type="url" change={v => trust('documentation_url', v)} />
          <Field label="Trust support URL" value={p.trust.support_url} max={512} type="url" change={v => trust('support_url', v)} />
        </div>
        <Links label="SDK link" values={p.trust.sdk_links} max={4} change={v => trust('sdk_links', v)} />
        <p className="website-settings-hint">
          Contact details are never copied from an account. Publish only verified milestones; leave unsupported claims empty.
        </p>
      </Disclosure>

      <Disclosure
        title="Header and navigation"
        subtitle="Manage top masthead visibility, section anchor links, mobile menu disclosure, and the Sign In CTA label."
      >
        <Check label="Show public header identity and navigation" checked={p.header.visible} change={v => header('visible', v)} />
        <Field label="Header Sign In label" value={p.header.sign_in_label} max={40} change={v => header('sign_in_label', v)} />
        <div className="website-fields website-fields-pair">
          <Check label="Show header contact CTA" checked={p.header.contact_visible} change={v => header('contact_visible', v)} />
          <Check label="Collapse mobile navigation" checked={p.header.mobile_menu} change={v => header('mobile_menu', v)} />
        </div>
        <Links label="Navigation link" values={p.header.navigation} max={6} navigation change={v => header('navigation', v)} />
        <p className="website-settings-hint">
          Navigation adapts automatically on compact screens. Collapse mobile navigation switches to the menu slightly earlier. Sign In is always visible. This toggle hides only optional identity and navigation. Logo and platform name use Branding above.
        </p>
      </Disclosure>
    </div>
  );
}
