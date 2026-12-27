import React from 'react';
import { Img, staticFile } from 'remotion';
import { Soundwave, StatusDot } from '../components';
import { useCopy } from '../lang';
import { color, mono, sans } from '../theme';

type DesktopPaneProps = {
  width: number;
  height: number;
  connected: boolean;
  pasted: boolean;
  style?: React.CSSProperties;
};

const MicSvg: React.FC<{ size?: number; stroke?: string }> = ({ size = 16, stroke = color.blue }) => (
  <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke={stroke} strokeWidth={2.2} strokeLinecap="round" strokeLinejoin="round">
    <rect x="9" y="3" width="6" height="11" rx="3" />
    <path d="M5 11a7 7 0 0 0 14 0M12 18v3" />
  </svg>
);

const pillStyle: React.CSSProperties = {
  fontFamily: mono,
  fontSize: 15,
  fontWeight: 500,
  padding: '3px 10px',
  borderRadius: 7,
  border: `1px solid ${color.border}`,
  background: color.bg,
  color: color.secondary,
};

export const DesktopPane: React.FC<DesktopPaneProps> = ({ width, height, connected, pasted, style }) => {
  const copy = useCopy();
  const logs = [
    '[09:41:02] [airvoice] listening on LAN :7655',
    ...(connected
      ? [
          '[09:41:05] [airvoice] peer online',
          '[09:41:05] [airvoice] hello from device="iPhone" app="0.6.35"',
          '[09:41:05] [airvoice] hello reply host=MacBook os=darwin',
        ]
      : []),
    ...(pasted ? ['[09:41:11] [airvoice] pasted → Notes'] : []),
  ];

  return (
    <div
      style={{
        width,
        height,
        borderRadius: 18,
        overflow: 'hidden',
        display: 'flex',
        flexDirection: 'column',
        background: color.bg,
        border: `1px solid ${color.border}`,
        boxShadow: '0 40px 120px rgba(15,23,42,0.18), 0 8px 24px rgba(15,23,42,0.08)',
        fontFamily: sans,
        color: color.text,
        ...style,
      }}
    >
      {/* Title bar */}
      <div
        style={{
          height: 58,
          flexShrink: 0,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          padding: '0 22px',
          borderBottom: `1px solid ${color.border}`,
        }}
      >
        <div style={{ display: 'flex', gap: 9 }}>
          {['#ff5f57', '#febc2e', '#28c840'].map((c) => (
            <div key={c} style={{ width: 13, height: 13, borderRadius: 7, background: c }} />
          ))}
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 10, fontSize: 20, fontWeight: 700 }}>
          <div
            style={{
              position: 'relative',
              width: 34,
              height: 34,
              borderRadius: 9,
              background: '#0d0d0f',
              color: '#ffffff',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
            }}
          >
            <Soundwave size={20} stroke="#ffffff" strokeWidth={2.2} />
            <div style={{ position: 'absolute', top: 4, right: 4, width: 5, height: 5, borderRadius: 3, background: color.blue }} />
          </div>
          <span>Airvoice</span>
        </div>
        <div
          style={{
            width: 36,
            height: 36,
            borderRadius: 9,
            border: `1px solid ${color.border}`,
            background: color.bg2,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            color: color.secondary,
            fontSize: 18,
          }}
        >
          ⚙
        </div>
      </div>

      {/* 3-row status card */}
      <div
        style={{
          margin: '16px 24px 0',
          padding: '10px 18px',
          borderRadius: 14,
          border: `1px solid ${color.border}`,
          background: color.bg2,
          display: 'flex',
          flexDirection: 'column',
          gap: 9,
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 10, fontSize: 17, fontWeight: 500 }}>
            <StatusDot on={connected} size={11} />
            <span>{connected ? `${copy.connected} · iPhone` : copy.waiting}</span>
          </div>
          <span style={pillStyle}>LAN :7655</span>
        </div>
        <div style={{ height: 1, background: color.border }} />
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 10, fontSize: 17, fontWeight: 500 }}>
            <span>Relay · E2E</span>
            <span style={{ ...pillStyle, color: color.blue }}>{copy.relayOfficial}</span>
          </div>
          <div
            style={{
              width: 44,
              height: 24,
              borderRadius: 12,
              background: color.blue,
              padding: 2,
              display: 'flex',
              justifyContent: 'flex-end',
              alignItems: 'center',
            }}
          >
            <div style={{ width: 20, height: 20, borderRadius: 10, background: '#ffffff' }} />
          </div>
        </div>
        <div style={{ height: 1, background: color.border }} />
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 9, fontSize: 17, fontWeight: 500 }}>
            <MicSvg size={17} />
            <span>{copy.remoteVoice}</span>
          </div>
          <span style={{ ...pillStyle, color: color.blue }}>Shift+Cmd+A</span>
        </div>
      </div>

      {/* Split body: left QR + right device card & logs */}
      <div style={{ flex: 1, display: 'flex', gap: 22, padding: '18px 24px', minHeight: 0 }}>
        <div
          style={{
            width: 390,
            flexShrink: 0,
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'center',
            justifyContent: 'center',
            gap: 12,
            textAlign: 'center',
          }}
        >
          <div>
            <div style={{ fontSize: 25, fontWeight: 700, letterSpacing: '-0.02em' }}>{copy.pairTitle}</div>
            <div style={{ fontSize: 15, color: color.secondary, marginTop: 4 }}>{copy.pairSubtitle}</div>
          </div>
          <div
            style={{
              width: 196,
              height: 196,
              padding: 14,
              borderRadius: 16,
              background: '#ffffff',
              border: `1px solid ${color.border}`,
            }}
          >
            <Img src={staticFile('qrcode.svg')} style={{ width: '100%', height: '100%' }} />
          </div>
          <div style={{ fontFamily: mono, fontSize: 14, color: color.secondary }}>LAN + relay-airvoice.yuler.cc</div>
        </div>

        <div style={{ flex: 1, display: 'flex', flexDirection: 'column', gap: 14, minWidth: 0 }}>
          {connected && (
            <div
              style={{
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                padding: '14px 18px',
                borderRadius: 14,
                border: `2px solid ${color.blue}`,
                background: color.bg2,
              }}
            >
              <div>
                <div style={{ fontSize: 20, fontWeight: 700 }}>iPhone</div>
                <div style={{ fontFamily: mono, fontSize: 14, color: color.muted, marginTop: 3 }}>192.168.1.42</div>
              </div>
              <div style={{ display: 'flex', alignItems: 'center', gap: 9 }}>
                <span
                  style={{
                    display: 'inline-flex',
                    alignItems: 'center',
                    gap: 5,
                    padding: '4px 10px',
                    borderRadius: 7,
                    border: `1px solid ${color.blue}`,
                    color: color.blue,
                    fontSize: 14,
                    fontWeight: 600,
                  }}
                >
                  <MicSvg size={14} />
                  {copy.voiceTag}
                </span>
                <span style={{ ...pillStyle, color: color.green, fontWeight: 600 }}>LAN</span>
                <StatusDot on size={11} />
              </div>
            </div>
          )}

          <div
            style={{
              flex: 1,
              padding: '14px 18px',
              borderRadius: 14,
              border: `1px solid ${color.border}`,
              background: color.bg2,
              fontFamily: mono,
              fontSize: 14.5,
              lineHeight: 1.65,
              color: color.secondary,
              overflow: 'hidden',
            }}
          >
            {logs.map((line) => (
              <div key={line}>{line}</div>
            ))}
          </div>
        </div>
      </div>

      {/* Footer */}
      <div
        style={{
          height: 48,
          flexShrink: 0,
          padding: '0 24px',
          borderTop: `1px solid ${color.border}`,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          fontFamily: mono,
          fontSize: 15,
          color: color.muted,
        }}
      >
        <span>v0.6.35</span>
        {connected && (
          <span
            style={{
              fontFamily: sans,
              fontSize: 15,
              fontWeight: 600,
              color: color.red,
              padding: '5px 14px',
              borderRadius: 8,
              border: `1px solid ${color.border}`,
              background: color.bg2,
            }}
          >
            {copy.disconnect}
          </span>
        )}
      </div>
    </div>
  );
};
