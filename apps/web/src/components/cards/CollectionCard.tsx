import s from './CollectionCard.module.css'
import type { Collection } from '@/content/collections'
import { DecoCorner } from '@/components/brand/DecoCorner'
import { A } from '@/components/A'
import { cx } from '@/lib/cx'

interface Props {
  collection: Collection
  /** "left" or "right" — which side the image lives on. */
  imageSide?: 'left' | 'right'
  /** Sequence index for staggered reveal delay. */
  index?: number
}

/**
 * CollectionCard — editorial card used on the homepage stack.
 *
 * Layout alternates each card image-left / image-right so the eye moves
 * down the page in a zig-zag. When the collection has no hero image yet,
 * a typographic poster placeholder renders in the image slot (dark gradient
 * + decorative collection initial in Broadway).
 */
export function CollectionCard(props: Props) {
  const { collection, imageSide = 'left', index = 0 } = props

  const initial = collection.shortName.charAt(0)
  const inquireHref = `/collections/${collection.slug}#inquire`
  const learnHref = `/collections/${collection.slug}`

  return (
    <article
      className={cx(s.collectionCard, 'reveal', s[`side-${imageSide}`])}
      style={{ transitionDelay: `${index * 80}ms` }}
    >
      <A
        className={s.image}
        href={learnHref}
        aria-label={`Explore ${collection.displayName}`}
      >
        {collection.heroImage ? (
          <img src={collection.heroImage} alt="" loading="lazy" />
        ) : (
          <div className={s.placeholder} aria-hidden="true">
            <DecoCorner position="tl" size="sm" />
            <DecoCorner position="br" size="sm" />
            <span className={`${s.placeholderInitial} font-deco`}>
              {initial}
            </span>
            <span className={`${s.placeholderName} font-deco`}>
              {collection.shortName}
            </span>
          </div>
        )}
      </A>

      <div className={s.body}>
        <p className={`eyebrow ${s.eyebrow}`}>
          — collection {String(index + 1).padStart(2, '0')} —
        </p>
        <h3 className="font-deco">{collection.shortName}</h3>
        <p className={s.tagline}>{collection.tagline}</p>
        <p className={s.philosophy}>{collection.philosophy}</p>
        <div className={s.actions}>
          <A href={learnHref} className={`${s.link} ${s.linkGold}`}>
            explore the collection <span aria-hidden="true">→</span>
          </A>
          <A href={inquireHref} className={s.link}>
            inquire <span aria-hidden="true">→</span>
          </A>
        </div>
      </div>
    </article>
  )
}
