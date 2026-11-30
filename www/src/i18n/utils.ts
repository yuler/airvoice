import { ui, defaultLang, showDefaultLang, locales } from './ui';
import type { Locale, UiKey } from './ui';

export type { Locale, UiKey };

export function useTranslations(lang: Locale) {
  return function t(key: UiKey): string {
    return ui[lang][key] ?? ui[defaultLang][key];
  };
}

export type Translator = ReturnType<typeof useTranslations>;

/** Build a locale-aware path. Default locale has no URL prefix when showDefaultLang is false. */
export function useTranslatedPath(lang: Locale) {
  return function translatePath(path: string, locale: Locale = lang): string {
    const normalized = path.startsWith('/') ? path : `/${path}`;
    const withTrailing = normalized.endsWith('/') ? normalized : `${normalized}/`;
    if (!showDefaultLang && locale === defaultLang) {
      return withTrailing.replace(/\/+/g, '/');
    }
    return `/${locale}${withTrailing}`.replace(/\/+/g, '/');
  };
}

/** Strip locale prefix from pathname, returning path without locale (e.g. /docs/foo/). */
export function stripLocaleFromPath(pathname: string): string {
  const parts = pathname.split('/').filter(Boolean);
  if (parts.length > 0 && parts[0] in ui && parts[0] !== defaultLang) {
    parts.shift();
  }
  return parts.length > 0 ? `/${parts.join('/')}/` : '/';
}

export type LocalePaths = Record<Locale, string>;

/** Path to the current page in every locale (for the language menu and hreflang links). */
export function getLocalePaths(currentPath: string): LocalePaths {
  const subPath = stripLocaleFromPath(currentPath);
  const translate = useTranslatedPath(defaultLang);
  return Object.fromEntries(
    locales.map((locale) => [locale, translate(subPath, locale)]),
  ) as LocalePaths;
}
