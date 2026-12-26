import { buildWormholePoints, createProgram } from "./glHelpers";
import { STREAM_FRAG, STREAM_VERT, WORMHOLE_FRAG, WORMHOLE_VERT } from "./shaders";

export type PulseDirection = 1 | -1; // 1 = to_host (voice -> text), -1 = to_client (ack)

export interface WormholeState {
  onlineRooms: number;
  isLive: boolean;
  isOffline: boolean;
}

export interface WormholeRenderer {
  setState: (next: WormholeState) => void;
  setDark: (dark: boolean) => void;
  setReducedMotion: (reduced: boolean) => void;
  triggerPulse: (direction: PulseDirection, strength?: number) => void;
  triggerRoundTrip: () => void;
  resize: () => void;
  destroy: () => void;
}

interface ActivePulse {
  progress: number;
  speed: number;
  direction: PulseDirection;
  strength: number;
  seed: number;
}

const MAX_PULSES = 4;
const MAX_ROOM_ANCHORS = 12;
const HOST_DOTS_PER_PULSE = 42;
const CLIENT_DOTS_PER_PULSE = 22;
const AMBIENT_AXIS_DOTS = 24;
const MAX_STREAM_POINTS =
  MAX_PULSES * HOST_DOTS_PER_PULSE + MAX_ROOM_ANCHORS + AMBIENT_AXIS_DOTS;

const BASE_YAW = 0.0;
const BASE_PITCH = 0.22;

function smoothstep(edge0: number, edge1: number, x: number): number {
  const t = Math.max(0, Math.min(1, (x - edge0) / (edge1 - edge0)));
  return t * t * (3 - 2 * t);
}

