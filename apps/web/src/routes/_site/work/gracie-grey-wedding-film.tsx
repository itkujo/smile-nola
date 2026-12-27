import { createFileRoute } from '@tanstack/react-router'
import { StoryPage } from '@/components/story/StoryPage'
import { storySeo } from '@/components/story/story'
import { gracieGrey } from '@/content/stories/gracie-grey'

export const Route = createFileRoute('/_site/work/gracie-grey-wedding-film')({
  head: () => storySeo(gracieGrey),
  component: () => <StoryPage story={gracieGrey} />,
})
