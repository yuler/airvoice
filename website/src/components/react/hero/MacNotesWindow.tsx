import type { SceneState } from './heroTimeline';
import type { MacCopy } from './MacDesktopWindow';

export function MacNotesWindow({
  state,
  copy,
}: {
  state: SceneState['notes'];
  copy: Pick<MacCopy, 'notesTitle' | 'notesDate' | 'notesHint' | 'sampleText'>;
}) {
  if (state.visible <= 0.01) return null;

  return (
    <div
      className="av-notes-win"
      style={{
        opacity: state.visible,
        transform: `translate3d(${(1 - state.visible) * -18}px, ${(1 - state.visible) * 16}px, 0) scale(${0.94 + state.visible * 0.06})`,
      }}
    >
      <div className="av-mac-titlebar av-notes-titlebar">
        <span className="av-mac-lights" aria-hidden="true">
          <i className="av-light-r" />
          <i className="av-light-y" />
          <i className="av-light-g" />
        </span>
        <span className="av-notes-title">
          <span className="av-notes-badge" aria-hidden="true" />
          {copy.notesTitle}
        </span>
        <span className="av-notes-tools" aria-hidden="true">
          <span>Aa</span>
        </span>
      </div>
      <div className="av-notes-body">
        <div className="av-notes-date">{copy.notesDate}</div>
        <div className="av-notes-prev">{copy.notesHint}</div>
        <div className="av-notes-text">
          {state.pasted && (
            <span
              className="av-notes-pasted"
              style={{
                backgroundColor: `rgba(0, 110, 254, ${0.22 * state.highlight})`,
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
