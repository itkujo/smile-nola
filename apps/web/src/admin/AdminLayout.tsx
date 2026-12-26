import { useLocation, useRouter } from '@tanstack/react-router'
import { useState } from 'react'
import s from './AdminLayout.module.css'
import type { ReactNode } from 'react'
import { A } from '@/components/A'
import { LogoMark } from '@/components/brand/LogoMark'
import { api } from '@/lib/api'
import { cx } from '@/lib/cx'

const NAV = [
  { href: '/admin', label: 'Dashboard' },
  { href: '/admin/inquiries', label: 'Inquiries' },
  { href: '/admin/package-builder', label: 'Package Builder' },
  { href: '/admin/portfolio', label: 'Video Portfolio' },
  { href: '/admin/testimonials', label: 'Testimonials' },
  { href: '/admin/site-banner', label: 'Site Banner' },
  { href: '/admin/booth', label: 'Booth' },
]

export interface Build {
  commit: string
  /** When the image was built, as an ISO time, or "local". */
  time: string
}

interface Props {
  build: Build
  children: ReactNode
}

/** The bar and frame around every signed-in admin page. */
export function AdminLayout({ build, children }: Props) {
  const pathname = useLocation({ select: (l) => l.pathname })
  const router = useRouter()

  async function logOut() {
    await api('/auth/logout', { method: 'POST' }).catch(() => {})
    await router.navigate({ to: '/admin/login' })
  }

  return (
    <div className={s.adminBody}>
      <a className="skip-link" href="#admin-main">
        Skip to content
      </a>

      <header className={s.adminBar}>
        <A href="/admin" className={s.brand} aria-label="Admin home">
          <LogoMark variant="full-gold" width={120} label="Smile NOLA Admin" />
        </A>

        <nav className={s.adminNav} aria-label="Admin sections">
          <ul>
            {NAV.map((item) => (
              <li key={item.href}>
                <A
                  href={item.href}
                  className={cx(
                    s.navLink,
                    (item.href === '/admin'
                      ? pathname === '/admin'
                      : pathname.startsWith(item.href)) && s.isActive,
                  )}
                >
                  {item.label}
                </A>
              </li>
            ))}
          </ul>
        </nav>

        <div className={s.adminBarRight}>
          <BuildPill build={build} />

          <button type="button" className={s.logoutBtn} onClick={logOut}>
            Log out
          </button>
        </div>
      </header>

      <main id="admin-main" className={s.adminMain}>
        {children}
      </main>
    </div>
  )
}

/** Which build is running. Click to copy the full commit. */
function BuildPill({ build }: { build: Build }) {
  const [copied, setCopied] = useState(false)
  const day = new Date(build.time)
  const label = Number.isNaN(day.getTime())
    ? build.time
    : day.toLocaleDateString('en-US', { month: 'short', day: 'numeric' })

  async function copy() {
    try {
      await navigator.clipboard.writeText(build.commit)
      setCopied(true)
      setTimeout(() => setCopied(false), 1200)
    } catch {
      // The tooltip still shows it.
    }
  }

  return (
    <button
      type="button"
      className={cx(s.buildPill, copied && s.isCopied)}
      title={`build ${build.commit}\n${build.time}`}
      aria-label={`Build ${build.commit}, ${build.time}. Click to copy the commit.`}
      onClick={copy}
    >
      {copied ? (
        <span className={s.buildPillCopied}>copied</span>
      ) : (
        <>
          <span className={s.buildPillSha}>{build.commit.slice(0, 7)}</span>
          <span className={s.buildPillSep} aria-hidden="true">
            ·
          </span>
          <span className={s.buildPillTime}>{label}</span>
        </>
      )}
    </button>
  )
}
