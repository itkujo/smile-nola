import { useEffect, useRef } from 'react'
import type { PortfolioItem } from '@/lib/types'
import { embedSrc } from '@/lib/video'
import { A } from '@/components/A'
import s from '@/pages/Portfolio.module.css'

interface Props {
  item: PortfolioItem
  onClose: () => void
}

/** Plays a video over the page. Escape, the backdrop or the × closes it. */
export function VideoPlayer({ item, onClose }: Props) {
  const closeButton = useRef<HTMLButtonElement>(null)

  useEffect(() => {
    const cameFrom = document.activeElement as HTMLElement | null
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
    }
    closeButton.current?.focus()
    document.body.style.overflow = 'hidden'
    // Pauses the page's animations, which would compete with the video.
    document.body.dataset.videoOpen = ''
    document.addEventListener('keydown', onKey)
    return () => {
      document.body.style.overflow = ''
      delete document.body.dataset.videoOpen
      document.removeEventListener('keydown', onKey)
      cameFrom?.focus()
    }
    // Once per opening; a new onClose must not move the focus again.
  }, [])

  const src = embedSrc(item)
  return (
    <div
      className={s.pfModal}
      aria-modal="true"
      role="dialog"
      aria-label={item.title}
    >
      <button
        type="button"
        className={s.pfModalBackdrop}
        aria-label="Close"
        tabIndex={-1}
        onClick={onClose}
      />
      <div className={s.pfModalFrame}>
        <button
          ref={closeButton}
          type="button"
          className={s.pfModalClose}
          aria-label="Close video"
          onClick={onClose}
        >
          ×
        </button>
        <h3 className={`${s.pfModalTitle} font-deco`}>{item.title}</h3>
        <div className={s.pfModalIframeWrap}>
          <iframe
            className={s.pfModalIframe}
            src={`${src}${src.includes('?') ? '&' : '?'}autoplay=1`}
            title={item.title}
            allow="autoplay; fullscreen; picture-in-picture"
            allowFullScreen
          />
        </div>
        {item.gallery_url && (
          <a
            className={s.pfModalGallery}
            href={item.gallery_url}
            target="_blank"
            rel="noopener noreferrer"
          >
            View the full gallery <span aria-hidden="true">→</span>
          </a>
        )}
        {item.case_study_url && (
          <A className={s.pfModalGallery} href={item.case_study_url}>
            Case study <span aria-hidden="true">→</span>
          </A>
        )}
      </div>
    </div>
  )
}
