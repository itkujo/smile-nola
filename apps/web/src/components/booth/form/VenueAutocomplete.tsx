import type { VenueValue } from '@/lib/use-places'
import { usePlaces } from '@/lib/use-places'

export type { VenueValue }

interface Props {
  value: VenueValue
  onChange: (v: VenueValue) => void
  label: string
  placeholder?: string
  helper?: string
  id?: string
  required?: boolean
}

/**
 * Booth-styled venue autocomplete combobox.
 *
 * Mirrors TextField's visual treatment (uppercase Poppins label, ivory text,
 * transparent bg, gold underline w/ amber glow on focus) so the autocomplete
 * field blends with the rest of the intake form.
 * If the lookup is down, whatever the visitor typed is kept.
 */
export function VenueAutocomplete({
  value,
  onChange,
  label,
  placeholder,
  helper,
  id,
  required = false,
}: Props) {
  const places = usePlaces(value, onChange)
  const inputId = id ?? 'venue-ac-booth'

  return (
    <div className="flex flex-col gap-2">
      <label
        htmlFor={inputId}
        className="text-[10px] font-body font-medium uppercase tracking-[0.36em] text-[color:var(--sn-muted-stone)]"
      >
        {label}
        {!required && (
          <span className="ml-2 normal-case tracking-[0.12em] text-[color:var(--sn-muted-stone)] opacity-60">
            (Optional)
          </span>
        )}
      </label>
      <div className="sn-field-wrap relative">
        <input
          id={inputId}
          type="text"
          placeholder={placeholder}
          required={required}
          {...places.input}
          aria-controls={`${inputId}-listbox`}
          className="w-full bg-transparent text-[color:var(--sn-ivory)] font-body text-[16px] outline-none placeholder:text-[color:var(--sn-muted-stone)] placeholder:opacity-50 caret-[color:var(--sn-gold)]"
          style={{
            paddingTop: 'var(--sn-input-padding-y)',
            paddingBottom: 'var(--sn-input-padding-y)',
          }}
        />
        <span className="sn-underline" aria-hidden="true" />
        <span className="sn-underline-glow" aria-hidden="true" />
        {places.open && (
          <ul
            id={`${inputId}-listbox`}
            role="listbox"
            className="absolute top-full left-0 right-0 mt-2 max-h-72 overflow-y-auto rounded border border-[color:var(--sn-gold-40)] bg-[color:var(--sn-soft-black)] shadow-lg z-50"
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
                className={`px-4 py-3 cursor-pointer ${
                  i === places.active
                    ? 'bg-[color:var(--sn-gold-24)]'
                    : 'hover:bg-[color:var(--sn-gold-24)]'
                }`}
              >
                <div className="font-body text-[color:var(--sn-ivory)] text-base">
                  {s.mainText}
                </div>
                {s.secondaryText && (
                  <div className="font-body text-xs text-[color:var(--sn-muted-stone)] opacity-80 mt-0.5">
                    {s.secondaryText}
                  </div>
                )}
              </li>
            ))}
          </ul>
        )}
      </div>
      {helper ? (
        <p className="text-xs font-body text-[color:var(--sn-muted-stone)] opacity-80">
          {helper}
        </p>
      ) : null}
    </div>
  )
}
