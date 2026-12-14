import { useCallback, useEffect, useRef, useState } from 'react';

const reducedMotion = () =>
  typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;

/**
 * One-shot playback clock in ms, from 0 to `end`, then stops.
 * - `seek(t)` jumps to t and plays on from there (or just jumps under reduced motion).
 * - `scrub(t)` jumps to t and stays paused.
 * - `play()` resumes, restarting from 0 when parked at the end; `pause()` stops.
 * Pauses while the tab is hidden.
 */
export function usePlayback(end: number, stillT: number) {
  const [time, setTime] = useState(() => (reducedMotion() ? stillT : 0));
  const [run, setRun] = useState(() => (reducedMotion() ? 0 : 1));
  const timeRef = useRef(time);
  timeRef.current = time;

  useEffect(() => {
    if (run === 0) return;
    let raf = 0;
    let base = timeRef.current;
    let t0 = 0;
    let stopped = false;

    const tick = (now: number) => {
      const t = base + now - t0;
      if (t >= end) {
        setTime(end);
        stopped = true;
        setRun(0);
        return;
      }
      setTime(t);
      raf = requestAnimationFrame(tick);
    };

    const start = () => {
      if (stopped || document.hidden) return;
      base = timeRef.current;
      t0 = performance.now();
      raf = requestAnimationFrame(tick);
    };

    const onVisibility = () => (document.hidden ? cancelAnimationFrame(raf) : start());

    document.addEventListener('visibilitychange', onVisibility);
    start();
    return () => {
      cancelAnimationFrame(raf);
      document.removeEventListener('visibilitychange', onVisibility);
    };
  }, [run, end]);

  const jump = useCallback(
    (t: number) => {
      const clamped = Math.max(0, Math.min(end, t));
      timeRef.current = clamped;
      setTime(clamped);
    },
    [end],
  );

  const seek = useCallback(
    (t: number) => {
      jump(t);
      setRun((r) => (reducedMotion() ? 0 : r + 1));
    },
    [jump],
  );

  const scrub = useCallback(
    (t: number) => {
      jump(t);
      setRun(0);
    },
    [jump],
  );

  const play = useCallback(() => {
    if (timeRef.current >= end) jump(0);
    setRun((r) => r + 1);
  }, [end, jump]);

  const pause = useCallback(() => setRun(0), []);

  return { time, playing: run !== 0, seek, scrub, play, pause };
}
