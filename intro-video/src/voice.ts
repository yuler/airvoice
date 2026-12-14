import clips from '../../website/public/voice/voice.json';
import type { Lang } from './strings';

/** Length in seconds of each language's cloned voice line (written by `npm run voice`). */
export const voiceSeconds: Record<Lang, number> = clips;
