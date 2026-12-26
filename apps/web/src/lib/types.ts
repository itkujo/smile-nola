import type { CollectionId } from '@/content/collection-id'

export interface Banner {
  enabled: boolean
  message: string
  linkUrl: string | null
  linkLabel: string | null
  variant: 'gold' | 'champagne' | 'coral'
}

export interface PortfolioItem {
  id: number
  created_at: string
  collections: Array<CollectionId>
  title: string
  url: string | null
  thumbnail_url: string | null
  embed_id: string | null
  provider: string | null
  description: string | null
  gallery_url: string | null
  case_study_url: string | null
  featured: number
  display_order: number
}

export interface Testimonial {
  id: number
  created_at: string
  quote: string
  attribution: string
  featured: number
  display_order: number
}
