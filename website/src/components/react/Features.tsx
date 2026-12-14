import { Desktop, Lightning, LockSimple, QrCode, TerminalWindow } from '@phosphor-icons/react/ssr';
import type { FeaturesMessages } from '../../i18n/messages';

interface FeaturesProps {
  m: FeaturesMessages;
}

export default function Features({ m }: FeaturesProps) {
  // Two wide cards on the first row, three on the second (6-column grid on large screens).
  const features = [
    { Icon: QrCode, span: 'lg:col-span-3', ...m.pairing },
    { Icon: Lightning, span: 'lg:col-span-3', ...m.sync },
    { Icon: LockSimple, span: 'lg:col-span-2', ...m.secure },
    { Icon: TerminalWindow, span: 'lg:col-span-2', ...m.cli },
    { Icon: Desktop, span: 'sm:col-span-2 lg:col-span-2', ...m.desktop },
  ];

  return (
    <section className="border-b border-av-border bg-av-bg-2">
      <div className="mx-auto max-w-6xl px-4 py-14 md:px-6 md:py-20">
        <h2 className="av-h2 mb-8 text-center md:mb-12">{m.title}</h2>
        <ul className="grid grid-cols-1 gap-4 sm:grid-cols-2 md:gap-6 lg:grid-cols-6">
          {features.map(({ Icon, span, title, desc }) => (
            <li key={title} className={`av-card p-5 sm:p-6 ${span}`}>
              <span className="inline-flex h-10 w-10 items-center justify-center rounded-xl border border-av-border bg-av-bg-2 text-av-text">
                <Icon size={20} />
              </span>
              <h3 className="mt-4 text-base font-semibold text-av-text">{title}</h3>
              <p className="mt-1 text-sm leading-relaxed text-av-text-2">{desc}</p>
            </li>
          ))}
        </ul>
      </div>
    </section>
  );
}
