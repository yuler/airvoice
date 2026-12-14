import { useEffect, useRef, useState } from 'react';
import { CaretDown, Check, Globe } from '@phosphor-icons/react';
import { languages, locales } from '../../i18n/ui';
import type { Locale } from '../../i18n/ui';
import type { LocalePaths } from '../../i18n/utils';

interface LanguageMenuProps {
  lang: Locale;
  label: string;
  localePaths: LocalePaths;
}

export default function LanguageMenu({ lang, label, localePaths }: LanguageMenuProps) {
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const onPointer = (e: MouseEvent) => {
      if (!rootRef.current?.contains(e.target as Node)) setOpen(false);
    };
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && setOpen(false);
    document.addEventListener('mousedown', onPointer);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('mousedown', onPointer);
      document.removeEventListener('keydown', onKey);
    };
  }, [open]);

  return (
    <div ref={rootRef} className="relative">
      <button
        type="button"
        onClick={() => setOpen(!open)}
        aria-label={label}
        aria-haspopup="true"
        aria-expanded={open}
        className="inline-flex h-9 items-center gap-1.5 rounded-full px-2.5 text-sm text-av-text-2 transition-colors hover:bg-av-bg-2 hover:text-av-text cursor-pointer"
      >
        <Globe size={18} />
        <span className="hidden sm:inline">{languages[lang]}</span>
        <CaretDown size={12} weight="bold" />
      </button>
      {open && (
        <ul className="absolute right-0 top-full z-50 mt-2 w-40 rounded-xl border border-av-border bg-av-bg p-1">
          {locales.map((locale) => {
            const current = locale === lang;
            return (
              <li key={locale}>
                <a
                  href={localePaths[locale]}
                  lang={locale}
                  hrefLang={locale}
                  aria-current={current ? 'page' : undefined}
                  className={`flex h-10 items-center justify-between rounded-md px-3 text-sm transition-colors hover:bg-av-bg-2 ${
                    current ? 'font-medium text-av-text' : 'text-av-text-2'
                  }`}
                >
                  {languages[locale]}
                  {current && <Check size={14} weight="bold" className="text-av-accent" />}
                </a>
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
}
