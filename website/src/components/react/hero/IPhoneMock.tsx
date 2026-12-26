import type { SceneState } from './heroTimeline';

export interface PhoneCopy {
  cancel: string;
  scanTitle: string;
  scanTopHint: string;
  scanHint: string;
  pasteLink: string;
  connectedMac: string;
  placeholder: string;
  auto: string;
  remote: string;
  send: string;
  sent: string;
  returnKey: string;
  sampleText: string;
}

const KEY_ROWS = [
  ['Q', 'W', 'E', 'R', 'T', 'Y', 'U', 'I', 'O', 'P'],
  ['A', 'S', 'D', 'F', 'G', 'H', 'J', 'K', 'L'],
  ['Z', 'X', 'C', 'V', 'B', 'N', 'M'],
];

const WAVE_BARS = [0.42, 0.9, 0.68, 1.0, 0.56];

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
        transform: `translate3d(${state.xShift}px, ${state.yShift}px, 0) rotate(${state.rotate}deg) scale(${0.93 + state.enter * 0.07})`,
      }}
    >
      <div className="av-iphone-frame">
        <div className="av-iphone-screen">
          <div className="av-ios-statusbar">
            <span className="av-ios-time">9:41</span>
            <span className="av-ios-island" aria-hidden="true" />
            <span className="av-ios-status-right" aria-hidden="true">
              <svg viewBox="0 0 16 12" width="10" height="8" fill="currentColor">
                <path d="M8 9.6a1.4 1.4 0 1 1 0 2.8 1.4 1.4 0 0 1 0-2.8Zm-3.1-2.3a4.6 4.6 0 0 1 6.2 0 .7.7 0 0 1-1 1 3.2 3.2 0 0 0-4.2 0 .7.7 0 0 1-1-1Zm-2.5-2.6a8.2 8.2 0 0 1 11.2 0 .7.7 0 0 1-1 1 6.8 6.8 0 0 0-9.2 0 .7.7 0 0 1-1-1Z" />
              </svg>
              <span className="av-ios-battery">
                <i />
              </span>
            </span>
          </div>

          {state.mode === 'scanner' ? (
            <div className="av-ios-scanner">
              <div className="av-ios-scan-sheetbar">
                <span className="av-ios-cancel-pill">{copy.cancel}</span>
                <span className="av-ios-scan-title">{copy.scanTitle}</span>
                <span className="av-ios-scan-spacer" />
              </div>

              <div className="av-ios-camera-feed">
                <div className="av-ios-scan-top-hint">{copy.scanTopHint}</div>
                <div
                  className="av-ios-reticle"
                  data-locked={state.scanLocked ? 'true' : 'false'}
                >
                  {!state.scanLocked && (
                    <span
                      className="av-scan-beam"
                      style={{ top: `${10 + state.scanLine * 80}%` }}
                    />
                  )}
                  {state.scanLocked && (
                    <span className="av-scan-check" aria-hidden="true">✓</span>
                  )}
                </div>
                <div className="av-ios-scan-hint">{copy.scanHint}</div>
                <div className="av-ios-paste-pill">
                  <svg viewBox="0 0 24 24" width="10" height="10" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                    <rect x="9" y="9" width="11" height="11" rx="2" />
                    <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" />
                  </svg>
                  {copy.pasteLink}
                </div>
              </div>
            </div>
          ) : (
            <div className="av-ios-home">
              <div className="av-ios-topbar">
                <span className="av-ios-glass-pill av-ios-host-pill">
                  <span className="av-mac-dot" style={{ backgroundColor: 'var(--status-success)' }} />
                  <span className="av-ios-host-name">{copy.connectedMac}</span>
                  <span className="av-ios-mode-tag">LAN</span>
                  <svg className="av-ios-chevron" viewBox="0 0 12 14" width="8" height="10" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                    <path d="M3 5 6 2l3 3M3 9l3 3 3-3" />
                  </svg>
                </span>
                <span className="av-ios-glass-pill av-ios-icon-pill" aria-hidden="true">
                  <svg viewBox="0 0 24 24" width="11" height="11" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                    <path d="M4 8V5a1 1 0 0 1 1-1h3M16 4h3a1 1 0 0 1 1 1v3M20 16v3a1 1 0 0 1-1 1h-3M8 20H5a1 1 0 0 1-1-1v-3" />
                    <rect x="9" y="9" width="6" height="6" rx="1" />
                  </svg>
                  <svg viewBox="0 0 24 24" width="11" height="11" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                    <circle cx="12" cy="12" r="3" />
                    <path d="M12 2v2m0 16v2m10-10h-2M4 12H2m15.36-7.36-1.42 1.42M8.05 15.95l-1.41 1.41m10.72 0-1.42-1.41M8.05 8.05 6.64 6.64" />
                  </svg>
                </span>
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
                    <span className="av-ios-caret" aria-hidden="true" />
                    {state.sent ? copy.sent : copy.placeholder}
                  </span>
                )}
              </div>

              <div className="av-ios-actions">
                <span className="av-ios-chip">
                  <svg viewBox="0 0 24 24" width="9" height="9" fill="none" stroke="currentColor" strokeWidth="2.1" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                    <path d="M13 2 4 14h7l-1 8 9-12h-7l1-8Z" />
                  </svg>
                  {copy.auto}
                </span>
                <span className="av-ios-chip">
                  <svg viewBox="0 0 24 24" width="9" height="9" fill="none" stroke="currentColor" strokeWidth="2.1" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                    <rect x="9" y="3" width="6" height="11" rx="3" />
                    <path d="M5 11a7 7 0 0 0 14 0M12 18v3" />
                  </svg>
                  {copy.remote}
                </span>
                <span
                  className="av-ios-send-split"
                  data-pressed={state.sendPressed ? 'true' : 'false'}
                >
                  <span className="av-ios-send-main">
                    <svg viewBox="0 0 24 24" width="9" height="9" fill="currentColor" aria-hidden="true">
                      <path d="M2.5 20.5 22 12 2.5 3.5 2.5 10l13 2-13 2z" />
                    </svg>
                    {copy.send}
                  </span>
                  <span className="av-ios-send-ret" aria-hidden="true">↵</span>
                </span>
              </div>

              <div className="av-ios-shortcuts" aria-hidden="true">
                <span className="av-ios-circle-btn">
                  <svg viewBox="0 0 24 24" width="9" height="9" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                    <path d="M3 6h18M8 6V4h8v2m-9 0 1 14h8l1-14" />
                  </svg>
                </span>
                <span className="av-ios-keys-pill">
                  <i>Esc</i>
                  <i>Enter</i>
                  <i>^J</i>
                  <i>Tab</i>
                  <i>⌘C</i>
                </span>
                <span className="av-ios-circle-btn">
                  <svg viewBox="0 0 24 24" width="9" height="9" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
                    <path d="M4 7h16M4 12h16M4 17h16" />
                    <circle cx="9" cy="7" r="2" fill="currentColor" />
                    <circle cx="15" cy="12" r="2" fill="currentColor" />
                    <circle cx="10" cy="17" r="2" fill="currentColor" />
                  </svg>
                </span>
              </div>

              <div className="av-ios-keyboard" data-listening={state.listening ? 'true' : 'false'}>
                <div className="av-ios-kb-toolbar">
                  <span className="av-ios-kb-mic" data-active={state.listening ? 'true' : 'false'}>
                    <svg viewBox="0 0 24 24" width="10" height="10" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                      <rect x="9" y="3" width="6" height="11" rx="3" />
                      <path d="M5 11a7 7 0 0 0 14 0M12 18v3" />
                    </svg>
                  </span>
                  <span className="av-ios-kb-waves" aria-hidden="true">
                    {WAVE_BARS.map((base, idx) => {
                      const amp = state.listening
                        ? 0.35 + 0.65 * Math.abs(Math.sin(timeMs / 150 + idx * 0.95))
                        : 0.25;
                      return (
                        <i
                          key={idx}
                          style={{ transform: `scaleY(${Math.min(1, base * amp)})` }}
                        />
                      );
                    })}
                  </span>
                  <span className="av-ios-kb-dismiss" aria-hidden="true">⌄</span>
                </div>

                <div className="av-ios-kb-row">
                  {KEY_ROWS[0].map((k) => (
                    <span key={k} className="av-ios-key">{k}</span>
                  ))}
                </div>
                <div className="av-ios-kb-row av-ios-kb-row-mid">
                  {KEY_ROWS[1].map((k) => (
                    <span key={k} className="av-ios-key">{k}</span>
                  ))}
                </div>
                <div className="av-ios-kb-row">
                  <span className="av-ios-key av-ios-key-mod">⇧</span>
                  {KEY_ROWS[2].map((k) => (
                    <span key={k} className="av-ios-key">{k}</span>
                  ))}
                  <span className="av-ios-key av-ios-key-mod">⌫</span>
                </div>
                <div className="av-ios-kb-row av-ios-kb-row-bot">
                  <span className="av-ios-key av-ios-key-mod av-ios-key-num">123</span>
                  <span className="av-ios-key av-ios-key-space">
                    <span className="av-ios-space-waves" aria-hidden="true">
                      {WAVE_BARS.map((base, idx) => {
                        const amp = state.listening
                          ? 0.4 + 0.6 * Math.abs(Math.sin(timeMs / 160 + idx * 1.1))
                          : 0.35;
                        return (
                          <i
                            key={idx}
                            style={{ transform: `scaleY(${Math.min(1, base * amp)})` }}
                          />
                        );
                      })}
                    </span>
                  </span>
                  <span className="av-ios-key av-ios-key-mod av-ios-key-ret">{copy.returnKey}</span>
                </div>
              </div>
            </div>
          )}

          <div className="av-ios-home-indicator" aria-hidden="true" />
        </div>
      </div>
    </div>
  );
}
