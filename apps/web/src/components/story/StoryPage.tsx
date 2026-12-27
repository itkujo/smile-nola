import { useState } from 'react'
import { Ornament } from './Ornament'
import s from './StoryPage.module.css'
import type { Copy, Film, Story } from './story'
import { A } from '@/components/A'
import { SiteFooter } from '@/components/layout/SiteFooter'
import { SiteHeader } from '@/components/layout/SiteHeader'

/** Shows the words, or a plain mark where they are still missing. */
function Words({ children }: { children: Copy }) {
  if (typeof children === 'string') return children
  return <span className={s.toCome}>Copy to come: {children.toCome}</span>
}

/** One player, with a button per film. */
function Films({ films, couple }: { films: Array<Film>; couple: string }) {
  const [film, setFilm] = useState(films[0])
  const [played, setPlayed] = useState(false)
  const title = `${couple}: ${film.label.toLowerCase()}`
  return (
    <div className={s.films}>
      {film.cover && !played ? (
        <button
          type="button"
          className={`${s.film} ${s.cover}`}
          aria-label={`Play ${title}`}
          onClick={() => setPlayed(true)}
        >
          <img src={film.cover} alt="" width="1600" height="900" />
          <span className={s.play} aria-hidden="true" />
        </button>
      ) : (
        <iframe
          // A new player per film, so switching stays out of the page's history.
          key={film.youtubeId}
          // The cover that had the focus is gone.
          ref={(player) => {
            if (played) player?.focus()
          }}
          className={s.film}
          src={`https://www.youtube.com/embed/${film.youtubeId}${played ? '?autoplay=1' : ''}`}
          title={title}
          allow="autoplay; fullscreen; picture-in-picture"
          allowFullScreen
        />
      )}
      {films.length > 1 && (
        <div className={s.switch} role="group" aria-label="Choose a film">
          {films.map((f) => (
            <button
              key={f.youtubeId}
              type="button"
              aria-pressed={f === film}
              onClick={() => {
                if (f === film) return
                setFilm(f)
                setPlayed(false)
              }}
            >
              {f.label}
            </button>
          ))}
        </div>
      )}
    </div>
  )
}

/**
 * The page every wedding film story is built on. What differs between two
 * stories is in their files in src/content/stories; docs/story-pages.md
 * explains how to add one.
 */
export function StoryPage({ story }: { story: Story }) {
  const { names, knobs } = story
  const { palette, hero } = knobs
  const couple = names.join(' & ')

  return (
    <>
      <SiteHeader />

      <main
        id="main"
        className={`${s.page} ${s[knobs.pace]}`}
        style={
          {
            '--ground': palette.ground,
            '--accent': palette.accent,
            '--paper': palette.paper,
            '--ink': palette.ink,
            '--paper-accent': palette.paperAccent,
          } as React.CSSProperties
        }
      >
        <section
          className={`${s.hero} ${s[hero.style]}`}
          aria-labelledby="story-title"
        >
          {hero.style === 'backdrop' && (
            <img className={s.backdrop} src={hero.image} alt="" />
          )}
          <div className={s.heroInner}>
            <p className={`eyebrow ${s.eyebrow}`}>
              — {story.eyebrow ?? 'a wedding film'} —
            </p>
            <h1 id="story-title" className={`${s.title} font-deco`}>
              {names[0].toLowerCase()} <span className={s.amp}>&amp;</span>{' '}
              {names[1].toLowerCase()}
            </h1>
            <p className={s.venue}>
              <Words>{story.venue}</Words>
            </p>
            {story.date && (
              <p className={s.venue}>
                <Words>{story.date}</Words>
              </p>
            )}
          </div>
          <Films films={story.films} couple={couple} />
        </section>

        <section className={s.words} aria-labelledby="story-day">
          <div className={`${s.wordsInner} reveal`}>
            <Ornament kind={knobs.ornament} />
            <h2 id="story-day" className="font-deco">
              the day.
            </h2>
            {story.paragraphs.map((p, i) => (
              <p key={i}>
                <Words>{p}</Words>
              </p>
            ))}
          </div>
          {story.handled && (
            <div className={`${s.handled} reveal`}>
              <h3>What we handled</h3>
              <ul>
                {story.handled.map(({ what, helper }) => (
                  <li key={what}>
                    {what}
                    {helper && (
                      <small>
                        in partnership with{' '}
                        <a href={helper.url} target="_blank" rel="noopener">
                          {helper.name}
                        </a>
                      </small>
                    )}
                  </li>
                ))}
              </ul>
            </div>
          )}
        </section>

        <section className={s.stills} aria-label="Stills from the film">
          <div className={s.grid}>
            {story.stills.map((still) => (
              <img
                key={still.src}
                className="reveal"
                src={still.src}
                alt={still.alt}
                width="1400"
                height="934"
                loading="lazy"
              />
            ))}
          </div>
        </section>

        <section className={s.quote} aria-label="From the couple">
          <figure className="reveal">
            <Ornament kind={knobs.ornament} />
            <blockquote>
              <Words>{story.quote.words}</Words>
            </blockquote>
            <figcaption>
              <Words>{story.quote.from}</Words>
            </figcaption>
          </figure>
        </section>

        <section className={s.close} aria-labelledby="story-close">
          <div className="reveal">
            <h2 id="story-close" className="font-deco">
              your day, <span className={s.script}>on film.</span>
            </h2>
            <p>Tell us about your wedding, and we will take it from there.</p>
            <div className={s.actions}>
              <A href="/contact" className="btn-gold">
                Begin your inquiry
              </A>
              <A href="/portfolio" className="btn-ghost">
                See more films
              </A>
            </div>
            {story.credit && <p className={s.credit}>{story.credit}</p>}
          </div>
        </section>
      </main>

      <SiteFooter />
    </>
  )
}
