import s from './About.module.css'
import { SiteHeader } from '@/components/layout/SiteHeader'
import { SiteFooter } from '@/components/layout/SiteFooter'
import { AmbientGlow } from '@/components/brand/AmbientGlow'
import { DecoCorner } from '@/components/brand/DecoCorner'
import { DecoOrnament } from '@/components/brand/DecoOrnament'
import { GoldDivider } from '@/components/brand/GoldDivider'
import { A } from '@/components/A'

/**
 * /about — Smile NOLA's founder story and operating standard.
 *
 * Voice rules (brand brief §3):
 *   • Confident, warm, high-end coaching tone.
 *   • Translates Daniel's technical-leadership background through the
 *     luxury-event lens — discipline, reliability, end-to-end production —
 *     NOT through cybersecurity or cloud detail.
 *   • Holimount script reserved for one signature accent on this page
 *     (the founder's name closer).
 *
 * Owner: please review and edit before launch — see content responsibilities
 * in docs/superpowers/specs/2026-05-10-smile-nola-marketing-site-design.md §13.
 */
export function About() {
  return (
    <>
      <SiteHeader />

      <main id="main">
        {/* ============ HERO ============ */}
        <section className={s.aboutHero} aria-labelledby="about-title">
          <DecoOrnament opacity={0.04} />
          <AmbientGlow />
          <DecoCorner position="tl" size="md" animate delay={300} />
          <DecoCorner position="tr" size="md" animate delay={400} />
          <DecoCorner position="bl" size="md" animate delay={500} />
          <DecoCorner position="br" size="md" animate delay={600} />

          <div className={s.aboutHeroInner}>
            <p className={`eyebrow ${s.eyebrow}`}>— about smile nola —</p>
            <h1 id="about-title" className={`${s.aboutTitle} font-deco`}>
              designed in <span className={s.script}>new orleans,</span>{' '}
              delivered with intent.
            </h1>
            <p className={s.aboutLede}>
              Smile NOLA is a luxury event production house. Lighting, video
              walls, concert-grade sound, cinematic videography, event web
              design, and photo experiences — five collections, engineered as
              one polished evening.
            </p>
            <GoldDivider width="220px" />
          </div>
        </section>

        {/* ============ FOUNDER STORY ============ */}
        <section className={s.founder} aria-labelledby="founder-heading">
          <div className={s.founderGrid}>
            <aside className={`${s.founderPortrait} reveal`}>
              <div className={`${s.portraitInner} ${s.hasImage}`}>
                <img
                  src="/images/daniel.jpg"
                  alt="Daniel Velez, founder of Smile NOLA, in a forest-green suit and cream tie photographed in a tropical garden courtyard"
                  width="880"
                  height="1100"
                  loading="lazy"
                  decoding="async"
                />
                <span className={`${s.caption} font-deco`}>daniel velez</span>
                <DecoCorner position="tl" size="sm" />
                <DecoCorner position="br" size="sm" />
              </div>
            </aside>

            <div className={s.founderBody}>
              <p className={`eyebrow ${s.eyebrow} reveal`}>
                — meet the founder —
              </p>
              <h2 id="founder-heading" className="font-deco reveal">
                daniel velez, founder.
              </h2>

              <div className={`${s.founderText} reveal-stagger`}>
                <p className="reveal">
                  Daniel founded Smile NOLA on a simple conviction: New Orleans
                  clients deserve a production company, not a rental catalog.
                  The difference shows up everywhere — in how the room sounds,
                  how the light falls, how the camera moves, how the inquiry is
                  answered.
                </p>
                <p className="reveal">
                  His background is in commercial production at scale: fifteen
                  years architecting audio, video, networking, and control
                  systems for venues, restaurants, hotels, and student-housing
                  campuses across the Gulf Coast. An Army veteran, a multi-time
                  technology founder (RelentNet, FNIT, Animeniacs.shop), and a
                  bilingual native of the New Orleans region — the kind of
                  operator who's been responsible for things that absolutely had
                  to work.
                </p>
                <p className="reveal">
                  Smile NOLA brings that same discipline to the part of the
                  evening guests actually remember: the first dance, the toast,
                  the camera's slow push toward the kiss. Every detail
                  engineered. Nothing left to chance.
                </p>
              </div>
            </div>
          </div>
        </section>

        {/* ============ THE LINEAGE — Ed Masters / Legend + Luxe Films ============ */}
        <section className={s.lineage} aria-labelledby="lineage-heading">
          <div className={`${s.lineageInner} reveal`}>
            <p className={`eyebrow ${s.eyebrow}`}>— the lineage —</p>
            <h2 id="lineage-heading" className="font-deco">
              learned from a master.
            </h2>
            <p>
              Smile NOLA's videography craft was shaped under the mentorship of{' '}
              <strong>Ed Masters</strong> of{' '}
              <a
                href="https://www.legendluxefilms.com/"
                target="_blank"
                rel="noopener noreferrer"
              >
                Legend + Luxe Films
              </a>{' '}
              — one of the Greater New Orleans region's most respected wedding
              filmmakers. Ed's approach to cinematic storytelling — the
              discipline of capturing not just the events but the quiet,
              in-between moments — is the standard Smile NOLA's Visionary Suite
              is built around.
            </p>
            <p className={s.muted}>
              Ed runs his own studio; he is a mentor and an inspiration, not a
              business partner. Our gratitude here is editorial, not commercial.
            </p>
          </div>
        </section>

        {/* ============ THE STANDARD ============ */}
        <section className={s.standard} aria-labelledby="standard-heading">
          <header className="reveal">
            <p className={`eyebrow ${s.eyebrow}`}>
              — the smile nola standard —
            </p>
            <h2 id="standard-heading" className="font-deco">
              how working with us actually feels.
            </h2>
          </header>

          <ol className={`${s.steps} reveal-stagger`}>
            <li className={`${s.step} reveal`}>
              <span className={`${s.stepNum} font-deco`}>01</span>
              <div className={s.stepBody}>
                <h3 className="font-deco">a real conversation, first.</h3>
                <p>
                  Inquiry forms route to a real reply within 24 hours — never a
                  generic quote, never a sales pipeline. We start by
                  understanding what you're trying to create.
                </p>
              </div>
            </li>

            <li className={`${s.step} reveal`}>
              <span className={`${s.stepNum} font-deco`}>02</span>
              <div className={s.stepBody}>
                <h3 className="font-deco">a proposal, not a price sheet.</h3>
                <p>
                  The proposal lays out exactly what we're delivering, why those
                  choices matter for your event, and what the production day
                  looks like end to end. Pricing is transparent; the
                  conversation is consultative.
                </p>
              </div>
            </li>

            <li className={`${s.step} reveal`}>
              <span className={`${s.stepNum} font-deco`}>03</span>
              <div className={s.stepBody}>
                <h3 className="font-deco">site visits, when they matter.</h3>
                <p>
                  First time at the venue, complex rig, unusual power, tight
                  sightlines — we walk it end to end. Repeat venues, simple
                  setups, or events where there's nothing to map — we save you
                  the meeting and plan from your event docs. Either way, no
                  surprises on the day.
                </p>
              </div>
            </li>

            <li className={`${s.step} reveal`}>
              <span className={`${s.stepNum} font-deco`}>04</span>
              <div className={s.stepBody}>
                <h3 className="font-deco">a polished evening.</h3>
                <p>
                  On the day, an on-site operator runs each system. Lighting
                  cues hit on time, sound is tuned to the room, cameras move
                  cinematically, the booth feels like part of the décor — and
                  you get to be present at your own event.
                </p>
              </div>
            </li>

            <li className={`${s.step} reveal`}>
              <span className={`${s.stepNum} font-deco`}>05</span>
              <div className={s.stepBody}>
                <h3 className="font-deco">the lasting record.</h3>
                <p>
                  Films, photos, and digital deliverables are color-corrected,
                  branded, and delivered on a timeline you can rely on. Your
                  event gets told back to you the way it actually felt.
                </p>
              </div>
            </li>
          </ol>
        </section>

        {/* ============ CLOSING ============ */}
        <section className={s.aboutClose} aria-labelledby="close-heading">
          <DecoCorner position="tl" size="md" />
          <DecoCorner position="tr" size="md" />
          <DecoCorner position="bl" size="md" />
          <DecoCorner position="br" size="md" />

          <div className={`${s.closeInner} reveal`}>
            <p className={`eyebrow ${s.eyebrow}`}>— ready when you are —</p>
            <h2 id="close-heading" className={`${s.closeHeadline} font-deco`}>
              let's design something{' '}
              <span className={s.script}>your guests</span> won't forget.
            </h2>
            <A href="/contact" className="btn-gold">
              Begin your inquiry
            </A>

            <div className={s.signature}>
              <p className={s.sigLine}>— with intention,</p>
              <p className={`${s.sigName} font-signature`}>Daniel Velez</p>
              <p className={s.sigRole}>founder · smile nola</p>
            </div>
          </div>
        </section>
      </main>

      <SiteFooter />
    </>
  )
}
