/**
 * Deterministic 5-act timeline and camera choreography for the Hero demo.
 * Acts:
 *   0. Open Mac wide window & draw QR code (log: listening on LAN :7655)
 *   1. Camera pushes in; iPhone enters in Scan Desktop QR Code viewfinder & locks
 *   2. Pull back to panoramic paired view (Mac connected card + logs, iPhone Home)
 *   3. Camera pans & zooms to iPhone; keyboard mic dictates & presses Send
 *   4. Camera pans to Mac; Apple Notes pastes text & Airvoice logs paste entry
 */

export const STEP_T = [0, 2600, 5800, 8400, 12400] as const;
export const END = 16200;
/** Keyframe shown immediately under prefers-reduced-motion. */
export const STILL_T = 15200;

export interface CameraState {
  scale: number;
  x: number;
  y: number;
}

export interface SceneState {
  active: 0 | 1 | 2 | 3 | 4;
  camera: CameraState;
  mac: {
    enter: number;
    qrProgress: number;
    connected: boolean;
    /** Number of mock log lines visible: 1 (listening), 4 (connected), 5 (pasted). */
    logCount: 0 | 1 | 4 | 5;
    pasteLogFresh: number;
    xShift: number;
  };
  notes: {
    visible: number;
    pasted: boolean;
    highlight: number;
  };
  phone: {
    enter: number;
    mode: 'scanner' | 'home';
    scanLine: number;
    scanLocked: boolean;
    dictateProgress: number;
    listening: boolean;
    sendPressed: boolean;
    sent: boolean;
    xShift: number;
    yShift: number;
    rotate: number;
  };
  bridge: {
    active: boolean;
    pulse: number;
  };
}

const clamp01 = (v: number) => Math.max(0, Math.min(1, v));
const seg = (t: number, start: number, end: number) => clamp01((t - start) / (end - start));
const easeOut = (x: number) => 1 - (1 - x) ** 3;
const easeInOut = (x: number) => (x < 0.5 ? 4 * x * x * x : 1 - (-2 * x + 2) ** 3 / 2);
const lerp = (a: number, b: number, t: number) => a + (b - a) * t;

export function sceneAt(rawTime: number): SceneState {
  const t = Math.max(0, Math.min(END, rawTime));

  let active: 0 | 1 | 2 | 3 | 4 = 0;
  if (t >= STEP_T[4]) active = 4;
  else if (t >= STEP_T[3]) active = 3;
  else if (t >= STEP_T[2]) active = 2;
  else if (t >= STEP_T[1]) active = 1;

  // Act 0: Wide Mac window is immediately visible on first paint and settles crisply while drawing QR
  const macEnter = lerp(0.92, 1, easeOut(seg(t, 0, 500)));
  const qrProgress = lerp(0.25, 1, easeOut(seg(t, 0, 1600)));

  // Act 1: Mac glides left, camera pushes in, iPhone slides in to scan QR
  const zoomIn = easeInOut(seg(t, 2600, 3550));
  const phoneEnter = easeOut(seg(t, 2950, 3750));
  const scanLine = seg(t, 3650, 5150);
  const scanLocked = t >= 5150;

  // Act 2: Pull back to full two-device paired view
  const pullBack = easeInOut(seg(t, 5800, 6750));
  const connected = t >= 5850;
  const phoneMode: 'scanner' | 'home' = t >= 6050 ? 'home' : 'scanner';

  // Act 3: Pan & zoom into iPhone dictation + Send press
  const focusPhone = easeInOut(seg(t, 8400, 9250));
  const dictateProgress = easeOut(seg(t, 9000, 11300));
  const listening = t >= 8750 && t < 11450;
  const sendPressed = t >= 11450 && t < 11850;
  const sent = t >= 11750;
  const sendPulse = seg(t, 11650, 12550);

  // Act 4: Pan back to Mac Notes paste + Airvoice log append
  const focusMac = easeInOut(seg(t, 12250, 13150));
  const notesVisible = easeOut(seg(t, 12450, 13200));
  const pasted = t >= 13000;
  const pasteHighlight = pasted ? 1 - easeOut(seg(t, 13200, 14800)) : 0;
  const pasteLogFresh = pasted ? 1 - easeOut(seg(t, 13100, 14800)) : 0;

  let logCount: 0 | 1 | 4 | 5 = 1;
  if (pasted) logCount = 5;
  else if (connected) logCount = 4;

  // Camera framing over 860x570 logical canvas
  let scale = 1.02;
  let camX = 0;
  let camY = 0;

  if (t < STEP_T[2]) {
    const idleDrift = easeInOut(seg(t, 700, 2600));
    scale = lerp(1.0 + 0.04 * idleDrift, 1.08, zoomIn);
    camX = lerp(0, -1, zoomIn);
    camY = lerp(0, -1, zoomIn);
  } else if (t < STEP_T[3]) {
    scale = lerp(1.08, 0.98, pullBack);
    camX = lerp(-1, 0, pullBack);
    camY = lerp(-1, 0, pullBack);
  } else if (t < STEP_T[4]) {
    const prePan = easeInOut(seg(t, 11750, 12400));
    scale = lerp(lerp(0.98, 1.24, focusPhone), 1.1, prePan);
    camX = lerp(lerp(0, -19, focusPhone), -7, prePan);
    camY = lerp(lerp(0, 1, focusPhone), 0, prePan);
  } else {
    scale = lerp(1.1, 1.15, focusMac);
    camX = lerp(-7, 13, focusMac);
    camY = lerp(0, -1, focusMac);
  }

  const macShiftLeft = easeInOut(seg(t, 2650, 3550));
  const macXShift = lerp(28, 0, macShiftLeft);

  const scanApproach = easeInOut(seg(t, 2950, 3800)) * (1 - pullBack);
  const phoneXShift = lerp(0, -14, scanApproach);
  const phoneYShift = lerp(34, 0, phoneEnter) + lerp(0, 6, scanApproach);
  const phoneRotate = lerp(0, -2.5, scanApproach);

  return {
    active,
    camera: { scale, x: camX, y: camY },
    mac: {
      enter: macEnter,
      qrProgress,
      connected,
      logCount,
      pasteLogFresh,
      xShift: macXShift,
    },
    notes: {
      visible: notesVisible,
      pasted,
      highlight: pasteHighlight,
    },
    phone: {
      enter: phoneEnter,
      mode: phoneMode,
      scanLine,
      scanLocked,
      dictateProgress,
      listening,
      sendPressed,
      sent,
      xShift: phoneXShift,
      yShift: phoneYShift,
      rotate: phoneRotate,
    },
    bridge: {
      active: connected,
      pulse: sent ? sendPulse : 0,
    },
  };
}
