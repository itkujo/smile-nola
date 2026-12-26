import { useState } from 'react'
import s from './Collection.module.css'
import type { Collection as CollectionContent } from '@/content/collections'
import type { PortfolioItem } from '@/lib/types'
import { SiteHeader } from '@/components/layout/SiteHeader'
import { SiteFooter } from '@/components/layout/SiteFooter'
import { AmbientGlow } from '@/components/brand/AmbientGlow'
import { DecoCorner } from '@/components/brand/DecoCorner'
import { DecoOrnament } from '@/components/brand/DecoOrnament'
import { GoldDivider } from '@/components/brand/GoldDivider'
import { InquiryFormShort } from '@/components/forms/InquiryFormShort'
import { OtherCollections } from '@/components/cards/OtherCollections'
import { PackagesWidget } from '@/components/cards/PackagesWidget'
import { A } from '@/components/A'

interface Props {
  collection: CollectionContent
  videos: Array<PortfolioItem>
  /** A package tier named in the link the visitor followed. */
  initialPackage?: string
}

/** One collection. All its words come from content/collections.ts. */
export function Collection({ collection, videos, initialPackage }: Props) {
  const [selectedPackage, setSelectedPackage] = useState(initialPackage)
  const initial = collection.shortName.charAt(0)

  function reserve(tier: string) {
    setSelectedPackage(tier)
    const form = document.getElementById('inquire')
    form?.scrollIntoView({ behavior: 'smooth', block: 'start' })
    // Once the scroll has settled.
    setTimeout(
      () =>
        form
          ?.querySelector<HTMLInputElement>('input[name="first_name"]')
          ?.focus({ preventScroll: true }),
      600,
    )
  }

  return (
    <>
      <SiteHeader />

      <main id="main">
        {/* ============ COLLECTION HERO ============ */}
        <section className={s.cHero} aria-labelledby="c-title">
          <DecoOrnament opacity={0.04} size="100vh" />
          <AmbientGlow />
          <DecoCorner position="tl" size="md" animate delay={400} />
          <DecoCorner position="tr" size="md" animate delay={500} />
          <DecoCorner position="bl" size="md" animate delay={600} />
          <DecoCorner position="br" size="md" animate delay={700} />

          <div className={s.cHeroGrid}>
            <div className={s.cHeroText}>
              <p className={`eyebrow ${s.eyebrow}`}>
                — the smile nola collections —
              </p>
              <h1 id="c-title" className={`${s.cHeroTitle} font-deco`}>
                {collection.shortName}
              </h1>
              <p className={`${s.cHeroDisplay} font-deco`}>
                <span className={s.script}>
                  {collection.displayName.replace(/^The /, '')}.
                </span>
              </p>
              <p className={s.cHeroTagline}>{collection.tagline}</p>

              {collection.pricing?.startsAt && (
                <p className={s.cHeroAnchor}>
                  <span className={s.anchorLabel}>starts at</span>
                  <span className={s.anchorAmount}>
                    $
                    {new Intl.NumberFormat('en-US').format(
                      collection.pricing.startsAt,
                    )}
                  </span>
                  {collection.pricing.startsAtNote && (
                    <span className={s.anchorNote}>
                      · {collection.pricing.startsAtNote}
                    </span>
                  )}
                </p>
              )}

              <div className={s.cHeroActions}>
                <a href="#inquire" className="btn-gold">
                  Begin your inquiry
                </a>
                <a href="#whats-included" className="btn-ghost">
                  What's included
                </a>
              </div>
            </div>

            <aside className={s.cHeroPoster} aria-hidden="true">
              {collection.portraitImage ? (
                <div className={`${s.posterInner} ${s.hasImage}`}>
                  <img
                    src={collection.portraitImage}
                    alt=""
                    loading="eager"
                    decoding="async"
                    width="1122"
                    height="1402"
                  />
                  <DecoCorner position="tl" size="sm" />
                  <DecoCorner position="br" size="sm" />
                </div>
              ) : (
                <div className={s.posterInner}>
                  <span className={`${s.posterInitial} font-deco`}>
                    {initial}
                  </span>
                  <span className={`${s.posterName} font-deco`}>
                    {collection.shortName}
                  </span>
                  <DecoCorner position="tl" size="sm" />
                  <DecoCorner position="br" size="sm" />
                </div>
              )}
            </aside>
          </div>
        </section>

        {/* ============ PHILOSOPHY ============ */}
        <section className={s.philosophy} aria-labelledby="philosophy-heading">
          <p className={`eyebrow ${s.eyebrow} reveal`}>— philosophy —</p>
          <h2 id="philosophy-heading" className="font-deco reveal">
            why this collection exists.
          </h2>
          <div className={`${s.philosophyBody} reveal`}>
            {collection.philosophyLong.split('\n\n').map((para) => (
              <p key={para}>{para}</p>
            ))}
          </div>
          <div
            className="reveal"
            style={{
              display: 'flex',
              justifyContent: 'center',
              marginTop: '36px',
            }}
          >
            <GoldDivider width="180px" />
          </div>
        </section>

        {/* ============ WHAT'S INCLUDED ============ */}
        <section
          id="whats-included"
          className={s.whatsIncluded}
          aria-labelledby="included-heading"
        >
          <header className="reveal">
            <p className={`eyebrow ${s.eyebrow}`}>— what's included —</p>
            <h2 id="included-heading" className="font-deco">
              designed end to end.
            </h2>
          </header>
          <ul className={`${s.bullets} reveal-stagger`}>
            {collection.whatsIncluded.map((line) => (
              <li key={line} className="reveal">
                <span className={s.bulletMark} aria-hidden="true" />
                <span className={s.bulletText}>{line}</span>
              </li>
            ))}
          </ul>
        </section>

        {/* ============ PACKAGES (only when the collection defines tiers) ============ */}
        {collection.pricing?.packages &&
          collection.pricing.packages.length > 0 && (
            <PackagesWidget collection={collection} onReserve={reserve} />
          )}

        {/* ============ HONESTY BLOCK (Visionary-specific today) ============ */}
        {collection.pricing?.honestyBlock && (
          <section className={s.honesty} aria-labelledby="honesty-heading">
            <div className={`${s.honestyInner} reveal`}>
              <p className={`eyebrow ${s.eyebrow}`}>— the founder-led note —</p>
              <h2 id="honesty-heading" className="font-deco">
                {collection.pricing.honestyBlock.headline}
              </h2>
              <div
                className={s.honestyBody}
                dangerouslySetInnerHTML={{
                  __html: collection.pricing.honestyBlock.bodyHtml,
                }}
              />
            </div>
          </section>
        )}

        {/* ============ PORTFOLIO ============ */}
        <section className={s.portfolioTeaser} aria-labelledby="port-heading">
          <header className="reveal">
            <p className={`eyebrow ${s.eyebrow}`}>— portfolio —</p>
            <h2 id="port-heading" className="font-deco">
              recent {collection.shortName.toLowerCase()} work.
            </h2>
          </header>

          {videos.length === 0 ? (
            <div className={`${s.empty} reveal`} role="status">
              <p>
                Films and case studies for this collection will appear here as
                they're added. In the meantime, inquire below — we'll share
                recent work that matches your event.
              </p>
            </div>
          ) : (
            <div className={`${s.relatedGrid} reveal-stagger`}>
              {videos.slice(0, 3).map((v) => (
                <A
                  key={v.id}
                  className={`${s.relatedCard} reveal`}
                  href={`/portfolio#item-${v.id}`}
                >
                  <div className={s.thumb}>
                    {v.thumbnail_url ? (
                      <img src={v.thumbnail_url} alt="" loading="lazy" />
                    ) : (
                      <span className={`${s.placeholder} font-deco`}>
                        {v.title.charAt(0)}
                      </span>
                    )}
                    <span className={s.play} aria-hidden="true">
                      ▶
                    </span>
                  </div>
                  <div className={s.info}>
                    <h3>{v.title}</h3>
                    {v.description && <p>{v.description}</p>}
                  </div>
                </A>
              ))}
            </div>
          )}

          {videos.length > 3 && (
            <div className={`${s.relatedMore} reveal`}>
              <A
                href={`/portfolio?collection=${collection.slug}`}
                className="btn-ghost"
              >
                View all {videos.length} films
              </A>
            </div>
          )}
        </section>

        {/* ============ INQUIRY ============ */}
        <section className={s.inquiry} aria-labelledby="inquiry-heading">
          <header className="reveal">
            <p className={`eyebrow ${s.eyebrow}`}>— begin your inquiry —</p>
            <h2 id="inquiry-heading" className="font-deco">
              design the moment with us.
            </h2>
          </header>
          <div className="reveal">
            <InquiryFormShort
              selectedPackage={selectedPackage}
              collection={collection.slug}
              intro={`A few details about your event and we'll be in touch within 24 hours with thoughts on what ${collection.shortName} can do for your day.`}
            />
          </div>
        </section>

        {/* ============ OTHER COLLECTIONS ============ */}
        <OtherCollections current={collection.slug} />
      </main>

      <SiteFooter />
    </>
  )
}
