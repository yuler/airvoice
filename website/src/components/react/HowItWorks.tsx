import HowItWorksDiagram, { Signal } from './HowItWorksDiagram';
import type { HowItWorksMessages } from '../../i18n/messages';
import './how-it-works-diagram.css';

interface HowItWorksProps {
  m: HowItWorksMessages;
  relayDocsUrl: string;
}

export default function HowItWorks({ m, relayDocsUrl }: HowItWorksProps) {
  const { diagram } = m;
  return (
    <section className="hiw border-b border-av-border bg-av-bg-2 text-center">
      <div className="mx-auto max-w-6xl px-4 py-14 md:px-6 md:py-20">
        <h2 className="av-h2" id="hiw-title">{m.title}</h2>
        <p className="mt-3 text-balance text-av-text-2">{m.subtitle}</p>

        <fieldset className="hiw-switch" aria-labelledby="hiw-title">
          {(['lan', 'relay'] as const).map(mode => (
            <label key={mode}>
              <input className="sr-only" type="radio" name="connection" value={mode}
                defaultChecked={mode === 'lan'} aria-describedby={`hiw-${mode}`} />
              <Signal relay={mode === 'relay'} />
              {diagram[mode]}
            </label>
          ))}
        </fieldset>

        <HowItWorksDiagram sampleText={diagram.sampleText} />
        <div className="mx-auto min-h-20 max-w-xl text-balance text-sm leading-6 text-av-text-2 sm:min-h-16">
          <p id="hiw-lan">{diagram.lanDesc}</p>
          <p id="hiw-relay" className="hiw-relay">
            {diagram.relayDesc}{' '}
            <a className="inline-block font-medium text-av-text hover:underline"
              href={`${relayDocsUrl}#${m.selfHostAnchor}`}>{m.selfHost} →</a>
          </p>
        </div>

        <ol className="hiw-steps">
          {m.steps.map((step, index) => (
            <li key={step}>
              <span className="mr-2 font-mono text-xs text-av-text-2">0{index + 1}</span>
              {step}
            </li>
          ))}
        </ol>
      </div>
    </section>
  );
}
