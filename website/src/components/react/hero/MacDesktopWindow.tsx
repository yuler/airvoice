import type { SceneState } from './heroTimeline';

export interface MacCopy {
  waiting: string;
  connected: string;
  relay: string;
  relayOfficial: string;
  remoteVoice: string;
  pairTitle: string;
  pairSubtitle: string;
  deviceName: string;
  voiceTag: string;
  disconnect: string;
  notesTitle: string;
  notesDate: string;
  notesHint: string;
  sampleText: string;
}

const QR_GRID = [
  '111111101011001111111',
  '100000100100101000001',
  '101110101110101011101',
  '101110100011001011101',
  '101110101001101011101',
  '100000100110001000001',
  '111111101010101111111',
  '000000001101000000000',
  '101101110100110101101',
  '010010001011001010010',
  '110111101101101101101',
  '001001010010010010011',
  '101110111010111011010',
  '000000001001010001101',
  '111111101110101010010',
  '100000100010110101101',
  '101110101101001110011',
  '101110100110110001100',
  '101110101001011101011',
  '100000100110100010100',
  '111111101011011101011',
];

function QrSvg({ progress }: { progress: number }) {
  const size = QR_GRID.length;
  return (
    <svg
      viewBox={`0 0 ${size} ${size}`}
      className="h-full w-full"
      shapeRendering="crispEdges"
      aria-hidden="true"
    >
      {QR_GRID.map((row, r) =>
        row.split('').map((cell, c) => {
          if (cell !== '1') return null;
          const threshold = ((r + c) / (size * 2)) * 0.85;
          return (
            <rect
              key={`${r}-${c}`}
              x={c}
              y={r}
              width={1}
              height={1}
              fill="#171717"
              opacity={progress >= threshold ? 1 : 0}
            />
          );
        }),
      )}
    </svg>
  );
}

function buildMockLogs(version: string): string[] {
  const ver = version || '0.6.35';
  return [
    '[09:41:02] [airvoice] listening on LAN :7655',
    '[09:41:05] [airvoice] peer online',
    `[09:41:05] [airvoice] hello from device="iPhone" app="${ver}"`,
    '[09:41:05] [airvoice] hello reply host=MacBook os=darwin',
    '[09:41:11] [airvoice] pasted → Notes',
  ];
}

