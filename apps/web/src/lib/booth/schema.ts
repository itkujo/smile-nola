import type { CollectionId } from '@/content/collection-id'

/**
 * The kiosk form's fields and checks. The API checks everything again when
 * the lead is sent; these give the visitor an answer as they type.
 */

export type { CollectionId }

export const COLLECTIONS: ReadonlyArray<{
  id: CollectionId
  label: string
  tagline: string
}> = [
  {
    id: 'aurora',
    label: 'The Aurora Collection',
    tagline: 'Lighting & video walls',
  },
  {
    id: 'resonance',
    label: 'The Resonance Series',
    tagline: 'Concert-grade sound',
  },
  {
    id: 'visionary',
    label: 'The Visionary Suite',
    tagline: 'Cinematic videography',
  },
  {
    id: 'digital-atelier',
    label: 'The Digital Atelier',
    tagline: 'Web & event design',
  },
  {
    id: 'smile',
    label: 'The Smile Collection',
    tagline: 'Photo booth experiences',
  },
]

export const RELATIONSHIPS = [
  'One of the couple',
  'Planner',
  'Family',
  'Other',
] as const

export const PREFERRED_CONTACTS = ['Email', 'Phone', 'Text'] as const

export const SETTINGS = [
  'Indoor',
  'Outdoor — Covered',
  'Outdoor — Uncovered',
  'Not sure yet',
] as const

export interface LeadValues {
  pocName?: string
  pocEmail?: string
  pocPhone?: string
  pocRelationship?: (typeof RELATIONSHIPS)[number]
  preferredContact?: (typeof PREFERRED_CONTACTS)[number]
  partner1Name?: string
  partner2Name?: string
  eventDate?: string
  venueName?: string
  venueStreetAddress?: string
  venueCity?: string
  venueState?: string
  venuePostalCode?: string
  venueCountry?: string
  venueLatitude?: number
  venueLongitude?: number
  setting?: (typeof SETTINGS)[number]
  collectionsInterested?: Array<CollectionId>
  notes?: string
}

type Check = (value: unknown) => string | undefined

/** Text with a longest and shortest length once trimmed. */
const text =
  (max: number, min = 0, tooShort = ''): Check =>
  (value) => {
    const length = String(value ?? '').trim().length
    if (length < min) return tooShort
    if (length > max) return `Must be ${max} characters or fewer`
  }

const chosen =
  (message: string): Check =>
  (value) =>
    value ? undefined : message

const EMAIL =
  /^(?!\.)(?!.*\.\.)[\w'+\-.]*[\w+-]@([a-z0-9][a-z0-9-]*\.)+[a-z]{2,}$/i

const CHECKS: Partial<Record<keyof LeadValues, Check>> = {
  pocName: text(100, 1, 'Please share your name'),
  pocEmail: (value) => {
    const email = String(value ?? '').trim()
    if (!email) return 'Please share an email'
    if (!EMAIL.test(email)) return 'That email looks off'
  },
  pocPhone: text(40, 7, 'Please share a phone number'),
  pocRelationship: chosen('Pick what fits you best'),
  preferredContact: chosen('Pick a preferred contact method'),
  partner1Name: text(100, 1, "Please share Partner 1's name"),
  partner2Name: text(100),
  eventDate: (value) => {
    const date = String(value ?? '').trim()
    if (!date) return 'Pick a date'
    if (!/^\d{4}-\d{2}-\d{2}$/.test(date)) return 'Pick a valid date'
  },
  venueName: text(160),
  setting: chosen('Pick the setting'),
  collectionsInterested: (value) =>
    Array.isArray(value) && value.length > 0
      ? undefined
      : 'Pick at least one experience',
  notes: text(2000),
}

/** What is wrong with one field, or undefined when it is fine. */
export function checkField(
  name: keyof LeadValues,
  values: LeadValues,
): string | undefined {
  return CHECKS[name]?.(values[name])
}
