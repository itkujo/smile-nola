import { createFileRoute } from '@tanstack/react-router'
import { proxy } from '@/lib/upstream'

/** Handed to the Go API, which is not reachable from outside. */
export const Route = createFileRoute('/uploads/$')({
  server: { handlers: { ANY: proxy } },
})
