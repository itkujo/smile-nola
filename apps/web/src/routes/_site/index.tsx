import { createFileRoute } from '@tanstack/react-router'
import { getHomeTestimonials } from '@/lib/server'
import { seo } from '@/lib/seo'
import { Home } from '@/pages/Home'

export const Route = createFileRoute('/_site/')({
  loader: () => getHomeTestimonials(),
  head: () => seo('/', 'Smile NOLA · cinematic event production'),
  component: () => <Home testimonials={Route.useLoaderData()} />,
})
