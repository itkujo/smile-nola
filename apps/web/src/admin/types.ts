/** Rows as the API returns them. */

export interface Inquiry {
  id: number
  created_at: string
  source: string
  status: 'new' | 'contacted' | 'closed'
  first_name: string
  last_name: string
  email: string
  phone: string
  preferred_contact: string | null
  event_date: string | null
  event_type: string | null
  venue: string | null
  guest_count: number | null
  event_start: string | null
  event_end: string | null
  planner: string | null
  budget_range: string | null
  message: string | null
  referral: string | null
  collections_interested: string | null
  collection_fields_json: string | null
  notes: string | null
  // Booth-expo origin columns (NULL for non-booth sources).
  partner1_name: string | null
  partner2_name: string | null
  event_setting: string | null
  poc_relationship: string | null
  // Replication scaffolding for booth->prod sync.
  external_uuid: string | null
  synced_at: string | null
  source_legacy_id: number | null
  deleted_at: string | null
  // VSCO Workspace integration — set when admin presses "Mark Qualified".
  qualified_at: string | null
  // Structured venue address — populated when user picked from Google Places
  // autocomplete; NULL for free-text venue entries.
  venue_street_address: string | null
  venue_city: string | null
  venue_state: string | null
  venue_postal_code: string | null
  venue_country: string | null
  venue_latitude: number | null
  venue_longitude: number | null
}

export interface Submission {
  id: number
  created_at: string
  status: 'new' | 'invoice_sent'
  invoice_sent_at: string | null
  source: 'invited-builder' | 'cold-builder'
  first_name: string
  last_name: string
  email: string
  phone: string
  inquiry_id: number | null
  invite_token: string | null
  event_date: string | null
  event_type: string | null
  venue: string | null
  guest_count: number | null
  consultation_pref: 'video' | 'in_person' | 'none' | null
  client_note: string | null
  selections_json: string
  fixed_subtotal_cents: number
  custom_quoted_json: string | null
  warnings_json: string | null
  notes: string | null
  venue_street_address: string | null
  venue_city: string | null
  venue_state: string | null
  venue_postal_code: string | null
  venue_country: string | null
  venue_latitude: number | null
  venue_longitude: number | null
}

export interface VscoEntity {
  external_uuid: string
  kind: string
  vsco_id: string
  created_at: string
}

export interface VscoPush {
  id: number
  created_at: string
  external_uuid: string | null
  inquiry_id: number | null
  builder_id: number | null
  trigger: string
  verdict: 'ok' | 'failed' | 'skipped'
  http_status: number | null
  error_body: string | null
  duration_ms: number | null
  notes: string | null
}

/** One page of a paged list. */
export interface Page<T> {
  data: Array<T>
  nextCursor: string | null
}
