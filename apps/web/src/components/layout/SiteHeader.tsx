import { useLocation } from '@tanstack/react-router'
import { useEffect, useState } from 'react'
import s from './SiteHeader.module.css'
import { A } from '@/components/A'
import { LogoMark } from '@/components/brand/LogoMark'
import { cx } from '@/lib/cx'

const NAV = [
  { href: '/collections', label: 'Collections' },
  { href: '/portfolio', label: 'Portfolio' },
  { href: '/about', label: 'About' },
  { href: '/contact', label: 'Contact' },
]

/**
 * The top navigation. It lies over the first section, and gains a frosted
 * background once the visitor scrolls past half a screen.
 */
export function SiteHeader() {
  const pathname = useLocation({ select: (l) => l.pathname })
  const [scrolled, setScrolled] = useState(false)

  useEffect(() => {
    const update = () => setScrolled(window.scrollY > window.innerHeight * 0.5)
    update()
    window.addEventListener('scroll', update, { passive: true })
    window.addEventListener('resize', update, { passive: true })
    return () => {
      window.removeEventListener('scroll', update)
      window.removeEventListener('resize', update)
    }
  }, [])

  return (
    <header className={cx(s.siteHeader, scrolled && s.isScrolled)}>
      <A href="/" className={s.brand} aria-label="Smile NOLA — home">
        <LogoMark variant="full-gold" width={148} label="" />
      </A>

      <nav className={s.siteNav} aria-label="Primary">
        <ul>
          {NAV.map((item) => (
            <li key={item.href}>
              <A
                href={item.href}
                className={cx(
                  s.navLink,
                  pathname.startsWith(item.href) && s.isActive,
                )}
              >
                {item.label}
              </A>
            </li>
          ))}
        </ul>
      </nav>

      <A href="/contact" className={s.inquireBtn}>
        Inquire
      </A>
    </header>
  )
}
