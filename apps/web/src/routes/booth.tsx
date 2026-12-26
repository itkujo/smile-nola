import { createFileRoute } from '@tanstack/react-router'
import { BoothKiosk } from '@/components/booth/form/BoothKiosk'
import boothCss from '@/styles/booth.css?url'

/** The expo kiosk, full screen on the booth iPad, with its own styles. */
export const Route = createFileRoute('/booth')({
  head: () => ({
    meta: [
      {
        name: 'viewport',
        content:
          'width=device-width, initial-scale=1, maximum-scale=1, user-scalable=no, viewport-fit=cover',
      },
      { name: 'robots', content: 'noindex,nofollow' },
      { title: 'Smile NOLA — Inquire' },
      {
        name: 'description',
        content:
          'Luxury photo booths, video walls, sound, lighting, videography, and event web design. Designed for unforgettable celebrations in New Orleans.',
      },
      { name: 'apple-mobile-web-app-capable', content: 'yes' },
      { name: 'mobile-web-app-capable', content: 'yes' },
      {
        name: 'apple-mobile-web-app-status-bar-style',
        content: 'black-translucent',
      },
      { name: 'apple-mobile-web-app-title', content: 'Smile NOLA' },
      {
        name: 'format-detection',
        content: 'telephone=no, email=no, address=no',
      },
    ],
    links: [
      { rel: 'stylesheet', href: boothCss },
      { rel: 'manifest', href: '/booth/manifest.json' },
      { rel: 'icon', type: 'image/svg+xml', href: '/booth/favicon.svg' },
      {
        rel: 'icon',
        type: 'image/png',
        sizes: '32x32',
        href: '/booth/favicon-32.png',
      },
      { rel: 'apple-touch-icon', href: '/booth/apple-touch-icon.png' },
      { rel: 'preconnect', href: 'https://fonts.googleapis.com' },
      {
        rel: 'preconnect',
        href: 'https://fonts.gstatic.com',
        crossOrigin: 'anonymous',
      },
      // Offline, the kiosk falls back to the system sans.
      {
        rel: 'stylesheet',
        href: 'https://fonts.googleapis.com/css2?family=Poppins:wght@300;400;500;600;700&display=swap',
      },
    ],
  }),
  component: () => (
    <main
      className="relative h-screen overflow-hidden"
      style={{ height: '100dvh' }}
    >
      <BoothKiosk />
    </main>
  ),
})
