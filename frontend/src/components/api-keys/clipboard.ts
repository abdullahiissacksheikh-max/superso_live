// Clipboard copy used by the API key one-time reveal. Free of React and of
// imports so it can be unit-tested (tests/api-keys).
//
// The result is always derived from what the browser actually did — a copy is
// only reported as successful when the write resolved. The secret is never
// logged, stored or sent anywhere.

export type CopyResult =
  | { ok: true; method: 'clipboard-api' | 'execCommand' }
  | { ok: false; reason: 'unsupported' | 'denied' };

/** Injection seam for tests; defaults to the real document. */
export interface CopyDeps {
  clipboard?: { writeText(text: string): Promise<void> };
  /** Legacy fallback (document.execCommand('copy')); undefined when unavailable. */
  execCopy?: (text: string) => boolean;
}

function defaultExecCopy(text: string): boolean {
  if (typeof document === 'undefined' || typeof document.execCommand !== 'function') return false;
  const ta = document.createElement('textarea');
  ta.value = text;
  // Keep it off-screen but focusable; readOnly stops mobile keyboards.
  ta.setAttribute('readonly', '');
  ta.style.position = 'fixed';
  ta.style.top = '-1000px';
  ta.style.opacity = '0';
  document.body.appendChild(ta);
  try {
    ta.select();
    return document.execCommand('copy');
  } catch {
    return false;
  } finally {
    document.body.removeChild(ta);
  }
}

/**
 * Copies text to the clipboard, preferring the async Clipboard API and
 * falling back to execCommand (needed on non-secure origins, where
 * navigator.clipboard is undefined).
 *
 * Never throws: a rejected permission, a missing API or a failed fallback all
 * come back as { ok: false }, so the caller can tell the user to copy
 * manually instead of silently appearing to succeed.
 */
export async function copyToClipboard(text: string, deps: CopyDeps = {}): Promise<CopyResult> {
  const clipboard = 'clipboard' in deps ? deps.clipboard : (globalThis.navigator?.clipboard as CopyDeps['clipboard']);
  const execCopy = deps.execCopy ?? defaultExecCopy;

  if (clipboard && typeof clipboard.writeText === 'function') {
    try {
      await clipboard.writeText(text);
      return { ok: true, method: 'clipboard-api' };
    } catch {
      // Permission denied, document not focused, or a Safari gesture rule —
      // fall through to the legacy path before giving up.
    }
  }
  try {
    if (execCopy(text)) return { ok: true, method: 'execCommand' };
  } catch {
    /* handled below */
  }
  return { ok: false, reason: clipboard ? 'denied' : 'unsupported' };
}

/** Message shown when a copy did not happen, by cause. */
export function copyFailureMessage(reason: 'unsupported' | 'denied'): string {
  return reason === 'unsupported'
    ? 'Your browser blocked clipboard access on this page. Select the key above and copy it manually.'
    : 'Copying was blocked by your browser. Select the key above and copy it manually.';
}
