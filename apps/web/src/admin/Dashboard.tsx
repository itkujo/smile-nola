import s from './Dashboard.module.css'
import { A } from '@/components/A'

export interface Counts {
  new: number
  contacted: number
  closed: number
  total: number
}

/** /admin: how many inquiries there are, and shortcuts. */
export function Dashboard({ counts }: { counts: Counts }) {
  return (
    <>
      <header className={s.head}>
        <p className={`eyebrow ${s.eyebrow}`}>— smile nola admin —</p>
        <h1 className="font-deco">good to have you back.</h1>
      </header>

      <div className={s.statGrid}>
        <A href="/admin/inquiries?status=new" className={s.statCard}>
          <span className={`${s.num} font-deco`}>{counts.new}</span>
          <span className={s.label}>New inquiries</span>
        </A>
        <A href="/admin/inquiries?status=contacted" className={s.statCard}>
          <span className={`${s.num} font-deco`}>{counts.contacted}</span>
          <span className={s.label}>In conversation</span>
        </A>
        <A href="/admin/inquiries?status=closed" className={s.statCard}>
          <span className={`${s.num} font-deco`}>{counts.closed}</span>
          <span className={s.label}>Closed</span>
        </A>

        <A href="/admin/inquiries?status=all" className={s.statCard}>
          <span className={`${s.num} font-deco`}>{counts.total}</span>
          <span className={s.label}>Total · all time</span>
        </A>
      </div>

      <section className={s.quick}>
        <h2 className="font-deco">quick actions</h2>
        <div className={s.links}>
          <A href="/admin/inquiries?status=all" className={s.quickLink}>
            <span className={s.qkTitle}>All inquiries</span>
            <span className={s.qkSub}>
              View, filter, update status, export CSV
            </span>
          </A>
          <A href="/admin/portfolio" className={s.quickLink}>
            <span className={s.qkTitle}>Video Portfolio</span>
            <span className={s.qkSub}>Add or remove video embeds</span>
          </A>
          <A href="/admin/testimonials" className={s.quickLink}>
            <span className={s.qkTitle}>Testimonials</span>
            <span className={s.qkSub}>Add or feature client quotes</span>
          </A>
          <A href="/admin/site-banner" className={s.quickLink}>
            <span className={s.qkTitle}>Site Banner</span>
            <span className={s.qkSub}>
              Flip on a sale or announcement, sitewide
            </span>
          </A>
        </div>
      </section>
    </>
  )
}
