import React from 'react';
import { interpolateColors, useCurrentFrame } from 'remotion';
import { StatusDot } from '../components';
import { useCopy } from '../lang';
import { color, mono, sans } from '../theme';

export const PHONE_WIDTH = 360;
export const PHONE_HEIGHT = 740;

type PhoneProps = {
  connected: boolean;
  text: string;
  listening: number;
  pressed: number;
  scanning: number;
};

const KEY_ROWS = [
  ['Q', 'W', 'E', 'R', 'T', 'Y', 'U', 'I', 'O', 'P'],
  ['A', 'S', 'D', 'F', 'G', 'H', 'J', 'K', 'L'],
  ['Z', 'X', 'C', 'V', 'B', 'N', 'M'],
];

const PaperPlane: React.FC<{ fill: string }> = ({ fill }) => (
  <svg width={15} height={15} viewBox="0 0 24 24" fill={fill}>
    <path d="M2.5 20.5 22 12 2.5 3.5 2.5 10l13 2-13 2z" />
  </svg>
);

const MicIcon: React.FC<{ stroke: string; size?: number }> = ({ stroke, size = 15 }) => (
  <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke={stroke} strokeWidth={2.2} strokeLinecap="round" strokeLinejoin="round">
    <rect x="9" y="3" width="6" height="11" rx="3" />
    <path d="M5 11a7 7 0 0 0 14 0M12 18v3" />
  </svg>
);

const MiniWaves: React.FC<{ active: boolean; count?: number; height?: number }> = ({ active, count = 5, height = 16 }) => {
  const frame = useCurrentFrame();
  return (
    <div style={{ display: 'flex', gap: 3, alignItems: 'center', height, opacity: active ? 1 : 0.35 }}>
      {Array.from({ length: count }, (_, i) => {
        const amp = active
          ? 0.35 + 0.65 * Math.abs(Math.sin(frame / 4 + i * 0.95))
          : 0.3;
        return (
          <div
            key={i}
            style={{
              width: 3,
              height: Math.max(4, height * amp),
              borderRadius: 2,
              background: color.blue,
            }}
          />
        );
      })}
    </div>
  );
};

const Viewfinder: React.FC<{ opacity: number }> = ({ opacity }) => {
  const copy = useCopy();
  const frame = useCurrentFrame();
  if (opacity <= 0.01) return null;
  return (
    <div
      style={{
        position: 'absolute',
        inset: '54px 0 0 0',
        opacity,
        display: 'flex',
        flexDirection: 'column',
        zIndex: 4,
      }}
    >
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          padding: '12px 16px',
          borderTopLeftRadius: 22,
          borderTopRightRadius: 22,
          background: color.bg,
          borderBottom: `1px solid ${color.border}`,
        }}
      >
        <span
          style={{
            padding: '5px 13px',
            borderRadius: 999,
            border: `1px solid ${color.border}`,
            background: color.bg2,
            fontSize: 13,
            fontWeight: 500,
          }}
        >
          {copy.cancel}
        </span>
        <span style={{ fontSize: 14, fontWeight: 700 }}>{copy.scan}</span>
        <span style={{ width: 34 }} />
      </div>
      <div
        style={{
          flex: 1,
          display: 'flex',
          flexDirection: 'column',
          alignItems: 'center',
          justifyContent: 'space-between',
          padding: '28px 20px 38px',
          background: 'linear-gradient(155deg, #6d5c45 0%, #584a38 45%, #3d3327 100%)',
          color: '#ffffff',
        }}
      >
        <div style={{ fontSize: 14, opacity: 0.9 }}>{copy.scanTopHint}</div>
        <div
          style={{
            position: 'relative',
            width: 196,
            height: 196,
            borderRadius: 26,
            border: '3px solid rgba(255,255,255,0.92)',
            background: 'rgba(255,255,255,0.06)',
          }}
        >
          <div
            style={{
              position: 'absolute',
              left: 16,
              right: 16,
              top: 18 + ((frame * 4) % 156),
              height: 3,
              borderRadius: 2,
              background: color.blue,
              boxShadow: `0 0 14px ${color.blue}`,
            }}
          />
        </div>
        <div style={{ fontSize: 13, opacity: 0.9 }}>{copy.scanHint}</div>
        <div
          style={{
            padding: '10px 22px',
            borderRadius: 999,
            background: color.blue,
            color: '#ffffff',
            fontSize: 14,
            fontWeight: 600,
            boxShadow: '0 8px 22px rgba(0,110,254,0.4)',
          }}
        >
          {copy.pasteLink}
        </div>
      </div>
    </div>
  );
};

