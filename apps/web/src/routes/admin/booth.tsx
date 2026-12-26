import { createFileRoute } from '@tanstack/react-router'
import { BoothAdmin } from '@/admin/BoothAdmin'

export const Route = createFileRoute('/admin/booth')({
  head: () => ({ meta: [{ title: 'Booth · Smile NOLA Admin' }] }),
  component: BoothAdmin,
})
