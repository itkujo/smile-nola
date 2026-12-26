import { createFileRoute } from '@tanstack/react-router'
import { seo } from '@/lib/seo'
import { Contact } from '@/pages/Contact'

export const Route = createFileRoute('/_site/contact')({
  // ?collection=<slug> ticks that service when the page opens.
  validateSearch: (search): { collection?: string } => ({
    collection:
      typeof search.collection === 'string' ? search.collection : undefined,
  }),
  head: () =>
    seo(
      '/contact',
      'Contact · Smile NOLA',
      'Begin your inquiry with Smile NOLA — luxury event production in New Orleans. Photo booth, videography, web design, lighting, video walls, and concert-grade sound.',
    ),
  component: () => <Contact preselect={Route.useSearch().collection} />,
})
