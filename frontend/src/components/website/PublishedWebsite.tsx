import { createContext, useContext, useEffect, useRef, useState, type ReactNode } from 'react';
import { defaultWebsiteSettings, websiteSettingsService, type PublishedWebsite } from '../../services/websiteSettings';

const fallback: PublishedWebsite = { settings: defaultWebsiteSettings, assets: {} };
const PublishedContext = createContext<PublishedWebsite>(fallback);
export const usePublishedWebsite = () => useContext(PublishedContext);

/** One anonymous published-settings source for the whole SPA, independent of auth. */
export function PublishedWebsiteProvider({ children }: { children: ReactNode }) {
  const [published, setPublished] = useState(fallback);
  const request = useRef<Promise<PublishedWebsite> | null>(null);
  const lastAttempt = useRef(0);
  const refreshQueued = useRef(false);
  useEffect(() => {
    let alive = true;
    const refresh = (force = false) => {
      if (!request.current && (force || Date.now() - lastAttempt.current > 60_000)) {
        lastAttempt.current = Date.now();
        request.current = websiteSettingsService.publicConfig();
      }
      const pending = request.current;
      if (!pending) return;
      pending.then(config => { if (alive) setPublished(config); }).catch(() => {
        if (alive) console.warn('Published website settings unavailable; retaining default or last loaded branding.');
      }).finally(() => {
        if (request.current === pending) request.current = null;
        if (alive && refreshQueued.current) { refreshQueued.current = false; refresh(true); }
      });
    };
    refresh(true);
    const focus = () => refresh();
    const changed = () => { if (request.current) refreshQueued.current = true; else refresh(true); };
    window.addEventListener('focus', focus);
    window.addEventListener('superso:website-published', changed);
    return () => { alive = false; window.removeEventListener('focus', focus); window.removeEventListener('superso:website-published', changed); };
  }, []);
  return <PublishedContext.Provider value={published}><WebsiteFavicon published={published} />{children}</PublishedContext.Provider>;
}

export function WebsiteFavicon({ published }: { published: PublishedWebsite }) {
  useEffect(() => {
    const id = published.settings.favicon;
    let source: string | undefined;
    try {
      const value = id && Object.hasOwn(published.assets, id) ? published.assets[id] : undefined;
      const url = value ? new URL(value) : null;
      if (url?.protocol === 'https:' && url.hostname === 'res.cloudinary.com' && !url.username && !url.password &&
          url.pathname.includes('/image/upload/f_png,c_fit,w_64,h_64/')) {
        url.searchParams.set('v', id!);
        source = url.href;
      }
    } catch { /* Malformed/unavailable asset restores the static default. */ }
    const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]');
    if (!link) return;
    const reset = () => { link.href = '/favicon.svg'; link.type = 'image/svg+xml'; link.removeAttribute('sizes'); };
    if (!source) { reset(); return; }
    let alive = true;
    // Keep the static/default icon valid until the custom PNG actually loads.
    const image = new window.Image();
    image.referrerPolicy = 'no-referrer';
    image.onload = () => { if (alive) { link.href = source!; link.type = 'image/png'; link.setAttribute('sizes', '64x64'); } };
    image.onerror = () => { if (alive) reset(); };
    image.src = source;
    return () => { alive = false; image.onload = null; image.onerror = null; };
  }, [published.settings.favicon, published.assets[published.settings.favicon ?? '']]);
  return null;
}
