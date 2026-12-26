import { createFileRoute, notFound } from '@tanstack/react-router'
import { NotFound } from '@/pages/NotFound'

/** Any address no other page answers: a real 404, in the site's own style. */
export const Route = createFileRoute('/_site/$')({
  loader: () => {
    throw notFound()
  },
  notFoundComponent: NotFound,
})
