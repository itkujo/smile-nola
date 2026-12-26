import { createFileRoute } from '@tanstack/react-router'
import { getInvite } from '@/lib/server'
import { seo } from '@/lib/seo'
import { Build } from '@/pages/Build'
import builderCss from '@/styles/builder.css?url'

export const Route = createFileRoute('/_site/build')({
  validateSearch: (search): { invite?: string } => ({
    invite:
      typeof search.invite === 'string' && search.invite.trim()
        ? search.invite.trim()
        : undefined,
  }),
  loaderDeps: ({ search }) => ({ invite: search.invite }),
  loader: ({ deps }) => (deps.invite ? getInvite({ data: deps.invite }) : null),
  head: () => {
    const page = seo('/build', 'Build Your Smile NOLA Event Experience')
    return {
      ...page,
      links: [...page.links, { rel: 'stylesheet', href: builderCss }],
    }
  },
  component: () => <Build invite={Route.useLoaderData()} />,
})
