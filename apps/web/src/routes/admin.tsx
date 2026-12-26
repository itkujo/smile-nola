import { Outlet, createFileRoute, redirect } from '@tanstack/react-router'
import { AdminLayout } from '@/admin/AdminLayout'
import { ApiError } from '@/lib/api'
import { getBuild } from '@/lib/server'
import { siteLinks } from '@/lib/site-head'

/**
 * Everything behind the admin password. These pages run in the browser only
 * and ask the API for their data with the visitor's session cookie; the API
 * is what refuses anyone who is not signed in.
 */
export const Route = createFileRoute('/admin')({
  ssr: false,
  beforeLoad: async ({ location }) => {
    const res = await fetch('/api/v1/me')
    if (res.status === 401)
      throw redirect({
        to: '/admin/login',
        search: { next: location.href },
      })
  },
  loader: () => getBuild(),
  head: () => ({
    meta: [{ name: 'robots', content: 'noindex,nofollow' }],
    links: siteLinks,
  }),
  component: () => (
    <AdminLayout build={Route.useLoaderData()}>
      <Outlet />
    </AdminLayout>
  ),
  errorComponent: ({ error }) => <Problem error={error} />,
  notFoundComponent: () => <p>There is no such admin page.</p>,
})

function Problem({ error }: { error: unknown }) {
  const missing = error instanceof ApiError && error.status === 404
  return (
    <main style={{ padding: '20vh 24px', textAlign: 'center' }}>
      <p>
        {missing
          ? 'Not found.'
          : String(error instanceof Error ? error.message : error)}
      </p>
      <p>
        <a href="/admin">← Back to the dashboard</a>
      </p>
    </main>
  )
}
