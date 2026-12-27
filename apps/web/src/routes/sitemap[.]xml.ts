import { createFileRoute } from '@tanstack/react-router'
import { COLLECTIONS } from '@/content/collections'
import { ORIGIN } from '@/lib/seo'

const PAGES = [
  ['/', 'weekly', '1.0'],
  ['/collections', 'monthly', '0.9'],
  ...COLLECTIONS.map((c) => [`/collections/${c.slug}`, 'monthly', '0.85']),
  ['/portfolio', 'weekly', '0.7'],
  ['/work/lindsey-daniel-wedding-site', 'monthly', '0.6'],
  ['/work/gracie-grey-wedding-film', 'monthly', '0.6'],
  ['/work/kalli-thibault-wedding-film', 'monthly', '0.6'],
  ['/about', 'monthly', '0.6'],
  ['/contact', 'monthly', '0.6'],
]

export const Route = createFileRoute('/sitemap.xml')({
  server: {
    handlers: {
      GET: () => {
        const today = new Date().toISOString().slice(0, 10)
        const urls = PAGES.map(
          ([path, often, priority]) => `  <url>
    <loc>${ORIGIN}${path}</loc>
    <lastmod>${today}</lastmod>
    <changefreq>${often}</changefreq>
    <priority>${priority}</priority>
  </url>`,
        )
        return new Response(
          `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${urls.join('\n')}
</urlset>
`,
          {
            headers: {
              'Content-Type': 'application/xml; charset=utf-8',
              'Cache-Control': 'public, max-age=3600',
            },
          },
        )
      },
    },
  },
})
