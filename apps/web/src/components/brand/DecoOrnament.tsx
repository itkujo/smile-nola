import s from './DecoOrnament.module.css'

interface Props {
  /** Opacity 0-1. Default 0.05. */
  opacity?: number
  /** Size as a CSS value relative to viewport. Default 120vh. */
  size?: string
  /** Seconds per full rotation. Default 180. */
  spin?: number
  className?: string
}

/**
 * DecoOrnament — slow-rotating Art Deco starburst, very low opacity, sized
 * to fill the viewport diagonal. Sits behind everything as ambient texture.
 *
 * One full rotation every 180s — near-imperceptible motion that nonetheless
 * makes the page feel alive.
 */
export function DecoOrnament(props: Props) {
  const { opacity = 0.05, size = '120vh', spin = 180, className = '' } = props

  return (
    <div
      className={`${s.decoOrnament} ${className}`}
      style={
        {
          '--opacity': opacity,
          '--size': size,
          '--spin': `${spin}s`,
        } as React.CSSProperties
      }
      aria-hidden="true"
    >
      <svg viewBox="-200 -200 400 400" xmlns="http://www.w3.org/2000/svg">
        <defs>
          <radialGradient
            id="rays-grad"
            cx="0"
            cy="0"
            r="200"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#D4AF37" stopOpacity="0" />
            <stop offset="40%" stopColor="#D4AF37" stopOpacity="0.45" />
            <stop offset="100%" stopColor="#D4AF37" stopOpacity="0" />
          </radialGradient>
        </defs>
        <g stroke="url(#rays-grad)" strokeWidth="0.8" fill="none">
          <line x1="0" y1="0" x2="0" y2="-190" />
          <line x1="0" y1="0" x2="49" y2="-184" />
          <line x1="0" y1="0" x2="95" y2="-165" />
          <line x1="0" y1="0" x2="134" y2="-134" />
          <line x1="0" y1="0" x2="165" y2="-95" />
          <line x1="0" y1="0" x2="184" y2="-49" />
          <line x1="0" y1="0" x2="190" y2="0" />
          <line x1="0" y1="0" x2="184" y2="49" />
          <line x1="0" y1="0" x2="165" y2="95" />
          <line x1="0" y1="0" x2="134" y2="134" />
          <line x1="0" y1="0" x2="95" y2="165" />
          <line x1="0" y1="0" x2="49" y2="184" />
          <line x1="0" y1="0" x2="0" y2="190" />
          <line x1="0" y1="0" x2="-49" y2="184" />
          <line x1="0" y1="0" x2="-95" y2="165" />
          <line x1="0" y1="0" x2="-134" y2="134" />
          <line x1="0" y1="0" x2="-165" y2="95" />
          <line x1="0" y1="0" x2="-184" y2="49" />
          <line x1="0" y1="0" x2="-190" y2="0" />
          <line x1="0" y1="0" x2="-184" y2="-49" />
          <line x1="0" y1="0" x2="-165" y2="-95" />
          <line x1="0" y1="0" x2="-134" y2="-134" />
          <line x1="0" y1="0" x2="-95" y2="-165" />
          <line x1="0" y1="0" x2="-49" y2="-184" />
        </g>
        <circle
          cx="0"
          cy="0"
          r="60"
          stroke="#D4AF37"
          strokeWidth="0.6"
          fill="none"
          opacity="0.5"
        />
        <circle
          cx="0"
          cy="0"
          r="120"
          stroke="#D4AF37"
          strokeWidth="0.4"
          fill="none"
          opacity="0.35"
        />
        <circle
          cx="0"
          cy="0"
          r="180"
          stroke="#D4AF37"
          strokeWidth="0.3"
          fill="none"
          opacity="0.2"
        />
      </svg>
    </div>
  )
}
