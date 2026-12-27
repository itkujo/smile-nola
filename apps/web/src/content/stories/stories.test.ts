import { existsSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { gracieGrey } from './gracie-grey'
import { kalliThibault } from './kalli-thibault'
import { storySeo } from '@/components/story/story'

function luminance(hex: string) {
  const [r, g, b] = [1, 3, 5].map((i) => {
    const c = parseInt(hex.slice(i, i + 2), 16) / 255
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}
function contrast(a: string, b: string) {
  const [dark, light] = [luminance(a), luminance(b)].sort((x, y) => x - y)
  return (light + 0.05) / (dark + 0.05)
}

describe.each([gracieGrey, kalliThibault])(
  '$slug',
  ({ films, knobs, stills }) => {
    it('has readable colours', () => {
      const { ground, accent, paper, ink, paperAccent } = knobs.palette
      const GOLD = '#d4af37'
      const CHAMPAGNE = '#f6e7c8'
      for (const [text, background] of [
        [accent, ground],
        [GOLD, ground],
        [CHAMPAGNE, ground],
        [ink, paper],
        [paperAccent, paper],
      ])
        expect(
          contrast(text, background),
          `${text} on ${background}`,
        ).toBeGreaterThan(4.5)
    })

    it('has four to six stills, and their files', () => {
      const { hero } = knobs
      const images = stills.map((still) => still.src)
      expect(images.length).toBeGreaterThanOrEqual(4)
      expect(images.length).toBeLessThanOrEqual(6)
      if (hero.style === 'backdrop') images.push(hero.image)
      for (const { cover } of films) if (cover) images.push(cover)
      for (const image of images)
        expect(existsSync(`public${image}`), image).toBe(true)
    })
  },
)

describe('storySeo', () => {
  const title = (venue: typeof kalliThibault.venue) =>
    storySeo({ ...kalliThibault, venue }).meta[0].title

  it('names the venue once it is known', () => {
    expect(title({ toCome: 'the venue' })).toBe(
      'Kalli & Thibault wedding film · Smile NOLA',
    )
    expect(title('The Venue')).toBe(
      'Kalli & Thibault wedding film at The Venue · Smile NOLA',
    )
  })

  it('names everything we did when it was more than the film', () => {
    expect(storySeo(gracieGrey).meta[0].title).toMatch(
      /^Gracie & Grey wedding film, sound, lighting, photo booth and LED wall at /,
    )
  })
})
