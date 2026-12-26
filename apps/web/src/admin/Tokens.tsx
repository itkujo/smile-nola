import { useRouter } from '@tanstack/react-router'
import { useState } from 'react'
import { useAction } from './use-action'
import { localTime } from './format'
import s from './Tokens.module.css'
import type { FormEvent } from 'react'
import { api } from '@/lib/api'
import { A } from '@/components/A'

export interface Token {
  id: number
  label: string
  scopes: Array<string>
  createdAt: string
  lastUsedAt: string | null
  expiresAt: string | null
  revokedAt: string | null
}

interface Props {
  tokens: Array<Token>
  scopes: Array<{ name: string; description: string }>
}

function state(t: Token): 'revoked' | 'expired' | 'active' {
  if (t.revokedAt) return 'revoked'
  if (t.expiresAt && Date.parse(t.expiresAt) <= Date.now()) return 'expired'
  return 'active'
}

/** /admin/tokens: make and revoke access tokens for the API. */
export function Tokens({ tokens, scopes }: Props) {
  const router = useRouter()
  const { busy, run, note } = useAction()
  const [made, setMade] = useState('')
  const [copied, setCopied] = useState(false)
  const about = Object.fromEntries(scopes.map((x) => [x.name, x.description]))
  const resources = scopes
    .filter((x) => x.name.startsWith('read:'))
    .map((x) => x.name.slice(5))
  const specials = scopes.filter((x) => !x.name.includes(':'))

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = e.currentTarget
    const data = new FormData(form)
    const expires = String(data.get('expires'))
    void run(async () => {
      const { token } = await api<{ token: string }>('/me/tokens', {
        method: 'POST',
        body: {
          label: String(data.get('label')).trim(),
          scopes: data.getAll('scope'),
          // Through the end of that day, where the person is.
          expiresAt: expires
            ? new Date(`${expires}T23:59:59`).toISOString()
            : null,
        },
      })
      form.reset()
      setMade(token)
      setCopied(false)
      await router.invalidate()
    })
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(made)
      setCopied(true)
    } catch {
      // The clipboard is blocked; the token can be selected on screen.
    }
  }

  async function revoke(token: Token) {
    if (!confirm(`Revoke "${token.label}"? It stops working at once.`)) return
    try {
      await api(`/me/tokens/${token.id}`, { method: 'DELETE' })
      await router.invalidate()
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Could not revoke it.')
    }
  }

  return (
    <div className={s.page}>
      <header className={s.head}>
        <p className={`eyebrow ${s.eyebrow}`}>— admin · api tokens —</p>
        <h1 className="font-deco">keys for scripts and apps.</h1>
        <p className={s.headSub}>
          A token lets a script, another app or an AI client use the{' '}
          <A href="/developers">Smile NOLA API</A> with the scopes you pick. It
          is shown once, when you make it; only its hash is kept. Revoke a token
          the moment you stop trusting where it lives.
        </p>
      </header>

      <section className={s.grid}>
        <div className={s.block}>
          <h2>Make a token</h2>
          <form noValidate onSubmit={submit}>
            <label className="sn-field-wrap">
              <span className="sn-field-label">Label *</span>
              <input
                type="text"
                name="label"
                maxLength={80}
                placeholder="Zapier, booth sync, Claude…"
                required
              />
              <span className="sn-underline" />
            </label>

            <fieldset className={s.scopes}>
              <legend className="sn-field-label">Scopes *</legend>
              <table>
                <thead>
                  <tr>
                    <th />
                    <th>read</th>
                    <th>write</th>
                  </tr>
                </thead>
                <tbody>
                  {resources.map((res) => (
                    <tr key={res}>
                      <td>{res}</td>
                      <td>
                        <input
                          type="checkbox"
                          name="scope"
                          value={`read:${res}`}
                          title={about[`read:${res}`]}
                        />
                      </td>
                      <td>
                        <input
                          type="checkbox"
                          name="scope"
                          value={`write:${res}`}
                          title={about[`write:${res}`]}
                        />
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
              {specials.map((x) => (
                <label key={x.name} className={s.special}>
                  <input type="checkbox" name="scope" value={x.name} />
                  <span>
                    <code>{x.name}</code> — {x.description}
                  </span>
                </label>
              ))}
              <p className={s.hint}>write includes read.</p>
            </fieldset>

            <label className="sn-field-wrap">
              <span className="sn-field-label">Expires (optional)</span>
              <input type="date" name="expires" />
              <span className="sn-underline" />
            </label>

            <div className={s.actions}>
              <button type="submit" className="btn-gold" disabled={busy}>
                {busy ? 'Making…' : 'Make the token'}
              </button>
              <span className={s.status} aria-live="polite">
                {note}
              </span>
            </div>
          </form>

          <div className={s.reveal} hidden={!made}>
            <p>
              <strong>Copy this token now.</strong> It will not be shown again.
            </p>
            <code>{made}</code>
            <button type="button" className="btn-gold" onClick={copy}>
              {copied ? 'Copied' : 'Copy'}
            </button>
          </div>
        </div>

        <div className={s.block}>
          <h2>Tokens</h2>
          {tokens.length === 0 ? (
            <p className={s.empty}>No tokens yet.</p>
          ) : (
            <ul className={s.list}>
              {tokens.map((t) => {
                const st = state(t)
                return (
                  <li key={t.id} className={`${s.tok} ${s[`tok--${st}`]}`}>
                    <div className={s.tokHead}>
                      <span className={s.tokLabel}>{t.label}</span>
                      <span className={`${s.pill} ${s[`pill--${st}`]}`}>
                        {st}
                      </span>
                    </div>
                    <div className={s.tokScopes}>
                      {t.scopes.map((scope) => (
                        <code key={scope}>{scope}</code>
                      ))}
                    </div>
                    <dl className={s.tokMeta}>
                      <div>
                        <dt>Made</dt>
                        <dd>{localTime(t.createdAt)}</dd>
                      </div>
                      <div>
                        <dt>Last used</dt>
                        <dd>{localTime(t.lastUsedAt)}</dd>
                      </div>
                      <div>
                        <dt>Expires</dt>
                        <dd>{localTime(t.expiresAt)}</dd>
                      </div>
                      {t.revokedAt && (
                        <div>
                          <dt>Revoked</dt>
                          <dd>{localTime(t.revokedAt)}</dd>
                        </div>
                      )}
                    </dl>
                    {st !== 'revoked' && (
                      <button
                        type="button"
                        className={s.revoke}
                        onClick={() => revoke(t)}
                      >
                        Revoke
                      </button>
                    )}
                  </li>
                )
              })}
            </ul>
          )}
        </div>
      </section>
    </div>
  )
}
