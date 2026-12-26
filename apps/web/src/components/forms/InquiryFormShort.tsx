import { Field } from './Field'
import { Thanks, useInquiry } from './use-inquiry'
import s from './InquiryFormShort.module.css'
import type { CollectionId } from '@/content/collection-id'

interface Props {
  collection: CollectionId
  /** Optional explicit form title; defaults to "Begin your inquiry". */
  title?: string
  /** Optional intro paragraph above the fields. */
  intro?: string
  /** The package tier the visitor picked, if any. */
  selectedPackage?: string
}

/** The short inquiry form on each collection page. */
export function InquiryFormShort(props: Props) {
  const {
    collection,
    title = 'Begin your inquiry',
    intro = "Share a few details about the moment you want to create. We'll be in touch within 24 hours with a consultative reply.",
    selectedPackage,
  } = props
  const { sending, error, sent, onSubmit } = useInquiry(
    '/api/v1/inquiries',
    'short',
    (data) => Object.fromEntries(data),
  )
  if (sent) return <Thanks payload={sent} />

  return (
    <form className={s.inquiryForm} onSubmit={onSubmit} id="inquire" noValidate>
      <header className={s.formHead}>
        <h3 className="font-deco">{title}</h3>
        <p className={s.intro}>{intro}</p>
      </header>

      <input type="hidden" name="collection" value={collection} />
      <input type="hidden" name="source" value={`collection-${collection}`} />
      {selectedPackage && (
        <input type="hidden" name="selected_package" value={selectedPackage} />
      )}

      {/* Honeypot: people never see it, and the API drops what fills it in. */}
      <div className={s.snHoneypot} aria-hidden="true">
        <label>
          Company (leave blank)
          <input type="text" name="company" tabIndex={-1} autoComplete="off" />
        </label>
      </div>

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

        <Field label="Event date" className={`${s.span2}`}>
          <input type="date" name="event_date" />
        </Field>

        <Field
          label="Tell us about the moment you want to create"
          className={`${s.span2}`}
        >
          <textarea
            name="message"
            rows={4}
            placeholder="Setting, mood, the feeling you're chasing…"
          />
        </Field>
      </div>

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
