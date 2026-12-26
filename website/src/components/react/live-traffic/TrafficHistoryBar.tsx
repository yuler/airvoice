import { useState } from "react";

interface Props {
  values: number[] | undefined;
  burstSeq: number;
  historyLabel: string;
  peakLabel: string;
  nowLabel: string;
  minutesAgoTemplate: string;
  toHostLabel: string;
  toClientLabel: string;
  interactHint: string;
}

const BUCKET_COUNT = 30;

export default function TrafficHistoryBar({
  values,
  burstSeq,
  historyLabel,
  peakLabel,
  nowLabel,
  minutesAgoTemplate,
  toHostLabel,
  toClientLabel,
  interactHint,
}: Props) {
  const [activeIndex, setActiveIndex] = useState<number | null>(null);

  const buckets = values && values.length > 0 ? values.slice(-BUCKET_COUNT) : null;
  const count = buckets ? buckets.length : BUCKET_COUNT;
  const peak = buckets ? Math.max(0, ...buckets) : 0;
  const scalePeak = Math.max(1, peak);

  const inspectedIndex = activeIndex !== null && buckets && activeIndex < buckets.length ? activeIndex : null;
  const inspectedValue = inspectedIndex !== null && buckets ? buckets[inspectedIndex] : null;
  const inspectedOffset = inspectedIndex !== null ? count - 1 - inspectedIndex : 0;
  const inspectedTimeLabel =
    inspectedIndex === null
      ? null
      : inspectedOffset === 0
        ? nowLabel
        : minutesAgoTemplate.replace("{n}", String(inspectedOffset));

  return (
    <div className="av-history-scale">
      <div className="av-history-meta flex flex-wrap items-center justify-between gap-x-4 gap-y-1 text-[11px] text-av-muted">
        <div className="flex items-center gap-3 font-mono tabular-nums">
          <span className="font-sans">{historyLabel}</span>
          {inspectedValue !== null && inspectedTimeLabel ? (
            <span className="text-av-accent">
              {inspectedTimeLabel} · <b className="font-semibold">{inspectedValue.toLocaleString()}</b>
            </span>
          ) : (
            <span>
              {peakLabel}{" "}
              <b className="font-medium text-av-text-2">
                {buckets ? peak.toLocaleString() : "—"}
              </b>
            </span>
          )}
        </div>

        <div className="flex flex-wrap items-center gap-x-3.5 gap-y-1">
          <span className="inline-flex items-center gap-1.5 font-mono">
            <i className="av-legend-dot av-legend-dot-host" aria-hidden="true" />
            {toHostLabel}
          </span>
          <span className="inline-flex items-center gap-1.5 font-mono">
            <i className="av-legend-dot av-legend-dot-client" aria-hidden="true" />
            {toClientLabel}
          </span>
          <span className="hidden text-av-muted/80 sm:inline">· {interactHint}</span>
        </div>
      </div>

      <div
        className="av-history-bars"
        role="list"
        aria-label={historyLabel}
        onMouseLeave={() => setActiveIndex(null)}
      >
        {Array.from({ length: count }, (_, i) => {
          const val = buckets ? buckets[i] : 0;
          const isCurrent = i === count - 1;
          const isActive = inspectedIndex === i;
          const ratio = buckets ? val / scalePeak : 0;
          const heightPct = buckets ? (val > 0 ? Math.max(16, Math.round(ratio * 100)) : 8) : 8;
          const minsAgo = count - 1 - i;
          const label =
            minsAgo === 0
              ? `${nowLabel}: ${buckets ? val : "—"}`
              : `${minutesAgoTemplate.replace("{n}", String(minsAgo))}: ${buckets ? val : "—"}`;

          return (
            <button
              key={isCurrent ? `cur-${burstSeq}` : i}
              type="button"
              role="listitem"
              className="av-history-bar-slot"
              data-active={isActive || undefined}
              data-current={isCurrent && buckets ? "true" : undefined}
              data-nonzero={buckets && val > 0 ? "true" : undefined}
              data-burst={isCurrent && burstSeq > 0 ? "true" : undefined}
              aria-label={label}
              disabled={!buckets}
              onMouseEnter={() => setActiveIndex(i)}
              onFocus={() => setActiveIndex(i)}
              onBlur={() => setActiveIndex((prev) => (prev === i ? null : prev))}
            >
              <span className="av-history-bar-fill" style={{ height: `${heightPct}%` }} />
            </button>
          );
        })}
      </div>
    </div>
  );
}
