import api, { BASE_URL } from './api';

type Font = 'sans' | 'serif' | 'mono';
type Weight = 400 | 500 | 600 | 700;

export interface WebsiteSettings {
  name: string;
  description: string;
  logo: string;
  alternate_logo: string;
  icon: string;
  background_image: string;
  accent: string;
  theme: 'dark' | 'light';
  background: 'solid' | 'gradient';
  surface: 'solid' | 'glass';
  input_style: 'solid' | 'outline';
  border_style: 'none' | 'subtle';
  radius: number;
  logo_size: number;
  logo_placement: 'start' | 'center';
  heading: string;
  supporting_text: string;
  secondary_text: string;
  announcement: string;
  footer: string;
  owner_public: boolean;
  owner_name: string;
  owner_email: string;
  owner_intro: string;
  owner_avatar: string;
  contact_link: string;
  heading_font: Font;
  body_font: Font;
  form_font: Font;
  heading_weight: Weight;
  body_weight: Weight;
  form_weight: Weight;
  heading_size: number;
  text_size: number;
  letter_spacing: number;
  layout: 'centered' | 'split' | 'branded';
  animation: 'none' | 'fade' | 'slide';
  logo_animation: boolean;
  decorative_animation: boolean;
}

export interface WebsiteWorkspace {
  draft: WebsiteSettings;
  published: WebsiteSettings | null;
  previous: WebsiteSettings | null;
  revision: number;
  assets: Record<string, string>;
}

export interface PublishedWebsite {
  settings: WebsiteSettings;
  assets: Record<string, string>;
}

export const defaultWebsiteSettings: WebsiteSettings = {
  name: 'Superso Live', description: '', logo: '', alternate_logo: '', icon: '', background_image: '',
  accent: '#8b8dff', theme: 'dark', background: 'gradient', surface: 'glass', input_style: 'outline',
  border_style: 'subtle', radius: 20, logo_size: 48, logo_placement: 'start',
  heading: 'Welcome back', supporting_text: '',
  secondary_text: '', announcement: '', footer: '', owner_public: false, owner_name: '',
  owner_email: '', owner_intro: '', owner_avatar: '', contact_link: '',
  heading_font: 'sans', body_font: 'sans', form_font: 'sans',
  heading_weight: 700, body_weight: 400, form_weight: 500, heading_size: 44, text_size: 16,
  letter_spacing: 0, layout: 'branded', animation: 'slide', logo_animation: false, decorative_animation: false,
};

const adminPath = '/admin/website-settings';

export const websiteSettingsService = {
  async get(): Promise<WebsiteWorkspace> {
    return (await api.get(adminPath)).data.data;
  },
  async save(settings: WebsiteSettings, revision: number): Promise<WebsiteWorkspace> {
    return (await api.put(adminPath, { settings, revision })).data.data;
  },
  async publish(settings: WebsiteSettings, revision: number): Promise<WebsiteWorkspace> {
    return (await api.post(adminPath + '/publish', { settings, revision })).data.data;
  },
  async discard(revision: number): Promise<WebsiteWorkspace> {
    return (await api.post(adminPath + '/discard', { revision })).data.data;
  },
  async restore(revision: number): Promise<WebsiteWorkspace> {
    return (await api.post(adminPath + '/restore', { revision })).data.data;
  },
  async upload(file: File): Promise<{ id: string; url: string }> {
    const form = new FormData();
    form.append('file', file);
    return (await api.post(adminPath + '/assets', form, { headers: { 'Content-Type': undefined } })).data.data;
  },
  async publicConfig(signal?: AbortSignal): Promise<PublishedWebsite> {
    const response = await fetch(BASE_URL.replace(/\/$/, '') + '/website-settings/login', {
      credentials: 'omit', cache: 'no-store', signal,
    });
    if (!response.ok) throw new Error('Login appearance is unavailable.');
    const { data } = await response.json();
    if (!data?.settings || !data.assets) throw new Error('Login appearance is unavailable.');
    return data;
  },
};
