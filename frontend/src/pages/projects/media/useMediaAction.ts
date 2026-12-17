import { useEffect, useRef, useState } from 'react';
import { ActionRunner, LatestOnly, pendingLabel } from './actionRunner';
import type { ActionNotice, ActionState } from './actionRunner';

type Bound = {
  runner: ActionRunner;
  run: ActionRunner['run'];
  setNotice: (n: ActionNotice) => void;
};

/**
 * React binding of ActionRunner (see actionRunner.ts for the lifecycle).
 * `run` and `setNotice` are stable for the component's lifetime.
 *
 *   const action = useMediaAction();
 *   <button disabled={action.busy} onClick={() => action.run('start', 'Start', () => api.start(), { onSuccess: setSession })}>
 *     {action.label('start', 'Start')}
 *   </button>
 *   <NoticeBar notice={action.notice} onDismiss={() => action.setNotice(null)} />
 */
export function useMediaAction() {
  const [state, setState] = useState<ActionState>({ pending: null, notice: null });
  const bound = useRef<Bound | null>(null);
  if (bound.current === null) {
    bound.current = {
      runner: new ActionRunner(setState, text => window.confirm(text)),
      run: (key, label, fn, opts) => bound.current!.runner.run(key, label, fn, opts),
      setNotice: n => bound.current!.runner.setNotice(n),
    };
  }
  useEffect(() => {
    // StrictMode replays setup after cleanup while retaining the same refs.
    const r = new ActionRunner(setState, text => window.confirm(text));
    bound.current!.runner = r;
    return () => r.dispose();
  }, []);
  const b = bound.current;
  return {
    pending: state.pending,
    busy: state.pending !== null,
    notice: state.notice,
    setNotice: b.setNotice,
    run: b.run,
    /** "Saving…" while this control's operation is pending, otherwise `idle`. */
    label: (key: string, idle: string) => pendingLabel(state.pending, key, idle),
  };
}

/** A stable LatestOnly per component (out-of-order read protection). */
export function useLatestOnly(): LatestOnly {
  const ref = useRef<LatestOnly | null>(null);
  if (ref.current === null) ref.current = new LatestOnly();
  return ref.current;
}
