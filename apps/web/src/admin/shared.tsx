import { useRouter } from '@tanstack/react-router'
import { useState } from 'react'
import { parseJson } from './format'
import { useAction } from './use-action'
import type { VscoPush } from './types'
import { api } from '@/lib/api'

/**
 * Pieces the inquiry and submission pages have in common. Each page styles
 * them a little differently, so it passes its own CSS module.
 */
type Styles = Record<string, string>

export function ProjectName({ name, s }: { name: string; s: Styles }) {
  const { run, note } = useAction()
  return (
    <section className={s.projectNameBlock} aria-label="Project name">
      <div className={s.pnLabel}>Project name</div>
      <code className={s.pnValue}>{name}</code>
      <button
        type="button"
        className={`btn-ghost ${s.pnCopy}`}
        title="Copy to clipboard"
        onClick={() =>
          run(async () => {
            await navigator.clipboard.writeText(name)
            return 'Copied.'
          })
        }
      >
        Copy
      </button>
      <span className={s.pnToast} aria-live="polite">
        {note}
      </span>
    </section>
  )
}

/** Makes a package builder invite for an inquiry and copies its link. */
export function CopyInvite({
  inquiryId,
  label,
  className,
  toastClass,
  s,
}: {
  inquiryId: number
  label: string
  className: string
  toastClass: string
  s: Styles
}) {
  const { busy, run, note } = useAction()
  return (
    <div className={s.inviteRow}>
      <button
        type="button"
        className={className}
        disabled={busy}
        onClick={() =>
          run(async () => {
            const { url } = await api<{ url: string }>('/builder/invites', {
              method: 'POST',
              body: { inquiryId },
            })
            await navigator.clipboard.writeText(url)
            return 'Invite link copied. Send it from your inbox.'
          })
        }
      >
        {busy ? 'Copying…' : label}
      </button>
      <span className={toastClass} aria-live="polite">
        {note}
      </span>
    </div>
  )
}

/** Every attempt to push to VSCO, newest first, with what it answered. */
export function VscoHistory({
  pushes,
  s,
}: {
  pushes: Array<VscoPush>
  s: Styles
}) {
  if (pushes.length === 0) return null
  return (
    <details className={s.vscoHistory}>
      <summary>Sync history ({pushes.length})</summary>
      <ul className={s.vscoHistoryList}>
        {pushes.slice(0, 20).map((p) => (
          <li key={p.id} className={`${s.vscoPush} ${s[`is-${p.verdict}`]}`}>
            <div className={s.vscoPushRow}>
              <span className={`${s.vscoWhen} ${s.muted}`}>{p.created_at}</span>
              <span className={`${s.vscoVerdict} ${s[`is-${p.verdict}`]}`}>
                {p.verdict}
              </span>
              <span className={s.muted}>·</span>
              <span className={s.vscoTrigger}>{p.trigger}</span>
              {p.http_status !== null && (
                <span className={s.muted}>· HTTP {p.http_status}</span>
              )}
              {p.notes && <span className={s.muted}>· {p.notes}</span>}
            </div>
            {p.verdict === 'failed' && p.error_body && (
              <details className={s.vscoErrorDetail}>
                <summary>Show VSCO response body</summary>
                <pre className={s.vscoErrorBody}>{pretty(p.error_body)}</pre>
              </details>
            )}
          </li>
        ))}
      </ul>
    </details>
  )
}

function pretty(body: string): string {
  const parsed = parseJson<object | null>(body, null)
  return parsed ? JSON.stringify(parsed, null, 2) : body
}

/** Asks first, then deletes and reloads the list. */
export function DeleteButton({
  path,
  question,
  className,
}: {
  path: string
  question: string
  className: string
}) {
  const router = useRouter()
  const [busy, setBusy] = useState(false)

  async function remove() {
    if (!confirm(question)) return
    setBusy(true)
    try {
      await api(path, { method: 'DELETE' })
      await router.invalidate()
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Delete failed')
      setBusy(false)
    }
  }

  return (
    <button
      type="button"
      className={className}
      disabled={busy}
      onClick={remove}
    >
      {busy ? 'Deleting…' : 'Delete'}
    </button>
  )
}
