import { CheckCircle, Desktop, DeviceMobile, LockSimple, Broadcast } from "@phosphor-icons/react/ssr";
import { useEffect, useRef, useState } from "react";
import type { LiveTrafficMessages } from "../../i18n/messages";

interface Props {
  activity: number;
  labels: LiveTrafficMessages;
}

export default function RelayFlow({ activity, labels }: Props) {
  const track = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(0);
  useEffect(() => {
    const observer = new ResizeObserver(([entry]) => setWidth(entry.contentRect.width));
    observer.observe(track.current!);
    return () => observer.disconnect();
  }, []);

  const outbound = "M0 88 Q" + width / 2 + " -32 " + width + " 88";
  const inbound = "M" + width + " 88 Q" + width / 2 + " 208 0 88";
  const density = Math.min(12, 3 + Math.ceil(Math.sqrt(activity)));

  return (
    <figure className="av-flow" aria-label={labels.exchange}>
      <div className="av-flow-track" ref={track} aria-hidden="true">
        {width > 0 && (
          <>
            <svg className="av-flow-routes" width="100%" height="176">
              {[outbound, inbound].map((d) => <path key={d} d={d} />)}
            </svg>
            {[outbound, inbound].map((path, index) => (
              <div key={index} className={index ? "av-return" : "av-send"}>
                {Array.from({ length: density }, (_, i) => (
                  <i key={i} className="av-particle" style={{
                    offsetPath: 'path("' + path + '")',
                    animationDelay: i * 0.075 + "s",
                    filter: "opacity(" + (1 - i * 0.07) + ")",
                  }} />
                ))}
                <span className="av-packet" style={{ offsetPath: 'path("' + path + '")' }}>
                  <LockSimple size={13} weight="bold" />
                  {index ? "ack" : <span className="av-payload"><span>text</span><span>key</span></span>}
                </span>
              </div>
            ))}
          </>
        )}
        <span className="av-node av-phone"><DeviceMobile /></span>
        <span className="av-hub"><Broadcast size={20} />{labels.relayHub}</span>
        <span className="av-node av-desktop">
          <Desktop />
          <CheckCircle className="av-receipt" weight="fill" size={21} />
        </span>
      </div>
      <figcaption className="text-center text-xs text-av-text-2">{labels.illustration}</figcaption>
    </figure>
  );
}
