import { useState } from 'react'
import { Field } from './Field'
import { VenueField } from './VenueField'
import { Thanks, useInquiry } from './use-inquiry'
import s from './InquiryFormDeep.module.css'
import type { CollectionId } from '@/content/collection-id'
import { COLLECTIONS } from '@/content/collections'

// What a first-time visitor would call each collection.
const SERVICE_NAMES: Record<CollectionId, string> = {
  smile: 'Photo Booth',
  visionary: 'Videography',
  'digital-atelier': 'Web & Digital',
  aurora: 'Lighting',
  resonance: 'Sound',
}

const PREFERRED_CONTACTS = ['Email', 'Phone', 'Text'] as const

const EVENT_TYPES = [
  'Wedding',
  'Reception',
  'Engagement / Rehearsal',
  'Corporate event',
  'Gala / Fundraiser',
  'Milestone celebration',
  'Other',
] as const

const BUDGET_RANGES = [
  'Under $1,000',
  '$1,000 – $2,500',
  '$2,500 – $5,000',
  '$5,000 – $10,000',
  '$10,000 – $25,000',
  '$25,000+',
  "Let's talk through what's possible",
] as const

/** Every half hour. Sent as 24-hour HH:MM so 4:30 is never ambiguous. */
const TIME_OPTIONS = Array.from({ length: 48 }, (_, i) => {
  const hour = Math.floor(i / 2)
  const minute = i % 2 ? '30' : '00'
  return {
    value: `${String(hour).padStart(2, '0')}:${minute}`,
    label: `${hour % 12 || 12}:${minute} ${hour < 12 ? 'AM' : 'PM'}`,
  }
})

/** `cf_<slug>_<field>` boxes go under collection_fields, by collection. */
function toPayload(data: FormData) {
  const payload: Record<string, unknown> = {}
  const fields: Record<string, Record<string, string>> = {}
  for (const [key, raw] of data) {
    const value = typeof raw === 'string' ? raw : ''
    const [, slug, field] = /^cf_([^_]+)_(.+)$/.exec(key) ?? []
    if (slug) (fields[slug] ??= {})[field] = value
    else if (key !== 'collections_interested') payload[key] = value
  }
  payload.collections_interested = data.getAll('collections_interested')
  payload.collection_fields = fields
  return payload
}

/**
 * The full contact form. Ticking a service shows its own questions inside
 * the optional part.
 */
