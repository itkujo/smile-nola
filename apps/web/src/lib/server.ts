import { createServerFn } from '@tanstack/react-start'
import { getRequest } from '@tanstack/react-start/server'
import { API_URL, forwardedHeaders } from './upstream'
import type { Banner, PortfolioItem, Testimonial } from './types'
import type { BuilderProps } from '@/components/builder/Builder'

interface Content {
  banner: Banner
  portfolio: Array<PortfolioItem>
  testimonials: Array<Testimonial>
}

/**
 * What the public pages show. If the API is not answering, the pages still
 * render without it: most of each page is written into the site itself.
 */
async function content(): Promise<Content | null> {
  try {
    const res = await fetch(`${API_URL}/internal/content`, {
      signal: AbortSignal.timeout(5000),
    })
    if (!res.ok) throw new Error(`the API answered ${res.status}`)
    return (await res.json()) as Content
  } catch (err) {
    console.error('could not load site content:', err)
    return null
  }
}

export const getBanner = createServerFn().handler(
  async () => (await content())?.banner ?? null,
)

/** Up to five featured testimonials, or the first three when none is featured. */
export const getHomeTestimonials = createServerFn().handler(async () => {
  const all = (await content())?.testimonials ?? []
  const featured = all.filter((t) => t.featured === 1)
  return featured.length > 0 ? featured.slice(0, 5) : all.slice(0, 3)
})

export const getPortfolio = createServerFn().handler(
  async () => (await content())?.portfolio ?? [],
)

/** A builder invite. An unknown or expired one is null: the visitor starts fresh. */
export const getInvite = createServerFn()
  .validator((token: string) => token)
  .handler(async ({ data: token }): Promise<BuilderProps['invite']> => {
    try {
      const res = await fetch(
        `${API_URL}/api/v1/builder/invites/${encodeURIComponent(token)}`,
        {
          headers: forwardedHeaders(getRequest()),
          signal: AbortSignal.timeout(5000),
        },
      )
      if (!res.ok) return null
      const found = await res.json()
      return { token, inquiryId: found.inquiryId, prefill: found.prefill }
    } catch (err) {
      console.error('could not look up an invite:', err)
      return null
    }
  })

/** The OpenAPI document, which the developers page is drawn from. */
export const getApiDocument = createServerFn().handler(async () => {
  const res = await fetch(`${API_URL}/api/v1/openapi.json`, {
    headers: forwardedHeaders(getRequest()),
    signal: AbortSignal.timeout(5000),
  })
  if (!res.ok) throw new Error(`the API answered ${res.status}`)
  return res.text()
})

/** Which build is running, for the pill in the admin bar. */
export const getBuild = createServerFn().handler(() => ({
  commit: process.env.SOURCE_COMMIT || 'dev',
  time: import.meta.env.VITE_BUILD_TIME || 'local',
}))
