import { ArrowSquareOut, DeviceMobile, DownloadSimple } from '@phosphor-icons/react';
import type { Device } from '../../../lib/device';
import { ANDROID_APK_URL, IOS_TESTFLIGHT_URL } from '../../../lib/downloads';
import { AndroidIcon, AppleIcon } from '../../../lib/platform-icons';
import type { DownloadMessages } from '../../../i18n/messages';

interface MobileCardProps {
  m: DownloadMessages;
  device: Device;
  iosDocsUrl: string;
}

export default function MobileCard({ m, device, iosDocsUrl }: MobileCardProps) {
  // On a phone, only the visitor's own platform gets the primary button.
  const style = (platform: 'android' | 'ios') =>
    (platform === 'android' && device.kind === 'ios') || (platform === 'ios' && device.kind === 'android')
      ? 'av-btn-secondary'
      : 'av-btn-primary';

  return (
    <div className="av-card flex flex-col gap-6 p-5 sm:p-6">
      <div>
        <h3 className="flex items-center gap-2 text-base font-semibold text-av-text">
          <DeviceMobile size={20} />
          {m.mobile}
        </h3>
        <p className="mt-2 text-sm leading-relaxed text-av-text-2">{m.mobileDesc}</p>
      </div>

      <div className={`flex flex-col gap-3 border-t border-av-border pt-6 ${device.kind === 'ios' ? 'order-last' : ''}`}>
        <div>
          <h4 className="flex items-center gap-2 text-sm font-semibold text-av-text">
            <AndroidIcon size={16} />
            Android
          </h4>
          <p className="mt-1 text-sm text-av-text-2">{m.androidDesc}</p>
        </div>
        <div>
          <a href={ANDROID_APK_URL} className={`av-btn ${style('android')} w-full sm:w-auto`}>
            <DownloadSimple size={18} weight="bold" />
            {m.downloadApk}
          </a>
        </div>
      </div>

      <div className="flex flex-col gap-3 border-t border-av-border pt-6">
        <div>
          <h4 className="flex items-center gap-2 text-sm font-semibold text-av-text">
            <AppleIcon size={16} />
            iOS
          </h4>
          <p className="mt-1 text-sm text-av-text-2">{m.iosDesc}</p>
        </div>
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:gap-4">
          <a
            href={IOS_TESTFLIGHT_URL}
            target="_blank"
            rel="noopener noreferrer"
            className={`av-btn ${style('ios')} w-full sm:w-auto`}
          >
            {m.installIos}
            <ArrowSquareOut size={16} weight="bold" />
          </a>
          <a href={iosDocsUrl} className="text-center text-sm text-av-text-2 underline underline-offset-4 hover:text-av-text">
            {m.iosSource}
          </a>
        </div>
      </div>
    </div>
  );
}
