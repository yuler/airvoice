import MobileCard from './download/MobileCard';
import PcCard from './download/PcCard';
import { isPhone, useDevice } from '../../lib/device';
import { APP_VERSION, HAS_RELEASE } from '../../lib/downloads';
import type { DownloadMessages } from '../../i18n/messages';

interface DownloadProps {
  m: DownloadMessages;
  iosDocsUrl: string;
}

export default function Download({ m, iosDocsUrl }: DownloadProps) {
  const device = useDevice();

  return (
    <section id="download" className="scroll-mt-14 border-b border-av-border">
      <div className="mx-auto max-w-6xl px-4 py-14 md:px-6 md:py-20">
        <div className="mb-8 text-center md:mb-12">
          <h2 className="av-h2">{m.title}</h2>
          <p className="mt-3 text-base text-av-text-2">{m.subtitle}</p>
          {HAS_RELEASE && (
            <p className="mt-2 text-sm text-av-muted">
              {m.latest} <span className="font-mono">v{APP_VERSION}</span>
            </p>
          )}
        </div>
        <div className="mx-auto grid max-w-5xl grid-cols-1 items-start gap-4 md:grid-cols-2 md:gap-6">
          <PcCard m={m} device={device} />
          {/* Phone visitors see their own app first. */}
          <div className={isPhone(device) ? 'order-first' : ''}>
            <MobileCard m={m} device={device} iosDocsUrl={iosDocsUrl} />
          </div>
        </div>
      </div>
    </section>
  );
}
