import { useState } from 'react'
import s from './Portfolio.module.css'
import type { PortfolioItem } from '@/lib/types'
import { SiteHeader } from '@/components/layout/SiteHeader'
import { SiteFooter } from '@/components/layout/SiteFooter'
import { AmbientGlow } from '@/components/brand/AmbientGlow'
import { DecoOrnament } from '@/components/brand/DecoOrnament'
import { GoldDivider } from '@/components/brand/GoldDivider'
import { embedSrc } from '@/lib/video'
import { VideoPlayer } from '@/components/VideoPlayer'
import { cx } from '@/lib/cx'
import { COLLECTIONS, shortName } from '@/content/collections'
import { A } from '@/components/A'

interface Props {
  items: Array<PortfolioItem>
  /** A collection to show first, from ?collection=. */
  initialFilter?: string
}

const FILTERS = [
  { slug: 'all', label: 'All' },
  ...COLLECTIONS.map((c) => ({ slug: c.slug, label: c.shortName })),
]

/** /portfolio: every video and gallery, filtered by collection. */
export function Portfolio({ items, initialFilter }: Props) {
  const [filter, setFilter] = useState(
    FILTERS.find((f) => f.slug === initialFilter)?.slug ?? 'all',
  )
  const [playing, setPlaying] = useState<PortfolioItem | null>(null)

  return (
    <>
      <SiteHeader />

      <main id="main">
        <section className={s.pfHero} aria-labelledby="pf-title">
          <DecoOrnament opacity={0.04} />
          <AmbientGlow />

          <div className={s.pfHeroInner}>
            <p className={`eyebrow ${s.eyebrow}`}>— video portfolio —</p>
            <h1 id="pf-title" className={`${s.pfTitle} font-deco`}>
              recent <span className={s.script}>films,</span> across the
              collections.
            </h1>
            <p className={s.pfLede}>
              Films from Smile NOLA's most recent events. Browse all, or filter
              by collection. Photo, lighting, sound, and web portfolios are on
              the way.
            </p>
            <GoldDivider width="200px" />
          </div>
        </section>

        {items.length === 0 ? (
          <section className={s.pfEmpty}>
            <div className={s.emptyInner}>
              <h2 className="font-deco">video portfolio coming soon.</h2>
              <p>
                We're curating the strongest recent work from our archives. In
                the meantime, inquire below — we'll share films and case studies
                that match the event you're planning.
              </p>
              <A href="/contact" className="btn-gold">
                Begin your inquiry
              </A>
            </div>
          </section>
        ) : (
          <section className={s.pfBody} aria-labelledby="pf-grid-heading">
            <h2 id="pf-grid-heading" className="sr-only">
              Video portfolio grid
            </h2>

            <div
              className={s.pfFilters}
              role="tablist"
              aria-label="Filter portfolio by collection"
            >
              {FILTERS.map((f) => (
                <button
                  key={f.slug}
                  type="button"
                  className={cx(s.pfChip, f.slug === filter && s.isActive)}
                  role="tab"
                  aria-selected={f.slug === filter}
                  onClick={() => setFilter(f.slug)}
                >
                  {f.label}
                </button>
              ))}
            </div>

            <div className={s.pfGrid}>
              {items.map((it) => {
                // A video opens the player, a gallery opens in a new tab, and a
                // picture on its own does nothing.
                const isVideo = Boolean(embedSrc(it))
                const stillHref =
                  !isVideo && it.gallery_url ? it.gallery_url : null
                return (
                  <article
                    key={it.id}
                    id={`item-${it.id}`}
                    className={cx(s.pfCard, 'reveal', !isVideo && s.isStill)}
                    hidden={
                      filter !== 'all' &&
                      !it.collections.some((c) => c === filter)
                    }
                  >
                    {isVideo ? (
                      <button
                        type="button"
                        className={s.pfPlay}
                        onClick={() => setPlaying(it)}
                        aria-label={`Play ${it.title}`}
                      >
                        {it.thumbnail_url ? (
                          <img src={it.thumbnail_url} alt="" loading="lazy" />
                        ) : (
                          <span className={`${s.cardPlaceholder} font-deco`}>
                            {it.title.charAt(0)}
                          </span>
                        )}
                        <span className={s.playIcon} aria-hidden="true">
                          ▶
                        </span>
                        {it.featured === 1 && (
                          <span className={s.cardFeatured}>★ featured</span>
                        )}
                      </button>
                    ) : stillHref ? (
                      <A
                        className={s.pfStill}
                        href={stillHref}
                        target="_blank"
                        rel="noopener noreferrer"
                        aria-label={`View ${it.title} gallery`}
                      >
                        {it.thumbnail_url ? (
                          <img src={it.thumbnail_url} alt="" loading="lazy" />
                        ) : (
                          <span className={`${s.cardPlaceholder} font-deco`}>
                            {it.title.charAt(0)}
                          </span>
                        )}
                        <span className={s.galleryIcon} aria-hidden="true">
                          ↗
                        </span>
                        {it.featured === 1 && (
                          <span className={s.cardFeatured}>★ featured</span>
                        )}
                      </A>
                    ) : (
                      <div
                        className={`${s.pfStill} ${s.pfStillInert}`}
                        aria-hidden="false"
                      >
                        {it.thumbnail_url ? (
                          <img
                            src={it.thumbnail_url}
                            alt={it.title}
                            loading="lazy"
                          />
                        ) : (
                          <span className={`${s.cardPlaceholder} font-deco`}>
                            {it.title.charAt(0)}
                          </span>
                        )}
                        {it.featured === 1 && (
                          <span className={s.cardFeatured}>★ featured</span>
                        )}
                      </div>
                    )}
                    <div className={s.pfBodyInfo}>
                      <div className={s.pfCollections}>
                        {it.collections.map((slug) => (
                          <span key={slug} className={s.pfCollection}>
                            {shortName(slug)}
                          </span>
                        ))}
                      </div>
                      <h3>{it.title}</h3>
                      {it.description && <p>{it.description}</p>}
                      {it.gallery_url && (
                        <A
                          className={s.pfGalleryLink}
                          href={it.gallery_url}
                          target="_blank"
                          rel="noopener noreferrer"
                        >
                          Gallery <span aria-hidden="true">→</span>
                        </A>
                      )}
                      {it.case_study_url && (
                        <A className={s.pfGalleryLink} href={it.case_study_url}>
                          Case study <span aria-hidden="true">→</span>
                        </A>
                      )}
                    </div>
                  </article>
                )
              })}
            </div>
          </section>
        )}
      </main>

      <SiteFooter />

      {playing && (
        <VideoPlayer item={playing} onClose={() => setPlaying(null)} />
      )}
    </>
  )
}
