import { useCallback, useEffect, useState } from 'react';
import { ArrowDown, Check, DownloadSimple, Play } from '@phosphor-icons/react';
import IntroVideo from './IntroVideo';
import { HeroIntro } from './hero/HeroIntro';
import './hero/hero-intro.css';
import { isPhone, useDevice, type Device } from '../../lib/device';
import {
  ANDROID_APK_URL,
  APP_VERSION,
  HAS_RELEASE,
  IOS_TESTFLIGHT_URL,
  desktopDownloadUrl,
} from '../../lib/downloads';
import type { HeroMessages } from '../../i18n/messages';
import type { Lang } from '../../../../intro-video/src/strings';

interface HeroProps {
  m: HeroMessages;
  docsUrl: string;
  lang: Lang;
}

interface Cta {
  label: string;
  href: string;
  external?: boolean;
}

/** The main button installs for the visitor's device; until detection runs it scrolls to downloads. */
function primaryCta(device: Device, m: HeroMessages): Cta {
  switch (device.kind) {
    case 'ios':
      return { label: m.installIos, href: IOS_TESTFLIGHT_URL, external: true };
    case 'android':
      return { label: m.downloadAndroid, href: ANDROID_APK_URL };
    case 'macos':
      return { label: m.downloadMacos, href: desktopDownloadUrl({ os: 'macos' }) };
    case 'windows':
      return { label: m.downloadWindows, href: desktopDownloadUrl({ os: 'windows' }) };
    case 'linux':
      return { label: m.downloadLinux, href: desktopDownloadUrl({ os: 'linux', arch: device.arch }) };
    default:
      return { label: m.download, href: '#download' };
  }
}

function secondaryCta(device: Device, m: HeroMessages, docsUrl: string): Cta {
  if (device.kind === 'unknown') return { label: m.docs, href: docsUrl };
  return { label: isPhone(device) ? m.pcAlsoNeeded : m.allPlatforms, href: '#download' };
}

export default function Hero({ m, docsUrl, lang }: HeroProps) {
  const device = useDevice();
  const primary = primaryCta(device, m);
  const secondary = secondaryCta(device, m, docsUrl);
  const [videoOpen, setVideoOpen] = useState(false);

  const openVideo = useCallback(() => setVideoOpen(true), []);
  const closeVideo = useCallback(() => setVideoOpen(false), []);

  // Open the video modal when navigating to #video.
  useEffect(() => {
    const sync = () => {
      if (window.location.hash === '#video') setVideoOpen(true);
    };
    sync();
    window.addEventListener('hashchange', sync);
    return () => window.removeEventListener('hashchange', sync);
  }, []);

  return (
    <section className="border-b border-av-border">
      <div className="mx-auto max-w-6xl px-4 pb-14 pt-10 md:px-6 md:pb-20 md:pt-16">
        <div className="av-hero-grid">
          <div className="av-hero-copy">
            <span className="inline-flex items-center gap-2 rounded-full border border-av-border px-3 py-1 text-xs font-medium text-av-text-2">
              <span className="font-semibold tracking-wider text-av-text">ALPHA</span>
              {HAS_RELEASE && <span className="font-mono">v{APP_VERSION}</span>}
            </span>

            <h1 className="mt-5 text-balance text-4xl font-bold leading-[1.1] tracking-[-0.04em] text-av-text sm:text-5xl">
              {m.title}
            </h1>
            <p className="mt-4 max-w-xl text-pretty text-base leading-relaxed text-av-text-2 md:text-lg">
              {m.subtitle}
            </p>

            <div className="mt-7 flex w-full flex-col items-stretch gap-3 sm:w-auto sm:flex-row sm:items-center">
              <a
                href={primary.href}
                className="av-btn av-btn-primary av-btn-lg"
                {...(primary.external ? { target: '_blank', rel: 'noopener noreferrer' } : {})}
              >
                <DownloadSimple size={18} weight="bold" />
                {primary.label}
              </a>
              <a href={secondary.href} className="av-btn av-btn-secondary av-btn-lg">
                {secondary.label}
                {secondary.href.startsWith('#') && <ArrowDown size={16} weight="bold" />}
              </a>
            </div>

            <button type="button" className="av-cta-video" onClick={openVideo}>
              <span className="av-cta-video-play" aria-hidden="true">
                <Play size={11} weight="fill" />
              </span>
              {m.watch}
            </button>

            <ul className="mt-5 flex flex-wrap items-center gap-x-5 gap-y-2 text-sm text-av-text-2">
              {m.points.map((point) => (
                <li key={point} className="inline-flex items-center gap-1.5">
                  <Check size={14} weight="bold" className="text-av-muted" />
                  {point}
                </li>
              ))}
            </ul>
          </div>

          <HeroIntro copy={m.demo} />
        </div>
      </div>

      <IntroVideo
        lang={lang}
        open={videoOpen}
        onClose={closeVideo}
        title={m.videoTitle}
        closeLabel={m.closeVideo}
        loadingLabel={m.videoLoading}
      />
    </section>
  );
}
