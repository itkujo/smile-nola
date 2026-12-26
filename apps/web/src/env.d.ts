interface Window {
  /** Plausible analytics. Present on the live site only. */
  plausible?: (
    event: string,
    options?: { props?: Record<string, string | number | boolean> },
  ) => void
}
