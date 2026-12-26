import s from './Contact.module.css'
import { SiteHeader } from '@/components/layout/SiteHeader'
import { SiteFooter } from '@/components/layout/SiteFooter'
import { AmbientGlow } from '@/components/brand/AmbientGlow'
import { DecoOrnament } from '@/components/brand/DecoOrnament'
import { GoldDivider } from '@/components/brand/GoldDivider'
import { InquiryFormDeep } from '@/components/forms/InquiryFormDeep'

/** /contact: the full inquiry form. */
export function Contact({ preselect }: { preselect?: string }) {
  return (
    <>
      <SiteHeader />

      <main id="main">
        {/* ============ HERO ============ */}
        <section className={s.cHero} aria-labelledby="contact-title">
          <DecoOrnament opacity={0.04} />
          <AmbientGlow />

          <div className={s.cHeroInner}>
            <p className={`eyebrow ${s.eyebrow}`}>
              — let's design your moment —
            </p>
            <h1 id="contact-title" className={`${s.cTitle} font-deco`}>
              tell us about the <span className={s.script}>event</span> you're
              imagining.
            </h1>
            <p className={s.cLede}>
              Five collections, one production house. The more you share below,
              the more tailored our reply will be. Daniel responds to every
              inquiry personally — typically within 24 hours.
            </p>
            <GoldDivider width="200px" />
          </div>
        </section>

        {/* ============ DEEP FORM ============ */}
        <section className={s.cBody} aria-labelledby="form-heading">
          <InquiryFormDeep preselect={preselect} />
        </section>

        {/* ============ QUIET CLOSING ============ */}
        <section className={s.cClosing}>
          <p className={s.closingLine}>
            Prefer to start with a direct email or call? You can reach Daniel at{' '}
            <a href="mailto:smilenolainfo@gmail.com">smilenolainfo@gmail.com</a>{' '}
            or <a href="tel:+18588591851">858-859-1851</a> — or send the form
            above and we'll route the conversation.
          </p>
        </section>
      </main>

      <SiteFooter />
    </>
  )
}
