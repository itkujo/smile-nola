type Part = string | false | null | undefined | Record<string, unknown>

/** Join class names; an object adds the keys whose value is truthy. */
export function cx(...parts: Array<Part>): string {
  return parts
    .flatMap((p) =>
      p && typeof p === 'object' ? Object.keys(p).filter((k) => p[k]) : p || [],
    )
    .join(' ')
}
