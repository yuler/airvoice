import { createContext, useContext } from 'react';
import { copies, type Lang } from './strings';

const LangContext = createContext<Lang>('en');

export const LangProvider = LangContext.Provider;
export const useLang = () => useContext(LangContext);
export const useCopy = () => copies[useLang()];

/** Splits text into animatable parts: words for spaced languages, Intl segments for CJK. */
export const splitText = (text: string, lang: Lang): [string[], string] =>
  text.includes(' ')
    ? [text.split(' '), ' ']
    : [Array.from(new Intl.Segmenter(lang, { granularity: 'word' }).segment(text), (part) => part.segment), ''];
