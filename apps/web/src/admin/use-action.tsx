import { useState } from 'react'

/** Runs something that can fail, and keeps the words to show beside its button. */
export function useAction() {
  const [busy, setBusy] = useState(false)
  const [note, setNote] = useState<{ text: string; ok: boolean } | null>(null)

  /** The text `work` returns is shown when it succeeds. */
  async function run(work: () => Promise<string | void>) {
    setBusy(true)
    setNote(null)
    try {
      const text = await work()
      if (text) setNote({ text, ok: true })
    } catch (err) {
      setNote({
        text: err instanceof Error ? err.message : 'Something went wrong.',
        ok: false,
      })
    } finally {
      setBusy(false)
    }
  }

  return {
    busy,
    run,
    fail: (text: string) => setNote({ text, ok: false }),
    clear: () => setNote(null),
    /** Goes in an aria-live element. */
    note: note && (
      <span style={{ color: note.ok ? 'var(--sn-gold)' : 'var(--sn-amber)' }}>
        {note.text}
      </span>
    ),
  }
}

export const wait = (ms: number) =>
  new Promise<void>((done) => setTimeout(done, ms))
