import { useEffect, useState } from "react";
import type { LiveTrafficMessages } from "../../i18n/messages";
import RelayWormholeCanvas, { type BurstEvent } from "./live-traffic/RelayWormholeCanvas";
import TrafficHistoryBar from "./live-traffic/TrafficHistoryBar";
import "./live-traffic.css";

interface PublicRelayStats {
  online_rooms: number;
  messages_24h: number;
  per_minute: number[];
  to_host?: number;
  to_client?: number;
}

function computeFreshBurst(
  current: PublicRelayStats,
  previous: PublicRelayStats | undefined,
): { sent: number; returned: number } {
  if (!previous) return { sent: 0, returned: 0 };

  const hasDirectional =
    Number.isFinite(current.to_host) &&
    Number.isFinite(previous.to_host) &&
    Number.isFinite(current.to_client) &&
    Number.isFinite(previous.to_client);

  if (hasDirectional) {
    const sent = (current.to_host as number) - (previous.to_host as number);
    const returned = (current.to_client as number) - (previous.to_client as number);
    if (Number.isSafeInteger(sent) && Number.isSafeInteger(returned) && sent >= 0 && returned >= 0) {
      return { sent, returned };
    }
    return { sent: 0, returned: 0 };
  }

  // Fallback for relays that don't expose directional counters yet:
  // detect fresh traffic from messages_24h and current-minute bucket deltas.
  const d24h = current.messages_24h - previous.messages_24h;
  const curMin = current.per_minute.at(-1) ?? 0;
  const prevMin = previous.per_minute.at(-1) ?? 0;
  const dMin = curMin - prevMin;
  const total = Math.max(d24h > 0 ? d24h : 0, dMin > 0 ? dMin : 0);
  if (!Number.isSafeInteger(total) || total <= 0) {
    return { sent: 0, returned: 0 };
  }
  return {
    sent: Math.ceil(total / 2),
    returned: Math.floor(total / 2),
  };
}

function useRelayStats(url: string) {
  const [stats, setStats] = useState<PublicRelayStats | null>();
  const [burst, setBurst] = useState<BurstEvent>({ seq: 0, sent: 0, returned: 0 });

  useEffect(() => {
    let previous: PublicRelayStats | undefined;
    let pending: AbortController | undefined;

    function reset() {
      previous = undefined;
    }

    async function poll() {
      if (pending || document.hidden) return;
      const controller = new AbortController();
      pending = controller;
      const timeout = window.setTimeout(() => controller.abort(), 4000);
      try {
        const response = await fetch(url, { signal: controller.signal, cache: "no-store" });
        if (!response.ok) throw new Error();
        const data: PublicRelayStats = await response.json();
        if (
          !Array.isArray(data.per_minute) ||
          !data.per_minute.length ||
          !data.per_minute.every(Number.isFinite) ||
          !Number.isFinite(data.messages_24h) ||
          !Number.isFinite(data.online_rooms)
        ) {
          throw new Error();
        }
        if (!pending || document.hidden) return;
        setStats(data);

        const { sent, returned } = computeFreshBurst(data, previous);
        previous = data;
        if (sent + returned > 0) {
          setBurst((prev) => ({ seq: prev.seq + 1, sent, returned }));
        }
      } catch {
        if (pending) {
          reset();
          setStats(null);
        }
      } finally {
        window.clearTimeout(timeout);
        pending = undefined;
      }
    }

    document.addEventListener("visibilitychange", reset);
    poll();
    const timer = window.setInterval(poll, 2000);
    return () => {
      document.removeEventListener("visibilitychange", reset);
      window.clearInterval(timer);
      pending?.abort();
      pending = undefined;
    };
  }, [url]);

  return { stats, burst };
}

interface Props {
  statsUrl: string;
  labels: LiveTrafficMessages;
}

export default function LiveTraffic({ statsUrl, labels: m }: Props) {
  const { stats, burst } = useRelayStats(statsUrl);
  const isLive = Boolean(stats);
  const isOffline = stats === null;
  const currentMinute = stats?.per_minute.at(-1);

  const metrics: Array<[string, number | undefined]> = [
    [m.messages24h, stats?.messages_24h],
    [m.conversationsOnline, stats?.online_rooms],
    [m.minute, currentMinute],
  ];

  return (
    <div className="av-live-stage">
      {/* 100% full-bleed WebGL 3D hyperbolic wormhole canvas */}
      <RelayWormholeCanvas
        onlineRooms={stats?.online_rooms ?? 0}
        isLive={isLive}
        isOffline={isOffline}
        burst={burst}
        ariaLabel={m.exchange}
      />

      {/* De-emphasized full-width HUD overlaid over the canvas */}
      <div className="av-live-hud">
        <div className="av-live-top">
          {/* Top-left: quiet title, live status dot & subtitle */}
          <div className="min-w-0">
            <div className="flex items-center gap-2.5">
              <h2 className="text-[15px] font-medium tracking-tight text-av-text/85">
                {m.title}
              </h2>
              <span className="av-live-status" data-live={isLive}>
                {isLive ? m.liveBadge : isOffline ? m.unavailable : "…"}
              </span>
            </div>
            <p className="mt-1 text-xs text-av-muted">{m.subtitle}</p>
          </div>

          {/* Top-right: single quiet mono KPI row */}
          <dl className="flex flex-wrap items-baseline gap-x-6 gap-y-2 sm:gap-x-8">
            {metrics.map(([label, count]) => (
              <div key={label} className="flex items-baseline gap-2 sm:flex-col sm:items-end sm:gap-0.5">
                <dt className="text-[11px] text-av-muted">{label}</dt>
                <dd className="font-mono text-sm font-medium tracking-tight tabular-nums text-av-text/80 sm:text-[15px]">
                  {count !== undefined ? count.toLocaleString() : "—"}
                </dd>
              </div>
            ))}
          </dl>
        </div>

        {/* Bottom edge: 100% full-width 30-min bar chart + quiet directional legend */}
        <TrafficHistoryBar
          values={stats?.per_minute}
          burstSeq={burst.seq}
          historyLabel={m.history}
          peakLabel={m.peak}
          nowLabel={m.now}
          minutesAgoTemplate={m.minutesAgo}
          toHostLabel={m.toHost}
          toClientLabel={m.toClient}
          interactHint={m.interactHint}
        />
      </div>
    </div>
  );
}
