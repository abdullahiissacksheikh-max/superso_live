/** Optional JSON extension of the existing draft/published website snapshots. */
export interface PublicLink { kind: string; label: string; url: string; order: number; visible: boolean }
export interface ContentItem { title: string; description: string; icon: string; order: number; visible: boolean }
export interface FeaturedProject { name: string; description: string; image: string; url: string; tags: string[]; category: string; order: number; visible: boolean }
export interface PublicPresentation {
  hero: { eyebrow: string; headline: string; description: string; value_proposition: string; highlights: string[]; trust_statement: string; primary_cta: string; secondary_cta: string };
  founder: { visible: boolean; name: string; title: string; bio: string; extended_bio: string; image: string; location: string; expertise: string[]; focus: string; mission: string; years_experience: number | null; availability: string };
  expertise: ContentItem[];
  projects: FeaturedProject[];
  social_links: PublicLink[];
  capabilities: ContentItem[];
  trust: { visible: boolean; statement: string; milestones: string[]; documentation_url: string; sdk_links: PublicLink[]; support_url: string };
  contact: { visible: boolean; email: string; business_email: string; website: string; support_url: string; location: string; cta: string };
  header: { visible: boolean; sign_in_label: string; navigation: PublicLink[]; contact_visible: boolean; mobile_menu: boolean };
}
export function emptyPresentation(): PublicPresentation {
  return {
    hero: { eyebrow: '', headline: '', description: '', value_proposition: '', highlights: [], trust_statement: '', primary_cta: '', secondary_cta: '' },
    founder: { visible: false, name: '', title: '', bio: '', extended_bio: '', image: '', location: '', expertise: [], focus: '', mission: '', years_experience: null, availability: '' },
    expertise: [], projects: [], social_links: [], capabilities: [],
    trust: { visible: false, statement: '', milestones: [], documentation_url: '', sdk_links: [], support_url: '' },
    contact: { visible: false, email: '', business_email: '', website: '', support_url: '', location: '', cta: '' },
    header: { visible: false, sign_in_label: '', navigation: [], contact_visible: false, mobile_menu: false },
  };
}
// Also accepts old, partially populated snapshots without blocking sign-in.
export function presentationDefaults(value?: PublicPresentation): PublicPresentation {
  const base = emptyPresentation();
  return { ...base, ...value, hero: { ...base.hero, ...value?.hero }, founder: { ...base.founder, ...value?.founder },
    expertise: value?.expertise ?? [], projects: value?.projects ?? [], social_links: value?.social_links ?? [], capabilities: value?.capabilities ?? [],
    trust: { ...base.trust, ...value?.trust, sdk_links: value?.trust?.sdk_links ?? [] }, contact: { ...base.contact, ...value?.contact },
    header: { ...base.header, ...value?.header, navigation: value?.header?.navigation ?? [] } };
}
export const sectionAnchors = ['#platform', '#founder', '#expertise', '#projects', '#capabilities', '#contact'];
export function publicHref(value: string, allowEmail = false, allowAnchor = false): string | undefined {
  if (allowAnchor && sectionAnchors.includes(value)) return value;
  if (allowEmail && /^mailto:[^\s@?&#%]+@[^\s@?&#%]+\.[^\s@?&#%]+$/.test(value)) return value;
  if (/[\s\\<>"\u0000-\u001f\u007f]/.test(value)) return undefined;
  try { const u = new URL(value); if (u.protocol === 'https:' && !u.username && !u.password) return u.href; } catch { /* invalid optional links stay hidden */ }
}
export const orderedVisible = <T extends { visible: boolean; order: number }>(items: T[]) => items.filter(i => i.visible).slice().sort((a, b) => a.order - b.order);
