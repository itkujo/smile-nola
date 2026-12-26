import { createFileRoute } from '@tanstack/react-router'
import type { Token } from '@/admin/Tokens'
import type { Page } from '@/admin/types'
import { Tokens } from '@/admin/Tokens'
import { api } from '@/lib/api'
import { readReference } from '@/lib/api-reference'

export const Route = createFileRoute('/admin/tokens')({
  loader: async () => {
    const [tokens, document] = await Promise.all([
      api<Page<Token>>('/me/tokens?limit=100'),
      api('/openapi.json'),
    ])
    return {
      tokens: tokens.data,
      scopes: readReference(JSON.stringify(document)).scopes,
    }
  },
  head: () => ({ meta: [{ title: 'API Tokens · Smile NOLA Admin' }] }),
  component: () => <Tokens {...Route.useLoaderData()} />,
})
