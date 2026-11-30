// Strings live in ./locales/<lang>.ts; zh is the source of truth for keys.
import { zh } from './locales/zh';
import { en } from './locales/en';
import { ja } from './locales/ja';

export type { UiKey } from './locales/zh';

export const languages = {
  zh: '中文',
  en: 'English',
  ja: '日本語',
} as const;

export type Locale = keyof typeof languages;

export const locales = Object.keys(languages) as Locale[];
export const defaultLang: Locale = 'zh';
export const showDefaultLang = false;

export const ui = { zh, en, ja };
