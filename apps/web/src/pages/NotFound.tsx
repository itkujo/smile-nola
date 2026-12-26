import s from './NotFound.module.css'
import { SiteHeader } from '@/components/layout/SiteHeader'
import { SiteFooter } from '@/components/layout/SiteFooter'
import { AmbientGlow } from '@/components/brand/AmbientGlow'
import { DecoOrnament } from '@/components/brand/DecoOrnament'
import { DecoCorner } from '@/components/brand/DecoCorner'
import { A } from '@/components/A'

/** Shown, with a 404 status, for any address the site does not have. */
export function NotFound() {
  return (
    <>
      <title>Lost · Smile NOLA</title>
      <meta
        name="description"
        content="That page isn't here. Let's get you back somewhere useful."
      />
      <meta name="robots" content="noindex" />
      <SiteHeader />

      <main id="main">
        <section className={s.nf}>
          <DecoOrnament opacity={0.04} />
          <AmbientGlow />
          <DecoCorner position="tl" size="md" animate delay={200} />
          <DecoCorner position="tr" size="md" animate delay={300} />
          <DecoCorner position="bl" size="md" animate delay={400} />
          <DecoCorner position="br" size="md" animate delay={500} />

          <div className={s.nfInner}>
            <p className={`eyebrow ${s.eyebrow}`}>— 404 —</p>
            <h1 className="font-deco">
              that <span className={s.script}>moment</span> isn't here.
            </h1>
            <p className={s.body}>
              The page you're looking for either moved or never existed. Let's
              get you back somewhere useful.
            </p>
            <div className={s.links}>
              <A href="/" className="btn-gold">
                Smile NOLA · home
              </A>
              <A href="/collections" className="btn-ghost">
                Explore collections
              </A>
            </div>
          </div>
        </section>
      </main>

      <SiteFooter />
    </>
  )
}
