import { useEffect, useState } from 'react';
import { BookOpen, DownloadSimple, GithubLogo, List, Moon, Sun, X } from '@phosphor-icons/react';
import LanguageMenu from './LanguageMenu';
import { Logo } from './Logo';
import { REPO_URL } from '../../lib/downloads';
import type { HeaderMessages } from '../../i18n/messages';
import type { Locale } from '../../i18n/ui';
import type { LocalePaths } from '../../i18n/utils';

interface HeaderProps {
  m: HeaderMessages;
  lang: Locale;
  active?: 'home' | 'docs';
  homeUrl: string;
  docsUrl: string;
  localePaths: LocalePaths;
}

type Theme = 'light' | 'dark';

function useTheme(): [Theme, () => void] {
  const [theme, setTheme] = useState<Theme>('light');

  useEffect(() => {
    // BaseLayout's inline script has already resolved the stored or system theme.
    setTheme(document.documentElement.getAttribute('data-mode') === 'dark' ? 'dark' : 'light');
  }, []);

  const toggle = () => {
    const next = theme === 'light' ? 'dark' : 'light';
    setTheme(next);
    document.documentElement.setAttribute('data-mode', next);
    localStorage.setItem('theme', next);
  };

  return [theme, toggle];
}

const navLink = 'inline-flex items-center gap-1.5 text-sm text-av-text-2 transition-colors hover:text-av-text';
const iconButton =
  'inline-flex h-9 w-9 items-center justify-center rounded-full text-av-text-2 transition-colors hover:bg-av-bg-2 hover:text-av-text cursor-pointer';

export default function Header({ m, lang, active = 'home', homeUrl, docsUrl, localePaths }: HeaderProps) {
  const [menuOpen, setMenuOpen] = useState(false);
  const [theme, toggleTheme] = useTheme();
  const isDocs = active === 'docs';
  const downloadUrl = isDocs ? `${homeUrl}#download` : '#download';

  useEffect(() => {
    if (!menuOpen) return;
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && setMenuOpen(false);
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [menuOpen]);

  return (
    <header className="sticky top-0 z-50 border-b border-av-border bg-av-bg">
      <div className="relative h-14">
        {isDocs && (
          <div className="absolute inset-y-0 left-0 z-10 hidden w-64 items-center border-r border-av-border bg-av-bg-2 px-4 md:flex">
            <a href={docsUrl} className={navLink}>
              <BookOpen size={16} />
              {m.docs}
            </a>
          </div>
        )}
        <div
          className={`mx-auto flex h-full max-w-6xl items-center justify-between gap-3 pr-3 md:px-6 ${
            isDocs ? 'pl-14' : 'pl-4'
          }`}
        >
          <a href={homeUrl} className="flex shrink-0 items-center gap-2 text-av-text transition-opacity hover:opacity-80">
            <Logo size={20} />
            <span className="text-base font-semibold">Airvoice</span>
          </a>

          <div className="flex items-center gap-1 md:gap-2">
            <nav className="mr-2 hidden items-center gap-6 md:flex">
              {!isDocs && (
                <a href={docsUrl} className={navLink}>
                  {m.docs}
                </a>
              )}
              <a href={REPO_URL} target="_blank" rel="noopener noreferrer" className={navLink}>
                <GithubLogo size={16} />
                GitHub
              </a>
            </nav>
            <LanguageMenu lang={lang} label={m.language} localePaths={localePaths} />
            <button type="button" onClick={toggleTheme} className={iconButton} aria-label={m.toggleTheme} title={m.toggleTheme}>
              {theme === 'dark' ? <Sun size={18} /> : <Moon size={18} />}
            </button>
            <a href={downloadUrl} className="av-btn av-btn-primary av-btn-sm ml-1 hidden md:inline-flex">
              {m.download}
            </a>
            <button
              type="button"
              className={`${iconButton} md:hidden`}
              onClick={() => setMenuOpen(!menuOpen)}
              aria-label={m.menu}
              aria-expanded={menuOpen}
            >
              {menuOpen ? <X size={20} /> : <List size={20} />}
            </button>
          </div>
        </div>
      </div>

      {menuOpen && (
        <nav className="space-y-1 border-t border-av-border bg-av-bg px-4 py-3 md:hidden">
          <a href={docsUrl} className={`${navLink} h-11 w-full`} onClick={() => setMenuOpen(false)}>
            <BookOpen size={18} />
            {m.docs}
          </a>
          <a href={REPO_URL} target="_blank" rel="noopener noreferrer" className={`${navLink} h-11 w-full`}>
            <GithubLogo size={18} />
            GitHub
          </a>
          <a href={downloadUrl} className="av-btn av-btn-primary mt-2 w-full" onClick={() => setMenuOpen(false)}>
            <DownloadSimple size={18} weight="bold" />
            {m.download}
          </a>
        </nav>
      )}
    </header>
  );
}
