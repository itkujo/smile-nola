import type { Story } from '@/components/story/story'

const IMAGES = '/images/work/kalli-thibault'

export const kalliThibault: Story = {
  slug: 'kalli-thibault-wedding-film',
  names: ['Kalli', 'Thibault'],
  venue: 'The Misi, New Orleans',
  films: [
    { label: 'Teaser', youtubeId: 'z-8B0oFtp0Y' },
    { label: 'Highlight film', youtubeId: 'MYbNF3stOrU' },
  ],
  paragraphs: [
    {
      toCome: 'who Kalli and Thibault are, and what they wanted the day to be',
    },
    // Draft, for the owner to edit.
    'We filmed the entire day, and we spent all of it with Kalli. The groomsmen had a camera of their own: we gave them an action camera, and they recorded the fun moments throughout the day.',
  ],
  quote: {
    words: {
      toCome: 'a sentence or two from Kalli or Thibault about the film',
    },
    from: { toCome: 'who said it' },
  },
  stills: [
    {
      src: `${IMAGES}/bar.webp`,
      alt: 'The couple at a marble bar by candlelight, the bride seated on it with a glass of champagne',
    },
    {
      src: `${IMAGES}/veil.webp`,
      alt: 'The bride smiling under her lace-edged veil against a blue sky',
    },
    {
      src: `${IMAGES}/parade.webp`,
      alt: 'The couple parading down the street behind a dancer, the bride holding a white parasol',
    },
    {
      src: `${IMAGES}/lift.webp`,
      alt: 'The bride lifted into the air on the dance floor, arms raised',
    },
    {
      src: `${IMAGES}/night.webp`,
      alt: 'The couple kissing on a terrace at night, city lights behind them',
    },
  ],
  // Candlelight and black tie: burgundy, dusty mauve, candle gold.
  knobs: {
    palette: {
      ground: '#17080d',
      accent: '#d99aa8',
      paper: '#3a111f',
      ink: '#f6e4dc',
      paperAccent: '#e8b98a',
    },
    hero: { style: 'backdrop', image: `${IMAGES}/aisle.webp` },
    pace: 'unhurried',
    ornament: 'candles',
  },
}
