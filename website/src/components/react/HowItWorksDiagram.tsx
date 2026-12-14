import { Laptop, Phone } from './HowItWorksDiagramParts';

export function Signal({ relay }: { relay: boolean }) {
  return (
    <svg aria-hidden="true" viewBox="0 0 24 24" width="1em" height="1em" fill="none"
      stroke="currentColor" strokeWidth="1.8" strokeLinecap="round">
      {relay ? (
        <>
          <rect x="4.5" y="10" width="15" height="11" rx="3" />
          <path d="M7.5 10V7a4.5 4.5 0 0 1 9 0v3M12 15v2" />
        </>
      ) : (
        <path d="M2 8a16 16 0 0 1 20 0M5.5 12a10.5 10.5 0 0 1 13 0M9 16a5 5 0 0 1 6 0M12 20h.01" />
      )}
    </svg>
  );
}

export default function HowItWorksDiagram({ sampleText }: { sampleText: string }) {
  return (
    <div className="hiw-stage" aria-hidden="true">
      <Phone sampleText={sampleText} />
      <div className="hiw-route">
        <span className="hiw-node">
          <span className="hiw-direct"><Signal relay={false} /></span>
          <span className="hiw-relay"><Signal relay /></span>
        </span>
      </div>
      <Laptop sampleText={sampleText} />
    </div>
  );
}
