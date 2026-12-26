import { useRouter } from '@tanstack/react-router'
import type { ComponentProps, MouseEvent } from 'react'

/**
 * A link. Addresses on this site change page without a full reload; anything
 * else, and any click asking for a new tab, is left to the browser.
 */
export function A({
  href = '',
  onClick,
  ...rest
}: ComponentProps<'a'> & { [data: `data-${string}`]: string | undefined }) {
  const router = useRouter()
  const internal = href.startsWith('/') && !href.startsWith('//')

  function handle(e: MouseEvent<HTMLAnchorElement>) {
    onClick?.(e)
    if (
      !internal ||
      e.defaultPrevented ||
      e.button !== 0 ||
      e.metaKey ||
      e.ctrlKey ||
      e.shiftKey ||
      e.altKey ||
      (rest.target && rest.target !== '_self')
    )
      return
    e.preventDefault()
    void router.navigate({ href })
  }

  return <a href={href} onClick={handle} {...rest} />
}
