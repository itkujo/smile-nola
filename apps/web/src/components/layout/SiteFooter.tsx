import s from './SiteFooter.module.css'
import { LogoMark } from '@/components/brand/LogoMark'
import { COLLECTIONS } from '@/content/collections'
import { A } from '@/components/A'

/**
 * SiteFooter — global footer used on every page.
 *
 * Three regions: brand (logo + tagline), quick-links columns, contact.
 * Email and phone are owner-confirmed real lines. Instagram is still a
 * placeholder; owner provides post-launch.
 *
 * The Discover column derives its order from COLLECTIONS so the priority
 * rule in src/content/collections.ts is the single source of truth.
 */
export function SiteFooter() {
  const CONTACT = {
    email: 'smilenolainfo@gmail.com',
    phone: '858-859-1851',
    location: 'New Orleans · Louisiana',
    // TODO(owner): set real Instagram handle before launch
    instagram: null as { url: string; handle: string } | null,
  }

  const DISCOVER = [
    { href: '/collections', label: 'All Collections' },
    ...COLLECTIONS.map((c) => ({
      href: `/collections/${c.slug}`,
      // Compact "Smile · photo booth experiences" style — first segment of the tagline.
      label: `${c.shortName} · ${c.tagline.split('·')[0].trim()}`,
    })),
  ]

  const STUDIO = [
    { href: '/about', label: 'About Smile NOLA' },
    { href: '/portfolio', label: 'Portfolio' },
    { href: '/contact', label: 'Begin Your Inquiry' },
  ]

  const year = new Date().getFullYear()

  return (
    <footer className={s.siteFooter}>
      <div className={s.footerInner}>
        <div className={s.brandRegion}>
          <LogoMark variant="wordmark" width={200} color="var(--sn-gold)" />
          <p className={s.tagline}>cinematic event production · new orleans</p>
        </div>

        <nav className={s.links} aria-label="Footer navigation">
          <div className={s.column}>
            <h4>Discover</h4>
            <ul>
              {DISCOVER.map((item) => (
                <li key={item.href}>
                  <A href={item.href}>{item.label}</A>
                </li>
              ))}
            </ul>
          </div>

          <div className={s.column}>
            <h4>Studio</h4>
            <ul>
              {STUDIO.map((item) => (
                <li key={item.href}>
                  <A href={item.href}>{item.label}</A>
                </li>
              ))}
            </ul>
          </div>

          <div className={s.column}>
            <h4>Contact</h4>
            <ul>
              <li>
                <A href={`mailto:${CONTACT.email}`}>{CONTACT.email}</A>
              </li>
              {CONTACT.phone && (
                <li>
                  <A href={`tel:${CONTACT.phone.replace(/[^0-9+]/g, '')}`}>
                    {CONTACT.phone}
                  </A>
                </li>
              )}
              {CONTACT.instagram && (
                <li>
                  <A
                    href={CONTACT.instagram.url}
                    target="_blank"
                    rel="noopener noreferrer"
                  >
                    instagram · {CONTACT.instagram.handle}
                  </A>
                </li>
              )}
              <li className={s.muted}>{CONTACT.location}</li>
            </ul>
          </div>
        </nav>
      </div>

      <div className={s.legal}>
        <p>© {year} Smile NOLA · cinematic event production · new orleans</p>
        <A
          href="/admin"
          className={s.adminLink}
          aria-label="Administrator login"
        >
          admin
        </A>
      </div>
    </footer>
  )
}
