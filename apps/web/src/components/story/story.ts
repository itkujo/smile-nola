import { seo } from '@/lib/seo'

/** Words for the page, or a note of what the owner still has to supply. */
export type Copy = string | { toCome: string }

/** The colours of a page. See docs/story-pages.md before changing one. */
export interface Palette {
  /** Dark background behind the film, the stills and the quote. */
  ground: string
  /** Small details on `ground`: the ampersand, lines, the ornament. */
  accent: string
  /** Background of the band that holds the words. */
  paper: string
  /** Text on `paper`. */
  ink: string
  /** Small details on `paper`. */
  paperAccent: string
}

/** Everything that may make one story page look different from another. */
export interface Knobs {
  palette: Palette
  /** `glow`: names over soft light. `backdrop`: names over a still. */
  hero: { style: 'glow' } | { style: 'backdrop'; image: string }
  /** `lively`: closer, a mosaic. `unhurried`: more air, larger stills. */
  pace: 'lively' | 'unhurried'
  /** The small drawing between the sections. */
  ornament: 'bow' | 'candles' | 'diamond'
}

export interface Film {
  /** What its button says. */
  label: string
  youtubeId: string
  /** A 16:9 still to show before it plays, instead of YouTube's own cover. */
  cover?: string
}

/** One thing Smile NOLA did at the wedding, in a few words. */
export interface Service {
  what: string
  /** A company we did it with: shows as "in partnership with <name>". */
  helper?: { name: string; url: string }
}

export interface Story {
  /** Address of the page: /work/<slug>. */
  slug: string
  /** The two names, in the order they are shown. */
  names: [string, string]
  /** The small line above the names. 'a wedding film' when left out. */
  eyebrow?: string
  /** Goes into the page, its title and its description. */
  venue: Copy
  /** Season and year, for example 'Fall 2026'. */
  date?: Copy
  /** The first one shows when the page opens. */
  films: Array<Film>
  /** One to three short ones. One about the day is enough. */
  paragraphs: Array<Copy>
  /** For a wedding where we did more than the film: the strip of services. */
  handled?: Array<Service>
  /** The same services for the title and description, starting with "film". */
  handledSummary?: string
  quote: { words: Copy; from: Copy }
  /** Four to six, all 3:2. */
  stills: Array<{ src: string; alt: string }>
  /** Gear or crew, one line at most. */
  credit?: string
  knobs: Knobs
}

/** Title, description and share tags. They name the venue once it is known. */
export function storySeo({ slug, names, venue, handledSummary }: Story) {
  const couple = names.join(' & ')
  const at = typeof venue === 'string' ? ` at ${venue}` : ''
  return seo(
    `/work/${slug}`,
    `${couple} wedding ${handledSummary ?? 'film'}${at} · Smile NOLA`,
    handledSummary
      ? `${couple}'s wedding${at}, with ${handledSummary} by Smile NOLA.`
      : `The wedding film of ${couple}${at}, by Smile NOLA.`,
  )
}
