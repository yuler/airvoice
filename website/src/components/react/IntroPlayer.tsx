import { Player } from '@remotion/player';
import { Intro, INTRO_FRAMES } from '../../../../intro-video/src/Intro';
import { FPS, HEIGHT, WIDTH } from '../../../../intro-video/src/theme';
import type { Lang } from '../../../../intro-video/src/strings';

/** Plays the Remotion intro live; copy and voiceover follow `lang`. Loaded lazily by IntroVideo. */
export default function IntroPlayer({ lang }: { lang: Lang }) {
  return (
    <Player
      component={Intro}
      inputProps={{ lang }}
      durationInFrames={INTRO_FRAMES}
      fps={FPS}
      compositionWidth={WIDTH}
      compositionHeight={HEIGHT}
      style={{ width: '100%', aspectRatio: '16 / 9' }}
      className="block rounded-xl bg-black"
      controls
      autoPlay
      acknowledgeRemotionLicense
    />
  );
}
