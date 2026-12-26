import type { CollectionId } from '@/lib/builder/catalog'
import { COLLECTIONS } from '@/lib/builder/catalog'

interface Props {
  selected: Array<string>
  onToggle: (id: string) => void
}

const ORDERED_IDS: Array<CollectionId> = [...COLLECTIONS]
  .sort((a, b) => a.displayOrder - b.displayOrder)
  .map((c) => c.id)

export function CollectionChips({ selected, onToggle }: Props) {
  return (
    <section className="cc" role="region" aria-labelledby="cc-heading">
      <h2 id="cc-heading" className="cc__label">
        01 · Choose your collections
      </h2>
      <p className="cc__hint">
        Tap any combination — each opens its own configuration below.
      </p>
      <div className="cc__row" role="group" aria-label="Collection toggles">
        {ORDERED_IDS.map((id) => {
          const c = COLLECTIONS.find((cc) => cc.id === id)!
          const isOn = selected.includes(id)
          return (
            <button
              key={id}
              type="button"
              className={`cc__chip${isOn ? ' cc__chip--on' : ''}`}
              aria-pressed={isOn}
              aria-label={`${c.displayName} — ${c.tagline}`}
              onClick={() => onToggle(id)}
            >
              <span className="cc__chip-name">{c.displayName}</span>
              <span className="cc__chip-tagline" aria-hidden="true">
                {c.tagline}
              </span>
            </button>
          )
        })}
      </div>

      <style>{`
        .cc { display: flex; flex-direction: column; gap: 10px; }
        .cc__label {
          font-family: var(--font-body);
          font-size: 0.72rem;
          letter-spacing: 0.32em;
          text-transform: uppercase;
          color: var(--sn-gold);
          margin: 0;
          font-weight: 500;
        }
        .cc__hint {
          color: var(--sn-muted-stone);
          font-size: 0.88rem;
          margin: 0 0 8px;
        }
        .cc__row {
          display: flex;
          flex-wrap: wrap;
          gap: 10px;
        }
        .cc__chip {
          font-family: var(--font-body);
          background: transparent;
          color: var(--sn-ivory);
          border: 1px solid var(--sn-gold-40);
          border-radius: 16px;
          padding: 10px 18px;
          cursor: pointer;
          display: inline-flex;
          flex-direction: column;
          align-items: center;
          gap: 2px;
          line-height: 1.2;
          transition:
            background-color 200ms ease,
            border-color 200ms ease,
            color 200ms ease,
            box-shadow 200ms ease;
        }
        .cc__chip-name {
          font-size: 0.78rem;
          letter-spacing: 0.18em;
          text-transform: uppercase;
        }
        .cc__chip-tagline {
          font-size: 0.68rem;
          letter-spacing: 0.08em;
          color: var(--sn-muted-stone);
          font-weight: 400;
          text-transform: none;
        }
        .cc__chip--on .cc__chip-tagline {
          /* Keep tagline readable on the gold background when selected. */
          color: var(--sn-black);
          opacity: 0.7;
        }
        .cc__chip:hover {
          border-color: var(--sn-gold);
          color: var(--sn-gold);
        }
        .cc__chip--on {
          background: var(--sn-gold);
          color: var(--sn-black);
          border-color: var(--sn-gold);
          box-shadow: 0 0 18px var(--sn-amber-40);
        }
        .cc__chip--on:hover {
          color: var(--sn-black);
        }
      `}</style>
    </section>
  )
}
