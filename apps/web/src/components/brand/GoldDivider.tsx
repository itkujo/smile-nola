interface Props {
  /** Width as any CSS value. Defaults to 220px. */
  width?: string
  className?: string
}

/**
 * GoldDivider — thin gold gradient rule with a centered diamond ornament.
 * Used between sections, beneath section titles, etc.
 */
export function GoldDivider(props: Props) {
  const { width = '220px', className = '' } = props

  return (
    <div className={`gold-divider ${className}`} style={{ maxWidth: width }}>
      <span className="diamond" aria-hidden="true" />
    </div>
  )
}