export function createWormholeRenderer(
  canvas: HTMLCanvasElement,
  initialDark: boolean,
  initialReducedMotion: boolean,
): WormholeRenderer | null {
  const gl = canvas.getContext("webgl", {
    alpha: true,
    antialias: true,
    depth: false,
    powerPreference: "high-performance",
    premultipliedAlpha: true,
  });
  if (!gl) return null;

  const shellProg = createProgram(gl, WORMHOLE_VERT, WORMHOLE_FRAG);
  const streamProg = createProgram(gl, STREAM_VERT, STREAM_FRAG);
  if (!shellProg || !streamProg) {
    if (shellProg) gl.deleteProgram(shellProg);
    if (streamProg) gl.deleteProgram(streamProg);
    return null;
  }

  const mesh = buildWormholePoints();
  const shellBuf = gl.createBuffer();
  const streamPosBuf = gl.createBuffer();
  const streamMetaBuf = gl.createBuffer();
  if (!shellBuf || !streamPosBuf || !streamMetaBuf) {
    gl.deleteProgram(shellProg);
    gl.deleteProgram(streamProg);
    return null;
  }

  gl.bindBuffer(gl.ARRAY_BUFFER, shellBuf);
  gl.bufferData(gl.ARRAY_BUFFER, mesh.data, gl.STATIC_DRAW);

  const streamPosData = new Float32Array(MAX_STREAM_POINTS * 3);
  const streamMetaData = new Float32Array(MAX_STREAM_POINTS * 4);
  gl.bindBuffer(gl.ARRAY_BUFFER, streamPosBuf);
  gl.bufferData(gl.ARRAY_BUFFER, streamPosData, gl.DYNAMIC_DRAW);
  gl.bindBuffer(gl.ARRAY_BUFFER, streamMetaBuf);
  gl.bufferData(gl.ARRAY_BUFFER, streamMetaData, gl.DYNAMIC_DRAW);

  const sLoc = {
    aParam: gl.getAttribLocation(shellProg, "aParam"),
    uTime: gl.getUniformLocation(shellProg, "uTime"),
    uDpr: gl.getUniformLocation(shellProg, "uDpr"),
    uAspect: gl.getUniformLocation(shellProg, "uAspect"),
    uHalfSpan: gl.getUniformLocation(shellProg, "uHalfSpan"),
    uMouthR: gl.getUniformLocation(shellProg, "uMouthR"),
    uActivity: gl.getUniformLocation(shellProg, "uActivity"),
    uRotation: gl.getUniformLocation(shellProg, "uRotation"),
    uPulses: gl.getUniformLocation(shellProg, "uPulses"),
    uDark: gl.getUniformLocation(shellProg, "uDark"),
  };

  const pLoc = {
    aPos: gl.getAttribLocation(streamProg, "aPos"),
    aMeta: gl.getAttribLocation(streamProg, "aMeta"),
    uDpr: gl.getUniformLocation(streamProg, "uDpr"),
    uAspect: gl.getUniformLocation(streamProg, "uAspect"),
    uRotation: gl.getUniformLocation(streamProg, "uRotation"),
    uDark: gl.getUniformLocation(streamProg, "uDark"),
  };

  let destroyed = false;
  let contextLost = false;
  let isVisible = true;
  let reducedMotion = initialReducedMotion;
  let darkTarget = initialDark ? 1 : 0;
  let darkCurrent = darkTarget;

  let state: WormholeState = { onlineRooms: 0, isLive: false, isOffline: false };
  let activityCurrent = 0.7;
  let anchorRoomsCurrent = 0;

  let dpr = Math.min(window.devicePixelRatio || 1, 2);
  let aspect = 2.2;
  let halfSpan = 4.4;
  let mouthR = 1.42;

  // Smooth spring hover parallax (no drag capture, zero scroll conflict)
  let yaw = BASE_YAW;
  let pitch = BASE_PITCH;
  let yawTarget = BASE_YAW;
  let pitchTarget = BASE_PITCH;

  const pulses: ActivePulse[] = [];
  const pulseUniform = new Float32Array(MAX_PULSES * 4);
  const roundTripTimers: number[] = [];
  let rafId = 0;
  let elapsed = 0;
  let lastFrameMs = 0;

  function resize() {
    if (destroyed || contextLost) return;
    dpr = Math.min(window.devicePixelRatio || 1, 2);
    const rect = canvas.getBoundingClientRect();
    const cssW = Math.max(1, Math.round(rect.width));
    const cssH = Math.max(1, Math.round(rect.height));
    const targetW = Math.round(cssW * dpr);
    const targetH = Math.round(cssH * dpr);
    if (canvas.width !== targetW || canvas.height !== targetH) {
      canvas.width = targetW;
      canvas.height = targetH;
    }
    gl.viewport(0, 0, canvas.width, canvas.height);

    aspect = cssW / cssH;
    // Span 100% edge-to-edge across desktop, ultrawide & mobile screens
    halfSpan = Math.max(1.85, aspect * 2.28);
    mouthR = aspect < 1.15 ? 1.05 : 1.44;
    if (reducedMotion) renderFrame(0);
  }

  function triggerPulse(direction: PulseDirection, strength = 1) {
    if (destroyed) return;
    const clamped = Math.max(0.4, Math.min(1.25, strength));
    const next: ActivePulse = {
      progress: -0.06,
      speed: direction > 0 ? 0.72 : 0.86,
      direction,
      strength: clamped,
      seed: Math.random() * Math.PI * 2,
    };
    if (pulses.length >= MAX_PULSES) pulses.shift();
    pulses.push(next);
    if (reducedMotion) renderFrame(0);
  }

  function triggerRoundTrip() {
    if (destroyed) return;
    triggerPulse(1, 1.08);
    const id = window.setTimeout(() => {
      if (!destroyed) triggerPulse(-1, 0.94);
    }, 560);
    roundTripTimers.push(id);
  }

  function buildStreamBuffers(time: number): number {
    let idx = 0;

    function push(
      x: number,
      y: number,
      z: number,
      kind: number,
      alpha: number,
      size: number,
      emphasis: number,
    ) {
      if (idx >= MAX_STREAM_POINTS) return;
      const p3 = idx * 3;
      const m4 = idx * 4;
      streamPosData[p3] = x;
      streamPosData[p3 + 1] = y;
      streamPosData[p3 + 2] = z;
      streamMetaData[m4] = kind;
      streamMetaData[m4 + 1] = alpha;
      streamMetaData[m4 + 2] = size;
      streamMetaData[m4 + 3] = emphasis;
      idx++;
    }

    // 1. Subtle central spacetime axis guide dots (hints at tunnel corridor without faking packets)
    const guideAlpha = state.isOffline ? 0.06 : 0.16;
    for (let i = 0; i < AMBIENT_AXIS_DOTS; i++) {
      const t = i / (AMBIENT_AXIS_DOTS - 1);
      const s = t * 1.8 - 0.9;
      const edgeFade = Math.sin(t * Math.PI);
      const throatBoost = 1 + Math.exp(-s * s * 22) * 0.65;
      push(s * halfSpan, 0, 0, 3.0, guideAlpha * edgeFade * throatBoost, 1.5, 0.0);
    }

    // 2. Online rooms as calm orbital anchor nodes circling the central zero-knowledge throat
    const visibleAnchors = Math.min(MAX_ROOM_ANCHORS, Math.ceil(anchorRoomsCurrent));
    for (let i = 0; i < visibleAnchors; i++) {
      const frac = Math.min(1, Math.max(0, anchorRoomsCurrent - i));
      const angle = i * 2.399963229728653 + time * 0.28 * (i % 2 === 0 ? 1 : -0.82);
      const orbitR = 0.34 + (i % 3) * 0.095;
      const x = Math.sin(angle * 2 + i) * 0.14;
      const y = Math.cos(angle) * orbitR;
      const z = Math.sin(angle) * orbitR;
      const breathe = 0.72 + 0.28 * Math.sin(time * 1.7 + i * 1.3);
      push(x, y, z, 2.0, frac * breathe * (state.isOffline ? 0.22 : 0.92), 4.6, 0.88);
    }

    // 3. Active directional Voice -> Wormhole -> Text pulses & ack returns
    for (let p = 0; p < pulses.length; p++) {
      const pulse = pulses[p];
      const dir = pulse.direction;

      if (dir > 0) {
        // to_host: organic wavy voice particles on the left -> pinched beam at throat
        // -> 3 crisp aligned segmented text-token rows on the right
        for (let k = 0; k < HOST_DOTS_PER_PULSE; k++) {
          const trail = k / (HOST_DOTS_PER_PULSE - 1);
          const localT = pulse.progress - trail * 0.36;
          if (localT < 0 || localT > 1) continue;

          // Token grouping gap on the right side (every 5th dot skipped slightly for text-dash rhythm)
          const s = localT * 2.1 - 1.05; // -1.05 (left) .. +1.05 (right)
          const x = s * halfSpan;
          const lane = k % 3;
          const laneOffset = lane - 1; // -1, 0, +1

          let y = 0;
          let z = 0;
          let dashMask = 1.0;

          if (s < 0) {
            // Left: organic 3D acoustic voice wave converging tightly into the throat
            const voiceEnv = smoothstep(-0.02, -0.58, s);
            const wavePhase = s * 17.0 - time * 6.5 + pulse.seed + lane * 1.25;
            const amp = (0.28 + 0.14 * Math.sin(k * 0.85)) * voiceEnv;
            y = Math.sin(wavePhase) * amp;
            z = Math.cos(wavePhase * 0.8 + lane) * amp * 0.65;
          } else {
            // Right: snaps cleanly into 3 aligned horizontal text-token tracks
            const textEnv = smoothstep(0.03, 0.42, s);
            y = laneOffset * 0.22 * textEnv;
            z = Math.sin(lane * 2.1) * 0.05 * textEnv;
            // Subtle token cadence (short bursts with tiny inter-word spacing)
            dashMask = k % 5 === 4 ? 0.18 : 1.0;
          }

          const headWeight = Math.pow(1 - trail, 1.15);
          const endFade = smoothstep(-1.05, -0.82, s) * (1 - smoothstep(0.82, 1.05, s));
          const throatSurge = 1 + Math.exp(-s * s * 36) * 0.55;
          const alpha = Math.min(1, headWeight * endFade * dashMask * 1.28 * pulse.strength * throatSurge);
          const size = (2.8 + 4.1 * headWeight) * (0.9 + 0.2 * pulse.strength) * (0.92 + 0.22 * throatSurge);
          push(x, y, z, 0.0, alpha, size, headWeight);
        }
      } else {
        // to_client (ack): sleek, crisp cool-blue confirmation stream shooting right -> left
        for (let k = 0; k < CLIENT_DOTS_PER_PULSE; k++) {
          const trail = k / (CLIENT_DOTS_PER_PULSE - 1);
          const localT = pulse.progress - trail * 0.26;
          if (localT < 0 || localT > 1) continue;

          const s = 1.02 - localT * 2.04; // +1.02 (right) -> -1.02 (left)
          const x = s * halfSpan;
          const pinch = 0.035 + 0.085 * Math.pow(Math.abs(s), 1.4);
          const spiral = pulse.seed + trail * 4.5 - localT * 5.0;
          const y = Math.cos(spiral) * pinch;
          const z = Math.sin(spiral) * pinch;

          const headWeight = Math.pow(1 - trail, 1.4);
          const endFade = smoothstep(-1.02, -0.78, s) * (1 - smoothstep(0.78, 1.02, s));
          const alpha = Math.min(1, headWeight * endFade * 1.1 * pulse.strength);
          const size = (2.0 + 3.1 * headWeight) * (0.88 + 0.2 * pulse.strength);
          push(x, y, z, 1.0, alpha, size, headWeight);
        }
      }
    }

    return idx;
  }

  function renderFrame(dt: number) {
    if (destroyed || contextLost || canvas.width === 0 || canvas.height === 0) return;
    elapsed += dt;

    const smooth = Math.min(1, dt * 6);
    darkCurrent += (darkTarget - darkCurrent) * (reducedMotion ? 1 : smooth);

    const targetActivity = state.isOffline ? 0.22 : state.isLive ? 1.0 : 0.68;
    activityCurrent += (targetActivity - activityCurrent) * (reducedMotion ? 1 : Math.min(1, dt * 3.5));

    const targetRooms = state.isOffline ? 0 : Math.min(MAX_ROOM_ANCHORS, Math.max(0, state.onlineRooms));
    anchorRoomsCurrent += (targetRooms - anchorRoomsCurrent) * (reducedMotion ? 1 : Math.min(1, dt * 4));

    // Gentle hover parallax + tiny organic idle drift
    if (!reducedMotion) {
      const idleYaw = Math.sin(elapsed * 0.28) * 0.035;
      const idlePitch = Math.cos(elapsed * 0.21) * 0.025;
      const follow = Math.min(1, dt * 4.5);
      yaw += (yawTarget + idleYaw - yaw) * follow;
      pitch += (pitchTarget + idlePitch - pitch) * follow;
    }

    for (let i = pulses.length - 1; i >= 0; i--) {
      if (!reducedMotion) pulses[i].progress += dt * pulses[i].speed;
      if (pulses[i].progress > 1.38) pulses.splice(i, 1);
    }

    pulseUniform.fill(0);
    for (let i = 0; i < MAX_PULSES; i++) {
      const p = pulses[i];
      if (!p) continue;
      pulseUniform[i * 4] = p.progress;
      pulseUniform[i * 4 + 1] = p.direction;
      pulseUniform[i * 4 + 2] = p.strength;
      pulseUniform[i * 4 + 3] = p.seed;
    }

    gl.clearColor(0, 0, 0, 0);
    gl.clear(gl.COLOR_BUFFER_BIT);
    gl.enable(gl.BLEND);
    gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA);
    gl.viewport(0, 0, canvas.width, canvas.height);

    // Pass 1: 3D Hyperbolic Dot-Matrix Wormhole Shell
    gl.useProgram(shellProg);
    gl.bindBuffer(gl.ARRAY_BUFFER, shellBuf);
    gl.enableVertexAttribArray(sLoc.aParam);
    gl.vertexAttribPointer(sLoc.aParam, 4, gl.FLOAT, false, 0, 0);

    gl.uniform1f(sLoc.uTime, elapsed);
    gl.uniform1f(sLoc.uDpr, dpr);
    gl.uniform1f(sLoc.uAspect, aspect);
    gl.uniform1f(sLoc.uHalfSpan, halfSpan);
    gl.uniform1f(sLoc.uMouthR, mouthR);
    gl.uniform1f(sLoc.uActivity, activityCurrent);
    gl.uniform2f(sLoc.uRotation, yaw, pitch);
    gl.uniform4fv(sLoc.uPulses, pulseUniform);
    gl.uniform1f(sLoc.uDark, darkCurrent);

    gl.drawArrays(gl.POINTS, 0, mesh.count);
    gl.disableVertexAttribArray(sLoc.aParam);

    // Pass 2: Voice-to-Text Streams, Ack Returns & Online Room Anchors
    const streamCount = buildStreamBuffers(elapsed);
    if (streamCount > 0) {
      gl.useProgram(streamProg);

      gl.bindBuffer(gl.ARRAY_BUFFER, streamPosBuf);
      gl.bufferSubData(gl.ARRAY_BUFFER, 0, streamPosData.subarray(0, streamCount * 3));
      gl.enableVertexAttribArray(pLoc.aPos);
      gl.vertexAttribPointer(pLoc.aPos, 3, gl.FLOAT, false, 0, 0);

      gl.bindBuffer(gl.ARRAY_BUFFER, streamMetaBuf);
      gl.bufferSubData(gl.ARRAY_BUFFER, 0, streamMetaData.subarray(0, streamCount * 4));
      gl.enableVertexAttribArray(pLoc.aMeta);
      gl.vertexAttribPointer(pLoc.aMeta, 4, gl.FLOAT, false, 0, 0);

      gl.uniform1f(pLoc.uDpr, dpr);
      gl.uniform1f(pLoc.uAspect, aspect);
      gl.uniform2f(pLoc.uRotation, yaw, pitch);
      gl.uniform1f(pLoc.uDark, darkCurrent);

      gl.drawArrays(gl.POINTS, 0, streamCount);
      gl.disableVertexAttribArray(pLoc.aPos);
      gl.disableVertexAttribArray(pLoc.aMeta);
    }
  }

  function loop(now: number) {
    if (destroyed || contextLost || reducedMotion || !isVisible || document.hidden) {
      rafId = 0;
      return;
    }
    const dt = lastFrameMs ? Math.min(0.05, (now - lastFrameMs) / 1000) : 0.016;
    lastFrameMs = now;
    renderFrame(dt);
    rafId = window.requestAnimationFrame(loop);
  }

  function ensureRunning() {
    if (destroyed || contextLost || reducedMotion || !isVisible || document.hidden) return;
    if (!rafId) {
      lastFrameMs = 0;
      rafId = window.requestAnimationFrame(loop);
    }
  }

  function stopLoop() {
    if (rafId) {
      window.cancelAnimationFrame(rafId);
      rafId = 0;
    }
  }

  // Hover parallax on pointer devices (mouse only) + click/tap round-trip demo
  function onPointerMove(e: PointerEvent) {
    if (e.pointerType !== "mouse") return;
    const rect = canvas.getBoundingClientRect();
    if (rect.width <= 0 || rect.height <= 0) return;
    const nx = ((e.clientX - rect.left) / rect.width) * 2 - 1; // -1..+1
    const ny = ((e.clientY - rect.top) / rect.height) * 2 - 1; // -1..+1
    yawTarget = BASE_YAW + nx * 0.16;
    pitchTarget = BASE_PITCH + ny * 0.18;
  }

  function onPointerLeave() {
    yawTarget = BASE_YAW;
    pitchTarget = BASE_PITCH;
  }

  function onClick() {
    triggerRoundTrip();
  }

  function onVisibilityChange() {
    if (document.hidden) stopLoop();
    else ensureRunning();
  }

  function onContextLost(e: Event) {
    e.preventDefault();
    contextLost = true;
    stopLoop();
  }

  function onContextRestored() {
    contextLost = false;
    resize();
    ensureRunning();
  }

  const intersectionObserver = new IntersectionObserver(
    ([entry]) => {
      isVisible = entry ? entry.isIntersecting : true;
      if (isVisible) ensureRunning();
      else stopLoop();
    },
    { threshold: 0.01 },
  );
  intersectionObserver.observe(canvas);

  canvas.addEventListener("pointermove", onPointerMove);
  canvas.addEventListener("pointerleave", onPointerLeave);
  canvas.addEventListener("click", onClick);
  document.addEventListener("visibilitychange", onVisibilityChange);
  canvas.addEventListener("webglcontextlost", onContextLost);
  canvas.addEventListener("webglcontextrestored", onContextRestored);

  resize();
  if (reducedMotion) renderFrame(0);
  else ensureRunning();

  return {
    setState(next) {
      state = next;
      if (reducedMotion) renderFrame(0);
    },
    setDark(dark) {
      darkTarget = dark ? 1 : 0;
      if (reducedMotion) renderFrame(0);
    },
    setReducedMotion(reduced) {
      reducedMotion = reduced;
      if (reduced) {
        stopLoop();
        renderFrame(0);
      } else {
        ensureRunning();
      }
    },
    triggerPulse,
    triggerRoundTrip,
    resize,
    destroy() {
      destroyed = true;
      stopLoop();
      for (const id of roundTripTimers) window.clearTimeout(id);
      intersectionObserver.disconnect();
      canvas.removeEventListener("pointermove", onPointerMove);
      canvas.removeEventListener("pointerleave", onPointerLeave);
      canvas.removeEventListener("click", onClick);
      document.removeEventListener("visibilitychange", onVisibilityChange);
      canvas.removeEventListener("webglcontextlost", onContextLost);
      canvas.removeEventListener("webglcontextrestored", onContextRestored);
      gl.deleteBuffer(shellBuf);
      gl.deleteBuffer(streamPosBuf);
      gl.deleteBuffer(streamMetaBuf);
      gl.deleteProgram(shellProg);
      gl.deleteProgram(streamProg);
    },
  };
}
