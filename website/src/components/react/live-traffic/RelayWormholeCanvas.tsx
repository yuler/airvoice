import { useEffect, useRef, useState } from "react";
import { createWormholeRenderer, type WormholeRenderer } from "./wormholeEngine";

export interface BurstEvent {
  seq: number;
  sent: number;
  returned: number;
}

interface Props {
  onlineRooms: number;
  isLive: boolean;
  isOffline: boolean;
  burst: BurstEvent;
  ariaLabel: string;
}

function readIsDark(): boolean {
  if (typeof document === "undefined") return false;
  const mode = document.documentElement.getAttribute("data-mode");
  if (mode === "dark") return true;
  if (mode === "light") return false;
  return window.matchMedia("(prefers-color-scheme: dark)").matches;
}

/** Static SVG hyperbolic wormhole fallback when WebGL is unavailable. */
function StaticWormholeFallback() {
  const dots: Array<{ cx: number; cy: number; r: number; o: number }> = [];
  for (let i = 0; i < 33; i++) {
    const s = (i / 32) * 2 - 1;
    const x = 400 + s * 360;
    const rad = Math.sqrt(26 * 26 + Math.pow(s * 125, 2));
    const count = Math.round(10 + Math.abs(s) * 14);
    for (let j = 0; j < count; j++) {
      const th = (j / count) * Math.PI * 2;
      const y = 180 + Math.cos(th) * rad;
      const depth = (Math.sin(th) + 1) * 0.5;
      const edge = 1 - Math.max(0, (Math.abs(s) - 0.82) / 0.18);
      dots.push({
        cx: x,
        cy: y,
        r: 1.0 + depth * 1.1,
        o: (0.14 + depth * 0.65) * edge,
      });
    }
  }
  return (
    <svg
      viewBox="0 0 800 360"
      preserveAspectRatio="xMidYMid slice"
      className="h-full w-full text-av-text"
      aria-hidden="true"
    >
      {dots.map((d, i) => (
        <circle key={i} cx={d.cx} cy={d.cy} r={d.r} fill="currentColor" opacity={d.o} />
      ))}
    </svg>
  );
}

export default function RelayWormholeCanvas({
  onlineRooms,
  isLive,
  isOffline,
  burst,
  ariaLabel,
}: Props) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const rendererRef = useRef<WormholeRenderer | null>(null);
  const [fallback, setFallback] = useState(false);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;

    const motionQuery = window.matchMedia("(prefers-reduced-motion: reduce)");
    const themeQuery = window.matchMedia("(prefers-color-scheme: dark)");

    const renderer = createWormholeRenderer(canvas, readIsDark(), motionQuery.matches);
    if (!renderer) {
      setFallback(true);
      return;
    }
    rendererRef.current = renderer;

    const syncTheme = () => renderer.setDark(readIsDark());
    const syncMotion = () => renderer.setReducedMotion(motionQuery.matches);

    const modeObserver = new MutationObserver(syncTheme);
    modeObserver.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ["data-mode"],
    });
    themeQuery.addEventListener("change", syncTheme);
    motionQuery.addEventListener("change", syncMotion);

    const resizeObserver = new ResizeObserver(() => renderer.resize());
    resizeObserver.observe(canvas);

    return () => {
      resizeObserver.disconnect();
      modeObserver.disconnect();
      themeQuery.removeEventListener("change", syncTheme);
      motionQuery.removeEventListener("change", syncMotion);
      renderer.destroy();
      rendererRef.current = null;
    };
  }, []);

  useEffect(() => {
    rendererRef.current?.setState({ onlineRooms, isLive, isOffline });
  }, [onlineRooms, isLive, isOffline]);

  useEffect(() => {
    if (burst.seq === 0) return;
    const renderer = rendererRef.current;
    if (!renderer) return;

    const timers: number[] = [];
    const sentWaves = Math.min(3, burst.sent > 0 ? Math.max(1, Math.ceil(Math.sqrt(burst.sent) / 2)) : 0);
    const ackWaves = Math.min(3, burst.returned > 0 ? Math.max(1, Math.ceil(Math.sqrt(burst.returned) / 2)) : 0);

    for (let i = 0; i < sentWaves; i++) {
      const delay = i * 260;
      const strength = Math.min(1.2, 0.88 + Math.log1p(burst.sent) * 0.12);
      if (delay === 0) {
        renderer.triggerPulse(1, strength);
      } else {
        timers.push(window.setTimeout(() => renderer.triggerPulse(1, strength), delay));
      }
    }

    const ackOffset = sentWaves > 0 ? 480 : 0;
    for (let i = 0; i < ackWaves; i++) {
      const delay = ackOffset + i * 260;
      const strength = Math.min(1.15, 0.82 + Math.log1p(burst.returned) * 0.12);
      if (delay === 0) {
        renderer.triggerPulse(-1, strength);
      } else {
        timers.push(window.setTimeout(() => renderer.triggerPulse(-1, strength), delay));
      }
    }

    return () => {
      for (const id of timers) window.clearTimeout(id);
    };
  }, [burst]);

  if (fallback) {
    return (
      <div className="av-wormhole-bg">
        <StaticWormholeFallback />
      </div>
    );
  }

  return (
    <canvas
      ref={canvasRef}
      className="av-wormhole-canvas"
      role="img"
      aria-label={ariaLabel}
    />
  );
}
