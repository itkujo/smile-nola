import { useState } from 'react'
import { withoutBlanks } from './without-blanks'
import type { FormEvent } from 'react'
import { apiMessage } from '@/lib/api-message'

type Payload = Record<string, unknown>
const text = (v: unknown) => (typeof v === 'string' ? v.trim() : '')

/** Sends an inquiry form as JSON and keeps track of how that went. */
export function useInquiry(
  url: string,
  form: 'short' | 'deep',
  toPayload: (data: FormData) => Payload,
) {
  const [sending, setSending] = useState(false)
  const [error, setError] = useState('')
  const [sent, setSent] = useState<Payload | null>(null)

  async function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (sending) return
    const payload = withoutBlanks(toPayload(new FormData(e.currentTarget)))
    setError('')
    setSending(true)
    try {
      const res = await fetch(url, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
      })
      if (!res.ok) {
        const answer = await res.json().catch(() => null)
        throw new Error(apiMessage(answer) ?? `Server responded ${res.status}`)
      }
      const picked = payload.collections_interested ?? [payload.collection]
      window.plausible?.('Inquiry Submitted', {
        props: {
          form,
          collections: (picked as Array<string>).join(',') || 'none',
          has_date: Boolean(payload.event_date),
        },
      })
      setSent(payload)
      if (form === 'deep') window.scrollTo({ top: 0, behavior: 'smooth' })
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : 'Something went wrong. Please try again.',
      )
    } finally {
      setSending(false)
    }
  }

  return { sending, error, sent, onSubmit }
}

/** Shown in place of the form once it is sent. */
export function Thanks({ payload }: { payload: Payload }) {
  const name = text(payload.first_name)
  const date = text(payload.event_date)
  const day = /^\d{4}-\d{2}-\d{2}$/.test(date)
    ? new Date(`${date}T12:00:00Z`)
    : null
  return (
    <div className="inquiry-thanks" role="status">
      <h3 className="font-deco">
        {name ? `thank you, ${name}.` : 'thank you.'}
      </h3>
      <p>
        Daniel will reach out personally within 24 hours
        {day && !Number.isNaN(day.getTime()) && (
          <>
            {' '}
            to confirm your event on{' '}
            <strong>
              {day.toLocaleDateString('en-US', {
                month: 'long',
                day: 'numeric',
                year: 'numeric',
                timeZone: 'UTC',
              })}
            </strong>
          </>
        )}
        .
      </p>
    </div>
  )
}
