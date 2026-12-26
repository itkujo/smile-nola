import { createFileRoute } from '@tanstack/react-router'
import { getPortfolio } from '@/lib/server'
import { seo } from '@/lib/seo'
import { Portfolio } from '@/pages/Portfolio'

export const Route = createFileRoute('/_site/portfolio')({
  validateSearch: (search): { collection?: string } => ({
    collection:
      typeof search.collection === 'string' ? search.collection : undefined,
  }),
  loader: () => getPortfolio(),
  head: () =>
    seo(
      '/portfolio',
      'Video Portfolio · Smile NOLA',
      'Recent Smile NOLA films across all five collections — wedding, event, and brand work from our videography team.',
    ),
  component: () => (
    <Portfolio
      items={Route.useLoaderData()}
      initialFilter={Route.useSearch().collection}
    />
  ),
})
