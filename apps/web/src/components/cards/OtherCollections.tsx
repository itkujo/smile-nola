import s from './OtherCollections.module.css'
import type { CollectionId } from '@/content/collection-id'
import { COLLECTIONS } from '@/content/collections'
import { A } from '@/components/A'

interface Props {
  /** Slug of the collection that's currently rendered — excluded from the strip. */
  current: CollectionId
}

/**
 * OtherCollections — strip of small cards linking to every collection that
 * isn't the one currently being viewed. Renders at the bottom of each
 * collection page so the visitor can explore laterally without going back
 * to the homepage.
 */
export function OtherCollections(props: Props) {
  const { current } = props
  const others = COLLECTIONS.filter((c) => c.slug !== current)

  return (
    <section className={s.others} aria-labelledby="others-heading">
      <header className={s.head}>
        <p className={`eyebrow ${s.eyebrow}`}>— continue exploring —</p>
        <h2 id="others-heading" className="font-deco">
          other collections.
        </h2>
      </header>

      <div className={s.grid}>
        {others.map((c) => (
          <A
            key={c.slug}
            className={`${s.card} reveal`}
            href={`/collections/${c.slug}`}
          >
            <span className={`${s.initial} font-deco`} aria-hidden="true">
              {c.shortName.charAt(0)}
            </span>
            <div className={s.body}>
              <h3 className="font-deco">{c.shortName}</h3>
              <p>{c.tagline.split('·')[0].trim()}</p>
            </div>
            <span className={s.arrow} aria-hidden="true">
              →
            </span>
          </A>
        ))}
      </div>
    </section>
  )
}
