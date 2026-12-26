import { useRouter } from '@tanstack/react-router'
import { useEffect, useRef, useState } from 'react'
import { useAction } from './use-action'
import { DeleteButton } from './shared'
import s from './PortfolioAdmin.module.css'
import type { FormEvent } from 'react'
import type { PortfolioItem } from '@/lib/types'
import { api } from '@/lib/api'
import { COLLECTIONS, shortName } from '@/content/collections'
import { A } from '@/components/A'

/** /admin/portfolio: add, edit and delete videos and galleries. */
export function PortfolioAdmin({ items }: { items: Array<PortfolioItem> }) {
  const router = useRouter()
  const save = useAction()
  const [editing, setEditing] = useState<PortfolioItem | null>(null)
  // A new number gives a fresh form, filled from what is being edited.
  const [round, setRound] = useState(0)
  const form = useRef<HTMLFormElement>(null)

  function edit(item: PortfolioItem | null) {
    setEditing(item)
    setRound((n) => n + 1)
    save.clear()
    setFile(null)
    if (item)
      form.current?.parentElement?.scrollIntoView({
        behavior: 'smooth',
        block: 'start',
      })
  }
  const [file, setFile] = useState<File | null>(null)

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const data = new FormData(e.currentTarget)
    if (!data.has('collections'))
      return save.fail('Pick at least one collection.')
    if (!editing && !String(data.get('url')).trim() && !file)
      return save.fail(
        'Provide a video URL or upload a thumbnail (photo-only items still need a thumbnail).',
      )
    void save.run(async () => {
      const { warning } = await api<{ warning?: string }>(
        editing ? `/portfolio/${editing.id}` : '/portfolio',
        {
          method: editing ? 'PATCH' : 'POST',
          body: data,
        },
      )
      await router.invalidate()
      edit(null)
      return warning ? `✓ Saved with warning: ${warning}` : '✓ Saved'
    })
  }

  return (
    <div className={s.page}>
      <header className={s.head}>
        <p className={`eyebrow ${s.eyebrow}`}>— admin · portfolio —</p>
        <h1 className="font-deco">add the work that closes the deal.</h1>
        <p className={s.headSub}>
          Most pieces have a video — paste a YouTube, Vimeo, or PicTime gallery
          URL and the thumbnail is fetched automatically (PicTime needs a manual
          upload). Photo-only entries (booth-only events) can skip the video URL
          entirely; just upload a thumbnail. Tag every collection the piece
          belongs to, and add a Gallery URL if the client gallery lives
          elsewhere.
        </p>
      </header>

      <section className={s.formBlock} aria-labelledby="form-heading">
        <h2 id="form-heading">
          {editing ? `Edit “${editing.title}”` : 'Add a new piece'}
        </h2>
        <form
          key={round}
          ref={form}
          className={s.pfForm}
          noValidate
          onSubmit={submit}
        >
          <div className={s.grid}>
            <label className={`sn-field-wrap ${s.span2}`}>
              <span className="sn-field-label">
                Video URL{' '}
                <span className={s.hint}>
                  — optional for photo-only events. Accepted: YouTube, Vimeo,
                  PicTime.
                </span>
              </span>
              <input
                type="url"
                name="url"
                placeholder="https://… (leave blank for photo-only)"
                defaultValue={editing?.url ?? ''}
                title="Accepted: youtube.com / youtu.be / vimeo.com / <subdomain>.pic-time.com"
              />
              <span className="sn-underline" />
              <span className="sn-underline-glow" />
            </label>

            <label className={`sn-field-wrap ${s.span2}`}>
              <span className="sn-field-label">Title *</span>
              <input
                type="text"
                name="title"
                required
                maxLength={200}
                defaultValue={editing?.title}
                placeholder="Couple's name · venue · year"
              />
              <span className="sn-underline" />
              <span className="sn-underline-glow" />
            </label>

            <fieldset className={`${s.collectionsFieldset} ${s.span2}`}>
              <legend className={`sn-field-label ${s.asLegend}`}>
                Collections *{' '}
                <span className={s.hint}>
                  — check every collection this piece appeared in
                </span>
              </legend>
              <div
                className={s.collectionChecks}
                role="group"
                aria-label="Collections"
              >
                {COLLECTIONS.map((c) => (
                  <label key={c.slug} className={s.collectionCheck}>
                    <input
                      type="checkbox"
                      name="collections"
                      value={c.slug}
                      defaultChecked={editing?.collections.includes(c.slug)}
                    />
                    <span className={s.checkBox} aria-hidden="true" />
                    <span className={s.checkLabel}>
                      <strong>{c.shortName}</strong>
                      <em>{c.tagline.split('·')[0].trim()}</em>
                    </span>
                  </label>
                ))}
              </div>
            </fieldset>

            <label className={`sn-field-wrap ${s.span2}`}>
              <span className="sn-field-label">
                Custom thumbnail{' '}
                <span className={s.hint}>
                  — optional, JPEG/PNG/WebP, up to 5 MB. Auto-resized to
                  1280×720.
                </span>
              </span>
              <input
                type="file"
                name="thumbnail"
                accept="image/jpeg,image/png,image/webp"
                className={s.fileInput}
                onChange={(e) => setFile(e.target.files?.[0] ?? null)}
              />
              <ThumbPreview file={file} replacing={Boolean(editing)} />
            </label>

            <label className={`sn-field-wrap ${s.span2}`}>
              <span className="sn-field-label">Description (optional)</span>
              <textarea
                name="description"
                rows={3}
                maxLength={2000}
                defaultValue={editing?.description ?? ''}
                placeholder="One or two sentences shown under the title on the public portfolio."
              />
              <span className="sn-underline" />
              <span className="sn-underline-glow" />
            </label>

            <label className={`sn-field-wrap ${s.span2}`}>
              <span className="sn-field-label">
                Gallery URL{' '}
                <span className={s.hint}>
                  — optional. Direct link to the full client gallery (PicTime,
                  Pixieset, etc.). Renders as a small "Gallery →" link on the
                  public card.
                </span>
              </span>
              <input
                type="url"
                name="gallery_url"
                defaultValue={editing?.gallery_url ?? ''}
                placeholder="https://… (leave blank if there's no public gallery)"
              />
              <span className="sn-underline" />
              <span className="sn-underline-glow" />
            </label>

            <label className={`sn-field-wrap ${s.span2}`}>
              <span className="sn-field-label">
                Case study URL{' '}
                <span className={s.hint}>
                  — optional. A page about this piece, on this site or
                  elsewhere. Renders as a small "Case study →" link on the
                  public card and under the video.
                </span>
              </span>
              <input
                type="text"
                name="case_study_url"
                maxLength={500}
                defaultValue={editing?.case_study_url ?? ''}
                placeholder="/work/… or https://… (leave blank if there isn't one)"
              />
              <span className="sn-underline" />
              <span className="sn-underline-glow" />
            </label>

            <label className={s.checkboxWrap}>
              <input
                type="checkbox"
                name="featured"
                defaultChecked={editing?.featured === 1}
              />
              <span>Feature on homepage</span>
            </label>

            <label className="sn-field-wrap">
              <span className="sn-field-label">
                Display order (lower = first)
              </span>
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
                  : 'Add to portfolio'}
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
        <h2 id="list-heading">
          Current portfolio · {items.length}{' '}
          {items.length === 1 ? 'item' : 'items'}
        </h2>

        {items.length === 0 ? (
          <div className={s.empty}>
            <p>
              Nothing here yet. Add your first video above — it'll appear on
              /portfolio and on every tagged collection page within seconds.
            </p>
          </div>
        ) : (
          <div className={s.items}>
            {items.map((it) => (
              <article key={it.id} className={s.item}>
                <div className={s.thumb}>
                  {it.thumbnail_url ? (
                    <img src={it.thumbnail_url} alt="" loading="lazy" />
                  ) : (
                    <div className={`${s.thumbPlaceholder} font-deco`}>
                      {it.title.charAt(0)}
                    </div>
                  )}
                  {it.featured === 1 && (
                    <span className={s.featuredBadge}>★ featured</span>
                  )}
                </div>

                <div className={s.meta}>
                  <div className={s.row1}>
                    <strong>{it.title}</strong>
                    <div className={s.collectionTags}>
                      {it.collections.map((slug) => (
                        <span key={slug} className={s.collectionTag}>
                          {shortName(slug)}
                        </span>
                      ))}
                    </div>
                  </div>
                  {it.description && <p className={s.desc}>{it.description}</p>}
                  {it.url ? (
                    <p className={s.urlLine}>
                      <span className={s.urlLabel}>Video:</span>{' '}
                      <A
                        href={it.url}
                        target="_blank"
                        rel="noopener noreferrer"
                      >
                        {it.url}
                      </A>
                    </p>
                  ) : (
                    <p className={`${s.urlLine} ${s.photoOnly}`}>
                      <em>Photo-only item — no video URL</em>
                    </p>
                  )}
                  {it.gallery_url && (
                    <p className={s.urlLine}>
                      <span className={s.urlLabel}>Gallery:</span>{' '}
                      <A
                        href={it.gallery_url}
                        target="_blank"
                        rel="noopener noreferrer"
                      >
                        {it.gallery_url}
                      </A>
                    </p>
                  )}
                  {it.case_study_url && (
                    <p className={s.urlLine}>
                      <span className={s.urlLabel}>Case study:</span>{' '}
                      <A
                        href={it.case_study_url}
                        target="_blank"
                        rel="noopener noreferrer"
                      >
                        {it.case_study_url}
                      </A>
                    </p>
                  )}
                </div>

                <div className={s.actions}>
                  <button
                    type="button"
                    className={s.btnLink}
                    onClick={() => edit(it)}
                  >
                    Edit
                  </button>
                  <DeleteButton
                    className={`${s.btnLink} ${s.danger}`}
                    path={`/portfolio/${it.id}`}
                    question={`Delete "${it.title}"? This cannot be undone.`}
                  />
                </div>
              </article>
            ))}
          </div>
        )}
      </section>
    </div>
  )
}

/** The picture about to be uploaded. */
function ThumbPreview({
  file,
  replacing,
}: {
  file: File | null
  replacing: boolean
}) {
  const [src, setSrc] = useState<string>()
  useEffect(() => {
    if (!file) return setSrc(undefined)
    const url = URL.createObjectURL(file)
    setSrc(url)
    return () => URL.revokeObjectURL(url)
  }, [file])

  let label =
    'No file selected — auto thumbnail will be used (YouTube / Vimeo only).'
  if (replacing)
    label =
      'Pick a file to replace the current thumbnail, or leave empty to keep it.'
  if (file)
    label = `${file.name} · ${Math.round(file.size / 1024)} KB · will be resized to 1280×720 JPEG`

  return (
    <div className={s.thumbPreview} data-empty={!file}>
      <img className={s.thumbPreviewImg} src={src} alt="" />
      <span className={s.thumbPreviewLabel}>{label}</span>
    </div>
  )
}
