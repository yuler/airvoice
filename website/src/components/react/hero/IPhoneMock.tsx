import type { SceneState } from './heroTimeline';

export interface PhoneCopy {
  scanTitle: string;
  scanHint: string;
  connectedMac: string;
  placeholder: string;
  send: string;
  sent: string;
  sampleText: string;
}

const WAVE_HEIGHTS = [0.45, 0.9, 0.65, 1.0, 0.55, 0.85, 0.4];

export function IPhoneMock({
  state,
  copy,
  timeMs,
}: {
  state: SceneState['phone'];
  copy: PhoneCopy;
  timeMs: number;
}) {
  if (state.enter <= 0.01) return null;

  const chars = Math.round(copy.sampleText.length * state.dictateProgress);
  const typedText = state.sent ? '' : copy.sampleText.slice(0, chars);

  return (
    <div
      className="av-iphone"
      style={{
        opacity: state.enter,
        transform: `translate3d(${state.xShift}px, ${state.yShift}px, 0) rotate(${state.rotate}deg) scale(${0.92 + state.enter * 0.08})`,
      }}
    >
      <div className="av-iphone-frame">
        <div className="av-iphone-screen">
          <div className="av-ios-statusbar">
            <span className="av-ios-time">9:41</span>
            <span className="av-ios-island" aria-hidden="true" />
            <span className="av-ios-battery" aria-hidden="true" />
          </div>

          {state.mode === 'scanner' ? (
            <div className="av-ios-scanner">
              <div className="av-ios-scan-title">{copy.scanTitle}</div>
              <div
                className="av-ios-reticle"
                data-locked={state.scanLocked ? 'true' : 'false'}
              >
                <span className="av-corner av-c-tl" />
                <span className="av-corner av-c-tr" />
                <span className="av-corner av-c-bl" />
                <span className="av-corner av-c-br" />
                {!state.scanLocked && (
                  <span
                    className="av-scan-beam"
                    style={{ top: `${8 + state.scanLine * 82}%` }}
                  />
                )}
                {state.scanLocked && (
                  <span className="av-scan-check" aria-hidden="true">✓</span>
                )}
              </div>
              <div className="av-ios-scan-hint">{copy.scanHint}</div>
            </div>
          ) : (
            <div className="av-ios-home">
              <div className="av-ios-appbar">
                <span className="av-mac-dot" style={{ backgroundColor: '#00ac3a' }} />
                <span className="av-ios-appbar-text">{copy.connectedMac}</span>
              </div>

              <div
                className="av-ios-editor"
                data-focused={state.listening || typedText.length > 0 ? 'true' : 'false'}
              >
                {typedText ? (
                  <span className="av-ios-editor-text">
                    {typedText}
                    {state.listening && <span className="av-ios-caret" aria-hidden="true" />}
                  </span>
                ) : (
                  <span className="av-ios-editor-placeholder">
                    {state.sent ? copy.sent : copy.placeholder}
                  </span>
                )}
              </div>

              <div className="av-ios-voice-row" data-active={state.listening ? 'true' : 'false'}>
                <span className="av-ios-mic-dot" />
                <span className="av-ios-waves" aria-hidden="true">
                  {WAVE_HEIGHTS.map((base, idx) => {
                    const wave = state.listening
                      ? 0.35 + 0.65 * Math.abs(Math.sin(timeMs / 170 + idx * 0.9))
                      : 0.25;
                    return (
                      <i
                        key={idx}
                        style={{ transform: `scaleY(${Math.min(1, base * wave)})` }}
                      />
                    );
                  })}
                </span>
              </div>

              <div
                className="av-ios-send-btn"
                data-pressed={state.sendPressed ? 'true' : 'false'}
              >
                {copy.send}
              </div>

              <div className="av-ios-shortcuts" aria-hidden="true">
                <span>⌘Z</span>
                <span>⌫</span>
                <span>⏎</span>
              </div>
            </div>
          )}

          <div className="av-ios-home-indicator" aria-hidden="true" />
        </div>
      </div>
    </div>
  );
}
