// Small shared controls for the download section: segmented picker and copy-to-clipboard rows.
import { useEffect, useRef, useState, type ReactNode } from 'react';
import { CheckCircle, Copy } from '@phosphor-icons/react';

interface SegmentedProps<T extends string> {
  label: string;
  options: { value: T; label: ReactNode }[];
  value: T;
  onChange: (value: T) => void;
  /** Stretch options to fill the row. */
  fill?: boolean;
}

export function Segmented<T extends string>({ label, options, value, onChange, fill }: SegmentedProps<T>) {
  return (
    <div
      role="group"
      aria-label={label}
      className={`${fill ? 'flex w-full' : 'inline-flex'} rounded-full border border-av-border bg-av-bg-2 p-1`}
    >
      {options.map((option) => {
        const active = option.value === value;
        return (
          <button
            key={option.value}
            type="button"
            aria-pressed={active}
            onClick={() => onChange(option.value)}
            className={`inline-flex h-9 items-center justify-center gap-1.5 rounded-full border px-3 text-sm transition-colors cursor-pointer ${
              fill ? 'flex-1' : ''
            } ${
              active
                ? 'border-av-border bg-av-bg font-medium text-av-text'
                : 'border-transparent text-av-text-2 hover:text-av-text'
            }`}
          >
            {option.label}
          </button>
        );
      })}
    </div>
  );
}

/** Copies text and reports `copied` for a moment afterwards. */
export function useCopy(): [boolean, (text: string) => void] {
  const [copied, setCopied] = useState(false);
  const timer = useRef<number | null>(null);

  useEffect(() => () => {
    if (timer.current) window.clearTimeout(timer.current);
  }, []);

  const copy = (text: string) => {
    navigator.clipboard?.writeText(text).then(
      () => {
        setCopied(true);
        if (timer.current) window.clearTimeout(timer.current);
        timer.current = window.setTimeout(() => setCopied(false), 1600);
      },
      () => {},
    );
  };

  return [copied, copy];
}

export function CopyIcon({ copied }: { copied: boolean }) {
  return copied ? <CheckCircle size={16} weight="fill" className="text-[var(--status-success)]" /> : <Copy size={16} />;
}

interface CommandProps {
  command: string;
  copyLabel: string;
  copiedLabel: string;
}

export function Command({ command, copyLabel, copiedLabel }: CommandProps) {
  const [copied, copy] = useCopy();
  return (
    <div className="flex items-center gap-1 rounded-xl border border-av-border bg-av-bg-2 py-1 pl-3 pr-1">
      <code className="av-no-scrollbar min-w-0 flex-1 overflow-x-auto whitespace-nowrap font-mono text-[13px] text-av-text">
        {command}
      </code>
      <button
        type="button"
        onClick={() => copy(command)}
        aria-label={copied ? copiedLabel : copyLabel}
        title={copied ? copiedLabel : copyLabel}
        className="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-md text-av-text-2 transition-colors hover:bg-av-bg hover:text-av-text cursor-pointer"
      >
        <CopyIcon copied={copied} />
      </button>
    </div>
  );
}