export function InquiryFormDeep({ preselect }: { preselect?: string }) {
  const { sending, error, sent, onSubmit } = useInquiry(
    '/api/v1/inquiries/contact',
    'deep',
    toPayload,
  )
  const [picked, setPicked] = useState(
    () =>
      new Set(
        [...COLLECTIONS.map((c) => c.slug as string), 'other'].filter(
          (x) => x === preselect,
        ),
      ),
  )
  const chip = (slug: string) => ({
    type: 'checkbox' as const,
    name: 'collections_interested',
    value: slug,
    checked: picked.has(slug),
    onChange: () =>
      setPicked((before) => {
        const next = new Set(before)
        if (!next.delete(slug)) next.add(slug)
        return next
      }),
  })
  if (sent) return <Thanks payload={sent} />

  return (
    <form className={s.deepForm} onSubmit={onSubmit} noValidate>
      <header className={s.head}>
        <p className={`eyebrow ${s.eyebrow}`}>— begin your inquiry —</p>
        <h2 className="font-deco">Begin your inquiry</h2>
        <p className={s.intro}>
          Just the basics to start the conversation. We'll reply within 24 hours
          and gather everything we need for a real quote on the call.
        </p>
      </header>

      <input type="hidden" name="source" value="contact" />

      {/* Honeypot */}
      <div className={s.snHoneypot} aria-hidden="true">
        <label>
          Company (leave blank)
          <input type="text" name="company" tabIndex={-1} autoComplete="off" />
        </label>
      </div>

      {/* The least we need to reply; the rest is optional, further down. */}
      <fieldset className={s.block}>
        <legend className={s.sectionLabel}>— how to reach you —</legend>
        <div className={s.grid}>
          <Field label="First name *">
            <input
              type="text"
              name="first_name"
              required
              autoComplete="given-name"
            />
          </Field>

          <Field label="Last name *">
            <input
              type="text"
              name="last_name"
              required
              autoComplete="family-name"
            />
          </Field>

          <Field label="Email *">
            <input
              type="email"
              name="email"
              required
              autoComplete="email"
              inputMode="email"
            />
          </Field>

          <Field label="Phone *">
            <input
              type="tel"
              name="phone"
              required
              autoComplete="tel"
              inputMode="tel"
            />
          </Field>
        </div>
      </fieldset>

      <fieldset className={s.block}>
        <legend className={s.sectionLabel}>— about the event —</legend>
        <div className={s.grid}>
          <Field label="Event date" className={`${s.span2}`}>
            <input type="date" name="event_date" />
          </Field>
        </div>

        <p className={s.blockHelp} style={{ marginTop: '22px' }}>
          What services are you considering?
        </p>
        <div className={s.chipGrid}>
          {COLLECTIONS.map((c) => (
            <label key={c.slug} className={s.chipCheck}>
              <input {...chip(c.slug)} />
              <span className={s.chipBody}>
                <span className={`${s.chipTitle} font-deco`}>
                  {SERVICE_NAMES[c.slug]}
                </span>
                <span className={s.chipTag}>{c.shortName} Collection</span>
              </span>
            </label>
          ))}
          <label className={s.chipCheck}>
            <input {...chip('other')} />
            <span className={s.chipBody}>
              <span className={`${s.chipTitle} font-deco`}>Other</span>
              <span className={s.chipTag}>custom inquiry</span>
            </span>
          </label>
        </div>

        <Field label="A short note (optional)" style={{ marginTop: '18px' }}>
          <textarea
            name="message"
            rows={2}
            placeholder="What you're planning, anything you want us to know up front. Skip if you'd rather chat live."
          />
        </Field>
      </fieldset>

      <details className={s.moreDetails}>
        <summary>
          <span className={s.moreSummaryRow}>
            <span className={s.moreSummaryTitle}>Want to share more?</span>
            <span className={s.moreSummaryPill}>Optional</span>
          </span>
          <span className={s.moreSummarySub}>
            Skip if you'd rather. We'll catch up on the rest when we reply.
          </span>
        </summary>

        <div className={s.moreDetailsInner}>
          <fieldset className={s.block}>
            <legend className={s.sectionLabel}>— more contact info —</legend>
            <div className={s.grid}>
              <Field label="Preferred contact method" className={`${s.span2}`}>
                <select name="preferred_contact">
                  <option value="">— choose —</option>
                  {PREFERRED_CONTACTS.map((c) => (
                    <option key={c} value={c}>
                      {c}
                    </option>
                  ))}
                </select>
              </Field>
            </div>
          </fieldset>

          <fieldset className={s.block}>
            <legend className={s.sectionLabel}>— more about the event —</legend>
            <div className={s.grid}>
              <Field label="Event type">
                <select name="event_type">
                  <option value="">— choose —</option>
                  {EVENT_TYPES.map((t) => (
                    <option key={t} value={t}>
                      {t}
                    </option>
                  ))}
                </select>
              </Field>

              <Field label="Estimated guest count">
                <input
                  type="number"
                  name="guest_count"
                  inputMode="numeric"
                  min="0"
                  max="100000"
                />
              </Field>

              <VenueField />

              <Field label="Event start time">
                <select name="event_start">
                  <option value="">— choose —</option>
                  {TIME_OPTIONS.map((t) => (
                    <option key={t.value} value={t.value}>
                      {t.label}
                    </option>
                  ))}
                </select>
              </Field>

              <Field label="Event end time">
                <select name="event_end">
                  <option value="">— choose —</option>
                  {TIME_OPTIONS.map((t) => (
                    <option key={t.value} value={t.value}>
                      {t.label}
                    </option>
                  ))}
                </select>
              </Field>

              <Field label="Planner / coordinator">
                <input
                  type="text"
                  name="planner"
                  placeholder="name (if applicable)"
                />
              </Field>

              <Field label="Budget range">
                <select name="budget_range">
                  <option value="">— choose —</option>
                  {BUDGET_RANGES.map((b) => (
                    <option key={b} value={b}>
                      {b}
                    </option>
                  ))}
                </select>
              </Field>
            </div>
          </fieldset>

          <fieldset className={s.block}>
            <legend className={s.sectionLabel}>
              — service-specific details —
            </legend>
            <p className={s.blockHelp}>
              Questions specific to the services you checked above. Fill what
              you know.
            </p>
            {COLLECTIONS.map((c) => (
              <div
                className={s.collectionBlock}
                key={c.slug}
                hidden={!picked.has(c.slug)}
              >
                <h3 className="font-deco">
                  {SERVICE_NAMES[c.slug]} ·{' '}
                  <span className={s.collectionBlockSub}>
                    {c.shortName} Collection
                  </span>
                </h3>
                <div className={s.grid}>
                  {c.inquiryFormFields.map((field) => (
                    <Field
                      key={field.name}
                      label={field.label}
                      className={`${field.type === 'textarea' ? s.span2 : ''}`}
                    >
                      {field.type === 'textarea' ? (
                        <textarea
                          name={`cf_${c.slug}_${field.name}`}
                          rows={3}
                          placeholder={field.placeholder}
                        />
                      ) : field.type === 'select' ? (
                        <select name={`cf_${c.slug}_${field.name}`}>
                          <option value="">— choose —</option>
                          {field.options?.map((opt) => (
                            <option key={opt} value={opt}>
                              {opt}
                            </option>
                          ))}
                        </select>
                      ) : (
                        <input
                          type={field.type === 'number' ? 'number' : 'text'}
                          name={`cf_${c.slug}_${field.name}`}
                          placeholder={field.placeholder}
                        />
                      )}
                    </Field>
                  ))}
                </div>
              </div>
            ))}

            <div className={s.collectionBlock} hidden={!picked.has('other')}>
              <h3 className="font-deco">
                Custom · tell us what you're building
              </h3>
              <Field label="Additional services or custom needs">
                <textarea
                  name="other_services"
                  rows={4}
                  placeholder="The event you're imagining, the services that aren't on our collections list, the moment you want to create…"
                />
              </Field>
            </div>

            <p className={s.collectionBlockEmpty} hidden={picked.size > 0}>
              Check a service above and its specific questions will appear here.
            </p>
          </fieldset>

          <fieldset className={s.block}>
            <legend className={s.sectionLabel}>— how did you find us —</legend>
            <Field label="Referral source">
              <input
                type="text"
                name="referral"
                placeholder="Instagram, a friend, a wedding planner, Google…"
              />
            </Field>
          </fieldset>
        </div>
      </details>

      <div className={s.actions}>
        <button type="submit" className="btn-gold" disabled={sending}>
          {sending ? 'Sending…' : 'Send inquiry'}
        </button>
        <p className={s.trust}>
          Replies typically within 24 hours · no spam, ever
        </p>
      </div>

      <p
        className={s.errorRegion}
        role="alert"
        aria-live="polite"
        hidden={!error}
      >
        {error}
      </p>
    </form>
  )
}
