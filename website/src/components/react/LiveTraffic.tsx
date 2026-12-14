import { useEffect, useMemo, useRef, useState } from "react";
import "./live-traffic.css";

export interface PublicRelayStats {
  online_rooms: number;
  messages_24h: number;
  per_minute: number[];
  active: number[];
  window_seconds: number;
}

export interface LiveTrafficLabels {
  title: string;
  subtitle: string;
  liveBadge: string;
  demoBadge: string;
  messages24h: string;
  conversationsOnline: string;
  relayHub: string;
  idleCaption: string;
}

export interface LiveTrafficProps {
  /** Public relay /stats endpoint URL. If omitted or unreachable, falls back to demo mode. */
  statsUrl?: string;
  /** Polling interval in milliseconds (default 2500). */
  pollIntervalMs?: number;
  /** Optional localized UI labels (defaults to English). */
  labels?: Partial<LiveTrafficLabels>;
  /** Optional extra CSS class on the root container. */
  className?: string;
}

const DEFAULT_LABELS: LiveTrafficLabels = {
  title: "Live Relay Traffic",
  subtitle: "End-to-end encrypted 1:1 sessions — zero content, zero identities.",
  liveBadge: "Live",
  demoBadge: "Demo",
  messages24h: "Messages (24h)",
  conversationsOnline: "Conversations online",
  relayHub: "Relay",
  idleCaption: "Waiting for encrypted sessions…",
};

const MAX_DISPLAY_PAIRS = 12;
const DEMO_PAIR_COUNT = 4;
const STAGE_W = 640;
const STAGE_H = 240;
const HUB_X = STAGE_W / 2;
const HUB_Y = STAGE_H / 2;
const LEFT_X = 64;
const RIGHT_X = STAGE_W - 64;

interface Pulse {
  id: number;
  pairIndex: number;
  startedAt: number;
  durationMs: number;
  reverse: boolean;
}

function pairY(index: number, count: number): number {
  if (count <= 1) return HUB_Y;
  const pad = 26;
  const span = STAGE_H - pad * 2;
  return pad + (index / (count - 1)) * span;
}

function cubicPoint(
  t: number,
  x0: number,
  y0: number,
  cx1: number,
  cy1: number,
  cx2: number,
  cy2: number,
  x3: number,
  y3: number,
): [number, number] {
  const u = 1 - t;
  const tt = t * t;
  const uu = u * u;
  const uuu = uu * u;
  const ttt = tt * t;
  const x = uuu * x0 + 3 * uu * t * cx1 + 3 * u * tt * cx2 + ttt * x3;
  const y = uuu * y0 + 3 * uu * t * cy1 + 3 * u * tt * cy2 + ttt * y3;
  return [x, y];
}

function pointOnPairPath(
  progress: number,
  y: number,
  reverse: boolean,
): [number, number] {
  const p = reverse ? 1 - progress : progress;
  if (p <= 0.5) {
    const t = p * 2;
    return cubicPoint(t, LEFT_X, y, LEFT_X + 110, y, HUB_X - 90, HUB_Y, HUB_X, HUB_Y);
  }
  const t = (p - 0.5) * 2;
  return cubicPoint(t, HUB_X, HUB_Y, HUB_X + 90, HUB_Y, RIGHT_X - 110, y, RIGHT_X, y);
}

function pairPathD(y: number): string {
  return (
    `M ${LEFT_X} ${y} ` +
    `C ${LEFT_X + 110} ${y}, ${HUB_X - 90} ${HUB_Y}, ${HUB_X} ${HUB_Y} ` +
    `C ${HUB_X + 90} ${HUB_Y}, ${RIGHT_X - 110} ${y}, ${RIGHT_X} ${y}`
  );
}

