import { storageEnabled } from '../../storageAvailability';
import { useEffect, useRef, useState, type ReactNode } from 'react';
import Button from '../../components/ui/Button';
import Input from '../../components/ui/Input';
import Modal from '../../components/ui/Modal';
import { LoginPreview } from '../../components/website/LoginPresentation';
import { defaultWebsiteSettings, websiteImageAccept, websiteFaviconAccept, websiteSettingsService, type WebsiteSettings, type WebsiteWorkspace } from '../../services/websiteSettings';
import PresentationEditor from '../../components/website/PresentationEditor';
import './website-settings.css';

const fonts = [['sans', 'Sans serif'], ['serif', 'Serif'], ['mono', 'Monospace']] as const;
const weights = [[400, 'Regular · 400'], [500, 'Medium · 500'], [600, 'Semibold · 600'], [700, 'Bold · 700']] as const;

type Action = 'save' | 'publish' | 'discard' | 'restore';
type ImageField = 'logo' | 'alternate_logo' | 'icon' | 'background_image' | 'owner_avatar' | 'favicon';

const success: Record<Action, string> = {
  save: 'Draft saved. The public sign-in page is unchanged.',
  publish: 'Published. The sign-in page will load this version on its next visit or refresh.',
  discard: 'Unpublished changes discarded.',
  restore: 'Previous publication restored.',
};

function Section({ id, index, title, description, children }: {
  id: string; index: string; title: string; description: string; children: ReactNode;
}) {
  return <section className="website-settings-section" aria-labelledby={id}>
    <div className="website-settings-section-title"><span aria-hidden="true">{index}</span><div>
      <h2 id={id}>{title}</h2><p>{description}</p>
    </div></div>
    {children}
  </section>;
}

function SelectField<T extends string | number>({ label, value, options, onChange }: {
  label: string; value: T; options: readonly (readonly [T, string])[]; onChange: (value: T) => void;
}) {
  return <label className="website-field"><span>{label}</span>
    <select aria-label={label} value={value} onChange={event => {
      const option = options.find(([key]) => String(key) === event.target.value);
      if (option) onChange(option[0]);
    }}>
      {options.map(([key, text]) => <option key={key} value={key}>{text}</option>)}
    </select>
  </label>;
}

function Toggle({ label, value, onChange, description }: {
  label: string; value: boolean; onChange: (value: boolean) => void; description?: string;
}) {
  return <label className="website-toggle">
    <span><strong>{label}</strong>{description && <small>{description}</small>}</span>
    <input type="checkbox" aria-label={label} checked={value} onChange={event => onChange(event.target.checked)} />
  </label>;
}

function TextArea({ label, value, onChange, maxLength }: {
  label: string; value: string; onChange: (value: string) => void; maxLength: number;
}) {
  return <label className="website-field"><span>{label}</span>
    <textarea rows={2} value={value} maxLength={maxLength} onChange={event => onChange(event.target.value)} />
  </label>;
}

function Range({ label, value, min, max, unit, onChange }: {
  label: string; value: number; min: number; max: number; unit: string; onChange: (value: number) => void;
}) {
  return <label className="website-field website-range">
    <span>{label}<output>{value}{unit}</output></span>
    <input type="range" aria-label={label} min={min} max={max} value={value} onChange={event => onChange(Number(event.target.value))} />
  </label>;
}

