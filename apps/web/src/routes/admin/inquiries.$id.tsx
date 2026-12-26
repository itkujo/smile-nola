import { createFileRoute } from '@tanstack/react-router'
import type { Inquiry, VscoEntity, VscoPush } from '@/admin/types'
import { InquiryDetail } from '@/admin/Inquiry'
import { api } from '@/lib/api'

export const Route = createFileRoute('/admin/inquiries/$id')({
  loader: async ({ params: { id } }) => {
    const [inquiry, vsco] = await Promise.all([
      api<Inquiry>(`/inquiries/${encodeURIComponent(id)}`),
      api<{ entities: Array<VscoEntity>; pushes: Array<VscoPush> }>(
        `/inquiries/${encodeURIComponent(id)}/vsco-debug`,
      ),
    ])
    return { inquiry, entities: vsco.entities, pushes: vsco.pushes }
  },
  head: ({ params }) => ({
    meta: [{ title: `Inquiry #${params.id} · Smile NOLA Admin` }],
  }),
  component: Page,
})

function Page() {
  const { inquiry, entities, pushes } = Route.useLoaderData()
  return (
    <InquiryDetail
      key={inquiry.id}
      inquiry={inquiry}
      entities={entities}
      pushes={pushes}
    />
  )
}
