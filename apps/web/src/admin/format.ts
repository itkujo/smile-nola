/** Whole dollars from cents. */
export const dollars = (cents: number) =>
  `$${(cents / 100).toLocaleString('en-US', { maximumFractionDigits: 0 })}`

/** The database writes UTC times as "2026-05-11 04:34:15". */
const parseUtc = (at: string) => new Date(at.replace(' ', 'T') + 'Z')

/** "May 11" */
export function shortDate(at: string): string {
  const d = parseUtc(at)
  return Number.isNaN(d.getTime())
    ? at
    : d.toLocaleDateString('en-US', { month: 'short', day: 'numeric' })
}

/** "5m ago" */
export function relativeTime(at: string | null): string {
  if (!at) return ''
  const minutes = Math.round((Date.now() - parseUtc(at).getTime()) / 60_000)
  if (Number.isNaN(minutes)) return at
  if (minutes < 1) return 'just now'
  if (minutes < 60) return `${minutes}m ago`
  const hours = Math.round(minutes / 60)
  return hours < 24 ? `${hours}h ago` : `${Math.round(hours / 24)}d ago`
}

/** An ISO time in New Orleans. */
export function localTime(iso: string | null): string {
  if (!iso) return '—'
  const d = new Date(iso)
  return Number.isNaN(d.getTime())
    ? iso
    : d.toLocaleString('en-US', {
        timeZone: 'America/Chicago',
        dateStyle: 'medium',
        timeStyle: 'short',
      })
}

/** Parse a JSON column, or the fallback when it is empty or damaged. */
export function parseJson<T>(json: string | null, fallback: T): T {
  try {
    const value = JSON.parse(json ?? '')
    return value && typeof value === 'object' ? (value as T) : fallback
  } catch {
    return fallback
  }
}
