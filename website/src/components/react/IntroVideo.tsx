import { lazy, Suspense, useRef, useState } from 'react';
import { Play, X } from '@phosphor-icons/react';
import type { Lang } from '../../../../intro-video/src/strings';

// Remotion stays out of the main bundle until the visitor opens the video.
const IntroPlayer = lazy(() => import('./IntroPlayer'));

interface IntroVideoProps {
  label: string;
  closeLabel: string;
  lang: Lang;
}

/** Poster that opens the Remotion intro in a modal dialog. */
export default function IntroVideo({ label, closeLabel, lang }: IntroVideoProps) {
  const dialogRef = useRef<HTMLDialogElement>(null);
  const [open, setOpen] = useState(false);

  const show = () => {
    setOpen(true);
    dialogRef.current?.showModal();
  };
  const close = () => dialogRef.current?.close();

  return (
    <>
      <button
        type="button"
        onClick={show}
        aria-label={label}
        className="group relative flex aspect-video w-full items-center justify-center overflow-hidden rounded-xl border border-av-border bg-gradient-to-br from-av-accent/15 to-av-accent/5 cursor-pointer sm:rounded-2xl"
      >
        <span className="absolute inset-0 bg-black/5 transition-colors group-hover:bg-black/15" />
        <span className="relative flex h-14 w-14 items-center justify-center rounded-full bg-av-accent text-white transition-transform duration-200 group-hover:scale-110 sm:h-20 sm:w-20">
          <Play weight="fill" className="h-6 w-6 sm:h-8 sm:w-8" />
        </span>
      </button>

      <dialog
        ref={dialogRef}
        className="lightbox-dialog max-h-[90vh] w-[94vw] max-w-[1280px] overflow-visible rounded-xl border-none bg-transparent p-0 outline-none"
        onClick={(e) => e.target === dialogRef.current && close()}
        onClose={() => setOpen(false)}
      >
        <div className="relative">
          <button
            type="button"
            className="absolute -top-11 right-0 flex h-9 w-9 items-center justify-center rounded-full text-white/80 transition-colors hover:text-white cursor-pointer"
            onClick={close}
            aria-label={closeLabel}
          >
            <X size={22} />
          </button>
          {open && (
            <Suspense fallback={<div className="aspect-video w-full rounded-xl bg-black" />}>
              <IntroPlayer lang={lang} />
            </Suspense>
          )}
        </div>
      </dialog>
    </>
  );
}
