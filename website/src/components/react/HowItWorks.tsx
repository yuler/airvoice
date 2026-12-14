import HowItWorksDiagram from './HowItWorksDiagram';
import type { HowItWorksMessages } from '../../i18n/messages';

interface HowItWorksProps {
  m: HowItWorksMessages;
  relayDocsUrl: string;
}

export default function HowItWorks({ m, relayDocsUrl }: HowItWorksProps) {
  return (
    <section className="border-b border-av-border bg-av-bg-2">
      <div className="mx-auto max-w-6xl px-4 py-14 md:px-6 md:py-20">
        <div className="mx-auto mb-8 max-w-2xl text-center md:mb-12">
          <h2 className="av-h2">{m.title}</h2>
          <p className="mt-3 text-base leading-relaxed text-av-text-2">{m.subtitle}</p>
        </div>

        <div className="av-card px-3 py-6 sm:px-4 sm:py-8 md:px-8 md:py-10">
          <HowItWorksDiagram labels={m.diagram} />
          <div className="mt-6 flex justify-center">
            <a
              href={`${relayDocsUrl}#${m.selfHostAnchor}`}
              className="text-sm font-medium text-av-text-2 transition-colors hover:text-av-text"
            >
              {m.selfHost} →
            </a>
          </div>
        </div>

        <ol className="mt-4 grid grid-cols-1 gap-4 md:mt-6 md:grid-cols-3 md:gap-6">
          {m.steps.map((step, index) => (
            <li key={step.title} className="av-card flex gap-4 p-5">
              <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-av-border font-mono text-sm font-semibold text-av-text">
                {index + 1}
              </span>
              <div>
                <h3 className="text-base font-semibold text-av-text">{step.title}</h3>
                <p className="mt-1 text-sm leading-relaxed text-av-text-2">{step.desc}</p>
              </div>
            </li>
          ))}
        </ol>
      </div>
    </section>
  );
}
