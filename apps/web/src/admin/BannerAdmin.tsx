import { useState } from 'react'
import { useAction } from './use-action'
import s from './BannerAdmin.module.css'
import type { FormEvent } from 'react'
import type { Banner } from '@/lib/types'
import { api } from '@/lib/api'
import { cx } from '@/lib/cx'
import { A } from '@/components/A'

const VARIANTS = [
  { value: 'gold', label: 'Gold', use: 'Announcement · calm' },
  { value: 'champagne', label: 'Champagne', use: 'Sale · warm' },
  { value: 'coral', label: 'Coral', use: 'Urgent · limited window' },
] as const

/** /admin/site-banner: the announcement strip, with a live preview. */
export function BannerAdmin({ banner: saved }: { banner: Banner }) {
  const [banner, setBanner] = useState(saved)
  const { busy, run, note } = useAction()
  const set = (change: Partial<Banner>) =>
    setBanner((b) => ({ ...b, ...change }))
  const message = banner.message.trim()
  const linkUrl = banner.linkUrl?.trim() || null
  const linkLabel = banner.linkLabel?.trim() || null

  function submit(e: FormEvent) {
    e.preventDefault()
    void run(async () => {
      await api('/settings/site-banner', {
        method: 'PUT',
        body: { ...banner, message, linkUrl, linkLabel },
      })
      return 'Saved · live on the public site.'
    })
  }

  return (
    <div className={s.page}>
      <header className={s.head}>
        <p className={`eyebrow ${s.eyebrow}`}>— admin · site banner —</p>
        <h1 className="font-deco">a single line, everywhere.</h1>
        <p className={s.headSub}>
          Run a sale, announce a date, point people somewhere new. The banner
          shows above every page (including the package builder) until you turn
          it off. Visitors who dismiss it stop seeing it for that browsing
          session only — the banner returns on their next visit, so an active
          campaign doesn't get burned by a single click. Changing the message
          also re-shows it to everyone immediately.
        </p>
      </header>

      <section className={s.grid}>
        <div className={s.formBlock} aria-labelledby="form-heading">
          <h2 id="form-heading">Banner configuration</h2>
          <form noValidate onSubmit={submit}>
            <label className={s.toggleRow}>
              <input
                type="checkbox"
                name="enabled"
                checked={banner.enabled}
                onChange={(e) => set({ enabled: e.target.checked })}
              />
              <span className="toggle-label">
                <span className={s.toggleTitle}>Banner enabled</span>
                <span className={s.toggleSub}>
                  Off keeps the form filled out for next time.
                </span>
              </span>
            </label>

            <label className={`sn-field-wrap ${s.snFieldWrap}`}>
              <span className={`sn-field-label ${s.snFieldLabel}`}>
                Message *
              </span>
              <textarea
                name="message"
                rows={2}
                maxLength={240}
                placeholder="Spring booking window now open — 15% off Aurora additions through March."
                value={banner.message}
                onChange={(e) => set({ message: e.target.value })}
              />
              <span className="sn-underline" />
              <span className={s.charCounter} aria-live="polite">
                {message.length} / 240
              </span>
            </label>

            <div className={s.linkRow}>
              <label className={`sn-field-wrap ${s.snFieldWrap}`}>
                <span className={`sn-field-label ${s.snFieldLabel}`}>
                  CTA link URL (optional)
                </span>
                <input
                  type="text"
                  name="linkUrl"
                  maxLength={500}
                  placeholder="/collections or https://…"
                  value={banner.linkUrl ?? ''}
                  onChange={(e) => set({ linkUrl: e.target.value })}
                />
                <span className="sn-underline" />
              </label>

              <label className={`sn-field-wrap ${s.snFieldWrap}`}>
                <span className={`sn-field-label ${s.snFieldLabel}`}>
                  CTA link label (optional)
                </span>
                <input
                  type="text"
                  name="linkLabel"
                  maxLength={40}
                  placeholder="Explore"
                  value={banner.linkLabel ?? ''}
                  onChange={(e) => set({ linkLabel: e.target.value })}
                />
                <span className="sn-underline" />
              </label>
            </div>

            <fieldset className={s.variantRow}>
              <legend className={`sn-field-label ${s.snFieldLabel}`}>
                Visual variant
              </legend>
              {VARIANTS.map((v) => (
                <label
                  key={v.value}
                  className={cx(
                    s.variant,
                    s[`variant--${v.value}`],
                    banner.variant === v.value && s.isOn,
                  )}
                >
                  <input
                    type="radio"
                    name="variant"
                    value={v.value}
                    checked={banner.variant === v.value}
                    onChange={() => set({ variant: v.value })}
                  />
                  <span>{v.label}</span>
                  <small>{v.use}</small>
                </label>
              ))}
            </fieldset>

            <div className={s.formActions}>
              <button type="submit" className="btn-gold" disabled={busy}>
                {busy ? 'Saving…' : 'Save banner'}
              </button>
              <span className={s.saveStatus} aria-live="polite">
                {note}
              </span>
            </div>
          </form>
        </div>

        <aside className={s.previewBlock} aria-label="Banner preview">
          <h2>Live preview</h2>
          <p className={s.previewNote}>
            Updates as you type. Dismissals only last the current browsing
            session, so the banner returns on the next visit — and changing the
            message above re-shows it to everyone immediately.
          </p>
          <div className={s.previewFrame}>
            <div
              className={`${s.pv} ${s[`pv--${banner.variant}`]}`}
              data-empty={!message}
            >
              <p className={s.pvMessage}>
                <span className={s.pvText}>
                  {message || '(your message will appear here)'}
                </span>
                <A
                  className={s.pvLink}
                  href={linkUrl ?? '#'}
                  hidden={!linkUrl || !linkLabel}
                >
                  <span>{linkLabel}</span>
                  <span aria-hidden="true">→</span>
                </A>
              </p>
              <span className={s.pvClose} aria-hidden="true">
                ×
              </span>
            </div>
          </div>
        </aside>
      </section>
    </div>
  )
}
