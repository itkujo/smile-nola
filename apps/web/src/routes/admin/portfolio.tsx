import { createFileRoute } from '@tanstack/react-router'
import type { PortfolioItem } from '@/lib/types'
import { PortfolioAdmin } from '@/admin/PortfolioAdmin'
import { api } from '@/lib/api'

export const Route = createFileRoute('/admin/portfolio')({
  loader: () => api<{ items: Array<PortfolioItem> }>('/portfolio'),
  head: () => ({ meta: [{ title: 'Video Portfolio · Smile NOLA Admin' }] }),
  component: () => <PortfolioAdmin items={Route.useLoaderData().items} />,
})
