// Shared SVG building blocks for HowItWorksDiagram (desktop + mobile layouts).
const ACCENT = 'var(--accent-blue)';
const BORDER = 'var(--border-default)';
const BG = 'var(--background-primary)';
const BG2 = 'var(--background-secondary)';
const TEXT = 'var(--primary-text)';
const TEXT2 = 'var(--secondary-text)';
const MUTED = 'var(--muted-text)';

interface At {
  x: number;
  y: number;
}

export function RolePill({ cx, y, text }: { cx: number; y: number; text: string }) {
  return (
    <g transform={`translate(${cx - 36}, ${y})`}>
      <rect width="72" height="18" rx="9" fill={BG} stroke={BORDER} />
      <text x="36" y="12.5" textAnchor="middle" fontSize="9" fontWeight="600" letterSpacing="0.08em" fill={TEXT2} className="hiw-mono">
        {text}
      </text>
    </g>
  );
}

export function Phone({ x, y, sampleText }: At & { sampleText: string }) {
  const bars = [10, 18, 24, 16, 10];
  return (
    <g transform={`translate(${x}, ${y})`}>
      <rect width="88" height="156" rx="16" fill={BG} stroke={BORDER} strokeWidth="1.5" />
      <rect x="8" y="10" width="72" height="128" rx="10" fill={BG2} />
      <text x="16" y="24" fontSize="7" fill={MUTED} className="hiw-mono hiw-net-wifi">Wi‑Fi</text>
      <text x="16" y="24" fontSize="7" fill={MUTED} className="hiw-mono hiw-net-cell">5G</text>
      <text x="44" y="64" textAnchor="middle" fontSize="9" fontWeight="600" fill={TEXT} className="hiw-phone-text">
        {sampleText}
      </text>
      <g className="hiw-voice">
        <g>
          {bars.map((h, i) => (
            <rect key={i} className="hiw-bar" x={27.5 + i * 8} y={96 - h / 2} width="3" height={h} rx="1.5" fill={ACCENT} />
          ))}
        </g>
        <circle cx="44" cy="122" r="9" fill={BG} stroke={ACCENT} strokeWidth="1.25" />
      </g>
      <rect x="42" y="117" width="4" height="7" rx="2" fill="none" stroke={TEXT2} strokeWidth="1.2" />
      <path d="M40 122.5 a4 4 0 0 0 8 0 M44 126.5 v1.5" fill="none" stroke={TEXT2} strokeWidth="1.2" strokeLinecap="round" />
      <rect x="32" y="146" width="24" height="3" rx="1.5" fill={BORDER} />
    </g>
  );
}

export function Pc({ x, y, sampleText }: At & { sampleText: string }) {
  return (
    <g transform={`translate(${x}, ${y})`}>
      <rect width="140" height="96" rx="12" fill={BG} stroke={BORDER} strokeWidth="1.5" />
      <rect x="8" y="8" width="124" height="72" rx="6" fill={BG2} />
      {[18, 26, 34].map((cx) => (
        <circle key={cx} cx={cx} cy="18" r="2" fill={BORDER} />
      ))}
      <g transform="translate(72, 11.5)">
        <rect width="54" height="13" rx="6.5" fill={BG} stroke={ACCENT} strokeOpacity="0.6" />
        <text x="27" y="9.2" textAnchor="middle" fontSize="7" fontWeight="600" fill={ACCENT} className="hiw-mono hiw-pill-lan">LAN</text>
        <text x="27" y="9.2" textAnchor="middle" fontSize="7" fontWeight="600" fill={ACCENT} className="hiw-mono hiw-pill-relay">Relay · E2E</text>
      </g>
      <rect x="16" y="33" width="44" height="3" rx="1.5" fill={BORDER} />
      <rect x="16" y="40" width="64" height="3" rx="1.5" fill={BORDER} opacity="0.6" />
      <rect x="14" y="51" width="112" height="20" rx="6" fill={BG} stroke={BORDER} strokeWidth="0.75" />
      <foreignObject x="20" y="51" width="104" height="20">
        <div
          xmlns="http://www.w3.org/1999/xhtml"
          className="hiw-mono"
          style={{ display: 'flex', alignItems: 'center', height: '20px', fontSize: '10px', fontWeight: 600, color: 'var(--primary-text)' }}
        >
          <span className="hiw-typed">{sampleText}</span>
          <span className="hiw-cursor" style={{ color: 'var(--accent-blue)', fontWeight: 400 }}>|</span>
        </div>
      </foreignObject>
      <rect x="58" y="96" width="24" height="12" fill={BORDER} />
      <rect x="38" y="108" width="64" height="4" rx="2" fill={BORDER} />
    </g>
  );
}

