import s from './Home.module.css'
import type { Testimonial } from '@/lib/types'
import { SiteHeader } from '@/components/layout/SiteHeader'
import { SiteFooter } from '@/components/layout/SiteFooter'
import { AmbientGlow } from '@/components/brand/AmbientGlow'
import { DecoOrnament } from '@/components/brand/DecoOrnament'
import { DecoCorner } from '@/components/brand/DecoCorner'
import { ParticleField } from '@/components/brand/ParticleField'
import { HeroCycler } from '@/components/brand/HeroCycler'
import { GoldDivider } from '@/components/brand/GoldDivider'
import { CollectionCard } from '@/components/cards/CollectionCard'
import { COLLECTIONS } from '@/content/collections'
import { A } from '@/components/A'

const HERO_WORDS = [
  'moment',
  'wedding',
  'celebration',
  'gala',
  'milestone',
  'reception',
] as const

const COLLECTION_TICKER = COLLECTIONS.map((c) => c.shortName)

export function Home({ testimonials }: { testimonials: Array<Testimonial> }) {
  return (
    <>
      <SiteHeader />

      <main id="main">
        {/* ============ HERO ============ */}
        <section className={s.hero} aria-label="Smile NOLA">
          <DecoOrnament />
          <AmbientGlow />
          <ParticleField count={70} zIndex={1} />
          <div className="grain" />
          <div className="light-sweep" />

          <DecoCorner position="tl" size="lg" animate delay={1600} />
          <DecoCorner position="tr" size="lg" animate delay={1700} />
          <DecoCorner position="bl" size="lg" animate delay={1800} />
          <DecoCorner position="br" size="lg" animate delay={1900} />

          <div className={s.heroStage}>
            <p className={s.heroEyebrow}>
              <span className={s.rule} />
              cinematic event production · new orleans
            </p>

            <h1 className={`${s.heroHeadline} font-deco`}>
              let's design <span className={s.script}>your</span>
              <HeroCycler words={[...HERO_WORDS]} trailing="" />
            </h1>

            <p className={s.heroSub}>
              Lighting and video walls. Concert-grade sound. Cinematic
              videography. Event web design. Photo experiences. Five
              collections, engineered as one polished evening — designed, not
              rented.
            </p>

            <div className={s.heroActions}>
              <A href="/contact" className={`btn-gold ${s.btnGold}`}>
                Begin your inquiry
              </A>
              <A href="/collections" className={`btn-ghost ${s.btnGhost}`}>
                Explore collections
              </A>
            </div>
          </div>

          <div className={s.heroBottom}>
            <ul className={s.collectionTicker} aria-label="Collections">
              {COLLECTION_TICKER.map((name, i) => (
                <li key={name}>
                  <span>{name}</span>
                  {i < COLLECTION_TICKER.length - 1 && (
                    <span className={s.dot} aria-hidden="true" />
                  )}
                </li>
              ))}
            </ul>
            <div className={s.scrollCue} aria-hidden="true">
              <span>scroll</span>
              <span className={s.line} />
            </div>
          </div>
        </section>

        {/* ============ BRAND PROMISE ============ */}
        <section className={s.promise} aria-labelledby="promise-heading">
          <p className={`eyebrow ${s.eyebrow} reveal`}>
            — the smile nola standard —
          </p>
          <h2
            id="promise-heading"
            className={`${s.promiseHeadline} font-deco reveal`}
          >
            we design <span className={s.script}>experiences,</span> not
            rentals.
          </h2>
          <p className={`${s.promiseBody} reveal`}>
            Intentional. Cinematic. Premium — from the first inquiry to the
            final toast. Five collections, engineered as one polished evening,
            designed in New Orleans and delivered with the rigor of a production
            company, not the indifference of a rental catalog.
          </p>
          <div
            className="reveal"
            style={{
              display: 'flex',
              justifyContent: 'center',
              marginTop: '28px',
            }}
          >
            <GoldDivider width="180px" />
          </div>
        </section>

        {/* ============ THE FIVE COLLECTIONS ============ */}
        <section
          className={s.collections}
          aria-labelledby="collections-heading"
        >
          <header className={`${s.collectionsHeader} reveal`}>
            <p className={`eyebrow ${s.eyebrow}`}>— the five collections —</p>
            <h2 id="collections-heading" className="font-deco">
              each collection is its own world.
            </h2>
            <p className={s.lede}>choose where to begin.</p>
          </header>

          <div className={`${s.collectionsStack} reveal-stagger`}>
            {COLLECTIONS.map((collection, i) => (
              <CollectionCard
                key={collection.slug}
                collection={collection}
                imageSide={i % 2 === 0 ? 'left' : 'right'}
                index={i}
              />
            ))}
          </div>
        </section>

        {/* ============ TESTIMONIALS (renders only when admin has any) ============ */}
        {testimonials.length > 0 && (
          <section
            className={s.testimonials}
            aria-labelledby="testimonials-heading"
          >
            <header className="reveal">
              <p className={`eyebrow ${s.eyebrow}`}>— in their words —</p>
              <h2 id="testimonials-heading" className="font-deco">
                what clients say afterward.
              </h2>
            </header>

            <div className={`${s.tGrid} reveal-stagger`}>
              {testimonials.map((t) => (
                <figure key={t.id} className={`${s.tCard} reveal`}>
                  <span
                    className={`${s.quoteMark} font-deco`}
                    aria-hidden="true"
                  >
                    "
                  </span>
                  <blockquote>{t.quote}</blockquote>
                  <figcaption>— {t.attribution}</figcaption>
                </figure>
              ))}
            </div>
          </section>
        )}

        {/* ============ CLOSING CTA ============ */}
        <section className={s.closing} aria-labelledby="closing-heading">
          <AmbientGlow />
          <DecoCorner position="tl" size="md" />
          <DecoCorner position="tr" size="md" />
          <DecoCorner position="bl" size="md" />
          <DecoCorner position="br" size="md" />

          <div className={`${s.closingInner} reveal`}>
            <p className={`eyebrow ${s.eyebrow}`}>— ready when you are —</p>
            <h2
              id="closing-heading"
              className={`${s.closingHeadline} font-deco`}
            >
              let's design <span className={s.script}>your</span>
              <HeroCycler
                words={[...HERO_WORDS]}
                trailing=""
                holdMs={3200}
                startDelayMs={400}
              />
            </h2>
            <p className={s.closingBody}>
              Share a few details about the moment you want to create. We'll be
              in touch within 24 hours with a consultative reply — not a generic
              quote.
            </p>
            <A href="/contact" className={`btn-gold ${s.btnGold}`}>
              Begin your inquiry
            </A>
          </div>
        </section>
      </main>

      <SiteFooter />
    </>
  )
}
