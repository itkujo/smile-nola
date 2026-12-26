import type { CSSProperties, ReactNode } from 'react'

interface Props {
  label: ReactNode
  className?: string
  style?: CSSProperties
  children: ReactNode
}

/** A labelled control with the gold underline that lights up on focus. */
export function Field({ label, className = '', style, children }: Props) {
  return (
    <label className={`sn-field-wrap ${className}`} style={style}>
      <span className="sn-field-label">{label}</span>
      {children}
      <span className="sn-underline" />
      <span className="sn-underline-glow" />
    </label>
  )
}
