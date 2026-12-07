// Backend remains authoritative; this mirrors its URL restrictions for useful
// owner feedback before persisting a provider's exact return URL allowlist.
export function parseOAuthRedirects(text: string): string[] {
  const urls = text.split(/\r?\n/).map(s => s.trim()).filter(Boolean);
  if (urls.length > 20) throw new Error('Use at most 20 return URLs.');
  for (const value of urls) {
    let valid = false;
    try {
      const u = new URL(value);
      valid = value.length <= 2000 && !/[\s\\*#]/.test(value) && !u.username && !u.password &&
        (u.protocol === 'https:' && Boolean(u.hostname) || u.protocol === 'http:' && ['localhost', '127.0.0.1', '[::1]'].includes(u.hostname) ||
          !['http:', 'https:'].includes(u.protocol) && u.protocol.includes('.') && value.includes('://'));
    } catch { /* invalid URL */ }
    if (!valid) throw new Error('Use exact HTTPS, loopback HTTP, or reverse-domain app return URLs without fragments or wildcards.');
  }
  if (new Set(urls).size !== urls.length) throw new Error('Each return URL must be unique.');
  return urls;
}
