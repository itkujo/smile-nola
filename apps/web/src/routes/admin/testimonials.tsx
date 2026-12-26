import { createFileRoute } from '@tanstack/react-router'
import type { Testimonial } from '@/lib/types'
import { TestimonialsAdmin } from '@/admin/TestimonialsAdmin'
import { api } from '@/lib/api'

export const Route = createFileRoute('/admin/testimonials')({
  loader: () => api<{ items: Array<Testimonial> }>('/testimonials'),
  head: () => ({ meta: [{ title: 'Testimonials · Smile NOLA Admin' }] }),
  component: () => <TestimonialsAdmin items={Route.useLoaderData().items} />,
})
