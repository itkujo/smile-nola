import globals from '@/styles/globals.css?url'

/** Stylesheets and icons shared by the public site and the admin. */
export const siteLinks = [
  { rel: 'stylesheet', href: globals },
  { rel: 'icon', type: 'image/svg+xml', href: '/logos/icon.svg' },
  { rel: 'apple-touch-icon', href: '/logos/icon.svg' },
  { rel: 'preconnect', href: 'https://fonts.googleapis.com' },
  {
    rel: 'preconnect',
    href: 'https://fonts.gstatic.com',
    crossOrigin: 'anonymous' as const,
  },
  // The italic serif accent in display headlines.
  {
    rel: 'stylesheet',
    href: 'https://fonts.googleapis.com/css2?family=Cormorant+Garamond:ital,wght@1,400;1,500&display=swap',
  },
]
