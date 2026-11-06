// Media admin console — the one pending-state lifecycle for every control that
// submits a mutation (session lifecycle, moderation, permissions, stage, roles,
// waiting room, breakout rooms, speaker queue, voice rooms, settings).
//
//   Idle → Pending(key) → server-confirmed success | failure → Idle
//
//  * One mutation at a time per panel: while one is pending, run() refuses new
//    submissions (no duplicate or conflicting requests, e.g. double clicks or
//    Enter + click). The pending key names the operation, so only that
//    control shows "Saving…"; the others are disabled.
//  * Success is only reported after the API response (the authoritative
//    server state, applied by the caller in onSuccess). Nothing is optimistic.
//  * Failure: the confirmed state is left untouched, the server's error is
//    shown, and nothing is retried automatically.
//  * Pending always settles (finally), including after the panel unmounts
//    (dispose()): no state is written after disposal.
//  * No timers: a request is pending exactly as long as it is in flight.
//
// Framework-free so it is unit-tested with node:test (actionRunner.test.ts);
// useMediaAction.ts binds it to React state.

export type ActionNotice = { kind: 'ok' | 'err'; text: string } | null;

export interface ActionState {
  /** Key of the operation in flight, or null when idle. */
  pending: string | null;
  notice: ActionNotice;
}

export interface RunOptions<T> {
  /** Ask before submitting (destructive actions). Declining is not an error. */
  confirm?: string;
  /** Apply the authoritative server response. Runs before the success notice. */
  onSuccess?: (result: T) => void;
  /** Success text; default "<label> succeeded". Return null for no notice. */
  successText?: (result: T) => string | null;
}

/** The label a control shows: "Saving…" while ITS operation is pending. */
export const PENDING_LABEL = 'Saving…';

export function pendingLabel(pending: string | null, key: string, idle: string): string {
  return pending === key ? PENDING_LABEL : idle;
}

/** Backend message plus its machine code, e.g. "… (MEDIA_INSUFFICIENT_RANK)" — same text as shared.errorText. */
export function errorMessage(e: unknown, fallback: string): string {
  if (e && typeof e === 'object' && 'message' in e && typeof (e as { message: unknown }).message === 'string') {
    const m = (e as { message: string }).message.trim();
    const code = (e as { code?: unknown }).code;
    if (m) return typeof code === 'string' && code ? `${m} (${code})` : m;
  }
  return fallback;
}

export class ActionRunner {
  private state: ActionState = { pending: null, notice: null };
  private disposed = false;
  private readonly emit: (s: ActionState) => void;
  private readonly ask: (text: string) => boolean;

  constructor(emit: (s: ActionState) => void, ask: (text: string) => boolean = () => true) {
    this.emit = emit;
    this.ask = ask;
  }

  get pending(): string | null {
    return this.state.pending;
  }

  get busy(): boolean {
    return this.state.pending !== null;
  }

  setNotice(notice: ActionNotice): void {
    this.set({ notice });
  }

  /**
   * Submit one mutation. Resolves true on server-confirmed success, false on
   * failure, refusal (another operation pending) or a declined confirmation.
   */
  async run<T>(key: string, label: string, fn: () => Promise<T>, opts: RunOptions<T> = {}): Promise<boolean> {
    if (this.disposed || this.state.pending !== null) return false;
    if (opts.confirm && !this.ask(opts.confirm)) return false;
    this.set({ pending: key, notice: null });
    try {
      const result = await fn();
      if (this.disposed) return true;
      opts.onSuccess?.(result);
      const text = opts.successText ? opts.successText(result) : `${label} succeeded`;
      this.set({ notice: text ? { kind: 'ok', text } : null });
      return true;
    } catch (e) {
      if (!this.disposed) this.set({ notice: { kind: 'err', text: errorMessage(e, `${label} failed`) } });
      return false;
    } finally {
      if (!this.disposed) this.set({ pending: null });
      else this.state = { ...this.state, pending: null };
    }
  }

  /** The panel is going away: settle silently, write nothing more. */
  dispose(): void {
    this.disposed = true;
  }

  private set(patch: Partial<ActionState>): void {
    this.state = { ...this.state, ...patch };
    this.emit(this.state);
  }
}

/**
 * Drops out-of-order reads: begin() before issuing a read; apply its result
 * only if isCurrent() is still true. A slower, older read (e.g. an event
 * refresh racing a post-mutation reload) can then never overwrite newer
 * server state.
 */
export class LatestOnly {
  private seq = 0;

  begin(): () => boolean {
    const mine = ++this.seq;
    return () => mine === this.seq;
  }
}