export default function LiveTraffic({
  statsUrl,
  pollIntervalMs = 2500,
  labels,
  className,
}: LiveTrafficProps) {
  const text = useMemo(() => ({ ...DEFAULT_LABELS, ...labels }), [labels]);

  const [stats, setStats] = useState<PublicRelayStats | null>(null);
  const [isDemo, setIsDemo] = useState(!statsUrl);
  const [reducedMotion, setReducedMotion] = useState(false);
  const [pulses, setPulses] = useState<Pulse[]>([]);
  const [nowMs, setNowMs] = useState(() => Date.now());

  const pulseIdRef = useRef(1);
  const timersRef = useRef<number[]>([]);

  useEffect(() => {
    if (typeof window === "undefined" || !window.matchMedia) return;
    const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
    setReducedMotion(mq.matches);
    const onChange = (e: MediaQueryListEvent) => setReducedMotion(e.matches);
    mq.addEventListener("change", onChange);
    return () => mq.removeEventListener("change", onChange);
  }, []);

  const clearScheduledTimers = () => {
    for (const id of timersRef.current) window.clearTimeout(id);
    timersRef.current = [];
  };

  const spawnPulse = (pairIndex: number, durationMs: number, reverse: boolean) => {
    const id = pulseIdRef.current++;
    const startedAt = performance.now();
    setPulses((prev) => {
      const cutoff = startedAt - 2200;
      return [...prev.filter((p) => p.startedAt > cutoff), { id, pairIndex, startedAt, durationMs, reverse }];
    });
  };

  // Poll /stats when statsUrl is provided.
  useEffect(() => {
    if (!statsUrl) {
      setIsDemo(true);
      setStats(null);
      return;
    }

    let cancelled = false;
    const poll = async () => {
      const ctrl = new AbortController();
      const timeout = window.setTimeout(() => ctrl.abort(), Math.min(pollIntervalMs, 4000));
      try {
        const res = await fetch(statsUrl, { signal: ctrl.signal, cache: "no-store" });
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        const data = (await res.json()) as PublicRelayStats;
        if (cancelled) return;
        setStats(data);
        setIsDemo(false);

        if (!reducedMotion && data.online_rooms > 0 && Array.isArray(data.active)) {
          const pairCount = Math.min(data.online_rooms, MAX_DISPLAY_PAIRS);
          clearScheduledTimers();
          data.active.forEach((msgCount, idx) => {
            const burst = Math.min(Math.max(0, msgCount), 4);
            const targetPair = idx % pairCount;
            for (let b = 0; b < burst; b++) {
              const delay = Math.floor((b * pollIntervalMs) / Math.max(burst, 1)) + ((idx * 173) % 320);
              const tid = window.setTimeout(() => {
                if (!cancelled) spawnPulse(targetPair, 1100, (idx + b) % 2 === 1);
              }, delay);
              timersRef.current.push(tid);
            }
          });
        }
      } catch {
        if (!cancelled) {
          setIsDemo(true);
          setStats(null);
        }
      } finally {
        window.clearTimeout(timeout);
      }
    };

    poll();
    const interval = window.setInterval(poll, pollIntervalMs);
    return () => {
      cancelled = true;
      window.clearInterval(interval);
      clearScheduledTimers();
    };
  }, [statsUrl, pollIntervalMs, reducedMotion]);

  // Slow calm demo animation when relay is unreachable or statsUrl is unset.
  useEffect(() => {
    if (!isDemo || reducedMotion) return;
    let step = 0;
    const id = window.setInterval(() => {
      const pairIdx = step % DEMO_PAIR_COUNT;
      spawnPulse(pairIdx, 1800, step % 2 === 1);
      step++;
    }, 1500);
    return () => window.clearInterval(id);
  }, [isDemo, reducedMotion]);

  // Animation loop for active pulses.
  useEffect(() => {
    if (reducedMotion || pulses.length === 0) return;
    let raf = 0;
    const tick = () => {
      const t = performance.now();
      setNowMs(t);
      setPulses((prev) => {
        const alive = prev.filter((p) => t - p.startedAt < p.durationMs);
        return alive.length === prev.length ? prev : alive;
      });
      raf = window.requestAnimationFrame(tick);
    };
    raf = window.requestAnimationFrame(tick);
    return () => window.cancelAnimationFrame(raf);
  }, [reducedMotion, pulses.length]);

  const pairCount = isDemo
    ? DEMO_PAIR_COUNT
    : Math.min(Math.max(0, stats?.online_rooms ?? 0), MAX_DISPLAY_PAIRS);

  const activeSet = useMemo(() => {
    const s = new Set<number>();
    if (!isDemo && stats && pairCount > 0) {
      stats.active.forEach((count, i) => {
        if (count > 0) s.add(i % pairCount);
      });
    }
    return s;
  }, [isDemo, stats, pairCount]);

  const sparkPoints = useMemo(() => {
    if (isDemo || !stats || !Array.isArray(stats.per_minute) || stats.per_minute.length === 0) {
      return "";
    }
    const vals = stats.per_minute;
    const maxVal = Math.max(1, ...vals);
    const w = 140;
    const h = 32;
    const pad = 3;
    return vals
      .map((v, i) => {
        const x = vals.length === 1 ? w : (i / (vals.length - 1)) * w;
        const y = h - pad - (v / maxVal) * (h - pad * 2);
        return `${x.toFixed(1)},${y.toFixed(1)}`;
      })
      .join(" ");
  }, [isDemo, stats]);

  return (
    <section
      className={className ? `av-live ${className}` : "av-live"}
      aria-label={text.title}
    >
      <div className="av-live-head">
        <div className="av-live-title-group">
          <h3 className="av-live-title">{text.title}</h3>
          <p className="av-live-subtitle">{text.subtitle}</p>
        </div>
        <span className="av-live-badge">
          <span className={isDemo ? "av-live-dot" : "av-live-dot is-live"} />
          {isDemo ? text.demoBadge : text.liveBadge}
        </span>
      </div>

      <div className="av-live-stage">
        <svg
          className="av-live-svg"
          viewBox={`0 0 ${STAGE_W} ${STAGE_H}`}
          role="img"
          aria-label={text.title}
        >
          {Array.from({ length: pairCount }).map((_, idx) => {
            const y = pairY(idx, pairCount);
            const highlighted = activeSet.has(idx);
            return (
              <g key={idx}>
                <path
                  d={pairPathD(y)}
                  fill="none"
                  stroke={highlighted ? "var(--av-blue)" : "var(--av-border)"}
                  strokeOpacity={highlighted ? 0.55 : 0.9}
                  strokeWidth={highlighted ? 1.6 : 1.2}
                />
                <circle
                  cx={LEFT_X}
                  cy={y}
                  r={4.5}
                  fill="var(--av-surface)"
                  stroke={highlighted ? "var(--av-blue)" : "var(--av-secondary)"}
                  strokeWidth={1.5}
                />
                <circle
                  cx={RIGHT_X}
                  cy={y}
                  r={4.5}
                  fill="var(--av-surface)"
                  stroke={highlighted ? "var(--av-blue)" : "var(--av-secondary)"}
                  strokeWidth={1.5}
                />
              </g>
            );
          })}

          {!reducedMotion &&
            pulses.map((pulse) => {
              if (pulse.pairIndex >= pairCount) return null;
              const progress = (nowMs - pulse.startedAt) / pulse.durationMs;
              if (progress < 0 || progress > 1) return null;
              const y = pairY(pulse.pairIndex, pairCount);
              const [cx, cy] = pointOnPairPath(progress, y, pulse.reverse);
              return (
                <g key={pulse.id}>
                  <circle cx={cx} cy={cy} r={6} fill="var(--av-blue)" fillOpacity={0.22} />
                  <circle cx={cx} cy={cy} r={3} fill="var(--av-blue)" />
                </g>
              );
            })}

          <g>
            <circle
              cx={HUB_X}
              cy={HUB_Y}
              r={26}
              fill="var(--av-surface)"
              stroke="var(--av-border)"
              strokeWidth={1.2}
            />
            <circle
              cx={HUB_X}
              cy={HUB_Y}
              r={18}
              fill="none"
              stroke="var(--av-blue)"
              strokeOpacity={0.35}
              strokeWidth={1}
            />
            <text
              x={HUB_X}
              y={HUB_Y + 4}
              textAnchor="middle"
              fontSize="10"
              fontWeight="600"
              fill="var(--av-text)"
            >
              {text.relayHub}
            </text>
          </g>
        </svg>

        {!isDemo && pairCount === 0 && (
          <div className="av-live-empty">{text.idleCaption}</div>
        )}
      </div>

      <div className="av-live-foot">
        <div className="av-live-metrics">
          <div className="av-live-metric">
            <span className="av-live-metric-label">{text.messages24h}</span>
            <span className="av-live-metric-value">
              {isDemo || !stats ? "—" : stats.messages_24h.toLocaleString()}
            </span>
          </div>
          <div className="av-live-metric">
            <span className="av-live-metric-label">{text.conversationsOnline}</span>
            <span className="av-live-metric-value">
              {isDemo || !stats ? "—" : stats.online_rooms.toLocaleString()}
            </span>
          </div>
        </div>

        {sparkPoints && (
          <svg
            className="av-live-spark"
            viewBox="0 0 140 32"
            preserveAspectRatio="none"
            aria-hidden="true"
          >
            <polyline
              points={sparkPoints}
              fill="none"
              stroke="var(--av-blue)"
              strokeWidth={1.6}
              strokeLinejoin="round"
            />
          </svg>
        )}
      </div>
    </section>
  );
}
