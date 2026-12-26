import { createFileRoute } from '@tanstack/react-router'
import { seo } from '@/lib/seo'
import { WeddingSiteCaseStudy } from '@/pages/WeddingSiteCaseStudy'

export const Route = createFileRoute('/_site/work/lindsey-daniel-wedding-site')(
  {
    head: () =>
      seo(
        '/work/lindsey-daniel-wedding-site',
        'Lindsey & Daniel wedding website · Smile NOLA',
        "A wedding website designed and built by Smile NOLA for Lindsey & Daniel's celebration in Río Grande, Puerto Rico: their story, gallery, FAQs, registry and RSVP.",
      ),
    component: WeddingSiteCaseStudy,
  },
)
