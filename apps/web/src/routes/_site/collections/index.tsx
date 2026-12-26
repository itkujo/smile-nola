import { createFileRoute } from '@tanstack/react-router'
import { seo } from '@/lib/seo'
import { Collections } from '@/pages/Collections'

export const Route = createFileRoute('/_site/collections/')({
  head: () =>
    seo(
      '/collections',
      'Collections · Smile NOLA',
      'Five collections, engineered as one polished evening: Smile photo booth, Visionary cinematic videography, Digital Atelier event web and design, Aurora lighting and video walls, and Resonance concert-grade sound.',
    ),
  component: Collections,
})
