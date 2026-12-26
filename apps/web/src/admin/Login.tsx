import { useState } from 'react'
import s from './Login.module.css'
import type { FormEvent } from 'react'
import { A } from '@/components/A'
import { api } from '@/lib/api'

/** /admin/login: the one shared password. `next` is where to go afterwards. */
export function Login({ next }: { next: string }) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const password = new FormData(e.currentTarget).get('password')
    setError('')
    setBusy(true)
    try {
      await api('/auth/login', { method: 'POST', body: { password } })
      location.assign(next)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Login failed.')
      setBusy(false)
    }
  }

  return (
    <div className={s.loginBody}>
      <main className={s.loginShell}>
        <div className={s.card}>
          <div className={s.head}>
            <img
              src="/logos/icon.svg"
              alt="Smile NOLA"
              width="56"
              height="56"
              className={s.mark}
            />
            <p className={`eyebrow ${s.eyebrow}`}>— admin —</p>
            <h1 className="font-deco">password, please.</h1>
            <p className={s.sub}>Authorized personnel only.</p>
          </div>

          <form noValidate onSubmit={submit}>
            <label className={`sn-field-wrap ${s.snFieldWrap}`}>
              <span className="sn-field-label">Password</span>
              <input
                type="password"
                name="password"
                required
                autoComplete="current-password"
                autoFocus
              />
              <span className="sn-underline" />
              <span className="sn-underline-glow" />
            </label>

            <p
              className={s.error}
              role="alert"
              aria-live="polite"
              hidden={!error}
            >
              {error}
            </p>

            <button
              type="submit"
              className={`btn-gold ${s.submitBtn}`}
              disabled={busy}
            >
              {busy ? 'Verifying…' : 'Enter'}
            </button>
          </form>

          <p className={s.footer}>
            <A href="/">← back to smile-nola.com</A>
          </p>
        </div>
      </main>
    </div>
  )
}