interface RelayProps extends At {
  w: number;
  title: string;
  e2e: string;
  desc: string;
}

export function Relay({ x, y, w, title, e2e, desc }: RelayProps) {
  const cx = w / 2;
  return (
    <g transform={`translate(${x}, ${y})`}>
      <rect width={w} height="62" rx="12" fill={BG} stroke={BORDER} strokeWidth="1.5" />
      <rect width={w} height="62" rx="12" fill="none" stroke={ACCENT} strokeWidth="1.5" className="hiw-relay-hl" />
      <g transform={`translate(${cx}, 0)`}>
        <circle r="9" fill={BG} stroke={ACCENT} strokeWidth="1.25" />
        <rect x="-3.5" y="-1.5" width="7" height="5.5" rx="1.2" fill={ACCENT} />
        <path d="M-2 -1.5 V-3 a2 2 0 0 1 4 0 V-1.5" fill="none" stroke={ACCENT} strokeWidth="1.2" />
      </g>
      <text x={cx} y="26" textAnchor="middle" fontSize="11" fontWeight="600" fill={TEXT}>{title}</text>
      <text x={cx} y="41" textAnchor="middle" fontSize="9" fontWeight="600" fill={ACCENT}>{e2e}</text>
      <text x={cx} y="54" textAnchor="middle" fontSize="8.5" fill={MUTED}>{desc}</text>
    </g>
  );
}

/** Base, active and packet strokes for both routes. Draw before Relay so the box covers its segment. */
export function Routes({ lan, relay }: { lan: string; relay: string }) {
  return (
    <g fill="none" strokeLinecap="round">
      <path d={lan} stroke={BORDER} strokeWidth="2" />
      <path d={lan} stroke={ACCENT} strokeWidth="2" strokeOpacity="0.7" className="hiw-lan-active" />
      <path d={relay} stroke={BORDER} strokeWidth="1.5" strokeDasharray="4 5" />
      <path d={relay} stroke={ACCENT} strokeWidth="1.5" strokeOpacity="0.7" strokeDasharray="4 5" className="hiw-relay-active" />
      <path d={lan} pathLength={100} stroke={ACCENT} strokeWidth="5" className="hiw-pkt hiw-pkt-lan" />
      <path d={relay} pathLength={100} stroke={ACCENT} strokeWidth="5" className="hiw-pkt hiw-pkt-relay" />
    </g>
  );
}

export function LanCut({ cx, cy }: { cx: number; cy: number }) {
  return (
    <g transform={`translate(${cx}, ${cy})`} className="hiw-lan-cut">
      <circle r="8" fill={BG} stroke={BORDER} />
      <path d="M-3 -3 L3 3 M3 -3 L-3 3" stroke={MUTED} strokeWidth="1.4" strokeLinecap="round" />
    </g>
  );
}

export function Caption({ x, y, title, desc, anchor = 'middle' }: At & { title: string; desc: string; anchor?: 'start' | 'middle' }) {
  return (
    <g>
      <text x={x} y={y} textAnchor={anchor} fontSize="11" fontWeight="600" fill={TEXT}>{title}</text>
      <text x={x} y={y + 15} textAnchor={anchor} fontSize="9" fill={MUTED}>{desc}</text>
    </g>
  );
}
