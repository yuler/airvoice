import { useEffect, useState } from 'react';
import { Desktop, DownloadSimple, Link } from '@phosphor-icons/react';
import { Command, CopyIcon, Segmented, useCopy } from './controls';
import { isPhone, type Arch, type Device } from '../../../lib/device';
import {
  ARCHES,
  CLI_INSTALL_COMMAND,
  CLI_WINDOWS_URL,
  DESKTOP_INSTALL_COMMAND,
  DESKTOP_OSES,
  HAS_RELEASE,
  LINUX_FORMATS,
  SITE_URL,
  desktopDownloadUrl,
  type DesktopOS,
  type LinuxFormat,
} from '../../../lib/downloads';
import { LinuxIcon, MacOSIcon, WindowsIcon } from '../../../lib/platform-icons';
import type { DownloadMessages } from '../../../i18n/messages';

const OS_LABELS: Record<DesktopOS, string> = { macos: 'macOS', windows: 'Windows', linux: 'Linux' };
const OS_ICONS: Record<DesktopOS, typeof MacOSIcon> = { macos: MacOSIcon, windows: WindowsIcon, linux: LinuxIcon };
const ARCH_LABELS: Record<Arch, string> = { amd64: 'x64', arm64: 'ARM64' };

function fileName(url: string): string | null {
  return HAS_RELEASE ? url.slice(url.lastIndexOf('/') + 1) : null;
}

interface PcCardProps {
  m: DownloadMessages;
  device: Device;
}

export default function PcCard({ m, device }: PcCardProps) {
  const [os, setOs] = useState<DesktopOS>('windows');
  const [format, setFormat] = useState<LinuxFormat>('deb');
  const [arch, setArch] = useState<Arch>('amd64');
  const [linkCopied, copyLink] = useCopy();
  const onPhone = isPhone(device);

  useEffect(() => {
    if (device.kind === 'macos' || device.kind === 'windows' || device.kind === 'linux') setOs(device.kind);
    setArch(device.arch);
  }, [device]);

  const desktopUrl = desktopDownloadUrl({ os, format, arch });
  const desktopFile = fileName(desktopUrl);
  const desktopLabel = { macos: m.downloadMacos, windows: m.downloadWindows, linux: m.downloadLinux }[os];
  const usesScript = os !== 'windows';
  // On a phone the installers are only a reference, so the phone card keeps the primary buttons.
  const buttonStyle = onPhone ? 'av-btn-secondary' : 'av-btn-primary';

  return (
    <div className="av-card flex flex-col gap-6 p-5 sm:p-6">
      <h3 className="flex items-center gap-2 text-base font-semibold text-av-text">
        <Desktop size={20} />
        {m.pc}
      </h3>

      {onPhone && (
        <div className="flex flex-col gap-3 rounded-xl border border-av-border bg-av-bg-2 p-3 text-sm text-av-text-2">
          {m.onPhoneHint}
          <button
            type="button"
            className="av-btn av-btn-secondary w-full"
            onClick={() => copyLink(`${SITE_URL}${window.location.pathname}#download`)}
          >
            {linkCopied ? <CopyIcon copied /> : <Link size={16} weight="bold" />}
            {linkCopied ? m.copied : m.copyLink}
          </button>
        </div>
      )}

      <Segmented
        fill
        label={m.osTabs}
        value={os}
        onChange={setOs}
        options={DESKTOP_OSES.map((value) => {
          const Icon = OS_ICONS[value];
          return { value, label: <><Icon size={16} />{OS_LABELS[value]}</> };
        })}
      />

      <div className="flex flex-col gap-3">
        <div>
          <h4 className="text-sm font-semibold text-av-text">{m.desktopApp}</h4>
          <p className="mt-1 text-sm text-av-text-2">{m.desktopDesc}</p>
        </div>
        {os === 'linux' && (
          <div className="flex flex-wrap gap-2">
            <Segmented
              label={m.format}
              value={format}
              onChange={setFormat}
              options={LINUX_FORMATS.map((value) => ({ value, label: `.${value}` }))}
            />
            <Segmented
              label={m.arch}
              value={arch}
              onChange={setArch}
              options={ARCHES.map((value) => ({ value, label: ARCH_LABELS[value] }))}
            />
          </div>
        )}
        <div>
          <a href={desktopUrl} className={`av-btn ${buttonStyle} w-full sm:w-auto`}>
            <DownloadSimple size={18} weight="bold" />
            {desktopLabel}
          </a>
          {desktopFile && <p className="mt-2 break-all font-mono text-xs text-av-muted">{desktopFile}</p>}
        </div>
        {usesScript && (
          <>
            <Command command={DESKTOP_INSTALL_COMMAND} copyLabel={m.copy} copiedLabel={m.copied} />
            {os === 'macos' && <p className="text-xs leading-relaxed text-av-text-2">{m.macosHint}</p>}
          </>
        )}
      </div>

      <div className="flex flex-col gap-3 border-t border-av-border pt-6">
        <div>
          <h4 className="text-sm font-semibold text-av-text">{m.cli}</h4>
          <p className="mt-1 text-sm text-av-text-2">{m.cliDesc}</p>
        </div>
        {usesScript ? (
          <Command command={CLI_INSTALL_COMMAND} copyLabel={m.copy} copiedLabel={m.copied} />
        ) : (
          <div>
            <a href={CLI_WINDOWS_URL} className="av-btn av-btn-secondary w-full sm:w-auto">
              <DownloadSimple size={18} weight="bold" />
              {m.downloadCliWindows}
            </a>
          </div>
        )}
      </div>
    </div>
  );
}
