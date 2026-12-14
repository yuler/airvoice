// Direct download links for the latest release. Device detection lives in ./device.ts.
import type { Arch } from './device';

export const APP_VERSION = __APP_VERSION__.trim();
export const HAS_RELEASE = APP_VERSION.length > 0 && APP_VERSION !== '0.0.0';

export const SITE_URL = 'https://airvoice.yuler.cc';
export const REPO_URL = 'https://github.com/yuler/airvoice';
export const RELEASES_URL = `${REPO_URL}/releases`;
/** Public TestFlight invite for the iOS app (External beta group). */
export const IOS_TESTFLIGHT_URL = 'https://testflight.apple.com/join/BUEW184x';

export const CLI_INSTALL_COMMAND = `curl -fsSL ${SITE_URL}/install.sh | sh`;
export const DESKTOP_INSTALL_COMMAND = `curl -fsSL ${REPO_URL}/releases/latest/download/install.sh | sh`;

/** Link straight to a release file; falls back to the release page for untagged dev builds. */
function asset(name: string): string {
  return HAS_RELEASE
    ? `${RELEASES_URL}/download/v${APP_VERSION}/${name}`
    : `${RELEASES_URL}/latest`;
}

export type DesktopOS = 'macos' | 'windows' | 'linux';
export type LinuxFormat = 'deb' | 'rpm' | 'tar.gz';

export const DESKTOP_OSES: DesktopOS[] = ['macos', 'windows', 'linux'];
export const LINUX_FORMATS: LinuxFormat[] = ['deb', 'rpm', 'tar.gz'];
export const ARCHES: Arch[] = ['amd64', 'arm64'];

function linuxDesktopFile(format: LinuxFormat, arch: Arch): string {
  switch (format) {
    case 'rpm':
      return `airvoice-${APP_VERSION}-1.${arch === 'arm64' ? 'aarch64' : 'x86_64'}.rpm`;
    case 'tar.gz':
      return `airvoice-${APP_VERSION}-linux-${arch}.tar.gz`;
    default:
      return `airvoice_${APP_VERSION}_${arch}.deb`;
  }
}

export interface DesktopChoice {
  os: DesktopOS;
  format?: LinuxFormat;
  arch?: Arch;
}

export function desktopDownloadUrl({ os, format = 'deb', arch = 'amd64' }: DesktopChoice): string {
  switch (os) {
    case 'macos':
      return asset(`airvoice-${APP_VERSION}.dmg`);
    case 'linux':
      return asset(linuxDesktopFile(format, arch));
    default:
      return asset(`airvoice-setup-${APP_VERSION}-amd64.exe`);
  }
}

/** macOS and Linux install the CLI with CLI_INSTALL_COMMAND; Windows downloads the binary. */
export const CLI_WINDOWS_URL = asset('airvoice-cli-windows-amd64.exe');
export const ANDROID_APK_URL = asset(`airvoice-android-${APP_VERSION}.apk`);
