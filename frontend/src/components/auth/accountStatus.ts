import type { AuthUser } from '../../types/auth-module.types';

/** Owner-facing account status: phone accounts are judged by their phone, others by their email. */
export function accountStatus(user: AuthUser): { label: string; color: string } {
  const status = user.account_status
    ?? (user.disabled ? 'disabled' : (user.provider === 'phone' ? user.phone_verified : user.verified) ? 'active' : 'unverified');
  if (status === 'disabled') return { label: 'Disabled', color: '#6b7280' };
  if (status === 'unverified') return { label: 'Unverified', color: '#d97706' };
  return { label: 'Active', color: '#16a34a' };
}
