/**
 * The words to show a visitor from an API error answer, or null when it has
 * none. Checks on a form name the field first ("client.email: ..."), which
 * means nothing to them.
 */
export function apiMessage(answer: unknown): string | null {
  const { error } = (answer ?? {}) as { error?: { message?: unknown } }
  return typeof error?.message === 'string'
    ? error.message.replace(/^[\w.[\]-]+: /, '') || null
    : null
}
