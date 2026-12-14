import { useRef } from 'react';
import { ArrowCounterClockwise, Pause, Play } from '@phosphor-icons/react';
import { END, STEP_T, STILL_T, sceneAt } from './heroTimeline';
import { HeroScene, type HeroSceneCopy } from './HeroScene';
import { usePlayback } from './usePlayback';

export interface HeroLogCopy {
  title: string;
  caption: string;
  play: string;
  pause: string;
  replay: string;
  progress: string;
  steps: {
    openMac: string;
    scanQr: string;
    paired: string;
    dictate: string;
    paste: string;
  };
  values: {
    qrReady: string;
    scanning: string;
    lan: string;
    voice: string;
    pasted: string;
  };
}

export interface HeroDemoCopy {
  log: HeroLogCopy;
  scene: HeroSceneCopy;
}

export function HeroIntro({ copy }: { copy: HeroDemoCopy }) {
  const { time, playing, seek, scrub, play, pause } = usePlayback(END, STILL_T);
  const { active, phone, notes } = sceneAt(time);
  const ended = time >= END;
  const dragging = useRef(false);

  const rows = [
    { key: 'openMac', label: copy.log.steps.openMac, value: copy.log.values.qrReady },
    { key: 'scanQr', label: copy.log.steps.scanQr, value: active >= 1 ? copy.log.values.scanning : '—' },
    { key: 'paired', label: copy.log.steps.paired, value: active >= 2 ? copy.log.values.lan : '—' },
    {
      key: 'dictate',
      label: copy.log.steps.dictate,
      value: active >= 3 ? (phone.sent ? '✓' : copy.log.values.voice) : '—',
    },
    {
      key: 'paste',
      label: copy.log.steps.paste,
      value: active === 4 && notes.pasted ? copy.log.values.pasted : '—',
    },
  ];

  const toggleLabel = playing ? copy.log.pause : ended ? copy.log.replay : copy.log.play;

  const onGrab = () => {
    if (!playing) return;
    dragging.current = true;
    const release = () => {
      window.removeEventListener('pointerup', release);
      window.removeEventListener('pointercancel', release);
      dragging.current = false;
      play();
    };
    window.addEventListener('pointerup', release);
    window.addEventListener('pointercancel', release);
  };

  return (
    <figure className="av-intro">
      <div className="av-intro-frame">
        <HeroScene timeMs={time} copy={copy.scene} />

        <div className="av-round-log">
          <div className="av-round-log-head">
            <span className="av-round-log-dot" />
            <span>{copy.log.title}</span>
            <span className="av-round-log-count">
              {active + 1} / {rows.length}
            </span>
            <button
              type="button"
              className="av-round-log-toggle"
              onClick={playing ? pause : play}
              aria-label={toggleLabel}
              title={toggleLabel}
            >
              {playing ? (
                <Pause size={13} weight="fill" />
              ) : ended ? (
                <ArrowCounterClockwise size={13} weight="bold" />
              ) : (
                <Play size={13} weight="fill" />
              )}
            </button>
            <span className="av-round-log-progress">
              <span style={{ transform: `scaleX(${time / END})` }} />
              <input
                type="range"
                min={0}
                max={END}
                step={50}
                value={Math.round(time)}
                aria-label={copy.log.progress}
                onPointerDown={onGrab}
                onChange={(e) => {
                  const next = Number(e.target.value);
                  if (playing && !dragging.current) seek(next);
                  else scrub(next);
                }}
              />
            </span>
          </div>
          <ol>
            {rows.map((row, i) => (
              <li key={row.key}>
                <button
                  type="button"
                  className="av-round-log-step"
                  data-state={i < active ? 'done' : i === active ? 'active' : 'idle'}
                  aria-current={i === active ? 'step' : undefined}
                  onClick={() => seek(STEP_T[i])}
                >
                  <span className="av-round-log-mark">{i < active ? '✓' : String(i + 1)}</span>
                  <span className="av-round-log-label">{row.label}</span>
                  <span className="av-round-log-value">{row.value}</span>
                </button>
              </li>
            ))}
          </ol>
        </div>
      </div>
      <figcaption className="sr-only">{copy.log.caption}</figcaption>
    </figure>
  );
}
