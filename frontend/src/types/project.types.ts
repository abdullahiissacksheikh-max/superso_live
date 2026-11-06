export type ProjectEnvironment = 'development' | 'production';
export type ProjectStatus = 'active' | 'suspended' | 'archived';
export type ProjectColor = 'blue' | 'purple' | 'green' | 'orange' | 'red' | 'pink' | 'gray';
export type ProjectRegion = 'us' | 'europe' | 'asia' | 'africa';

export interface Project {
  id: string;
  developer_id: string;
  name: string;
  slug: string;
  description: string;
  environment: ProjectEnvironment;
  status: ProjectStatus;
  logo_url: string | null;
  color: ProjectColor;
  region: ProjectRegion;
  timezone: string;
  is_archived: boolean;
  last_activity_at: string | null;
  created_at: string;
  updated_at: string;
}

// ── Request payloads ──────────────────────────────────────────────────────────

export interface CreateProjectPayload {
  name: string;
  description: string;
  environment: ProjectEnvironment;
  region: ProjectRegion;
  timezone: string;
  color: ProjectColor;
  logo_url: string | null;
}

export interface UpdateProjectPayload {
  name: string;
  description: string;
  environment: ProjectEnvironment;
  region: ProjectRegion;
  timezone: string;
  color: ProjectColor;
  logo_url: string | null;
  status: ProjectStatus;
}

// ── Display maps ──────────────────────────────────────────────────────────────

export const COLOR_MAP: Record<ProjectColor, { hex: string; label: string }> = {
  blue:   { hex: '#3B82F6', label: 'Blue' },
  purple: { hex: '#8B5CF6', label: 'Purple' },
  green:  { hex: '#10B981', label: 'Green' },
  orange: { hex: '#F59E0B', label: 'Orange' },
  red:    { hex: '#EF4444', label: 'Red' },
  pink:   { hex: '#EC4899', label: 'Pink' },
  gray:   { hex: '#6B7280', label: 'Gray' },
};

export const REGION_LABEL: Record<ProjectRegion, string> = {
  us:     'United States',
  europe: 'Europe',
  asia:   'Asia',
  africa: 'Africa',
};

export const ENVIRONMENT_LABEL: Record<ProjectEnvironment, string> = {
  development: 'Development',
  production:  'Production',
};

export const STATUS_LABEL: Record<ProjectStatus, string> = {
  active:    'Active',
  suspended: 'Suspended',
  archived:  'Archived',
};

// Common IANA timezones for the UI picker.
export const COMMON_TIMEZONES = [
  'UTC',
  'America/New_York',
  'America/Chicago',
  'America/Denver',
  'America/Los_Angeles',
  'America/Toronto',
  'America/Sao_Paulo',
  'Europe/London',
  'Europe/Paris',
  'Europe/Berlin',
  'Europe/Amsterdam',
  'Europe/Madrid',
  'Europe/Rome',
  'Europe/Stockholm',
  'Europe/Warsaw',
  'Europe/Kiev',
  'Europe/Moscow',
  'Africa/Cairo',
  'Africa/Nairobi',
  'Africa/Lagos',
  'Africa/Johannesburg',
  'Africa/Accra',
  'Asia/Dubai',
  'Asia/Kolkata',
  'Asia/Singapore',
  'Asia/Tokyo',
  'Asia/Shanghai',
  'Asia/Seoul',
  'Asia/Bangkok',
  'Asia/Karachi',
  'Australia/Sydney',
  'Australia/Melbourne',
  'Pacific/Auckland',
] as const;
