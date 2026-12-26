import s from './WeddingSiteCaseStudy.module.css'
import { SiteHeader } from '@/components/layout/SiteHeader'
import { SiteFooter } from '@/components/layout/SiteFooter'
import { AmbientGlow } from '@/components/brand/AmbientGlow'
import { DecoCorner } from '@/components/brand/DecoCorner'
import { DecoOrnament } from '@/components/brand/DecoOrnament'
import { GoldDivider } from '@/components/brand/GoldDivider'
import { A } from '@/components/A'

/** The saved copy of the finished site, served by the API. */
const SITE = '/showcase/lindsey-daniel/'
const IMAGES = '/images/work/lindsey-daniel'

const PAGES = [
  [
    'home',
    'The couple, how they met, the wedding party, and the plan for the day.',
  ],
  ['gallery', 'Their photographs, laid out in one easy grid to browse.'],
  ['faqs', 'Dress code, plus-ones, parking, weather, answered in one place.'],
  ['registry', 'One link in the menu, straight to the gift registry.'],
  ['rsvp', 'Where guests replied, with the times and the venue beside it.'],
]

const DESKTOP = [
  ['story', 'the story', 'A timeline of the relationship, from first meeting'],
  ['gallery', 'the gallery', 'The gallery page, a grid of engagement photos'],
  ['faqs', 'the faqs', 'The FAQs page, with the dress code question first'],
]

const PHONE = [
  ['phone-home', 'The home page on a phone'],
  ['phone-story', 'The timeline on a phone'],
]

/**
 * /work/lindsey-daniel-wedding-site: the wedding website built for Lindsey &
 * Daniel, as an example of Digital Atelier work.
 *
 * Owner: the words are a draft. Please review and edit before launch.
 */
export function WeddingSiteCaseStudy() {
  return (
    <>
      <SiteHeader />

      <main id="main">
        {/* ============ HERO ============ */}
        <section className={s.hero} aria-labelledby="cs-title">
          <DecoOrnament opacity={0.04} />
          <AmbientGlow />
          <div className={s.heroInner}>
            <p className={`eyebrow ${s.eyebrow}`}>
              — case study · digital atelier —
            </p>
            <h1 id="cs-title" className={`${s.title} font-deco`}>
              lindsey &amp; daniel, <span className={s.script}>online.</span>
            </h1>
            <p className={s.lede}>
              A wedding website designed and built by Smile NOLA for a
              celebration in Río Grande, Puerto Rico. One address for the
              couple's story, their photographs, and everything a guest needed
              to know.
            </p>
            <div className={s.actions}>
              <a
                href={SITE}
                className="btn-gold"
                target="_blank"
                rel="noopener"
              >
                View the site
              </a>
              <a href="#walkthrough" className="btn-ghost">
                Watch the walkthrough
              </a>
            </div>
            <GoldDivider width="200px" />
          </div>
          <div className={s.heroShot}>
            <img
              src={`${IMAGES}/home.webp`}
              alt="The home page: Lindsey & Daniel in blush script over a photograph of the couple by the water"
              width="1440"
              height="900"
            />
            <DecoCorner position="tl" size="sm" />
            <DecoCorner position="br" size="sm" />
          </div>
        </section>

        {/* ============ WRITE-UP ============ */}
        <section className={s.story} aria-labelledby="cs-design">
          <div className={s.storyGrid}>
            <div className={s.storyText}>
              <p className={`eyebrow ${s.eyebrow} reveal`}>— the design —</p>
              <h2 id="cs-design" className="font-deco reveal">
                blush, script, and a monogram of their own.
              </h2>
              <p className="reveal">
                The site opens on the couple. A custom L&amp;D monogram sits at
                the top of every page, and a blush palette carries through the
                headings, the buttons, and the timeline that tells their story.
              </p>
              <p className="reveal">
                The practical side gets the same care. The schedule, the venue,
                and the answers guests ask for are a tap away, in the same type
                and the same color as everything else.
              </p>
            </div>
            <dl className={`${s.pages} reveal`}>
              {PAGES.map(([name, what]) => (
                <div key={name}>
                  <dt className="font-deco">{name}</dt>
                  <dd>{what}</dd>
                </div>
              ))}
            </dl>
          </div>
        </section>

        {/* ============ SCREENS ============ */}
        <section className={s.screens} aria-labelledby="cs-screens">
          <header className="reveal">
            <p className={`eyebrow ${s.eyebrow}`}>— on every screen —</p>
            <h2 id="cs-screens" className="font-deco">
              at home on desktop and phone.
            </h2>
          </header>
          <div className={s.shots}>
            <div className={s.desktop}>
              {DESKTOP.map(([file, caption, alt]) => (
                <figure key={file} className="reveal">
                  <img
                    src={`${IMAGES}/${file}.webp`}
                    alt={alt}
                    width="1440"
                    height="900"
                    loading="lazy"
                  />
                  <figcaption>{caption}</figcaption>
                </figure>
              ))}
            </div>
            <div className={s.phones}>
              {PHONE.map(([file, alt]) => (
                <img
                  key={file}
                  className="reveal"
                  src={`${IMAGES}/${file}.webp`}
                  alt={alt}
                  width="780"
                  height="1688"
                  loading="lazy"
                />
              ))}
            </div>
          </div>
        </section>

        {/* ============ WALKTHROUGH ============ */}
        <section
          id="walkthrough"
          className={s.walkthrough}
          aria-labelledby="cs-video"
        >
          <header className="reveal">
            <p className={`eyebrow ${s.eyebrow}`}>— the walkthrough —</p>
            <h2 id="cs-video" className="font-deco">
              see it move.
            </h2>
          </header>
          <iframe
            className={s.video}
            src="https://www.youtube.com/embed/LD6MLlVvBoI"
            title="Walkthrough of the Lindsey & Daniel wedding website"
            allow="fullscreen; picture-in-picture"
            allowFullScreen
            loading="lazy"
          />
        </section>

        {/* ============ CLOSING ============ */}
        <section className={s.close} aria-labelledby="cs-close">
          <div className={`${s.closeInner} reveal`}>
            <p className={`eyebrow ${s.eyebrow}`}>— the digital atelier —</p>
            <h2 id="cs-close" className="font-deco">
              your event, <span className={s.script}>online.</span>
            </h2>
            <p>
              Event web design is part of the Digital Atelier collection, along
              with branding and guest design.
            </p>
            <div className={s.actions}>
              <A href="/collections/digital-atelier" className="btn-gold">
                Explore the Digital Atelier
              </A>
              <A href="/portfolio" className="btn-ghost">
                Back to the portfolio
              </A>
            </div>
          </div>
        </section>
      </main>

      <SiteFooter />
    </>
  )
}
