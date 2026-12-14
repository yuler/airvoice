/**
 * Skeleton loading shell shown while the lazy Remotion Player chunk loads.
 * Mirrors the Mac + iPhone stage and controls bar.
 */
export function IntroLoadingShell({ label }: { label: string }) {
  return (
    <div className="av-promo-loading" role="status" aria-live="polite" aria-busy="true">
      <div className="av-promo-loading-stage" aria-hidden="true">
        <div className="av-promo-loading-mac" />
        <div className="av-promo-loading-phone" />
      </div>

      <div className="av-promo-loading-center">
        <span className="av-promo-loading-spinner" aria-hidden="true" />
        <span className="av-promo-loading-label">{label}</span>
      </div>

      <div className="av-promo-loading-controls" aria-hidden="true">
        <span className="av-promo-loading-dot" />
        <span className="av-promo-loading-track" />
        <span className="av-promo-loading-time" />
      </div>
    </div>
  );
}
