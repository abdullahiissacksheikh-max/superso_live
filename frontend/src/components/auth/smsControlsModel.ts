// Pure parsing/formatting helpers for SMS limits and the Hormuud credit ledger.
// The backend stays authoritative; these give early, specific owner feedback.

/** Empty input means "no cap" (null); otherwise a whole number of messages/credits. */
export function parseCap(value: string, label: string): number | null {
  const v = value.trim();
  if (v === '') return null;
  if (!/^\d+$/.test(v)) throw new Error(`${label} must be a whole number or left empty for no cap.`);
  const n = Number(v);
  if (!Number.isSafeInteger(n)) throw new Error(`${label} is too large.`);
  return n;
}

export function parsePositiveInt(value: string, label: string): number {
  const n = parseCap(value, label);
  if (n === null || n < 1) throw new Error(`${label} must be a whole number of at least 1.`);
  return n;
}

export function capText(cap: number | null | undefined): string {
  return cap == null ? '' : String(cap);
}

/** E.164-style country/network prefix such as +252 or +25261. */
export function normalizePrefix(value: string): string {
  const v = value.trim().replace(/\s+/g, '');
  if (!/^\+[1-9]\d{0,7}$/.test(v)) throw new Error('Prefixes start with + followed by up to 8 digits, for example +252.');
  return v;
}

export function currencyDigits(currency: string): number {
  try {
    return new Intl.NumberFormat('en', { style: 'currency', currency }).resolvedOptions().maximumFractionDigits ?? 2;
  } catch {
    return 2;
  }
}

/** Formats integer minor units (e.g. cents) without floating-point arithmetic on input. */
export function formatMinorUnits(minor: number, currency: string): string {
  const digits = currencyDigits(currency);
  const major = minor / 10 ** digits;
  try {
    return new Intl.NumberFormat(undefined, { style: 'currency', currency, minimumFractionDigits: digits, maximumFractionDigits: digits }).format(major);
  } catch {
    return `${major.toFixed(digits)} ${currency}`;
  }
}

/** Parses a major-unit amount such as "12.50" into integer minor units using string arithmetic. */
export function parseMoneyToMinor(value: string, currency: string): number {
  const digits = currencyDigits(currency);
  const v = value.trim();
  const pattern = digits === 0 ? /^\d+$/ : new RegExp(`^\\d+(\\.\\d{1,${digits}})?$`);
  if (!pattern.test(v)) {
    throw new Error(digits === 0 ? `Price must be a whole amount in ${currency}.` : `Price must be an amount with at most ${digits} decimal places.`);
  }
  const [whole, frac = ''] = v.split('.');
  const minor = Number(whole + frac.padEnd(digits, '0'));
  if (!Number.isSafeInteger(minor)) throw new Error('Price is too large.');
  return minor;
}

/** Converts a datetime-local value to an RFC 3339 timestamp. */
export function localInputToISO(value: string, label: string): string {
  const d = new Date(value);
  if (!value || Number.isNaN(d.getTime())) throw new Error(`${label} is required.`);
  return d.toISOString();
}

/** The backend encodes "no expiry" as Go's zero time. */
export function meaningfulDate(value: string | null | undefined): Date | null {
  if (!value) return null;
  const d = new Date(value);
  if (Number.isNaN(d.getTime()) || d.getUTCFullYear() <= 1) return null;
  return d;
}
