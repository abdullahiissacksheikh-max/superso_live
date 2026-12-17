import { execFile } from 'node:child_process';
import { promisify } from 'node:util';
import { pathToFileURL } from 'node:url';
import { authorizeReference, policyError } from './identity-policy.mjs';
const execute = promisify(execFile);
const synthetic = value => typeof value === 'string' && /^OPS_SYNTHETIC_[A-Z0-9_-]{1,128}$/.test(value);
export class MemoryClipboard {
  #generation = 0; #value = '';
  async writeSynthetic(value) { if (!synthetic(value)) throw policyError('SYNTHETIC_VALUE_REQUIRED'); this.#value = value; return ++this.#generation; }
  async clearIfOwned(generation) { if (generation !== this.#generation) return false; this.#value = ''; this.#generation++; return true; }
  get isEmpty() { return this.#value === ''; }
}
/** No pasteboard reads; counter-based clearing; accepts synthetic marker values only. */
export class MacOSSyntheticClipboard {
  #initiated; #execute; #platform;
  constructor({ userInitiated = false, executor = execute, platform = process.platform } = {}) { this.#initiated = userInitiated; this.#execute = executor; this.#platform = platform; }
  async writeSynthetic(value) {
    if (!this.#initiated || this.#platform !== 'darwin' || !synthetic(value)) throw policyError('SYNTHETIC_MACOS_ONLY');
    const script = `ObjC.import('AppKit'); var p=$.NSPasteboard.generalPasteboard; p.clearContents; p.setStringForType($('${value}'), $.NSPasteboardTypeString); Number(p.changeCount);`;
    const { stdout } = await this.#execute('/usr/bin/osascript', ['-l', 'JavaScript', '-e', script], { timeout: 3000 });
    const counter = stdout.trim(); const generation = Number(counter); if (!/^[0-9]+$/.test(counter) || !Number.isSafeInteger(generation)) throw policyError('CLIPBOARD_WRITE_FAILED'); return generation;
  }
  async clearIfOwned(generation) {
    if (!Number.isSafeInteger(generation) || generation < 0) throw policyError('INVALID_CLIPBOARD_GENERATION');
    const script = `ObjC.import('AppKit'); var p=$.NSPasteboard.generalPasteboard; var owned=Number(p.changeCount)===${generation}; if(owned){p.clearContents;} owned?'cleared':'preserved';`;
    if (!this.#initiated || this.#platform !== 'darwin') throw policyError('SYNTHETIC_MACOS_ONLY');
    const { stdout } = await this.#execute('/usr/bin/osascript', ['-l', 'JavaScript', '-e', script], { timeout: 3000 });
    return stdout.trim() === 'cleared';
  }
}
/** Real secrets intentionally unsupported. Timeout aborts retrieval and never writes a late result. */
export async function copySynthetic({ policy, reference, retrieve, clipboard, userInitiated = false, timeoutMs = 1000, now }) {
  if (!userInitiated) throw policyError('USER_INITIATION_REQUIRED');
  authorizeReference(policy, reference, now === undefined ? {} : { now });
  if (!Number.isInteger(timeoutMs) || timeoutMs < 1 || timeoutMs > 5000 || typeof retrieve !== 'function' || !clipboard) throw policyError();
  const controller = new AbortController(); let timer;
  try {
    const deadline = new Promise((_, reject) => { timer = setTimeout(() => { controller.abort(); reject(policyError('RETRIEVAL_TIMEOUT')); }, timeoutMs); });
    const result = await Promise.race([Promise.resolve().then(() => retrieve({ signal: controller.signal })), deadline]);
    if (!result || result.success !== true || !synthetic(result.value)) throw policyError('SYNTHETIC_VALUE_REQUIRED');
    const generation = await clipboard.writeSynthetic(result.value);
    // No clipboard content, OTP or value returned. Caller controls authorized paste timing.
    return Object.freeze({ status: 'copied-synthetic', clear: () => clipboard.clearIfOwned(generation) });
  } catch (error) { throw policyError(error?.code === 'RETRIEVAL_TIMEOUT' ? error.code : 'SYNTHETIC_COPY_FAILED'); }
  finally { clearTimeout(timer); }
}
async function main(args) {
  if (args.length === 0 || args[0] === 'help') { console.log('Synthetic clipboard qualification only. Run node --test local/engineering-tools/tests/clipboard.test.mjs. No real secret retrieval supported.'); return; }
  throw policyError('NO_LIVE_CLIPBOARD_COMMAND');
}
if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  main(process.argv.slice(2)).catch(() => { console.error('CLIPBOARD_OPERATION_DENIED'); process.exitCode = 1; });
}
