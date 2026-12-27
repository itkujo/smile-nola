import type { Knobs } from './story'

const DRAWINGS = {
  bow: (
    <>
      <path d="M40 15C31 3 17 2 17 13s15 12 23 2C49 3 63 2 63 13s-15 12-23 2Z" />
      <path d="M38 18c-3 8-8 13-15 17M42 18c3 8 8 13 15 17" />
    </>
  ),
  candles: (
    <>
      <path d="M20 36V22h8v14M36 36V14h8v22M52 36V25h8v11M14 36h52" />
      <path d="M24 19c-3-3-1-5 0-8 1 3 3 5 0 8ZM40 11c-3-3-1-5 0-8 1 3 3 5 0 8ZM56 22c-3-3-1-5 0-8 1 3 3 5 0 8Z" />
    </>
  ),
  diamond: <path d="M40 10 50 20 40 30 30 20ZM4 20h20M56 20h20" />,
}

/** The small drawing that sits between a story page's sections. */
export function Ornament({ kind }: { kind: Knobs['ornament'] }) {
  return (
    <svg
      viewBox="0 0 80 40"
      width="80"
      height="40"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.25"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      {DRAWINGS[kind]}
    </svg>
  )
}
