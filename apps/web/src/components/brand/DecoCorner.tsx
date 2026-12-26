import s from './DecoCorner.module.css'

type Position = 'tl' | 'tr' | 'bl' | 'br'

type Size = 'sm' | 'md' | 'lg'

interface Props {
  position: Position
  size?: Size
  /** Animate in with a slight scale + fade. */
  animate?: boolean
  /** Delay before the entrance animation, in ms. */
  delay?: number
  className?: string
}

/**
 * DecoCorner — Art Deco bracket placed in one corner of a container.
 * Designed to be absolutely positioned inside any element with
 * `position: relative`.
 */
export function DecoCorner(props: Props) {
  const {
    position,
    size = 'md',
    animate = false,
    delay = 0,
    className = '',
  } = props

  const SIZE_PX: Record<Size, number> = { sm: 24, md: 40, lg: 56 }
  const px = SIZE_PX[size]

  return (
    <span
      aria-hidden="true"
      className={`${s.decoCorner} ${s[`pos-${position}`]} ${animate ? s.isAnimated : ''} ${className}`}
      style={
        {
          '--size': `${px}px`,
          animationDelay: `${delay}ms`,
        } as React.CSSProperties
      }
    />
  )
}
