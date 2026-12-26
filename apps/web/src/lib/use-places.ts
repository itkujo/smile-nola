import { useEffect, useRef, useState } from 'react'
import type { KeyboardEvent } from 'react'

export interface VenueValue {
  name: string
  streetAddress: string | null
  city: string | null
  state: string | null
  postalCode: string | null
  country: string | null
  latitude: number | null
  longitude: number | null
}

export interface Suggestion {
  placeId: string
  mainText: string
  secondaryText: string
}

export const EMPTY_VENUE: VenueValue = {
  name: '',
  streetAddress: null,
  city: null,
  state: null,
  postalCode: null,
  country: null,
  latitude: null,
  longitude: null,
}

/**
 * Venue suggestions as the visitor types. Picking one fills in the address;
 * editing the name afterwards clears it. If the lookup is down, whatever was
 * typed still counts.
 */
export function usePlaces(
  value: VenueValue,
  onChange: (v: VenueValue) => void,
) {
  const [suggestions, setSuggestions] = useState<Array<Suggestion>>([])
  const [active, setActive] = useState(-1)
  const [open, setOpen] = useState(false)
  const typing = useRef<ReturnType<typeof setTimeout>>(undefined)
  const leaving = useRef<ReturnType<typeof setTimeout>>(undefined)
  const latest = useRef(0) // answers can arrive out of order

  useEffect(
    () => () => {
      clearTimeout(typing.current)
      clearTimeout(leaving.current)
    },
    [],
  )

  async function search(q: string) {
    const mine = ++latest.current
    let found: Array<Suggestion> = []
    try {
      const res = await fetch(
        `/api/v1/places/autocomplete?q=${encodeURIComponent(q)}`,
      )
      if (res.ok) found = (await res.json()).suggestions ?? []
    } catch {
      // no suggestions; free text still works
    }
    if (mine !== latest.current) return
    setSuggestions(found)
    setActive(-1)
    setOpen(found.length > 0)
  }

  function type(name: string) {
    onChange({ ...EMPTY_VENUE, name })
    clearTimeout(typing.current)
    const q = name.trim()
    if (q.length < 2) {
      latest.current++
      setSuggestions([])
      setOpen(false)
      return
    }
    typing.current = setTimeout(() => void search(q), 250)
  }

  async function pick(s: Suggestion) {
    latest.current++
    clearTimeout(typing.current)
    setOpen(false)
    let venue: VenueValue = { ...EMPTY_VENUE, name: s.mainText }
    try {
      const res = await fetch(
        `/api/v1/places/details?id=${encodeURIComponent(s.placeId)}`,
      )
      if (res.ok) venue = { ...EMPTY_VENUE, ...(await res.json()) }
    } catch {
      // keep the name
    }
    onChange(venue)
  }

  function onKeyDown(e: KeyboardEvent) {
    if (!open || suggestions.length === 0) return
    const n = suggestions.length
    if (e.key === 'ArrowDown') setActive((active + 1) % n)
    else if (e.key === 'ArrowUp') setActive(active <= 0 ? n - 1 : active - 1)
    else if (e.key === 'Enter' && active >= 0) void pick(suggestions[active])
    else if (e.key === 'Escape') setOpen(false)
    else return
    e.preventDefault()
  }

  return {
    suggestions,
    active,
    open: open && suggestions.length > 0,
    pick,
    /** Props for the text box. */
    input: {
      value: value.name,
      autoComplete: 'off',
      role: 'combobox',
      'aria-autocomplete': 'list' as const,
      'aria-expanded': open && suggestions.length > 0,
      onChange: (e: { target: { value: string } }) => type(e.target.value),
      onKeyDown,
      // Let a click on a suggestion land before the list closes.
      onBlur: () => {
        leaving.current = setTimeout(() => setOpen(false), 150)
      },
    },
  }
}
