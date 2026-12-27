import { createFileRoute } from '@tanstack/react-router'
import { StoryPage } from '@/components/story/StoryPage'
import { storySeo } from '@/components/story/story'
import { kalliThibault } from '@/content/stories/kalli-thibault'

export const Route = createFileRoute('/_site/work/kalli-thibault-wedding-film')(
  {
    head: () => storySeo(kalliThibault),
    component: () => <StoryPage story={kalliThibault} />,
  },
)