export function MacDesktopWindow({
  state,
  copy,
  version,
}: {
  state: SceneState['mac'];
  copy: MacCopy;
  version: string;
}) {
  const dotColor = state.connected ? 'var(--status-success)' : 'var(--status-warning)';
  const statusLabel = state.connected ? `${copy.connected} · ${copy.deviceName}` : copy.waiting;
  const allLogs = buildMockLogs(version);
  const visibleLogs = allLogs.slice(0, state.logCount);

  return (
    <div
      className="av-mac-win"
      style={{
        opacity: state.enter,
        transform: `translate3d(${state.xShift}px, ${(1 - state.enter) * 16}px, 0) scale(${0.96 + state.enter * 0.04})`,
      }}
    >
      <div className="av-mac-titlebar">
        <span className="av-mac-lights" aria-hidden="true">
          <i className="av-light-r" />
          <i className="av-light-y" />
          <i className="av-light-g" />
        </span>
        <span className="av-mac-brand">
          <span className="av-mac-app-icon" aria-hidden="true">
            <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" strokeWidth="2.3" strokeLinecap="round">
              <path d="M4 10.5v3M8 7.5v9M12 5v14M16 7.5v9M20 10.5v3" />
            </svg>
            <i className="av-mac-app-dot" />
          </span>
          Airvoice
        </span>
        <span className="av-mac-gear-btn" aria-hidden="true">
          <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
            <circle cx="12" cy="12" r="3" />
            <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09a1.65 1.65 0 0 0-1-1.51 1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09a1.65 1.65 0 0 0 1.51-1 1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33h.08a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82v.08a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1Z" />
          </svg>
        </span>
      </div>

      <div className="av-mac-status-card">
        <div className="av-mac-status-row">
          <span className="av-mac-status-left">
            <span className="av-mac-dot" style={{ backgroundColor: dotColor }} />
            <span className="av-mac-status-text">{statusLabel}</span>
          </span>
          <span className="av-mac-pill">LAN :7655</span>
        </div>
        <div className="av-mac-divider" />
        <div className="av-mac-status-row">
          <span className="av-mac-status-left">
            <span className="av-mac-row-label">{copy.relay}</span>
            <span className="av-mac-pill av-mac-pill-blue">{copy.relayOfficial}</span>
          </span>
          <span className="av-mac-switch av-mac-switch-on" aria-hidden="true">
            <span className="av-mac-switch-knob" />
          </span>
        </div>
        <div className="av-mac-divider" />
        <div className="av-mac-status-row">
          <span className="av-mac-status-left">
            <svg viewBox="0 0 24 24" width="11" height="11" fill="none" stroke="var(--accent-blue)" strokeWidth="2.1" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <rect x="9" y="3" width="6" height="11" rx="3" />
              <path d="M5 11a7 7 0 0 0 14 0M12 18v3" />
            </svg>
            <span className="av-mac-row-label">{copy.remoteVoice}</span>
          </span>
          <span className="av-mac-pill av-mac-pill-blue">Shift+Cmd+A</span>
        </div>
      </div>

      <div className="av-mac-split-body">
        <div className="av-mac-pair-col">
          <div className="av-mac-pair-head">
            <div className="av-mac-pair-title">{copy.pairTitle}</div>
            <div className="av-mac-pair-sub">{copy.pairSubtitle}</div>
          </div>
          <div className="av-mac-qr-box">
            <QrSvg progress={state.qrProgress} />
          </div>
          <div className="av-mac-meta-row">
            <span className="av-mac-meta">LAN + relay-airvoice.yuler.cc</span>
            <span className="av-mac-mini-btn" aria-hidden="true">
              <svg viewBox="0 0 24 24" width="10" height="10" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <rect x="9" y="9" width="11" height="11" rx="2" />
                <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" />
              </svg>
            </span>
            <span className="av-mac-mini-btn" aria-hidden="true">
              <svg viewBox="0 0 24 24" width="10" height="10" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <path d="M21 12a9 9 0 1 1-2.64-6.36L21 8" />
                <path d="M21 3v5h-5" />
              </svg>
            </span>
          </div>
        </div>

        <div className="av-mac-right-col">
          {state.connected && (
            <div className="av-mac-device-card">
              <div className="av-mac-device-info">
                <div className="av-mac-device-name">{copy.deviceName}</div>
                <div className="av-mac-device-addr">192.168.1.42</div>
              </div>
              <div className="av-mac-device-badges">
                <span className="av-mac-voice-pill">
                  <svg viewBox="0 0 24 24" width="9" height="9" fill="none" stroke="currentColor" strokeWidth="2.3" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                    <rect x="9" y="3" width="6" height="11" rx="3" />
                    <path d="M5 11a7 7 0 0 0 14 0M12 18v3" />
                  </svg>
                  {copy.voiceTag}
                </span>
                <span className="av-mac-lan-pill">LAN</span>
                <span className="av-mac-dot" style={{ backgroundColor: 'var(--status-success)' }} />
              </div>
            </div>
          )}

          <div className="av-mac-log-box">
            {visibleLogs.map((line, i) => {
              const isPaste = i === 4;
              return (
                <div
                  key={line}
                  className="av-mac-log-line"
                  style={
                    isPaste && state.pasteLogFresh > 0
                      ? {
                          backgroundColor: `rgba(0, 110, 254, ${0.14 * state.pasteLogFresh})`,
                          color: 'var(--primary-text)',
                        }
                      : undefined
                  }
                >
                  {line}
                </div>
              );
            })}
          </div>
        </div>
      </div>

      <div className="av-mac-footer">
        <span>{version ? `v${version}` : 'v0.6.35'}</span>
        {state.connected && (
          <span className="av-mac-disconnect">{copy.disconnect}</span>
        )}
      </div>
    </div>
  );
}
