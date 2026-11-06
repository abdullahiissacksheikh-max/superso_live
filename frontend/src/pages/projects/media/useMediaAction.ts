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
    const runner = new ActionRunner(setState, (text) => window.confirm(text));
    bound.current = { runner, run: runner.run.bind(runner) as ActionRunner['run'], setNotice: (n) => runner.setNotice(n) };
  }
  useEffect(() => {
    const r = bound.current?.runner;
    return () => r?.dispose();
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
