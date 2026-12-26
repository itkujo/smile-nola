import { useEffect, useState } from 'react'
import s from './HeroCycler.module.css'
import { cx } from '@/lib/cx'

interface Props {
  /** The first word shows until the first wipe. */
  words: ReadonlyArray<string>
  /** Punctuation held to the right of the word. */
  trailing?: string
  /** How long each word stays. */
  holdMs?: number
  /** Wait before the first wipe, so the headline can finish arriving. */
  startDelayMs?: number
}

const WIPE_MS = 1060

/**
 * The word in the hero headline that changes with a left-to-right wipe and a
 * gold light bar. Holds still for visitors who prefer reduced motion.
 */
export function HeroCycler({
  words,
  trailing = '.',
  holdMs = 2800,
  startDelayMs = 2800,
}: Props) {
  const [active, setActive] = useState(0)
  const [leaving, setLeaving] = useState<number | null>(null)
  const count = words.length

  useEffect(() => {
    if (count < 2) return
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
    let i = 0
    let next: ReturnType<typeof setTimeout>
    let settle: ReturnType<typeof setTimeout>
    const advance = () => {
      setLeaving(i)
      i = (i + 1) % count
      setActive(i)
      settle = setTimeout(() => setLeaving(null), WIPE_MS)
      next = setTimeout(advance, holdMs)
    }
    next = setTimeout(advance, startDelayMs)
    return () => {
      clearTimeout(next)
      clearTimeout(settle)
    }
  }, [count, holdMs, startDelayMs])

  // The longest word holds the width, so the sentence never reflows.
  const longest = words.reduce((a, b) => (a.length >= b.length ? a : b), '')

  return (
    <span className={cx(s.snCycler, leaving !== null && s.isWiping)}>
      <span className={s.sizer} aria-hidden="true">
        {longest}
      </span>
      {words.map((w, i) => (
        <span
          key={w}
          className={cx(
            s.word,
            i === active && s.isActive,
            i === leaving && s.isLeaving,
          )}
        >
          {w}
        </span>
      ))}
      <span className={s.period} aria-hidden="true">
        {trailing}
      </span>
      <span className="sr-only">
        {words.join(', ')}
        {trailing}
      </span>
    </span>
  )
}
