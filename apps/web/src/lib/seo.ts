export const ORIGIN = 'https://smile-nola.com'
const DESCRIPTION =
  'Smile NOLA designs cinematic event experiences — lighting, video walls, concert-grade sound, videography, and event web design — for celebrations in New Orleans.'

/** Title, description, canonical address and share tags for a public page. */
export function seo(
  path: string,
  title: string,
  description: string = DESCRIPTION,
) {
  const full = title.includes('Smile NOLA') ? title : `${title} · Smile NOLA`
  const url = ORIGIN + path
  const image = `${ORIGIN}/og/default.png`
  return {
    meta: [
      { title: full },
      { name: 'description', content: description },
      { property: 'og:type', content: 'website' },
      { property: 'og:title', content: full },
      { property: 'og:description', content: description },
      { property: 'og:url', content: url },
      { property: 'og:image', content: image },
      { property: 'og:site_name', content: 'Smile NOLA' },
      { name: 'twitter:card', content: 'summary_large_image' },
      { name: 'twitter:title', content: full },
      { name: 'twitter:description', content: description },
      { name: 'twitter:image', content: image },
    ],
    links: [{ rel: 'canonical', href: url }],
  }
}
