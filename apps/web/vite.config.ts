import { defineConfig } from 'vite'
import { tanstackStart } from '@tanstack/react-start/plugin/vite'
import viteReact from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { nitro } from 'nitro/vite'

export default defineConfig({
  resolve: { tsconfigPaths: true },
  // `site-banner--gold` is available as both s['site-banner--gold'] and s.siteBannerGold.
  css: { modules: { localsConvention: 'camelCase' } },
  // Maps are emitted but never referenced, so browsers do not fetch them.
  build: { sourcemap: 'hidden' },
  plugins: [
    nitro({
      routeRules: {
        // No page may be framed by another site.
        '/**': {
          headers: {
            'Content-Security-Policy': "frame-ancestors 'self'",
            'X-Content-Type-Options': 'nosniff',
            'Referrer-Policy': 'strict-origin-when-cross-origin',
          },
        },
      },
      compressPublicAssets: { gzip: true, brotli: true },
    }),
    tailwindcss(),
    tanstackStart(),
    viteReact(),
  ],
})
