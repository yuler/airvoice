/**
 * Deterministic timeline and camera choreography for the Hero interactive demo.
 * 5 acts:
 *   0. Open Mac app & generate QR code
 *   1. Camera zooms to QR; iPhone enters & scans
 *   2. Paired & connected (both status badges turn green)
 *   3. Dictate on iPhone & send over LAN
 *   4. Text pastes into Mac Notes window & logs to Mac Activity
 */

export const STEP_T = [0, 2400, 5400, 7600, 11200] as const;
export const END = 14600;
/** Keyframe shown immediately under prefers-reduced-motion. */
export const STILL_T = 13600;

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
    hasActivity: boolean;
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

  // Act 0: Mac enters & generates QR
  const macEnter = easeOut(seg(t, 0, 700));
  const qrProgress = easeOut(seg(t, 450, 1750));

  // Act 1: Camera pushes in to QR, iPhone slides in to scan
  const zoomIn = easeInOut(seg(t, 2400, 3300));
  const phoneEnter = easeOut(seg(t, 2750, 3550));
  const scanLine = seg(t, 3450, 4850);
  const scanLocked = t >= 4850;

  // Act 2: Pull back to two-device paired view
  const pullBack = easeInOut(seg(t, 5400, 6350));
  const connected = t >= 5450;
  const phoneMode: 'scanner' | 'home' = t >= 5600 ? 'home' : 'scanner';

  // Act 3: Focus gently on iPhone dictation & send
  const focusPhone = easeInOut(seg(t, 7600, 8350));
  const dictateProgress = easeOut(seg(t, 8000, 10200));
  const listening = t >= 7800 && t < 10350;
  const sendPressed = t >= 10350 && t < 10700;
  const sent = t >= 10650;
  const sendPulse = seg(t, 10550, 11350);

  // Act 4: Focus back to Mac Notes paste + Airvoice activity log
  const focusMac = easeInOut(seg(t, 11100, 11900));
  const notesVisible = easeOut(seg(t, 11250, 11950));
  const pasted = t >= 11750;
  const pasteHighlight = pasted ? 1 - easeOut(seg(t, 11950, 13400)) : 0;
  const hasActivity = t >= 11800;

  let scale = 1;
  let camX = 0;
  let camY = 0;

  if (t < STEP_T[2]) {
    scale = lerp(1.0, 1.32, zoomIn);
    camX = lerp(0, 4, zoomIn);
    camY = lerp(0, -6, zoomIn);
  } else if (t < STEP_T[3]) {
    scale = lerp(1.32, 1.0, pullBack);
    camX = lerp(4, 0, pullBack);
    camY = lerp(-6, 0, pullBack);
  } else if (t < STEP_T[4]) {
    scale = lerp(1.0, 1.12, focusPhone);
    camX = lerp(0, -8, focusPhone);
    camY = lerp(0, -2, focusPhone);
  } else {
    scale = lerp(1.12, 1.03, focusMac);
    camX = lerp(-8, 4, focusMac);
    camY = lerp(-2, 0, focusMac);
  }

  const macShiftLeft = easeInOut(seg(t, 2500, 3400));
  const macXShift = lerp(52, 0, macShiftLeft);

  const scanApproach = easeInOut(seg(t, 2750, 3600)) * (1 - pullBack);
  const phoneXShift = lerp(0, -28, scanApproach);
  const phoneYShift = lerp(28, 0, phoneEnter) + lerp(0, 10, scanApproach);
  const phoneRotate = lerp(0, -4, scanApproach);

  return {
    active,
    camera: { scale, x: camX, y: camY },
    mac: {
      enter: macEnter,
      qrProgress,
      connected,
      hasActivity,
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
