import { createFileRoute } from '@tanstack/react-router'
import type { SubmissionDetailProps } from '@/admin/Submission'
import { SubmissionDetail } from '@/admin/Submission'
import { api } from '@/lib/api'

export const Route = createFileRoute('/admin/package-builder/$id')({
  loader: ({ params: { id } }) =>
    api<SubmissionDetailProps>(
      `/builder/submissions/${encodeURIComponent(id)}`,
    ),
  head: ({ params }) => ({
    meta: [{ title: `Submission #${params.id} · Smile NOLA Admin` }],
  }),
  component: Page,
})

function Page() {
  const detail = Route.useLoaderData()
  return <SubmissionDetail key={detail.submission.id} {...detail} />
}
