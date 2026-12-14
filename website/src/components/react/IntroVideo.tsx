import { lazy, Suspense, useEffect, useId, useRef } from 'react';
import { X } from '@phosphor-icons/react';
import type { Lang } from '../../../../intro-video/src/strings';
import { IntroLoadingShell } from './IntroLoadingShell';

// Remotion stays out of the main bundle until the visitor opens the video.
const IntroPlayer = lazy(() => import('./IntroPlayer'));

export interface VideoModalProps {
  lang: Lang;
  open: boolean;
  onClose: () => void;
  title: string;
  closeLabel: string;
  loadingLabel: string;
}

/**
 * DustLight-style modal shell for the narrated Remotion intro video.
 * Mounts IntroPlayer only while open so Remotion stays out of the initial bundle;
 * unmount on close restarts from the beginning next time.
 */
export default function IntroVideo({
  lang,
  open,
  onClose,
  title,
  closeLabel,
  loadingLabel,
}: VideoModalProps) {
  const titleId = useId();
  const closeRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (!open) return;

    const prevOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    closeRef.current?.focus();

    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', onKey);
    return () => {
      document.body.style.overflow = prevOverflow;
      window.removeEventListener('keydown', onKey);
    };
  }, [open, onClose]);

  if (!open) return null;

  return (
    <div className="av-video-modal" role="presentation">
      <button
        type="button"
        className="av-video-modal-backdrop"
        aria-label={closeLabel}
        onClick={onClose}
      />
      <div
        className="av-video-modal-dialog"
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
      >
        <header className="av-video-modal-chrome">
          <h2 id={titleId} className="av-video-modal-title">
            {title}
          </h2>
          <button
            ref={closeRef}
            type="button"
            className="av-video-modal-close"
            onClick={onClose}
            aria-label={closeLabel}
          >
            <X size={18} weight="bold" />
          </button>
        </header>
        <div className="av-video-modal-body">
          <div className="av-promo-frame">
            <Suspense fallback={<IntroLoadingShell label={loadingLabel} />}>
              <IntroPlayer lang={lang} autoPlay />
            </Suspense>
          </div>
        </div>
      </div>
    </div>
  );
}
