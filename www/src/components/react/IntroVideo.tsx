import { useRef } from 'react';
import { Play, X } from '@phosphor-icons/react';

interface IntroVideoProps {
  label: string;
  closeLabel: string;
}

const asset = (name: string) => `${import.meta.env.BASE_URL || '/'}${name}`.replace(/\/+/g, '/');

/** Poster that opens the intro video in a modal dialog. */
export default function IntroVideo({ label, closeLabel }: IntroVideoProps) {
  const dialogRef = useRef<HTMLDialogElement>(null);
  const videoRef = useRef<HTMLVideoElement>(null);

  const open = () => {
    dialogRef.current?.showModal();
    videoRef.current?.play();
  };
  const close = () => dialogRef.current?.close();

  return (
    <>
      <button
        type="button"
        onClick={open}
        aria-label={label}
        className="group relative block w-full overflow-hidden rounded-xl border border-av-border bg-black cursor-pointer sm:rounded-2xl"
      >
        <img
          src={asset('intro-poster.jpg')}
          alt=""
          width={1280}
          height={720}
          className="block aspect-video h-auto w-full object-cover"
        />
        <span className="absolute inset-0 bg-black/20 transition-colors group-hover:bg-black/35" />
        <span className="absolute left-1/2 top-1/2 flex h-14 w-14 -translate-x-1/2 -translate-y-1/2 items-center justify-center rounded-full bg-av-accent text-white transition-transform duration-200 group-hover:scale-110 sm:h-20 sm:w-20">
          <Play weight="fill" className="h-6 w-6 sm:h-8 sm:w-8" />
        </span>
      </button>

      <dialog
        ref={dialogRef}
        className="lightbox-dialog max-h-[90vh] max-w-[94vw] overflow-visible rounded-xl border-none bg-transparent p-0 outline-none"
        onClick={(e) => e.target === dialogRef.current && close()}
        onClose={() => videoRef.current?.pause()}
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
          <video
            ref={videoRef}
            src={asset('intro.mp4')}
            poster={asset('intro-poster.jpg')}
            className="block max-h-[80vh] w-[94vw] max-w-[1280px] rounded-xl bg-black"
            controls
            playsInline
            preload="none"
          />
        </div>
      </dialog>
    </>
  );
}
