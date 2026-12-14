import { type CSSProperties } from 'react';
import type { HowItWorksMessages } from '../../i18n/messages';
import { Caption, LanCut, Pc, Phone, Relay, RolePill, Routes } from './HowItWorksDiagramParts';
import './how-it-works-diagram.css';

interface HowItWorksDiagramProps {
  labels: HowItWorksMessages['diagram'];
}

// Phone (client) → PC (server), over LAN directly or through the E2E relay.
export default function HowItWorksDiagram({ labels: l }: HowItWorksDiagramProps) {
  const isCjk = /[\u3040-\u30ff\u4e00-\u9fff]/.test(l.sampleText);
  const style = { '--hiw-typed-width': isCjk ? '52px' : '74px' } as CSSProperties;

  return (
    <div className="relative w-full select-none" style={style}>
      {/* Desktop: horizontal (>= sm) */}
      <div className="mx-auto hidden w-full max-w-4xl sm:block">
        <svg viewBox="44 10 712 288" className="hiw-svg h-auto w-full" role="img" aria-label={l.ariaLabel}>
          <Routes
            lan="M 170 170 L 578 170"
            relay="M 162 130 C 236 130 236 51 299 51 L 449 51 C 512 51 512 140 586 140"
          />
          <LanCut cx={374} cy={170} />
          <Caption x={374} y={194} title={l.lan} desc={l.lanDesc} />
          <Relay x={299} y={20} w={150} title={l.relay} e2e={l.e2e} desc={l.relayDesc} />

          <RolePill cx={114} y={64} text={l.client} />
          <Phone x={70} y={92} sampleText={l.sampleText} />
          <Caption x={114} y={272} title={l.phone} desc={l.phoneDesc} />

          <RolePill cx={660} y={92} text={l.server} />
          <Pc x={590} y={120} sampleText={l.sampleText} />
          <Caption x={660} y={272} title={l.pc} desc={l.pcDesc} />
        </svg>
      </div>

      {/* Mobile: vertical (< sm) */}
      <div className="mx-auto w-full max-w-[320px] sm:hidden">
        <svg viewBox="0 0 320 570" className="hiw-svg h-auto w-full" role="img" aria-label={l.ariaLabel}>
          <Routes
            lan="M 84 222 L 84 402"
            relay="M 132 180 C 230 180 256 220 256 281 L 256 343 C 256 400 240 470 158 470"
          />
          <LanCut cx={84} cy={312} />
          <Caption x={98} y={308} title={l.lan} desc={l.lanDesc} anchor="start" />
          <Relay x={194} y={281} w={124} title={l.relay} e2e={l.e2e} desc={l.relayDesc} />

          <RolePill cx={84} y={24} text={l.client} />
          <Phone x={40} y={50} sampleText={l.sampleText} />
          <Caption x={144} y={104} title={l.phone} desc={l.phoneDesc} anchor="start" />

          <RolePill cx={84} y={410} text={l.server} />
          <Pc x={14} y={436} sampleText={l.sampleText} />
          <Caption x={166} y={502} title={l.pc} desc={l.pcDesc} anchor="start" />
        </svg>
      </div>
    </div>
  );
}
