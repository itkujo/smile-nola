import type { PortfolioItem } from './types'

/** The address to play an item's video from, or '' when it has none. */
export function embedSrc(item: PortfolioItem): string {
  if (!item.url) return ''
  if (item.provider === 'youtube' && item.embed_id)
    return `https://www.youtube.com/embed/${item.embed_id}`
  if (item.provider === 'vimeo' && item.embed_id)
    return `https://player.vimeo.com/video/${item.embed_id}`
  // A PicTime address carries its own access token, so it is used whole.
  if (item.provider === 'pictime') return item.url
  return ''
}
