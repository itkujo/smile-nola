import { createFileRoute } from '@tanstack/react-router'
import type { Banner } from '@/lib/types'
import { BannerAdmin } from '@/admin/BannerAdmin'
import { api } from '@/lib/api'

export const Route = createFileRoute('/admin/site-banner')({
  loader: () => api<Banner>('/settings/site-banner'),
  head: () => ({ meta: [{ title: 'Site Banner · Smile NOLA Admin' }] }),
  component: () => <BannerAdmin banner={Route.useLoaderData()} />,
})
