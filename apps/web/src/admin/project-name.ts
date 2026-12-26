/**
 * The name a project goes by, for example
 * "Wedding · Thibault Kopp & Sarah Smith · 2026-11-07 #12".
 *
 * The API puts the same string in its emails, which Zapier reads and copies
 * to HoneyBook (apps/api/internal/notify), so the two must stay alike.
 */

interface Named {
  id: number
  first_name: string
  last_name: string
  event_date: string | null
  event_type: string | null
  partner1_name?: string | null
  partner2_name?: string | null
}

const clean = (v: string | null | undefined) => (v ?? '').trim()

function people(p: Named): string {
  const couple = [clean(p.partner1_name), clean(p.partner2_name)]
  if (couple[0]) return couple.filter(Boolean).join(' & ')
  return (
    [p.first_name, p.last_name].filter(Boolean).join(' ').trim() || '(unknown)'
  )
}

function type(p: Named): string {
  const t = clean(p.event_type)
  return t ? t.charAt(0).toUpperCase() + t.slice(1) : 'Event'
}

const name = (p: Named, kind: string, who: string) =>
  `${kind} · ${who} · ${clean(p.event_date) || 'TBD'} #${p.id}`

export const inquiryProjectName = (inquiry: Named) =>
  name(inquiry, type(inquiry), people(inquiry))

/** A linked inquiry knows both partners, so its names win. */
export const builderProjectName = (submission: Named, linked: Named | null) =>
  name(submission, `${type(submission)} Build`, people(linked ?? submission))
