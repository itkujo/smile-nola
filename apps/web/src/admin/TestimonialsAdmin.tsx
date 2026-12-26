import { useRouter } from '@tanstack/react-router'
import { useRef, useState } from 'react'
import { useAction } from './use-action'
import { DeleteButton } from './shared'
import s from './TestimonialsAdmin.module.css'
import type { Testimonial } from '@/lib/types'
import type { FormEvent } from 'react'
import { api } from '@/lib/api'

/** /admin/testimonials: add, edit and delete client quotes. */
export function TestimonialsAdmin({ items }: { items: Array<Testimonial> }) {
  const router = useRouter()
  const save = useAction()
  const [editing, setEditing] = useState<Testimonial | null>(null)
  // A new number gives a fresh form, filled from what is being edited.
  const [round, setRound] = useState(0)
  const form = useRef<HTMLFormElement>(null)

  function edit(item: Testimonial | null) {
    setEditing(item)
    setRound((n) => n + 1)
    save.clear()
    if (item)
      form.current?.parentElement?.scrollIntoView({
        behavior: 'smooth',
        block: 'start',
      })
  }

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const data = new FormData(e.currentTarget)
    void save.run(async () => {
      await api(editing ? `/testimonials/${editing.id}` : '/testimonials', {
        method: editing ? 'PATCH' : 'POST',
        body: {
          quote: data.get('quote'),
          attribution: data.get('attribution'),
          featured: data.has('featured'),
          display_order: Number(data.get('display_order')),
        },
      })
      await router.invalidate()
      edit(null)
      return '✓ Saved'
    })
  }

  return (
    <div className={s.page}>
      <header className={s.head}>
        <p className={`eyebrow ${s.eyebrow}`}>— admin · testimonials —</p>
        <h1 className="font-deco">words that close the next deal.</h1>
        <p className={s.headSub}>
          Add real client quotes. Featured testimonials surface on the homepage.
        </p>
      </header>

      <section className={s.formBlock} aria-labelledby="form-heading">
        <h2 id="form-heading">
          {editing ? 'Edit testimonial' : 'Add a new testimonial'}
        </h2>
        <form key={round} ref={form} noValidate onSubmit={submit}>
          <label className={`sn-field-wrap ${s.snFieldWrap}`}>
            <span className="sn-field-label">Quote *</span>
            <textarea
              name="quote"
              rows={4}
              required
              maxLength={4000}
              defaultValue={editing?.quote}
              placeholder="“ We told them what we wanted. They delivered the night we'll talk about for years. ”"
            />
            <span className="sn-underline" />
            <span className="sn-underline-glow" />
          </label>

          <label className={`sn-field-wrap ${s.snFieldWrap}`}>
            <span className="sn-field-label">Attribution *</span>
            <input
              type="text"
              name="attribution"
              required
              maxLength={200}
              defaultValue={editing?.attribution}
              placeholder="Sarah & Marcus · Wedding · April 2026"
            />
            <span className="sn-underline" />
            <span className="sn-underline-glow" />
          </label>

          <div className={s.metaRow}>
            <label className={s.checkboxWrap}>
              <input
                type="checkbox"
                name="featured"
                defaultChecked={editing?.featured === 1}
              />
              <span>Feature on homepage</span>
            </label>

            <label className={`sn-field-wrap ${s.snFieldWrap} ${s.orderWrap}`}>
              <span className="sn-field-label">Display order</span>
              <input
                type="number"
                name="display_order"
                defaultValue={editing?.display_order ?? 0}
              />
              <span className="sn-underline" />
              <span className="sn-underline-glow" />
            </label>
          </div>

          <div className={s.formActions}>
            <button type="submit" className="btn-gold" disabled={save.busy}>
              {save.busy
                ? editing
                  ? 'Updating…'
                  : 'Adding…'
                : editing
                  ? 'Update'
                  : 'Add testimonial'}
            </button>
            <button
              type="button"
              className="btn-ghost"
              hidden={!editing}
              onClick={() => edit(null)}
            >
              Cancel edit
            </button>
            <span className={s.saveStatus} aria-live="polite">
              {save.note}
            </span>
          </div>
        </form>
      </section>

      <section className={s.listBlock} aria-labelledby="list-heading">
        <h2 id="list-heading">All testimonials · {items.length}</h2>

        {items.length === 0 ? (
          <div className={s.empty}>
            <p>
              No testimonials yet. Add your first above — featured ones appear
              on the homepage immediately.
            </p>
          </div>
        ) : (
          <ul className={s.items}>
            {items.map((t) => (
              <li key={t.id} className={s.item}>
                <blockquote>
                  <p className={s.quote}>{t.quote}</p>
                  <footer className={s.attribution}>— {t.attribution}</footer>
                </blockquote>
                <div className={s.itemActions}>
                  {t.featured === 1 && (
                    <span className={s.badge}>★ featured</span>
                  )}
                  <button
                    type="button"
                    className={s.btnLink}
                    onClick={() => edit(t)}
                  >
                    Edit
                  </button>
                  <DeleteButton
                    className={`${s.btnLink} ${s.danger}`}
                    path={`/testimonials/${t.id}`}
                    question={`Delete this testimonial?\n\n"${t.quote.slice(0, 60)}…"`}
                  />
                </div>
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  )
}
