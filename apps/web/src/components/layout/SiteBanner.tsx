import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import s from './SiteBanner.module.css'
import type { Banner } from '@/lib/types'
import { A } from '@/components/A'

const STORAGE_KEY = 'sn-banner-dismissed'
const useBeforePaint =
  typeof window === 'undefined' ? useEffect : useLayoutEffect

function read() {
  try {
    return sessionStorage.getItem(STORAGE_KEY)
  } catch {
    return null
  }
}

/**
 * The announcement strip above the header, set in the admin.
 *
 * Closing it lasts for the browsing session. What is remembered is the
 * announcement's content, so a new announcement shows again at once.
 */
export function SiteBanner({ banner }: { banner: Banner | null }) {
  const ref = useRef<HTMLElement>(null)
  const [hidden, setHidden] = useState(false)
  const shown = Boolean(banner?.enabled && banner.message.trim())
  const content = banner
    ? [banner.message, banner.variant, banner.linkUrl, banner.linkLabel].join(
        '|',
      )
    : ''

  useBeforePaint(() => setHidden(read() === content), [content])

  // The fixed header sits below whatever part of the banner is still on screen.
  useBeforePaint(() => {
    const root = document.documentElement
    const el = ref.current
    if (!shown || hidden || !el) return
    let frame = 0
    const publish = () => {
      frame = 0
      const { height, bottom } = el.getBoundingClientRect()
      const visible = Math.max(0, Math.min(height, bottom))
      root.style.setProperty('--sn-banner-height', `${visible}px`)
    }
    const onScroll = () => {
      frame ||= requestAnimationFrame(publish)
    }
    publish()
    window.addEventListener('scroll', onScroll, { passive: true })
    window.addEventListener('resize', onScroll, { passive: true })
    return () => {
      cancelAnimationFrame(frame)
      window.removeEventListener('scroll', onScroll)
      window.removeEventListener('resize', onScroll)
      root.style.setProperty('--sn-banner-height', '0px')
    }
  }, [shown, hidden, content])

  if (!banner || !shown) return null

  function dismiss() {
    setHidden(true)
    try {
      sessionStorage.setItem(STORAGE_KEY, content)
    } catch {
      // Storage is blocked: it stays closed until the next full page load.
    }
  }

  return (
    <aside
      ref={ref}
      className={`${s.siteBanner} ${s[`site-banner--${banner.variant}`]}`}
      role="region"
      aria-label="Site announcement"
      hidden={hidden}
    >
      <div className={s.siteBannerInner}>
        <p className={s.siteBannerMessage}>
          <span className={s.siteBannerText}>{banner.message}</span>
          {banner.linkUrl && banner.linkLabel && (
            <A className={s.siteBannerLink} href={banner.linkUrl}>
              {banner.linkLabel}
              <span className={s.siteBannerArrow} aria-hidden="true">
                →
              </span>
            </A>
          )}
        </p>
        <button
          type="button"
          className={s.siteBannerDismiss}
          aria-label="Dismiss announcement"
          onClick={dismiss}
        >
          <svg width="14" height="14" viewBox="0 0 14 14" aria-hidden="true">
            <path
              d="M1 1 L13 13 M13 1 L1 13"
              stroke="currentColor"
              strokeWidth="1.5"
              strokeLinecap="round"
              fill="none"
            />
          </svg>
        </button>
      </div>
    </aside>
  )
}
