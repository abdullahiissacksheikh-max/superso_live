import { storageEnabled } from '../storageAvailability';
import type { PublicPresentation } from './websitePresentation';
import { isAxiosError } from 'axios';
import api, { ApiError, BASE_URL } from './api';

export const websiteImageLimit = 2 * 1024 * 1024;
const websiteImageTypes = ['image/png', 'image/jpeg', 'image/webp'];
const unsupportedImage = 'Choose a valid PNG, JPEG or WebP image. SVG is not accepted.';
const imageTooLarge = 'Choose an image up to 2 MiB.';

async function validateWebsiteImage(file: File) {
  if (file.size === 0) throw new Error('Choose a non-empty PNG, JPEG or WebP image.');
  if (file.size > websiteImageLimit) throw new Error(imageTooLarge);
  // Some operating systems supply a blank or generic MIME type. Inspect the
  // signature and let Go perform full raster validation.
  const bytes = new Uint8Array(await file.slice(0, 12).arrayBuffer());
  const startsWith = (signature: number[]) => signature.every((byte, index) => bytes[index] === byte);
  if (startsWith([137, 80, 78, 71, 13, 10, 26, 10]) || startsWith([255, 216]) ||
      (startsWith([82, 73, 70, 70]) && String.fromCharCode(...bytes.slice(8)) === 'WEBP')) return;
  throw new Error(unsupportedImage);
}

export const websiteFaviconAccept = 'image/png,image/webp,.png,.webp';
export const websiteImageAccept = [...websiteImageTypes, '.png', '.jpg', '.jpeg', '.webp'].join(',');

type Font = 'sans' | 'serif' | 'mono';
type Weight = 400 | 500 | 600 | 700;

export interface WebsiteSettings {
  logo_dimensions?: { header_width: number; header_height: number; login_width: number; login_height: number };

  favicon?: string;
  presentation?: PublicPresentation;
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
  async upload(file: File, purpose?: 'favicon'): Promise<{ id: string; url: string }> {
    if (!storageEnabled) throw new Error('Image uploads are unavailable in this deployment.');
    await validateWebsiteImage(file);
    const form = new FormData();
    form.append('file', file);
    try {
      const { data } = await api.post(adminPath + '/assets' + (purpose ? '?purpose=favicon' : ''), form, {
        headers: { 'Content-Type': undefined },
        timeout: 45_000,
      });
      if (!data?.success || typeof data.data?.id !== 'string' || !data.data.id ||
          typeof data.data?.url !== 'string' || !data.data.url.startsWith('https://res.cloudinary.com/')) {
        throw new Error('The server returned an invalid image reference. Try again.');
      }
      return data.data;
    } catch (cause) {
      const axiosError = isAxiosError(cause) ? cause : undefined;
      const status = cause instanceof ApiError ? cause.status : axiosError?.response?.status;
      if (status === 413) {
        if (cause instanceof ApiError && cause.code === 'WEBSITE_IMAGE_TOO_LARGE') throw new Error(imageTooLarge);
        throw new Error('The server rejected the upload size. Try a smaller image or contact the platform operator to check the upload limit.');
      }
      if (status === 401) throw new Error('Your session expired. Sign in again to upload images.');
      if (status === 403) throw new Error('Image uploads require an authorized Super Admin session.');
      if (status === 504 || axiosError?.code === 'ECONNABORTED' || axiosError?.code === 'ETIMEDOUT') {
        throw new Error('The image upload timed out. Try again.');
      }
      if (axiosError && !axiosError.response) {
        throw new Error('The browser did not receive a readable upload response. Check your connection. If smaller images work, ask the platform operator to check the proxy upload limit and CORS.');
      }
      if (axiosError) throw new Error('The upload server could not process the image. Try again.');
      throw cause;
    }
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
