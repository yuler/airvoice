import { Logo } from './Logo';
import { REPO_URL, RELEASES_URL } from '../../lib/downloads';
import type { FooterMessages } from '../../i18n/messages';

interface FooterProps {
  m: FooterMessages;
  paths: {
    home: string;
    docs: string;
    quickStart: string;
    architecture: string;
    privacy: string;
    terms: string;
    support: string;
  };
}

interface FooterLink {
  href: string;
  label: string;
  external?: boolean;
}

function LinkColumn({ title, links }: { title: string; links: FooterLink[] }) {
  return (
    <div>
      <h4 className="mb-3 text-xs font-semibold uppercase tracking-[0.08em] text-av-muted">{title}</h4>
      <ul>
        {links.map((link) => (
          <li key={link.label}>
            <a
              href={link.href}
              className="inline-flex min-h-9 items-center text-sm text-av-text-2 transition-colors hover:text-av-text"
              {...(link.external ? { target: '_blank', rel: 'noopener noreferrer' } : {})}
            >
              {link.label}
            </a>
          </li>
        ))}
      </ul>
    </div>
  );
}

export default function Footer({ m, paths }: FooterProps) {
  const product: FooterLink[] = [
    { href: `${paths.home}#download`, label: m.downloadPc },
    { href: `${paths.home}#download`, label: m.downloadMobile },
    { href: RELEASES_URL, label: m.releases, external: true },
  ];
  const resources: FooterLink[] = [
    { href: paths.docs, label: m.documentation },
    { href: paths.quickStart, label: m.quickStart },
    { href: paths.architecture, label: m.architecture },
    { href: REPO_URL, label: 'GitHub', external: true },
  ];
  const legal: FooterLink[] = [
    { href: paths.support, label: m.support },
    { href: paths.privacy, label: m.privacy },
    { href: paths.terms, label: m.terms },
  ];

  return (
    <footer className="bg-av-bg">
      <div className="mx-auto grid max-w-6xl grid-cols-2 gap-x-6 gap-y-10 px-4 py-12 md:grid-cols-5 md:px-6">
        <div className="order-last col-span-2 md:order-none">
          <div className="flex items-center gap-2 text-av-text">
            <Logo size={18} />
            <span className="text-sm font-semibold">Airvoice</span>
          </div>
          <p className="mt-3 max-w-xs text-sm leading-relaxed text-av-text-2">{m.tagline}</p>
          <p className="mt-4 text-xs text-av-muted">
            © {new Date().getFullYear()} Airvoice. {m.rights}
          </p>
        </div>
        <LinkColumn title={m.product} links={product} />
        <LinkColumn title={m.resources} links={resources} />
        <LinkColumn title={m.legal} links={legal} />
      </div>
    </footer>
  );
}
