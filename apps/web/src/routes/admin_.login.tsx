import { createFileRoute, redirect } from '@tanstack/react-router'
import { Login } from '@/admin/Login'
import { siteLinks } from '@/lib/site-head'

export const Route = createFileRoute('/admin_/login')({
  ssr: false,
  // Only ever sends someone on to an admin page.
  validateSearch: (search): { next?: string } => ({
    next:
      typeof search.next === 'string' && /^\/admin(?![^/?#])/.test(search.next)
        ? search.next
        : undefined,
  }),
  beforeLoad: async ({ search }) => {
    const res = await fetch('/api/v1/me')
    if (res.ok) throw redirect({ href: search.next ?? '/admin' })
  },
  head: () => ({
    meta: [
      { title: 'Admin Login · Smile NOLA' },
      { name: 'robots', content: 'noindex,nofollow' },
    ],
    links: siteLinks,
  }),
  component: () => <Login next={Route.useSearch().next ?? '/admin'} />,
})
