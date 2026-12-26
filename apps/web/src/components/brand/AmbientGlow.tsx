interface Props {
  className?: string
}

/**
 * AmbientGlow — three-layer drifting radial gradients that breathe.
 * Drop into any container with `position: relative` to give it the
 * Smile NOLA stage-lighting atmosphere.
 */
export function AmbientGlow(props: Props) {
  const { className = '' } = props

  return <div className={`ambient-glow ${className}`} aria-hidden="true" />
}