function ImageAsset({ label, id, url, disabled, pending, onUpload, onRemove, accept = websiteImageAccept }: {
  label: string; id: string; url?: string; accept?: string; disabled: boolean; pending: boolean;
  onUpload: (file: File) => void; onRemove: () => void;
}) {
  const [brokenURL, setBrokenURL] = useState('');
  return <div className="website-asset">
    <div className="website-asset-thumb" aria-hidden="true">{url && brokenURL !== url
      ? <img src={url} alt="" onError={() => setBrokenURL(url)} />
      : <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" strokeWidth="1.5"><rect x="3" y="4" width="18" height="16" rx="3"/><circle cx="8.5" cy="9" r="1.5"/><path d="m4 17 5-5 3 3 3-4 5 6"/></svg>}
    </div>
    <div className="website-asset-info"><strong>{label}</strong>
      <small>{pending ? 'Uploading…' : id ? (url && brokenURL !== url ? 'Image selected' : 'Preview unavailable') : 'No image selected'}</small>
    </div>
    <div className="website-asset-actions">
      {storageEnabled && <label className="website-upload-button">
        {id ? 'Replace' : 'Upload'}
        <input type="file" aria-label={id ? `Replace ${label}` : `Upload ${label}`} accept={accept} disabled={disabled}
          onChange={event => {
            const file = event.currentTarget.files?.[0];
            event.currentTarget.value = '';
            if (file) onUpload(file);
          }} />
      </label>}
      {id && <button className="website-remove-button" type="button" aria-label={`Remove ${label}`} disabled={disabled} onClick={onRemove}>Remove</button>}
    </div>
  </div>;
}

function sameSettings(a: WebsiteSettings, b: WebsiteSettings | null) {
  return Boolean(b && JSON.stringify(a) === JSON.stringify(b));
}

export default function WebsiteSettingsPage() {
  const [workspace, setWorkspace] = useState<WebsiteWorkspace | null>(null);
  const [editor, setEditor] = useState<WebsiteSettings | null>(null);
  const [loadKey, retry] = useState(0);
  const [pending, setPending] = useState<string | null>(null);
  const [confirm, setConfirm] = useState<'discard' | 'restore' | null>(null);
  const [notice, setNotice] = useState('');
  const [error, setError] = useState('');
  const active = useRef(false);
  const form = useRef<HTMLFormElement>(null);

  function apply(result: WebsiteWorkspace) {
    setWorkspace(result);
    setEditor(result.draft);
  }

  useEffect(() => {
    let alive = true;
    websiteSettingsService.get().then(result => {
      if (alive) apply(result);
    }).catch(cause => {
      if (alive) setError(cause instanceof Error ? cause.message : 'Could not load website settings.');
    });
    return () => { alive = false; };
  }, [loadKey]);

  function update<K extends keyof WebsiteSettings>(key: K, value: WebsiteSettings[K]) {
    setEditor(current => current && { ...current, [key]: value });
    setNotice('');
    setError('');
  }

  async function upload(field: string, file: File, onSelected?: (id: string) => void) {
    if (!storageEnabled || active.current) return;
    active.current = true;
    setPending(field); setError(''); setNotice('');
    try {
      const asset = await websiteSettingsService.upload(file, field === 'favicon' ? 'favicon' : undefined);
      setWorkspace(current => current && { ...current, assets: { ...current.assets, [asset.id]: asset.url } });
      if (onSelected) onSelected(asset.id); else update(field as ImageField, asset.id);
      setNotice('Image uploaded. Save a draft or publish to keep this selection.');
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : 'Image upload failed.');
    } finally { active.current = false; setPending(null); }
  }

  async function run(action: Action) {
    if (!workspace || !editor || active.current) return;
    if ((action === 'save' || action === 'publish') && !form.current?.reportValidity()) return;
    active.current = true;
    setPending(action); setError(''); setNotice('');
    try {
      const revision = workspace.revision;
      const result = action === 'save' ? await websiteSettingsService.save(editor, revision)
        : action === 'publish' ? await websiteSettingsService.publish(editor, revision)
        : action === 'discard' ? await websiteSettingsService.discard(revision)
        : await websiteSettingsService.restore(revision);
      apply(result);
      if (action === 'publish' || action === 'restore') window.dispatchEvent(new Event('superso:website-published'));
      setConfirm(null);
      setNotice(success[action]);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : 'Could not update website settings.');
    } finally { active.current = false; setPending(null); }
  }

  useEffect(() => {
    const warn = (event: BeforeUnloadEvent) => { if (workspace && editor && !sameSettings(editor, workspace.draft)) { event.preventDefault(); event.returnValue = ''; } };
    window.addEventListener('beforeunload', warn);
    return () => window.removeEventListener('beforeunload', warn);
  }, [workspace, editor]);

  if (!workspace || !editor) return <div className="website-settings">
    <header className="website-settings-heading"><p>PLATFORM PRESENTATION</p><h1>Website Settings</h1></header>
    {error ? <><p className="website-settings-feedback is-error" role="alert">{error}</p><Button onClick={() => { setError(''); retry(key => key + 1); }}>Retry</Button></>
      : <p role="status">Loading website settings…</p>}
  </div>;

  const dimensions = editor.logo_dimensions ?? { header_width: 30, header_height: 30, login_width: editor.logo_size, login_height: editor.logo_size };
  const resizeLogo = (key: keyof typeof dimensions, value: number) => update('logo_dimensions', { ...dimensions, [key]: value });
  const unsaved = !sameSettings(editor, workspace.draft);
  const unpublished = !sameSettings(editor, workspace.published);
  const hasDraft = !sameSettings(workspace.draft, workspace.published ?? defaultWebsiteSettings);
  const canDiscard = unsaved || hasDraft;
  const status = unsaved ? 'Unsaved edits' : hasDraft ? 'Saved draft' : workspace.published ? 'Published' : 'Not published yet';
  const asset = (field: ImageField, label: string) => <ImageAsset label={label} id={editor[field] ?? ''} url={workspace.assets[editor[field] ?? '']} accept={field === 'favicon' ? websiteFaviconAccept : websiteImageAccept}
    pending={pending === field} disabled={pending !== null} onUpload={file => void upload(field, file)} onRemove={() => update(field, '')} />;
  return <div className="website-settings">
    <header className="website-settings-heading">
      <p>PLATFORM PRESENTATION</p><h1>Website Settings</h1>
      <div>Make the Developer Login your own. Preview your changes here before they go live.</div>
    </header>
    <div className="website-settings-toolbar" id="website-edit-controls">
      <div className="website-publication-state"><span className="website-state-dot" data-live={!unpublished} /><strong>{status}</strong><span>Developer Login · Rev {workspace.revision}</span></div>
      <div className="website-toolbar-actions">
        <Button type="button" variant="ghost" disabled={!canDiscard || pending !== null} onClick={() => setConfirm('discard')}>Discard changes</Button>
        <Button type="button" variant="ghost" aria-label="Save draft" isLoading={pending === 'save'} disabled={!unsaved || pending !== null} onClick={() => void run('save')}>Save draft</Button>
        <Button type="button" aria-label="Publish changes" isLoading={pending === 'publish'} disabled={!unpublished || pending !== null} onClick={() => void run('publish')}>Publish changes</Button>
      </div>
      <a className="website-preview-jump" href="#website-preview-title">Jump to live preview ↓</a>
    </div>
    <nav className="website-settings-subnav" aria-label="Website settings sections">
      <a href="#website-branding">01 Branding</a>
      <a href="#website-content">02 Welcome</a>
      <a href="#website-contact">03 Owner card</a>
      <a href="#website-public-experience">04 Public sections</a>
      <a href="#website-typography">05 Typography</a>
      <a href="#website-appearance">06 Appearance</a>
      <a href="#website-layout">07 Layout</a>
    </nav>
    {notice && <p className="website-settings-feedback" role="status">{notice}</p>}
    {error && !confirm && <p className="website-settings-feedback is-error" role="alert">{error}</p>}
    <div className="website-settings-columns">
      <form ref={form} className="website-settings-form" onSubmit={event => event.preventDefault()}>
        <fieldset disabled={pending !== null} className="website-settings-fieldset">
          <Section id="website-branding" index="01" title="Login branding" description="Give your sign-in page a recognizable identity.">
            <div className="website-fields">
              <Input label="Platform display name" value={editor.name} onChange={event => update('name', event.target.value)} required={!editor.logo || !workspace.assets[editor.logo]} maxLength={80} />
              <TextArea label="Brand description" value={editor.description} onChange={value => update('description', value)} maxLength={240} />
            </div>
            <p className="website-settings-hint">Leave the display name empty for logo-only branding when a Main logo is selected. Accessible and failed-image fallbacks remain Superso Live.</p>
            <div className="website-assets">{asset('logo', 'Main logo')}{asset('alternate_logo', 'Alternate logo')}{asset('icon', 'Brand mark')}{asset('background_image', 'Background image')}{asset('favicon', 'Website favicon')}</div>
            {storageEnabled ? <p className="website-settings-hint">Favicon: square PNG or WebP, 16–1024 px per side, up to 2 MiB; prepared as a 64 px PNG. ICO/SVG are not accepted. Removing and publishing restores the default browser icon. Use the alternate logo for light backgrounds. Upload PNG, JPEG or WebP, up to 2 MiB and 4 megapixels each. These assets are for public branding. Only upload images intended for public use.</p> : <p className="website-settings-hint">Image uploads are unavailable in this deployment.</p>}
            <div className="website-fields website-fields-pair">
              <Range label="Header logo width" value={dimensions.header_width} min={24} max={400} unit=" px" onChange={v => resizeLogo('header_width', v)} />
              <Range label="Header logo maximum height" value={dimensions.header_height} min={24} max={120} unit=" px" onChange={v => resizeLogo('header_height', v)} />
              <Range label="Login logo width" value={dimensions.login_width} min={24} max={600} unit=" px" onChange={v => resizeLogo('login_width', v)} />
              <Range label="Login logo maximum height" value={dimensions.login_height} min={24} max={200} unit=" px" onChange={v => resizeLogo('login_height', v)} />
              <SelectField label="Logo placement" value={editor.logo_placement} options={ [['start', 'Start'], ['center', 'Center']] } onChange={value => update('logo_placement', value)} />
            </div>
            <p className="website-settings-hint">For a horizontal wordmark, increase width and maximum height together. Dimensions include transparent padding in the source file; a tightly exported logo uses the available space best. Logos are never cropped or stretched. The brand mark and favicon keep their own sizes.</p>
          </Section>
          <Section id="website-content" index="02" title="Welcome content" description="Introduce the platform and give developers useful context before sign-in.">
            <div className="website-fields">
              <Input label="Welcome heading" value={editor.heading} onChange={event => update('heading', event.target.value)} required maxLength={120} />
              <TextArea label="Supporting description" value={editor.supporting_text} onChange={value => update('supporting_text', value)} maxLength={320} />
              <TextArea label="Secondary text" value={editor.secondary_text} onChange={value => update('secondary_text', value)} maxLength={320} />
              <Input label="Announcement" value={editor.announcement} onChange={event => update('announcement', event.target.value)} maxLength={160} />
              <Input label="Footer message" value={editor.footer} onChange={event => update('footer', event.target.value)} maxLength={240} />
            </div>
          </Section>
          <Section id="website-contact" index="03" title="Owner and contact" description="Provide a contact point for developers. Only the information you enter here can appear publicly.">
            <Toggle label="Show owner information publicly" description="The details below will appear after publishing when enabled." value={editor.owner_public} onChange={value => update('owner_public', value)} />
            <div className="website-fields">
              <div className="website-fields website-fields-pair">
                <Input label="Owner display name" value={editor.owner_name} onChange={event => update('owner_name', event.target.value)} maxLength={80} />
                <Input label="Contact email" type="email" value={editor.owner_email} onChange={event => update('owner_email', event.target.value)} maxLength={254} />
              </div>
              <TextArea label="Owner introduction" value={editor.owner_intro} onChange={value => update('owner_intro', value)} maxLength={280} />
              <Input label="Contact link" type="url" placeholder="https://example.com/contact" pattern="https://.+" title="Enter a complete HTTPS URL" value={editor.contact_link} onChange={event => update('contact_link', event.target.value)} maxLength={512} />
            </div>
            {storageEnabled ? <p className="website-settings-hint">Uploaded images have public CDN URLs even before publication. Use only an avatar intended for public display.</p> : <p className="website-settings-hint">Image uploads are unavailable in this deployment.</p>}
            <div className="website-assets">{asset('owner_avatar', 'Owner avatar')}</div>
          </Section>
          <PresentationEditor value={editor.presentation} onChange={value => update('presentation', value)}
            image={(label, id, onChange) => <ImageAsset label={label} id={id} url={workspace.assets[id]} pending={pending === `presentation:${label}`} disabled={pending !== null}
              onUpload={file => void upload(`presentation:${label}`, file, onChange)} onRemove={() => onChange('')} />} />
          <Section id="website-typography" index="04" title="Typography" description="Choose a font and weight for each part of the page. The preview updates as you edit.">
            <div className="website-fields website-fields-pair">
              <SelectField label="Heading font" value={editor.heading_font} options={fonts} onChange={value => update('heading_font', value)} />
              <SelectField label="Heading weight" value={editor.heading_weight} options={weights} onChange={value => update('heading_weight', value)} />
              <SelectField label="Body font" value={editor.body_font} options={fonts} onChange={value => update('body_font', value)} />
              <SelectField label="Body weight" value={editor.body_weight} options={weights} onChange={value => update('body_weight', value)} />
              <SelectField label="Login form font" value={editor.form_font} options={fonts} onChange={value => update('form_font', value)} />
              <SelectField label="Login form weight" value={editor.form_weight} options={weights} onChange={value => update('form_weight', value)} />
              <Range label="Heading size" value={editor.heading_size} min={24} max={64} unit=" px" onChange={value => update('heading_size', value)} />
              <Range label="Supporting text size" value={editor.text_size} min={12} max={24} unit=" px" onChange={value => update('text_size', value)} />
              <Range label="Heading letter spacing" value={editor.letter_spacing} min={-2} max={4} unit=" px" onChange={value => update('letter_spacing', value)} />
            </div>
          </Section>
          <Section id="website-appearance" index="05" title="Appearance and motion" description="Tune colors, surfaces and subtle visual effects. System reduced-motion preferences always take precedence.">
            <div className="website-fields website-fields-pair">
              <SelectField label="Appearance" value={editor.theme} options={ [['dark', 'Dark'], ['light', 'Light']] } onChange={value => update('theme', value)} />
              <label className="website-field"><span>Accent color</span><span className="website-color"><input type="color" value={editor.accent} onChange={event => update('accent', event.target.value)} />{editor.accent.toUpperCase()}</span></label>
              <SelectField label="Background treatment" value={editor.background} options={ [['solid', 'Solid'], ['gradient', 'Gradient']] } onChange={value => update('background', value)} />
              <SelectField label="Card surface" value={editor.surface} options={ [['solid', 'Solid'], ['glass', 'Glass']] } onChange={value => update('surface', value)} />
              <SelectField label="Input appearance" value={editor.input_style} options={ [['solid', 'Solid'], ['outline', 'Outline']] } onChange={value => update('input_style', value)} />
              <SelectField label="Card border" value={editor.border_style} options={ [['subtle', 'Subtle'], ['none', 'None']] } onChange={value => update('border_style', value)} />
              <Range label="Corner radius" value={editor.radius} min={0} max={32} unit=" px" onChange={value => update('radius', value)} />
              <SelectField label="Entrance animation" value={editor.animation} options={ [['none', 'None'], ['fade', 'Fade'], ['slide', 'Slide']] } onChange={value => update('animation', value)} />
            </div>
            <Toggle label="Animate logo" value={editor.logo_animation} onChange={value => update('logo_animation', value)} />
            <Toggle label="Animate decorative details" value={editor.decorative_animation} onChange={value => update('decorative_animation', value)} />
          </Section>
          <Section id="website-layout" index="06" title="Login layout" description="All layouts adapt to phones, tablets, and desktops.">
            <SelectField label="Login layout" value={editor.layout} options={ [['centered', 'Centered minimal'], ['split', 'Split branding'], ['branded', 'Premium branded']] } onChange={value => update('layout', value)} />
          </Section>
        </fieldset>
      </form>
      <aside className="website-preview-column" aria-labelledby="website-preview-title">
        <div className="website-preview-header">
          <div><h2 id="website-preview-title">Live preview</h2><p>Updates as you edit</p></div>
          <span>Developer Login</span>
        </div>
        <div className="website-preview-frame"><LoginPreview settings={editor} assets={workspace.assets} /></div>
        <div className="website-preview-footer">
          <span>{workspace.previous ? 'A previous publication is available.' : 'Previous publications will appear here.'}</span>
          <a className="website-preview-jump" href="#website-edit-controls">Back to editor ↑</a>
          {workspace.previous && <Button type="button" variant="ghost" disabled={pending !== null} onClick={() => setConfirm('restore')}>Restore previous publication</Button>}
        </div>
      </aside>
    </div>
    <Modal isOpen={confirm !== null} title={confirm === 'restore' ? 'Restore previous publication?' : 'Discard unpublished changes?'}
      message={confirm === 'restore' ? 'The previous configuration will replace the current public sign-in page. Unpublished edits will be discarded.' : 'Your unsaved edits and saved draft changes will be replaced by the current published configuration or the default settings if nothing has been published.'}
      confirmLabel={confirm === 'restore' ? 'Restore publication' : 'Discard changes'} variant="danger" isLoading={pending === confirm}
      onClose={() => { setConfirm(null); setError(''); }} onConfirm={() => { if (confirm) void run(confirm); }}>
      {error && <p className="website-settings-feedback is-error" role="alert">{error}</p>}
    </Modal>
  </div>;
}
