/**
 * The same answers without the ones left empty. The API reads a blank choice
 * as a wrong one, so questions the visitor skipped must not be sent.
 */
export function withoutBlanks(
  answers: Record<string, unknown>,
): Record<string, unknown> {
  const kept: Record<string, unknown> = {}
  for (const [key, value] of Object.entries(answers)) {
    if (typeof value === 'string') {
      if (value.trim()) kept[key] = value
    } else if (value && typeof value === 'object' && !Array.isArray(value)) {
      const inner = withoutBlanks(value as Record<string, unknown>)
      if (Object.keys(inner).length) kept[key] = inner
    } else {
      kept[key] = value
    }
  }
  return kept
}
