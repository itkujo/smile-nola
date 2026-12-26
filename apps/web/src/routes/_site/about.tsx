import { createFileRoute } from '@tanstack/react-router'
import { seo } from '@/lib/seo'
import { About } from '@/pages/About'

export const Route = createFileRoute('/_site/about')({
  head: () =>
    seo(
      '/about',
      'About · Smile NOLA',
      'Daniel Velez and the Smile NOLA studio — a luxury event production house in New Orleans designed around the discipline of cinematic production and the warmth of New Orleans hospitality.',
    ),
  component: About,
})
