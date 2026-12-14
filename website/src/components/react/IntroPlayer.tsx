import { useEffect, useRef } from 'react';
import { Player, type PlayerRef } from '@remotion/player';
import { Play } from '@phosphor-icons/react';
import { Intro, INTRO_FRAMES } from '../../../../intro-video/src/Intro';
import { FPS, HEIGHT, WIDTH } from '../../../../intro-video/src/theme';
import type { Lang } from '../../../../intro-video/src/strings';

const renderPoster = () => (
  <div className="av-promo-poster">
    <span className="av-promo-poster-btn" aria-hidden="true">
      <Play size={28} weight="fill" />
    </span>
  </div>
);

/** Plays the Remotion intro live; copy and voiceover follow `lang`. Loaded lazily by IntroVideo. */
export default function IntroPlayer({
  lang,
  autoPlay = true,
}: {
  lang: Lang;
  autoPlay?: boolean;
}) {
  const playerRef = useRef<PlayerRef>(null);

  // Modal open is a user gesture, though the lazy chunk may finish after it expires.
  // Try play() once; if the browser blocks audible autoplay, the poster stays visible.
  useEffect(() => {
    if (!autoPlay) return;
    const id = requestAnimationFrame(() => {
      try {
        playerRef.current?.play();
      } catch {
        /* autoplay blocked — poster remains */
      }
    });
    return () => cancelAnimationFrame(id);
  }, [autoPlay, lang]);

  return (
    <Player
      ref={playerRef}
      key={lang}
      component={Intro}
      inputProps={{ lang }}
      durationInFrames={INTRO_FRAMES}
      fps={FPS}
      compositionWidth={WIDTH}
      compositionHeight={HEIGHT}
      style={{ width: '100%', aspectRatio: '16 / 9' }}
      className="block rounded-xl bg-black"
      controls
      autoPlay={autoPlay}
      spaceKeyToPlayOrPause={autoPlay}
      renderPoster={renderPoster}
      showPosterWhenUnplayed
      showPosterWhenEnded
      moveToBeginningWhenEnded={false}
      acknowledgeRemotionLicense
    />
  );
}
