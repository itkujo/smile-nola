import { useRouter } from '@tanstack/react-router'
import { useEffect } from 'react'

/** Fade `.reveal` elements in as they scroll into view, on every page shown. */
export function useReveal() {
  const router = useRouter()
  useEffect(() => {
    const io = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (!entry.isIntersecting) continue
          entry.target.classList.add('is-visible')
          io.unobserve(entry.target)
        }
      },
      { threshold: 0.12, rootMargin: '0px 0px -10% 0px' },
    )
    const watch = () =>
      document
        .querySelectorAll('.reveal:not(.is-visible)')
        .forEach((el) => io.observe(el))
    watch()
    const stop = router.subscribe('onRendered', watch)
    return () => {
      stop()
      io.disconnect()
    }
  }, [router])
}
