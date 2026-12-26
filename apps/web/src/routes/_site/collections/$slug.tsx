import { createFileRoute, notFound } from '@tanstack/react-router'
import { collectionBySlug } from '@/content/collections'
import { getPortfolio } from '@/lib/server'
import { seo } from '@/lib/seo'
import { NotFound } from '@/pages/NotFound'
import { Collection } from '@/pages/Collection'

export const Route = createFileRoute('/_site/collections/$slug')({
  // ?package=<tier> records the package the visitor came for.
  validateSearch: (search): { package?: string } => ({
    package: typeof search.package === 'string' ? search.package : undefined,
  }),
  loader: async ({ params }) => {
    const collection = collectionBySlug(params.slug)
    if (!collection) throw notFound()
    const items = await getPortfolio()
    return items.filter((v) => v.collections.includes(collection.slug))
  },
  head: ({ params }) => {
    const collection = collectionBySlug(params.slug)
    return collection
      ? seo(
          `/collections/${collection.slug}`,
          `${collection.displayName} · Smile NOLA`,
          collection.philosophy,
        )
      : {}
  },
  component: Page,
  notFoundComponent: NotFound,
})

function Page() {
  const { slug } = Route.useParams()
  const videos = Route.useLoaderData()
  const tier = Route.useSearch().package
  const collection = collectionBySlug(slug)
  return collection ? (
    <Collection
      key={slug}
      collection={collection}
      videos={videos}
      initialPackage={tier}
    />
  ) : null
}
