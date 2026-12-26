import { createFileRoute } from '@tanstack/react-router'
import type { Inquiry } from '@/admin/types'
import { Inquiries } from '@/admin/Inquiries'
import { api } from '@/lib/api'

type Search = { status?: string; source?: string; q?: string }

const text = (v: unknown) => (v ? String(v) : undefined)

export const Route = createFileRoute('/admin/inquiries/')({
  validateSearch: (search): Search => ({
    status: text(search.status),
    source: text(search.source),
    q: text(search.q),
  }),
  loader: () => api<{ items: Array<Inquiry> }>('/inquiries'),
  head: () => ({ meta: [{ title: 'Inquiries · Smile NOLA Admin' }] }),
  component: Page,
})

function Page() {
  const { status = 'open', source = 'all', q = '' } = Route.useSearch()
  return (
    <Inquiries
      rows={Route.useLoaderData().items}
      filter={{ status, source, q }}
    />
  )
}
