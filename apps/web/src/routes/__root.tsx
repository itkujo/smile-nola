import {
  HeadContent,
  Outlet,
  Scripts,
  createRootRoute,
} from '@tanstack/react-router'

/**
 * The bare document. Styles belong to the areas below it (`_site`, `admin`,
 * `booth`), because the kiosk has its own set and the two must not mix.
 */
export const Route = createRootRoute({
  head: () => ({
    meta: [
      { charSet: 'utf-8' },
      { name: 'viewport', content: 'width=device-width, initial-scale=1' },
      { name: 'theme-color', content: '#050505' },
      { name: 'color-scheme', content: 'dark' },
    ],
  }),
  component: Outlet,
  shellComponent: ({ children }) => (
    <html lang="en">
      <head>
        <HeadContent />
      </head>
      <body>
        {children}
        <Scripts />
      </body>
    </html>
  ),
  errorComponent: () => (
    <main style={{ padding: '20vh 24px', textAlign: 'center' }}>
      <h1>Something went wrong.</h1>
      <p>
        Please reload the page, or email{' '}
        <a href="mailto:smilenolainfo@gmail.com">smilenolainfo@gmail.com</a>.
      </p>
    </main>
  ),
})
