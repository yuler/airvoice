import { Desktop, DeviceMobile, LockSimple, Broadcast } from "@phosphor-icons/react/ssr";
import { useEffect, useRef, useState } from "react";
import type { LiveTrafficMessages } from "../../i18n/messages";

interface Props {
  sent: number;
  returned: number;
  labels: LiveTrafficMessages;
}

export default function RelayFlow({ sent, returned, labels }: Props) {
  const track = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(0);
  useEffect(() => {
    const observer = new ResizeObserver(([entry]) => setWidth(entry.contentRect.width));
    observer.observe(track.current!);
    return () => observer.disconnect();
  }, []);

  const mid = width / 2;
  const routes = [
    { packet: "text", count: sent, delay: 0,
      path: `M0 88 Q${mid / 2} 0 ${mid} 88 Q${mid * 1.5} 0 ${width} 88` },
    { packet: "ack", count: returned, delay: sent ? 1 : 0,
      path: `M${width} 88 Q${mid * 1.5} 176 ${mid} 88 Q${mid / 2} 176 0 88` },
  ];

  return (
    <figure className="av-flow" aria-label={labels.exchange}>
      <div className="av-flow-track" ref={track} aria-hidden="true">
        {width > 0 && (
          <>
            <svg className="av-flow-routes" width="100%" height="176">
              {routes.map(({ path }) => <path key={path} d={path} />)}
            </svg>
            {routes.map(({ packet, count, delay, path }) => count > 0 && (
              <div key={packet} style={{ animationDelay: delay + "s" }}>
                {Array.from({ length: Math.min(8, 3 + Math.ceil(Math.sqrt(count))) }, (_, i) => (
                  <i key={i} className="av-particle" style={{
                    offsetPath: 'path("' + path + '")',
                    animationDelay: delay + i * 0.032 + "s",
                    opacity: 1 - i * 0.1,
                  }} />
                ))}
                <span className="av-packet" style={{ offsetPath: 'path("' + path + '")' }}>
                  <LockSimple size={13} weight="bold" />
                  {packet}
                </span>
              </div>
            ))}
          </>
        )}
        <span className="av-node av-phone"><DeviceMobile /></span>
        <span className="av-node av-hub">
          <Broadcast />
          {routes.map(({ packet, count, delay }) => count > 0 && (
            <i key={packet} className="av-hop" style={{ animationDelay: delay + "s" }} />
          ))}
          <span>{labels.relayHub}</span>
        </span>
        <span className="av-node av-desktop"><Desktop /></span>
      </div>
      <figcaption className="text-center text-xs text-av-text-2">{labels.illustration}</figcaption>
    </figure>
  );
}
