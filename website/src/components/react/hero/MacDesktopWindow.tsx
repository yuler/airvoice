import type { SceneState } from './heroTimeline';

export interface MacCopy {
  waiting: string;
  connected: string;
  relay: string;
  pairTitle: string;
  pairSubtitle: string;
  deviceName: string;
  activityTitle: string;
  activityEmpty: string;
  notesTitle: string;
  sampleText: string;
}

const QR_GRID = [
  '111111101011111',
  '100000100110001',
  '101110101010101',
  '101110100110101',
  '101110101010101',
  '100000101100001',
  '111111101010101',
  '000000001101000',
  '101101110110110',
  '010010011001011',
  '111111101101101',
  '100000100010010',
  '101110101101111',
  '101110100110001',
  '100000101011101',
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
          const visible = progress >= threshold;
          return (
            <rect
              key={`${r}-${c}`}
              x={c}
              y={r}
              width={1}
              height={1}
              fill="#171717"
              opacity={visible ? 1 : 0}
            />
          );
        }),
      )}
    </svg>
  );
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
  const dotColor = state.connected ? '#00ac3a' : '#ffae00';
  const statusLabel = state.connected ? `${copy.connected} · ${copy.deviceName}` : copy.waiting;

  return (
    <div
      className="av-mac-win"
      style={{
        opacity: state.enter,
        transform: `translate3d(${state.xShift}px, ${(1 - state.enter) * 14}px, 0) scale(${0.95 + state.enter * 0.05})`,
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
            <svg viewBox="0 0 24 24" width="10" height="10" fill="none" stroke="currentColor" strokeWidth="2.4">
              <path d="M12 4v10M8 9v2a4 4 0 0 0 8 0V9M12 18v2" strokeLinecap="round" />
            </svg>
          </span>
          Airvoice
        </span>
        <span className="av-mac-gear" aria-hidden="true">⚙</span>
      </div>

      <div className="av-mac-status-card">
        <div className="av-mac-status-row">
          <span className="av-mac-status-left">
            <span className="av-mac-dot" style={{ backgroundColor: dotColor }} />
            <span className="av-mac-status-text">{statusLabel}</span>
          </span>
          <span className="av-mac-pills">
            <span className="av-mac-pill">LAN :50051</span>
          </span>
        </div>
        <div className="av-mac-divider" />
        <div className="av-mac-status-row">
          <span className="av-mac-relay-label">{copy.relay}</span>
          <span className="av-mac-switch" aria-hidden="true">
            <span className="av-mac-switch-knob" />
          </span>
        </div>
      </div>

      <div className="av-mac-body">
        {!state.connected ? (
          <div className="av-mac-pair">
            <div className="av-mac-pair-head">
              <div className="av-mac-pair-title">{copy.pairTitle}</div>
              <div className="av-mac-pair-sub">{copy.pairSubtitle}</div>
            </div>
            <div className="av-mac-qr-box">
              <QrSvg progress={state.qrProgress} />
            </div>
            <div className="av-mac-meta">192.168.1.8:50051</div>
          </div>
        ) : (
          <div className="av-mac-connected-body">
            <div className="av-mac-device-card">
              <span className="av-mac-dot" style={{ backgroundColor: '#00ac3a' }} />
              <span className="av-mac-device-name">{copy.deviceName}</span>
              <span className="av-mac-device-badge">LAN</span>
            </div>

            <div className="av-mac-activity-card">
              <div className="av-mac-activity-head">{copy.activityTitle}</div>
              {state.hasActivity ? (
                <div className="av-mac-activity-item av-mac-activity-new">
                  <span className="av-mac-activity-time">09:41</span>
                  <span className="av-mac-activity-text">{copy.sampleText}</span>
                </div>
              ) : (
                <div className="av-mac-activity-empty">{copy.activityEmpty}</div>
              )}
            </div>
          </div>
        )}
      </div>

      <div className="av-mac-footer">
        <span>{version ? `v${version}` : 'v0.1'}</span>
      </div>
    </div>
  );
}

export function MacNotesWindow({
  state,
  copy,
}: {
  state: SceneState['notes'];
  copy: Pick<MacCopy, 'notesTitle' | 'sampleText'>;
}) {
  if (state.visible <= 0.01) return null;

  return (
    <div
      className="av-notes-win"
      style={{
        opacity: state.visible,
        transform: `translate3d(${(1 - state.visible) * -14}px, ${(1 - state.visible) * 12}px, 0) scale(${0.94 + state.visible * 0.06})`,
      }}
    >
      <div className="av-mac-titlebar av-notes-titlebar">
        <span className="av-mac-lights" aria-hidden="true">
          <i className="av-light-r" />
          <i className="av-light-y" />
          <i className="av-light-g" />
        </span>
        <span className="av-notes-title">{copy.notesTitle}</span>
        <span className="w-6" />
      </div>
      <div className="av-notes-body">
        <div className="av-notes-line av-notes-line-muted" />
        <div className="av-notes-text">
          {state.pasted && (
            <span
              className="av-notes-pasted"
              style={{
                backgroundColor: `rgba(0, 110, 254, ${0.24 * state.highlight})`,
              }}
            >
              {copy.sampleText}
            </span>
          )}
          <span className="av-notes-cursor" aria-hidden="true" />
        </div>
      </div>
    </div>
  );
}
