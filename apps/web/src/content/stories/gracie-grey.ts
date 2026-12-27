import type { Story } from '@/components/story/story'

const IMAGES = '/images/work/gracie-grey'

export const gracieGrey: Story = {
  slug: 'gracie-grey-wedding',
  names: ['Gracie', 'Grey'],
  venue: 'Lod Cook Alumni Center, LSU, Baton Rouge',
  date: 'Spring 2026',
  films: [
    {
      label: 'Trailer',
      youtubeId: 'QUHZ_OdtD08',
      cover: `${IMAGES}/cover.webp`,
    },
    { label: 'Highlight film', youtubeId: 'r8sGrFpmn3s' },
  ],
  paragraphs: [
    // Draft, for the owner to edit.
    'This was a big event for Smile NOLA, and one team covered all of it: the film, the audio during the wedding itself, the uplighting, the photo booth and the LED wall. Radiant Rentals helped us with the uplighting.',
  ],
  handled: [
    { what: 'Film' },
    { what: 'Ceremony audio' },
    {
      what: 'Uplighting',
      helper: {
        name: 'Radiant Rentals',
        url: 'https://radiantrentalsnola.com/',
      },
    },
    { what: 'Photo booth' },
    { what: 'LED wall' },
  ],
  handledSummary: 'film, sound, lighting, photo booth and LED wall',
  quote: {
    words:
      'Great team that actually cares!! I loved working with them on my wedding day. I recommend Smile Nola to all my friends and family.',
    from: 'Gracie',
  },
  stills: [
    {
      src: `${IMAGES}/garden.webp`,
      alt: 'The bride and her bridesmaids, in pinks and aqua, walking away across a sunny lawn',
    },
    {
      src: `${IMAGES}/recessional.webp`,
      alt: 'The couple walking back up the aisle hand in hand, laughing, past applauding guests',
    },
    {
      src: `${IMAGES}/kiss.webp`,
      alt: 'The couple kissing under the trees',
    },
    {
      src: `${IMAGES}/first-dance.webp`,
      alt: 'The couple dancing in front of the band, in violet and aqua light',
    },
    {
      src: `${IMAGES}/uplighting.webp`,
      alt: 'The couple dancing in the reception room, its walls lit violet and aqua',
    },
    {
      src: `${IMAGES}/cake.webp`,
      alt: 'The couple feeding each other wedding cake',
    },
  ],
  // A garden in daylight: lawn green, the bouquets' pinks, blush paper.
  knobs: {
    palette: {
      ground: '#0d1f18',
      accent: '#f29cc3',
      paper: '#fbeef3',
      ink: '#3b2430',
      paperAccent: '#a81f66',
    },
    hero: { style: 'glow' },
    pace: 'lively',
    ornament: 'bow',
  },
}
