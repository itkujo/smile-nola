import s from './Collections.module.css'
import { SiteHeader } from '@/components/layout/SiteHeader'
import { SiteFooter } from '@/components/layout/SiteFooter'
import { AmbientGlow } from '@/components/brand/AmbientGlow'
import { DecoOrnament } from '@/components/brand/DecoOrnament'
import { GoldDivider } from '@/components/brand/GoldDivider'
import { CollectionCard } from '@/components/cards/CollectionCard'
import { COLLECTIONS } from '@/content/collections'

/**
 * /collections — overview page listing all five collections.
 *
 * Reuses the homepage CollectionCard with the same alternating layout, but
 * adds a dedicated header section so the page is its own destination (e.g.
 * for emails that link directly here instead of the home hero).
 */
export function Collections() {
  return (
    <>
      <SiteHeader />

      <main id="main">
        {/* ============ INTRO ============ */}
        <section className={s.overviewHero} aria-labelledby="ov-title">
          <DecoOrnament opacity={0.04} />
          <AmbientGlow />

          <div className={s.ovInner}>
            <p className={`eyebrow ${s.eyebrow}`}>
              — the smile nola collections —
            </p>
            <h1 id="ov-title" className={`${s.ovTitle} font-deco`}>
              five collections. <span className={s.script}>one</span> polished
              evening.
            </h1>
            <p className={s.ovBody}>
              Smile NOLA designs cinematic event experiences end to end. Choose
              the collections that fit your day — or let us help you compose the
              full picture.
            </p>
            <GoldDivider width="200px" />
          </div>
        </section>

        {/* ============ STACK ============ */}
        <section className={`${s.collectionsStack} reveal-stagger`}>
          {COLLECTIONS.map((collection, i) => (
            <CollectionCard
              key={collection.slug}
              collection={collection}
              imageSide={i % 2 === 0 ? 'left' : 'right'}
              index={i}
            />
          ))}
        </section>
      </main>

      <SiteFooter />
    </>
  )
}
