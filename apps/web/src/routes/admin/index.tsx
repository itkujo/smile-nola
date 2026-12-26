import { createFileRoute } from '@tanstack/react-router'
import type { Counts } from '@/admin/Dashboard'
import { Dashboard } from '@/admin/Dashboard'
import { api } from '@/lib/api'

export const Route = createFileRoute('/admin/')({
  loader: () => api<Counts>('/inquiries/counts'),
  head: () => ({ meta: [{ title: 'Dashboard · Smile NOLA Admin' }] }),
  component: () => <Dashboard counts={Route.useLoaderData()} />,
})
