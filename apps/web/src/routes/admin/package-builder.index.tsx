import { createFileRoute } from '@tanstack/react-router'
import type { Submission } from '@/admin/types'
import { Submissions } from '@/admin/Submissions'
import { api } from '@/lib/api'

export const Route = createFileRoute('/admin/package-builder/')({
  validateSearch: (search): { status?: string } => ({
    status: search.status ? String(search.status) : undefined,
  }),
  loader: () => api<{ items: Array<Submission> }>('/builder/submissions'),
  head: () => ({ meta: [{ title: 'Package Builder · Smile NOLA Admin' }] }),
  component: () => (
    <Submissions
      rows={Route.useLoaderData().items}
      status={Route.useSearch().status ?? 'all'}
    />
  ),
})
