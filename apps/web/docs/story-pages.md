# Wedding film story pages

A story page is a short page about one wedding film, written for couples, at
`/work/<couple>-wedding-film`, or `/work/<couple>-wedding` when we did more than
the film. The first two are Gracie & Grey and Kalli &
Thibault.

All story pages share one layout. Each wedding has one file with its words,
films, stills and look:

| Wedding          | File                                    |
| ---------------- | --------------------------------------- |
| Gracie & Grey    | `src/content/stories/gracie-grey.ts`    |
| Kalli & Thibault | `src/content/stories/kalli-thibault.ts` |

The layout itself is in `src/components/story/`. A change there changes every
story page.

## What never changes

- The header, the footer and the fonts.
- The gold names and headings, the gold button, and the black closing section.
- The order: names, venue and film; the day; the stills; the quote; the
  invitation to enquire.
- The length: one to three short paragraphs, one quote, four to six stills.
  One paragraph about the day is enough; one about who the couple are is
  optional.
- Gear and crew get one line at most (`credit`), or nothing.
- The words are true. We never write a detail or a quote the couple did not
  give us.

## The knobs

These are the only parts that make one page look different from another. They
are under `knobs` at the end of each wedding's file.

### `palette`: the colours

Take them from the film: the flowers, the dresses, the light in the room.

| Colour        | Where it shows                                                                                      |
| ------------- | --------------------------------------------------------------------------------------------------- |
| `ground`      | The background behind the film, the stills and the quote. Keep it very dark; the header sits on it. |
| `accent`      | Small details on the ground: the "&", the line around the film, the drawing. Keep it light.         |
| `paper`       | The background of the band with the words. Pale feels like daylight, deep feels like evening.       |
| `ink`         | The words on the paper. Dark on a pale paper, light on a deep one.                                  |
| `paperAccent` | The heading and the drawing on the paper.                                                           |

`npm test` fails if a combination is too faint to read.

### `hero`: the top of the page

- `{ style: 'glow' }`: the names over a soft light in the accent colour. The
  film comes straight after. Good for a bright, simple start.
- `{ style: 'backdrop', image: '…' }`: the names over a dimmed, wide still.
  Good when the film has one beautiful wide shot of the room.

### `pace`: the spacing

- `'lively'`: sections sit closer and the stills form a tight mosaic. For a
  film with a lot of laughter and dancing.
- `'unhurried'`: more space, and larger stills. For a slower, more romantic
  film.

### `ornament`: the small drawing

It sits above the words and the quote: `'bow'`, `'candles'` or `'diamond'`.
Diamond is the site's own shape, for when nothing else fits. A new drawing goes
in `src/components/story/Ornament.tsx`, with its name in `story.ts`.

### The two pages so far

|          | Gracie & Grey                               | Kalli & Thibault                       |
| -------- | ------------------------------------------- | -------------------------------------- |
| Mood     | A garden in daylight                        | Candlelight and black tie              |
| Palette  | Lawn green, bouquet pink, blush paper       | Burgundy, dusty mauve, candle gold     |
| Hero     | `glow`                                      | `backdrop`: the aisle lined in candles |
| Pace     | `lively`                                    | `unhurried`                            |
| Ornament | `bow`, after the ribbon on their invitation | `candles`                              |

## Optional: what we handled

This is content, not a fifth knob. Use it only when Smile NOLA did more than
the film; leave both parts out otherwise, and nothing shows.

- `handled`: a short list under the words, a few words for each service. If
  we did it with another company, add it as `helper` with its name and website.
  The page says "in partnership with" and links to it.
- `handledSummary`: the same services in one phrase, for the browser title and
  the description search engines show. Start it with "film".

```ts
handled: [
  { what: 'Film' },
  {
    what: 'Uplighting',
    helper: { name: 'Company name', url: 'https://example.com/' },
  },
],
handledSummary: 'film and lighting',
```

List only what we did, without describing it beyond what we know.

## Optional: the line above the names

`eyebrow` is the small line above the names. Leave it out, and it says "A
wedding film". Gracie & Grey's says "Full production", because we did more than
the film.

```ts
eyebrow: 'full production',
```

## Optional: the date

`date` is the season and year, and shows under the venue. Leave it out, and
nothing shows.

```ts
date: 'Fall 2026',
```

## Optional: a cover for a film

Before a film plays, the page shows the cover YouTube has for it. To show a
still of the couple instead, save one at 1600 × 900 and add it to the film. The
video on YouTube does not change.

```ts
{ label: 'Trailer', youtubeId: '…', cover: `${IMAGES}/cover.webp` },
```

## Filling in the missing words

A part we do not have yet looks like this in the file, and shows as a dashed
"Copy to come" box on the page:

```ts
venue: { toCome: 'the venue' },
```

Replace everything after the colon with the words, in quotes:

```ts
venue: 'The Name of the Venue',
```

That one line puts the venue on the page, in the browser title and in the
description search engines show. If a sentence has an apostrophe, put it in
double quotes: `"It's our favorite part."`

**Do not publish a page that still shows a dashed box.** Search the file for
`toCome`; there should be none left.

## Changing a quote

The quote is under `quote` in the wedding's file: `words`, then `from`. Keep the
couple's own words.

Kalli & Thibault's quote is there for now, until a longer one arrives. To
replace it, change `quote` in `src/content/stories/kalli-thibault.ts` and delete
the note above it.

## Adding a story page

1. **Ask the couple.** Get their yes to a public page with their names, film
   and stills, and a quote in their own words.
2. **Pick four to six stills** from the finished film, mostly of the couple.
   Leave out children, guests in close-up, and anything with an address or a
   QR code. This repository is public, so add only the stills you will use.
3. **Save them** as `.webp`, 1400 × 933, in `public/images/work/<couple>/`. A
   `backdrop` is 1920 × 1080. With ffmpeg, for the frame at 1 minute 5 seconds:

   ```sh
   ffmpeg -ss 65 -i film.mp4 -frames:v 1 \
     -vf "crop=ih*3/2:ih,scale=1400:-2" -c:v libwebp -quality 78 kiss.webp
   ```

4. **Copy a wedding's file** in `src/content/stories/` and change everything in
   it. `slug` is the end of the page's address. `youtubeId` is the part of the
   YouTube link after `v=`. Describe each still in its `alt`, for people who
   cannot see it.
5. **Turn the knobs**, so it does not look like the page before it.
6. **Copy the route**, `src/routes/_site/work/kalli-thibault-wedding-film.tsx`, to
   a file named after the new `slug`, and change the names in it.
7. **Add the address** to the list in `src/routes/sitemap[.]xml.ts`, and the
   story to the list in `src/content/stories/stories.test.ts`.
8. **Look at it**: `npm run dev`, then
   `http://localhost:3000/work/<slug>`, on a wide window and a phone-sized one.
   Then run `npm run format`, `npm run typecheck`, `npm run lint` and
   `npm test`.
9. Once it is live, put the address in the film's case study field in
   `/admin/portfolio`, and the portfolio links to it.
