import { useEffect, useState } from 'react';

export type DeviceKind = 'ios' | 'android' | 'macos' | 'windows' | 'linux' | 'unknown';
export type Arch = 'amd64' | 'arm64';

export interface Device {
  kind: DeviceKind;
  arch: Arch;
}

export const UNKNOWN_DEVICE: Device = { kind: 'unknown', arch: 'amd64' };

export function isPhone(device: Device): boolean {
  return device.kind === 'ios' || device.kind === 'android';
}

export function detectDevice(): Device {
  if (typeof navigator === 'undefined') return UNKNOWN_DEVICE;

  const ua = navigator.userAgent;
  const platform =
    (navigator as Navigator & { userAgentData?: { platform: string } }).userAgentData?.platform ??
    navigator.platform ??
    '';
  const arch: Arch = /arm64|aarch64|armv8/i.test(`${platform} ${ua}`) ? 'arm64' : 'amd64';
  const isMac = /Mac/i.test(platform) || /Macintosh/i.test(ua);

  let kind: DeviceKind = 'unknown';
  // iPadOS Safari reports itself as a Mac; touch points tell them apart.
  if (/iPhone|iPad|iPod/i.test(ua) || (isMac && navigator.maxTouchPoints > 1)) kind = 'ios';
  else if (/Android/i.test(ua)) kind = 'android';
  else if (isMac) kind = 'macos';
  else if (/Win/i.test(platform) || /Windows/i.test(ua)) kind = 'windows';
  else if (/Linux/i.test(platform) || /Linux/i.test(ua)) kind = 'linux';

  return { kind, arch };
}

/** Resolves after mount so server-rendered HTML and the first client render match. */
export function useDevice(): Device {
  const [device, setDevice] = useState<Device>(UNKNOWN_DEVICE);
  useEffect(() => setDevice(detectDevice()), []);
  return device;
}
