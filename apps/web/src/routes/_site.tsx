import { Outlet, createFileRoute } from '@tanstack/react-router'
import { SiteBanner } from '@/components/layout/SiteBanner'
import { getBanner } from '@/lib/server'
import { siteLinks } from '@/lib/site-head'
import { useReveal } from '@/lib/use-reveal'

const business = {
  '@context': 'https://schema.org',
  '@type': 'LocalBusiness',
  name: 'Smile NOLA',
  description:
    'Luxury event production — lighting, video walls, concert-grade sound, videography, and event web design in New Orleans.',
  areaServed: 'New Orleans, LA',
  url: 'https://smile-nola.com',
  image: 'https://smile-nola.com/logos/full-logo-gold.svg',
  email: 'smilenolainfo@gmail.com',
  telephone: '+1-858-859-1851',
}

/** Every public page: brand styles, the announcement banner and analytics. */
export const Route = createFileRoute('/_site')({
  loader: () => getBanner(),
  head: () => ({
    links: siteLinks,
    scripts: [
      { type: 'application/ld+json', children: JSON.stringify(business) },
      // Self-hosted Plausible, live site only. The file name turns on outbound
      // link, download and tagged-event tracking. The second script queues
      // events sent before the first has loaded.
      ...(import.meta.env.PROD
        ? [
            {
              defer: true,
              'data-domain': 'smile-nola.com',
              src: 'https://plausible.relentnet.dev/js/script.outbound-links.file-downloads.tagged-events.js',
            },
            {
              children:
                'window.plausible = window.plausible || function () { (window.plausible.q = window.plausible.q || []).push(arguments) }',
            },
          ]
        : []),
    ],
  }),
  component: Site,
})

function Site() {
  useReveal()
  return (
    <>
      <a className="skip-link" href="#main">
        Skip to content
      </a>
      <SiteBanner banner={Route.useLoaderData()} />
      <Outlet />
    </>
  )
}
