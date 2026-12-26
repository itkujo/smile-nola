import { useState } from 'react'
import { Field } from './Field'
import s from './InquiryFormDeep.module.css'
import { EMPTY_VENUE, usePlaces } from '@/lib/use-places'

/** The contact form's venue box. A picked place also sends its address. */
export function VenueField() {
  const [venue, setVenue] = useState(EMPTY_VENUE)
  const places = usePlaces(venue, setVenue)
  const hidden = {
    venue_street_address: venue.streetAddress,
    venue_city: venue.city,
    venue_state: venue.state,
    venue_postal_code: venue.postalCode,
    venue_country: venue.country,
    venue_latitude: venue.latitude,
    venue_longitude: venue.longitude,
  }
  return (
    <Field
      label="Venue (name or location)"
      className={`${s.span2} ${s.venueAc}`}
    >
      <input
        type="text"
        name="venue"
        placeholder="e.g. The Sugar Mill · New Orleans, LA"
        aria-controls="deep-venue-listbox"
        aria-activedescendant={
          places.active >= 0 ? `deep-venue-opt-${places.active}` : undefined
        }
        {...places.input}
      />
      <ul
        id="deep-venue-listbox"
        role="listbox"
        className={s.venueAcListbox}
        hidden={!places.open}
      >
        {places.suggestions.map((p, i) => (
          <li
            key={p.placeId}
            id={`deep-venue-opt-${i}`}
            role="option"
            aria-selected={i === places.active}
            className={`${s.venueAcOpt} ${i === places.active ? s.isActive : ''}`}
            onMouseDown={(e) => {
              e.preventDefault()
              void places.pick(p)
            }}
          >
            <span className={s.venueAcOptMain}>{p.mainText}</span>
            {p.secondaryText && (
              <span className={s.venueAcOptSec}>{p.secondaryText}</span>
            )}
          </li>
        ))}
      </ul>
      {Object.entries(hidden).map(([name, value]) => (
        <input key={name} type="hidden" name={name} value={value ?? ''} />
      ))}
    </Field>
  )
}
