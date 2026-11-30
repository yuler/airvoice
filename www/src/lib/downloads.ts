export const APP_VERSION = __APP_VERSION__.trim();
const VERSION = APP_VERSION;
const HAS_RELEASE = VERSION.length > 0 && VERSION !== '0.0.0';
const TAG = `v${VERSION}`;
const BASE = `https://github.com/yuler/airvoice/releases/download/${TAG}`;
export const RELEASES = 'https://github.com/yuler/airvoice/releases/latest';
export const DESKTOP_INSTALL_SH_COMMAND =
  'curl -fsSL https://github.com/yuler/airvoice/releases/latest/download/install.sh | sh';
export const ANDROID_APK_URL = HAS_RELEASE
  ? `${BASE}/airvoice-android-${VERSION}.apk`
  : RELEASES;
export const REPO_URL = 'https://github.com/yuler/airvoice';

export interface DownloadUrls {
  cli: string;
  desktop: string;
  mobile: string;
}

export type MobilePlatform = 'android' | 'ios' | 'other';

export interface MobileDownloadInfo {
  platform: MobilePlatform;
  apkUrl: string;
  iosDocsPath: string;
}

function detectPlatform(): {
  isWindows: boolean;
  isMac: boolean;
  isLinux: boolean;
  isAndroid: boolean;
  isIOS: boolean;
  isARM: boolean;
} {
  if (typeof navigator === 'undefined') {
    return {
      isWindows: false,
      isMac: false,
      isLinux: false,
      isAndroid: false,
      isIOS: false,
      isARM: false,
    };
  }

  const ua = navigator.userAgent;
  const platform = (navigator as Navigator & { userAgentData?: { platform: string } })
    .userAgentData?.platform ?? navigator.platform ?? '';

  return {
    isWindows: /Win/i.test(platform) || /Windows/i.test(ua),
    isMac: /Mac/i.test(platform) || /Macintosh/i.test(ua),
    isLinux: /Linux/i.test(platform) && !/Android/i.test(ua),
    isAndroid: /Android/i.test(ua),
    isIOS: /iPhone|iPad|iPod/i.test(ua),
    isARM: /arm64|aarch64/i.test(platform) || /arm64/i.test(ua),
  };
}

export function getMobilePlatform(): MobilePlatform {
  const { isAndroid, isIOS } = detectPlatform();
  if (isAndroid) return 'android';
  if (isIOS) return 'ios';
  return 'other';
}

export function getMobileDownloadInfo(iosDocsUrl: string): MobileDownloadInfo {
  return {
    platform: getMobilePlatform(),
    apkUrl: ANDROID_APK_URL,
    iosDocsPath: iosDocsUrl,
  };
}

export type DesktopOS = 'windows' | 'macos' | 'linux';

export function getDesktopOS(): DesktopOS {
  const { isWindows, isMac, isLinux } = detectPlatform();
  if (isMac) return 'macos';
  if (isLinux) return 'linux';
  return 'windows'; // Default to Windows
}

export function getDesktopDownloadUrl(os: DesktopOS): string {
  if (!HAS_RELEASE) return RELEASES;
  switch (os) {
    case 'macos':
      return `${BASE}/airvoice-${VERSION}.dmg`;
    case 'linux':
      return `${BASE}/airvoice_${VERSION}_amd64.deb`;
    default:
      return `${BASE}/airvoice-setup-${VERSION}-amd64.exe`;
  }
}

export function getDownloadUrls(iosDocsUrl = 'docs/quick-start/#ios'): DownloadUrls {
  const { isWindows, isMac, isLinux, isAndroid, isIOS, isARM } = detectPlatform();

  let cli = RELEASES;
  let desktop = HAS_RELEASE
    ? `${BASE}/airvoice-setup-${VERSION}-amd64.exe`
    : RELEASES; // Default to Windows installer
  let mobile = RELEASES;

  if (HAS_RELEASE) {
    if (isWindows) {
      cli = `${BASE}/airvoice-cli-windows-amd64.exe`;
      desktop = `${BASE}/airvoice-setup-${VERSION}-amd64.exe`;
    } else if (isMac) {
      cli = isARM
        ? `${BASE}/airvoice-cli-darwin-arm64`
        : `${BASE}/airvoice-cli-darwin-amd64`;
      desktop = `${BASE}/airvoice-${VERSION}.dmg`;
    } else if (isLinux) {
      cli = `${BASE}/airvoice-cli-linux-amd64`;
      desktop = isARM
        ? `${BASE}/airvoice_${VERSION}_arm64.deb`
        : `${BASE}/airvoice_${VERSION}_amd64.deb`;
    }
  }

  if (isAndroid) {
    mobile = ANDROID_APK_URL;
  } else if (isIOS) {
    mobile = iosDocsUrl;
  }

  return { cli, desktop, mobile };
}