export const Phone: React.FC<PhoneProps> = ({ connected, text, listening, pressed, scanning }) => {
  const copy = useCopy();
  const isListening = listening > 0.2;

  return (
    <div
      style={{
        width: PHONE_WIDTH,
        height: PHONE_HEIGHT,
        borderRadius: 56,
        padding: 10,
        background: '#151518',
        boxShadow: '0 50px 120px rgba(15,23,42,0.28), 0 10px 30px rgba(15,23,42,0.12)',
      }}
    >
      <div
        style={{
          position: 'relative',
          width: '100%',
          height: '100%',
          borderRadius: 46,
          overflow: 'hidden',
          background: '#f5f5f7',
          fontFamily: sans,
          color: color.text,
          display: 'flex',
          flexDirection: 'column',
        }}
      >
        {/* Status bar + Dynamic Island */}
        <div
          style={{
            height: 54,
            flexShrink: 0,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            padding: '0 28px',
            fontSize: 16,
            fontWeight: 600,
          }}
        >
          <span>9:41</span>
          <div style={{ width: 26, height: 12, borderRadius: 4, border: `1.5px solid ${color.text}`, padding: 1.5 }}>
            <div style={{ width: '78%', height: '100%', borderRadius: 2, background: color.text }} />
          </div>
        </div>
        <div style={{ position: 'absolute', top: 13, left: '50%', marginLeft: -52, width: 104, height: 28, borderRadius: 14, background: '#000' }} />

        {/* Liquid Glass top pill row */}
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '4px 14px 10px' }}>
          <div
            style={{
              display: 'inline-flex',
              alignItems: 'center',
              gap: 7,
              height: 36,
              padding: '0 13px',
              borderRadius: 999,
              background: color.bg,
              border: `1px solid ${color.border}`,
              boxShadow: '0 3px 10px rgba(0,0,0,0.05)',
              fontSize: 14,
              fontWeight: 700,
            }}
          >
            <StatusDot on={connected} size={9} />
            <span>{copy.host}</span>
            <span
              style={{
                padding: '2px 6px',
                borderRadius: 5,
                background: 'rgba(0,110,254,0.1)',
                color: color.blue,
                fontFamily: mono,
                fontSize: 11,
                fontWeight: 700,
              }}
            >
              LAN
            </span>
            <svg width={10} height={13} viewBox="0 0 12 14" fill="none" stroke={color.muted} strokeWidth={1.7} strokeLinecap="round" strokeLinejoin="round">
              <path d="M3 5 6 2l3 3M3 9l3 3 3-3" />
            </svg>
          </div>
          <div
            style={{
              display: 'inline-flex',
              alignItems: 'center',
              gap: 11,
              height: 36,
              padding: '0 13px',
              borderRadius: 999,
              background: color.bg,
              border: `1px solid ${color.border}`,
              boxShadow: '0 3px 10px rgba(0,0,0,0.05)',
              fontSize: 15,
            }}
          >
            <span>⊞</span>
            <span>⚙</span>
          </div>
        </div>

        {/* Editor card */}
        <div
          style={{
            flex: 1,
            margin: '0 14px',
            padding: '14px 16px',
            borderRadius: 18,
            background: color.bg,
            border: `1.5px solid ${isListening ? color.blue : color.border}`,
            fontSize: 18,
            lineHeight: 1.48,
            color: text ? color.text : color.muted,
          }}
        >
          {text || copy.placeholder}
        </div>

        {/* Action pills: Auto | Remote | Send ↵ */}
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, padding: '10px 14px 8px' }}>
          {[copy.auto, copy.remote].map((label) => (
            <div
              key={label}
              style={{
                height: 38,
                padding: '0 13px',
                borderRadius: 999,
                background: color.bg,
                border: `1px solid ${color.border}`,
                display: 'inline-flex',
                alignItems: 'center',
                fontSize: 13.5,
                fontWeight: 600,
              }}
            >
              {label}
            </div>
          ))}
          <div
            style={{
              flex: 1,
              height: 38,
              borderRadius: 999,
              background: interpolateColors(pressed, [0, 1], [color.blue, '#0055cc']),
              color: '#ffffff',
              display: 'flex',
              alignItems: 'center',
              overflow: 'hidden',
              transform: `scale(${1 - 0.05 * pressed})`,
            }}
          >
            <div style={{ flex: 1, display: 'flex', alignItems: 'center', justifyContent: 'center', gap: 6, fontSize: 14, fontWeight: 700 }}>
              <PaperPlane fill="#ffffff" />
              {copy.send}
            </div>
            <div style={{ width: 34, height: '100%', display: 'flex', alignItems: 'center', justifyContent: 'center', borderLeft: '1px solid rgba(255,255,255,0.28)', fontSize: 14 }}>
              ↵
            </div>
          </div>
        </div>

        {/* Shortcut bar */}
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, padding: '0 14px 10px' }}>
          <div style={{ width: 32, height: 32, borderRadius: 16, background: color.bg, border: `1px solid ${color.border}`, display: 'flex', alignItems: 'center', justifyContent: 'center', color: color.muted, fontSize: 13 }}>
            ⌫
          </div>
          <div
            style={{
              flex: 1,
              height: 32,
              padding: '0 12px',
              borderRadius: 999,
              background: color.bg,
              border: `1px solid ${color.border}`,
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              fontFamily: mono,
              fontSize: 11.5,
              fontWeight: 600,
            }}
          >
            <span>Esc</span>
            <span>Enter</span>
            <span>^J</span>
            <span>Tab</span>
            <span>⌘C</span>
          </div>
          <div style={{ width: 32, height: 32, borderRadius: 16, background: color.bg, border: `1px solid ${color.border}`, display: 'flex', alignItems: 'center', justifyContent: 'center', color: color.secondary, fontSize: 13 }}>
            ≡
          </div>
        </div>

        {/* Clean native iOS QWERTY keyboard */}
        <div
          style={{
            padding: '10px 8px 20px',
            borderTopLeftRadius: 22,
            borderTopRightRadius: 22,
            background: '#e5e5ea',
            display: 'flex',
            flexDirection: 'column',
            gap: 8,
          }}
        >
          <div style={{ display: 'flex', alignItems: 'center', gap: 10, padding: '0 6px 2px' }}>
            <div
              style={{
                width: 32,
                height: 32,
                borderRadius: 16,
                background: isListening ? color.blue : color.bg,
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                boxShadow: isListening ? '0 0 0 5px rgba(0,110,254,0.22)' : undefined,
              }}
            >
              <MicIcon stroke={isListening ? '#ffffff' : color.secondary} size={16} />
            </div>
            <MiniWaves active={isListening} count={7} height={18} />
          </div>

          {KEY_ROWS.map((row, rowIdx) => (
            <div
              key={rowIdx}
              style={{
                display: 'flex',
                gap: 5,
                padding: rowIdx === 1 ? '0 14px' : 0,
              }}
            >
              {rowIdx === 2 && (
                <div style={{ flex: 1.45, height: 34, borderRadius: 7, background: '#cfd0d6', display: 'flex', alignItems: 'center', justifyContent: 'center', fontSize: 13 }}>
                  ⇧
                </div>
              )}
              {row.map((k) => (
                <div
                  key={k}
                  style={{
                    flex: 1,
                    height: 34,
                    borderRadius: 7,
                    background: color.bg,
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    fontSize: 14,
                    fontWeight: 500,
                    boxShadow: '0 1px 0 rgba(0,0,0,0.16)',
                  }}
                >
                  {k}
                </div>
              ))}
              {rowIdx === 2 && (
                <div style={{ flex: 1.45, height: 34, borderRadius: 7, background: '#cfd0d6', display: 'flex', alignItems: 'center', justifyContent: 'center', fontSize: 13 }}>
                  ⌫
                </div>
              )}
            </div>
          ))}

          <div style={{ display: 'flex', gap: 5 }}>
            <div style={{ flex: 1.5, height: 34, borderRadius: 7, background: '#cfd0d6', display: 'flex', alignItems: 'center', justifyContent: 'center', fontSize: 12, fontWeight: 600 }}>
              123
            </div>
            <div style={{ flex: 4.5, height: 34, borderRadius: 7, background: color.bg, display: 'flex', alignItems: 'center', justifyContent: 'center', boxShadow: '0 1px 0 rgba(0,0,0,0.16)' }}>
              <MiniWaves active={isListening} count={5} height={14} />
            </div>
            <div style={{ flex: 1.9, height: 34, borderRadius: 7, background: '#cfd0d6', display: 'flex', alignItems: 'center', justifyContent: 'center', fontSize: 12, fontWeight: 600 }}>
              {copy.returnKey}
            </div>
          </div>
        </div>

        <Viewfinder opacity={scanning} />
      </div>
    </div>
  );
};
