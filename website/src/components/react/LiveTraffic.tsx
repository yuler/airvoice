import { useEffect, useState } from "react";
import type { LiveTrafficMessages } from "../../i18n/messages";
import RelayFlow from "./RelayFlow";
import "./live-traffic.css";

interface PublicRelayStats {
  online_rooms: number;
  messages_24h: number;
  per_minute: number[];
  to_host?: number;
  to_client?: number;
}

function useRelayStats(url: string) {
  const [stats, setStats] = useState<PublicRelayStats | null>();
  const [burst, setBurst] = useState({ sent: 0, returned: 0 });
  useEffect(() => {
    let previous: PublicRelayStats | undefined;
    let expiry: number | undefined;
    function clearBurst() {
      window.clearTimeout(expiry);
      setBurst({ sent: 0, returned: 0 });
    }
    function reset() {
      previous = undefined;
      clearBurst();
    }
    let pending: AbortController | undefined;
    async function poll() {
      if (pending || document.hidden) return;
      const controller = new AbortController();
      pending = controller;
      const timeout = window.setTimeout(() => controller.abort(), 4000);
      try {
        const response = await fetch(url, { signal: controller.signal, cache: "no-store" });
        if (!response.ok) throw new Error();
        const data: PublicRelayStats = await response.json();
        if (!Array.isArray(data.per_minute) || !data.per_minute.length ||
            !data.per_minute.every(Number.isFinite) ||
            !Number.isFinite(data.messages_24h) || !Number.isFinite(data.online_rooms)) {
          throw new Error();
        }
        if (!pending || document.hidden) return;
        setStats(data);
        // Only animate fresh forwards. Initial loads, reconnects, older relays
        // and counter resets establish a baseline without replaying traffic.
        const sent = (data.to_host ?? NaN) - (previous?.to_host ?? NaN);
        const returned = (data.to_client ?? NaN) - (previous?.to_client ?? NaN);
        previous = data;
        clearBurst();
        if (Number.isSafeInteger(sent) && Number.isSafeInteger(returned) &&
            sent >= 0 && returned >= 0 && sent + returned > 0) {
          setBurst({ sent, returned });
          expiry = window.setTimeout(clearBurst, 2200);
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
    const timer = window.setInterval(poll, 2500);
    return () => {
      document.removeEventListener("visibilitychange", reset);
      window.clearTimeout(expiry);
      window.clearInterval(timer);
      pending?.abort();
      pending = undefined;
    };
  }, [url]);
  return { stats, burst };
}

// Each bucket spans one minute. Advance the history between polls while
// keeping the open bucket connected to the right edge.
function History({ values }: { values: number[] }) {
  const peak = Math.max(1, ...values);
  const step = 1000 / values.length;
  const y = (value: number) => 96 - (value / peak) * 88;
  const points = values.map((value, i) => (i + 1) * step + "," + y(value));
  const last = y(values[values.length - 1]);
  const path = "M0," + y(values[0]) + " L" + points.join(" ") + " H" + (1000 + step);
  const [delay] = useState(() => -(Date.now() % 60000) + "ms");

  return (
    <svg viewBox="0 0 1000 100" preserveAspectRatio="none" aria-hidden="true">
      <defs>
        <linearGradient id="av-history-fill" x2="0" y2="1">
          <stop stopColor="currentColor" stopOpacity=".18" />
          <stop offset="1" stopColor="currentColor" stopOpacity=".02" />
        </linearGradient>
      </defs>
      <g className="av-history-scroll" style={{
        animationDelay: delay,
        transform: "translateX(-" + 100 / values.length + "%)",
      }}>
        <path d={path + " V100 H0 Z"} fill="url(#av-history-fill)" />
        <path d={path} stroke="currentColor" strokeWidth="2" vectorEffect="non-scaling-stroke" fill="none" />
      </g>
      <path d={"M994," + last + "h0"} stroke="currentColor" strokeWidth="6"
        strokeLinecap="round" vectorEffect="non-scaling-stroke" />
    </svg>
  );
}

interface Props {
  statsUrl: string;
  labels: LiveTrafficMessages;
}

export default function LiveTraffic({ statsUrl, labels: m }: Props) {
  const { stats, burst } = useRelayStats(statsUrl);
  return (
    <div className="av-live pt-14 md:pt-20">
      <div className="mx-auto max-w-6xl px-4 md:px-6">
        <div className="flex flex-wrap items-center gap-3">
          <h2 className="av-h2">{m.title}</h2>
          <span className="av-live-state" data-live={!!stats}>
            {stats ? m.liveBadge : stats === null ? m.unavailable : "…"}
          </span>
        </div>
        <p className="mt-3 text-sm text-av-text-2">{m.subtitle}</p>
        <dl className="mt-7 flex flex-wrap gap-x-10 gap-y-4 md:gap-x-16">
          {[[m.messages24h, stats?.messages_24h], [m.conversationsOnline, stats?.online_rooms]].map(
            ([label, count]) => (
              <div key={label}>
                <dt className="text-xs text-av-text-2">{label}</dt>
                <dd className="mt-1 font-mono text-2xl font-semibold tracking-tight md:text-3xl">
                  {count?.toLocaleString() ?? "—"}
                </dd>
              </div>
            )
          )}
        </dl>
      </div>
      <RelayFlow {...burst} labels={m} />
      <figure className="av-history">
        <figcaption className="mx-auto flex max-w-6xl justify-between gap-3 px-4 text-xs text-av-text-2 md:px-6">
          <span>{m.history}</span>
          <span>{m.minute} <b className="font-mono text-av-text">{stats?.per_minute.at(-1) ?? "—"}</b></span>
        </figcaption>
        {stats && <History key={Math.floor(Date.now() / 60000)} values={stats.per_minute} />}
      </figure>
    </div>
  );
}
