import s from './PackagesWidget.module.css'
import type { Collection } from '@/content/collections'
import { DecoCorner } from '@/components/brand/DecoCorner'
import { A } from '@/components/A'

interface Props {
  collection: Collection
  onReserve: (tier: string) => void
}

/**
 * A collection's priced tiers. Reserving one records it on the inquiry form
 * further down the page.
 */
export function PackagesWidget(props: Props) {
  const { collection, onReserve } = props
  const tiers = collection.pricing?.packages ?? []

  function formatPrice(n: number): string {
    return new Intl.NumberFormat('en-US', { maximumFractionDigits: 0 }).format(
      n,
    )
  }

  return (
    <>
      {tiers.length > 0 && (
        <section className={s.pkg} aria-labelledby="pkg-heading">
          <header className={`${s.pkgHead} reveal`}>
            <p className={`eyebrow ${s.eyebrow}`}>— packages —</p>
            <h2 id="pkg-heading" className="font-deco">
              three ways to bring the moment.
            </h2>
            <p className={s.pkgSub}>
              Designed as starting points. Every booking is still tailored —
              your venue, your event flow, your overlay design. Want something
              between tiers or beyond them? Inquire below.
            </p>
          </header>

          <div className={`${s.pkgGrid} reveal-stagger`}>
            {tiers.map((tier, i) => (
              <article
                key={tier.slug}
                className={`${s.pkgCard} reveal ${i === 1 ? s.isFeatured : ''}`}
              >
                <DecoCorner position="tl" size="sm" />
                <DecoCorner position="br" size="sm" />

                {i === 1 && <span className={s.badge}>most popular</span>}

                <header className={s.cardHead}>
                  <h3 className="font-deco">{tier.name}</h3>
                  <p className={s.unit}>{tier.unit}</p>
                </header>

                <div className={s.price}>
                  <span className={s.from}>from</span>
                  <span className={s.amount}>
                    ${formatPrice(tier.priceFrom)}
                  </span>
                </div>

                <ul className={s.includes}>
                  {tier.includes.map((line) => (
                    <li key={line}>
                      <span className={s.bullet} aria-hidden="true" />
                      <span>{line}</span>
                    </li>
                  ))}
                </ul>

                <A
                  href={`/collections/${collection.slug}?package=${tier.slug}#inquire`}
                  className={s.reserveBtn}
                  onClick={(e) => {
                    if (e.metaKey || e.ctrlKey || e.shiftKey) return
                    e.preventDefault()
                    onReserve(tier.slug)
                  }}
                >
                  {tier.cta ?? `Reserve ${tier.name}`}
                </A>
              </article>
            ))}
          </div>
        </section>
      )}
    </>
  )
}
