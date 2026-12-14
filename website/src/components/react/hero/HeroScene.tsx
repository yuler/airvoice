import { APP_VERSION } from '../../../lib/downloads';
import { sceneAt } from './heroTimeline';
import { IPhoneMock, type PhoneCopy } from './IPhoneMock';
import { MacDesktopWindow, MacNotesWindow, type MacCopy } from './MacDesktopWindow';
import './hero-devices.css';

export interface HeroSceneCopy {
  mac: MacCopy;
  phone: PhoneCopy;
}

export function HeroScene({ timeMs, copy }: { timeMs: number; copy: HeroSceneCopy }) {
  const s = sceneAt(timeMs);

  return (
    <div className="av-stage" aria-hidden="true">
      <div
        className="av-camera"
        style={{
          transform: `translate3d(${s.camera.x}%, ${s.camera.y}%, 0) scale(${s.camera.scale})`,
        }}
      >
        <div className="av-devices-row">
          <div className="av-mac-column">
            <MacDesktopWindow state={s.mac} copy={copy.mac} version={APP_VERSION} />
            <MacNotesWindow state={s.notes} copy={copy.mac} />
          </div>

          <div className="av-bridge" data-active={s.bridge.active ? 'true' : 'false'}>
            <span className="av-bridge-line" />
            {s.bridge.pulse > 0 && s.bridge.pulse < 1 && (
              <span
                className="av-bridge-packet"
                style={{ right: `${s.bridge.pulse * 100}%` }}
              />
            )}
          </div>

          <IPhoneMock state={s.phone} copy={copy.phone} timeMs={timeMs} />
        </div>
      </div>
    </div>
  );
}
