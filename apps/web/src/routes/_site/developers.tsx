import { createFileRoute } from '@tanstack/react-router'
import { getApiDocument } from '@/lib/server'
import { seo } from '@/lib/seo'
import { Developers } from '@/pages/Developers'

export const Route = createFileRoute('/_site/developers')({
  loader: () => getApiDocument(),
  head: () =>
    seo(
      '/developers',
      'Developers',
      'The Smile NOLA API: base URL, tokens, scopes, errors, paging and every endpoint.',
    ),
  component: () => <Developers document={Route.useLoaderData()} />,
})
