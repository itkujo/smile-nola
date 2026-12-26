import type { VenueValue } from '@/lib/use-places'
import { usePlaces } from '@/lib/use-places'

interface Props {
  value: VenueValue
  onChange: (v: VenueValue) => void
  placeholder?: string
  id: string
}

/** The package builder's venue box. Free text is fine (a backyard, "TBD"). */
export function BuilderVenue({ value, onChange, placeholder, id }: Props) {
  const places = usePlaces(value, onChange)

  return (
    <label className={'venue-ac-react block'}>
      <div className="relative">
        <input
          id={id}
          type="text"
          placeholder={placeholder}
          {...places.input}
          aria-controls={`${id}-listbox`}
          className="w-full rounded border px-3 py-2"
        />
        {places.open && (
          <ul
            id={`${id}-listbox`}
            role="listbox"
            className="absolute top-full left-0 right-0 mt-1 max-h-72 overflow-y-auto rounded border bg-white shadow-lg z-50"
          >
            {places.suggestions.map((s, i) => (
              <li
                key={s.placeId}
                role="option"
                aria-selected={i === places.active}
                onMouseDown={(e) => {
                  e.preventDefault()
                  void places.pick(s)
                }}
                className={`px-3 py-2 cursor-pointer ${
                  i === places.active ? 'bg-gray-100' : ''
                }`}
              >
                <div className="font-medium">{s.mainText}</div>
                {s.secondaryText && (
                  <div className="text-sm text-gray-600">{s.secondaryText}</div>
                )}
              </li>
            ))}
          </ul>
        )}
      </div>
    </label>
  )
}
