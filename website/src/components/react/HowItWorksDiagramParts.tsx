const accent = 'var(--accent-blue)';
const screen = 'var(--background-primary)';
const ink = 'var(--primary-text)';
const edge = 'var(--border-default)';

export function Phone({ sampleText }: { sampleText: string }) {
  return (
    <svg viewBox="0 0 130 256" className="hiw-device">
      <rect x="1" y="1" width="128" height="254" rx="27" fill="#24262a" stroke="#999da4" strokeWidth="2" />
      <rect x="6" y="6" width="118" height="244" rx="22" fill={screen} />
      <rect x="46" y="12" width="38" height="10" rx="5" fill="#171717" />
      <circle cx="77" cy="17" r="2" fill="#383d48" />
      <g fill={accent}>
        {[7, 13, 23, 14, 31, 49, 26, 12, 20, 38, 58, 33, 16, 25, 11, 17, 6].map((h, i) => (
          <rect key={i} className="hiw-bar" x={23 + i * 5} y={94 - h / 2}
            width="3.5" height={h} rx="2" style={{ animationDelay: `-${i * 0.31}s` }} />
        ))}
      </g>
      <text x="65" y="151" textAnchor="middle" fontSize="14" fill={ink}>{sampleText}</text>
      <circle cx="65" cy="204" r="23" fill={accent} opacity=".1" />
      <circle cx="65" cy="204" r="17" fill={accent} />
      <g fill="none" stroke="white" strokeWidth="1.6" strokeLinecap="round">
        <rect x="62" y="195" width="6" height="12" rx="3" />
        <path d="M59 204a6 6 0 0 0 12 0M65 210v3" />
      </g>
      <rect x="45" y="241" width="40" height="3" rx="2" fill={ink} />
    </svg>
  );
}

export function Laptop({ sampleText }: { sampleText: string }) {
  return (
    <svg viewBox="0 0 340 208" className="hiw-device">
      <defs>
        <linearGradient id="hiw-metal">
          <stop stopColor="#848891" />
          <stop offset=".04" stopColor="#e6e8ee" />
          <stop offset=".5" stopColor="#aeb2ba" />
          <stop offset=".96" stopColor="#e6e8ee" />
          <stop offset="1" stopColor="#848891" />
        </linearGradient>
      </defs>
      <rect x="21" y="2" width="298" height="194" rx="13" fill="#202126" stroke="#999da4" strokeWidth="2" />
      <rect x="28" y="9" width="284" height="177" rx="7" fill={screen} />
      <rect x="28" y="9" width="284" height="177" rx="7" fill={accent} opacity=".09" />
      <path d="M148 8h44v4q0 5-5 5h-34q-5 0-5-5Z" fill="#202126" />
      <rect x="51" y="34" width="238" height="129" rx="9" fill={screen} stroke={edge} />
      <path d="M51 57h238" stroke={edge} />
      {[64, 74, 84].map(x => <circle key={x} cx={x} cy="46" r="3" fill="var(--muted-text)" opacity=".55" />)}
      <path d="M74 132h158M74 145h98" stroke={edge} strokeWidth="5" strokeLinecap="round" />
      <foreignObject x="72" y="82" width="200" height="36">
        <span className="hiw-typing" style={{ animationTimingFunction: `steps(${sampleText.length})` }}>{sampleText}</span>
      </foreignObject>
      <path d="M1 192h338v5q-4 9-21 9H22q-17 0-21-9Z" fill="url(#hiw-metal)" />
      <path d="M141 192h58q-1 6-8 6h-42q-7 0-8-6" fill="#878b93" />
    </svg>
  );
}
